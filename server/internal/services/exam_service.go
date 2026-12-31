package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	questionenum "learnify/shared/question/enums"
	"strings"
	"time"
	"unicode/utf8"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"

	"gorm.io/gorm"
)

var ExamService = &examService{}

type examService struct{}

func examPhase(exam *model.Exam, now time.Time) dto.ExamPhase {
	switch {
	case exam.PublishedAt == nil:
		return dto.ExamDraft
	case exam.EndAt != nil && !now.Before(*exam.EndAt):
		return dto.ExamClosed
	case exam.StartAt != nil && now.Before(*exam.StartAt):
		return dto.ExamScheduled
	default:
		return dto.ExamOpen
	}
}

func examSummary(exam *model.Exam, now time.Time) dto.ExamSummary {
	return dto.ExamSummary{ID: exam.ID, Title: exam.Title, StartAt: exam.StartAt, EndAt: exam.EndAt,
		PublishedAt: exam.PublishedAt, UpdatedAt: exam.UpdatedAt, Phase: examPhase(exam, now),
		Enabled: exam.Enabled != nil && *exam.Enabled}
}

func (*examService) List(
	s *Scope,
	page dto.PageQuery,
	keyword string,
	phase dto.ExamPhase,
	enabled *bool,
	publishedOnly bool,
) (dto.PageResult[dto.ExamSummary], error) {
	now := time.Now()
	e := s.Q.Exam
	query := e.Where(e.CourseID.IsNull())
	if publishedOnly {
		query = query.Where(e.PublishedAt.IsNotNull())
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(repositories.SearchContains(e.Title, keyword))
	}
	if enabled != nil {
		query = query.Where(e.Enabled.Eq(*enabled))
	}
	switch phase {
	case dto.ExamDraft:
		query = query.Where(e.PublishedAt.IsNull())
	case dto.ExamScheduled:
		query = query.Where(e.PublishedAt.IsNotNull(), e.StartAt.Gt(now))
	case dto.ExamOpen:
		query = query.Where(e.PublishedAt.IsNotNull(), e.StartAt.Lte(now), e.EndAt.Gt(now))
	case dto.ExamClosing:
		query = query.Where(e.Enabled.Eq(true), e.PublishedAt.IsNotNull(), e.StartAt.Lte(now), e.EndAt.Gt(now), e.EndAt.Lte(now.Add(closingWindow))).
			Order(e.EndAt.Asc())
	case dto.ExamClosed:
		query = query.Where(e.PublishedAt.IsNotNull(), e.EndAt.Lte(now))
	}
	total, err := query.Count()
	if err != nil || total == 0 || int64(page.Offset()) >= total {
		return dto.NewPageResult[dto.ExamSummary](nil, total), err
	}
	rows, err := query.Order(e.CreatedAt.Desc(), e.ID.Desc()).
		Limit(page.PageSize).
		Offset(page.Offset()).
		Find()
	if err != nil {
		return dto.PageResult[dto.ExamSummary]{}, err
	}
	ids, published := make([]string, 0, len(rows)), make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
		if row.PublishedAt != nil {
			published = append(published, row.ID)
		}
	}
	r := s.Q.ExamRule
	rules, err := r.Where(r.ExamID.In(ids...)).Select(r.ExamID, r.RuleType).Find()
	if err != nil {
		return dto.PageResult[dto.ExamSummary]{}, err
	}
	ruleTypes := map[string]*enums.ExamRuleType{}
	for _, rule := range rules {
		ruleTypes[rule.ExamID] = rule.RuleType
	}
	counts, err := ExamService.examCounts(s, published)
	if err != nil {
		return dto.PageResult[dto.ExamSummary]{}, err
	}
	items := make([]dto.ExamSummary, 0, len(rows))
	for _, row := range rows {
		item := examSummary(row, now)
		item.RuleType, item.Counts = ruleTypes[row.ID], counts[row.ID]
		items = append(items, item)
	}
	return dto.NewPageResult(items, total), nil
}

func (*examService) examCounts(s *Scope, ids []string) (map[string]*dto.ExamCounts, error) {
	counts := make(map[string]*dto.ExamCounts, len(ids))
	if len(ids) == 0 {
		return counts, nil
	}
	for _, id := range ids {
		counts[id] = &dto.ExamCounts{}
	}
	type countRow struct {
		ExamID string
		Count  int64
	}
	var groups []countRow
	p := s.Q.ExamParticipant
	if err := p.Where(p.ExamID.In(ids...)).Select(p.ExamID, p.ID.Count().As("count")).Group(p.ExamID).Scan(&groups); err != nil {
		return nil, err
	}
	for _, group := range groups {
		counts[group.ExamID].Participants = group.Count
	}
	a := s.Q.ExamAttempt
	query := a.Where(a.ExamID.In(ids...)).
		Select(a.ExamID, a.UserID.Distinct().Count().As("count")).
		Group(a.ExamID)
	groups = nil
	if err := query.Scan(&groups); err != nil {
		return nil, err
	}
	for _, group := range groups {
		counts[group.ExamID].Started = group.Count
	}
	groups = nil
	if err := query.Where(a.Status.Eq(string(enums.ExamAttemptStatusSubmitted))).Scan(&groups); err != nil {
		return nil, err
	}
	for _, group := range groups {
		counts[group.ExamID].Submitted = group.Count
	}
	return counts, nil
}

func (*examService) Get(s *Scope, id string) (dto.ExamDetail, error) {
	e, a, r := s.Q.Exam, s.Q.ExamAudience, s.Q.ExamRule
	exam, err := e.Where(e.ID.Eq(id), e.CourseID.IsNull()).First()
	if err != nil {
		return dto.ExamDetail{}, err
	}
	rule, err := r.Where(r.ExamID.Eq(id)).First()
	if err != nil {
		return dto.ExamDetail{}, err
	}
	audience, err := a.Where(a.ExamID.Eq(id)).Order(a.ID).Find()
	if err != nil {
		return dto.ExamDetail{}, err
	}
	out := dto.ExamDetail{ExamSummary: examSummary(exam, time.Now()), Description: exam.Description,
		DurationSeconds: exam.DurationSeconds, MaxAttempts: exam.MaxAttempts, PassScore: exam.PassScore,
		TotalScore: exam.TotalScore, Audience: examAudienceInput(audience), Rule: dto.ExamRuleInput{AIGrading: exam.AIGrading, RuleType: rule.RuleType}}
	out.Integrity, err = examIntegrity(exam)
	if err != nil {
		return dto.ExamDetail{}, err
	}
	out.RuleType = rule.RuleType
	if err := json.Unmarshal([]byte(rule.Config), &out.Rule.Config); err != nil {
		return dto.ExamDetail{}, err
	}
	if exam.PublishedAt != nil {
		counts, err := ExamService.examCounts(s, []string{id})
		if err != nil {
			return dto.ExamDetail{}, err
		}
		out.Counts = counts[id]
	}
	return out, nil
}

func (*examService) Save(s *Scope, id string, in dto.ExamInput) (string, error) {
	in.Title = strings.TrimSpace(in.Title)
	if utf8.RuneCountInString(in.Title) > 200 || utf8.RuneCountInString(in.Description) > 5000 {
		return "", invalid("考试名称或说明超出长度限制")
	}
	if in.MaxAttempts == 0 {
		in.MaxAttempts = 1
	}
	if in.MaxAttempts < 1 || in.MaxAttempts > 2147483647 ||
		(in.DurationSeconds != nil && (*in.DurationSeconds < 1 || *in.DurationSeconds > 2147483647)) ||
		(in.PassScore != nil && (*in.PassScore < 1 || *in.PassScore > examQuestionLimit*int(questionenum.QuestionPointsMax))) {
		return "", invalid("考试时限、次数或及格分超出范围")
	}
	if err := validateIntegrity(in.Integrity, in.Rule.RuleType); err != nil {
		return "", err
	}
	config, err := examDraftRule(in.Rule)
	if err != nil {
		return "", err
	}
	in.Rule.Config = config
	run := func(db *gorm.DB) error {
		tx := NewScope(db, s.User)
		e, r, a := tx.Q.Exam, tx.Q.ExamRule, tx.Q.ExamAudience
		exam := &model.Exam{UpdatedBy: s.User, CreatedBy: s.User}
		if id != "" {
			current, err := e.Clauses(lock).Where(e.ID.Eq(id), e.CourseID.IsNull()).First()
			if err != nil {
				return err
			}
			if current.PublishedAt != nil {
				return conflict("考试已发布，配置已锁定")
			}
			if in.UpdatedAt == nil || !current.UpdatedAt.Equal(*in.UpdatedAt) {
				return conflict("考试草稿已更新，请刷新后重试")
			}
			exam = current
		}
		now := time.Now()
		if in.Publish {
			if in.Title == "" || in.StartAt == nil || in.EndAt == nil ||
				in.DurationSeconds == nil ||
				(in.PassScore == nil && !in.Rule.AIGrading) {
				return invalid("请填写考试名称、开放时段、单次时限与及格分")
			}
			if !in.EndAt.After(*in.StartAt) || !in.EndAt.After(now) {
				return invalid("截止时间须晚于开放时间和当前时间")
			}
			if exam.Enabled != nil && !*exam.Enabled {
				return conflict("请先启用考试再发布")
			}
		}
		exam.AIGrading = in.Rule.AIGrading
		exam.Integrity = ptr(examJSON(in.Integrity))
		exam.Title, exam.Description = in.Title, in.Description
		exam.StartAt, exam.EndAt, exam.DurationSeconds = in.StartAt, in.EndAt, in.DurationSeconds
		exam.MaxAttempts, exam.PassScore, exam.UpdatedBy = in.MaxAttempts, in.PassScore, s.User
		newExam := id == ""
		if newExam {
			if err := e.Create(exam); err != nil {
				return err
			}
			id = exam.ID
		}
		audience, err := examAudienceRows(id, in.Audience)
		if err != nil {
			return err
		}
		if !newExam {
			if _, err := a.Where(a.ExamID.Eq(id)).Delete(); err != nil {
				return err
			}
		}
		// Validate selected references before inserting. After insert publication
		// resolves the same snapshot again so matched scopes include their IDs.
		participants, err := ExamService.examParticipants(tx, id, audience)
		if err != nil {
			return err
		}
		if len(audience) > 0 {
			if err := a.CreateInBatches(audience, 100); err != nil {
				return err
			}
		}
		if in.Publish {
			if len(participants) == 0 {
				return invalid("发布前请至少选择一名可参与的学员")
			}
			participants, err = ExamService.examParticipants(tx, id, audience)
			if err != nil {
				return err
			}
			check, sources, err := ExamService.buildExamSources(tx, id, in.Rule)
			if err != nil {
				return err
			}
			if check.Matched < check.QuestionCount {
				return invalid(
					fmt.Sprintf("整份试卷还缺 %d 道不同题目，请修改抽题规则", check.QuestionCount-check.Matched),
				)
			}
			if exam.AIGrading && check.TotalScore == 0 {
				exam.PassScore = nil
			} else if in.PassScore == nil {
				return invalid("请填写及格分")
			} else if *in.PassScore > check.TotalScore {
				return invalid("及格分不能超过满分")
			}
			config = check.Config
			exam.TotalScore, exam.PublishedAt, exam.PublishedBy = ptr(
				check.TotalScore,
			), &now, ptr(
				s.User,
			)
			if err := tx.Q.ExamParticipant.CreateInBatches(participants, 100); err != nil {
				return err
			}
			if err := tx.Q.ExamSourceQuestion.CreateInBatches(sources, 100); err != nil {
				return err
			}
		} else if err := ExamService.validateExamDraftReferences(tx, in.Rule); err != nil {
			return err
		}
		rule := &model.ExamRule{ExamID: id, RuleType: in.Rule.RuleType, Config: examJSON(config)}
		if newExam {
			if err := r.Create(rule); err != nil {
				return err
			}
		} else {
			// Selecting fields includes a cleared rule type in the update.
			if _, err := r.Where(r.ExamID.Eq(id)).Select(r.RuleType, r.Config).Updates(rule); err != nil {
				return err
			}
		}
		if !newExam || in.Publish {
			_, err = e.Where(e.ID.Eq(id)).Select(e.Title, e.Description, e.StartAt, e.EndAt,
				e.DurationSeconds, e.MaxAttempts, e.PassScore, e.TotalScore, e.UpdatedBy,
				e.PublishedAt, e.PublishedBy, e.AIGrading, e.Integrity).Updates(exam)
			if err != nil {
				return err
			}
		}
		return nil
	}
	if in.Publish {
		err = s.DB.Transaction(run, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	} else {
		err = s.DB.Transaction(run)
	}
	return id, err
}

func (*examService) validateExamDraftReferences(s *Scope, rule dto.ExamRuleInput) error {
	if rule.Config.PaperID != 0 {
		paper, err := ExamService.examPaperVersion(s, rule.Config.PaperID)
		if err != nil {
			return err
		}
		if id := rule.Config.PaperVersionID; id != 0 && paper.ID != id {
			return conflict("试卷版本已更新，请重新选择")
		}
	}
	ids := map[uint64]bool{}
	for _, group := range rule.Config.Groups {
		if group.KnowledgePointID != 0 {
			ids[group.KnowledgePointID] = true
		}
	}
	if len(ids) == 0 {
		return nil
	}
	idsToCheck := make([]uint64, 0, len(ids))
	for id := range ids {
		idsToCheck = append(idsToCheck, id)
	}
	p := s.Q.KnowledgePoint
	count, err := p.Where(p.ID.In(idsToCheck...)).Count()
	if err == nil && count != int64(len(ids)) {
		return invalid("选择的知识点不存在")
	}
	return err
}

func (*examService) SetEnabled(s *Scope, id string, enabled bool) error {
	return s.Tx(func(tx *Scope) error {
		e := tx.Q.Exam
		exam, err := e.Clauses(lock).Where(e.ID.Eq(id), e.CourseID.IsNull()).First()
		if err != nil {
			return err
		}
		if examPhase(exam, time.Now()) != dto.ExamScheduled {
			return conflict("仅待开放考试可以切换启用状态")
		}
		_, err = e.Where(e.ID.Eq(id)).
			UpdateSimple(e.Enabled.Value(enabled), e.UpdatedBy.Value(s.User))
		return err
	})
}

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

func (*examService) AudienceCount(s *Scope, in dto.ExamAudience) (int, error) {
	rows, err := examAudienceRows("", in)
	if err != nil {
		return 0, err
	}
	participants, err := ExamService.examParticipants(s, "", rows)
	return len(participants), err
}

// examParticipants resolves the directory once, retaining every matching invitation.
func (*examService) examParticipants(
	s *Scope,
	examID string,
	audience []*model.ExamAudience,
) ([]*model.ExamParticipant, error) {
	if len(audience) == 0 {
		return nil, nil
	}
	users, err := PracticeService.practiceUsers(s).Order(s.Q.User.ID).Find()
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
	return user.UsernameText()
}

func (*examService) People(
	s *Scope,
	page dto.PageQuery,
	keyword string,
) (dto.PageResult[dto.ExamAudiencePerson], error) {
	rows, total, err := PracticeService.audiencePeople(s, page, keyword)
	out := make([]dto.ExamAudiencePerson, 0, len(rows))
	for _, row := range rows {
		out = append(out, dto.ExamAudiencePerson{
			PracticeAudiencePerson: dto.PracticeAudiencePerson{
				PracticePerson: dto.PracticePerson{ID: row.ID, Name: examUserName(row)},
				DepartmentID:   row.DepartmentID,
			},
			Username: row.UsernameText(),
		})
	}
	return dto.NewPageResult(out, total), err
}
