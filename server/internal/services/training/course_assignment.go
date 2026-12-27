package training

import (
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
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

func (s *Scope) editableAssignment(id uint64) (*model.CourseAssignment, error) {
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
func (s *Scope) assignmentMembers(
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
	people, err := s.examParticipants("", rules)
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

func (*trainingService) PreviewAssignment(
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
	members, existing, err := s.assignmentMembers(id, in.Audience)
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

func (*trainingService) AssignCourse(s *Scope, id uint64, in dto.AssignmentInput) (uint64, error) {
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
		} else if _, err := tx.editableAssignment(id); err != nil {
			return err
		}
		members, existing, err := tx.assignmentMembers(id, in.Audience)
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

func (*trainingService) UpdateAssignment(s *Scope, id uint64, in dto.AssignmentFields) error {
	return s.Tx(func(tx *Scope) error {
		row, err := tx.editableAssignment(id)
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

func (*trainingService) RevokeAssignment(s *Scope, id uint64) error {
	a := s.Q.CourseAssignment
	res, err := a.Where(a.ID.Eq(id), a.RevokedAt.IsNull()).
		UpdateSimple(a.RevokedAt.Value(time.Now()), a.RevokedBy.Value(s.User))
	if err == nil && res.RowsAffected == 0 {
		return conflict("指派不存在或已撤销")
	}
	return err
}

func (*trainingService) RemoveAssignmentMember(s *Scope, id, member uint64) error {
	return s.Tx(func(tx *Scope) error {
		if _, err := tx.editableAssignment(id); err != nil {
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
