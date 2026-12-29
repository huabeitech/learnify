package services

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/shared/agentapi"
	cw "learnify/shared/courseware"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var CoursewareKey = agentapi.ProjectSkill("courseware")

const coursewareReady = "ready"

func (*coursewareService) Start(
	s *Scope,
	id uint64, keep []uint64,
	prompt string,
	files []dto.UploadFile,
	key string,
) (uint64, error) {
	sources, previous, e := CoursewareService.retainedSources(s, id, keep)
	if e != nil {
		return 0, e
	}
	if len(sources)+len(files) > maxMaterials {
		return 0, invalid("请提供最多五份参考资料")
	}
	var in cw.Input
	for _, source := range sources {
		in.Files = append(in.Files, source.Name)
	}
	digest, e := materials(files, &in.Files)
	if e != nil {
		return 0, e
	}
	prompt = strings.TrimSpace(prompt)
	if prompt == "" && len(in.Files) == 0 {
		return 0, invalid("请描述课件需求或添加参考资料")
	}
	title := prompt
	if title == "" {
		title = in.Files[0]
		prompt = "根据上传资料制作培训课程"
	}
	runes := []rune(title)
	settings := cw.Settings{Title: string(runes[:min(80, len(runes))]), Prompt: prompt}
	if e := settings.Validate(); e != nil {
		return 0, invalid(e.Error())
	}
	in.Settings = settings
	if previous != nil {
		var original cw.Settings
		if err := json.Unmarshal([]byte(previous.Settings), &original); err != nil {
			return 0, err
		}
		in.History = []cw.Turn{
			{Prompt: original.Prompt, Intent: cw.Answer, Reply: previous.Activity},
		}
		in.Settings = original
		in.Instruction = prompt
	}
	task, e := CoursewareService.generationTask(
		s,
		in,
		key,
		fmt.Sprintf("%d/%v/%s", id, keep, digest),
	)
	if e != nil {
		return 0, e
	}
	if task.ID != 0 {
		return strconv.ParseUint(task.BusinessID, 10, 64)
	}
	staged, e := stageMaterials(s, files)
	defer aitask.DiscardInputs(s.DB, staged)
	if e != nil {
		return 0, e
	}
	e = s.Tx(func(tx *Scope) error {
		if e := aitask.Create(tx.DB, task, workspaceBytes()); e != nil {
			return e
		}
		if task.BusinessID != "" {
			var err error
			id, err = strconv.ParseUint(task.BusinessID, 10, 64)
			return err
		}
		b, _ := json.Marshal(settings)
		q := tx.Q.Courseware
		if id == 0 {
			row := model.Courseware{
				Title:     settings.Title,
				Settings:  string(b),
				Content:   "{}",
				Status:    "queued",
				Activity:  "正在排队",
				CreatedBy: s.User,
				AITaskID:  task.ID,
			}
			if e := q.Create(&row); e != nil {
				return e
			}
			id = row.ID
		} else {
			row, e := CoursewareService.ownedCourseware(tx, id, true)
			if e != nil {
				return e
			}
			if row.AITaskID != previous.AITaskID || row.Revision != 0 || (row.Status != "failed" && row.Status != "cancelled") {
				return conflict("生成状态已变化，请刷新后重试")
			}
			if e = CoursewareService.remember(tx, id, in.History[0], ""); e != nil {
				return e
			}
			if e = CoursewareService.discardCoursewareSources(tx, id, keep); e != nil {
				return e
			}
			if _, e = q.Where(q.ID.Eq(id)).UpdateSimple(q.Status.Value("queued"), q.Activity.Value("正在排队"), q.Progress.Value(0), q.AITaskID.Value(task.ID)); e != nil {
				return e
			}
		}
		a := tx.Q.AITask
		if _, e := a.Where(a.ID.Eq(task.ID)).UpdateSimple(a.BusinessID.Value(strconv.FormatUint(id, 10))); e != nil {
			return e
		}
		space, e := aitask.Space(tx.DB, task.ID)
		if e != nil {
			return e
		}
		for i, source := range sources {
			if e = aitask.Reference(tx.DB, space.ID, source.attachmentID, "inputs/"+strconv.Itoa(i+1)); e != nil {
				return e
			}
		}
		for i, f := range files {
			if e = CoursewareService.attachSource(tx, id, space.ID, len(sources)+i+1, f, staged[i].ID); e != nil {
				return e
			}
		}
		return nil
	})
	return id, e
}

func (*coursewareService) attachSource(
	s *Scope,
	id, space uint64,
	index int,
	f dto.UploadFile,
	staged uint64,
) error {
	aid, e := aitask.AcceptInput(s.DB, s.User, f.Name, f.Data, staged)
	if e != nil {
		return e
	}
	if e = s.Q.CoursewareAsset.Create(&model.CoursewareAsset{CoursewareID: id, AttachmentID: aid}); e != nil {
		return e
	}
	return aitask.Reference(s.DB, space, aid, "inputs/"+strconv.Itoa(index))
}

func workspaceBytes() int64 { return int64(config.Current().Agent.Limits().WorkspaceMiB) << 20 }

func (*coursewareService) generationTask(
	s *Scope,
	in cw.Input,
	key, salt string,
) (*model.AITask, error) {
	if uuid.Validate(key) != nil {
		return nil, invalid("请求编号无效")
	}
	b, _ := json.Marshal(in)
	caps := materialCapabilities(append(in.Files, in.Attachments...))
	task := &model.AITask{
		Kind:                 CoursewareKey.Kind,
		Version:              CoursewareKey.Version,
		CreatedBy:            s.User,
		BusinessType:         "courseware",
		RequestKey:           key,
		RequestHash:          fmt.Sprintf("%x", sha256.Sum256(append(b, salt...))),
		Input:                string(b),
		RequiredCapabilities: aitask.JSONList(caps),
		Deadline: time.Now().
			Add(time.Duration(config.Current().Agent.Limits().MaxMinutes) * time.Minute),
	}
	old, e := aitask.FindRequest(s.DB, task)
	if e == nil {
		return old, nil
	}
	if !missing(e) {
		return nil, e
	}
	workers, e := aitask.Available(s.DB, CoursewareKey)
	if e != nil {
		return nil, e
	}
	if !workers.Supports(caps...) {
		return nil, conflict("没有可处理该资料的课件生成服务，请检查 Agent 和模型配置")
	}
	return task, nil
}

func CoursewareTask() aitask.Definition {
	return aitask.Definition{
		Authorize: func(tx *gorm.DB, t *model.AITask) error {
			return CheckPermission(tx, t.CreatedBy, constant.PermissionCourseManage)
		},
		Input:   projectInput,
		Preview: previewCourseware,
		Commit:  commitCourseware,
		Project: projectCourseware,
	}
}

func commitCourseware(db *gorm.DB, t *model.AITask, data json.RawMessage) error {
	var batch agentapi.ProjectUpdate
	if len(data) > agentapi.MaxCheckpoint || json.Unmarshal(data, &batch) != nil ||
		batch.Progress < 0 ||
		batch.Progress > 100 ||
		len(batch.Activity) > 300 {
		return aitask.ErrConflict
	}
	s := NewScope(db, t.CreatedBy)
	q := s.Q.Courseware
	result, err := q.Where(q.AITaskID.Eq(t.ID), q.CreatedBy.Eq(t.CreatedBy), q.Status.Eq("running")).
		UpdateSimple(q.Activity.Value(batch.Activity), q.Progress.Value(batch.Progress))
	if err != nil {
		return err
	}
	if result.RowsAffected != 1 {
		return aitask.ErrLease
	}

	if batch.Candidate == nil {
		return nil
	}
	var in cw.Input
	if json.Unmarshal([]byte(t.Input), &in) != nil {
		return aitask.ErrConflict
	}
	u, err := coursewareResult(in, batch)
	if err != nil {
		return err
	}
	data, err = json.Marshal(u)
	if err != nil {
		return err
	}
	a := s.Q.AITask
	_, err = a.Where(a.ID.Eq(t.ID)).UpdateSimple(a.Result.Value(string(data)))
	return err
}

func interruptedDraft(t *model.AITask) (cw.Input, cw.Update, bool) {
	var in cw.Input
	var draft cw.Update
	ok := t.Status == model.AIFailed && t.ErrorCode == model.AIExecution &&
		json.Unmarshal([]byte(t.Input), &in) == nil &&
		json.Unmarshal([]byte(t.Result), &draft) == nil &&
		draft.Content != nil && !draft.Content.Verified() && draft.Acceptable(in)
	return in, draft, ok
}

func projectCourseware(db *gorm.DB, t *model.AITask, o aitask.Outcome) (time.Time, error) {
	s := NewScope(db, t.CreatedBy)
	q := s.Q.Courseware
	row, e := q.Clauses(lock).Where(q.AITaskID.Eq(t.ID), q.CreatedBy.Eq(t.CreatedBy)).First()
	if e != nil {
		return time.Time{}, e
	}
	until := t.Deadline
	row.Status = string(t.Status)
	switch t.Status {
	case model.AIQueued:
		row.Activity = "正在排队"
	case model.AIRunning:
		row.Activity = "正在处理请求"
	case model.AISucceeded:
		var in cw.Input
		var u cw.Update
		if json.Unmarshal([]byte(t.Input), &in) != nil ||
			json.Unmarshal([]byte(t.Result), &u) != nil ||
			!u.Acceptable(in) || u.Progress != 100 {
			row.Status = "failed"
			row.Activity = "课件内容校验失败，请重试"
			t.Status = model.AIFailed
			t.ErrorCode = model.AIExecution
			until = time.Now().Add(24 * time.Hour)
		} else {
			if e = CoursewareService.applyCoursewareResult(s, row, in, u); e != nil {
				return time.Time{}, e
			}
			until = time.Now()
		}
	case model.AIFailed, model.AICancelled:
		// A later model error must not throw away the last fully rendered, failed trial.
		if in, draft, ok := interruptedDraft(t); ok {
			if e = CoursewareService.applyCoursewareResult(s, row, in, draft); e != nil {
				return time.Time{}, e
			}
			until = time.Now()
			break
		}
		row.Activity = o.Message
		if row.Activity == "" {
			row.Activity = "生成未完成，请重试"
		}
		until = time.Now().Add(24 * time.Hour)
	}
	// Keep an interrupted follow-up in the conversation so the next message
	// can refer to it. The first failed request still permits replacing inputs.
	if row.Status == "cancelled" || row.Status == "failed" {
		var in cw.Input
		if row.Status == "cancelled" {
			row.Activity = "已停止生成"
		}
		if json.Unmarshal([]byte(t.Input), &in) == nil && len(in.History) > 0 {
			turn := cw.Turn{
				Prompt: in.Instruction,
				Files:  in.Attachments,
				Intent: cw.Answer,
				Reply:  row.Activity,
			}
			if e = CoursewareService.remember(s, row.ID, turn, ""); e != nil {
				return time.Time{}, e
			}
			row.Status = coursewareReady
		}
	}
	_, e = q.Where(q.ID.Eq(row.ID)).
		UpdateSimple(q.Title.Value(row.Title), q.Status.Value(row.Status), q.Activity.Value(row.Activity), q.Progress.Value(row.Progress), q.Revision.Value(row.Revision), q.Content.Value(row.Content))
	return until, e
}
