package training

import (
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"

	"gorm.io/gorm/clause"
)

// Opening a chapter and saving a document position are separate events.
// A final PDF save can arrive after the learner has opened another chapter.
func (s *Service) OpenChapter(id, chapter uint64) error {
	return s.Tx(func(tx *Service) error {
		query, err := tx.learningChapterQuery(id, chapter)
		if err != nil {
			return err
		}
		if _, err := query.Select(tx.Q.CourseChapter.ID).First(); err != nil {
			return err
		}
		e := tx.Q.CourseEnrollment
		_, err = e.Where(e.ID.Eq(id), e.UserID.Eq(tx.User)).
			UpdateSimple(e.LastOpenedChapterID.Value(chapter), e.LastOpenedAt.Value(time.Now()))
		return err
	})
}

func (s *Service) SaveReadingPosition(id, chapter uint64, in dto.ReadingPosition) error {
	if in.AttachmentID == 0 || in.Page < 1 || in.Page > 1000000 || in.Offset < 0 || in.Offset > 1 {
		return invalid("阅读位置无效")
	}
	return s.Tx(func(tx *Service) error {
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

func (s *Service) readingPositions(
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
