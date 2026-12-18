package http

import (
	"fmt"
	"testing"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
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
	id, err := f.svc.SaveExam("", f.input)
	check(err)
	if p := plan(f.token); len(p.Tasks) != 1 || p.Tasks[0].ID != id || p.Records {
		t.Fatal(p)
	}
	check(f.svc.StartLearnerExam(id, 1))
	live := plan(f.token)
	if len(live.Tasks) != 1 || live.Tasks[0].AttemptID == "" || live.RefreshAt == nil {
		t.Fatal(live)
	}
	check(f.svc.SubmitLearnerExam(id, live.Tasks[0].AttemptID))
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
	check(f.svc.PublishCourse(draft.CourseID, draft.UpdatedAt))
	if c := catalog(f.peerToken); len(c.Items) != 1 || c.Mine {
		t.Fatal(c)
	}
	enrollment, err := f.svc.JoinCourse(draft.CourseID)
	check(err)
	if c := catalog(f.token); len(c.Items) != 1 || !c.Mine || c.Items[0].ID != enrollment {
		t.Fatal(c)
	}
	if c := catalog(f.otherToken); len(c.Items) != 0 {
		t.Fatal(c)
	}
	check(f.svc.SetCourseListed(draft.CourseID, false))
	if c := catalog(f.token); len(c.Items) != 0 || c.Mine {
		t.Fatal(c)
	}
}

func (f examTestSetup) courseDraft(t *testing.T, title string) dto.SavedCourseDraft {
	t.Helper()
	draft, err := f.svc.SaveCourseDraft(0, dto.CourseDraftInput{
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

func TestLearnerChapterOpen(t *testing.T) {
	f := newExamTestSetup(t)
	create := func(title string) (uint64, uint64) {
		t.Helper()
		draft := f.courseDraft(t, title)
		if err := f.svc.PublishCourse(draft.CourseID, draft.UpdatedAt); err != nil {
			t.Fatal(err)
		}
		id, err := f.svc.JoinCourse(draft.CourseID)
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
