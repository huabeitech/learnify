package services

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/shared/agentapi"
	kind "learnify/shared/question/enums"
	gen "learnify/shared/questiongen"

	"github.com/google/uuid"
	"golang.org/x/net/html"
)

var QuestionKey = agentapi.ProjectSkill("question-generate")

const (
	maxStudioText      = 50000
	maxQuestions       = 100
	defaultStudioScore = 100
)

type studioSource struct {
	Size       int64  `json:"size,omitempty"`
	Name       string `json:"name"`
	Text       string `json:"text,omitempty"`
	Attachment uint64 `json:"attachment,omitempty"`
}

// Reuse the verified text snapshot on later turns. Retain visual inputs for
// pages which have no extractable text and require manual review.
func (s studioSource) needsFile() bool {
	return s.Attachment != 0 && (s.Text == "" || strings.Contains(s.Text, "\f"))
}

type studioInput struct {
	StudioRequest
	StudioDraft
	History     []StudioTurn   `json:"history,omitempty"`
	Sources     []studioSource `json:"sources,omitempty"`
	CourseBased bool           `json:"courseBased"`
	NewFrom     int            `json:"newFrom"`
}

type StudioRequest struct {
	Counts map[kind.QuestionKind]int `json:"counts,omitempty"`
	Total  int                       `json:"total,omitempty"`

	ID       uint64   `json:"id"`
	Revision int      `json:"revision"`
	Prompt   string   `json:"prompt"`
	Focus    string   `json:"focus"`
	Key      string   `json:"key"`
	Chapters []uint64 `json:"chapters"`
}

func (*questionService) chapterSource(s *Scope, id uint64) (studioSource, error) {
	q := s.Q.CourseChapter
	c := s.Q.Course
	row, e := q.Join(c, c.ID.EqCol(q.CourseID), c.OrganizationID.EqCol(q.OrganizationID)).
		Where(q.ID.Eq(id), q.IsDraft.Is(false), q.Kind.Eq("text"), c.Status.Eq(model.CourseStatusListed)).
		First()
	if e != nil || row.ContentHTML == nil {
		return studioSource{}, invalid("请选择已上架的图文章节")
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
		return studioSource{}, invalid("章节没有可用的文字")
	}
	return studioSource{Name: row.Title, Text: body}, nil
}

func (*questionService) Generate(
	s *Scope,
	req StudioRequest,
	files []Material,
) (uint64, error) {
	req.Prompt = strings.TrimSpace(req.Prompt)
	if uuid.Validate(req.Key) != nil || len(req.Chapters)+len(files) > maxMaterials ||
		utf8.RuneCountInString(req.Prompt) > 8000 ||
		req.Prompt == "" && len(files)+len(req.Chapters) == 0 {
		return 0, invalid("请输入出题要求或添加资料，最多 5 份资料、8000 字要求")
	}
	// Without a prompt there is no free-text override of the initial score.
	if req.ID == 0 && req.Prompt == "" && req.Total == 0 {
		req.Total = defaultStudioScore
	}
	in := studioInput{StudioRequest: req}
	var names []string
	digest, e := materials(files, &names)
	if e != nil {
		return 0, e
	}
	if err := req.checkLimits(); err != nil {
		return 0, err
	}
	task := &model.AITask{
		Kind: QuestionKey.Kind, Version: QuestionKey.Version, CreatedBy: s.User,
		BusinessType: "question_generation", RequestKey: req.Key,
		RequestHash: fmt.Sprintf("%x", sha256.Sum256([]byte(jsonText(req)+jsonText(names)+digest))),
		Deadline: time.Now().
			Add(time.Duration(config.Current().Agent.Limits().MaxMinutes) * time.Minute),
	}
	if old, err := aitask.FindRequest(s.DB, task); err == nil {
		return strconv.ParseUint(old.BusinessID, 10, 64)
	} else if !missing(err) {
		return 0, conflict("提交编号已被使用")
	}
	staged, e := stageMaterials(s, files)
	defer aitask.DiscardInputs(s.DB, staged)
	if e != nil {
		return 0, e
	}
	var id uint64
	e = s.Tx(func(tx *Scope) error {
		row, err := QuestionService.prepareStudio(tx, &in)
		if err != nil {
			return err
		}
		if len(in.Sources)+len(files) > maxMaterials {
			return invalid("本次对话累计最多 5 份资料")
		}
		in.NewFrom = len(in.Sources)
		for i, f := range files {
			aid, err := aitask.AcceptInput(tx.DB, s.User, f.Name, f.Data, staged[i].ID)
			if err != nil {
				return err
			}
			in.Sources = append(
				in.Sources,
				studioSource{Name: f.Name, Attachment: aid, Size: int64(len(f.Data))},
			)
		}
		var size int64
		var uploads []string
		for _, src := range in.Sources {
			if src.needsFile() {
				uploads = append(uploads, src.Name)
				size += src.Size
			}
		}
		if size > workspaceBytes() {
			return aitask.ErrLimit
		}
		caps := materialCapabilities(uploads)
		workers, err := aitask.Available(tx.DB, QuestionKey)
		if err != nil {
			return err
		}
		if !workers.Supports(caps...) {
			return conflict("暂无可处理该资料的 AI 出题服务，请检查 Agent 和模型配置")
		}
		task.RequiredCapabilities = aitask.JSONList(caps)
		task.Input = jsonText(in)
		if err = aitask.Create(tx.DB, task, workspaceBytes()); err != nil {
			return err
		}
		if task.BusinessID != "" {
			id, err = strconv.ParseUint(task.BusinessID, 10, 64)
			if err != nil {
				return err
			}
			return QuestionService.discardSources(tx, in.Sources[in.NewFrom:])
		}
		row.ActiveTaskID = &task.ID
		row.Status = "generating"
		row.ExpiresAt = importExpiry()
		g := tx.Q.QuestionGeneration
		if row.ID == 0 {
			if err = g.Create(row); err != nil {
				return err
			}
		} else if _, err = g.Where(g.ID.Eq(row.ID)).UpdateSimple(g.ActiveTaskID.Value(task.ID), g.Status.Value(row.Status), g.ExpiresAt.Value(row.ExpiresAt)); err != nil {
			return err
		}
		id = row.ID
		a := tx.Q.AITask
		if _, err = a.Where(a.ID.Eq(task.ID)).UpdateSimple(a.BusinessID.Value(strconv.FormatUint(id, 10))); err != nil {
			return err
		}
		space, err := aitask.Space(tx.DB, task.ID)
		if err != nil {
			return err
		}
		n := 0
		for _, src := range in.Sources {
			if !src.needsFile() {
				continue
			}
			n++
			if err = aitask.Reference(tx.DB, space.ID, src.Attachment, "inputs/"+strconv.Itoa(n)); err != nil {
				return err
			}
		}
		w := tx.Q.AIWorkspace
		if _, err = w.Where(w.ID.Eq(space.ID)).UpdateSimple(w.Used.Value(size)); err != nil {
			return err
		}
		for _, src := range in.Sources[in.NewFrom-len(req.Chapters) : in.NewFrom] {
			names = append(names, src.Name)
		}
		return tx.Q.QuestionGenerationTurn.Create(&model.QuestionGenerationTurn{
			GenerationID: id, Prompt: req.Prompt, Focus: req.Focus, Files: strings.Join(names, "、"), TaskID: &task.ID, Snapshot: "null",
		})
	})
	return id, e
}

func (req StudioRequest) checkLimits() error {
	count := 0
	for k, v := range req.Counts {
		if !kind.IsValidQuestionKind(string(k)) || v < 0 || v > maxQuestions {
			return invalid("请检查题型和题量")
		}
		count += v
	}
	if len(req.Counts) > 0 && (count < 1 || count > maxQuestions) || req.Total < 0 ||
		req.Total > 100000 ||
		req.Total > 0 && req.Total < count {
		return invalid("请检查题量和总分，每题至少 1 分")
	}
	return nil
}

func (*questionService) prepareStudio(
	s *Scope,
	in *studioInput,
) (*model.QuestionGeneration, error) {
	row := &model.QuestionGeneration{Title: "新试卷", CreatedBy: s.User, Sources: "[]"}
	if in.ID != 0 {
		var err error
		row, err = QuestionService.studioRow(s, in.ID, true)
		if err != nil {
			return nil, err
		}
		if err = checkStudio(row, in.Revision); err != nil {
			return nil, err
		}
		in.StudioDraft, err = QuestionService.studioDraft(s, row, row.Revision)
		if err != nil {
			return nil, err
		}
		if err = json.Unmarshal([]byte(row.Sources), &in.Sources); err != nil {
			return nil, err
		}
		t := s.Q.QuestionGenerationTurn
		turns, err := t.Where(t.GenerationID.Eq(row.ID)).
			Omit(t.Snapshot).
			Order(t.ID.Desc()).
			Limit(6).
			Find()
		if err != nil {
			return nil, err
		}
		slices.Reverse(turns)
		for _, v := range turns {
			in.History = append(
				in.History,
				StudioTurn{Prompt: v.Prompt, Reply: v.Reply, Focus: v.Focus},
			)
		}
	} else if in.Revision != 0 {
		return nil, invalid("无效的初始版本")
	}
	if in.Focus != "" &&
		!slices.ContainsFunc(in.Items, func(q gen.Item) bool { return q.Key == in.Focus }) {
		return nil, invalid("引用的题目不存在")
	}
	in.CourseBased = row.CourseBased || len(in.Chapters) > 0
	if len(in.Chapters) > 0 {
		if err := CheckPermission(s.DB, s.User, "course:manage"); err != nil {
			return nil, err
		}
		for _, id := range in.Chapters {
			src, err := QuestionService.chapterSource(s, id)
			if err != nil {
				return nil, err
			}
			in.Sources = append(in.Sources, src)
		}
	}
	if sourceLength(in.Sources) > maxStudioText {
		return nil, invalid("参考资料累计最多 5 万字")
	}
	return row, nil
}

func sourceLength(sources []studioSource) int {
	size := 0
	for _, s := range sources {
		size += utf8.RuneCountInString(s.Text)
	}
	return size
}

func (*questionService) discardSources(s *Scope, sources []studioSource) error {
	for _, src := range sources {
		if src.Attachment != 0 {
			if err := discardMaterial(s, src.Attachment); err != nil {
				return err
			}
		}
	}
	return nil
}

func (*questionService) Cancel(s *Scope, id uint64) error {
	row, err := QuestionService.studioRow(s, id, false)
	if err != nil {
		return err
	}
	if row.ActiveTaskID == nil {
		return conflict("没有正在执行的出题任务")
	}
	return (aitask.Registry{QuestionKey: QuestionTask()}).Cancel(s.DB, *row.ActiveTaskID, s.User)
}
