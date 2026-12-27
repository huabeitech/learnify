package training

import (
	"encoding/json"
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
)

func examJSON(value any) string {
	// Only typed exam configuration and snapshot values are encoded here.
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func examAudienceInput(rows []*model.ExamAudience) dto.ExamAudience {
	result := dto.ExamAudience{
		Audience:           dto.Audience{Users: []string{}, Departments: []uint64{}},
		IncludeDescendants: true,
	}
	for _, row := range rows {
		switch row.TargetType {
		case enums.ExamAudienceTargetTypeAll:
			result.All = true
		case enums.ExamAudienceTargetTypeUser:
			result.Users = append(result.Users, *row.UserID)
		case enums.ExamAudienceTargetTypeDepartment:
			result.Departments = append(result.Departments, *row.DepartmentID)
			result.IncludeDescendants = row.IncludeDescendants
		}
	}
	return result
}

func examAudienceRows(examID string, in dto.ExamAudience) ([]*model.ExamAudience, error) {
	if in.All {
		return []*model.ExamAudience{
			{ExamID: examID, TargetType: enums.ExamAudienceTargetTypeAll},
		}, nil
	}
	rows := make([]*model.ExamAudience, 0, len(in.Users)+len(in.Departments))
	users := map[string]bool{}
	for _, raw := range in.Users {
		id, err := httpx.ParseUUID(raw)
		if err != nil {
			return nil, invalid("参与用户无效")
		}
		if !users[id] {
			rows = append(
				rows,
				&model.ExamAudience{
					ExamID:     examID,
					TargetType: enums.ExamAudienceTargetTypeUser,
					UserID:     &id,
				},
			)
			users[id] = true
		}
	}
	departments := map[uint64]bool{}
	for _, id := range in.Departments {
		if id == 0 {
			return nil, invalid("参与部门无效")
		}
		if !departments[id] {
			rows = append(
				rows,
				&model.ExamAudience{
					ExamID:             examID,
					TargetType:         enums.ExamAudienceTargetTypeDepartment,
					DepartmentID:       ptr(id),
					IncludeDescendants: in.IncludeDescendants,
				},
			)
			departments[id] = true
		}
	}
	return rows, nil
}

func (*trainingService) ExamAudienceCount(s *Scope, in dto.ExamAudience) (int, error) {
	rows, err := examAudienceRows("", in)
	if err != nil {
		return 0, err
	}
	participants, err := s.examParticipants("", rows)
	return len(participants), err
}

// examParticipants resolves the directory once, retaining every matching invitation.
func (s *Scope) examParticipants(
	examID string,
	audience []*model.ExamAudience,
) ([]*model.ExamParticipant, error) {
	if len(audience) == 0 {
		return nil, nil
	}
	users, err := s.practiceUsers().Order(s.Q.User.ID).Find()
	if err != nil {
		return nil, err
	}
	departments, err := s.Q.Department.Find()
	if err != nil {
		return nil, err
	}
	byDepartment := make(map[uint64]*model.Department, len(departments))
	for _, department := range departments {
		byDepartment[department.ID] = department
	}
	byUser := make(map[string]*model.User, len(users))
	for _, user := range users {
		byUser[user.ID] = user
	}
	direct := map[string]dto.ExamAudienceMatch{}
	departmentRules := map[uint64]*model.ExamAudience{}
	for _, row := range audience {
		if row.UserID != nil {
			user := byUser[*row.UserID]
			if user == nil {
				return nil, invalid("请选择本组织的启用人员")
			}
			direct[user.ID] = dto.ExamAudienceMatch{
				AudienceID: row.ID,
				Type:       row.TargetType,
				TargetID:   user.ID,
				Name:       examUserName(user),
			}
		}
		if row.DepartmentID != nil {
			if byDepartment[*row.DepartmentID] == nil {
				return nil, invalid("请选择本组织的部门")
			}
			departmentRules[*row.DepartmentID] = row
		}
	}
	all := audience[0].TargetType == enums.ExamAudienceTargetTypeAll
	out := make([]*model.ExamParticipant, 0)
	for _, user := range users {
		matches := []dto.ExamAudienceMatch{}
		if all {
			matches = append(
				matches,
				dto.ExamAudienceMatch{
					AudienceID: audience[0].ID,
					Type:       audience[0].TargetType,
					Name:       "本组织全员",
				},
			)
		}
		if match, ok := direct[user.ID]; ok {
			matches = append(matches, match)
		}
		var departmentName *string
		if user.DepartmentID != nil {
			if department := byDepartment[*user.DepartmentID]; department != nil {
				departmentName = &department.Name
			}
			seen := map[uint64]bool{}
			for dept := byDepartment[*user.DepartmentID]; dept != nil && !seen[dept.ID]; dept = byDepartment[dept.ParentID] {
				seen[dept.ID] = true
				if rule := departmentRules[dept.ID]; rule != nil &&
					(dept.ID == *user.DepartmentID || rule.IncludeDescendants) {
					matches = append(
						matches,
						dto.ExamAudienceMatch{
							AudienceID: rule.ID,
							Type:       rule.TargetType,
							TargetID:   dept.ID,
							Name:       dept.Name,
						},
					)
				}
			}
		}
		if len(matches) > 0 {
			out = append(
				out,
				&model.ExamParticipant{
					ExamID:           examID,
					UserID:           user.ID,
					DisplayName:      examUserName(user),
					DepartmentID:     user.DepartmentID,
					DepartmentName:   departmentName,
					MatchedAudiences: examJSON(matches),
				},
			)
		}
	}
	return out, nil
}

func examUserName(user *model.User) string {
	if strings.TrimSpace(user.DisplayName) != "" {
		return user.DisplayName
	}
	return user.Username
}

func (*trainingService) ExamPeople(
	s *Scope,
	page dto.PageQuery,
	keyword string,
) (dto.PageResult[dto.ExamAudiencePerson], error) {
	rows, total, err := s.audiencePeople(page, keyword)
	out := make([]dto.ExamAudiencePerson, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.ExamAudiencePerson{
			PracticeAudiencePerson: dto.PracticeAudiencePerson{
				PracticePerson: dto.PracticePerson{ID: row.ID, Name: examUserName(row)},
				DepartmentID:   row.DepartmentID,
			},
			Username: row.Username,
		})
	}
	return dto.NewPageResult(out, total), err
}
