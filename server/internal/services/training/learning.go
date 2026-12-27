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

func (*trainingService) LearningCategories(s *Scope) ([]dto.NamedItem, error) {
	q, c := s.Q.CourseCategory, s.Q.Course
	items := []dto.NamedItem{}
	err := q.Select(q.ID, q.Name).Where(gen.Exists(c.Where(
		c.CategoryID.EqCol(q.ID), c.OrganizationID.EqCol(q.OrganizationID),
		c.Status.Eq(model.CourseStatusListed),
	))).Order(q.SortOrder, q.ID).Scan(&items)
	return items, err
}

func (*trainingService) LearningList(
	s *Scope,
	group, keyword string,
	categoryID uint64,
	page dto.PageQuery, state, kind string,
) (dto.PageResult[dto.LearningItem], error) {
	return s.learningList(group, keyword, categoryID, page, false, state, kind)
}

func (s *Scope) learningList(
	group, keyword string,
	categoryID uint64,
	page dto.PageQuery,
	home bool, state, kind string,
) (dto.PageResult[dto.LearningItem], error) {
	c, e := s.Q.Course, s.Q.CourseEnrollment
	var courses []*model.Course
	enrolled := map[uint64]uint64{}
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
		assigned := s.myAssignments().Where(s.Q.CourseAssignment.CourseID.EqCol(c.ID))
		query := c.LeftJoin(
			e,
			e.CourseID.EqCol(c.ID),
			e.OrganizationID.EqCol(c.OrganizationID),
			e.UserID.Eq(s.User),
		)
		switch kind {
		case "required":
			query = query.Where(gen.Exists(assigned))
		case "optional":
			query = query.Where(e.ID.IsNotNull()).Not(gen.Exists(assigned))
		case "":
			query = query.Where(c.Where(e.ID.IsNotNull()).Or(gen.Exists(assigned)))
		default:
			return out, invalid("课程类型无效")
		}
		if home {
			query = query.Where(c.Status.Eq(model.CourseStatusListed))
		}
		conditions, filterErr := s.progressConditions(state)
		if filterErr != nil {
			return out, filterErr
		}
		query = query.Where(conditions...)
		total, err = query.Count()
		if err != nil || int64(page.Offset()) >= total {
			return dto.NewPageResult[dto.LearningItem](nil, total), err
		}
		var rows []struct {
			model.Course
			EnrollmentID uint64
		}
		err = query.Select(c.ID, c.Title, c.Status, c.Standalone, c.CoverURL, c.ViewCount, c.LearnerCount, e.ID.As("enrollment_id")).
			Order(e.LastOpenedAt.IsNull(), e.LastOpenedAt.Desc(), e.CreatedAt.IsNull(), e.CreatedAt.Desc(), c.ID.Desc()).
			Offset(page.Offset()).
			Limit(page.PageSize).
			Scan(&rows)
		for i := range rows {
			r := &rows[i]
			courses = append(courses, &r.Course)
			ids = append(ids, r.ID)
			if r.EnrollmentID != 0 {
				enrolled[r.ID] = r.EnrollmentID
			}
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
	for _, id := range enrolled {
		enrollmentIDs = append(enrollmentIDs, id)
	}
	totals, err := s.progressTotals(enrollmentIDs)
	if err != nil {
		return out, err
	}
	req, err := s.courseRequirements(ids)
	if err != nil {
		return out, err
	}
	for _, course := range courses {
		id := enrolled[course.ID]
		item := dto.LearningItem{
			CourseID:         course.ID,
			Standalone:       course.Standalone,
			CourseStats:      renders.CourseStats(course),
			LearningProgress: totals[id],
			ID:               id,
			Title:            course.Title,
			Listed:           course.Status == model.CourseStatusListed,
			LessonCount:      sizes[course.ID],
		}
		scope := "learning"
		if id == 0 {
			item.ChapterCount = sizes[course.ID]
			item.ID = course.ID
			item.Library = true
			scope = "library"
		}
		if group == "library" {
			item.Summary = course.Summary
			if !home {
				item.Introduction = course.Introduction
			}
		}
		if item.Listed && course.CoverURL != "" {
			item.CoverURL = fmt.Sprintf("/courses/%s/%d/cover", scope, item.ID)
		}
		if tasks := req[course.ID]; len(tasks) > 0 {
			item.Required = true
			item.DeadlineAt = tasks[0].DeadlineAt
		}
		items = append(items, item)
	}
	return dto.NewPageResult(items, total), nil
}

func (s *Scope) myAssignments() repositories.ICourseAssignmentDo {
	a, m := s.Q.CourseAssignment, s.Q.CourseAssignmentMember
	return a.Join(m, m.AssignmentID.EqCol(a.ID), m.OrganizationID.EqCol(a.OrganizationID)).
		Where(m.UserID.Eq(s.User), m.RemovedAt.IsNull(), a.RevokedAt.IsNull())
}

func (s *Scope) courseRequirements(ids []uint64) (map[uint64][]dto.CourseRequirement, error) {
	a := s.Q.CourseAssignment
	var rows []dto.CourseRequirement
	err := s.myAssignments().Where(a.CourseID.In(ids...)).
		Select(a.CourseID, a.Title, a.Description, a.DeadlineAt).
		Order(a.DeadlineAt.IsNull(), a.DeadlineAt, a.ID).Scan(&rows)
	out := make(map[uint64][]dto.CourseRequirement)
	for _, r := range rows {
		out[r.CourseID] = append(out[r.CourseID], r)
	}
	return out, err
}

func (s *Scope) learningCourse(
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

func (*trainingService) LearningDetail(
	s *Scope,
	scope string,
	id uint64,
) (dto.LearningDetail, error) {
	var out dto.LearningDetail
	err := s.Tx(func(tx *Scope) error {
		var err error
		out, err = tx.learningDetail(scope, id)
		return err
	})
	return out, err
}

func (s *Scope) learningDetail(scope string, id uint64) (dto.LearningDetail, error) {
	var out dto.LearningDetail
	course, row, err := s.learningCourse(scope, id)
	if err != nil {
		return out, err
	}
	requirements, err := s.courseRequirements([]uint64{course.ID})
	if err != nil {
		return out, err
	}
	if row == nil && course.FinalExamID != nil {
		x := s.Q.Exam
		exam, err := x.Where(x.ID.Eq(*course.FinalExamID), x.CourseID.Eq(course.ID), x.PublishedAt.IsNotNull()).
			First()
		if err != nil {
			return out, err
		}
		out.FinalExam = lockedFinal(exam)
	}
	out.CourseID = course.ID
	out.Requirements = requirements[course.ID]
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

func (*trainingService) RecordCourseView(s *Scope, scope string, id uint64) (int64, error) {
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

func (*trainingService) LearningCover(s *Scope, scope string, id uint64) (io.ReadCloser, error) {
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

func (s *Scope) learningChapterQuery(id, chapter uint64) (repositories.ICourseChapterDo, error) {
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

func (*trainingService) LearningPDF(s *Scope, id, chapter uint64) (*model.Attachment, error) {
	query, err := s.learningChapterQuery(id, chapter)
	if err != nil {
		return nil, err
	}
	return s.coursePDF(query)
}

func (*trainingService) JoinCourse(s *Scope, courseID uint64) (uint64, error) {
	var id uint64
	err := s.Tx(func(tx *Scope) error {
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
