package services

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"strings"
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestCourseDraftCoverIsolation(t *testing.T) {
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
	config.SetCurrent(
		&config.Config{
			AppEnv:  "test",
			Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
		},
	)
	scoped := func(org uint64) *Scope {
		return NewScope(tenant.DB(db, tenant.WithOrganization(context.Background(), org)), "author")
	}
	author := scoped(1)
	var cover bytes.Buffer
	check(png.Encode(&cover, image.NewRGBA(image.Rect(0, 0, 16, 9))))
	in := dto.CourseDraftInput{
		Title:        "课程",
		Summary:      strings.Repeat("📚", 200),
		Introduction: ptr("<p>第一版</p>"),
		Lessons: []dto.CourseLessonInput{
			{Title: "正文", Kind: enums.LessonKindText, Content: "内容"},
		},
	}
	for _, summary := range []string{"", "  \n  ", strings.Repeat("课", 201)} {
		bad := in
		bad.Summary = summary
		if _, err := CourseService.SaveDraft(author, 0, bad, nil, nil); err == nil {
			t.Fatalf("accepted invalid summary %q", summary)
		}
	}
	first, err := CourseService.SaveDraft(author, 0, in, nil, cover.Bytes())
	check(err)
	// Publication independently validates saved content.
	v := author.Q.Course
	_, err = v.Where(v.ID.Eq(first.CourseID)).UpdateSimple(v.Summary.Value(""))
	check(err)
	incomplete, err := CourseService.Editable(author, first.CourseID)
	check(err)
	if incomplete.PublishIssue != "请输入课程摘要" ||
		CourseService.Publish(author, first.CourseID, incomplete.UpdatedAt) == nil {
		t.Fatal("incomplete draft published without a summary")
	}
	in.BaseUpdatedAt = incomplete.UpdatedAt
	first, err = CourseService.SaveDraft(author, first.CourseID, in, nil, nil)
	check(err)
	check(CourseService.Publish(author, first.CourseID, first.UpdatedAt))
	base, err := CourseService.Editable(author, first.CourseID)
	check(err)
	in.BaseUpdatedAt = base.UpdatedAt
	longIntroduction := "<p><strong>" + strings.Repeat("课程介绍", 1200) + "</strong>&amp;</p>"
	in.Introduction = &longIntroduction
	in.Lessons = append(
		in.Lessons,
		dto.CourseLessonInput{Title: "第二节", Kind: enums.LessonKindText, Content: "<p>正文</p>"},
	)
	next, err := CourseService.SaveDraft(author, first.CourseID, in, nil, cover.Bytes())
	check(err)
	if next.Introduction != longIntroduction {
		t.Fatal("long introduction did not round-trip")
	}
	if next.CoverURL == first.CoverURL || next.LessonCount != 2 {
		t.Fatal("draft must have its own cover and both content chapters")
	}
	page, err := CourseService.List(author, dto.PageQuery{Page: 1, PageSize: 10}, "", "", nil)
	check(err)
	if len(page.Items) != 1 || page.Items[0].LessonCount != 1 ||
		page.Items[0].CoverURL != first.CoverURL {
		t.Fatal("list mixed draft and published data")
	}
	lookupCover := func(url string) *storage.Location {
		t.Helper()
		v := author.Q.CourseDraft
		row, err := v.Where(v.CoverURL.Eq(url)).First()
		check(err)
		loc := courseCoverLocation(row.CourseContent)
		if loc == nil || !strings.HasPrefix(loc.ObjectKey, "test/course/cover/1/") {
			t.Fatalf("unexpected location %v", loc)
		}
		return loc
	}
	obsolete := lookupCover(next.CoverURL)
	in.BaseUpdatedAt = next.UpdatedAt

	in.RemoveCover = true
	in.Introduction = nil
	removed, err := CourseService.SaveDraft(author, first.CourseID, in, nil, nil)
	check(err)
	if removed.CoverURL != "" ||
		removed.Introduction != next.Introduction ||
		removed.Introduction == "" {
		t.Fatal("removing a cover should preserve the introduction")
	}

	if file, err := obsolete.Open(t.Context()); err == nil {
		file.Close()
		t.Fatal("unreferenced draft image still exists")
	}
	id := strings.TrimPrefix(first.CoverURL, courseCoverPath)
	f, err := CourseService.OpenCover(author, id)
	check(err)
	check(f.Close())
	if _, err := CourseService.OpenCover(scoped(2), id); !errors.Is(
		err,
		gorm.ErrRecordNotFound,
	) {
		t.Fatal("cross tenant cover", err)
	}
	check(CourseService.Publish(author, first.CourseID, removed.UpdatedAt))
	if _, err := CourseService.OpenCover(author, id); !missing(err) {
		t.Fatal("obsolete cover accessible", err)
	}
	detail, err := CourseService.Get(author, first.CourseID)
	check(err)
	if detail.CoverURL != "" || detail.Introduction != longIntroduction {
		t.Fatal("incorrect published content")
	}
	count, err := author.Q.Attachment.Count()
	check(err)
	if count != 0 {
		t.Fatal("course cover created an attachment")
	}
}

func TestCourseChapterBoundaries(t *testing.T) {
	folder := dto.CourseLessonInput{Title: "目录", Kind: "folder"}
	if validateCourseLessons([]dto.CourseLessonInput{folder}, nil, nil) == nil {
		t.Fatal("accepted a folder chapter")
	}
	if hasCourseBody("<p><br>&nbsp;</p>") || !hasCourseBody("<p>正文</p>") {
		t.Fatal("incorrect blank chapter validation")
	}
}

func TestCoursePDFAccessAndReplacement(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	if err = db.AutoMigrate(model.Models...); err != nil {
		t.Fatal(err)
	}
	tenant.Register(db)
	config.SetCurrent(
		&config.Config{
			AppEnv:  "test",
			Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
		},
	)
	scoped := func(id uint64) *Scope {
		return NewScope(tenant.DB(db, tenant.WithOrganization(t.Context(), id)), "author")
	}
	course := dto.CourseDraftInput{
		Title:   "PDF",
		Summary: "阅读课程手册",
		Lessons: []dto.CourseLessonInput{
			{Title: "手册", Kind: enums.LessonKindPDF, UploadKey: "pdf-1"},
			{Title: "图文", Kind: enums.LessonKindText, Content: "章节内容"},
		},
	}
	author := scoped(1)
	if err := entitlement.Provision(db, 1, 0); err != nil {
		t.Fatal(err)
	}
	first, err := CourseService.SaveDraft(author,
		0,
		course,
		map[string]dto.UploadFile{"pdf-1": {Name: "第一版.pdf", Data: []byte("%PDF-1.4\n%%EOF")}},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err = CourseService.Publish(author, first.CourseID, first.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	old := first.Lessons[0]
	user := model.User{Username: new("pdf-learner")}
	if err = author.DB.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	learner := NewScope(author.DB, user.ID)
	enrollment, err := LearningService.JoinCourse(learner, first.CourseID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = LearningService.PDF(learner, enrollment, old.ID); err != nil {
		t.Fatal(err)
	}
	must := mustSucceed(t)
	textChapter := first.Lessons[1].ID
	pos := dto.ReadingPosition{AttachmentID: *old.AttachmentID, Page: 1}
	must(LearningService.SaveReadingPosition(learner, enrollment, old.ID, pos))
	legacy, err := LearningService.Detail(learner, "learning", enrollment)
	must(err)
	if legacy.LastChapterID != old.ID {
		t.Fatal("expected previous document for enrollment without chapter history")
	}
	must(LearningService.OpenChapter(learner, enrollment, textChapter))
	pos.Page, pos.Offset = 2, .5
	must(LearningService.SaveReadingPosition(learner, enrollment, old.ID, pos))
	detail, err := LearningService.Detail(learner, "learning", enrollment)
	must(err)
	if detail.LastChapterID != textChapter || detail.Lessons[0].Position == nil ||
		*detail.Lessons[0].Position != pos {
		t.Fatal("late PDF position save changed the last opened chapter")
	}

	course.Lessons = course.Lessons[:1]
	course.Lessons[0].UploadKey = ""
	course.Lessons[0].AttachmentID = *old.AttachmentID
	if _, err = CourseService.SaveDraft(scoped(2), 0, course, nil, nil); err == nil {
		t.Fatal("another tenant referenced the PDF")
	}
	base, err := CourseService.Editable(author, first.CourseID)
	if err != nil {
		t.Fatal(err)
	}
	course.BaseUpdatedAt = base.UpdatedAt
	course.Lessons[0].ID = old.ID
	next, err := CourseService.SaveDraft(author, first.CourseID, course, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if next.Lessons[0].ID == old.ID {
		t.Fatal("published nodes were reused in the draft")
	}
	course.Lessons[0].ID = next.Lessons[0].ID
	course.BaseUpdatedAt = next.UpdatedAt
	course.Lessons[0].UploadKey = "pdf-2"
	course.Lessons[0].AttachmentID = 0
	next, err = CourseService.SaveDraft(author,
		first.CourseID,
		course,
		map[string]dto.UploadFile{"pdf-2": {Name: "第二版.pdf", Data: []byte("%PDF-1.5\n%%EOF")}},
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}
	if err := LearningService.OpenChapter(learner, enrollment, next.Lessons[0].ID); !missing(err) {
		t.Fatal("learner opened a draft chapter", err)
	}
	if _, err = LearningService.PDF(learner, enrollment, next.Lessons[0].ID); !missing(
		err,
	) {
		t.Fatal("learner downloaded a draft PDF", err)
	}
	if file, err := LearningService.PDF(learner, enrollment, old.ID); err != nil ||
		file.Name != "第一版.pdf" {
		t.Fatal("draft changed the visible PDF", err)
	}
	if err = CourseService.SetListed(author, first.CourseID, false); err != nil {
		t.Fatal(err)
	}
	if err := LearningService.OpenChapter(learner, enrollment, old.ID); err == nil {
		t.Fatal("learner opened an unlisted chapter")
	}
	if _, err = LearningService.PDF(learner, enrollment, old.ID); err == nil {
		t.Fatal("downloaded an unlisted PDF")
	}
	next, err = CourseService.Editable(author, first.CourseID)
	if err != nil {
		t.Fatal(err)
	}
	if err = CourseService.Publish(author, first.CourseID, next.UpdatedAt); err != nil {
		t.Fatal(err)
	}
	if _, err = LearningService.JoinCourse(learner, first.CourseID); err == nil {
		t.Fatal("publishing a revision listed the course")
	}
	must(CourseService.SetListed(author, first.CourseID, true))
	detail, err = LearningService.Detail(learner, "learning", enrollment)
	must(err)
	if detail.LastChapterID != 0 || detail.Lessons[0].Position != nil {
		t.Fatal("deleted chapter or replaced attachment was restored")
	}
	must(CourseService.SetListed(author, first.CourseID, false))
	file, err := CourseService.PDF(author, old.ID)
	if err != nil || file.Name != "第二版.pdf" {
		t.Fatal("PDF replacement lost", err)
	}
	if _, err = CourseService.PDF(scoped(2), old.ID); err == nil {
		t.Fatal("another tenant downloaded the PDF")
	}
	for status, want := range map[string]int64{"unlisted": 1, "draft": 0} {
		page, err := CourseService.List(
			author,
			dto.PageQuery{Page: 1, PageSize: 10},
			"",
			status,
			nil,
		)
		if err != nil || page.Total != want {
			t.Fatalf("filter %s: %+v %v", status, page, err)
		}
	}
	if err = CourseService.Delete(author, first.CourseID); err != nil {
		t.Fatal(err)
	}
	if _, err := CourseService.PDF(author, old.ID); !missing(err) {
		t.Fatalf("deleted course PDF accessible: %v", err)
	}

}

func TestAttachmentStorageLimit(t *testing.T) {
	db := openAuthTestDB(t)
	tenant.Register(db)
	config.SetCurrent(&config.Config{
		AppEnv:  "test",
		Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
	})
	author := NewScope(db, "author")
	policy := entitlement.Default()
	policy.Storage = 1
	if err := db.Create(&model.OrganizationEntitlement{OrganizationID: 1, Policy: entitlement.JSON(policy), Version: 1}).Error; err != nil {
		t.Fatal(err)
	}
	upload := func(size int) error {
		return author.Tx(func(tx *Scope) error {
			_, err := AttachmentService.Upload(
				tx.DB.Statement.Context,
				tx.Q,
				storage.CourseMaterial,
				"quota.pdf",
				make([]byte, size),
				tx.User,
			)
			return err
		})
	}
	if err := upload(1 << 20); err != nil {
		t.Fatal(err)
	}
	var limit *httpx.CodeError
	if err := upload(1); !errors.As(err, &limit) || limit.Code != httpx.CodeConflict {
		t.Fatalf("超出存储容量 1 字节应返回冲突，实际为 %v", err)
	}
}
