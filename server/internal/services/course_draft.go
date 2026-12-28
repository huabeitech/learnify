package services

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/storage"

	"gorm.io/gen/field"
	"gorm.io/gorm/clause"
)

type CoursePDFUpload struct {
	Name string
	Data []byte
}

func validateCourseLessons(
	nodes []dto.CourseLessonInput,
	uploads map[string]CoursePDFUpload,
	used map[string]bool,
) error {
	for _, node := range nodes {
		if title := strings.TrimSpace(node.Title); title == "" ||
			utf8.RuneCountInString(title) > 200 {
			return invalid("章节标题须为 1 至 200 个字符")
		}
		if node.Kind != enums.LessonKindPDF && (node.AttachmentID != 0 || node.UploadKey != "") {
			return invalid("只有文档章节可以包含附件")
		}
		if node.Kind != enums.LessonKindScorm &&
			(node.ScormPackageID != 0 || node.ScormRule != "") {
			return invalid("章节类型与课件不匹配")
		}
		switch node.Kind {
		case enums.LessonKindScorm:
			if config.Scorm().PlayerOrigin == "" || node.Content != "" ||
				node.RequiredSeconds != nil ||
				(node.ScormRule != "passed" && node.ScormRule != "completed") {
				return invalid("SCORM 未启用或章节设置无效")
			}
		case enums.LessonKindText:
		case enums.LessonKindPDF:
			if node.Content != "" || (node.AttachmentID != 0 && node.UploadKey != "") {
				return invalid("文档章节最多指定一个附件")
			}
			if node.UploadKey != "" {
				file, ok := uploads[node.UploadKey]
				if !ok || used[node.UploadKey] || len(file.Data) > 10<<20 ||
					http.DetectContentType(file.Data) != "application/pdf" {
					return invalid("请选择有效的 PDF 文件，单个文件不超过 10 MiB")
				}
				used[node.UploadKey] = true
			}
		default:
			return invalid("章节类型无效")
		}
	}
	return nil
}

func prepareCourseDraft(
	courseID uint64,
	in *dto.CourseDraftInput,
	uploads map[string]CoursePDFUpload,
	cover []byte,
) ([]byte, error) {
	if in.Standalone {
		if len(in.Lessons) != 1 || in.Lessons[0].Kind != enums.LessonKindScorm {
			return nil, invalid("独立课程需要一份 SCORM 课件")
		}
		in.Sequential = false
		in.CompletionMode = model.CourseCompletionManual
	}
	if in.CompletionMode == "" {
		in.CompletionMode = model.CourseCompletionManual
	}
	if in.DefaultRequiredSeconds == 0 && in.CompletionMode == model.CourseCompletionManual {
		in.DefaultRequiredSeconds = 300
	}
	if in.CompletionMode != model.CourseCompletionDuration &&
		in.CompletionMode != model.CourseCompletionManual {
		return nil, invalid("章节完成方式无效")
	}
	if in.DefaultRequiredSeconds <= 0 {
		return nil, invalid("默认学习时长必须大于零")
	}
	in.Title = strings.TrimSpace(in.Title)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 200 {
		return nil, invalid("课程标题须为 1 至 200 个字符")
	}
	in.Summary = strings.TrimSpace(in.Summary)
	if issue := courseSummaryIssue(in.Summary); issue != "" {
		return nil, invalid(issue)
	}
	if in.Introduction != nil {
		hasText, err := hasIntroductionText(*in.Introduction)
		if err != nil {
			return nil, err
		}
		if !hasText {
			in.Introduction = ptr("")
		}
	}
	if cover != nil && in.RemoveCover {
		return nil, invalid("无法同时更换和移除封面")
	}
	var coverData []byte
	if cover != nil {
		var err error
		coverData, err = prepareCourseCover(cover)
		if err != nil {
			return nil, err
		}
	}
	used := make(map[string]bool)
	if err := validateCourseLessons(in.Lessons, uploads, used); err != nil {
		return nil, err
	}
	if len(used) != len(uploads) || (courseID == 0 && !in.BaseUpdatedAt.IsZero()) {
		return nil, invalid("课程保存参数无效")
	}

	return coverData, nil
}

func (*courseService) SaveDraft(
	s *Scope,
	courseID uint64,
	in dto.CourseDraftInput,
	uploads map[string]CoursePDFUpload,
	cover []byte,
) (dto.SavedCourseDraft, error) {
	var saved dto.SavedCourseDraft
	coverData, err := prepareCourseDraft(courseID, &in, uploads, cover)
	if err != nil {
		return saved, err
	}
	var newCover *storage.Location
	var obsolete, content model.CourseContent
	var stored []*model.Attachment
	err = s.Tx(func(tx *Scope) error {
		var categoryID *uint64
		if in.CategoryID != nil && *in.CategoryID != 0 {
			if err := CourseService.lockCourseCategory(tx, *in.CategoryID); err != nil {
				return err
			}
			categoryID = in.CategoryID
		}
		row := &model.Course{
			Status:     model.CourseStatusDraft,
			CategoryID: categoryID,
			CreatedBy:  tx.User,
			UpdatedBy:  tx.User,
		}
		var draft *model.CourseDraft
		var err error
		if courseID != 0 {
			row, err = CourseService.lockCourseEdit(tx, courseID, in.BaseUpdatedAt)
			if err != nil {
				return err
			}
			draft, err = CourseService.pendingCourseDraft(tx, row)
			if err != nil {
				return err
			}
		}
		content = row.CourseContent
		if draft != nil {
			content = draft.CourseContent
		}
		previous := content
		content.Sequential = in.Sequential
		content.Standalone = in.Standalone
		content.CompletionMode = in.CompletionMode
		content.DefaultRequiredSeconds = in.DefaultRequiredSeconds
		newCover, err = CourseService.prepareDraftOverview(tx, &content, in, coverData)
		if err != nil {
			return err
		}
		pending := row.Status != model.CourseStatusDraft
		if !pending || previous.CoverURL != row.CoverURL {
			obsolete = previous
		}
		if err = CourseService.saveCourseContent(tx, row, content, in.CategoryID); err != nil {
			return err
		}
		if err = CourseService.saveFinalExam(tx, row, previous.FinalExamID, in.FinalExamConfig); err != nil {
			return err
		}
		if err = CourseService.saveCourseChapters(tx, row.ID, pending, draft != nil, in.Lessons, uploads, &stored); err != nil {
			return err
		}
		saved, err = CourseService.editableCourse(tx, row.ID)
		return err
	})
	if err != nil {
		cleanupCtx := context.WithoutCancel(s.DB.Statement.Context)
		if newCover != nil {
			err = errors.Join(err, newCover.Delete(cleanupCtx))
		}
		for _, attachment := range stored {
			location := storage.Location{
				Provider:  attachment.StorageType,
				ObjectKey: attachment.ObjectKey,
			}
			err = errors.Join(err, location.Delete(cleanupCtx))
		}
	} else {
		cleanupCourseCover(s.DB.Statement.Context, obsolete, content)
	}
	return saved, err
}

func (*courseService) saveCourseContent(
	s *Scope,
	row *model.Course,
	content model.CourseContent,
	categoryID *uint64,
) error {
	c, d := s.Q.Course, s.Q.CourseDraft
	if row.ID == 0 {
		row.CourseContent = content
		return c.Create(row)
	}
	updates := []field.AssignExpr{c.UpdatedBy.Value(s.User)}
	if categoryID != nil {
		value := c.CategoryID.Null()
		if *categoryID != 0 {
			value = c.CategoryID.Value(*categoryID)
		}
		updates = append(updates, value)
	}
	if row.Status == model.CourseStatusDraft {
		updates = append(updates, CourseService.courseContentFields(s, content)...)
	} else {
		if err := CourseService.clearCourseDraft(s, row.ID); err != nil {
			return err
		}
		if err := d.Create(&model.CourseDraft{CourseID: row.ID, CourseContent: content}); err != nil {
			return err
		}
	}
	_, err := c.Where(c.ID.Eq(row.ID)).UpdateSimple(updates...)
	return err
}

func (*courseService) courseContentFields(
	s *Scope,
	content model.CourseContent,
) []field.AssignExpr {
	c := s.Q.Course
	return []field.AssignExpr{
		finalExamField(c.FinalExamID, content.FinalExamID),
		c.Title.Value(content.Title),
		c.Sequential.Value(content.Sequential),
		c.Standalone.Value(content.Standalone),
		c.CompletionMode.Value(content.CompletionMode),
		c.DefaultRequiredSeconds.Value(content.DefaultRequiredSeconds),
		c.Summary.Value(content.Summary),
		c.Introduction.Value(content.Introduction),
		c.CoverURL.Value(content.CoverURL),
		c.CoverStorageType.Value(content.CoverStorageType),
		c.CoverObjectKey.Value(content.CoverObjectKey),
	}
}

func (*courseService) lockCourseEdit(
	s *Scope,
	id uint64,
	updated time.Time,
) (*model.Course, error) {
	c := s.Q.Course
	row, err := c.Clauses(lock).Where(c.ID.Eq(id)).First()
	if err != nil {
		return nil, err
	}
	if !row.UpdatedAt.Equal(updated) {
		return nil, conflict("课程已更新，请重新打开编辑")
	}
	return row, nil
}

func (*courseService) pendingCourseDraft(s *Scope, row *model.Course) (*model.CourseDraft, error) {
	if row.Status == model.CourseStatusDraft {
		return nil, nil
	}
	d := s.Q.CourseDraft
	draft, err := d.Where(d.CourseID.Eq(row.ID)).First()
	if missing(err) {
		return nil, nil
	}
	return draft, err
}

func (*courseService) Editable(s *Scope, id uint64) (dto.SavedCourseDraft, error) {
	var out dto.SavedCourseDraft
	err := s.Tx(func(tx *Scope) error {
		var err error
		out, err = CourseService.editableCourse(tx, id)
		return err
	})
	return out, err
}

func (*courseService) editableCourse(s *Scope, id uint64) (dto.SavedCourseDraft, error) {
	var out dto.SavedCourseDraft
	c := s.Q.Course
	row, err := c.Clauses(clause.Locking{Strength: "SHARE"}).Where(c.ID.Eq(id)).First()
	if err != nil {
		return out, err
	}
	draft, err := CourseService.pendingCourseDraft(s, row)
	if err != nil {
		return out, err
	}
	content := row.CourseContent
	if draft != nil {
		content = draft.CourseContent
	}
	out = dto.SavedCourseDraft{
		CourseID:   id,
		CategoryID: row.CategoryID,
		Status:     row.Status,
		UpdatedAt:  row.UpdatedAt,
		HasChanges: draft != nil,
	}
	if content.FinalExamID != nil {
		_, cfg, rule, err := CourseService.finalSettings(s, id, *content.FinalExamID)
		if err != nil {
			return out, err
		}
		out.FinalExamConfig = &cfg
		out.FinalPaperTitle = rule.PaperTitle
	}
	out.CourseDetail, err = CourseService.courseDetail(s, id, content, draft != nil)
	if err == nil {
		out.PublishIssue = coursePublishIssue(out.CourseDetail)
	}
	return out, err
}

// A pending edit has its own preview ID. Only chapters from this exact editing
// session may supply an ID, and publication restores the original IDs.
func (*courseService) saveCourseChapters(
	s *Scope,
	courseID uint64,
	pending, hasDraft bool,
	nodes []dto.CourseLessonInput,
	uploads map[string]CoursePDFUpload,
	stored *[]*model.Attachment,
) error {
	sources := map[uint64]*model.Attachment{}
	for _, node := range nodes {
		if node.AttachmentID == 0 || sources[node.AttachmentID] != nil {
			continue
		}
		file, e := CourseService.courseSource(s, node.AttachmentID, false)
		if missing(e) {
			return invalid("文档不属于本组织或已不存在")
		}
		if e != nil {
			return e
		}
		sources[file.ID] = file
	}
	l := s.Q.CourseChapter
	existing, err := l.Select(l.ID, l.SourceID).
		Where(l.CourseID.Eq(courseID), l.IsDraft.Is(hasDraft)).
		Find()
	if err != nil {
		return err
	}
	previous := make(map[uint64]*model.CourseChapter, len(existing))
	for _, row := range existing {
		previous[row.ID] = row
	}
	if _, err = l.Where(l.CourseID.Eq(courseID), l.IsDraft.Is(pending)).Delete(); err != nil {
		return err
	}
	for position, node := range nodes {
		if node.RequiredSeconds != nil && *node.RequiredSeconds <= 0 {
			return invalid("章节学习时长必须大于零")
		}
		lesson := &model.CourseChapter{
			RequiredSeconds: node.RequiredSeconds,
			CourseID:        courseID,
			IsDraft:         pending,
			Position:        position + 1,
			Title:           strings.TrimSpace(node.Title),
			Kind:            string(node.Kind),
		}
		if node.ID != 0 {
			old := previous[node.ID]
			if old == nil {
				return invalid("章节不存在或重复")
			}
			delete(previous, node.ID)
			if pending && !hasDraft {
				lesson.SourceID = &old.ID
			} else {
				lesson.ID, lesson.SourceID = old.ID, old.SourceID
			}
		}
		if node.Kind == enums.LessonKindScorm {
			lesson.ScormRule = node.ScormRule
			if node.ScormPackageID != 0 {
				q := s.Q.CourseScormPackage
				if _, e := q.Clauses(lock).Where(q.ID.Eq(node.ScormPackageID)).First(); e != nil {
					return invalid("课件不存在或不属于本组织")
				}
				lesson.ScormPackageID = &node.ScormPackageID
			}
		}
		if node.Kind == enums.LessonKindText {
			lesson.ContentHTML = ptr(node.Content)
		}
		if node.UploadKey != "" {
			file := uploads[node.UploadKey]
			attachment, err := AttachmentService.Upload(
				s.DB.Statement.Context,
				s.Q,
				storage.CourseMaterial,
				file.Name,
				file.Data,
				s.User,
			)
			if err != nil {
				return err
			}
			*stored = append(*stored, attachment)
			lesson.AttachmentID = &attachment.ID
		}
		if node.AttachmentID != 0 {
			source := sources[node.AttachmentID]
			lesson.AttachmentID = &source.ID
			if source.ContentType == WordContentType {
				state, preview, e := CourseService.documentState(s, source)
				if e != nil {
					return e
				}
				lesson.ConvertStatus, lesson.ConvertError = state.Status, state.Error
				if preview != 0 {
					lesson.PreviewAttachmentID = &preview
				}
			}
		}
		if err := s.Q.CourseChapter.Create(lesson); err != nil {
			return err
		}
	}
	return nil
}
