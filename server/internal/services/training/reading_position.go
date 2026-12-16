package training

import (
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"

	"gorm.io/gorm/clause"
)

func (s *Service) SaveReadingPosition(id, chapter uint64, in dto.ReadingPosition) error {
	if in.AttachmentID == 0 || in.Page < 1 || in.Page > 1000000 || in.Offset < 0 || in.Offset > 1 {
		return invalid("阅读位置无效")
	}
	return s.Tx(func(tx *Service) error {
		course, _, err := tx.learningCourse("learning", id)
		if err != nil {
			return err
		}
		l := tx.Q.CourseChapter
		_, err = l.Where(l.CourseID.Eq(course.ID), l.ID.Eq(chapter), l.Kind.Eq("pdf"), l.IsDraft.Is(false), l.AttachmentID.Eq(in.AttachmentID)).
			First()
		if err != nil {
			return err
		}
		return tx.Q.CourseReadingPosition.Clauses(clause.OnConflict{
			Columns: []clause.Column{
				{Name: "organization_id"},
				{Name: "enrollment_id"},
				{Name: "chapter_id"},
			},
			DoUpdates: clause.AssignmentColumns(
				[]string{"attachment_id", "page", "offset", "updated_at"},
			),
		}).Create(&model.CourseReadingPosition{EnrollmentID: id, ChapterID: chapter, AttachmentID: in.AttachmentID, Page: in.Page, Offset: in.Offset})
	})
}
func (s *Service) readingPositions(out *dto.LearningDetail, id uint64) error {
	p := s.Q.CourseReadingPosition
	rows, err := p.Where(p.EnrollmentID.Eq(id)).Order(p.UpdatedAt.Desc(), p.ID.Desc()).Find()
	if err != nil {
		return err
	}
	lessons := map[uint64]*dto.CourseLesson{}
	for i := range out.Lessons {
		lessons[out.Lessons[i].ID] = &out.Lessons[i]
	}
	for _, row := range rows {
		lesson := lessons[row.ChapterID]
		if lesson == nil || lesson.AttachmentID == nil || *lesson.AttachmentID != row.AttachmentID {
			continue
		}
		if out.LastChapterID == 0 {
			out.LastChapterID = row.ChapterID
		}
		lesson.Position = &dto.ReadingPosition{
			AttachmentID: row.AttachmentID,
			Page:         row.Page,
			Offset:       row.Offset,
		}
	}
	return nil
}
