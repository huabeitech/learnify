package training

import (
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gen"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
)

func examAttemptSummary(row *model.ExamAttempt) dto.ExamAttemptSummary {
	return dto.ExamAttemptSummary{
		GradingState: row.GradingState, ID: row.ID, AttemptNo: row.AttemptNo, Status: row.Status,
		StartedAt: row.StartedAt, DeadlineAt: row.DeadlineAt, SubmittedAt: row.SubmittedAt,
		SubmitType: row.SubmitType, Score: row.Score, Passed: row.Passed,
		PendingReview: row.Status == enums.ExamAttemptStatusSubmitted && row.Score == nil &&
			row.GradingState != gradeDone,
	}
}

func (s *Service) ExamRoster(
	id string,
	page dto.PageQuery,
	keyword, status string,
) (dto.ExamRoster, error) {
	e, p, a := s.Q.Exam, s.Q.ExamParticipant, s.Q.ExamAttempt
	exam, err := e.Where(e.ID.Eq(id), e.PublishedAt.IsNotNull()).First()
	if err != nil {
		return dto.ExamRoster{}, err
	}
	counts, err := s.examCounts([]string{id})
	if err != nil {
		return dto.ExamRoster{}, err
	}
	out := dto.ExamRoster{
		ExamCounts: *counts[id],
		Title:      exam.Title,
		Phase:      examPhase(exam, time.Now()),
		TotalScore: exam.TotalScore,
		PageResult: dto.NewPageResult[dto.ExamMember](nil, 0),
	}
	query := p.Where(p.ExamID.Eq(id))
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		u := s.Q.User
		account := u.Where(u.OrganizationID.Eq(exam.OrganizationID), u.ID.EqCol(p.UserID),
			repositories.SearchContains(u.Username, keyword))
		query = query.Where(
			p.Where(repositories.SearchContains(p.DisplayName, keyword)).Or(gen.Exists(account)),
		)
	}
	attempts := a.Where(
		a.ExamID.Eq(id),
		a.OrganizationID.Eq(exam.OrganizationID),
		a.UserID.EqCol(p.UserID),
	)
	active := a.Where(
		a.ExamID.Eq(id),
		a.OrganizationID.Eq(exam.OrganizationID),
		a.UserID.EqCol(p.UserID),
		a.Status.Eq(string(enums.ExamAttemptStatusInProgress)),
	)
	switch status {
	case "not_started":
		query = query.Not(gen.Exists(attempts))
	case "in_progress":
		query = query.Where(gen.Exists(active))
	case "submitted":
		query = query.Where(gen.Exists(attempts)).Not(gen.Exists(active))
	case "":
	default:
		return out, invalid("参考状态无效")
	}
	out.Total, err = query.Count()
	if err != nil || out.Total == 0 || int64(page.Offset()) >= out.Total {
		return out, err
	}
	members, err := query.Order(p.DisplayName, p.ID).
		Limit(page.PageSize).
		Offset(page.Offset()).
		Find()
	if err != nil {
		return out, err
	}
	userIDs := make([]string, 0, len(members))
	for _, member := range members {
		userIDs = append(userIDs, member.UserID)
	}
	rows, err := a.Where(a.ExamID.Eq(id), a.UserID.In(userIDs...)).Order(a.AttemptNo.Desc()).Find()
	if err != nil {
		return out, err
	}
	byUser := map[string][]*model.ExamAttempt{}
	for _, row := range rows {
		byUser[row.UserID] = append(byUser[row.UserID], row)
	}
	for _, member := range members {
		item := dto.ExamMember{UserID: member.UserID, Name: member.DisplayName,
			DepartmentName: member.DepartmentName, Status: "not_started", Attempts: []dto.ExamAttemptSummary{}}
		for _, row := range byUser[member.UserID] {
			if len(item.Attempts) == 0 {
				item.Status = string(row.Status)
			}
			item.Attempts = append(item.Attempts, examAttemptSummary(row))
			if row.Score != nil && (item.HighestScore == nil || *row.Score > *item.HighestScore) {
				item.HighestScore, item.Passed = row.Score, row.Passed
			}
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}

func (s *Service) ExamAttemptDetail(id, attemptID string) (dto.ExamAttemptDetail, error) {
	e, a, p, m := s.Q.Exam, s.Q.ExamAttempt, s.Q.ExamPaper, s.Q.ExamParticipant
	exam, err := e.Where(e.ID.Eq(id), e.PublishedAt.IsNotNull()).First()
	if err != nil {
		return dto.ExamAttemptDetail{}, err
	}
	if err = s.checkExamRecusal(exam); err != nil {
		return dto.ExamAttemptDetail{}, err
	}
	attempt, err := a.Where(a.ID.Eq(attemptID), a.ExamID.Eq(id)).First()
	if err != nil {
		return dto.ExamAttemptDetail{}, err
	}
	paper, err := p.Where(p.ID.Eq(attempt.ExamPaperID), p.ExamID.Eq(id), p.UserID.Eq(attempt.UserID)).
		First()
	if err != nil {
		return dto.ExamAttemptDetail{}, err
	}
	member, err := m.Where(m.ExamID.Eq(id), m.UserID.Eq(attempt.UserID)).First()
	if err != nil {
		return dto.ExamAttemptDetail{}, err
	}
	r := s.Q.ExamRule
	rule, err := r.Where(r.ExamID.Eq(id)).First()
	if err != nil {
		return dto.ExamAttemptDetail{}, err
	}
	out := dto.ExamAttemptDetail{
		ExamAttemptSummary: examAttemptSummary(attempt),
		Title:              exam.Title, Name: member.DisplayName, TotalScore: paper.TotalScore,
		ReviewRevision: attempt.ReviewRevision, ReviewedBy: attempt.ReviewedBy, ReviewedAt: attempt.ReviewedAt,
		Rule: dto.ExamRuleInput{
			AIGrading: exam.AIGrading,
			RuleType:  rule.RuleType,
		}, Items: []dto.ExamAttemptItem{},
	}
	if err := json.Unmarshal([]byte(rule.Config), &out.Rule.Config); err != nil {
		return out, err
	}
	q := s.Q.ExamPaperItem
	items, err := q.Where(q.ExamPaperID.Eq(paper.ID), q.ExamRuleID.Eq(rule.ID)).
		Order(q.Position).
		Find()
	if err != nil || len(items) == 0 {
		return out, err
	}
	ids := make([]uint64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.SourceQuestionID)
	}
	f := s.Q.ExamSourceQuestion
	sources, err := f.Where(f.ExamID.Eq(id), f.ID.In(ids...)).Find()
	if err != nil {
		return out, err
	}
	byID := map[uint64]*model.ExamSourceQuestion{}
	for _, source := range sources {
		byID[source.ID] = source
	}
	for _, item := range items {
		result := dto.ExamAttemptItem{ID: item.ID, Position: item.Position, Points: item.Points,
			Answer: item.Answer, ReviewComment: item.ReviewComment, Correct: item.Correct, GradeSource: item.GradeSource, ReviewReason: item.ReviewReason,
			AwardedPoints: item.AwardedPoints, RuleGroupID: item.RuleGroupID}
		if source := byID[item.SourceQuestionID]; source != nil {
			result.QuestionID, result.PaperItemPosition = source.QuestionID, source.PaperItemPosition
		}
		if err := json.Unmarshal([]byte(item.QuestionContent), &result.Content); err != nil {
			return out, err
		}
		out.Items = append(out.Items, result)
	}
	return out, nil
}

func (s *Service) ManagedExamRecords(
	page dto.PageQuery,
	f dto.ExamRecordFilter,
) (dto.PageResult[dto.ManagedExamRecord], error) {
	a, e, p, u := s.Q.ExamAttempt, s.Q.Exam, s.Q.ExamParticipant, s.Q.User
	query := a.Join(e, e.ID.EqCol(a.ExamID), e.OrganizationID.EqCol(a.OrganizationID)).
		Join(p, p.ExamID.EqCol(a.ExamID), p.OrganizationID.EqCol(a.OrganizationID), p.UserID.EqCol(a.UserID)).
		Where(e.PublishedAt.IsNotNull())
	switch f.Source {
	case "course":
		query = query.Where(e.CourseID.IsNotNull())
	case "exam":
		query = query.Where(e.CourseID.IsNull())
	case "":
	default:
		return dto.PageResult[dto.ManagedExamRecord]{}, invalid("考试来源无效")
	}
	if kw := strings.TrimSpace(f.Learner); kw != "" {
		account := u.Where(
			u.ID.EqCol(a.UserID),
			u.OrganizationID.EqCol(a.OrganizationID),
			repositories.SearchContains(u.Username, kw),
		)
		query = query.Where(
			a.Where(repositories.SearchContains(p.DisplayName, kw)).Or(gen.Exists(account)),
		)
	}
	if kw := strings.TrimSpace(f.Title); kw != "" {
		query = query.Where(repositories.SearchContains(e.Title, kw))
	}
	if f.Status != "" {
		query = query.Where(a.Status.Eq(string(f.Status)))
	}
	if f.SubmitType != "" {
		query = query.Where(a.SubmitType.Eq(f.SubmitType))
	}
	if f.IntegrityStatus != "" || f.TraceCode != "" {
		query = query.Where(a.Status.Eq("submitted"))
		if f.TraceCode != "" {
			query = query.Where(a.TraceCode.Eq(strings.ToLower(strings.TrimSpace(f.TraceCode))))
		}
		if f.IntegrityStatus != "" {
			query = query.Where(a.IntegrityStatus.Eq(f.IntegrityStatus))
		}
	}
	if f.PendingReview != nil {
		pending := a.Where(
			a.Status.Eq(string(enums.ExamAttemptStatusSubmitted)),
			a.Score.IsNull(),
			a.GradingState.NotIn(gradeRunning, gradeDone),
		)
		if *f.PendingReview {
			query = query.Where(pending)
		} else {
			query = query.Not(pending)
		}
	}
	if f.Passed != nil {
		query = query.Where(a.Passed.Is(*f.Passed))
	}
	if !f.From.IsZero() {
		query = query.Where(a.StartedAt.Gte(f.From))
	}
	if !f.Until.IsZero() {
		query = query.Where(a.StartedAt.Lt(f.Until))
	}
	total, err := query.Count()
	out := dto.NewPageResult[dto.ManagedExamRecord](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return out, err
	}
	err = query.Select(a.ID, a.ExamID, a.AttemptNo, a.Status, a.StartedAt, a.DeadlineAt, a.SubmittedAt, a.SubmitType, a.TraceCode, a.LeaveCount, a.LeaveMillis, a.IntegrityStatus, e.Integrity, a.GradingState, a.Score, a.Passed, e.CourseID, e.Title, p.DisplayName.As("name"), p.DepartmentName).
		Order(a.StartedAt.Desc(), a.ID.Desc()).
		Offset(page.Offset()).
		Limit(page.PageSize).
		Scan(&out.Items)
	for i := range out.Items {
		row := &out.Items[i]
		if !f.ShowIntegrity || row.Status != enums.ExamAttemptStatusSubmitted {
			row.TraceCode = nil
			row.LeaveCount = 0
			row.LeaveMillis = 0
			row.IntegrityStatus = ""
		} else if row.Integrity != nil {
			var policy dto.ExamIntegrity
			if err := json.Unmarshal([]byte(*row.Integrity), &policy); err != nil {
				return out, err
			}
			row.Switching = policy.Switching != nil
		}
		row.PendingReview = row.Status == enums.ExamAttemptStatusSubmitted && row.Score == nil &&
			row.GradingState != gradeDone
	}
	return out, err
}
