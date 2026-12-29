package services

import (
	"sort"
	"strconv"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/renders"
)

const closingWindow = 72 * time.Hour

func Workbench(s *Scope, can func(constant.PermissionDefinition) bool) (dto.Workbench, error) {
	out := dto.Workbench{
		Totals:   map[string]int64{},
		Courses:  []dto.CourseListItem{},
		Schedule: []dto.ScheduleItem{},
		Events:   []dto.TrainingEvent{},
	}
	q := s.Q
	var err error
	if can(constant.PermissionUserView) {
		out.Totals["users"], err = q.User.Where().Count()
		if err != nil {
			return out, err
		}
	}
	if can(constant.PermissionTrainingContent) {
		out.Totals["questions"], err = q.Question.Where().Count()
		if err != nil {
			return out, err
		}
		out.Totals["papers"], err = PaperService.visiblePapers(s, "").Count()
		if err != nil {
			return out, err
		}
	}
	if can(constant.PermissionCourseManage) {
		c := q.Course
		out.Totals["courses"], err = c.Where().Count()
		if err != nil {
			return out, err
		}
		rows, err := c.Where(c.Status.Eq(model.CourseStatusListed)).
			Order(c.PublishedAt.Desc(), c.ID.Desc()).
			Limit(6).
			Find()
		if err != nil {
			return out, err
		}
		out.Courses, err = renders.Courses(q, rows)
		if err != nil {
			return out, err
		}
		records, err := CourseService.Enrollments(s,
			dto.PageQuery{Page: 1, PageSize: 3},
			dto.CourseEnrollmentFilter{},
		)
		if err != nil {
			return out, err
		}
		for _, r := range records.Items {
			out.Events = append(
				out.Events,
				dto.TrainingEvent{Kind: "course", Title: r.Title, Name: r.Name, At: r.EnrolledAt},
			)
		}
	}
	now := time.Now()
	if can(constant.PermissionExamManage) || can(constant.PermissionExamResults) {
		if err = workbenchExams(s, &out, now, can(constant.PermissionExamManage)); err != nil {
			return out, err
		}
	}
	if can(constant.PermissionExamResults) || can(constant.PermissionExamGrade) {
		if err = examEvents(s, &out, can(constant.PermissionExamGrade)); err != nil {
			return out, err
		}
	}
	if can(constant.PermissionPracticeManage) {
		if err = workbenchPractices(s, &out, now); err != nil {
			return out, err
		}
	}
	sort.SliceStable(out.Schedule, func(i, j int) bool {
		a, b := out.Schedule[i].At, out.Schedule[j].At
		return a != nil && (b == nil || a.Before(*b))
	})
	out.Schedule = out.Schedule[:min(2, len(out.Schedule))]
	sort.SliceStable(
		out.Events,
		func(i, j int) bool { return out.Events[i].At.After(out.Events[j].At) },
	)
	out.Events = out.Events[:min(3, len(out.Events))]
	return out, nil
}

func workbenchExams(s *Scope, out *dto.Workbench, now time.Time, manage bool) error {
	e := s.Q.Exam
	query := e.Where()
	if !manage {
		query = query.Where(e.PublishedAt.IsNotNull())
	}
	var err error
	out.Totals["exams"], err = query.Count()
	if err != nil {
		return err
	}
	active := e.Where(e.Enabled.Eq(true), e.PublishedAt.IsNotNull(), e.EndAt.Gt(now))
	open := active.Where(e.StartAt.Lte(now))
	out.Totals["closing"], err = open.Where(e.EndAt.Lte(now.Add(closingWindow))).Count()
	if err != nil {
		return err
	}
	rows, err := open.Order(e.EndAt.Asc(), e.ID.Asc()).Limit(2).Find()
	if err != nil {
		return err
	}
	future, err := active.Where(e.StartAt.Gt(now)).
		Order(e.StartAt.Asc(), e.ID.Asc()).
		Limit(2).
		Find()
	if err != nil {
		return err
	}
	rows = append(rows, future...)
	var ids []string
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	counts, err := ExamService.examCounts(s, ids)
	if err != nil {
		return err
	}
	for _, row := range rows {
		scheduled := row.StartAt != nil && row.StartAt.After(now)
		at := row.EndAt
		if scheduled {
			at = row.StartAt
		}
		n := counts[row.ID]
		out.Schedule = append(
			out.Schedule,
			dto.ScheduleItem{
				Kind:      "exam",
				ID:        row.ID,
				Title:     row.Title,
				At:        at,
				Scheduled: scheduled,
				Total:     n.Participants,
				Done:      n.Submitted,
			},
		)
	}
	return nil
}

func examEvents(s *Scope, out *dto.Workbench, grade bool) error {
	a, p, e := s.Q.ExamAttempt, s.Q.ExamParticipant, s.Q.Exam
	query := a.Join(p, p.ExamID.EqCol(a.ExamID), p.UserID.EqCol(a.UserID), p.OrganizationID.EqCol(a.OrganizationID)).
		Join(e, e.ID.EqCol(a.ExamID), e.OrganizationID.EqCol(a.OrganizationID)).
		Where(e.PublishedAt.IsNotNull(), a.Status.Eq(string(enums.ExamAttemptStatusSubmitted)))
	if grade {
		n, err := query.Where(a.Score.IsNull(), a.GradingState.Neq(gradeDone)).
			Count()
		if err != nil {
			return err
		}
		out.Totals["pending"] = n
	}
	var rows []dto.TrainingEvent
	err := query.Where(a.SubmittedAt.IsNotNull()).
		Select(p.DisplayName.As("name"), e.Title, a.SubmittedAt.As("at")).
		Order(a.SubmittedAt.Desc(), a.ID.Desc()).
		Limit(3).
		Scan(&rows)
	for _, row := range rows {
		row.Kind = "exam"
		out.Events = append(out.Events, row)
	}
	return err
}

func workbenchPractices(s *Scope, out *dto.Workbench, now time.Time) error {
	p, g, u, it := s.Q.Practice, s.Q.PracticeProgress, s.Q.User, s.Q.PracticeItem
	var err error
	out.Totals["practices"], err = p.Where().Count()
	if err != nil {
		return err
	}
	rows, err := p.Where(p.PublishedAt.IsNotNull(), p.Where(p.DeadlineAt.Gt(now)).Or(p.DeadlineAt.IsNull())).
		Order(p.DeadlineAt.Asc(), p.ID.Desc()).
		Limit(2).
		Find()
	if err != nil {
		return err
	}
	for _, row := range rows {
		var counts dto.PracticeRoster
		if err = PracticeService.practiceCounts(s, row.ID, &counts); err != nil {
			return err
		}
		n, err := it.Where(it.PracticeID.Eq(row.ID)).Count()
		if err != nil {
			return err
		}
		out.Schedule = append(
			out.Schedule,
			dto.ScheduleItem{
				Kind:      "practice",
				ID:        strconv.FormatUint(row.ID, 10),
				Title:     row.Title,
				At:        row.DeadlineAt,
				Total:     int64(counts.Eligible),
				Done:      int64(counts.Completed),
				Questions: n,
			},
		)
	}
	var events []dto.TrainingEvent
	err = g.Join(p, p.ID.EqCol(g.PracticeID), p.OrganizationID.EqCol(g.OrganizationID)).
		Join(u, u.ID.EqCol(g.UserID), u.OrganizationID.EqCol(g.OrganizationID)).
		Where(g.FirstCompletedAt.IsNotNull()).
		Select(g.FirstCompletedAt.As("at"), p.Title, u.DisplayName.As("name")).
		Order(g.FirstCompletedAt.Desc(), g.ID.Desc()).
		Limit(3).
		Scan(&events)
	for _, row := range events {
		row.Kind = "practice"
		out.Events = append(out.Events, row)
	}
	return err
}
