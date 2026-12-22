package training

import (
	"fmt"
	"io"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"

	"gorm.io/gen"
	"gorm.io/gorm/clause"
)

func (s *Service) LearningCategories() ([]dto.NamedItem, error) {
	q, c := s.Q.CourseCategory, s.Q.Course
	items := []dto.NamedItem{}
	err := q.Select(q.ID, q.Name).Where(gen.Exists(c.Where(
		c.CategoryID.EqCol(q.ID), c.OrganizationID.EqCol(q.OrganizationID),
		c.Status.Eq(model.CourseStatusListed),
	))).Order(q.SortOrder, q.ID).Scan(&items)
	return items, err
}

func (s *Service) LearningList(
	group, keyword string,
	categoryID uint64,
	page dto.PageQuery, state string,
) (dto.PageResult[dto.LearningItem], error) {
	return s.learningList(group, keyword, categoryID, page, false, state)
}

func (s *Service) learningList(
	group, keyword string,
	categoryID uint64,
	page dto.PageQuery,
	home bool, state string,
) (dto.PageResult[dto.LearningItem], error) {
	c, e := s.Q.Course, s.Q.CourseEnrollment
	var courses []*model.Course
	var enrollments []*model.CourseEnrollment
	var total int64
	var err error
	var ids []uint64
	out := dto.PageResult[dto.LearningItem]{}
	switch group {
	case "library":
		query := c.Where(c.Status.Eq(model.CourseStatusListed))
		if categoryID != 0 {
			query = query.Where(c.CategoryID.Eq(categoryID))
		}
		if keyword != "" {
			query = query.Where(repositories.SearchContains(c.Title, keyword))
		}
		courses, total, err = query.Order(c.PublishedAt.Desc(), c.ID.Desc()).
			FindByPage(page.Offset(), page.PageSize)
		for _, row := range courses {
			ids = append(ids, row.ID)
		}
	case "mine":
		course := c.Where(c.ID.EqCol(e.CourseID), c.OrganizationID.EqCol(e.OrganizationID))
		if home {
			course = course.Where(c.Status.Eq(model.CourseStatusListed))
		}
		var q repositories.ICourseEnrollmentDo
		q, err = filterProgress(e.Where(e.UserID.Eq(s.User), gen.Exists(course)), s.Q, state)
		if err != nil {
			return out, err
		}
		enrollments, total, err = q.
			Order(e.LastOpenedAt.IsNull(), e.LastOpenedAt.Desc(), e.CreatedAt.Desc(), e.ID.Desc()).
			FindByPage(page.Offset(), page.PageSize)
		for _, row := range enrollments {
			ids = append(ids, row.CourseID)
		}
		if err == nil && len(ids) > 0 {
			courses, err = c.Select(c.ID, c.Title, c.Status, c.CoverURL, c.ViewCount, c.LearnerCount).
				Where(c.ID.In(ids...)).
				Find()
		}
	default:
		return out, invalid("课程分组无效")
	}
	if err != nil {
		return out, err
	}
	items := make([]dto.LearningItem, 0, len(ids))
	if len(ids) == 0 {
		return dto.NewPageResult(items, total), nil
	}
	sizes, err := renders.CourseChapterCounts(s.Q, ids)
	if err != nil {
		return out, err
	}
	var enrollmentIDs []uint64
	for _, row := range enrollments {
		enrollmentIDs = append(enrollmentIDs, row.ID)
	}
	totals, err := s.progressTotals(enrollmentIDs)
	if err != nil {
		return out, err
	}
	byID := make(map[uint64]*model.Course, len(courses))
	add := func(course *model.Course, scope string, id uint64) {
		item := dto.LearningItem{
			CourseStats: renders.CourseStats(course),
			ID:          id,
			Title:       course.Title,
			Listed:      course.Status == model.CourseStatusListed,
			LessonCount: sizes[course.ID],
		}
		if scope == "library" {
			item.Summary = course.Summary
			if !home {
				item.Introduction = course.Introduction
			}
		}
		if course.CoverURL != "" && (scope == "library" || home) {
			item.CoverURL = fmt.Sprintf("/courses/%s/%d/cover", scope, id)
		}
		items = append(items, item)
	}
	for _, row := range courses {
		if group == "library" {
			add(row, "library", row.ID)
		} else {
			byID[row.ID] = row
		}
	}
	for _, row := range enrollments {
		if course := byID[row.CourseID]; course != nil &&
			(!home || course.Status == model.CourseStatusListed) {
			add(course, "learning", row.ID)
			items[len(items)-1].LearningProgress = totals[row.ID]
		}
	}
	return dto.NewPageResult(items, total), nil
}

func (s *Service) learningCourse(
	scope string,
	id uint64,
) (*model.Course, *model.CourseEnrollment, error) {
	if scope == "library" {
		c := s.Q.Course
		row, err := c.Clauses(clause.Locking{Strength: "SHARE"}).
			Where(c.ID.Eq(id), c.Status.Eq(model.CourseStatusListed)).
			First()
		if err != nil {
			return nil, nil, err
		}
		e := s.Q.CourseEnrollment
		joined, err := e.Where(e.CourseID.Eq(id), e.UserID.Eq(s.User)).First()
		if missing(err) {
			err = nil
		}
		return row, joined, err
	}
	if scope != "learning" {
		return nil, nil, invalid("课程入口无效")
	}
	e, c := s.Q.CourseEnrollment, s.Q.Course
	enrollment, err := e.Where(e.ID.Eq(id), e.UserID.Eq(s.User)).First()
	if err != nil {
		return nil, nil, err
	}
	course, err := c.Clauses(clause.Locking{Strength: "SHARE"}).
		Where(c.ID.Eq(enrollment.CourseID)).
		First()
	if err != nil {
		return nil, nil, err
	}
	if course.Status != model.CourseStatusListed {
		return nil, nil, conflict("课程已下架")
	}
	return course, enrollment, nil
}

func (s *Service) LearningDetail(scope string, id uint64) (dto.LearningDetail, error) {
	var out dto.LearningDetail
	err := s.Tx(func(tx *Service) error {
		var err error
		out, err = tx.learningDetail(scope, id)
		return err
	})
	return out, err
}

func (s *Service) learningDetail(scope string, id uint64) (dto.LearningDetail, error) {
	var out dto.LearningDetail
	course, row, err := s.learningCourse(scope, id)
	if err != nil {
		return out, err
	}
	out.CourseStats = renders.CourseStats(course)
	out.CourseDetail, err = s.courseDetail(course.ID, course.CourseContent, false)
	if err != nil {
		return out, err
	}
	if out.CoverURL != "" {
		out.CoverURL = fmt.Sprintf("/courses/%s/%d/cover", scope, id)
	}
	if scope == "library" {
		for i := range out.Lessons {
			out.Lessons[i].Content = nil
			out.Lessons[i].AttachmentID = nil
		}
	}
	if scope == "learning" && row != nil {
		if err := s.readingPositions(&out, row); err != nil {
			return out, err
		}
	}
	if row != nil {
		if err := s.annotateProgress(row.ID, &out); err != nil {
			return out, err
		}
		out.EnrollmentID = row.ID
	}
	return out, nil
}

func (s *Service) RecordCourseView(scope string, id uint64) (int64, error) {
	c := s.Q.Course
	query := c.Where(c.Status.Eq(model.CourseStatusListed))
	switch scope {
	case "library":
		query = query.Where(c.ID.Eq(id))
	case "learning":
		e := s.Q.CourseEnrollment
		enrolled := e.Where(e.ID.Eq(id), e.UserID.Eq(s.User),
			e.CourseID.EqCol(c.ID), e.OrganizationID.EqCol(c.OrganizationID))
		query = query.Where(gen.Exists(enrolled))
	default:
		return 0, invalid("课程入口无效")
	}
	var course model.Course
	result, err := query.Returning(&course, c.ViewCount.ColumnName().String()).
		UpdateColumn(c.ViewCount, c.ViewCount.Add(1))
	if err == nil && result.RowsAffected == 0 {
		return 0, httpx.NewError(httpx.CodeNotFound, "课程不存在或不可访问")
	}
	return course.ViewCount, err
}

func (s *Service) LearningCover(scope string, id uint64) (io.ReadCloser, error) {
	course, _, err := s.learningCourse(scope, id)
	if err != nil {
		return nil, err
	}
	loc := courseCoverLocation(course.CourseContent)
	if loc == nil {
		return nil, invalid("此课程没有封面")
	}
	return loc.Open(s.DB.Statement.Context)
}

func (s *Service) learningChapterQuery(id, chapter uint64) (repositories.ICourseChapterDo, error) {
	course, _, err := s.learningCourse("learning", id)
	if err != nil {
		return nil, err
	}
	l := s.Q.CourseChapter
	if err = s.checkSequence(id, chapter, course); err != nil {
		return nil, err
	}
	return l.Where(l.CourseID.Eq(course.ID), l.ID.Eq(chapter), l.IsDraft.Is(false)), nil
}

func (s *Service) LearningPDF(id, chapter uint64) (*model.Attachment, error) {
	query, err := s.learningChapterQuery(id, chapter)
	if err != nil {
		return nil, err
	}
	return s.coursePDF(query)
}

func (s *Service) JoinCourse(courseID uint64) (uint64, error) {
	var id uint64
	err := s.Tx(func(tx *Service) error {
		c, e := tx.Q.Course, tx.Q.CourseEnrollment
		_, err := c.Clauses(lock).
			Where(c.ID.Eq(courseID), c.Status.Eq(model.CourseStatusListed)).
			First()
		if err != nil {
			return err
		}
		existing, err := e.Where(e.CourseID.Eq(courseID), e.UserID.Eq(s.User)).
			First()
		if err == nil {
			id = existing.ID
			return nil
		}
		if !missing(err) {
			return err
		}
		row := model.CourseEnrollment{
			UserID:   s.User,
			CourseID: courseID,
		}
		if err = e.Create(&row); err != nil {
			return err
		}
		id = row.ID
		_, err = c.Where(c.ID.Eq(courseID)).UpdateColumn(c.LearnerCount, c.LearnerCount.Add(1))
		return err
	})
	return id, err
}
