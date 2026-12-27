package training

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gen"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
	qkind "learnify/shared/question/enums"
)

func learnerExamSummary(exam *model.Exam, now time.Time) dto.LearnerExam {
	return dto.LearnerExam{
		CourseID: exam.CourseID, ID: exam.ID, Title: exam.Title, Description: exam.Description, Phase: examPhase(exam, now),
		StartAt: exam.StartAt, EndAt: exam.EndAt, DurationSeconds: exam.DurationSeconds,
		TotalScore: exam.TotalScore, PassScore: exam.PassScore, MaxAttempts: exam.MaxAttempts,
	}
}

func (s *Scope) learnerExams() repositories.IExamDo {
	e, p := s.Q.Exam, s.Q.ExamParticipant
	member := p.Where(
		p.OrganizationID.EqCol(e.OrganizationID),
		p.ExamID.EqCol(e.ID),
		p.UserID.Eq(s.User),
	)
	return e.Where(e.PublishedAt.IsNotNull(), e.Enabled.Is(true), gen.Exists(member))
}

func (*trainingService) LearnerExams(
	s *Scope,
	page dto.PageQuery,
) (dto.PageResult[dto.LearnerExam], error) {
	return TrainingService.LearnerExamList(s, page, "")
}

func (*trainingService) LearnerExamList(
	s *Scope,
	page dto.PageQuery,
	group dto.LearnerTaskGroup,
) (dto.PageResult[dto.LearnerExam], error) {
	e := s.Q.Exam
	now := time.Now()
	query := s.learnerExams().Where(e.CourseID.IsNull())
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

func (*trainingService) LearnerExam(s *Scope, id string) (dto.LearnerExamDetail, error) {
	var out dto.LearnerExamDetail
	err := s.Tx(func(tx *Scope) error {
		e, a := tx.Q.Exam, tx.Q.ExamAttempt
		exam, err := tx.learnerExams().Where(e.ID.Eq(id)).First()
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
			rows[0], err = tx.lockLearnerAttempt(id, rows[0].ID)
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
			if err := tx.settleExpiredExam(exam, rows[0], now); err != nil {
				return err
			}
			if rows[0].Status == enums.ExamAttemptStatusInProgress {
				out.Active, err = tx.visibleExamPaper(rows[0], out.Integrity, now)
				if err != nil {
					return err
				}
			}
		}
		saved, err := tx.forcedAnswerCounts(rows)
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

func (*trainingService) StartLearnerExam(s *Scope, id string, number int) error {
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
			if err := tx.admitFinal(exam); err != nil {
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
			if err := tx.settleExpiredExam(exam, latest, now); err != nil {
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
		return tx.createLearnerExamPaper(exam, number)
	})
}

func (s *Scope) lockLearnerAttempt(examID, attemptID string) (*model.ExamAttempt, error) {
	a := s.Q.ExamAttempt
	return a.Clauses(lock).
		Where(a.ID.Eq(attemptID), a.ExamID.Eq(examID), a.UserID.Eq(s.User)).
		First()
}

func (s *Scope) visibleExamPaper(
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
	paper, err := s.learnerExamPaper(a)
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

func (s *Scope) forcedAnswerCounts(rows []*model.ExamAttempt) (map[string]int64, error) {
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

func (s *Scope) learnerExamPaper(attempt *model.ExamAttempt) (*dto.LearnerExamPaper, error) {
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
func (*trainingService) LearnerExamResults(
	s *Scope,
	examID, attemptID string,
) (dto.LearnerExamResults, error) {
	results := dto.LearnerExamResults{
		Blanks: []dto.LearnerBlankResult{},
		Essays: []dto.LearnerEssayResult{},
	}
	rows, err := s.releasedExamItems(examID, attemptID)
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
func (*trainingService) LearnerBlankResults(
	s *Scope,
	examID, attemptID string,
) ([]dto.LearnerBlankResult, error) {
	results, err := TrainingService.LearnerExamResults(s, examID, attemptID)
	return results.Blanks, err
}

func (s *Scope) releasedExamItems(examID, attemptID string) ([]*model.ExamPaperItem, error) {
	e, a, q := s.Q.Exam, s.Q.ExamAttempt, s.Q.ExamPaperItem
	if _, err := s.learnerExams().Where(e.ID.Eq(examID), e.EndAt.Lte(time.Now())).First(); err != nil {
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
