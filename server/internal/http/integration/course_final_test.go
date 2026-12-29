package integration

import (
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/pkg/certificate"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

func TestCourseFinal(t *testing.T) {
	for _, mode := range []string{"objective", "manual", "ai", "ai-essay", "timeout"} {
		t.Run(mode, func(t *testing.T) { testCourseFinal(t, mode) })
	}
}

func testCourseFinal(t *testing.T, mode string) {
	f := newTrainingFixture(t)
	s := f.svc
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	q := s.Q.Question
	questions := q.Where()
	essay := mode == "manual" || mode == "ai-essay"
	if essay {
		check(
			services.QuestionService.Save(s,
				[]dto.Question{
					{
						Kind:      qkind.QuestionKindEssay,
						Stem:      questioncontent.FromText("请说明理由"),
						AnswerKey: dto.AnswerKey{Reference: questioncontent.FromText("示范")},
					},
				},
			),
		)
		questions = q.Where(q.Kind.Eq(string(qkind.QuestionKindEssay)))
	}
	question, err := questions.First()
	check(err)
	check(
		services.PaperService.Save(s,
			dto.Material{
				NamedItem: dto.NamedItem{Name: "结业试卷"},
				Items:     []dto.MaterialItem{{QuestionID: question.ID, Points: 100}},
			},
		),
	)
	page := dto.PageQuery{Page: 1, PageSize: 10}
	papers, err := services.CourseService.FinalPapers(s, page)
	check(err)
	paper := papers.Items[0]
	cfg := &dto.FinalExamConfig{
		AIGrading:       mode == "ai" || mode == "ai-essay",
		PaperID:         paper.ID,
		PaperVersionID:  paper.VersionID,
		PassScore:       80,
		DurationSeconds: 1800,
	}
	if mode == "timeout" {
		cfg.MaxAttempts = 1
	}
	in := dto.CourseDraftInput{
		Title:           "信息安全",
		Summary:         "培训",
		FinalExamConfig: cfg,
		Lessons: []dto.CourseLessonInput{
			{Kind: enums.LessonKindText, Title: "第一章", Content: "正文"},
		},
	}
	draft, err := services.CourseService.SaveDraft(s, 0, in, nil, nil)
	check(err)
	id := draft.CourseID
	if *draft.FinalExamConfig != *cfg {
		t.Fatal(draft.FinalExamConfig)
	}
	check(services.CourseService.Publish(s, id, draft.UpdatedAt))
	certID, err := services.CertificateService.Save(s,
		dto.SaveCertificateRequest{
			Name:    "入职证明",
			Enabled: true,

			Design: certificate.Design{
				Issuer: "学院",
				Title:  "入职证明",
				Body:   "通过考核",
				Prefix: "LF",
				Unit:   "forever",
				Style:  "blue",
			},
		},
	)
	check(err)
	_, err = services.CertificateService.SaveRules(s,
		0,
		dto.SaveCertificateRuleRequest{
			CertificateID: certID,
			Sources:       []string{fmt.Sprint("course:", id)},
			Enabled:       true,
		},
	)
	check(err)
	assertIssues := func(expected int64) {
		t.Helper()
		n, err := s.Q.CertificateIssue.Count()
		check(err)
		if n != expected {
			t.Fatalf("expected %d certificate(s), got %d", expected, n)
		}
	}
	assertIssues(0)
	detail := func() dto.LearningDetail {
		t.Helper()
		d, err := services.LearningService.Detail(s, "library", id)
		check(err)
		return d
	}
	d := detail()
	exam := d.FinalExam.ID
	f.call(
		"GET",
		"/api/v1/org/training/courses/final-papers",
		f.peerToken,
		"",
		httpx.CodeForbidden,
		nil,
	)
	f.call("GET", "/api/v1/org/training/exams/"+exam, f.token, "", httpx.CodeNotFound, nil)
	f.call(
		"GET",
		fmt.Sprintf("/api/v1/org/courses/library/%d", id),
		f.otherToken,
		"",
		httpx.CodeNotFound,
		nil,
	)
	if err = services.ExamAttemptService.Start(s, exam, 1); err == nil {
		t.Fatal("opened without enrollment")
	}
	enrollment, err := services.LearningService.JoinCourse(s, id)
	check(err)
	if err = services.ExamAttemptService.Start(s, exam, 1); err == nil {
		t.Fatal("opened before chapters were complete")
	}
	chapter := d.Lessons[0].ID
	check(services.LearningService.OpenChapter(s, enrollment, chapter))
	r, err := services.LearningService.StudyChapter(
		s,
		enrollment,
		chapter,
		dto.StudyInput{Complete: true},
	)
	check(err)
	if r.CourseCompleted || detail().Progress != 100 || detail().FinalExam.State != "pending" {
		t.Fatal("premature graduation")
	}
	s.ExamWindow = "ab01a070-0001-4001-baaa-123456789012"
	save := func() {
		current, err := services.CourseService.Editable(s, id)
		check(err)
		in.BaseUpdatedAt = current.UpdatedAt
		in.Lessons[0].ID = current.Lessons[0].ID
		draft, err = services.CourseService.SaveDraft(s, id, in, nil, nil)
		check(err)
	}
	check(services.CourseService.SetListed(s, id, false))
	if err = services.ExamAttemptService.Start(s, exam, 1); err == nil {
		t.Fatal("unlisted course accepted a new attempt")
	}
	check(services.CourseService.SetListed(s, id, true))
	_, err = services.CourseService.Assign(s, 0, dto.AssignmentInput{
		AssignmentFields: dto.AssignmentFields{Title: "必修培训"},
		CourseID:         id,
		Audience:         dto.ExamAudience{Audience: dto.Audience{All: true}},
	})
	check(err)
	checkHome := func(state string) {
		t.Helper()
		home, err := services.LearningService.HomeSchedule(s)
		check(err)
		if state == "" {
			if len(home.Tasks) != 0 {
				t.Fatalf("completed course still in schedule: %+v", home.Tasks)
			}
			return
		}
		if len(home.Tasks) != 1 || home.Tasks[0].Kind != "course" ||
			home.Tasks[0].ExamState != state {
			t.Fatalf("want final state %q, got %+v", state, home.Tasks)
		}
	}
	checkHome("pending")
	check(services.ExamAttemptService.Start(s, exam, 1))
	check(services.ExamAttemptService.Start(s, exam, 1))
	if n, err := s.Q.ExamParticipant.Count(); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if list, err := services.ExamAttemptService.List(s, page, ""); err != nil || list.Total != 0 {
		t.Fatal(list, err)
	}
	cfg.PassScore = 60
	save()
	if err = services.CourseService.Publish(s, id, draft.UpdatedAt); err == nil {
		t.Fatal("replaced an active exam")
	}
	check(services.CourseService.DiscardDraft(s, id, draft.UpdatedAt))
	if n, err := s.Q.Exam.Count(); err != nil || n != 1 {
		t.Fatal("leaked draft", n, err)
	}
	checkHome("in_progress")
	first, err := services.ExamAttemptService.Detail(s, exam)
	check(err)
	if mode == "timeout" {
		a := s.Q.ExamAttempt
		_, err = a.Where(a.ID.Eq(first.Active.ID)).
			UpdateSimple(a.DeadlineAt.Value(time.Now().Add(-time.Second)))
		check(err)
		_, err = services.ExamAttemptService.Detail(s, exam)
		check(err)
		checkHome("exhausted")
		// An earlier course without attempts left must not consume a slot
		// before the per-source limit is applied.
		for i := 1; i <= 5; i++ {
			other := f.courseDraft(t, fmt.Sprintf("必修课程 %d", i))
			check(services.CourseService.Publish(s, other.CourseID, other.UpdatedAt))
			_, err := services.CourseService.Assign(s, 0, dto.AssignmentInput{
				AssignmentFields: dto.AssignmentFields{Title: fmt.Sprintf("必修培训 %d", i)},
				CourseID:         other.CourseID,
				Audience:         dto.ExamAudience{Audience: dto.Audience{All: true}},
			})
			check(err)
		}
		home, err := services.LearningService.HomeSchedule(s)
		check(err)
		if len(home.Tasks) != 5 || home.Tasks[4].Title != "必修课程 5" {
			t.Fatalf("unexpected schedule: %+v", home.Tasks)
		}
		if d := detail(); d.CompletedAt != nil || d.FinalExam.State != "exhausted" ||
			services.ExamAttemptService.Start(s, exam, 2) == nil {
			t.Fatal(d)
		}
		return
	}
	check(services.ExamAttemptService.Submit(s, exam, first.Active.ID))
	checkHome("failed")
	if d := detail(); d.CompletedAt != nil || d.FinalExam.State != "failed" {
		t.Fatal(d)
	}
	check(services.ExamAttemptService.Start(s, exam, 2))
	second, err := services.ExamAttemptService.Detail(s, exam)
	check(err)
	item := second.Active.Items[0]
	var answer dto.Answer
	if essay {
		text := "符合要求"
		answer.Text = &text
	} else {
		answer.OptionIDs = []uint64{item.Options[0].ID}
	}
	_, err = services.ExamAttemptService.SaveAnswer(s,
		exam,
		second.Active.ID,
		item.ID,
		dto.LearnerExamAnswer{Answer: &answer},
	)
	check(err)
	check(services.ExamAttemptService.Submit(s, exam, second.Active.ID))
	if essay {
		if cfg.AIGrading {
			attempt, err := services.ExamService.AttemptDetail(f.grader, exam, second.Active.ID)
			check(err)
			if attempt.GradingState != "running" || attempt.Items[0].ReviewReason != "" {
				t.Fatal("expected asynchronous review", attempt)
			}
			if n, err := s.Q.AITask.Count(); err != nil || n != 0 {
				t.Fatal("unexpected worker task", n, err)
			}
		}
		checkHome("grading")
		if d := detail(); d.CompletedAt != nil || d.FinalExam.State != "grading" ||
			services.ExamAttemptService.Start(s, exam, 3) == nil {
			t.Fatal(d)
		}
		save()
		if err = services.CourseService.Publish(s, id, draft.UpdatedAt); err == nil {
			t.Fatal("replaced exam pending review")
		}
		check(services.CourseService.DiscardDraft(s, id, draft.UpdatedAt))
		if cfg.AIGrading {
			worker := startGradingWorker(t, f)
			const standard = `{"rubric":"说明正确"}`
			worker.finish("exam-solve", standard)
			worker.finish("exam-verify", standard)
			worker.finish("exam-grade", `{"correct":true,"score":100,"comment":"说明正确"}`)
		} else {
			points := 100
			check(
				services.GradingService.SaveReview(f.grader,
					exam,
					second.Active.ID,
					dto.ExamReviewInput{
						Complete: true,
						Items: []dto.ExamReviewItem{
							{ID: item.ID, AwardedPoints: &points, ReviewComment: "说明正确"},
						},
					},
				),
			)
		}
	}
	checkHome("")
	assertIssues(1)
	done := detail()
	if done.CompletedAt == nil || done.FinalExam.State != "passed" || *done.FinalExam.Score != 100 {
		t.Fatal(done)
	}
	if err = services.ExamAttemptService.Start(s, exam, 3); err == nil {
		t.Fatal("exam reopened after passing")
	}
	records, err := services.ExamAttemptService.Records(s, page, "", "", "course")
	check(err)
	if len(records.Items) != 2 || *records.Items[0].Score != 100 ||
		!records.Items[0].SubmittedAt.Equal(*done.CompletedAt) {
		t.Fatal(records)
	}
	save()
	check(services.CourseService.Publish(s, id, draft.UpdatedAt))
	if d := detail(); d.CompletedAt == nil || !d.CompletedAt.Equal(*done.CompletedAt) ||
		d.FinalExam == nil ||
		d.FinalExam.ID != exam {
		t.Fatal("lost previous completion")
	}
	if n, err := s.Q.Exam.Count(); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	in.Lessons = append(
		in.Lessons,
		dto.CourseLessonInput{Kind: enums.LessonKindText, Title: "新增章节", Content: "补充内容"},
	)
	save()
	check(services.CourseService.Publish(s, id, draft.UpdatedAt))
	more := detail()
	if more.CompletedAt != nil || more.Progress != 50 {
		t.Fatal("new chapter did not reopen learning")
	}
	extra := more.Lessons[1].ID
	in.Lessons[1].ID = extra
	check(services.LearningService.OpenChapter(s, enrollment, extra))
	result, err := services.LearningService.StudyChapter(
		s,
		enrollment,
		extra,
		dto.StudyInput{Complete: true},
	)
	check(err)
	assertIssues(1)
	if !result.CourseCompleted || detail().FinalExam.State != "passed" {
		t.Fatal("lost exam credit after studying additional chapter")
	}
	cfg.MaxAttempts = 1
	save()
	check(services.CourseService.DiscardDraft(s, id, draft.UpdatedAt))
	in.FinalExamConfig = nil
	save()
	check(services.CourseService.Publish(s, id, draft.UpdatedAt))
	if d := detail(); d.CompletedAt == nil || d.FinalExam != nil {
		t.Fatal(d)
	}
}
