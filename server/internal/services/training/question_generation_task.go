package training

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/net/html"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/services"
	"learnify/server/internal/services/aitask"
	gen "learnify/shared/questiongen"
)

type StudioRequest struct {
	ID       uint64   `json:"id"`
	Revision int      `json:"revision"`
	Prompt   string   `json:"prompt"`
	Focus    string   `json:"focus"`
	Key      string   `json:"key"`
	Chapters []uint64 `json:"chapters"`
}

func (s *Service) chapterSource(id uint64) (gen.Source, error) {
	q := s.Q.CourseChapter
	c := s.Q.Course
	row, e := q.Join(c, c.ID.EqCol(q.CourseID), c.OrganizationID.EqCol(q.OrganizationID)).
		Where(q.ID.Eq(id), q.IsDraft.Is(false), q.Kind.Eq("text"), c.Status.Eq(model.CourseStatusListed)).
		First()
	if e != nil || row.ContentHTML == nil {
		return gen.Source{}, invalid("请选择已上架的图文章节")
	}
	tokens := html.NewTokenizer(strings.NewReader(*row.ContentHTML))
	var parts []string
	for t := tokens.Next(); t != html.ErrorToken; t = tokens.Next() {
		if t == html.TextToken {
			parts = append(parts, string(tokens.Text()))
		}
	}
	body := strings.TrimSpace(strings.Join(parts, "\n"))
	if body == "" {
		return gen.Source{}, invalid("章节没有可用的文字")
	}
	return gen.Source{Name: row.Title, Text: body}, nil
}

func (s *Service) GenerateQuestions(req StudioRequest, files []Material) (uint64, error) {
	req.Prompt = strings.TrimSpace(req.Prompt)
	if uuid.Validate(req.Key) != nil || len(req.Chapters)+len(files) > 5 ||
		utf8.RuneCountInString(req.Prompt) > 8000 ||
		req.Prompt == "" && len(files)+len(req.Chapters) == 0 {
		return 0, invalid("请输入出题要求或添加资料，最多 5 份资料、8000 字要求")
	}
	in := gen.Input{Prompt: req.Prompt, Focus: req.Focus, Revision: req.Revision}
	digest, e := materials(files, &in.Files)
	if e != nil {
		return 0, e
	}
	caps := []string{"text"}
	for _, f := range files {
		switch strings.ToLower(filepath.Ext(f.Name)) {
		case ".txt":
		case ".pdf":
			caps = append(caps, "pdf")
		case ".docx":
			caps = append(caps, "docx", "pdf")
		default:
			return 0, invalid("请上传 PDF、DOCX 或 TXT")
		}
	}
	task := &model.AITask{
		Kind:         gen.Key.Kind,
		Version:      gen.Key.Version,
		CreatedBy:    s.User,
		BusinessType: "question_generation",
		RequestKey:   req.Key,
		RequestHash: fmt.Sprintf(
			"%x",
			sha256.Sum256([]byte(jsonText(req)+jsonText(in.Files)+digest)),
		),
		RequiredCapabilities: aitask.JSONList(caps),
		Deadline:             time.Now().Add(30 * time.Minute),
	}
	if old, err := aitask.FindRequest(s.DB, task); err == nil {
		return strconv.ParseUint(old.BusinessID, 10, 64)
	} else if !missing(err) {
		return 0, conflict("提交编号已被使用")
	}
	workers, e := aitask.Available(s.DB, gen.Key)
	if e != nil {
		return 0, e
	}
	if !aitask.CanHandle(workers, task.RequiredCapabilities) {
		return 0, conflict("暂无可用的 AI 出题服务，请检查 Agent 版本和模型配置")
	}
	staged, e := s.stageMaterials(files)
	defer aitask.DiscardInputs(s.DB, staged)
	if e != nil {
		return 0, e
	}
	var id uint64
	e = s.Tx(func(tx *Service) error {
		g := tx.Q.QuestionGeneration
		row := &model.QuestionGeneration{
			Title:     "新试卷",
			CreatedBy: s.User,
			Sources:   "[]",
			Status:    "generating",
			ExpiresAt: importExpiry(),
		}
		if req.ID != 0 {
			var err error
			row, err = tx.studioRow(req.ID, true)
			if err != nil {
				return err
			}
			if err = checkStudio(row, req.Revision); err != nil {
				return err
			}
			draft, err := tx.studioDraft(row, row.Revision)
			if err != nil {
				return err
			}
			in.Items = draft.Items
			if err = json.Unmarshal([]byte(row.Sources), &in.Sources); err != nil {
				return err
			}
			t := tx.Q.QuestionGenerationTurn
			turns, err := t.Where(t.GenerationID.Eq(row.ID)).
				Select(t.Prompt, t.Reply).
				Order(t.ID.Desc()).
				Limit(6).
				Find()
			if err != nil {
				return err
			}
			slices.Reverse(turns)
			for _, a := range turns {
				in.History = append(in.History, a.Prompt+"\n"+a.Reply)
			}
		} else if req.Revision != 0 {
			return invalid("无效的初始版本")
		}
		if in.Focus != "" &&
			!slices.ContainsFunc(in.Items, func(q gen.Item) bool { return q.Key == in.Focus }) {
			return invalid("引用的题目不存在")
		}
		if len(req.Chapters) > 0 {
			if err := services.CheckImportPermission(tx.DB, s.User, "course:manage"); err != nil {
				return err
			}
			row.CourseBased = true
			for _, chapter := range req.Chapters {
				ref, err := tx.chapterSource(chapter)
				if err != nil {
					return err
				}
				in.Sources = append(in.Sources, ref)
			}
		}
		size := 0
		for _, ref := range in.Sources {
			size += utf8.RuneCountInString(ref.Text)
		}
		if size > 50000 || len(in.Sources)+len(files) > 5 {
			return invalid("本次对话累计最多 5 份资料、5 万字")
		}
		in.CourseBased = row.CourseBased
		task.Input = jsonText(in)
		if err := aitask.Create(tx.DB, task, workspaceBytes()); err != nil {
			return err
		}
		if task.BusinessID != "" {
			var err error
			id, err = strconv.ParseUint(task.BusinessID, 10, 64)
			return err
		}
		row.ActiveTaskID = &task.ID
		row.Status = "generating"
		row.ExpiresAt = importExpiry()
		if req.ID == 0 {
			if err := g.Create(row); err != nil {
				return err
			}
		} else if _, err := g.Where(g.ID.Eq(row.ID)).Updates(row); err != nil {
			return err
		}
		id = row.ID
		a := tx.Q.AITask
		if _, err := a.Where(a.ID.Eq(task.ID)).UpdateSimple(a.BusinessID.Value(strconv.FormatUint(id, 10))); err != nil {
			return err
		}
		space, err := aitask.Space(tx.DB, task.ID)
		if err != nil {
			return err
		}
		f := tx.Q.AIWorkspaceFile
		var used int64
		for i, file := range staged {
			used += file.Size
			if used > space.Quota {
				return aitask.ErrLimit
			}
			result, err := f.Where(f.ID.Eq(file.ID), f.WorkspaceID.Eq(0), f.Status.Eq("pending")).
				UpdateSimple(f.WorkspaceID.Value(space.ID), f.Path.Value("inputs/"+strconv.Itoa(i+1)), f.Status.Value("ready"))
			if err != nil {
				return err
			}
			if result.RowsAffected != 1 {
				return aitask.ErrConflict
			}
		}
		w := tx.Q.AIWorkspace
		if _, err = w.Where(w.ID.Eq(space.ID)).UpdateSimple(w.Used.Value(used)); err != nil {
			return err
		}
		names := slices.Clone(in.Files)
		for _, src := range in.Sources[len(in.Sources)-len(req.Chapters):] {
			names = append(names, src.Name)
		}
		return tx.Q.QuestionGenerationTurn.Create(
			&model.QuestionGenerationTurn{
				GenerationID: id,
				Prompt:       req.Prompt,
				Focus:        req.Focus,
				Files:        strings.Join(names, "、"),
				TaskID:       &task.ID,
				Snapshot:     "null",
			},
		)
	})
	return id, e
}

func QuestionTask() aitask.Definition {
	return aitask.Definition{Authorize: func(db *gorm.DB, t *model.AITask) error {
		if e := services.CheckImportPermission(db, t.CreatedBy, "training:content"); e != nil {
			return e
		}
		var in gen.Input
		if json.Unmarshal([]byte(t.Input), &in) != nil {
			return aitask.ErrConflict
		}
		if in.CourseBased {
			return services.CheckImportPermission(db, t.CreatedBy, "course:manage")
		}
		return nil
	}, Commit: func(db *gorm.DB, t *model.AITask, data json.RawMessage) error {
		var in gen.Input
		var r gen.Result
		if len(data) > 2<<20 || json.Unmarshal([]byte(t.Input), &in) != nil ||
			json.Unmarshal(data, &r) != nil ||
			r.Validate(in) != nil {
			return aitask.ErrConflict
		}
		// Reserve space for the title and envelope in the version snapshot.
		if r.Mode != "answer" && len(jsonText(mergeStudio(in, r))) > (1<<20)-1024 {
			return aitask.ErrLimit
		}
		a := New(db, t.CreatedBy).Q.AITask
		_, e := a.Where(a.ID.Eq(t.ID)).UpdateSimple(a.Result.Value(string(data)))
		return e
	}, Project: projectQuestions}
}

func mergeStudio(in gen.Input, r gen.Result) []gen.Item {
	items := slices.Clone(in.Items)
	if r.Mode == "replace" {
		items = nil
	}
	for _, it := range r.Items {
		it.Manual = false
		if len(r.Sources) == 0 {
			it.Source = 0
			it.Quote = ""
		} else if !it.HasEvidence(r.Sources) {
			it.Issue = "未找到对应原文，请核对依据"
			it.Quote = ""
			it.Source = 0
		}
		if slices.ContainsFunc(items, func(q gen.Item) bool {
			return (r.Mode != "edit" || q.Key != it.Key) &&
				strings.TrimSpace(q.Stem) == strings.TrimSpace(it.Stem)
		}) {
			it.Issue = "题干与已有题目相同"
		}
		it.Excluded = it.Issue != ""
		if r.Mode == "edit" {
			for j, old := range items {
				if old.Key == it.Key {
					it.Excluded = it.Excluded || old.Excluded
					items[j] = it
					break
				}
			}
		} else {
			it.Key = uuid.NewString()
			items = append(items, it)
		}
	}
	return items
}

func projectQuestions(db *gorm.DB, t *model.AITask, o aitask.Outcome) (time.Time, error) {
	if t.Status == "running" || t.Status == "queued" {
		return t.Deadline, nil
	}
	s := New(db, t.CreatedBy)
	g := s.Q.QuestionGeneration
	row, e := g.Clauses(lock).Where(g.ActiveTaskID.Eq(t.ID), g.CreatedBy.Eq(t.CreatedBy)).First()
	if e != nil {
		return time.Time{}, e
	}
	a := s.Q.QuestionGenerationTurn
	turn, e := a.Where(a.GenerationID.Eq(row.ID), a.TaskID.Eq(t.ID)).First()
	if e != nil {
		return time.Time{}, e
	}
	var in gen.Input
	var r gen.Result
	row.Status = "failed"
	turn.Reply = o.Message
	if t.Status == "succeeded" && json.Unmarshal([]byte(t.Input), &in) == nil &&
		in.Revision == row.Revision &&
		json.Unmarshal([]byte(t.Result), &r) == nil &&
		r.Validate(in) == nil {
		row.Status = "review"
		turn.Reply = r.Reply
		for i, item := range in.Items {
			turn.Reply = strings.ReplaceAll(turn.Reply, item.Key, fmt.Sprintf("第%d题", i+1))
		}
		if len([]rune(r.Title)) <= 120 && strings.TrimSpace(r.Title) != "" && row.Revision == 0 {
			row.Title = r.Title
		}
		row.Sources = jsonText(r.Sources)
		if r.Mode != "answer" {
			draft := StudioDraft{Title: row.Title, Items: mergeStudio(in, r)}
			if e = s.saveStudio(row, draft, turn); e != nil {
				return time.Time{}, e
			}
		}
	} else if turn.Reply == "" {
		turn.Reply = "生成中断，原试卷已保留，请重试"
	}
	// The durable copy lives in the studio and follows its retention policy.
	t.Result = "{}"
	if _, e = a.Where(a.ID.Eq(turn.ID)).Updates(turn); e != nil {
		return time.Time{}, e
	}
	_, e = g.Where(g.ID.Eq(row.ID)).
		UpdateSimple(g.ActiveTaskID.Null(), g.Status.Value(row.Status), g.Title.Value(row.Title), g.Revision.Value(row.Revision), g.Sources.Value(row.Sources), g.ExpiresAt.Value(importExpiry()))
	return time.Now(), e
}
