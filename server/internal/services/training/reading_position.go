package training

import (
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"

	"gorm.io/gorm/clause"
)

func (*trainingService) SaveReadingPosition(
	s *Scope,
	id, chapter uint64,
	in dto.ReadingPosition,
) error {
	if in.AttachmentID == 0 || in.Page < 1 || in.Page > 1000000 || in.Offset < 0 || in.Offset > 1 {
		return invalid("阅读位置无效")
	}
	return s.Tx(func(tx *Scope) error {
		query, err := tx.learningChapterQuery(id, chapter)
		if err != nil {
			return err
		}
		l := tx.Q.CourseChapter
		query = query.Where(l.Kind.Eq("pdf"), l.AttachmentID.Eq(in.AttachmentID))
		if _, err := query.Select(l.ID).First(); err != nil {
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

func (s *Scope) readingPositions(
	out *dto.LearningDetail,
	enrollment *model.CourseEnrollment,
) error {
	p := s.Q.CourseReadingPosition
	rows, err := p.Where(p.EnrollmentID.Eq(enrollment.ID)).
		Order(p.UpdatedAt.Desc(), p.ID.Desc()).
		Find()
	if err != nil {
		return err
	}
	lessons := map[uint64]*dto.CourseLesson{}
	for i := range out.Lessons {
		lessons[out.Lessons[i].ID] = &out.Lessons[i]
	}
	if last := enrollment.LastOpenedChapterID; last != nil && lessons[*last] != nil {
		out.LastChapterID = *last
	}
	for _, row := range rows {
		lesson := lessons[row.ChapterID]
		if lesson == nil || lesson.AttachmentID == nil || *lesson.AttachmentID != row.AttachmentID {
			continue
		}
		// Only older enrollments without an explicit chapter use the latest document.
		if enrollment.LastOpenedChapterID == nil && out.LastChapterID == 0 {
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
