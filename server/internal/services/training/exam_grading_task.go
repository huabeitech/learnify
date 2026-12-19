package training

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/services/aitask"
	"learnify/shared/agentapi"
	"learnify/shared/examgrading"
	questioncontent "learnify/shared/question/content"
)

var ExamGradeKey = examgrading.Key

// Store references instead of copying an entire paper or learner responses into the queue.
// Only individual evaluations have a paper item. Solving a question never reads a response.
type gradeRequest struct {
	Source uint64 `json:"source"`
	Item   uint64 `json:"item,omitempty"`
	Rubric string `json:"rubric,omitempty"`
}

func gradeInput(tx *gorm.DB, t *model.AITask) (examgrading.Input, error) {
	var ref gradeRequest
	var in examgrading.Input
	if err := json.Unmarshal([]byte(t.Input), &ref); err != nil {
		return in, err
	}
	q := repositories.Use(tx)
	f := q.ExamSourceQuestion
	row, err := f.Where(f.ExamID.Eq(t.BusinessID), f.ID.Eq(ref.Source)).First()
	if err != nil {
		return in, err
	}
	var question dto.ExamQuestionContent
	if err = json.Unmarshal([]byte(row.QuestionContent), &question); err != nil {
		return in, err
	}
	in = examgrading.Input{
		Kind:        question.Kind,
		Stem:        question.Stem,
		Known:       question.AnswerKey,
		Notes:       question.GradingNotes,
		Explanation: question.Explanation,
		BlankIDs:    question.BlankIDs,
		Rubric:      ref.Rubric,
	}
	for _, opt := range question.Options {
		if in.Options == nil {
			in.Options = make(map[uint64]questioncontent.Document)
		}
		in.Options[opt.ID] = opt.Content
	}
	if ref.Item != 0 {
		i := q.ExamPaperItem
		item, err := i.Where(i.ID.Eq(ref.Item), i.SourceQuestionID.Eq(ref.Source)).First()
		if err != nil {
			return in, err
		}
		if !answered(item.Answer) {
			return in, aitask.ErrConflict
		}
		in.Points = item.Points
		in.Response = item.Answer
	}
	return in, nil
}

// A task can serve several attempts. Stop reserving calls after the last
// outstanding copy is taken over by a reviewer.
func needsGrade(tx *gorm.DB, t *model.AITask) error {
	var ref gradeRequest
	if err := json.Unmarshal([]byte(t.Input), &ref); err != nil {
		return err
	}
	q := repositories.Use(tx)
	i, a := q.ExamPaperItem, q.ExamAttempt
	pending := i.Select(i.ID).
		Join(a, a.ExamPaperID.EqCol(i.ExamPaperID), a.OrganizationID.EqCol(i.OrganizationID)).
		Where(a.ExamID.Eq(t.BusinessID), a.GradingState.Eq(gradeRunning), i.SourceQuestionID.Eq(ref.Source), i.GradeSource.Eq(""), i.ReviewReason.Eq(""))
	if ref.Item != 0 {
		original, err := i.Where(i.ID.Eq(ref.Item), i.SourceQuestionID.Eq(ref.Source)).First()
		if err != nil {
			return err
		}
		pending = pending.Where(i.Points.Eq(original.Points), i.Answer.Eq(original.Answer))
	}
	_, err := pending.Take()
	if missing(err) {
		return aitask.ErrConflict
	}
	return err
}

func ExamGradeTask() aitask.Definition {
	return aitask.Definition{
		Authorize: func(tx *gorm.DB, t *model.AITask) error {
			e := repositories.Use(tx).Exam
			if _, err := e.Where(e.ID.Eq(t.BusinessID), e.AIGrading.Is(true), e.PublishedBy.Eq(t.CreatedBy)).First(); err != nil {
				return err
			}
			return services.CheckImportPermission(tx, t.CreatedBy, "exam:manage")
		},
		ReserveModel: func(tx *gorm.DB, t *model.AITask) error {
			if err := needsGrade(tx, t); err != nil {
				return err
			}
			e := repositories.Use(tx).Exam
			result, err := e.Where(e.ID.Eq(t.BusinessID), e.AIGrading.Is(true), e.GradingCalls.Lt(config.Current().Agent.Limits().MaxExamCalls)).
				UpdateSimple(e.GradingCalls.Add(1))
			if err != nil {
				return err
			}
			if result.RowsAffected != 1 {
				return aitask.ErrLimit
			}
			return nil
		},
		Input: func(tx *gorm.DB, t *model.AITask) (json.RawMessage, error) {
			if t.Result != "{}" {
				return json.RawMessage(`{"completed":true}`), nil
			}
			in, err := gradeInput(tx, t)
			if err != nil {
				return nil, err
			}
			refs := append(in.Stem.ImageIDs(), in.Known.Reference.ImageIDs()...)
			refs = append(refs, in.Notes.ImageIDs()...)
			refs = append(refs, in.Explanation.ImageIDs()...)
			for _, opt := range in.Options {
				refs = append(refs, opt.ImageIDs()...)
			}
			for _, id := range refs {
				if in.Images[id] != "" {
					continue
				}
				imgs, err := renders.PublishedImages(tx.Statement.Context, []string{id})
				if err != nil || imgs[id] == "" {
					return json.RawMessage(`{"unavailable":true}`), nil
				}
				if in.Images == nil {
					in.Images = map[string]string{}
				}
				in.Images[id] = imgs[id]
			}
			data, err := json.Marshal(in)
			if len(data) > agentapi.MaxInput-4096 {
				return json.RawMessage(`{"unavailable":true}`), nil
			}
			return data, err
		},
		SingleResult: func(tx *gorm.DB, t *model.AITask, payload json.RawMessage) error {
			var out examgrading.Result
			if len(payload) > 65536 || json.Unmarshal(payload, &out) != nil {
				return aitask.ErrConflict
			}
			in, err := gradeInput(tx, t)
			if err != nil {
				return err
			}
			if err := out.Validate(in); err != nil {
				return aitask.ErrConflict
			}
			return nil
		},
	}
}

// One reference per source for solutions, one per distinct submission for semantic grading.
// The database request key also deduplicates simultaneous submissions and retried jobs.
func (s *Service) gradeJob(
	exam *model.Exam,
	item *model.ExamPaperItem,
	evaluate bool,
	rubric string, standard *dto.ExamStandard,
) (*examgrading.Result, error) {
	ref := gradeRequest{Source: item.SourceQuestionID}
	key := fmt.Sprintf("solve/%d", ref.Source)
	if evaluate {
		ref.Item = item.ID
		ref.Rubric = rubric
		hash := sha256.Sum256([]byte(examJSON(item.Answer)))
		key = fmt.Sprintf("grade/%d/%d/%x", ref.Source, item.Points, hash)
	}
	if standard != nil {
		hash := sha256.Sum256([]byte(examJSON(standard)))
		key += fmt.Sprintf("/%x", hash[:12])
		ref.Rubric = "阅卷人核定标准：" + standard.Text
	}
	t := &model.AITask{
		CreatedBy:    *exam.PublishedBy,
		Kind:         ExamGradeKey.Kind,
		Version:      ExamGradeKey.Version,
		RequestKey:   key,
		RequestHash:  key,
		BusinessType: "exam",
		BusinessID:   exam.ID,
		Input:        examJSON(ref),
		Deadline: time.Now().
			Add(time.Duration(config.Current().Agent.Limits().MaxMinutes) * time.Minute),
	}
	prev, err := aitask.FindRequest(s.DB, t)
	if missing(err) {
		if exam.GradingCalls >= config.Current().Agent.Limits().MaxExamCalls {
			return &examgrading.Result{Review: "本场考试已达到 AI 调用上限，请人工评阅"}, nil
		}
		if err = aitask.Create(s.DB, t, 0); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		t = prev
	}
	if t.BusinessID != exam.ID {
		return nil, aitask.ErrConflict
	}
	if t.Result != "{}" {
		var out examgrading.Result
		if err = json.Unmarshal([]byte(t.Result), &out); err != nil {
			return nil, err
		}
		return &out, nil
	}
	if t.Status == "failed" || t.Status == "cancelled" || !t.Deadline.After(time.Now()) {
		return &examgrading.Result{Review: "AI 未能完成评阅，请人工核实"}, nil
	}
	return nil, nil
}
