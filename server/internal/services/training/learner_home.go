package training

import (
	"cmp"
	"slices"
	"strconv"
	"time"

	"gorm.io/gen"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
)

// Four visible items plus one per source to identify which lists have more.
const homeLimit = 5
const homePracticeGroup dto.LearnerTaskGroup = "home"

func (*trainingService) HomeSchedule(s *Scope) (dto.HomeSchedule, error) {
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
		a.Columns(a.ExamID).In(s.learnerExams().Where(e.CourseID.IsNull()).Select(e.ID)),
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
		return s.learnerExams().Where(e.CourseID.IsNull()).Not(gen.Exists(history)).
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
	practices, err := TrainingService.LearnerPractices(s,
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
	required, pending, err := s.requiredTasks()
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

func (s *Scope) requiredTasks() ([]dto.HomeTask, int, error) {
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
	err := s.assignmentRoster().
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
	progress, err := s.progressTotals(enrollments)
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
	requirements, err := s.courseRequirements(ids)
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

func (*trainingService) HomeCourses(s *Scope) (dto.HomeCourses, error) {
	page := dto.PageQuery{Page: 1, PageSize: 4}
	rows, err := s.learningList("mine", "", 0, page, true, "", "")
	mine := len(rows.Items) > 0
	if err == nil && !mine {
		rows, err = s.learningList("library", "", 0, page, true, "", "")
	}
	return dto.HomeCourses{Mine: mine, Items: rows.Items}, err
}
