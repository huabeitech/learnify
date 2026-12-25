package training

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
	qkind "learnify/shared/question/enums"
)

const (
	gradeRunning = "running"
	gradeManual  = "manual"
	gradeDone    = "done"
)

const (
	gradeSourceRule     = "rule"
	gradeSourceAI       = "ai"
	gradeSourceKey      = "ai_key"
	gradeSourceHuman    = "human"
	gradingBatch        = 100
	gradingPollInterval = 5 * time.Second
	workerGrace         = time.Minute
	manualReviewReason  = "AI 阅卷服务暂不可用，请人工评阅"
)

// Submission is independent of the worker. Only the scheduler queues model work.
func (s *Service) submitAIExam(
	exam *model.Exam,
	attempt *model.ExamAttempt,
	at time.Time,
	kind enums.ExamSubmitType,
	items []*model.ExamPaperItem,
) error {
	a := s.Q.ExamAttempt
	if _, err := a.Where(a.ID.Eq(attempt.ID)).UpdateSimple(a.Status.Value(string(enums.ExamAttemptStatusSubmitted)), a.SubmitType.Value(string(kind)), a.SubmittedAt.Value(at)); err != nil {
		return err
	}
	attempt.Status, attempt.SubmitType, attempt.SubmittedAt = enums.ExamAttemptStatusSubmitted, &kind, &at
	return s.advanceGrading(exam, attempt, items, nil)
}

func ProcessExamGrading(ctx context.Context, db *gorm.DB) error {
	a := repositories.Use(db.WithContext(ctx)).ExamAttempt
	now := time.Now()
	attempts, err := a.Where(a.GradingState.Eq(gradeRunning), a.SkillGradingDueAt.Lte(now)).
		Select(a.ID, a.OrganizationID).
		Order(a.SkillGradingDueAt, a.ID).
		Limit(gradingBatch).
		Find()
	if err != nil {
		return err
	}
	if len(attempts) == 0 {
		return nil
	}
	workers, err := aitask.Available(db, agentapi.SkillRun)
	if err != nil {
		return err
	}
	var failures error
	for _, row := range attempts {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, row.OrganizationID))
		err = New(scoped, "").Tx(func(s *Service) error {
			a, e, i := s.Q.ExamAttempt, s.Q.Exam, s.Q.ExamPaperItem
			attempt, err := a.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where(a.ID.Eq(row.ID), a.Status.Eq(string(enums.ExamAttemptStatusSubmitted)), a.GradingState.Eq(gradeRunning), a.SkillGradingDueAt.Lte(now)).
				First()
			if missing(err) {
				return nil
			}
			if err != nil {
				return err
			}
			exam, err := e.Where(e.ID.Eq(attempt.ExamID), e.AIGrading.Is(true), e.PublishedBy.IsNotNull()).
				First()
			if err != nil {
				return err
			}
			items, err := i.Where(i.ExamPaperID.Eq(attempt.ExamPaperID)).
				Order(i.SourceQuestionID).
				Find()
			if err != nil {
				return err
			}
			return s.advanceGrading(
				exam,
				attempt,
				items,
				&gradeQueue{service: s, exam: exam, workers: workers},
			)
		})
		failures = errors.Join(failures, err)
	}
	return failures
}

// A learner may have opened their paper before a reviewer corrected the standard.
func (queue *gradeQueue) currentStandards(
	items []*model.ExamPaperItem,
) (map[uint64]*dto.ExamStandard, error) {
	if queue == nil {
		return nil, nil
	}
	var ids []uint64
	for _, item := range items {
		if item.GradeSource == "" && item.ReviewReason == "" {
			ids = append(ids, item.SourceQuestionID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	f := queue.service.Q.ExamSourceQuestion
	sources, err := f.Select(f.ID, f.QuestionContent).
		Where(f.ExamID.Eq(queue.exam.ID), f.ID.In(ids...)).
		Find()
	if err != nil {
		return nil, err
	}
	standards := make(map[uint64]*dto.ExamStandard, len(ids))
	for _, src := range sources {
		var q struct {
			Standard *dto.ExamStandard `json:"standard"`
		}
		if err = json.Unmarshal([]byte(src.QuestionContent), &q); err != nil {
			return nil, err
		}
		standards[src.ID] = q.Standard
	}
	return standards, nil
}

func (s *Service) advanceGrading(
	exam *model.Exam,
	attempt *model.ExamAttempt,
	items []*model.ExamPaperItem,
	queue *gradeQueue,
) error {

	standards, err := queue.currentStandards(items)
	if err != nil {
		return err
	}
	pending, manual, changed := false, false, false
	for _, item := range items {
		if item.GradeSource != "" {
			continue
		}
		if item.ReviewReason != "" {
			manual = true
			continue
		}
		var q dto.ExamQuestionContent
		if err := json.Unmarshal([]byte(item.QuestionContent), &q); err != nil {
			return err
		}
		if standard, ok := standards[item.SourceQuestionID]; ok {
			q.Standard = standard
			if standard != nil {
				item.QuestionContent = examJSON(q)
			}
		}
		if err := autoGradeItem(queue, item, q); err != nil {
			return err
		}
		if item.GradeSource == "" && item.ReviewReason == "" {
			pending = true
			continue
		}
		manual = manual || item.ReviewReason != ""
		if err := s.writeGrade(item); err != nil {
			return err
		}
		changed = true
	}
	if !pending && !manual {
		return s.completeGrading(exam, attempt, items, "")
	}
	a := s.Q.ExamAttempt
	next := a.SkillGradingDueAt.Null()
	state := gradeManual
	if pending {
		state = gradeRunning
		when := time.Now()
		if queue != nil {
			when = when.Add(gradingPollInterval)
		}
		next = a.SkillGradingDueAt.Value(when)
	}
	updates := []field.AssignExpr{a.GradingState.Value(state), next}
	if queue != nil && (changed || state != attempt.GradingState) {
		updates = append(updates, a.ReviewRevision.Add(1))
	}
	attempt.GradingState = state
	_, err = a.Where(a.ID.Eq(attempt.ID)).UpdateSimple(updates...)
	return err
}

// Deterministic cases never wait for a Worker. Every other case resumes
// from durable single-result Skill tasks, even after a scheduler restart.
func autoGradeItem(queue *gradeQueue, item *model.ExamPaperItem, q dto.ExamQuestionContent) error {
	if !answered(item.Answer) || hasObjectiveKey(q.Kind, q.AnswerKey) {
		gradeByRule(item, q)
		return nil
	}
	if queue == nil {
		return nil
	}
	question := gradeQuestion{queue: queue, item: item, content: q}
	return question.evaluate()
}

func gradeByRule(item *model.ExamPaperItem, q dto.ExamQuestionContent) {
	if !answered(item.Answer) {
		item.GradeSource = gradeSourceRule
		item.ReviewComment = "本题未作答"
		if item.Points > 0 {
			item.AwardedPoints = ptr(0)
		}
		return
	}
	correct := objectivelyCorrect(q.Kind, q.AnswerKey, item.Answer)
	item.Correct = &correct
	item.GradeSource = gradeSourceRule
	if item.Points > 0 {
		item.AwardedPoints = ptr(0)
		if correct {
			item.AwardedPoints = ptr(item.Points)
		}
	}
	if correct {
		item.ReviewComment = "作答与答案一致。"
	} else if q.Kind == qkind.QuestionKindFillBlank {
		item.ReviewComment = "部分空位遗漏或填写有误。"
	} else {
		item.ReviewComment = "所选选项与正确答案不一致。"
	}
}

func (s *Service) writeGrade(row *model.ExamPaperItem) error {
	i := s.Q.ExamPaperItem
	updates := []field.AssignExpr{
		i.ReviewReason.Value(row.ReviewReason),
		i.GradeSource.Value(row.GradeSource),
		i.ReviewComment.Value(row.ReviewComment),
	}
	if row.GradeSource == gradeSourceKey || row.GradeSource == gradeSourceAI ||
		row.ReviewReason != "" {
		updates = append(updates, i.QuestionContent.Value(row.QuestionContent))
	}
	if row.AwardedPoints != nil {
		updates = append(updates, i.AwardedPoints.Value(*row.AwardedPoints))
	} else {
		updates = append(updates, i.AwardedPoints.Null())
	}
	if row.Correct != nil {
		updates = append(updates, i.Correct.Value(*row.Correct))
	} else {
		updates = append(updates, i.Correct.Null())
	}
	_, err := i.Where(i.ID.Eq(row.ID)).UpdateSimple(updates...)
	return err
}

func (s *Service) completeGrading(
	exam *model.Exam,
	attempt *model.ExamAttempt,
	items []*model.ExamPaperItem,
	reviewer string,
) error {
	if len(items) == 0 || exam.TotalScore == nil {
		return errExamPaper
	}
	total := 0
	for _, row := range items {
		if row.GradeSource == "" || (row.Points > 0 && row.AwardedPoints == nil) ||
			(row.Points == 0 && answered(row.Answer) && (row.Correct == nil || strings.TrimSpace(row.ReviewComment) == "")) {
			return invalid("请完成全部待阅题目")
		}
		if row.AwardedPoints != nil {
			total += *row.AwardedPoints
		}
	}
	a := s.Q.ExamAttempt
	updates := []field.AssignExpr{
		a.GradingState.Value(gradeDone),
		a.SkillGradingDueAt.Null(),
		a.ReviewedAt.Value(time.Now()),
		a.ReviewRevision.Add(1),
	}
	if *exam.TotalScore > 0 {
		if exam.PassScore == nil {
			return errExamPaper
		}
		attempt.Score, attempt.Passed = &total, ptr(total >= *exam.PassScore)
		updates = append(updates, a.Score.Value(total), a.Passed.Value(*attempt.Passed))
	}
	if reviewer != "" {
		updates = append(updates, a.ReviewedBy.Value(reviewer))
	}
	attempt.GradingState = gradeDone
	if _, err := a.Where(a.ID.Eq(attempt.ID)).UpdateSimple(updates...); err != nil {
		return err
	}
	return s.creditFinal(exam, attempt)
}

// Saving a human edit takes ownership of unfinished questions. A scheduler
// holding an older snapshot must recheck the attempt state under the same lock.
func (s *Service) reviewAIExam(
	exam *model.Exam,
	attempt *model.ExamAttempt,
	rows []*model.ExamPaperItem,
	in dto.ExamReviewInput,
) error {
	editable := map[uint64]*model.ExamPaperItem{}
	for _, row := range rows {
		if row.GradeSource == "" || row.GradeSource == gradeSourceHuman {
			editable[row.ID] = row
		}
	}
	for _, edit := range in.Items {
		row := editable[edit.ID]
		if row == nil || strings.ContainsRune(edit.ReviewComment, 0) {
			return invalid("请核对待阅题目与评语")
		}
		delete(editable, edit.ID)
		if row.Points == 0 && edit.AwardedPoints != nil || row.Points > 0 && edit.Correct != nil {
			return invalid("请按本题计分方式评阅")
		}
		row.ReviewComment = edit.ReviewComment
		row.Correct = edit.Correct
		row.AwardedPoints = edit.AwardedPoints
		row.GradeSource = ""
		if edit.AwardedPoints != nil {
			if *edit.AwardedPoints < 0 || *edit.AwardedPoints > row.Points {
				return invalid("得分超出本题范围")
			}
			row.Correct = ptr(*edit.AwardedPoints == row.Points)
		}
		if row.Correct != nil {
			row.GradeSource = gradeSourceHuman
		}
		if err := s.writeGrade(row); err != nil {
			return err
		}
	}
	if in.Complete {
		return s.completeGrading(exam, attempt, rows, s.User)
	}
	a := s.Q.ExamAttempt
	_, err := a.Where(a.ID.Eq(attempt.ID)).
		UpdateSimple(a.GradingState.Value(gradeManual), a.SkillGradingDueAt.Null(), a.ReviewRevision.Add(1))
	return err
}
