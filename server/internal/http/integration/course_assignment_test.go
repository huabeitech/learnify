package integration

import (
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
)

func TestFixedCourseAssignments(t *testing.T) {
	f := newTrainingFixture(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	draft := f.courseDraft(t, "安全培训")
	const path = "/api/v1/org/training/course-assignments"
	const mine = "/api/v1/org/courses?group=mine"
	const schedule = "/api/v1/org/learner-home/schedule"
	f.call("GET", path, "", "", httpx.CodeUnauthorized, nil)
	f.call("GET", path, f.peerToken, "", httpx.CodeForbidden, nil)
	f.call("POST", path, f.peerToken, "{}", httpx.CodeForbidden, nil)
	user := f.svc.User
	in := dto.AssignmentInput{
		AssignmentFields: dto.AssignmentFields{Title: "全员培训"},
		CourseID:         draft.CourseID,
		Audience:         dto.ExamAudience{Audience: dto.Audience{All: true}},
	}
	if _, err := services.CourseService.Assign(f.svc, 0, in); err == nil {
		t.Fatal("assigned a draft")
	}
	check(services.CourseService.Publish(f.svc, draft.CourseID, draft.UpdatedAt))
	id, err := services.CourseService.Assign(f.svc, 0, in)
	check(err)
	task := fmt.Sprintf("%s/%d", path, id)
	f.call("GET", task+"/members", f.otherToken, "", httpx.CodeNotFound, nil)
	f.call("GET", task+"/members", f.peerToken, "", httpx.CodeForbidden, nil)
	f.call("GET", mine+"&kind=invalid", f.token, "", httpx.CodeInvalidParam, nil)
	if err = services.CourseService.SetListed(f.svc, draft.CourseID, false); err == nil {
		t.Fatal("unlisted assigned course")
	}
	// Changes to the employee directory must not change a published roster.
	check(f.svc.Q.User.Create(&model.User{Username: new("new-staff")}))
	var roster dto.PageResult[dto.AssignmentMember]
	f.call("GET", task+"/members?state=pending", f.token, "", httpx.CodeOK, &roster)
	if roster.Total != 3 {
		t.Fatalf("roster drift: %+v", roster)
	}
	var member uint64
	for _, m := range roster.Items {
		if m.Name == "exam-learner" {
			member = m.ID
		}
	}
	check(services.CourseService.RemoveAssignmentMember(f.svc, id, member))
	var list dto.PageResult[dto.LearningItem]
	f.call("GET", mine, f.token, "", httpx.CodeOK, &list)
	if list.Total != 0 {
		t.Fatal(list)
	}
	preview, err := services.CourseService.PreviewAssignment(f.svc, id, in)
	check(err)
	if preview.Total != 2 || preview.Existing != 2 {
		t.Fatal(preview)
	}
	for i := 0; i < 2; i++ {
		_, err = services.CourseService.Assign(f.svc, id, in)
		check(err)
	}
	f.call("GET", task+"/members", f.token, "", httpx.CodeOK, &roster)
	if roster.Total != 4 {
		t.Fatal(roster)
	}
	if err = services.CourseService.RemoveAssignmentMember(f.svc, id, member+100); err == nil {
		t.Fatal("removed unknown member")
	}
	deadline := time.Now().Add(time.Hour).Truncate(time.Second)
	in.DeadlineAt = &deadline
	in.Audience = dto.ExamAudience{Audience: dto.Audience{Users: []string{user, user}}}
	second, err := services.CourseService.Assign(f.svc, 0, in)
	check(err)
	f.call("GET", mine+"&state=pending&kind=required", f.token, "", httpx.CodeOK, &list)
	if list.Total != 1 || !list.Items[0].Library || !list.Items[0].Required ||
		list.Items[0].DeadlineAt == nil ||
		!list.Items[0].DeadlineAt.Equal(deadline) {
		t.Fatal(list)
	}
	var tasks dto.HomeSchedule
	f.call("GET", schedule, f.token, "", httpx.CodeOK, &tasks)
	if tasks.PendingCourses != 1 || len(tasks.Tasks) != 1 || tasks.Tasks[0].Kind != "course" ||
		tasks.Tasks[0].At == nil ||
		!tasks.Tasks[0].At.Equal(deadline) {
		t.Fatal(tasks)
	}
	if n, err := f.svc.Q.CourseEnrollment.Count(); err != nil || n != 0 {
		t.Fatal("unexpected enrollment", n, err)
	}
	enrollment, err := services.LearningService.JoinCourse(f.svc, draft.CourseID)
	check(err)
	check(services.LearningService.OpenChapter(f.svc, enrollment, draft.Lessons[0].ID))
	_, err = services.LearningService.StudyChapter(
		f.svc,
		enrollment,
		draft.Lessons[0].ID,
		dto.StudyInput{Complete: true},
	)
	check(err)
	f.call("GET", schedule, f.token, "", httpx.CodeOK, &tasks)
	if tasks.PendingCourses != 0 || len(tasks.Tasks) != 0 {
		t.Fatal(tasks)
	}
	preview, err = services.CourseService.PreviewAssignment(f.svc, 0, in)
	check(err)
	if preview.Completed != 1 {
		t.Fatal(preview)
	}
	var stats dto.PageResult[dto.Assignment]
	f.call("GET", path, f.token, "", httpx.CodeOK, &stats)
	if stats.Total != 2 || stats.Items[0].Completed != 1 || stats.Items[1].Completed != 1 {
		t.Fatal(stats)
	}
	target := fmt.Sprintf("%s/%d/members", path, second)
	f.call("GET", target+"?timing=onTime", f.token, "", httpx.CodeOK, &roster)
	if roster.Total != 1 {
		t.Fatal(roster)
	}
	sooner := deadline.Add(-time.Minute)
	if err := services.CourseService.UpdateAssignment(f.svc, second, dto.AssignmentFields{Title: "提前截止", DeadlineAt: &sooner}); err == nil {
		t.Fatal("shortened an existing deadline")
	}
	later := deadline.Add(time.Hour)
	check(
		services.CourseService.UpdateAssignment(
			f.svc,
			second,
			dto.AssignmentFields{Title: "延期培训", DeadlineAt: &later},
		),
	)
	check(services.CourseService.RevokeAssignment(f.svc, second))
	check(services.CourseService.RevokeAssignment(f.svc, id))
	if _, err = services.CourseService.Assign(f.svc, id, in); err == nil {
		t.Fatal("changed revoked assignment")
	}
	f.call("GET", mine+"&kind=optional&state=done", f.token, "", httpx.CodeOK, &list)
	if list.Total != 1 || list.Items[0].ID != enrollment || list.Items[0].Required ||
		list.Items[0].Progress != 100 {
		t.Fatal(list)
	}
	check(services.CourseService.SetListed(f.svc, draft.CourseID, false))
}
