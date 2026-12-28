package http

import (
	"fmt"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
	"testing"
	"time"
)

func TestLearnerHome(t *testing.T) {
	f := newExamTestSetup(t)
	const schedule = "/api/v1/org/learner-home/schedule"
	const courses = "/api/v1/org/learner-home/courses"
	for _, url := range []string{schedule, courses} {
		f.call("GET", url, "", "", httpx.CodeUnauthorized, nil)
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	plan := func(token string) dto.HomeSchedule {
		var data dto.HomeSchedule
		f.call("GET", schedule, token, "", httpx.CodeOK, &data)
		return data
	}
	catalog := func(token string) dto.HomeCourses {
		var data dto.HomeCourses
		f.call("GET", courses, token, "", httpx.CodeOK, &data)
		return data
	}
	f.input.Publish = true
	id, err := services.ExamService.Save(f.svc, "", f.input)
	check(err)
	if p := plan(f.token); len(p.Tasks) != 1 || p.Tasks[0].ID != id || p.OpenExams != 1 ||
		p.Records {
		t.Fatal(p)
	}
	check(services.ExamAttemptService.Start(f.svc, id, 1))
	live := plan(f.token)
	if live.OpenExams != 0 || len(live.Tasks) != 1 || live.Tasks[0].AttemptID == "" ||
		live.RefreshAt == nil {
		t.Fatal(live)
	}
	check(services.ExamAttemptService.Submit(f.svc, id, live.Tasks[0].AttemptID))
	if p := plan(f.token); len(p.Tasks) != 0 || !p.Records {
		t.Fatal(p)
	}
	if p := plan(f.peerToken); len(p.Tasks) != 1 || p.Tasks[0].AttemptID != "" || p.Records {
		t.Fatal(p)
	}
	if p := plan(f.otherToken); len(p.Tasks) != 0 || p.Records {
		t.Fatal(p)
	}
	draft := f.courseDraft(t, "课程")
	check(services.CourseService.Publish(f.svc, draft.CourseID, draft.UpdatedAt))
	if c := catalog(f.peerToken); len(c.Items) != 1 || c.Mine {
		t.Fatal(c)
	}
	enrollment, err := services.LearningService.JoinCourse(f.svc, draft.CourseID)
	check(err)
	if c := catalog(f.token); len(c.Items) != 1 || !c.Mine || c.Items[0].ID != enrollment {
		t.Fatal(c)
	}
	if c := catalog(f.otherToken); len(c.Items) != 0 {
		t.Fatal(c)
	}
	check(services.CourseService.SetListed(f.svc, draft.CourseID, false))
	if c := catalog(f.token); len(c.Items) != 0 || c.Mine {
		t.Fatal(c)
	}
}

func (f examTestSetup) courseDraft(t *testing.T, title string) dto.SavedCourseDraft {
	t.Helper()
	draft, err := services.CourseService.SaveDraft(f.svc, 0, dto.CourseDraftInput{
		Title: title, Summary: "课程摘要",
		Lessons: []dto.CourseLessonInput{
			{Kind: enums.LessonKindText, Title: "第一章", Content: "内容"},
		},
	}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return draft
}

func TestChapterCompletion(t *testing.T) {
	f := newExamTestSetup(t)
	draft := f.courseDraft(t, "学员进度")
	if err := services.CourseService.Publish(f.svc, draft.CourseID, draft.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	id, err := services.LearningService.JoinCourse(f.svc, draft.CourseID)
	if err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/v1/org/courses/learning/%d/chapters/%d", id, draft.Lessons[0].ID)
	detail := fmt.Sprintf("/api/v1/org/training/course-enrollments/%d", id)
	const body = `{"complete":true}`
	f.call("POST", path+"/study", "", body, httpx.CodeUnauthorized, nil)
	f.call("POST", path+"/study", f.peerToken, body, httpx.CodeNotFound, nil)
	f.call("POST", path+"/study", f.otherToken, body, httpx.CodeNotFound, nil)
	f.call("POST", path+"/study", f.token, `{"seconds":31}`, httpx.CodeInvalidParam, nil)
	f.call("POST", path+"/study", f.token, body, httpx.CodeConflict, nil)
	f.call("POST", path+"/open", f.token, "", httpx.CodeOK, nil)
	f.call("POST", path+"/study", f.token, `{"baseSeconds":-1}`, httpx.CodeInvalidParam, nil)
	progress := f.svc.Q.CourseChapterProgress
	for _, pulse := range []struct {
		body string
		want int64
	}{
		{`{"baseSeconds":0,"seconds":30}`, 30},
		{`{"baseSeconds":0,"seconds":30}`, 30},
		{`{"baseSeconds":30,"seconds":5}`, 35},
		{`{"seconds":1}`, 36},
	} {
		// Let enough time pass for the server's wall-clock cap to allow a duplicate.
		if _, err := progress.Where(progress.EnrollmentID.Eq(id)).UpdateSimple(progress.LastStudiedAt.Value(time.Now().Add(-time.Minute))); err != nil {
			t.Fatal(err)
		}
		var saved dto.StudyResult
		f.call("POST", path+"/study", f.token, pulse.body, httpx.CodeOK, &saved)
		if saved.StudySeconds != pulse.want {
			t.Fatalf("%s: got %d seconds, want %d", pulse.body, saved.StudySeconds, pulse.want)
		}
	}
	var result dto.StudyResult
	f.call("POST", path+"/study", f.token, body, httpx.CodeOK, &result)
	if result.CompletedAt == nil || !result.CourseCompleted {
		t.Fatalf("missing completion: %+v", result)
	}
	f.call("POST", path+"/study", f.token, body, httpx.CodeOK, nil)
	const overview = "/api/v1/org/learning-overview"
	f.call("GET", overview, "", "", httpx.CodeUnauthorized, nil)
	now := time.Now()
	soon := now.Add(time.Hour)
	for n, issue := range []model.CertificateIssue{{}, {ExpiresAt: &soon}, {RevokedAt: &now}, {Review: true}, {ExpiresAt: &now}} {
		issue.UserID = f.svc.User
		issue.Number = fmt.Sprint(n)
		issue.Token = issue.Number
		issue.Evidence = issue.Number
		if err := f.svc.Q.CertificateIssue.Create(&issue); err != nil {
			t.Fatal(err)
		}
	}
	for _, token := range []string{f.token, f.peerToken, f.otherToken} {
		var stats dto.LearningOverview
		f.call("GET", overview, token, "", httpx.CodeOK, &stats)
		var seconds int64
		for _, day := range stats.Days {
			seconds += day.Seconds
		}
		var completed, study, valid int64
		if token == f.token {
			completed, study, valid = 1, 36, 2
		}
		if len(stats.Days) != 30 || stats.CompletedCourses != completed ||
			stats.StudySeconds != study ||
			seconds != study ||
			stats.ValidCertificates != valid {
			t.Fatalf("unexpected overview: %+v", stats)
		}
	}
	f.call("GET", detail, f.peerToken, "", httpx.CodeForbidden, nil)
	var chapters []dto.CourseLesson
	f.call("GET", detail, f.token, "", httpx.CodeOK, &chapters)
	if len(chapters) != 1 || chapters[0].CompletedAt == nil ||
		!chapters[0].CompletedAt.Equal(*result.CompletedAt) {
		t.Fatalf("unexpected chapters: %+v", chapters)
	}
}

func TestLearnerChapterOpen(t *testing.T) {
	f := newExamTestSetup(t)
	create := func(title string) (uint64, uint64) {
		t.Helper()
		draft := f.courseDraft(t, title)
		if err := services.CourseService.Publish(f.svc, draft.CourseID, draft.UpdatedAt); err != nil {
			t.Fatal(err)
		}
		id, err := services.LearningService.JoinCourse(f.svc, draft.CourseID)
		if err != nil {
			t.Fatal(err)
		}
		return id, draft.Lessons[0].ID
	}
	first, chapter := create("甲")
	second, other := create("乙")
	third, _ := create("丙")
	fourth, _ := create("丁")
	const path = "/api/v1/org/courses/learning/%d/chapters/%d/open"
	open := fmt.Sprintf(path, first, chapter)
	f.call("POST", open, "", "", httpx.CodeUnauthorized, nil)
	f.call("POST", open, f.peerToken, "", httpx.CodeNotFound, nil)
	f.call("POST", open, f.otherToken, "", httpx.CodeNotFound, nil)
	f.call("POST", fmt.Sprintf(path, first, 0), f.token, "", httpx.CodeInvalidParam, nil)
	f.call("POST", fmt.Sprintf(path, first, other), f.token, "", httpx.CodeNotFound, nil)

	const records = "/api/v1/org/training/course-enrollments"
	f.call("GET", records, f.peerToken, "", httpx.CodeForbidden, nil)
	var before dto.PageResult[dto.CourseEnrollmentRecord]
	f.call("GET", records, f.token, "", httpx.CodeOK, &before)
	for _, row := range before.Items {
		if row.Name != "exam-learner" {
			t.Fatalf("expected account as fallback, got %q", row.Name)
		}
		if row.LastOpenedAt != nil || row.LastOpenedChapterTitle != "" {
			t.Fatal("enrollment or rejected request recorded a chapter open")
		}
	}
	f.call("POST", fmt.Sprintf(path, second, other), f.token, "", httpx.CodeOK, nil)
	f.call("POST", open, f.token, "", httpx.CodeOK, nil)
	var home dto.HomeCourses
	f.call("GET", "/api/v1/org/learner-home/courses", f.token, "", httpx.CodeOK, &home)
	if len(home.Items) != 4 || home.Items[0].ID != first || home.Items[1].ID != second ||
		home.Items[2].ID != fourth || home.Items[3].ID != third {
		t.Fatalf("unexpected order: %+v", home)
	}
	const mine = "/api/v1/org/courses?group=mine&pageSize=1"
	var page dto.PageResult[dto.LearningItem]
	f.call("GET", mine, f.token, "", httpx.CodeOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != first {
		t.Fatalf("expected recently opened course on first page: %+v", page)
	}
	f.call("GET", mine+"&page=4", f.token, "", httpx.CodeOK, &page)
	if len(page.Items) != 1 || page.Items[0].ID != third {
		t.Fatalf("expected earliest unopened course on last page: %+v", page)
	}
	var after dto.PageResult[dto.CourseEnrollmentRecord]
	f.call("GET", records+"?title=甲", f.token, "", httpx.CodeOK, &after)
	if len(after.Items) != 1 || after.Items[0].LastOpenedAt == nil ||
		after.Items[0].LastOpenedChapterTitle != "第一章" {
		t.Fatalf("unexpected last opened chapter: %+v", after)
	}
}

func TestProgressFollowsPublishedOutline(t *testing.T) {
	f := newExamTestSetup(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	input := dto.CourseDraftInput{
		Title:      "顺序学习",
		Summary:    "章节进度",
		Sequential: true,
		Lessons: []dto.CourseLessonInput{
			{Title: "甲", Kind: enums.LessonKindText, Content: "甲"},
			{Title: "乙", Kind: enums.LessonKindText, Content: "乙"},
		},
	}
	draft, err := services.CourseService.SaveDraft(f.svc, 0, input, nil, nil)
	check(err)
	course := draft.CourseID
	check(services.CourseService.Publish(f.svc, course, draft.UpdatedAt))
	id, err := services.LearningService.JoinCourse(f.svc, course)
	check(err)
	detail := func() dto.LearningDetail {
		t.Helper()
		d, err := services.LearningService.Detail(f.svc, "learning", id)
		check(err)
		return d
	}
	first, second := draft.Lessons[0].ID, draft.Lessons[1].ID
	input.Lessons[0].ID = first
	input.Lessons[1].ID = second
	if d := detail(); !d.Lessons[1].Locked || d.Lessons[1].Content != nil || d.StartedAt != nil {
		t.Fatal(d)
	}
	if services.LearningService.OpenChapter(f.svc, id, second) == nil {
		t.Fatal("opened locked chapter")
	}
	complete := func(chapter uint64) {
		t.Helper()
		check(services.LearningService.OpenChapter(f.svc, id, chapter))
		_, err := services.LearningService.StudyChapter(
			f.svc,
			id,
			chapter,
			dto.StudyInput{Complete: true},
		)
		check(err)
	}
	complete(first)
	if d := detail(); d.Progress != 50 || d.Lessons[1].Locked || d.CompletedAt != nil {
		t.Fatal(d)
	}
	complete(second)
	if d := detail(); d.Progress != 100 || d.CompletedAt == nil {
		t.Fatal(d)
	}
	save := func() dto.SavedCourseDraft {
		t.Helper()
		edit, err := services.CourseService.Editable(f.svc, course)
		check(err)
		input.BaseUpdatedAt = edit.UpdatedAt
		saved, err := services.CourseService.SaveDraft(f.svc, course, input, nil, nil)
		check(err)
		return saved
	}
	input.Lessons = append(
		input.Lessons,
		dto.CourseLessonInput{Title: "丙", Kind: enums.LessonKindText, Content: "丙"},
	)
	input.Lessons[0], input.Lessons[1] = input.Lessons[1], input.Lessons[0]
	input.CompletionMode = "duration"
	input.DefaultRequiredSeconds = 300
	next := save()
	if detail().Progress != 100 {
		t.Fatal("unpublished draft affected progress")
	}
	check(services.CourseService.Publish(f.svc, course, next.UpdatedAt))
	d := detail()
	if d.ChapterCount != 3 || d.CompletedChapterCount != 2 || d.CompletedAt != nil ||
		d.Lessons[0].ID != second {
		t.Fatal(d)
	}
	third := d.Lessons[2].ID
	check(services.LearningService.OpenChapter(f.svc, id, third))
	if _, err = services.LearningService.StudyChapter(f.svc, id, third, dto.StudyInput{Complete: true, Seconds: 30}); err == nil {
		t.Fatal("early completion")
	}
	input.Lessons = input.Lessons[:2]
	next = save()
	check(services.CourseService.Publish(f.svc, course, next.UpdatedAt))
	if d = detail(); d.CompletedAt == nil || d.Progress != 100 || d.ChapterCount != 2 {
		t.Fatal(d)
	}
}

func TestLearnerHomeOpenExamCount(t *testing.T) {
	f := newExamTestSetup(t)
	f.input.Publish = true
	for i := 0; i < 7; i++ {
		f.input.Title = fmt.Sprintf("考试 %d", i)
		if _, err := services.ExamService.Save(f.svc, "", f.input); err != nil {
			t.Fatal(err)
		}
	}
	var plan dto.HomeSchedule
	f.call("GET", "/api/v1/org/learner-home/schedule", f.token, "", httpx.CodeOK, &plan)
	if plan.OpenExams != 7 || len(plan.Tasks) != 5 {
		t.Fatal(plan)
	}
}
