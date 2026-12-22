package training

import (
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/services/attachments"
	"learnify/server/internal/storage"
)

// A pending edit has its own preview ID. Only chapters from this exact editing
// session may supply an ID, and publication restores the original IDs.
func (s *Service) saveCourseChapters(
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
		file, e := s.courseSource(node.AttachmentID, false)
		if missing(e) {
			return invalid("文档不属于本单位或已不存在")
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
					return invalid("课件不存在或不属于本单位")
				}
				lesson.ScormPackageID = &node.ScormPackageID
			}
		}
		if node.Kind == enums.LessonKindText {
			lesson.ContentHTML = ptr(node.Content)
		}
		if node.UploadKey != "" {
			file := uploads[node.UploadKey]
			attachment, err := attachments.Upload(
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
			if source.ContentType == attachments.WordContentType {
				state, preview, e := s.documentState(source)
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
