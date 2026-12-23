package training

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/services"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/storage"
	"learnify/shared/agentapi"
	cw "learnify/shared/courseware"
)

type Material struct {
	Name string
	Data []byte
}

func (s *Service) StartCourseware(
	settings cw.Settings,
	files []Material,
	key string,
) (uint64, error) {
	if e := settings.Validate(); e != nil {
		return 0, invalid(e.Error())
	}
	if len(files) > 5 || settings.Strict && len(files) == 0 {
		return 0, invalid("请提供最多五份参考资料")
	}
	in := cw.Input{Settings: settings}
	digest := sha256.New()
	for _, f := range files {
		ext := strings.ToLower(filepath.Ext(f.Name))
		if (ext != ".pdf" && ext != ".txt" && ext != ".docx") || len(f.Data) == 0 ||
			len(f.Data) > agentapi.MaxInput ||
			len(f.Name) > 240 {
			return 0, invalid("仅支持 PDF、DOCX、TXT，每份最多 10 MiB")
		}
		in.Files = append(in.Files, f.Name)
		fmt.Fprintf(digest, "%x", sha256.Sum256(f.Data))
	}
	task, e := s.generationTask(in, key, fmt.Sprintf("%x", digest.Sum(nil)))
	if e != nil {
		return 0, e
	}
	if task.ID != 0 {
		return strconv.ParseUint(task.BusinessID, 10, 64)
	}
	var staged []*model.AIWorkspaceFile
	defer func() { aitask.DiscardInputs(s.DB, staged) }()
	for _, f := range files {
		ref, e := aitask.StageInput(s.DB, storage.AgentWorkspace, f.Name, f.Data)
		if e != nil {
			return 0, e
		}
		staged = append(staged, ref)
	}
	var id uint64
	e = s.Tx(func(tx *Service) error {
		if e := aitask.Create(tx.DB, task, workspaceBytes()); e != nil {
			return e
		}
		if task.BusinessID != "" {
			var err error
			id, err = strconv.ParseUint(task.BusinessID, 10, 64)
			return err
		}
		b, _ := json.Marshal(settings)
		row := model.Courseware{
			Title:     settings.Title,
			Settings:  string(b),
			Content:   "{}",
			Status:    "queued",
			Activity:  "等待生成",
			CreatedBy: s.User,
			AITaskID:  task.ID,
		}
		if e := tx.Q.Courseware.Create(&row); e != nil {
			return e
		}
		id = row.ID
		a := tx.Q.AITask
		if _, e := a.Where(a.ID.Eq(task.ID)).UpdateSimple(a.BusinessID.Value(strconv.FormatUint(id, 10))); e != nil {
			return e
		}
		space, e := aitask.Space(tx.DB, task.ID)
		if e != nil {
			return e
		}
		for i, f := range files {
			aid, e := aitask.AcceptInput(tx.DB, s.User, f.Name, f.Data, staged[i].ID)
			if e != nil {
				return e
			}
			if e = tx.Q.CoursewareAsset.Create(&model.CoursewareAsset{CoursewareID: id, AttachmentID: aid, Source: true}); e != nil {
				return e
			}
			if e = aitask.Reference(tx.DB, space.ID, aid, "inputs/"+strconv.Itoa(i+1)); e != nil {
				return e
			}
		}
		return nil
	})
	return id, e
}

func workspaceBytes() int64 { return int64(config.Current().Agent.Limits().WorkspaceMiB) << 20 }
func (s *Service) generationTask(in cw.Input, key, salt string) (*model.AITask, error) {
	if uuid.Validate(key) != nil {
		return nil, invalid("请求编号无效")
	}
	b, _ := json.Marshal(in)
	caps := []string{"text"}
	for _, n := range in.Files {
		switch strings.ToLower(filepath.Ext(n)) {
		case ".docx":
			caps = append(caps, "docx", "pdf")
		case ".pdf":
			caps = append(caps, "pdf")
		}
	}
	agent := cw.Key
	if in.Settings.Web {
		agent = cw.WebKey
	}
	task := &model.AITask{
		Kind:                 agent.Kind,
		Version:              agent.Version,
		CreatedBy:            s.User,
		BusinessType:         "courseware",
		RequestKey:           key,
		RequestHash:          fmt.Sprintf("%x", sha256.Sum256(append(b, salt...))),
		Input:                string(b),
		RequiredCapabilities: aitask.JSONList(caps),
		Deadline:             time.Now().Add(30 * time.Minute),
	}
	old, e := aitask.FindRequest(s.DB, task)
	if e == nil {
		return old, nil
	}
	if !missing(e) {
		return nil, e
	}
	workers, e := aitask.Available(s.DB, agent)
	if e != nil {
		return nil, e
	}
	if !aitask.CanHandle(workers, task.RequiredCapabilities) {
		return nil, conflict("没有可处理该资料的课件生成服务，请检查 Agent 和模型配置")
	}
	return task, nil
}

func CoursewareTask() aitask.Definition {
	return aitask.Definition{Authorize: func(tx *gorm.DB, t *model.AITask) error {
		return services.CheckImportPermission(tx, t.CreatedBy, "course:manage")
	}, Commit: commitCourseware, Project: projectCourseware}
}

func commitCourseware(db *gorm.DB, t *model.AITask, data json.RawMessage) error {
	var u cw.Update
	if len(data) > 2<<20 || json.Unmarshal(data, &u) != nil || u.Progress < 0 || u.Progress > 100 ||
		len(u.Stage) > 300 {
		return aitask.ErrConflict
	}
	s := New(db, t.CreatedBy)
	q := s.Q.Courseware
	result, err := q.Where(q.AITaskID.Eq(t.ID), q.CreatedBy.Eq(t.CreatedBy), q.Status.Eq("running")).
		UpdateSimple(q.Activity.Value(u.Stage), q.Progress.Value(u.Progress))
	if err != nil {
		return err
	}
	if result.RowsAffected != 1 {
		return aitask.ErrLease
	}
	if u.Content != nil {
		a := s.Q.AITask
		_, err = a.Where(a.ID.Eq(t.ID)).UpdateSimple(a.Result.Value(string(data)))
	}
	return err
}

func projectCourseware(db *gorm.DB, t *model.AITask, o aitask.Outcome) (time.Time, error) {
	s := New(db, t.CreatedBy)
	q := s.Q.Courseware
	row, e := q.Clauses(lock).Where(q.AITaskID.Eq(t.ID), q.CreatedBy.Eq(t.CreatedBy)).First()
	if e != nil {
		return time.Time{}, e
	}
	until := t.Deadline
	row.Status = t.Status
	switch t.Status {
	case "queued":
		row.Activity = "等待生成"
	case "running":
		row.Activity = "正在制作课件"
	case "succeeded":
		if err := s.receiveContent(row, t); err != nil {
			if !errors.Is(err, aitask.ErrConflict) {
				return time.Time{}, err
			}
			row.Status = "failed"
			row.Activity = "课件内容校验失败，请重试"
			t.Status = "failed"
			t.ErrorCode = "validation"
			until = time.Now().Add(24 * time.Hour)
		} else {
			row.Status = "ready"
			row.Activity = "已生成"
			row.Progress = 100
			var in cw.Input
			var u cw.Update
			if json.Unmarshal([]byte(t.Input), &in) != nil || json.Unmarshal([]byte(t.Result), &u) != nil {
				return time.Time{}, aitask.ErrConflict
			}
			prompt := in.Instruction
			if prompt == "" {
				prompt = in.Settings.Prompt
				if prompt == "" {
					prompt = in.Settings.Title
				}
			}
			v, data := 0, ""
			if !u.AnswerOnly {
				row.Revision++
				row.Title = u.Content.Title
				if in.Page != nil {
					row.Title = in.Settings.Title
				}
				v, data = row.Revision, row.Content
			}
			if u.Reply == "" {
				u.Reply = "课件已生成，可直接在预览区体验。"
			}
			if e = s.remember(row.ID, prompt, u.Reply, v, data); e != nil {
				return time.Time{}, e
			}
			until = time.Now()
		}
	case "failed", "cancelled":
		row.Activity = o.Message
		if row.Activity == "" {
			row.Activity = "生成未完成，请重试"
		}
		until = time.Now().Add(24 * time.Hour)
	}
	_, e = q.Where(q.ID.Eq(row.ID)).
		UpdateSimple(q.Title.Value(row.Title), q.Status.Value(row.Status), q.Activity.Value(row.Activity), q.Progress.Value(row.Progress), q.Revision.Value(row.Revision), q.Content.Value(row.Content))
	return until, e
}

func (s *Service) receiveContent(row *model.Courseware, t *model.AITask) error {
	var u cw.Update
	var in cw.Input
	if json.Unmarshal([]byte(t.Result), &u) != nil || u.Content == nil ||
		json.Unmarshal([]byte(t.Input), &in) != nil {
		return aitask.ErrConflict
	}
	c := u.Content
	if in.Settings.Web != (c.App != nil) {
		return aitask.ErrConflict
	}
	if u.AnswerOnly {
		if in.Course == nil || u.Reply == "" {
			return aitask.ErrConflict
		}
		return nil
	}
	if in.Course != nil {
		if c.Validate() != nil {
			return aitask.ErrConflict
		}
		var replacement *string
		for _, ref := range c.Images() {
			if strings.HasPrefix(*ref, "new:") {
				if replacement != nil {
					return aitask.ErrConflict
				}
				replacement = ref
			}
		}
		if replacement != nil {
			key := strings.TrimPrefix(*replacement, "new:")
			*replacement = ""
			if _, err := s.images(row.ID, c, false); err != nil {
				return aitask.ErrConflict
			}
			assets, err := aitask.Adopt(s.DB, t.ID, []string{key})
			if err != nil {
				return err
			}
			aid := assets[key]
			if err = s.Q.CoursewareAsset.Create(&model.CoursewareAsset{CoursewareID: row.ID, AttachmentID: aid}); err != nil {
				return err
			}
			*replacement = strconv.FormatUint(aid, 10)
		} else if _, err := s.images(row.ID, c, false); err != nil {
			return aitask.ErrConflict
		}
		raw, _ := json.Marshal(c)
		row.Content = string(raw)
		return nil
	}
	if in.Page != nil {
		if len(c.Pages) != 1 || c.Pages[0].Kind != in.Page.Kind {
			return aitask.ErrConflict
		}
		p := c.Pages[0]
		c = new(cw.Content)
		if json.Unmarshal([]byte(row.Content), &c) != nil {
			return aitask.ErrConflict
		}
		found := false
		for i, old := range c.Pages {
			if old.ID == in.Page.ID {
				p.Image = old.Image
				p.ID = old.ID
				c.Pages[i] = p
				found = true
				break
			}
		}
		if !found {
			return aitask.ErrConflict
		}
	} else {
		if !in.Settings.Auto && (c.Questions() != in.Settings.Questions || c.Passing != in.Settings.Passing || c.Title != row.Title) {
			return aitask.ErrConflict
		}
		if e := c.Validate(); e != nil {
			return aitask.ErrConflict
		}
		var refs []string
		for _, r := range c.Images() {
			if *r != "" {
				refs = append(refs, *r)
			}
		}
		if len(refs) > 8 || len(refs) > 0 && !in.Settings.Images && !in.Settings.SourceImages {
			return aitask.ErrConflict
		}
		assets, e := aitask.Adopt(s.DB, t.ID, refs)
		if e != nil {
			return e
		}
		for _, aid := range assets {
			if e = s.Q.CoursewareAsset.Create(&model.CoursewareAsset{CoursewareID: row.ID, AttachmentID: aid}); e != nil {
				return e
			}
		}
		for _, r := range c.Images() {
			if *r != "" {
				*r = strconv.FormatUint(assets[*r], 10)
			}
		}
	}
	if e := c.Validate(); e != nil {
		return aitask.ErrConflict
	}
	raw, _ := json.Marshal(c)
	row.Content = string(raw)
	return nil
}
