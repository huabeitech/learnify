package agent

import (
	"archive/zip"
	"bytes"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"learnify/server/internal/config"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
)

func TestCourseConversionLifecycle(t *testing.T) {
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	db, svc := testOrganization(t)
	cfg := &config.Config{
		AppEnv:  "test",
		Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
		Agent:   config.AgentConfig{Token: uuid.NewString()},
	}
	config.SetCurrent(cfg)
	ctx := svc.DB.Statement.Context
	var word bytes.Buffer
	z := zip.NewWriter(&word)
	for path, body := range map[string]string{
		"[Content_Types].xml": `<Types><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"word/document.xml":   "<document/>",
	} {
		w, e := z.Create(path)
		must(e)
		_, e = w.Write([]byte(body))
		must(e)
	}
	must(z.Close())
	for name, data := range map[string][]byte{"fake.docx": []byte("%PDF-"), "test.pptx": word.Bytes(), "broken.pdf": word.Bytes(), "empty.docx": nil, "large.pdf": make([]byte, 10<<20+1)} {
		if _, e := training.TrainingService.UploadCourseDocument(svc, name, data); e == nil {
			t.Fatalf("accepted %s", name)
		}
	}
	doc, e := training.TrainingService.UploadCourseDocument(svc, "制度.DOCX", word.Bytes())
	must(e)
	if doc.Status != "processing" {
		t.Fatal(doc)
	}
	a := svc.Q.Attachment
	_, e = a.Where(a.ID.Eq(doc.ID)).UpdateSimple(a.CreatedAt.Value(time.Now().Add(-time.Minute)))
	must(e)
	waiting, e := training.TrainingService.CourseDocument(svc, doc.ID, false)
	must(e)
	if waiting.Status != "processing" || waiting.Hint == "" {
		t.Fatal("missing offline conversion hint")
	}
	foreign := training.NewScope(
		tenant.DB(db, tenant.WithOrganization(ctx, tenant.ID(svc.DB)+1)),
		svc.User,
	)
	if _, e = training.TrainingService.CourseDocumentFile(foreign, doc.ID, true); e == nil {
		t.Fatal("cross tenant original")
	}
	if _, e = training.TrainingService.CourseDocumentFile(svc, doc.ID, false); e == nil {
		t.Fatal("preview before processing")
	}
	in := dto.CourseDraftInput{
		Title:   "制度",
		Summary: "课程",
		Lessons: []dto.CourseLessonInput{
			{Kind: enums.LessonKindPDF, Title: "文档", AttachmentID: doc.ID},
		},
	}
	draft, e := training.TrainingService.SaveCourseDraft(svc, 0, in, nil, nil)
	must(e)
	publish := func() error { return training.TrainingService.PublishCourse(svc, draft.CourseID, draft.UpdatedAt) }
	if draft.PublishIssue == "" || publish() == nil {
		t.Fatal("published pending document")
	}
	api := remoteTest{t: t, router: gin.New(), worker: uuid.NewString(), token: cfg.Agent.Token}
	Routes(api.router)
	api.call(
		"POST",
		"/workers/register",
		"",
		agentapi.Worker{
			ID:           api.worker,
			Agents:       []agentapi.Key{agentapi.DocumentConvert},
			Capabilities: []string{"docx"},
			Capacity:     1,
			Status:       "ready",
			StartedAt:    time.Now(),
		},
		200,
		nil,
	)
	waiting, e = training.TrainingService.CourseDocument(svc, doc.ID, false)
	must(e)
	if waiting.Hint != "" {
		t.Fatal("compatible agent online", waiting.Hint)
	}
	claim := func() {
		api.base = ""
		var lease agentapi.Task
		api.call("POST", "/tasks/claim", uuid.NewString(), nil, 200, &lease)
		if lease.Key != agentapi.DocumentConvert {
			t.Fatal(lease)
		}
		api.base = "/tasks/" + strconv.FormatUint(lease.ID, 10)
		api.lease = lease.LeaseToken
		var source []byte
		api.call("GET", "/inputs/1", "", nil, 200, &source)
		if !bytes.Equal(source, word.Bytes()) {
			t.Fatal("incorrect input")
		}
	}
	claim()
	api.call(
		"POST",
		"/finish",
		uuid.NewString(),
		agentapi.Finish{Status: "failed", Message: "无法转换"},
		200,
		nil,
	)
	failed, e := training.TrainingService.CourseDocument(svc, doc.ID, false)
	must(e)
	if failed.Error != "无法转换" || failed.Status != "failed" || publish() == nil {
		t.Fatal(failed)
	}
	_, e = training.TrainingService.CourseDocument(svc, doc.ID, true)
	must(e)
	if _, e = training.TrainingService.CourseDocument(svc, doc.ID, true); e == nil {
		t.Fatal("duplicate retry")
	}
	claim()
	api.call("PUT", "/assets/preview.pdf", "", word.Bytes(), 400, nil)
	pdf := []byte("%PDF-1.4\n%%EOF")
	api.call("PUT", "/assets/preview.pdf", "", pdf, 200, nil)
	api.call("POST", "/finish", uuid.NewString(), agentapi.Finish{Status: "succeeded"}, 200, nil)
	preview, e := training.TrainingService.CourseDocumentFile(svc, doc.ID, false)
	must(e)
	if preview.Name != "制度.pdf" || preview.ID == doc.ID {
		t.Fatal(preview)
	}
	must(publish())
	enrolled, e := training.TrainingService.JoinCourse(svc, draft.CourseID)
	must(e)
	chapter := draft.Lessons[0].ID
	visible, e := training.TrainingService.LearningPDF(svc, enrolled, chapter)
	must(e)
	if visible.ID != preview.ID {
		t.Fatal("learner received source")
	}
	pos := dto.ReadingPosition{Page: 3, Offset: .25, AttachmentID: doc.ID}
	must(training.TrainingService.SaveReadingPosition(svc, enrolled, chapter, pos))
	other := training.NewScope(svc.DB, uuid.NewString())
	if training.TrainingService.SaveReadingPosition(other, enrolled, chapter, pos) == nil {
		t.Fatal("other learner can change position")
	}
	detail, e := training.TrainingService.LearningDetail(svc, "learning", enrolled)
	must(e)
	if detail.LastChapterID != chapter || detail.Lessons[0].Position == nil ||
		*detail.Lessons[0].Position != pos {
		t.Fatal(detail)
	}
	fresh, e := training.TrainingService.UploadCourseDocument(svc, "新版.pdf", pdf)
	must(e)
	draft, e = training.TrainingService.EditableCourse(svc, draft.CourseID)
	must(e)
	in.BaseUpdatedAt = draft.UpdatedAt
	in.Lessons[0].ID = chapter
	in.Lessons[0].AttachmentID = fresh.ID
	draft, e = training.TrainingService.SaveCourseDraft(svc, draft.CourseID, in, nil, nil)
	must(e)
	_, e = a.Where(a.ID.In(doc.ID, fresh.ID)).
		UpdateSimple(a.CreatedAt.Value(time.Now().Add(-25 * time.Hour)))
	must(e)
	must(training.CleanupCourseDocuments(t.Context(), db))
	visible, e = training.TrainingService.LearningPDF(svc, enrolled, chapter)
	must(e)
	if visible.ID != preview.ID {
		t.Fatal("unpublished replacement visible")
	}
	must(publish())
	if training.TrainingService.SaveReadingPosition(svc, enrolled, chapter, pos) == nil {
		t.Fatal("accepted stale position")
	}
	detail, e = training.TrainingService.LearningDetail(svc, "learning", enrolled)
	must(e)
	if detail.LastChapterID != 0 || detail.Lessons[0].Position != nil {
		t.Fatal("position was not reset")
	}
	must(training.CleanupCourseDocuments(t.Context(), db))
	count, e := a.Where(a.ID.In(doc.ID, preview.ID)).Count()
	must(e)
	if count != 0 {
		t.Fatal("leaked replaced document")
	}
	visible, e = training.TrainingService.LearningPDF(svc, enrolled, chapter)
	must(e)
	if visible.ID != fresh.ID {
		t.Fatal("lost current document")
	}
	loc := storage.Location{Provider: preview.StorageType, ObjectKey: preview.ObjectKey}
	if reader, e := loc.Open(ctx); e == nil {
		reader.Close()
		t.Fatal("orphaned physical preview")
	}
	must(aitask.Cleanup(t.Context(), db))
}
