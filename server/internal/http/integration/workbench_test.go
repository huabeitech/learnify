package integration

import (
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
)

func TestWorkbenchScope(t *testing.T) {
	f := newTrainingFixture(t)
	const path = "/api/v1/org/training/workbench"
	f.call("GET", path, "", "", httpx.CodeUnauthorized, nil)
	f.call("GET", path, f.peerToken, "", httpx.CodeForbidden, nil)
	f.input.Publish = true
	id, err := services.ExamService.Save(f.svc, "", f.input)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	p := model.Practice{Title: "练习", CreatedBy: f.svc.User, PublishedAt: &now}
	if err = f.svc.Q.Practice.Create(&p); err != nil {
		t.Fatal(err)
	}
	draft := f.courseDraft(t, "课程")
	if err = services.CourseService.Publish(f.svc, draft.CourseID, draft.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	if _, err = services.LearningService.JoinCourse(f.svc, draft.CourseID); err != nil {
		t.Fatal(err)
	}
	progress := model.PracticeProgress{
		PracticeID:       p.ID,
		UserID:           f.svc.User,
		StartedAt:        now,
		FirstCompletedAt: &now,
	}
	if err = f.svc.Q.PracticeProgress.Create(&progress); err != nil {
		t.Fatal(err)
	}
	var closing dto.PageResult[dto.ExamSummary]
	f.call("GET", "/api/v1/org/training/exams?phase=closing", f.token, "", httpx.CodeOK, &closing)
	if closing.Total != 1 || closing.Items[0].ID != id {
		t.Fatal(closing)
	}
	var out dto.Workbench
	f.call("GET", path, f.token, "", httpx.CodeOK, &out)
	if out.Totals["users"] != 3 || out.Totals["questions"] != 1 || out.Totals["closing"] != 1 ||
		len(out.Schedule) != 2 ||
		out.Schedule[0].ID != id ||
		out.Schedule[0].Total != 2 ||
		out.Schedule[1].Title != "练习" {
		t.Fatalf("%+v", out)
	}
	if len(out.Courses) != 1 || out.Courses[0].Title != "课程" || len(out.Events) != 2 ||
		out.Events[0].Kind != "course" ||
		out.Events[1].Kind != "practice" {
		t.Fatal(out)
	}
	var other dto.Workbench
	f.call("GET", path, f.otherToken, "", httpx.CodeOK, &other)
	if other.Totals["users"] != 1 || other.Totals["questions"] != 0 || len(other.Schedule) != 0 ||
		len(other.Events) != 0 ||
		len(other.Courses) != 0 {
		t.Fatal(other)
	}
	restricted, err := services.Workbench(
		f.svc,
		dto.UserResponse{Permissions: []string{constant.PermissionCourseManage.Code}}.HasPermission,
	)
	if err != nil || len(restricted.Totals) != 1 || len(restricted.Schedule) != 0 {
		t.Fatal(restricted, err)
	}
}

func TestWorkbenchRecentCourses(t *testing.T) {
	f := newTrainingFixture(t)
	for _, title := range []string{"一", "二", "三", "四", "五", "六", "七", "草稿"} {
		draft := f.courseDraft(t, title)
		if title != "草稿" {
			if err := services.CourseService.Publish(f.svc, draft.CourseID, draft.UpdatedAt); err != nil {
				t.Fatal(err)
			}
		}
	}
	var out dto.Workbench
	f.call("GET", "/api/v1/org/training/workbench", f.token, "", httpx.CodeOK, &out)
	if len(out.Courses) != 6 || out.Courses[0].Title != "七" || out.Courses[5].Title != "二" {
		t.Fatal(out.Courses)
	}
}
