package training

import (
	"strings"
	"time"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
)

func (*trainingService) ExamRecords(
	s *Scope,
	page dto.PageQuery,
	keyword, status, source string,
) (dto.PageResult[dto.LearnerExamRecord], error) {
	a, e := s.Q.ExamAttempt, s.Q.Exam
	now := time.Now()
	visible := s.learnerExams().Select(e.ID)
	query := a.Join(e, e.ID.EqCol(a.ExamID), e.OrganizationID.EqCol(a.OrganizationID)).
		Where(a.UserID.Eq(s.User), a.Columns(a.ExamID).In(visible))
	switch source {
	case "course":
		query = query.Where(e.CourseID.IsNotNull())
	case "exam":
		query = query.Where(e.CourseID.IsNull())
	case "":
	default:
		return dto.PageResult[dto.LearnerExamRecord]{}, invalid("考试来源无效")
	}
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(repositories.SearchContains(e.Title, keyword))
	}
	active := a.Status.Eq(string(enums.ExamAttemptStatusInProgress))
	switch status {
	case "in_progress":
		query = query.Where(active, a.DeadlineAt.Gt(now))
	case "forced":
		query = query.Where(a.SubmitType.Eq(string(enums.ExamSubmitTypeForced)))
	case "manual":
		query = query.Where(a.SubmitType.Eq(string(enums.ExamSubmitTypeManual)))
	case "timeout":
		query = query.Where(a.SubmitType.Eq(string(enums.ExamSubmitTypeTimeout)))
	}
	total, err := query.Count()
	out := dto.NewPageResult[dto.LearnerExamRecord](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return out, err
	}
	err = query.Select(a.ID, a.ExamID, a.AttemptNo, a.Status, a.StartedAt, a.DeadlineAt, a.SubmittedAt, a.SubmitType, a.IntegrityStatus, a.LeaveCount, a.GradingState, a.Score, a.Passed, e.CourseID, e.Title, e.TotalScore, e.EndAt).
		Order(a.StartedAt.Desc(), a.ID.Desc()).
		Limit(page.PageSize).
		Offset(page.Offset()).
		Scan(&out.Items)
	if err != nil {
		return out, err
	}
	for i := range out.Items {
		r := &out.Items[i]
		if r.Status != enums.ExamAttemptStatusSubmitted {
			r.IntegrityStatus = ""
		}
		r.PendingReview = r.Status == enums.ExamAttemptStatusSubmitted && r.Score == nil &&
			r.GradingState != gradeDone
		r.AwaitingAutoSubmit = r.Status == enums.ExamAttemptStatusInProgress &&
			!r.DeadlineAt.After(now)
		if r.CourseID == nil && (r.EndAt == nil || r.EndAt.After(now)) {
			r.Score, r.Passed = nil, nil
			r.GradingState = ""
		}
	}
	return out, nil
}
