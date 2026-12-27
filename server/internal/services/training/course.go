package training

import (
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"
)

func (*trainingService) Courses(
	s *Scope,
	page dto.PageQuery,
	keyword, status string, categoryID *uint64,
) (dto.PageResult[dto.CourseListItem], error) {
	c, d := s.Q.Course, s.Q.CourseDraft
	query := c.Where()
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		drafts := d.Select(d.CourseID).Where(repositories.SearchContains(d.Title, keyword))
		query = query.Where(
			c.Where(repositories.SearchContains(c.Title, keyword)).Or(c.Columns(c.ID).In(drafts)),
		)
	}
	if categoryID != nil {
		if *categoryID == 0 {
			query = query.Where(c.CategoryID.IsNull())
		} else {
			query = query.Where(c.CategoryID.Eq(*categoryID))
		}
	}
	switch status {
	case model.CourseStatusDraft, model.CourseStatusListed, model.CourseStatusUnlisted:
		query = query.Where(c.Status.Eq(status))
	case "":
	default:
		return dto.PageResult[dto.CourseListItem]{}, invalid("课程状态无效")
	}
	rows, total, err := query.
		Order(c.UpdatedAt.Desc(), c.ID.Desc()).
		FindByPage(page.Offset(), page.PageSize)
	if err != nil {
		return dto.PageResult[dto.CourseListItem]{}, err
	}
	items, err := renders.Courses(s.Q, rows)
	return dto.NewPageResult(items, total), err
}

func (*trainingService) DeleteCourse(s *Scope, courseID uint64) error {
	return s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		course, err := c.Clauses(lock).Where(c.ID.Eq(courseID)).First()
		if err != nil {
			return err
		}
		if course.Status == model.CourseStatusListed {
			return conflict("请先下架课程，再删除")
		}
		if err = tx.deleteFinalDraft(courseID); err != nil {
			return err
		}
		l := tx.Q.CourseChapter
		chapters := l.Where(l.CourseID.Eq(courseID))
		enrollment := tx.Q.CourseEnrollment
		hasHistory, err := enrollment.Where(enrollment.CourseID.Eq(courseID)).Count()
		if err != nil {
			return err
		}
		if hasHistory > 0 {
			// Published chapters back the learning records for this archived course.
			chapters = chapters.Where(l.IsDraft.Is(true))
		}
		sp := tx.Q.CourseScormProgress
		if _, err = sp.Where(sp.Columns(sp.ChapterID).In(chapters.Select(l.ID))).Delete(); err != nil {
			return err
		}
		if _, err = chapters.Delete(); err != nil {
			return err
		}
		_, err = c.Where(c.ID.Eq(courseID)).Delete()
		return err
	})
}

func (*trainingService) SetCourseListed(s *Scope, courseID uint64, listed bool) error {
	return s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		if !listed {
			if _, err := c.Clauses(lock).Where(c.ID.Eq(courseID)).First(); err != nil {
				return err
			}
			a := tx.Q.CourseAssignment
			count, err := a.Where(a.CourseID.Eq(courseID), a.RevokedAt.IsNull()).Count()
			if err != nil {
				return err
			}
			if count > 0 {
				return conflict("课程仍有有效指派，请先撤销指派再下架")
			}
		}
		status := model.CourseStatusUnlisted
		if listed {
			status = model.CourseStatusListed
		}
		res, err := c.Where(c.ID.Eq(courseID), c.Status.Neq(model.CourseStatusDraft)).
			UpdateSimple(c.Status.Value(status), c.UpdatedBy.Value(s.User))
		if err == nil && res.RowsAffected == 0 {
			return invalid("请选择已发布课程")
		}
		return err
	})
}

func (*trainingService) Course(s *Scope, courseID uint64) (dto.CourseDetail, error) {
	var detail dto.CourseDetail
	err := s.Tx(func(tx *Scope) error {
		c := tx.Q.Course
		row, err := c.Clauses(clause.Locking{Strength: "SHARE"}).Where(c.ID.Eq(courseID)).First()
		if err != nil {
			return err
		}
		detail, err = tx.courseDetail(row.ID, row.CourseContent, false)
		return err
	})
	return detail, err
}

func (s *Scope) courseDetail(
	id uint64,
	content model.CourseContent,
	pending bool,
) (dto.CourseDetail, error) {
	l := s.Q.CourseChapter
	lessons, err := l.Where(l.CourseID.Eq(id), l.IsDraft.Is(pending)).Order(l.Position).Find()
	if err != nil {
		return dto.CourseDetail{}, err
	}
	return renders.CourseDetail(s.Q, content, lessons)
}

func (*trainingService) CoursePDF(s *Scope, lessonID uint64) (*model.Attachment, error) {
	c, l := s.Q.Course, s.Q.CourseChapter
	return s.coursePDF(l.Where(l.ID.Eq(lessonID), l.Columns(l.CourseID).In(c.Select(c.ID))))
}

func (s *Scope) coursePDF(chapters repositories.ICourseChapterDo) (*model.Attachment, error) {
	l, a := s.Q.CourseChapter, s.Q.Attachment
	lesson, e := chapters.Where(l.Kind.Eq("pdf")).First()
	if e != nil {
		return nil, e
	}
	if lesson.AttachmentID == nil {
		return nil, gorm.ErrRecordNotFound
	}
	id := *lesson.AttachmentID
	if lesson.ConvertStatus != "" {
		if lesson.ConvertStatus != "ready" || lesson.PreviewAttachmentID == nil {
			return nil, gorm.ErrRecordNotFound
		}
		id = *lesson.PreviewAttachmentID
	}
	return a.Where(a.ID.Eq(id), a.ContentType.Eq("application/pdf")).First()
}
