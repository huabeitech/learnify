package training

import (
	"context"
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/tenant"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestLearningAccessAndPublication(t *testing.T) {
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	check(err)
	conn, err := db.DB()
	check(err)
	t.Cleanup(func() { conn.Close() })
	check(db.AutoMigrate(model.Models...))
	tenant.Register(db)
	scoped := tenant.DB(db, tenant.WithOrganization(context.Background(), 1))
	user := model.User{Username: "learner"}
	check(scoped.Create(&user).Error)
	s := NewScope(scoped, user.ID)
	in := dto.CourseDraftInput{
		Title:   "学习测试",
		Summary: "从第一节开始学习",
		Lessons: []dto.CourseLessonInput{{Kind: enums.LessonKindText, Title: "第一节", Content: "正文"}},
	}
	in.Lessons = append(
		in.Lessons,
		dto.CourseLessonInput{Title: "第二节", Kind: enums.LessonKindText, Content: "正文"},
	)
	draft, err := TrainingService.SaveCourseDraft(s, 0, in, nil, nil)
	check(err)
	if err := TrainingService.SetCourseListed(s, draft.CourseID, true); err == nil {
		t.Fatal("listed unpublished draft")
	}
	check(TrainingService.PublishCourse(s, draft.CourseID, draft.UpdatedAt))
	page := dto.PageQuery{Page: 1, PageSize: 10}
	list, err := TrainingService.LearningList(s, "library", "学习", 0, page, "", "")
	check(err)
	if list.Total != 1 || list.Items[0].LessonCount != 2 || list.Items[0].Summary != in.Summary {
		t.Fatalf("catalog: %+v", list)
	}
	category := model.CourseCategory{Name: "测试分类"}
	check(scoped.Create(&category).Error)
	categories, err := TrainingService.LearningCategories(s)
	check(err)
	if len(categories) != 0 {
		t.Fatal("empty category visible")
	}
	check(
		scoped.Model(&model.Course{}).
			Where("id = ?", draft.CourseID).
			Update("category_id", category.ID).
			Error,
	)
	categories, err = TrainingService.LearningCategories(s)
	check(err)
	if len(categories) != 1 || categories[0].Name != category.Name {
		t.Fatalf("categories: %+v", categories)
	}
	for _, tc := range []struct {
		id      uint64
		keyword string
		total   int64
	}{
		{category.ID, "学习", 1}, {category.ID + 1, "", 0}, {category.ID, "不存在", 0},
	} {
		filtered, err := TrainingService.LearningList(s, "library", tc.keyword, tc.id, page, "", "")
		check(err)
		if filtered.Total != tc.total {
			t.Fatalf("filtered: %+v", filtered)
		}
	}
	course := s.Q.Course
	_, err = course.Where(course.ID.Eq(draft.CourseID)).
		UpdateSimple(course.CoverURL.Value("/test-cover"))
	check(err)
	before, err := course.Where(course.ID.Eq(draft.CourseID)).First()
	check(err)
	count, err := TrainingService.RecordCourseView(s, "library", draft.CourseID)
	check(err)
	if count != 1 {
		t.Fatalf("first detail view = %d", count)
	}
	id, err := TrainingService.JoinCourse(s, draft.CourseID)
	check(err)
	home, err := TrainingService.HomeCourses(s)
	if err != nil {
		t.Fatal(err)
	}
	if !home.Mine || len(home.Items) == 0 || home.Items[0].ID != id ||
		home.Items[0].CourseID != draft.CourseID {
		t.Fatal(home)
	}
	again, err := TrainingService.JoinCourse(s, draft.CourseID)
	check(err)
	if id != again {
		t.Fatal("duplicate enrollment")
	}
	count, err = TrainingService.RecordCourseView(s, "learning", id)
	check(err)
	after, err := course.Where(course.ID.Eq(draft.CourseID)).First()
	check(err)
	if count != 2 || after.ViewCount != 2 || after.LearnerCount != 1 ||
		!before.UpdatedAt.Equal(after.UpdatedAt) {
		t.Fatalf("unexpected course counters or modification time: %+v", after)
	}
	if _, err := TrainingService.LearningList(s, "required", "", 0, page, "", ""); err == nil {
		t.Fatal("retired assignment group still available")
	}
	mine, err := TrainingService.LearningList(s, "mine", "", 0, page, "", "")
	check(err)
	if mine.Total != 1 || mine.Items[0].ID != id || mine.Items[0].ViewCount != 2 ||
		mine.Items[0].LearnerCount != 1 || mine.Items[0].CoverURL != fmt.Sprintf("/courses/learning/%d/cover", id) {
		t.Fatalf("unexpected enrolled courses: %+v", mine)
	}
	check(TrainingService.SetCourseListed(s, draft.CourseID, false))
	if _, err := TrainingService.RecordCourseView(s, "library", draft.CourseID); err == nil {
		t.Fatal("counted closed course")
	}
	for _, group := range []string{"mine"} {
		mine, err := TrainingService.LearningList(s, group, "", 0, page, "", "")
		check(err)
		if mine.Total != 1 || mine.Items[0].Listed || mine.Items[0].CoverURL != "" {
			t.Fatalf("hidden enrollment in %s: %+v", group, mine)
		}
		record := mine.Items[0].ID
		if _, err = TrainingService.LearningDetail(s, "learning", record); err == nil {
			t.Fatal("read unlisted course")
		}
		if _, err = TrainingService.LearningCover(s, "learning", record); err == nil {
			t.Fatal("read unlisted cover")
		}
	}
	catalog, err := TrainingService.LearningList(s, "library", "", 0, page, "", "")
	check(err)
	if catalog.Total != 0 {
		t.Fatal("unlisted course in library")
	}
	categories, err = TrainingService.LearningCategories(s)
	check(err)
	if len(categories) != 0 {
		t.Fatal("unlisted course category visible")
	}
	edit, err := TrainingService.EditableCourse(s, draft.CourseID)
	check(err)
	in.BaseUpdatedAt = edit.UpdatedAt
	in.Lessons[0].ID = draft.Lessons[0].ID
	in.Lessons[1].ID = draft.Lessons[1].ID
	in.Lessons[0], in.Lessons[1] = in.Lessons[1], in.Lessons[0]
	in.Title = "第二版"
	in.Summary = "第二版的内容"
	next, err := TrainingService.SaveCourseDraft(s, draft.CourseID, in, nil, nil)
	check(err)

	if _, err = TrainingService.LearningDetail(s, "library", draft.CourseID); err == nil {
		t.Fatal("closed course preview")
	}
	check(TrainingService.SetCourseListed(s, draft.CourseID, true))
	detail, err := TrainingService.LearningDetail(s, "learning", id)
	check(err)
	if detail.Title != draft.Title || detail.Summary != draft.Summary {
		t.Fatal("saving a draft changed the visible course")
	}
	stranger := NewScope(scoped, uuid.NewString())
	if _, err = TrainingService.LearningDetail(stranger, "learning", id); err == nil {
		t.Fatal("read another learner's enrollment")
	}
	otherOrg := NewScope(tenant.DB(db, tenant.WithOrganization(context.Background(), 2)), user.ID)
	if _, err = TrainingService.LearningDetail(otherOrg, "learning", id); err == nil {
		t.Fatal("cross-organization read")
	}
	if _, err := TrainingService.RecordCourseView(otherOrg, "library", draft.CourseID); err == nil {
		t.Fatal("counted a cross-organization view")
	}
	if _, err := TrainingService.RecordCourseView(stranger, "learning", id); err == nil {
		t.Fatal("counted another learner's enrollment")
	}
	if err := TrainingService.PublishCourse(s, next.CourseID, time.Time{}); err == nil {
		t.Fatal("stale draft published")
	}
	detail, err = TrainingService.LearningDetail(s, "learning", id)
	check(err)
	if detail.Title != draft.Title {
		t.Fatal("failed publication changed the visible course")
	}
	next, err = TrainingService.EditableCourse(s, draft.CourseID)
	check(err)
	check(TrainingService.PublishCourse(s, next.CourseID, next.UpdatedAt))
	if TrainingService.PublishCourse(s, next.CourseID, next.UpdatedAt) == nil {
		t.Fatal("stale publish succeeded")
	}
	detail, err = TrainingService.LearningDetail(s, "learning", id)
	check(err)
	if len(detail.Lessons) != 2 || detail.Title != next.Title ||
		detail.Lessons[0].ID != draft.Lessons[1].ID ||
		detail.EnrollmentID != id ||
		detail.Summary != in.Summary {
		t.Fatalf("invalid visible course after publication: %+v", detail)
	}
	if detail.ViewCount != 2 || detail.LearnerCount != 1 {
		t.Fatalf("unexpected counts after publication: %+v", detail.CourseStats)
	}

	check(TrainingService.SetCourseListed(s, draft.CourseID, false))
	if err := TrainingService.DeleteCourse(otherOrg, draft.CourseID); !missing(err) {
		t.Fatalf("another organization could target this course: %v", err)
	}
	historical, err := s.progressTotals([]uint64{id})
	check(err)
	check(TrainingService.DeleteCourse(s, draft.CourseID))
	archivedTotals, err := s.progressTotals([]uint64{id})
	check(err)
	beforeDeletion, archived := historical[id], archivedTotals[id]
	if beforeDeletion.ChapterCount == 0 || archived.ChapterCount != beforeDeletion.ChapterCount ||
		archived.CompletedChapterCount != beforeDeletion.CompletedChapterCount || archived.StudySeconds != beforeDeletion.StudySeconds {
		t.Fatalf(
			"course deletion changed chapter history: before=%+v after=%+v",
			beforeDeletion,
			archived,
		)
	}
	lessons, err := TrainingService.EnrollmentDetail(s, id)
	check(err)
	if len(lessons) != beforeDeletion.ChapterCount {
		t.Fatalf("course deletion changed enrollment detail: %+v", lessons)
	}
	for _, group := range []string{"library", "mine"} {
		hidden, err := TrainingService.LearningList(s, group, "", 0, page, "", "")
		check(err)
		if hidden.Total != 0 || len(hidden.Items) != 0 {
			t.Fatalf("deleted course in %s: %+v", group, hidden)
		}
	}
	if _, err := TrainingService.LearningDetail(s, "learning", id); !missing(err) {
		t.Fatalf("deleted course readable: %v", err)
	}
	var deleted model.Course
	check(scoped.Unscoped().First(&deleted, draft.CourseID).Error)
	if !deleted.DeletedAt.Valid || deleted.PublishedAt == nil {
		t.Fatalf("invalid deletion marker: %+v", deleted)
	}
	e := s.Q.CourseEnrollment
	records, err := e.Where(e.CourseID.Eq(draft.CourseID)).Count()
	check(err)
	if records != 1 {
		t.Fatal("course deletion changed enrollments")
	}
}
