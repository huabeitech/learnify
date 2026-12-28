package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	qkind "learnify/shared/question/enums"

	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ExamAttemptService = &examAttemptService{}

type examAttemptService struct{}

func learnerExamSummary(exam *model.Exam, now time.Time) dto.LearnerExam {
	return dto.LearnerExam{
		CourseID: exam.CourseID, ID: exam.ID, Title: exam.Title, Description: exam.Description, Phase: examPhase(exam, now),
		StartAt: exam.StartAt, EndAt: exam.EndAt, DurationSeconds: exam.DurationSeconds,
		TotalScore: exam.TotalScore, PassScore: exam.PassScore, MaxAttempts: exam.MaxAttempts,
	}
}

func (*examAttemptService) learnerExams(s *Scope) repositories.IExamDo {
	e, p := s.Q.Exam, s.Q.ExamParticipant
	member := p.Where(
		p.OrganizationID.EqCol(e.OrganizationID),
		p.ExamID.EqCol(e.ID),
		p.UserID.Eq(s.User),
	)
	return e.Where(e.PublishedAt.IsNotNull(), e.Enabled.Is(true), gen.Exists(member))
}

func (*examAttemptService) List(
	s *Scope,
	page dto.PageQuery,
	group dto.LearnerTaskGroup,
) (dto.PageResult[dto.LearnerExam], error) {
	e := s.Q.Exam
	now := time.Now()
	query := ExamAttemptService.learnerExams(s).Where(e.CourseID.IsNull())
	open := e.Where(e.Where(e.StartAt.IsNull()).Or(e.StartAt.Lte(now)),
		e.Where(e.EndAt.IsNull()).Or(e.EndAt.Gt(now)))
	switch group {
	case dto.LearnerTaskActive:
		query = query.Where(open).Order(e.EndAt.Asc())
	case dto.LearnerTaskOther:
		query = query.Not(open)
	}
	total, err := query.Count()
	out := dto.NewPageResult[dto.LearnerExam](nil, total)
	if err != nil || int64(page.Offset()) >= total {
		return out, err
	}
	rows, err := query.Order(e.StartAt.Desc(), e.ID.Desc()).
		Limit(page.PageSize).Offset(page.Offset()).Find()
	if err != nil {
		return out, err
	}
	for _, row := range rows {
		out.Items = append(out.Items, learnerExamSummary(row, now))
	}
	return out, nil
}

func (*examAttemptService) Detail(s *Scope, id string) (dto.LearnerExamDetail, error) {
	var out dto.LearnerExamDetail
	err := s.Tx(func(tx *Scope) error {
		e, a := tx.Q.Exam, tx.Q.ExamAttempt
		exam, err := ExamAttemptService.learnerExams(tx).Where(e.ID.Eq(id)).First()
		if err != nil {
			return err
		}
		rows, err := a.Where(a.ExamID.Eq(id), a.UserID.Eq(tx.User)).Order(a.AttemptNo.Desc()).Find()
		if err != nil {
			return err
		}
		// Lock the attempt while reading its answers so a simultaneous save or
		// submission cannot produce a mixed snapshot.
		if len(rows) > 0 && rows[0].Status == enums.ExamAttemptStatusInProgress {
			rows[0], err = ExamAttemptService.lockLearnerAttempt(tx, id, rows[0].ID)
			if err != nil {
				return err
			}
		}
		now := time.Now()
		out = dto.LearnerExamDetail{
			LearnerExam: learnerExamSummary(exam, now), Attempts: []dto.ExamAttemptSummary{},
		}
		out.Integrity, err = examIntegrity(exam)
		if err != nil {
			return err
		}
		next := 1
		if len(rows) > 0 {
			next = rows[0].AttemptNo + 1
			if err := ExamAttemptService.settleExpiredExam(tx, exam, rows[0], now); err != nil {
				return err
			}
			if rows[0].Status == enums.ExamAttemptStatusInProgress {
				out.Active, err = ExamAttemptService.visibleExamPaper(
					tx,
					rows[0],
					out.Integrity,
					now,
				)
				if err != nil {
					return err
				}
			}
		}
		saved, err := ExamAttemptService.forcedAnswerCounts(tx, rows)
		if err != nil {
			return err
		}
		for _, row := range rows {
			summary := examAttemptSummary(row)
			summary.LeaveCount = row.LeaveCount
			summary.SavedCount = saved[row.ExamPaperID]
			if exam.AIGrading && row.GradingState == gradeRunning {
				i := tx.Q.ExamPaperItem
				q := i.Where(i.ExamPaperID.Eq(row.ExamPaperID))
				summary.GradingTotal, err = q.Count()
				if err != nil {
					return err
				}
				summary.Graded, err = q.Where(i.GradeSource.Neq("")).Count()
				if err != nil {
					return err
				}
			}
			if row.Status == enums.ExamAttemptStatusSubmitted {
				summary.IntegrityStatus = row.IntegrityStatus
			}
			if exam.CourseID == nil && out.Phase != dto.ExamClosed {
				summary.Score, summary.Passed = nil, nil
				summary.GradingState = ""
			}
			out.Attempts = append(out.Attempts, summary)
		}
		if exam.CourseID == nil && out.Active == nil && out.Phase == dto.ExamOpen &&
			next <= exam.MaxAttempts {
			out.NextAttempt = next
		}
		return nil
	})
	return out, err
}

func (*examAttemptService) Start(s *Scope, id string, number int) error {
	if number < 1 {
		return invalid("考试次数序号无效")
	}
	return s.Tx(func(tx *Scope) error {
		e, p, a := tx.Q.Exam, tx.Q.ExamParticipant, tx.Q.ExamAttempt
		exam, err := e.Where(e.Enabled.Is(true), e.PublishedAt.IsNotNull()).
			Clauses(clause.Locking{Strength: "SHARE"}).
			Where(e.ID.Eq(id)).
			First()
		if err != nil {
			return err
		}
		if exam.CourseID != nil {
			if err := CourseService.admitFinal(tx, exam); err != nil {
				return err
			}
		}
		if _, err := p.Clauses(lock).Where(p.ExamID.Eq(id), p.UserID.Eq(tx.User)).First(); err != nil {
			return err
		}
		latest, err := a.Clauses(lock).Where(a.ExamID.Eq(id), a.UserID.Eq(tx.User)).
			Order(a.AttemptNo.Desc()).First()
		if err != nil && !missing(err) {
			return err
		}
		now := time.Now()
		next := 1
		if err == nil {
			if err := ExamAttemptService.settleExpiredExam(tx, exam, latest, now); err != nil {
				return err
			}
			// An old start request is a retry, even after the attempt ended.
			if number <= latest.AttemptNo {
				return nil
			}
			if latest.Status == enums.ExamAttemptStatusInProgress {
				return conflict("已有进行中的考试，请继续作答")
			}
			if exam.CourseID != nil {
				n, err := a.Where(a.ExamID.Eq(id), a.UserID.Eq(tx.User), a.Where(a.Passed.IsNull()).Or(a.Passed.Is(true))).
					Count()
				if err != nil {
					return err
				}
				if n > 0 {
					return conflict("当前考核已通过或正在阅卷")
				}
			}
			next = latest.AttemptNo + 1
		}
		if number != next || (exam.MaxAttempts > 0 && number > exam.MaxAttempts) {
			return conflict("当前考试次数不可用，请刷新后重试")
		}
		if examPhase(exam, now) != dto.ExamOpen || (exam.CourseID == nil && exam.EndAt == nil) ||
			exam.DurationSeconds == nil || exam.TotalScore == nil || (exam.PassScore == nil && (!exam.AIGrading || *exam.TotalScore != 0)) {
			return conflict("考试当前无法开考")
		}
		return ExamAttemptService.createLearnerExamPaper(tx, exam, number)
	})
}

func (*examAttemptService) lockLearnerAttempt(
	s *Scope,
	examID, attemptID string,
) (*model.ExamAttempt, error) {
	a := s.Q.ExamAttempt
	return a.Clauses(lock).
		Where(a.ID.Eq(attemptID), a.ExamID.Eq(examID), a.UserID.Eq(s.User)).
		First()
}

func (*examAttemptService) visibleExamPaper(
	s *Scope,
	a *model.ExamAttempt,
	policy *dto.ExamIntegrity,
	now time.Time,
) (*dto.LearnerExamPaper, error) {
	if policy != nil && (s.ExamWindow == "" || a.WindowKey != s.ExamWindow) {
		return &dto.LearnerExamPaper{
			ID:         a.ID,
			AttemptNo:  a.AttemptNo,
			DeadlineAt: a.DeadlineAt,
			ServerNow:  now,
		}, nil
	}
	paper, err := ExamAttemptService.learnerExamPaper(s, a)
	if err != nil || policy == nil || !policy.Watermark {
		return paper, err
	}
	p := s.Q.ExamParticipant
	member, err := p.Where(p.ExamID.Eq(a.ExamID), p.UserID.Eq(s.User)).First()
	if err != nil {
		return nil, err
	}
	paper.Watermark = examWatermark(member.DisplayName, text(a.TraceCode))
	return paper, nil
}

func (*examAttemptService) forcedAnswerCounts(
	s *Scope,
	rows []*model.ExamAttempt,
) (map[string]int64, error) {
	var ids []string
	for _, row := range rows {
		if row.SubmitType != nil && *row.SubmitType == enums.ExamSubmitTypeForced {
			ids = append(ids, row.ExamPaperID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	var counts []struct {
		ExamPaperID string
		Total       int64
	}
	i := s.Q.ExamPaperItem
	err := i.Where(i.ExamPaperID.In(ids...), i.Answer.IsNotNull()).
		Select(i.ExamPaperID, i.ID.Count().As("total")).
		Group(i.ExamPaperID).
		Scan(&counts)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(counts))
	for _, item := range counts {
		out[item.ExamPaperID] = item.Total
	}
	return out, nil
}

func (*examAttemptService) learnerExamPaper(
	s *Scope,
	attempt *model.ExamAttempt,
) (*dto.LearnerExamPaper, error) {
	q := s.Q.ExamPaperItem
	items, err := q.Where(q.ExamPaperID.Eq(attempt.ExamPaperID)).Order(q.Position).Find()
	if err != nil {
		return nil, err
	}
	out := &dto.LearnerExamPaper{ID: attempt.ID, AttemptNo: attempt.AttemptNo,
		CurrentPaperItemID: attempt.CurrentPaperItemID,
		DeadlineAt:         attempt.DeadlineAt, ServerNow: time.Now(), Items: make([]dto.LearnerExamItem, 0, len(items))}
	for _, item := range items {
		var question dto.ExamQuestionContent
		if err := json.Unmarshal([]byte(item.QuestionContent), &question); err != nil {
			return nil, err
		}
		answer := dto.LearnerExamItem{
			ID:       item.ID,
			BlankIDs: question.BlankIDs,
			Kind:     question.Kind,
			Stem:     question.Stem,
			Points:   item.Points,
			Options:  make([]dto.LearnerExamChoice, 0, len(question.Options)),
		}
		for _, option := range question.Options {
			answer.Options = append(
				answer.Options,
				dto.LearnerExamChoice{ID: option.ID, Content: option.Content},
			)
		}
		answer.Answer = item.Answer
		answer.Revision = item.AnswerRevision
		out.Items = append(out.Items, answer)
	}
	return out, nil
}

var errExamPaper = errors.New("invalid frozen exam paper")

// Read only the learner's own finalized attempt after the entire exam closes.
func (*examAttemptService) Results(
	s *Scope,
	examID, attemptID string,
) (dto.LearnerExamResults, error) {
	results := dto.LearnerExamResults{
		Blanks: []dto.LearnerBlankResult{},
		Essays: []dto.LearnerEssayResult{},
	}
	rows, err := ExamAttemptService.releasedExamItems(s, examID, attemptID)
	if err != nil {
		return results, err
	}
	for _, item := range rows {
		var question dto.ExamQuestionContent
		if err := json.Unmarshal([]byte(item.QuestionContent), &question); err != nil {
			return results, err
		}
		if item.GradeSource != "" {
			results.Graded = append(
				results.Graded,
				dto.GradedQuestion{
					BlankIDs:      question.BlankIDs,
					Position:      item.Position,
					Stem:          question.Stem,
					Points:        item.Points,
					AwardedPoints: item.AwardedPoints,
					Correct:       item.Correct,
					ReviewComment: item.ReviewComment,
					Answer:        item.Answer,
					Options:       question.Options,
				},
			)
			continue
		}
		if item.AwardedPoints == nil {
			return results, errExamPaper
		}
		switch question.Kind {
		case qkind.QuestionKindFillBlank:
			result := dto.LearnerBlankResult{
				Position: item.Position, Points: item.Points, AwardedPoints: *item.AwardedPoints,
				Stem: question.Stem, BlankIDs: question.BlankIDs, AnswerKey: question.AnswerKey, Answer: item.Answer,
			}
			results.Blanks = append(results.Blanks, result)
		case qkind.QuestionKindEssay:
			results.Essays = append(results.Essays, dto.LearnerEssayResult{
				Position: item.Position, Points: item.Points, AwardedPoints: *item.AwardedPoints,
				Stem: question.Stem, Answer: item.Answer, ReviewComment: item.ReviewComment,
			})
		}
	}
	return results, nil
}

// Retains the existing fill-in feedback response shape for older clients.
func (*examAttemptService) BlankResults(
	s *Scope,
	examID, attemptID string,
) ([]dto.LearnerBlankResult, error) {
	results, err := ExamAttemptService.Results(s, examID, attemptID)
	return results.Blanks, err
}

func (*examAttemptService) releasedExamItems(
	s *Scope,
	examID, attemptID string,
) ([]*model.ExamPaperItem, error) {
	e, a, q := s.Q.Exam, s.Q.ExamAttempt, s.Q.ExamPaperItem
	if _, err := ExamAttemptService.learnerExams(s).Where(e.ID.Eq(examID), e.EndAt.Lte(time.Now())).First(); err != nil {
		return nil, err
	}
	attempt, err := a.Where(
		a.ExamID.Eq(examID),
		a.ID.Eq(attemptID),
		a.UserID.Eq(s.User),
		a.Status.Eq(
			string(enums.ExamAttemptStatusSubmitted),
		),
		a.Where(a.Score.IsNotNull()).Or(a.GradingState.Eq(gradeDone)),
	).First()
	if err != nil {
		return nil, err
	}
	return q.Where(q.ExamPaperID.Eq(attempt.ExamPaperID)).Order(q.Position).Find()
}

func (*examAttemptService) Records(
	s *Scope,
	page dto.PageQuery,
	keyword, status, source string,
) (dto.PageResult[dto.LearnerExamRecord], error) {
	a, e := s.Q.ExamAttempt, s.Q.Exam
	now := time.Now()
	visible := ExamAttemptService.learnerExams(s).Select(e.ID)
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

func (*examAttemptService) SettleExpired(ctx context.Context, db *gorm.DB) error {
	a := repositories.Use(db.WithContext(ctx)).ExamAttempt
	now := time.Now()
	rows, err := a.Where(a.Status.Eq(string(enums.ExamAttemptStatusInProgress)), a.DeadlineAt.Lte(now)).
		Select(a.ID, a.OrganizationID).
		Order(a.DeadlineAt, a.ID).
		Limit(100).
		Find()
	if err != nil {
		return err
	}
	var result error
	for _, row := range rows {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, row.OrganizationID))
		err := NewScope(scoped, "").Tx(func(tx *Scope) error {
			a, e := tx.Q.ExamAttempt, tx.Q.Exam
			attempt, err := a.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where(a.ID.Eq(row.ID), a.Status.Eq(string(enums.ExamAttemptStatusInProgress))).
				First()
			if missing(err) {
				return nil
			}
			if err != nil {
				return err
			}
			exam, err := e.Where(e.ID.Eq(attempt.ExamID)).First()
			if err != nil {
				return err
			}
			return ExamAttemptService.settleExpiredExam(tx, exam, attempt, now)
		})
		result = errors.Join(result, err)
	}
	return result
}
