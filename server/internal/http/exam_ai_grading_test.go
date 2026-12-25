package http

import (
	"testing"
	"time"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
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
	id, err := f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d := submitChoice(t, f, id, 1, true)
	if d.GradingState != "done" || d.Items[0].GradeSource != "rule" || d.Score == nil ||
		*d.Score != 2 {
		t.Fatalf("keyed choice %+v", d)
	}
	removeChoiceKey(t, f)
	id, err = f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d = submitChoice(t, f, id, 1, false)
	if d.Score == nil || *d.Score != 0 || d.Items[0].GradeSource != "rule" {
		t.Fatal(d)
	}
	f.input.Rule.AIGrading = false
	id, err = f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d = submitChoice(t, f, id, 1, true)
	if d.Score == nil || *d.Score != 2 || d.GradingState != "" || d.Items[0].GradeSource != "" {
		t.Fatalf("legacy unkeyed choice %+v", d)
	}
	f.input.Rule.Config.Groups[0].PointsPerQuestion = 0
	if _, err = f.svc.SaveExam("", f.input); err == nil {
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
	id, err := f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d := submitChoice(t, f, id, 1, true)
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
}

func TestScoredExamManualReview(t *testing.T) {
	f := newExamTestSetup(t)
	removeChoiceKey(t, f)
	f.input.Rule.AIGrading = true
	f.input.Publish = true
	id, err := f.svc.SaveExam("", f.input)
	gradeCheck(t, err)
	d := submitChoice(t, f, id, 1, true)
	zero := 0
	review := dto.ExamReviewInput{
		Revision: d.ReviewRevision,
		Complete: true,
		Items:    []dto.ExamReviewItem{{ID: d.Items[0].ID, AwardedPoints: &zero}},
	}
	gradeCheck(t, f.grader.SaveExamReview(id, d.ID, review))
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
	first := submitChoice(t, f, id, 1, true)
	second := submitChoice(t, f, id, 2, true)
	third := submitChoice(t, f, id, 3, true)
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
			if d.GradingState != "manual" || d.Score != nil || d.Passed != nil ||
				d.Items[0].AwardedPoints != nil || d.Items[0].Content.Standard == nil || d.Items[0].Content.Standard.Text != standard || d.Items[0].ReviewReason == "" {
				t.Fatal(d)
			}
		}
		if d = detail(third.ID); d.Items[0].GradeSource != "human" || *d.Score != 0 {
			t.Fatal(d)
		}
	}
	count, err := f.svc.Q.AITask.Count()
	gradeCheck(t, err)
	if count != 0 {
		t.Fatal(count)
	}
}
