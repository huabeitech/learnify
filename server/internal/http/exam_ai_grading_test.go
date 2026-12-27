package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/entitlement"
	"learnify/server/internal/services/training"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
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
) dto.ExamAttemptDetail {
	t.Helper()
	gradeCheck(t, training.TrainingService.StartLearnerExam(f.svc, id, no))
	data, err := training.TrainingService.LearnerExam(f.svc, id)
	gradeCheck(t, err)
	p := data.Active
	item := p.Items[0]
	option := item.Options[0].ID
	if answer {
		_, err = training.TrainingService.SaveLearnerExamAnswer(f.svc,
			id,
			p.ID,
			item.ID,
			dto.LearnerExamAnswer{Answer: &dto.Answer{OptionIDs: []uint64{option}}},
		)
		gradeCheck(t, err)
	}
	gradeCheck(t, training.TrainingService.SubmitLearnerExam(f.svc, id, p.ID))
	gradeCheck(t, training.TrainingService.SubmitLearnerExam(f.svc, id, p.ID))
	detail, err := training.TrainingService.ExamAttemptDetail(f.grader, id, p.ID)
	gradeCheck(t, err)
	return detail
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
	id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
	gradeCheck(t, err)
	d := submitChoice(t, f, id, 1, true)
	if d.GradingState != "done" || d.Items[0].GradeSource != "rule" || d.Score == nil ||
		*d.Score != 2 {
		t.Fatalf("keyed choice %+v", d)
	}
	removeChoiceKey(t, f)
	id, err = training.TrainingService.SaveExam(f.svc, "", f.input)
	gradeCheck(t, err)
	d = submitChoice(t, f, id, 1, false)
	if d.Score == nil || *d.Score != 0 || d.Items[0].GradeSource != "rule" {
		t.Fatal(d)
	}
	f.input.Rule.AIGrading = false
	id, err = training.TrainingService.SaveExam(f.svc, "", f.input)
	gradeCheck(t, err)
	d = submitChoice(t, f, id, 1, true)
	if d.Score == nil || *d.Score != 2 || d.GradingState != "" || d.Items[0].GradeSource != "" {
		t.Fatalf("legacy unkeyed choice %+v", d)
	}
	f.input.Rule.Config.Groups[0].PointsPerQuestion = 0
	if _, err = training.TrainingService.SaveExam(f.svc, "", f.input); err == nil {
		t.Fatal("legacy exam accepted unscored questions")
	}
	count, err := f.svc.Q.AITask.Count()
	gradeCheck(t, err)
	if count != 0 {
		t.Fatalf("created %d unnecessary jobs", count)
	}
}

func TestUnscoredExamManualReview(t *testing.T) {
	f := newExamTestSetup(t)
	removeChoiceKey(t, f)
	f.input.Publish = true
	f.input.Rule.AIGrading = true
	f.input.Rule.Config.Groups[0].PointsPerQuestion = 0
	f.input.PassScore = nil
	id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
	gradeCheck(t, err)
	d := submitChoice(t, f, id, 1, true)
	if d.GradingState != "running" || d.Items[0].ReviewReason != "" {
		t.Fatal(d)
	}
	correct := true
	review := dto.ExamReviewInput{
		Revision: d.ReviewRevision,
		Complete: true,
		Items:    []dto.ExamReviewItem{{ID: d.Items[0].ID, Correct: &correct}},
	}
	if err = training.TrainingService.SaveExamReview(f.grader, id, d.ID, review); err == nil {
		t.Fatal("missing unscored feedback")
	}
	review.Items[0].ReviewComment = "正确"
	gradeCheck(t, training.TrainingService.SaveExamReview(f.grader, id, d.ID, review))
	if err = training.TrainingService.SaveExamReview(f.grader, id, d.ID, review); err == nil {
		t.Fatal("overwrote final result")
	}
	d, err = training.TrainingService.ExamAttemptDetail(f.grader, id, d.ID)
	gradeCheck(t, err)
	if d.GradingState != "done" || d.Score != nil || d.Passed != nil ||
		d.Items[0].AwardedPoints != nil ||
		d.Items[0].Correct == nil ||
		!*d.Items[0].Correct {
		t.Fatal(d)
	}
	if _, err = training.TrainingService.LearnerExamResults(f.svc, id, d.ID); err == nil {
		t.Fatal("released early")
	}
	e := f.svc.Q.Exam
	_, err = e.Where(e.ID.Eq(id)).UpdateSimple(e.EndAt.Value(time.Now().Add(-time.Second)))
	gradeCheck(t, err)
	results, err := training.TrainingService.LearnerExamResults(f.svc, id, d.ID)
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
}

func TestScoredExamManualReview(t *testing.T) {
	f := newExamTestSetup(t)
	removeChoiceKey(t, f)
	f.input.Rule.AIGrading = true
	f.input.Publish = true
	id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
	gradeCheck(t, err)
	d := submitChoice(t, f, id, 1, true)
	zero := 0
	review := dto.ExamReviewInput{
		Revision: d.ReviewRevision,
		Complete: true,
		Items:    []dto.ExamReviewItem{{ID: d.Items[0].ID, AwardedPoints: &zero}},
	}
	gradeCheck(t, training.TrainingService.SaveExamReview(f.grader, id, d.ID, review))
	d, err = training.TrainingService.ExamAttemptDetail(f.grader, id, d.ID)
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
	id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
	gradeCheck(t, err)
	first := submitChoice(t, f, id, 1, true)
	second := submitChoice(t, f, id, 2, true)
	third := submitChoice(t, f, id, 3, true)
	zero := 0
	gradeCheck(
		t,
		training.TrainingService.SaveExamReview(f.grader,
			id,
			third.ID,
			dto.ExamReviewInput{
				Revision: third.ReviewRevision,
				Complete: true,
				Items:    []dto.ExamReviewItem{{ID: third.Items[0].ID, AwardedPoints: &zero}},
			},
		),
	)
	detail := func(key string) dto.ExamAttemptDetail {
		d, err := training.TrainingService.ExamAttemptDetail(f.grader, id, key)
		gradeCheck(t, err)
		return d
	}
	w := startGradingWorker(t, f)
	w.finish("exam-solve", `{"review":"材料不全"}`)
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
		if err = training.TrainingService.SaveExamReview(f.grader, id, second.ID, change); err == nil {
			t.Fatal("cross-attempt edit")
		}
		gradeCheck(t, training.TrainingService.SaveExamReview(f.grader, id, d.ID, change))
		change.Standard = "stale"
		if err = training.TrainingService.SaveExamReview(f.grader, id, d.ID, change); err == nil {
			t.Fatal("stale change accepted")
		}
		for _, row := range []dto.ExamAttemptDetail{first, second} {
			d = detail(row.ID)
			if d.GradingState != "running" || d.Score != nil || d.Passed != nil ||
				d.Items[0].AwardedPoints != nil || d.Items[0].Content.Standard == nil || d.Items[0].Content.Standard.Text != standard || d.Items[0].ReviewReason != "" {
				t.Fatal(d)
			}
		}
		payload := fmt.Sprintf(`{"optionIds":[%d]}`, d.Items[0].Content.Options[n].ID)
		input := w.finish("exam-solve", payload)
		var in struct{ Rubric string }
		gradeCheck(t, json.Unmarshal(input, &in))
		if in.Rubric != standard {
			t.Fatal(in)
		}
		w.finish("exam-verify", payload)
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
	if count != 5 {
		t.Fatal(count)
	}
}

type gradingWorker struct {
	t      *testing.T
	f      examTestSetup
	reg    aitask.Registry
	worker agentapi.Worker
}

func startGradingWorker(t *testing.T, f examTestSetup) gradingWorker {
	t.Helper()
	reg := aitask.Registry{agentapi.SkillRun: aitask.SkillTask(map[string]aitask.SkillPolicy{
		training.ExamGradingBusiness: training.ExamGradingPolicy(),
	})}
	w := agentapi.Worker{
		ID: uuid.NewString(), Agents: []agentapi.Key{agentapi.SkillRun}, StartedAt: time.Now(),
		Capacity: 1, Status: agentapi.WorkerReady,
		Capabilities: []string{
			"skill.run:exam-solve",
			"skill.run:exam-verify",
			"skill.run:exam-grade",
		},
	}
	gradeCheck(t, reg.Report(f.db, w, true))
	return gradingWorker{t, f, reg, w}
}

func (w gradingWorker) tick() {
	w.t.Helper()
	a := w.f.svc.Q.ExamAttempt
	_, err := a.Where(a.GradingState.Eq("running")).
		UpdateSimple(a.SkillGradingDueAt.Value(time.Now().Add(-time.Second)))
	gradeCheck(w.t, err)
	gradeCheck(w.t, training.ProcessExamGrading(w.t.Context(), w.f.db))
}

func (w gradingWorker) claim(skill string) (*aitask.Runtime, json.RawMessage) {
	w.t.Helper()
	w.tick()
	task, err := w.reg.Claim(w.f.db, w.worker.ID, uuid.NewString())
	gradeCheck(w.t, err)
	if task == nil {
		w.t.Fatalf("missing %s", skill)
	}
	var in agentapi.SkillInput
	gradeCheck(w.t, json.Unmarshal(task.Input, &in))
	if in.Skill != skill || task.Key != agentapi.SkillRun {
		w.t.Fatal(in.Skill, task.Key)
	}
	var fields map[string]json.RawMessage
	gradeCheck(w.t, json.Unmarshal(in.Payload, &fields))
	if (fields["response"] != nil) != (skill == "exam-grade") ||
		(fields["candidate"] != nil) != (skill == "exam-verify") ||
		fields["item"] != nil ||
		fields["source"] != nil {
		w.t.Fatal("unexpected fields", fields)
	}
	rt, err := w.reg.Resolve(w.f.db, task.ID, w.worker.ID, task.LeaseToken)
	gradeCheck(w.t, err)
	return rt, in.Payload
}

func (w gradingWorker) finish(skill, result string) json.RawMessage {
	w.t.Helper()
	rt, payload := w.claim(skill)
	_, err := rt.Reserve(uuid.NewString(), agentapi.Reserve{Model: "test"})
	gradeCheck(w.t, err)
	_, err = rt.Commit(uuid.NewString(), agentapi.Commit{Payload: json.RawMessage(result)})
	gradeCheck(w.t, err)
	w.tick()
	return payload
}

func TestGradingSkills(t *testing.T) {
	for _, mode := range []string{"ok", "disagreement", "limit", "takeover", "withdrawn", "offline"} {
		t.Run(mode, func(t *testing.T) {
			f := newExamTestSetup(t)
			removeChoiceKey(t, f)
			f.input.Publish = true
			f.input.Rule.AIGrading = true
			f.input.Rule.Config.Groups[0].PointsPerQuestion = 0
			f.input.PassScore = nil
			id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
			gradeCheck(t, err)
			d := submitChoice(t, f, id, 1, true)
			w := startGradingWorker(t, f)
			if mode == "offline" {
				w.worker.Status = agentapi.WorkerStopped
				gradeCheck(t, w.reg.Report(f.db, w.worker, false))
				w.tick()
				a := f.svc.Q.AITask
				_, err = a.Where(a.BusinessID.Eq(id)).
					UpdateSimple(a.CreatedAt.Value(time.Now().Add(-2 * time.Minute)))
				gradeCheck(t, err)
				w.tick()
				d, err = training.TrainingService.ExamAttemptDetail(f.grader, id, d.ID)
				gradeCheck(t, err)
				if d.GradingState != "manual" || d.Items[0].ReviewReason == "" {
					t.Fatal(d)
				}
				return
			}
			takeOver := func() {
				correct := true
				gradeCheck(
					t,
					training.TrainingService.SaveExamReview(f.grader,
						id,
						d.ID,
						dto.ExamReviewInput{
							Revision: d.ReviewRevision,
							Complete: true,
							Items: []dto.ExamReviewItem{
								{ID: d.Items[0].ID, Correct: &correct, ReviewComment: "正确"},
							},
						},
					),
				)
			}
			if mode == "withdrawn" {
				w.tick()
				takeOver()
				job, err := w.reg.Claim(f.db, w.worker.ID, uuid.NewString())
				gradeCheck(t, err)
				if job != nil {
					t.Fatal("sent a superseded task to the worker")
				}
				record, err := f.svc.Q.AITask.First()
				gradeCheck(t, err)
				if record.Status.Active() {
					t.Fatal("stale task still queued")
				}
				return
			}
			rt, _ := w.claim("exam-solve")
			if mode == "ok" {
				detail, err := training.TrainingService.ExamAttemptDetail(f.grader, id, d.ID)
				gradeCheck(t, err)
				if detail.Items[0].GradingStage != "正在独立解题" {
					t.Fatal(detail.Items[0].GradingStage)
				}
				view, err := training.TrainingService.LearnerExam(f.svc, id)
				gradeCheck(t, err)
				if len(view.Attempts) != 1 || view.Attempts[0].GradingTotal != 1 ||
					view.Attempts[0].Score != nil ||
					view.Attempts[0].GradingState != "" {
					t.Fatal(view.Attempts)
				}
				roster, err := training.TrainingService.ExamRoster(
					f.grader,
					id,
					dto.PageQuery{Page: 1, PageSize: 10},
					"",
					"",
				)
				gradeCheck(t, err)
				if roster.Grading == nil || roster.Grading.Running != 1 {
					t.Fatal(roster.Grading)
				}
			}
			if mode == "takeover" {
				takeOver()
				if _, err = rt.Reserve(uuid.NewString(), agentapi.Reserve{Model: "test"}); !errors.Is(
					err,
					aitask.ErrConflict,
				) {
					t.Fatal("charged after takeover", err)
				}
				return
			}
			if mode == "limit" {
				original := config.Current()
				t.Cleanup(func() { config.SetCurrent(&original) })
				cfg := original
				cfg.Agent.MaxExamCalls = 1
				config.SetCurrent(&cfg)
			}
			requestID := uuid.NewString()
			for range 2 {
				_, err = rt.Reserve(requestID, agentapi.Reserve{Model: "test"})
				gradeCheck(t, err)
			}
			if mode == "limit" {
				if _, err = rt.Reserve(uuid.NewString(), agentapi.Reserve{Model: "test"}); !errors.Is(
					err,
					aitask.ErrLimit,
				) {
					t.Fatal(err)
				}
			}
			for _, bad := range []string{`{"optionIds":[0]}`, `{"review":"缺资料","score":0}`, `{"review":"核实","other":3}`} {
				if _, err = rt.Commit(uuid.NewString(), agentapi.Commit{Payload: json.RawMessage(bad)}); !errors.Is(
					err,
					aitask.ErrConflict,
				) {
					t.Fatal("accepted invalid result", err)
				}
			}
			answer := func(n int) string { return fmt.Sprintf(`{"optionIds":[%d]}`, d.Items[0].Content.Options[n].ID) }
			_, err = rt.Commit(
				uuid.NewString(),
				agentapi.Commit{Payload: json.RawMessage(answer(0))},
			)
			gradeCheck(t, err)
			switch mode {
			case "ok":
				w.finish("exam-verify", answer(0))
			case "disagreement":
				w.finish("exam-verify", answer(1))
			case "limit":
				w.tick()
			}
			d, err = training.TrainingService.ExamAttemptDetail(f.grader, id, d.ID)
			gradeCheck(t, err)
			if mode != "ok" {
				if d.GradingState != "manual" || d.Items[0].ReviewReason == "" ||
					d.Items[0].Correct != nil {
					t.Fatal(d)
				}
				return
			}
			if d.GradingState != "done" || d.Score != nil || d.Passed != nil ||
				d.Items[0].GradeSource != "ai_key" ||
				!*d.Items[0].Correct {
				t.Fatal(d)
			}
		})
	}
}

func TestExamGradingTokenQuota(t *testing.T) {
	for _, left := range []int64{0, 1} {
		t.Run(fmt.Sprintf("remaining_%d", left), func(t *testing.T) {
			f := newExamTestSetup(t)
			removeChoiceKey(t, f)
			p := entitlement.Default()
			p.Mode = "once"
			p.Tokens = left
			gradeCheck(
				t,
				f.db.Model(&model.OrganizationEntitlement{}).
					Where("organization_id = ?", tenant.ID(f.svc.DB)).
					Update("policy", entitlement.JSON(p)).
					Error,
			)
			f.input.Publish = true
			f.input.Rule.AIGrading = true
			id, err := training.TrainingService.SaveExam(f.svc, "", f.input)
			gradeCheck(t, err)
			d := submitChoice(t, f, id, 1, true)
			w := startGradingWorker(t, f)
			if left > 0 {
				rt, _ := w.claim("exam-solve")
				_, err = rt.Reserve(
					uuid.NewString(),
					agentapi.Reserve{Model: "test", Budget: 2048, OutputLimit: 1024},
				)
				if !errors.Is(err, aitask.ErrLimit) {
					t.Fatal(err)
				}
				_, err = rt.Finish(uuid.NewString(), agentapi.Finish{Status: agentapi.FinishFailed})
				gradeCheck(t, err)
				_, err = rt.Finish(
					uuid.NewString(),
					agentapi.Finish{Status: agentapi.FinishSucceeded},
				)
				if !errors.Is(err, aitask.ErrLease) {
					t.Fatal("accepted success after quota denial", err)
				}
			}
			w.tick()
			if left == 0 {
				n, err := f.svc.Q.AITask.Count()
				gradeCheck(t, err)
				if n != 0 {
					t.Fatal("enqueued without quota")
				}
			}
			d, err = training.TrainingService.ExamAttemptDetail(f.grader, id, d.ID)
			gradeCheck(t, err)
			if d.GradingState != "manual" || d.Items[0].ReviewReason != "组织 AI Token 额度不足，请人工评阅" {
				t.Fatal(d.GradingState, d.Items[0].ReviewReason)
			}
			var n int64
			gradeCheck(t, f.db.Model(&model.TokenUsage{}).Count(&n).Error)
			if n != 0 {
				t.Fatal("unexpected token usage")
			}
			points := 2
			gradeCheck(
				t,
				training.TrainingService.SaveExamReview(
					f.grader,
					id,
					d.ID,
					dto.ExamReviewInput{
						Revision: d.ReviewRevision,
						Complete: true,
						Items:    []dto.ExamReviewItem{{ID: d.Items[0].ID, AwardedPoints: &points}},
					},
				),
			)
			d, err = training.TrainingService.ExamAttemptDetail(f.grader, id, d.ID)
			gradeCheck(t, err)
			if d.GradingState != "done" || d.Items[0].GradeSource != "human" || d.Score == nil ||
				*d.Score != points {
				t.Fatal(d)
			}
		})
	}
}
