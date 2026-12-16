package http

import (
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"testing"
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
	draft, err := f.svc.SaveCourseDraft(
		0,
		dto.CourseDraftInput{
			Title:   "课程",
			Summary: "简介",
			Lessons: []dto.CourseLessonInput{
				{Kind: enums.LessonKindText, Title: "第一章", Content: "内容"},
			},
		},
		nil,
		nil,
	)
	check(err)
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
