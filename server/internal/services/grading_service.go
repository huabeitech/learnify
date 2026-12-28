package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"learnify/server/internal/aitask"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
	qkind "learnify/shared/question/enums"

	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var GradingService = &gradingService{}

type gradingService struct{}

// The same attempt lock serializes submission, draft edits and final grading.
// A stale grader cannot overwrite an intervening save, even on another question.
func (*gradingService) SaveReview(
	s *Scope,
	examID, attemptID string,
	in dto.ExamReviewInput,
) error {
	if in.Revision < 0 {
		return invalid("阅卷修订号无效")
	}
	return s.Tx(func(tx *Scope) error {
		a, e, q := tx.Q.ExamAttempt, tx.Q.Exam, tx.Q.ExamPaperItem
		exam, err := e.Where(e.ID.Eq(examID), e.PublishedAt.IsNotNull()).First()
		if err != nil {
			return err
		}
		if err := ExamService.checkExamRecusal(tx, exam); err != nil {
			return err
		}
		if in.StandardItemID != 0 || in.Standard != "" {
			if !exam.AIGrading || in.Complete || len(in.Items) > 0 {
				return invalid("请单独提交本场考试的评分标准")
			}
			if exam.CourseID != nil {
				c := tx.Q.Course
				if _, err := c.Clauses(clause.Locking{Strength: "SHARE"}).Where(c.ID.Eq(*exam.CourseID), c.FinalExamID.Eq(examID)).First(); err != nil {
					if missing(err) {
						return conflict("历史考核不能修改评分标准")
					}
					return err
				}
			}
			return GradingService.regradeStandard(tx, examID, attemptID, in)
		}
		attempt, err := a.Clauses(lock).Where(a.ID.Eq(attemptID), a.ExamID.Eq(examID)).First()
		if err != nil {
			return err
		}
		if attempt.Status != enums.ExamAttemptStatusSubmitted || attempt.Score != nil ||
			attempt.GradingState == gradeDone {
			return conflict("当前答卷不在待阅卷状态")
		}
		if in.Revision != attempt.ReviewRevision {
			return conflict("答卷评分已更新，请重新打开答卷后重试")
		}
		rows, err := q.Where(q.ExamPaperID.Eq(attempt.ExamPaperID)).Find()
		if err != nil {
			return err
		}
		if exam.AIGrading {
			return GradingService.reviewAIExam(tx, exam, attempt, rows, in)
		}
		if err := GradingService.applyExamReviewEdits(tx, rows, in.Items); err != nil {
			return err
		}
		updates := []field.AssignExpr{a.ReviewRevision.Value(in.Revision + 1)}
		if in.Complete {
			if len(rows) == 0 || exam.PassScore == nil {
				return errExamPaper
			}
			total := 0
			for _, row := range rows {
				if row.AwardedPoints == nil {
					return invalid("请先完成全部问答题评分")
				}
				total += *row.AwardedPoints
			}
			updates = append(
				updates,
				a.Score.Value(total),
				a.Passed.Value(total >= *exam.PassScore),
				a.ReviewedBy.Value(tx.User),
				a.ReviewedAt.Value(time.Now()),
			)
		}
		_, err = a.Where(a.ID.Eq(attemptID)).UpdateSimple(updates...)
		if err != nil || !in.Complete {
			return err
		}
		attempt, err = a.Where(a.ID.Eq(attemptID)).First()
		if err != nil {
			return err
		}
		return CourseService.creditFinal(tx, exam, attempt)
	})
}

func (*gradingService) applyExamReviewEdits(
	s *Scope,
	rows []*model.ExamPaperItem,
	edits []dto.ExamReviewItem,
) error {
	q := s.Q.ExamPaperItem
	byID := make(map[uint64]*model.ExamPaperItem, len(rows))
	for _, row := range rows {
		byID[row.ID] = row
	}
	for _, edit := range edits {
		item := byID[edit.ID]
		if item == nil {
			return invalid("评分题目不存在或重复")
		}
		delete(byID, edit.ID)
		var content struct {
			Kind qkind.QuestionKind `json:"kind"`
		}
		if err := json.Unmarshal([]byte(item.QuestionContent), &content); err != nil {
			return err
		}
		if content.Kind != qkind.QuestionKindEssay || !hasEssayAnswer(item.Answer.TextValue()) {
			return invalid("仅可评阅已作答的问答题")
		}
		score := q.AwardedPoints.Null()
		if edit.AwardedPoints != nil {
			if *edit.AwardedPoints < 0 || *edit.AwardedPoints > item.Points {
				return invalid("得分必须在零分和本题满分之间")
			}
			score = q.AwardedPoints.Value(*edit.AwardedPoints)
		}
		if strings.ContainsRune(edit.ReviewComment, '\x00') {
			return invalid("评语包含无效字符")
		}
		if item.ReviewComment == edit.ReviewComment &&
			equalPoints(item.AwardedPoints, edit.AwardedPoints) {
			continue
		}
		if _, err := q.Where(q.ID.Eq(item.ID)).UpdateSimple(score, q.ReviewComment.Value(edit.ReviewComment)); err != nil {
			return err
		}
		item.AwardedPoints = edit.AwardedPoints
	}
	return nil
}

func equalPoints(left, right *int) bool {
	return left == right || (left != nil && right != nil && *left == *right)
}

// Serialize standard changes per source. An attempt's revision protects both
// the selected item and any draft that another reviewer has open.
func (*gradingService) regradeStandard(
	s *Scope,
	examID, attemptID string,
	in dto.ExamReviewInput,
) error {
	text := strings.TrimSpace(in.Standard)
	if text == "" || len(text) > 12000 || strings.ContainsRune(text, 0) {
		return invalid("请填写有效的评分标准（最多 12000 字节）")
	}
	f, a, i := s.Q.ExamSourceQuestion, s.Q.ExamAttempt, s.Q.ExamPaperItem
	target, err := i.Where(i.ID.Eq(in.StandardItemID)).First()
	if err != nil {
		return err
	}
	src, err := f.Clauses(lock).Where(f.ID.Eq(target.SourceQuestionID), f.ExamID.Eq(examID)).First()
	if err != nil {
		return err
	}
	var question dto.ExamQuestionContent
	if err = json.Unmarshal([]byte(src.QuestionContent), &question); err != nil {
		return err
	}
	if hasObjectiveKey(question.Kind, question.AnswerKey) {
		return invalid("已设完整答案的客观题不使用 AI 标准")
	}
	if question.Standard != nil && question.Standard.Text == text {
		return invalid("评分标准未变化")
	}
	attempts, err := a.Clauses(lock).
		Where(a.Columns(a.ExamPaperID).In(i.Select(i.ExamPaperID).Where(i.SourceQuestionID.Eq(src.ID))), a.ExamID.Eq(examID), a.Status.Eq(string(enums.ExamAttemptStatusSubmitted))).
		Order(a.ID).
		Find()
	if err != nil {
		return err
	}
	papers := make(map[string]string)
	valid := false
	for _, attempt := range attempts {
		papers[attempt.ExamPaperID] = attempt.ID
		if attempt.ID == attemptID && attempt.ExamPaperID == target.ExamPaperID &&
			attempt.ReviewRevision == in.Revision {
			valid = true
		}
	}
	if !valid {
		return conflict("答卷已更新，请刷新后重试")
	}
	rows, err := i.Where(i.SourceQuestionID.Eq(src.ID)).Find()
	if err != nil {
		return err
	}
	now := time.Now()
	question.Standard = &dto.ExamStandard{Text: text, By: s.User, At: now}
	if _, err = f.Where(f.ID.Eq(src.ID)).UpdateSimple(f.QuestionContent.Value(examJSON(question))); err != nil {
		return err
	}
	var ids []string
	for _, row := range rows {
		id, ok := papers[row.ExamPaperID]
		if row.ID == target.ID &&
			(row.GradeSource != gradeSourceAI && row.GradeSource != gradeSourceKey && (row.GradeSource != "" || row.ReviewReason == "")) {
			return invalid("仅能更正 AI 判定或待核实题目的标准")
		}
		if !ok || !answered(row.Answer) || row.GradeSource == gradeSourceHuman ||
			row.GradeSource == gradeSourceRule {
			continue
		}
		// Preserve the learner's shuffled options. Discard the inferred key only.
		var content dto.ExamQuestionContent
		if err = json.Unmarshal([]byte(row.QuestionContent), &content); err != nil {
			return err
		}
		content.AnswerKey = question.AnswerKey
		content.Standard = question.Standard
		content.Rubric = ""
		if _, err = i.Where(i.ID.Eq(row.ID)).UpdateSimple(i.QuestionContent.Value(examJSON(content)), i.GradeSource.Value(""), i.ReviewReason.Value(""), i.ReviewComment.Value(""), i.Correct.Null(), i.AwardedPoints.Null()); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return invalid("没有可重新评阅的作答")
	}
	_, err = a.Where(a.ID.In(ids...)).
		UpdateSimple(a.ReviewRevision.Add(1), a.GradingState.Value(gradeRunning), a.SkillGradingDueAt.Value(now), a.Score.Null(), a.Passed.Null(), a.ReviewedAt.Null(), a.ReviewedBy.Null())
	if err != nil {
		return err
	}
	e := s.Q.CourseEnrollment
	_, err = e.Where(e.PassedAttemptID.In(ids...)).
		UpdateSimple(e.PassedAttemptID.Null(), e.CompletedAt.Null())
	return err
}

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
func (*gradingService) submitAIExam(
	s *Scope,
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
	return GradingService.advanceGrading(s, exam, attempt, items, nil)
}

func (*gradingService) Process(ctx context.Context, db *gorm.DB) error {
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
		err = NewScope(scoped, "").Tx(func(s *Scope) error {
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
			return GradingService.advanceGrading(s,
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

func (*gradingService) advanceGrading(
	s *Scope,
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
		if err := GradingService.writeGrade(s, item); err != nil {
			return err
		}
		changed = true
	}
	if !pending && !manual {
		return GradingService.completeGrading(s, exam, attempt, items, "")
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

func (*gradingService) writeGrade(s *Scope, row *model.ExamPaperItem) error {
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

func (*gradingService) completeGrading(
	s *Scope,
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
	return CourseService.creditFinal(s, exam, attempt)
}

// Saving a human edit takes ownership of unfinished questions. A scheduler
// holding an older snapshot must recheck the attempt state under the same lock.
func (*gradingService) reviewAIExam(
	s *Scope,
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
		if err := GradingService.writeGrade(s, row); err != nil {
			return err
		}
	}
	if in.Complete {
		return GradingService.completeGrading(s, exam, attempt, rows, s.User)
	}
	a := s.Q.ExamAttempt
	_, err := a.Where(a.ID.Eq(attempt.ID)).
		UpdateSimple(a.GradingState.Value(gradeManual), a.SkillGradingDueAt.Null(), a.ReviewRevision.Add(1))
	return err
}
