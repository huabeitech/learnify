package training

import (
	"time"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/repositories"
)

func (s *Scope) assignmentRoster() repositories.ICourseAssignmentMemberDo {
	m, a, e := s.Q.CourseAssignmentMember, s.Q.CourseAssignment, s.Q.CourseEnrollment
	return m.Join(a, a.ID.EqCol(m.AssignmentID), a.OrganizationID.EqCol(m.OrganizationID)).
		LeftJoin(e, e.UserID.EqCol(m.UserID), e.OrganizationID.EqCol(m.OrganizationID), e.CourseID.EqCol(a.CourseID)).
		Where(m.RemovedAt.IsNull())
}

func (*trainingService) Assignments(
	s *Scope,
	page dto.PageQuery,
	keyword, status string,
) (dto.PageResult[dto.Assignment], error) {
	a, c := s.Q.CourseAssignment, s.Q.Course
	var out dto.PageResult[dto.Assignment]
	q := a.LeftJoin(c, c.ID.EqCol(a.CourseID), c.OrganizationID.EqCol(a.OrganizationID))
	if keyword != "" {
		q = q.Where(
			a.Where(repositories.SearchContains(a.Title, keyword)).
				Or(repositories.SearchContains(c.Title, keyword)),
		)
	}
	switch status {
	case "active":
		q = q.Where(a.RevokedAt.IsNull())
	case "revoked":
		q = q.Where(a.RevokedAt.IsNotNull())
	case "expired":
		q = q.Where(a.RevokedAt.IsNull(), a.DeadlineAt.Lt(time.Now()))
	case "":
	default:
		return out, invalid("指派状态无效")
	}
	total, err := q.Count()
	out = dto.NewPageResult[dto.Assignment](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return out, err
	}
	err = q.Select(a.ID, a.CourseID, c.Title.As("course_title"), a.Title, a.Description, a.CreatedAt, a.DeadlineAt, a.RevokedAt).
		Order(a.CreatedAt.Desc(), a.ID.Desc()).
		Offset(page.Offset()).
		Limit(page.PageSize).
		Scan(&out.Items)
	if err != nil {
		return out, err
	}
	ids := make([]uint64, 0, len(out.Items))
	byID := map[uint64]*dto.Assignment{}
	for i := range out.Items {
		item := &out.Items[i]
		ids = append(ids, item.ID)
		byID[item.ID] = item
	}
	m, e := s.Q.CourseAssignmentMember, s.Q.CourseEnrollment
	var counts []struct {
		AssignmentID                       uint64
		Total, Started, Studied, Completed int64
	}
	err = s.assignmentRoster().Where(m.AssignmentID.In(ids...)).Group(m.AssignmentID).
		Select(m.AssignmentID, m.ID.Count().As("total"), e.StartedAt.Count().As("started"), e.ChaptersCompletedAt.Count().As("studied"), e.CompletedAt.Count().As("completed")).
		Scan(&counts)
	for _, r := range counts {
		x := byID[r.AssignmentID]
		x.Total = r.Total
		x.Started = r.Started
		x.ExamReady = max(0, r.Studied-r.Completed)
		x.Completed = r.Completed
	}
	return out, err
}

func (*trainingService) AssignmentMembers(
	s *Scope,
	id uint64,
	page dto.PageQuery,
	keyword, department, state, timing string,
) (dto.PageResult[dto.AssignmentMember], error) {
	var out dto.PageResult[dto.AssignmentMember]
	a, m, e, l := s.Q.CourseAssignment, s.Q.CourseAssignmentMember, s.Q.CourseEnrollment, s.Q.CourseChapter
	task, err := a.Where(a.ID.Eq(id)).First()
	if err != nil {
		return out, err
	}
	q := s.assignmentRoster().Where(m.AssignmentID.Eq(id))
	if keyword != "" {
		q = q.Where(repositories.SearchContains(m.DisplayName, keyword))
	}
	if department != "" {
		q = q.Where(repositories.SearchContains(m.DepartmentName, department))
	}
	conditions, err := s.progressConditions(state)
	if err != nil {
		return out, err
	}
	q = q.Where(conditions...)
	if timing != "" {
		if task.DeadlineAt == nil {
			return dto.NewPageResult[dto.AssignmentMember](nil, 0), nil
		}
		deadline := *task.DeadlineAt
		switch timing {
		case "overdue":
			if !time.Now().After(deadline) {
				return dto.NewPageResult[dto.AssignmentMember](nil, 0), nil
			}
			q = q.Where(e.CompletedAt.IsNull())
		case "late":
			q = q.Where(e.CompletedAt.Gt(deadline))
		case "onTime":
			q = q.Where(e.CompletedAt.Lte(deadline))
		case "waiting":
			if time.Now().After(deadline) {
				return dto.NewPageResult[dto.AssignmentMember](nil, 0), nil
			}
			q = q.Where(e.CompletedAt.IsNull())
		default:
			return out, invalid("截止情况无效")
		}
	}
	total, err := q.Count()
	out = dto.NewPageResult[dto.AssignmentMember](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return out, err
	}
	err = q.LeftJoin(l, l.ID.EqCol(e.LastOpenedChapterID), l.OrganizationID.EqCol(m.OrganizationID), l.CourseID.EqCol(a.CourseID), l.IsDraft.Is(false)).
		Select(m.ID, m.DisplayName.As("name"), m.DepartmentName, e.ID.As("enrollment_id"), e.CreatedAt.As("enrolled_at"), e.LastOpenedAt, l.Title.As("last_opened_chapter_title")).
		Order(m.ID).
		Offset(page.Offset()).
		Limit(page.PageSize).
		Scan(&out.Items)
	if err != nil {
		return out, err
	}
	var ids []uint64
	for _, r := range out.Items {
		if r.EnrollmentID != 0 {
			ids = append(ids, r.EnrollmentID)
		}
	}
	totals, err := s.progressTotals(ids)
	if err != nil {
		return out, err
	}
	chapters, err := l.Where(l.CourseID.Eq(task.CourseID), l.IsDraft.Is(false)).Count()
	for i := range out.Items {
		r := &out.Items[i]
		r.LearningProgress = totals[r.EnrollmentID]
		r.ChapterCount = int(chapters)
	}
	return out, err
}
