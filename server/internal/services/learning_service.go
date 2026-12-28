package services

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strconv"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/renders"
	"learnify/server/internal/repositories"

	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var LearningService = &learningService{}

type learningService struct{}

func (*learningService) Categories(s *Scope) ([]dto.NamedItem, error) {
	q, c := s.Q.CourseCategory, s.Q.Course
	items := []dto.NamedItem{}
	err := q.Select(q.ID, q.Name).Where(gen.Exists(c.Where(
		c.CategoryID.EqCol(q.ID), c.OrganizationID.EqCol(q.OrganizationID),
		c.Status.Eq(model.CourseStatusListed),
	))).Order(q.SortOrder, q.ID).Scan(&items)
	return items, err
}

func (*learningService) List(
	s *Scope,
	group, keyword string,
	categoryID uint64,
	page dto.PageQuery, state, kind string,
) (dto.PageResult[dto.LearningItem], error) {
	return LearningService.learningList(s, group, keyword, categoryID, page, false, state, kind)
}

func (*learningService) learningList(
	s *Scope,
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
		assigned := LearningService.myAssignments(s).
			Where(s.Q.CourseAssignment.CourseID.EqCol(c.ID))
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
		conditions, filterErr := LearningService.progressConditions(s, state)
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
	totals, err := LearningService.progressTotals(s, enrollmentIDs)
	if err != nil {
		return out, err
	}
	req, err := LearningService.courseRequirements(s, ids)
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

func (*learningService) myAssignments(s *Scope) repositories.ICourseAssignmentDo {
	a, m := s.Q.CourseAssignment, s.Q.CourseAssignmentMember
	return a.Join(m, m.AssignmentID.EqCol(a.ID), m.OrganizationID.EqCol(a.OrganizationID)).
		Where(m.UserID.Eq(s.User), m.RemovedAt.IsNull(), a.RevokedAt.IsNull())
}

func (*learningService) courseRequirements(
	s *Scope,
	ids []uint64,
) (map[uint64][]dto.CourseRequirement, error) {
	a := s.Q.CourseAssignment
	var rows []dto.CourseRequirement
	err := LearningService.myAssignments(s).Where(a.CourseID.In(ids...)).
		Select(a.CourseID, a.Title, a.Description, a.DeadlineAt).
		Order(a.DeadlineAt.IsNull(), a.DeadlineAt, a.ID).Scan(&rows)
	out := make(map[uint64][]dto.CourseRequirement)
	for _, r := range rows {
		out[r.CourseID] = append(out[r.CourseID], r)
	}
	return out, err
}

func (*learningService) learningCourse(
	s *Scope,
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

func (*learningService) Detail(
	s *Scope,
	scope string,
	id uint64,
) (dto.LearningDetail, error) {
	var out dto.LearningDetail
	err := s.Tx(func(tx *Scope) error {
		var err error
		out, err = LearningService.learningDetail(tx, scope, id)
		return err
	})
	return out, err
}

func (*learningService) learningDetail(
	s *Scope,
	scope string,
	id uint64,
) (dto.LearningDetail, error) {
	var out dto.LearningDetail
	course, row, err := LearningService.learningCourse(s, scope, id)
	if err != nil {
		return out, err
	}
	requirements, err := LearningService.courseRequirements(s, []uint64{course.ID})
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
	out.CourseDetail, err = CourseService.courseDetail(s, course.ID, course.CourseContent, false)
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
		if err := LearningService.readingPositions(s, &out, row); err != nil {
			return out, err
		}
	}
	if row != nil {
		if err := LearningService.annotateProgress(s, row.ID, &out); err != nil {
			return out, err
		}
		out.EnrollmentID = row.ID
	}
	return out, nil
}

func (*learningService) RecordCourseView(s *Scope, scope string, id uint64) (int64, error) {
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

func (*learningService) Cover(s *Scope, scope string, id uint64) (io.ReadCloser, error) {
	course, _, err := LearningService.learningCourse(s, scope, id)
	if err != nil {
		return nil, err
	}
	loc := courseCoverLocation(course.CourseContent)
	if loc == nil {
		return nil, invalid("此课程没有封面")
	}
	return loc.Open(s.DB.Statement.Context)
}

func (*learningService) learningChapterQuery(
	s *Scope,
	id, chapter uint64,
) (repositories.ICourseChapterDo, error) {
	course, _, err := LearningService.learningCourse(s, "learning", id)
	if err != nil {
		return nil, err
	}
	l := s.Q.CourseChapter
	if err = LearningService.checkSequence(s, id, chapter, course); err != nil {
		return nil, err
	}
	return l.Where(l.CourseID.Eq(course.ID), l.ID.Eq(chapter), l.IsDraft.Is(false)), nil
}

func (*learningService) PDF(s *Scope, id, chapter uint64) (*model.Attachment, error) {
	query, err := LearningService.learningChapterQuery(s, id, chapter)
	if err != nil {
		return nil, err
	}
	return CourseService.coursePDF(s, query)
}

func (*learningService) JoinCourse(s *Scope, courseID uint64) (uint64, error) {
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

// Four visible items plus one per source to identify which lists have more.
const homeLimit = 5
const homePracticeGroup dto.LearnerTaskGroup = "home"

func (*learningService) HomeSchedule(s *Scope) (dto.HomeSchedule, error) {
	now := time.Now()
	out := dto.HomeSchedule{ServerNow: now, Tasks: []dto.HomeTask{}}
	add := func(t dto.HomeTask) {
		out.Tasks = append(out.Tasks, t)
		if t.At != nil && t.At.After(now) && (out.RefreshAt == nil || t.At.Before(*out.RefreshAt)) {
			out.RefreshAt = t.At
		}
	}
	e, a, g := s.Q.Exam, s.Q.ExamAttempt, s.Q.PracticeProgress
	attempts := a.Where(
		a.UserID.Eq(s.User),
		a.Columns(a.ExamID).
			In(ExamAttemptService.learnerExams(s).Where(e.CourseID.IsNull()).Select(e.ID)),
	)
	n, err := attempts.Count()
	if err != nil {
		return out, err
	}
	if n == 0 {
		n, err = g.Where(g.UserID.Eq(s.User)).Count()
		if err != nil {
			return out, err
		}
	}
	out.Records = n > 0
	var live []dto.LearnerExamRecord
	err = attempts.Join(e, e.ID.EqCol(a.ExamID), e.OrganizationID.EqCol(a.OrganizationID)).
		Where(a.Status.Eq(string(enums.ExamAttemptStatusInProgress)), a.DeadlineAt.Gt(now)).
		Order(a.DeadlineAt, a.ID).Limit(homeLimit).
		Select(a.ID, a.ExamID, a.AttemptNo, a.DeadlineAt, e.Title).Scan(&live)
	if err != nil {
		return out, err
	}
	for _, r := range live {
		add(
			dto.HomeTask{
				Kind:      "exam",
				ID:        r.ExamID,
				Title:     r.Title,
				At:        &r.DeadlineAt,
				AttemptID: r.ID,
				AttemptNo: r.AttemptNo,
			},
		)
	}
	// Build independent queries so the open time filter cannot affect upcoming exams.
	unseen := func() repositories.IExamDo {
		history := a.Where(
			a.ExamID.EqCol(e.ID),
			a.UserID.Eq(s.User),
			a.OrganizationID.EqCol(e.OrganizationID),
		)
		return ExamAttemptService.learnerExams(s).
			Where(e.CourseID.IsNull()).
			Not(gen.Exists(history)).
			Where(e.Where(e.EndAt.IsNull()).Or(e.EndAt.Gt(now)))
	}
	available := unseen().Where(e.Where(e.StartAt.IsNull()).Or(e.StartAt.Lte(now)))
	open, err := available.
		Order(e.EndAt.IsNull(), e.EndAt, e.ID).Limit(homeLimit).Find()
	if err != nil {
		return out, err
	}
	out.OpenExams = int64(len(open))
	if len(open) == homeLimit {
		out.OpenExams, err = available.Count()
		if err != nil {
			return out, err
		}
	}
	for _, x := range open {
		add(
			dto.HomeTask{
				Kind:     "exam",
				ID:       x.ID,
				Title:    x.Title,
				At:       x.EndAt,
				Duration: x.DurationSeconds,
			},
		)
	}
	practices, err := PracticeService.LearnerList(s,
		dto.PageQuery{Page: 1, PageSize: homeLimit},
		homePracticeGroup,
	)
	if err != nil {
		return out, err
	}
	out.PendingPractices = practices.Total
	for _, p := range practices.Items {
		if !p.Completed && p.CanAnswer {
			add(
				dto.HomeTask{
					Kind:       "practice",
					ID:         strconv.FormatUint(p.ID, 10),
					Title:      p.Title,
					At:         p.DeadlineAt,
					Started:    p.Started,
					AllowStudy: p.AllowStudy,
					Count:      p.Count,
					Answered:   p.Answered,
				},
			)
		}
	}
	required, pending, err := LearningService.requiredTasks(s)
	out.PendingCourses = pending
	if err != nil {
		return out, err
	}
	for _, r := range required {
		add(r)
	}
	// Preserve exam precedence and each query's stable ID order on ties.
	slices.SortStableFunc(out.Tasks, func(x, y dto.HomeTask) int {
		if order := cmp.Compare(taskPriority(x), taskPriority(y)); order != 0 {
			return order
		}
		if x.At == nil && y.At == nil {
			return 0
		}
		if x.At == nil {
			return 1
		}
		if y.At == nil {
			return -1
		}
		return x.At.Compare(*y.At)
	})
	future, err := unseen().Where(e.StartAt.Gt(now)).Order(e.StartAt, e.ID).Limit(homeLimit).Find()
	if err != nil {
		return out, err
	}
	for _, x := range future {
		add(
			dto.HomeTask{
				Kind:      "exam",
				ID:        x.ID,
				Title:     x.Title,
				At:        x.StartAt,
				Duration:  x.DurationSeconds,
				Scheduled: true,
			},
		)
	}
	return out, nil
}

// Keep resumable attempts first and leave non-actionable finals behind open tasks.
func taskPriority(t dto.HomeTask) int {
	switch {
	case t.AttemptID != "" || t.ExamState == "in_progress":
		return 0
	case t.Kind == "practice" && t.Started:
		return 1
	case t.ExamState == "grading" || t.ExamState == "exhausted":
		return 3
	default:
		return 2
	}
}

func (*learningService) requiredTasks(s *Scope) ([]dto.HomeTask, int, error) {
	a, m, c, e := s.Q.CourseAssignment, s.Q.CourseAssignmentMember, s.Q.Course, s.Q.CourseEnrollment
	type candidate struct {
		ID           uint64
		Title        string
		EnrollmentID uint64
		FinalExamID  *string
		StartedAt    *time.Time
		task         dto.HomeTask
	}
	var rows []candidate
	err := CourseService.assignmentRoster(s).
		Join(c, c.ID.EqCol(a.CourseID), c.OrganizationID.EqCol(m.OrganizationID)).
		Where(m.UserID.Eq(s.User), a.RevokedAt.IsNull(), e.CompletedAt.IsNull(), c.Status.Eq(model.CourseStatusListed), c.DeletedAt.IsNull()).
		Select(c.ID, c.Title, e.StartedAt, e.ID.As("enrollment_id"), c.FinalExamID).
		Group(c.ID, c.Title, e.StartedAt, e.ID, c.FinalExamID).
		Order(a.DeadlineAt.Min().IsNull(), a.DeadlineAt.Min(), c.ID).
		Scan(&rows)
	if err != nil || len(rows) == 0 {
		return nil, 0, err
	}
	// Rank before limiting so waiting for review cannot hide a later actionable course.
	var enrollments []uint64
	for _, r := range rows {
		if r.EnrollmentID != 0 && r.FinalExamID != nil {
			enrollments = append(enrollments, r.EnrollmentID)
		}
	}
	progress, err := LearningService.progressTotals(s, enrollments)
	if err != nil {
		return nil, 0, err
	}
	for i := range rows {
		r := &rows[i]
		r.task = dto.HomeTask{
			Kind:    "course",
			ID:      strconv.FormatUint(r.ID, 10),
			Title:   r.Title,
			Started: r.StartedAt != nil,
		}
		if exam := progress[r.EnrollmentID].FinalExam; exam != nil {
			r.task.ExamState = exam.State
		}
	}
	slices.SortStableFunc(rows, func(x, y candidate) int {
		return cmp.Compare(taskPriority(x.task), taskPriority(y.task))
	})
	pending := 0
	for _, r := range rows {
		if r.task.ExamState != "grading" && r.task.ExamState != "exhausted" {
			pending++
		}
	}
	rows = rows[:min(homeLimit, len(rows))]

	// Read the original timestamp, since MIN(timestamp) loses its type on SQLite.
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	requirements, err := LearningService.courseRequirements(s, ids)
	if err != nil {
		return nil, 0, err
	}
	tasks := make([]dto.HomeTask, 0, len(rows))
	for _, r := range rows {
		if group := requirements[r.ID]; len(group) > 0 {
			r.task.At = group[0].DeadlineAt
			tasks = append(tasks, r.task)
		}
	}
	return tasks, pending, nil
}

func (*learningService) HomeCourses(s *Scope) (dto.HomeCourses, error) {
	page := dto.PageQuery{Page: 1, PageSize: 4}
	rows, err := LearningService.learningList(s, "mine", "", 0, page, true, "", "")
	mine := len(rows.Items) > 0
	if err == nil && !mine {
		rows, err = LearningService.learningList(s, "library", "", 0, page, true, "", "")
	}
	return dto.HomeCourses{Mine: mine, Items: rows.Items}, err
}

// Split a credited heartbeat at local midnight, in the same transaction as chapter progress.
func (*learningService) addDailyStudy(s *Scope, now time.Time, seconds int64) error {
	midnight := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	today := min(seconds, int64(now.Sub(midnight)/time.Second))
	rows := []*model.DailyStudy{}
	if today < seconds {
		rows = append(
			rows,
			&model.DailyStudy{
				UserID:  s.User,
				Day:     midnight.AddDate(0, 0, -1).Format(time.DateOnly),
				Seconds: seconds - today,
			},
		)
	}
	if today > 0 {
		rows = append(
			rows,
			&model.DailyStudy{UserID: s.User, Day: now.Format(time.DateOnly), Seconds: today},
		)
	}
	// Gen does not support arithmetic assignments in ON CONFLICT.
	return s.DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "organization_id"}, {Name: "user_id"}, {Name: "day"}},
		DoUpdates: clause.Assignments(
			map[string]any{"seconds": gorm.Expr("daily_study.seconds + excluded.seconds")},
		),
	}).Create(&rows).Error
}

func (*learningService) Overview(s *Scope) (dto.LearningOverview, error) {
	var out dto.LearningOverview
	now := time.Now()
	e, p := s.Q.CourseEnrollment, s.Q.CourseChapterProgress
	var err error
	out.CompletedCourses, err = e.Where(e.UserID.Eq(s.User), e.CompletedAt.IsNotNull()).Count()
	if err != nil {
		return out, err
	}
	var totals struct{ Seconds *int64 }
	err = p.Join(e, e.ID.EqCol(p.EnrollmentID), e.OrganizationID.EqCol(p.OrganizationID)).
		Where(e.UserID.Eq(s.User)).Select(p.StudySeconds.Sum().As("seconds")).Scan(&totals)
	if err != nil {
		return out, err
	}
	if totals.Seconds != nil {
		out.StudySeconds = *totals.Seconds
	}

	// Read archived and current counts in one statement so a restart cannot double count.
	g, a := s.Q.PracticeProgress, s.Q.PracticeAnswer
	var rounds []struct{ ArchivedAnswered, CurrentCount int64 }
	err = g.LeftJoin(a, a.ProgressID.EqCol(g.ID), a.OrganizationID.EqCol(g.OrganizationID), a.AttemptNo.Eq(1)).
		Where(g.UserID.Eq(s.User)).
		Select(g.ArchivedAnswered, a.ID.Count().As("current_count")).
		Group(g.ID, g.ArchivedAnswered).
		Scan(&rounds)
	if err != nil {
		return out, err
	}
	for _, r := range rounds {
		out.Answered += r.ArchivedAnswered + r.CurrentCount
	}

	i := s.Q.CertificateIssue
	out.ValidCertificates, err = i.Where(i.UserID.Eq(s.User), i.CreatedAt.Lte(now), i.RevokedAt.IsNull(), i.Review.Is(false),
		i.Where(i.ExpiresAt.IsNull()).Or(i.ExpiresAt.Gt(now))).
		Count()
	if err != nil {
		return out, err
	}

	d := s.Q.DailyStudy
	start := now.AddDate(0, 0, -29)
	rows, err := d.Where(d.UserID.Eq(s.User), d.Day.Between(start.Format(time.DateOnly), now.Format(time.DateOnly))).
		Order(d.Day).
		Find()
	if err != nil {
		return out, err
	}
	for n := 0; n < 30; n++ {
		day := dto.StudyDay{Day: start.AddDate(0, 0, n).Format(time.DateOnly)}
		if len(rows) > 0 && rows[0].Day == day.Day {
			day.Seconds = rows[0].Seconds
			rows = rows[1:]
		}
		out.Days = append(out.Days, day)
	}
	return out, nil
}
