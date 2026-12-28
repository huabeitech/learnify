package services

import (
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/repositories"
)

func validateAssignment(in *dto.AssignmentFields, previous *time.Time) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	if in.Title == "" || utf8.RuneCountInString(in.Title) > 200 {
		return invalid("请填写 1 至 200 字的任务名称")
	}
	if utf8.RuneCountInString(in.Description) > 1000 {
		return invalid("学习要求不能超过 1000 字")
	}
	if previous != nil {
		if in.DeadlineAt == nil || in.DeadlineAt.Before(*previous) {
			return invalid("已有截止时间只能延期")
		}
		if previous.Equal(*in.DeadlineAt) {
			return nil
		}
	}
	if in.DeadlineAt != nil && !in.DeadlineAt.After(time.Now()) {
		return invalid("请选择未来的截止时间")
	}
	return nil
}

func (*courseService) editableAssignment(s *Scope, id uint64) (*model.CourseAssignment, error) {
	a := s.Q.CourseAssignment
	row, err := a.Clauses(lock).Where(a.ID.Eq(id)).First()
	if err != nil {
		return nil, err
	}
	if row.RevokedAt != nil {
		return nil, conflict("指派已撤销")
	}
	return row, nil
}

// Resolve the directory once per submission. Only fixed membership is persisted.
func (*courseService) assignmentMembers(
	s *Scope,
	id uint64,
	in dto.ExamAudience,
) ([]*model.CourseAssignmentMember, int, error) {
	if in.All && len(in.Users)+len(in.Departments) > 0 {
		return nil, 0, invalid("全部人员不能与指定人员或部门同时选择")
	}
	rules, err := examAudienceRows("", in)
	if err != nil {
		return nil, 0, err
	}
	people, err := ExamService.examParticipants(s, "", rules)
	if err != nil {
		return nil, 0, err
	}
	existing := map[string]*model.CourseAssignmentMember{}
	if id != 0 {
		m := s.Q.CourseAssignmentMember
		rows, err := m.Where(m.AssignmentID.Eq(id)).Find()
		if err != nil {
			return nil, 0, err
		}
		for _, row := range rows {
			existing[row.UserID] = row
		}
	}
	members := make([]*model.CourseAssignmentMember, 0, len(people))
	for _, p := range people {
		old := existing[p.UserID]
		if old != nil && old.RemovedAt == nil {
			continue
		}
		member := &model.CourseAssignmentMember{
			AssignmentID:   id,
			UserID:         p.UserID,
			DisplayName:    p.DisplayName,
			DepartmentID:   p.DepartmentID,
			DepartmentName: p.DepartmentName,
			CreatedBy:      s.User,
		}
		if old != nil {
			member.ID = old.ID
		}
		members = append(members, member)
	}
	return members, len(people) - len(members), nil
}

func (*courseService) PreviewAssignment(
	s *Scope,
	id uint64,
	in dto.AssignmentInput,
) (dto.AssignmentPreview, error) {
	var out dto.AssignmentPreview
	if id != 0 {
		a := s.Q.CourseAssignment
		row, err := a.Where(a.ID.Eq(id), a.RevokedAt.IsNull()).First()
		if err != nil {
			return out, err
		}
		in.CourseID = row.CourseID
	}
	c := s.Q.Course
	if _, err := c.Where(c.ID.Eq(in.CourseID), c.Status.Eq(model.CourseStatusListed)).First(); err != nil {
		return out, err
	}
	members, existing, err := CourseService.assignmentMembers(s, id, in.Audience)
	if err != nil {
		return out, err
	}
	out.Total = len(members)
	out.Existing = existing
	if len(members) > 0 {
		ids := make(map[string]bool, len(members))
		for _, m := range members {
			ids[m.UserID] = true
			out.Names = append(out.Names, m.DisplayName)
		}
		e := s.Q.CourseEnrollment
		rows, err := e.Select(e.UserID).
			Where(e.CourseID.Eq(in.CourseID), e.CompletedAt.IsNotNull()).
			Find()
		if err != nil {
			return out, err
		}
		for _, r := range rows {
			if ids[r.UserID] {
				out.Completed++
			}
		}
	}
	return out, nil
}

func (*courseService) Assign(s *Scope, id uint64, in dto.AssignmentInput) (uint64, error) {
	err := s.Tx(func(tx *Scope) error {
		if id == 0 {
			if err := validateAssignment(&in.AssignmentFields, nil); err != nil {
				return err
			}
			c := tx.Q.Course
			course, err := c.Clauses(lock).Where(c.ID.Eq(in.CourseID)).First()
			if err != nil {
				return err
			}
			if course.Status != model.CourseStatusListed {
				return conflict("仅可指派已上架课程")
			}
			row := model.CourseAssignment{
				CourseID:    course.ID,
				Title:       in.Title,
				Description: in.Description,
				DeadlineAt:  in.DeadlineAt,
				CreatedBy:   tx.User,
			}
			if err := tx.Q.CourseAssignment.Create(&row); err != nil {
				return err
			}
			id = row.ID
		} else if _, err := CourseService.editableAssignment(tx, id); err != nil {
			return err
		}
		members, existing, err := CourseService.assignmentMembers(tx, id, in.Audience)
		if err != nil {
			return err
		}
		if len(members) == 0 && existing == 0 {
			return invalid("请至少选择一名启用的学员")
		}
		m := tx.Q.CourseAssignmentMember
		fresh := members[:0]
		for _, r := range members {
			if r.ID == 0 {
				fresh = append(fresh, r)
				continue
			}
			// Restore the same membership and refresh the assignment-time snapshot.
			r.CreatedAt = time.Now()
			_, err := m.Where(m.ID.Eq(r.ID)).
				Select(m.CreatedBy, m.CreatedAt, m.DepartmentID, m.DepartmentName, m.DisplayName, m.RemovedAt, m.RemovedBy).
				Updates(r)
			if err != nil {
				return err
			}
		}
		if len(fresh) == 0 {
			return nil
		}
		return m.CreateInBatches(fresh, 100)
	})
	return id, err
}

func (*courseService) UpdateAssignment(s *Scope, id uint64, in dto.AssignmentFields) error {
	return s.Tx(func(tx *Scope) error {
		row, err := CourseService.editableAssignment(tx, id)
		if err != nil {
			return err
		}
		if err = validateAssignment(&in, row.DeadlineAt); err != nil {
			return err
		}
		a := tx.Q.CourseAssignment
		_, err = a.Where(a.ID.Eq(id)).
			Select(a.Title, a.Description, a.DeadlineAt).
			Updates(&model.CourseAssignment{Title: in.Title, Description: in.Description, DeadlineAt: in.DeadlineAt})
		return err
	})
}

func (*courseService) RevokeAssignment(s *Scope, id uint64) error {
	a := s.Q.CourseAssignment
	res, err := a.Where(a.ID.Eq(id), a.RevokedAt.IsNull()).
		UpdateSimple(a.RevokedAt.Value(time.Now()), a.RevokedBy.Value(s.User))
	if err == nil && res.RowsAffected == 0 {
		return conflict("指派不存在或已撤销")
	}
	return err
}

func (*courseService) RemoveAssignmentMember(s *Scope, id, member uint64) error {
	return s.Tx(func(tx *Scope) error {
		if _, err := CourseService.editableAssignment(tx, id); err != nil {
			return err
		}
		m := tx.Q.CourseAssignmentMember
		res, err := m.Where(m.AssignmentID.Eq(id), m.ID.Eq(member), m.RemovedAt.IsNull()).
			UpdateSimple(m.RemovedAt.Value(time.Now()), m.RemovedBy.Value(tx.User))
		if err == nil && res.RowsAffected == 0 {
			return conflict("学员不在任务名单中")
		}
		return err
	})
}

func (*courseService) assignmentRoster(s *Scope) repositories.ICourseAssignmentMemberDo {
	m, a, e := s.Q.CourseAssignmentMember, s.Q.CourseAssignment, s.Q.CourseEnrollment
	return m.Join(a, a.ID.EqCol(m.AssignmentID), a.OrganizationID.EqCol(m.OrganizationID)).
		LeftJoin(e, e.UserID.EqCol(m.UserID), e.OrganizationID.EqCol(m.OrganizationID), e.CourseID.EqCol(a.CourseID)).
		Where(m.RemovedAt.IsNull())
}

func (*courseService) Assignments(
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
	err = CourseService.assignmentRoster(s).Where(m.AssignmentID.In(ids...)).Group(m.AssignmentID).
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

func (*courseService) AssignmentMembers(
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
	q := CourseService.assignmentRoster(s).Where(m.AssignmentID.Eq(id))
	if keyword != "" {
		q = q.Where(repositories.SearchContains(m.DisplayName, keyword))
	}
	if department != "" {
		q = q.Where(repositories.SearchContains(m.DepartmentName, department))
	}
	conditions, err := LearningService.progressConditions(s, state)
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
	totals, err := LearningService.progressTotals(s, ids)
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

func (*courseService) Enrollments(
	s *Scope,
	page dto.PageQuery,
	filter dto.CourseEnrollmentFilter,
) (dto.PageResult[dto.CourseEnrollmentRecord], error) {
	e, u, d, c := s.Q.CourseEnrollment, s.Q.User, s.Q.Department, s.Q.Course
	query := e.LeftJoin(u, u.ID.EqCol(e.UserID), u.OrganizationID.EqCol(e.OrganizationID)).
		LeftJoin(d, d.ID.EqCol(u.DepartmentID), d.OrganizationID.EqCol(e.OrganizationID)).
		LeftJoin(c, c.ID.EqCol(e.CourseID), c.OrganizationID.EqCol(e.OrganizationID))
	if filter.Learner != "" {
		query = query.Where(
			e.Where(repositories.SearchContains(u.DisplayName, filter.Learner)).
				Or(repositories.SearchContains(u.Username, filter.Learner)),
		)
	}
	if filter.Title != "" {
		query = query.Where(repositories.SearchContains(c.Title, filter.Title))
	}
	if filter.Department != "" {
		query = query.Where(repositories.SearchContains(d.Name, filter.Department))
	}
	if !filter.From.IsZero() {
		query = query.Where(e.CreatedAt.Gte(filter.From))
	}
	if !filter.Until.IsZero() {
		query = query.Where(e.CreatedAt.Lt(filter.Until))
	}
	conditions, err := LearningService.progressConditions(s, filter.State)
	if err != nil {
		return dto.PageResult[dto.CourseEnrollmentRecord]{}, err
	}
	query = query.Where(conditions...)
	if !filter.CompletedFrom.IsZero() {
		query = query.Where(e.CompletedAt.Gte(filter.CompletedFrom))
	}
	if !filter.CompletedUntil.IsZero() {
		query = query.Where(e.CompletedAt.Lt(filter.CompletedUntil))
	}
	total, err := query.Count()
	result := dto.NewPageResult[dto.CourseEnrollmentRecord](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return result, err
	}
	var rows []struct {
		dto.CourseEnrollmentRecord
		Username string
	}
	chapter := s.Q.CourseChapter
	err = query.LeftJoin(chapter,
		chapter.ID.EqCol(e.LastOpenedChapterID),
		chapter.CourseID.EqCol(e.CourseID),
		chapter.OrganizationID.EqCol(e.OrganizationID),
		chapter.IsDraft.Is(false),
	).Select(
		e.ID, u.AvatarURL.As("avatar"), u.Username, u.DisplayName.As("name"),
		d.Name.As("department_name"), c.Title, e.CreatedAt.As("enrolled_at"),
		chapter.Title.As("last_opened_chapter_title"), e.LastOpenedAt,
	).
		Order(e.CreatedAt.Desc(), e.ID.Desc()).
		Offset(page.Offset()).Limit(page.PageSize).Scan(&rows)
	if err != nil {
		return result, err
	}
	var ids []uint64
	for _, r := range rows {
		if strings.TrimSpace(r.Name) == "" {
			r.Name = r.Username
		}
		result.Items = append(result.Items, r.CourseEnrollmentRecord)
		ids = append(ids, r.ID)
	}
	totals, err := LearningService.progressTotals(s, ids)
	for i := range result.Items {
		r := &result.Items[i]
		r.LearningProgress = totals[r.ID]
	}
	return result, err
}
