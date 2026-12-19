package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/shared/agentapi"
	"learnify/shared/examgrading"

	"github.com/google/uuid"
)

func gradeCheck(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func submitChoice(
	t *testing.T,
	f examTestSetup,
	id string,
	no int,
	answer bool,
) (dto.ExamAttemptDetail, uint64) {
	t.Helper()
	gradeCheck(t, f.svc.StartLearnerExam(id, no))
	data, err := f.svc.LearnerExam(id)
	gradeCheck(t, err)
	p := data.Active
	item := p.Items[0]
	option := item.Options[0].ID
	if answer {
		_, err = f.svc.SaveLearnerExamAnswer(
			id,
			p.ID,
			item.ID,
			dto.LearnerExamAnswer{Answer: &dto.Answer{OptionIDs: []uint64{option}}},
		)
		gradeCheck(t, err)
	}
	gradeCheck(t, f.svc.SubmitLearnerExam(id, p.ID))
	gradeCheck(t, f.svc.SubmitLearnerExam(id, p.ID))
	detail, err := f.grader.ExamAttemptDetail(id, p.ID)
	gradeCheck(t, err)
	return detail, option
}

func removeChoiceKey(t *testing.T, f examTestSetup) {
	q := f.svc.Q.Question
	row, err := q.First()
	gradeCheck(t, err)
	_, err = q.Where(q.ID.Eq(row.ID)).UpdateSimple(q.AnswerKey.Value(dto.AnswerKey{}))
	gradeCheck(t, err)
}

func TestExamGradingOptIn(t *testing.T) {
	f := newExamTestSetup(t)
	f.input.Publish = true
	f.input.Rule.AIGrading = true
	id, err := f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d, _ := submitChoice(t, f, id, 1, true)
	if d.GradingState != "done" || d.Items[0].GradeSource != "rule" || d.Score == nil ||
		*d.Score != 2 {
		t.Fatalf("keyed choice %+v", d)
	}
	removeChoiceKey(t, f)
	id, err = f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d, _ = submitChoice(t, f, id, 1, false)
	if d.Score == nil || *d.Score != 0 || d.Items[0].GradeSource != "rule" {
		t.Fatal(d)
	}
	f.input.Rule.AIGrading = false
	id, err = f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d, _ = submitChoice(t, f, id, 1, true)
	if d.Score == nil || *d.Score != 2 || d.GradingState != "" || d.Items[0].GradeSource != "" {
		t.Fatalf("legacy unkeyed choice %+v", d)
	}
	f.input.Rule.Config.Groups[0].PointsPerQuestion = 0
	if _, err = f.svc.SaveExam("", f.input); err == nil {
		t.Fatal("legacy exam accepted unscored questions")
	}
	gradeCheck(t, training.ProcessExamGrading(context.Background(), f.db))
	count, err := f.svc.Q.AITask.Count()
	gradeCheck(t, err)
	if count != 0 {
		t.Fatalf("created %d unnecessary jobs", count)
	}
}

func TestAIExamGradingEndToEnd(t *testing.T) {
	for _, manual := range []bool{false, true} {
		t.Run(fmt.Sprintf("manual=%v", manual), func(t *testing.T) {
			f := newExamTestSetup(t)
			removeChoiceKey(t, f)
			f.input.Publish = true
			f.input.Rule.AIGrading = true
			f.input.Rule.Config.Groups[0].PointsPerQuestion = 0
			f.input.PassScore = nil
			id, err := f.svc.SaveExam("", f.input)
			gradeCheck(t, err)
			d, option := submitChoice(t, f, id, 1, true)
			if d.GradingState != "running" || d.Score != nil {
				t.Fatal(d)
			}
			reg := aitask.Registry{training.ExamGradeKey: training.ExamGradeTask()}
			worker := agentapi.Worker{
				ID:        uuid.NewString(),
				Agents:    []agentapi.Key{training.ExamGradeKey},
				StartedAt: time.Now(),
				Capacity:  1,
				Status:    "ready",
			}
			gradeCheck(t, reg.Report(f.db, worker, true))
			tick := func() {
				a := f.svc.Q.ExamAttempt
				_, err := a.Where(a.ExamID.Eq(id), a.GradingState.Eq("running")).
					UpdateSimple(a.GradingNextAt.Value(time.Now().Add(-time.Second)))
				gradeCheck(t, err)
				gradeCheck(t, training.ProcessExamGrading(context.Background(), f.db))
			}
			tick()
			task, err := reg.Claim(f.db, worker.ID, uuid.NewString())
			gradeCheck(t, err)
			if task == nil {
				t.Fatal("missing task")
			}
			var in examgrading.Input
			gradeCheck(t, json.Unmarshal(task.Input, &in))
			if in.Response != nil || len(in.Options) != 2 || len(in.Known.OptionIDs) != 0 {
				t.Fatal("solution received an answer", in)
			}
			rt, err := reg.Resolve(f.db, task.ID, worker.ID, task.LeaseToken)
			gradeCheck(t, err)
			cfg := config.Current()
			cfg.Agent.MaxExamCalls = 1
			config.SetCurrent(&cfg)
			_, err = rt.Apply(uuid.NewString(), agentapi.Reserve{Model: "test"})
			gradeCheck(t, err)
			if _, err = rt.Apply(uuid.NewString(), agentapi.Reserve{Model: "test"}); !errors.Is(
				err,
				aitask.ErrLimit,
			) {
				t.Fatal("budget", err)
			}
			if _, err = rt.Apply(uuid.NewString(), agentapi.Commit{Payload: json.RawMessage(`{"optionIds":[0]}`)}); !errors.Is(
				err,
				aitask.ErrConflict,
			) {
				t.Fatal("accepted invalid option", err)
			}
			payload := fmt.Sprintf(`{"optionIds":[%d]}`, option)
			if manual {
				payload = `{"review":"缺少标准"}`
			}
			_, err = rt.Apply(uuid.NewString(), agentapi.Commit{Payload: json.RawMessage(payload)})
			gradeCheck(t, err)
			_, err = rt.Apply(uuid.NewString(), agentapi.Finish{Status: "succeeded"})
			gradeCheck(t, err)
			tick()
			d, err = f.grader.ExamAttemptDetail(id, d.ID)
			gradeCheck(t, err)
			if manual {
				if d.GradingState != "manual" || d.Items[0].ReviewReason == "" {
					t.Fatal(d)
				}
				correct := true
				review := dto.ExamReviewInput{
					Revision: d.ReviewRevision,
					Complete: true,
					Items:    []dto.ExamReviewItem{{ID: d.Items[0].ID, Correct: &correct}},
				}
				if err = f.grader.SaveExamReview(id, d.ID, review); err == nil {
					t.Fatal("missing unscored feedback")
				}
				review.Items[0].ReviewComment = "正确"
				gradeCheck(t, f.grader.SaveExamReview(id, d.ID, review))
				if err = f.grader.SaveExamReview(id, d.ID, review); err == nil {
					t.Fatal("overwrote final result")
				}
				d, err = f.grader.ExamAttemptDetail(id, d.ID)
				gradeCheck(t, err)
			} else {
				second, _ := submitChoice(t, f, id, 2, true)
				tick()
				second, err = f.grader.ExamAttemptDetail(id, second.ID)
				gradeCheck(t, err)
				count, err := f.svc.Q.AITask.Count()
				gradeCheck(t, err)
				if count != 1 || second.GradingState != "done" {
					t.Fatal(count, second)
				}
			}
			if d.GradingState != "done" || d.Score != nil || d.Passed != nil ||
				d.Items[0].AwardedPoints != nil ||
				d.Items[0].Correct == nil ||
				!*d.Items[0].Correct {
				t.Fatal(d)
			}
			if _, err = f.svc.LearnerExamResults(id, d.ID); err == nil {
				t.Fatal("released early")
			}
			e := f.svc.Q.Exam
			_, err = e.Where(e.ID.Eq(id)).UpdateSimple(e.EndAt.Value(time.Now().Add(-time.Second)))
			gradeCheck(t, err)
			results, err := f.svc.LearnerExamResults(id, d.ID)
			gradeCheck(t, err)
			if len(results.Graded) != 1 || results.Graded[0].ReviewComment == "" {
				t.Fatal(results)
			}
			f.call(
				"GET",
				"/api/v1/org/exams/"+id+"/attempts/"+d.ID+"/results",
				f.peerToken,
				"",
				httpx.CodeNotFound,
				nil,
			)
		})
	}
}

func TestAIExamTakeover(t *testing.T) {
	f := newExamTestSetup(t)
	removeChoiceKey(t, f)
	f.input.Rule.AIGrading = true
	f.input.Publish = true
	id, err := f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d, _ := submitChoice(t, f, id, 1, true)
	reg := aitask.Registry{training.ExamGradeKey: training.ExamGradeTask()}
	worker := agentapi.Worker{
		ID:        uuid.NewString(),
		Agents:    []agentapi.Key{training.ExamGradeKey},
		StartedAt: time.Now(),
		Capacity:  1,
		Status:    "ready",
	}
	gradeCheck(t, reg.Report(f.db, worker, true))
	gradeCheck(t, training.ProcessExamGrading(t.Context(), f.db))
	task, err := reg.Claim(f.db, worker.ID, uuid.NewString())
	gradeCheck(t, err)
	if task == nil {
		t.Fatal("missing task")
	}
	rt, err := reg.Resolve(f.db, task.ID, worker.ID, task.LeaseToken)
	gradeCheck(t, err)
	zero := 0
	review := dto.ExamReviewInput{
		Revision: d.ReviewRevision,
		Complete: true,
		Items:    []dto.ExamReviewItem{{ID: d.Items[0].ID, AwardedPoints: &zero}},
	}
	gradeCheck(t, f.grader.SaveExamReview(id, d.ID, review))
	if _, err = rt.Apply(uuid.NewString(), agentapi.Reserve{Model: "test"}); !errors.Is(
		err,
		aitask.ErrConflict,
	) {
		t.Fatal("charged after manual takeover", err)
	}
	gradeCheck(t, training.ProcessExamGrading(t.Context(), f.db))
	d, err = f.grader.ExamAttemptDetail(id, d.ID)
	gradeCheck(t, err)
	if d.GradingState != "done" || d.Score == nil || *d.Score != 0 ||
		d.Items[0].GradeSource != "human" {
		t.Fatal(d)
	}
}

func TestExamSharedStandard(t *testing.T) {
	f := newExamTestSetup(t)
	removeChoiceKey(t, f)
	f.input.Rule.AIGrading = true
	f.input.Publish = true
	f.input.MaxAttempts = 3
	id, err := f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	first, option := submitChoice(t, f, id, 1, true)
	second, _ := submitChoice(t, f, id, 2, true)
	third, _ := submitChoice(t, f, id, 3, true)
	zero := 0
	gradeCheck(
		t,
		f.grader.SaveExamReview(
			id,
			third.ID,
			dto.ExamReviewInput{
				Revision: third.ReviewRevision,
				Complete: true,
				Items:    []dto.ExamReviewItem{{ID: third.Items[0].ID, AwardedPoints: &zero}},
			},
		),
	)
	reg := aitask.Registry{training.ExamGradeKey: training.ExamGradeTask()}
	worker := agentapi.Worker{
		ID:        uuid.NewString(),
		Agents:    []agentapi.Key{training.ExamGradeKey},
		StartedAt: time.Now(),
		Capacity:  1,
		Status:    "ready",
	}
	gradeCheck(t, reg.Report(f.db, worker, true))
	tick := func() {
		a := f.svc.Q.ExamAttempt
		_, err := a.Where(a.ExamID.Eq(id), a.GradingState.Eq("running")).
			UpdateSimple(a.GradingNextAt.Value(time.Now().Add(-time.Second)))
		gradeCheck(t, err)
		gradeCheck(t, training.ProcessExamGrading(t.Context(), f.db))
	}
	run := func(expected, payload string) {
		tick()
		task, err := reg.Claim(f.db, worker.ID, uuid.NewString())
		gradeCheck(t, err)
		if task == nil {
			t.Fatal("missing task")
		}
		var in examgrading.Input
		gradeCheck(t, json.Unmarshal(task.Input, &in))
		if in.Response != nil || in.Rubric != expected {
			t.Fatal(in)
		}
		rt, err := reg.Resolve(f.db, task.ID, worker.ID, task.LeaseToken)
		gradeCheck(t, err)
		_, err = rt.Apply(uuid.NewString(), agentapi.Commit{Payload: json.RawMessage(payload)})
		gradeCheck(t, err)
		_, err = rt.Apply(uuid.NewString(), agentapi.Finish{Status: "succeeded"})
		gradeCheck(t, err)
		tick()
	}
	run("", `{"review":"材料不全"}`)
	detail := func(key string) dto.ExamAttemptDetail {
		d, err := f.grader.ExamAttemptDetail(id, key)
		gradeCheck(t, err)
		return d
	}
	for n, standard := range []string{"按第一版", "按更正后的版本"} {
		d := detail(first.ID)
		if n == 0 && d.GradingState != "manual" {
			t.Fatal(d)
		}
		change := dto.ExamReviewInput{
			Revision:       d.ReviewRevision,
			StandardItemID: d.Items[0].ID,
			Standard:       standard,
		}
		if err = f.grader.SaveExamReview(id, second.ID, change); err == nil {
			t.Fatal("cross-attempt edit")
		}
		gradeCheck(t, f.grader.SaveExamReview(id, d.ID, change))
		change.Standard = "stale"
		if err = f.grader.SaveExamReview(id, d.ID, change); err == nil {
			t.Fatal("stale change accepted")
		}
		for _, row := range []dto.ExamAttemptDetail{first, second} {
			d = detail(row.ID)
			if d.GradingState != "running" || d.Score != nil || d.Passed != nil ||
				d.Items[0].AwardedPoints != nil {
				t.Fatal(d)
			}
		}
		key := option
		if n == 1 {
			key = d.Items[0].Content.Options[1].ID
		}
		run("阅卷人核定标准："+standard, fmt.Sprintf(`{"optionIds":[%d]}`, key))
		for _, row := range []dto.ExamAttemptDetail{first, second} {
			d = detail(row.ID)
			if d.GradingState != "done" || *d.Score != 2*(1-n) || *d.Passed != (n == 0) {
				t.Fatal(d)
			}
		}
		if d = detail(third.ID); d.Items[0].GradeSource != "human" || *d.Score != 0 {
			t.Fatal(d)
		}
	}
	count, err := f.svc.Q.AITask.Count()
	gradeCheck(t, err)
	if count != 3 {
		t.Fatal(count)
	}
}
