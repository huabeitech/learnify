package training

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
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
	qkind "learnify/shared/question/enums"
)

const (
	gradeRunning = "running"
	gradeManual  = "manual"
	gradeDone    = "done"
)

type gradePhase int

const (
	gradeSubmit gradePhase = iota
	gradePoll
	gradeOffline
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
	return s.advanceGrading(exam, attempt, items, gradeSubmit)
}

func ProcessExamGrading(ctx context.Context, db *gorm.DB) error {
	a := repositories.Use(db.WithContext(ctx)).ExamAttempt
	now := time.Now()
	attempts, err := a.Where(a.GradingState.Eq(gradeRunning), a.GradingNextAt.Lte(now)).
		Select(a.ID, a.OrganizationID).
		Order(a.GradingNextAt, a.ID).
		Limit(100).
		Find()
	if err != nil {
		return err
	}
	if len(attempts) == 0 {
		return nil
	}
	workers, err := aitask.Available(db, ExamGradeKey)
	if err != nil {
		return err
	}
	var failures error
	for _, row := range attempts {
		scoped := tenant.DB(db, tenant.WithOrganization(ctx, row.OrganizationID))
		err = New(scoped, "").Tx(func(s *Service) error {
			a, e, i := s.Q.ExamAttempt, s.Q.Exam, s.Q.ExamPaperItem
			attempt, err := a.Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
				Where(a.ID.Eq(row.ID), a.Status.Eq("submitted"), a.GradingState.Eq(gradeRunning), a.GradingNextAt.Lte(now)).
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
			phase := gradePoll
			if len(workers) == 0 && attempt.SubmittedAt != nil &&
				now.Sub(*attempt.SubmittedAt) > time.Minute {
				phase = gradeOffline
			}
			return s.advanceGrading(exam, attempt, items, phase)
		})
		failures = errors.Join(failures, err)
	}
	return failures
}

func (s *Service) advanceGrading(
	exam *model.Exam,
	attempt *model.ExamAttempt,
	items []*model.ExamPaperItem,
	phase gradePhase,
) error {
	queue := phase != gradeSubmit
	// A paper may have been opened before a reviewer corrected the standard.
	standards := map[uint64]*dto.ExamStandard{}
	if queue {
		var ids []uint64
		for _, item := range items {
			if item.GradeSource == "" && item.ReviewReason == "" {
				ids = append(ids, item.SourceQuestionID)
			}
		}
		if len(ids) > 0 {
			f := s.Q.ExamSourceQuestion
			sources, err := f.Select(f.ID, f.QuestionContent).
				Where(f.ExamID.Eq(exam.ID), f.ID.In(ids...)).
				Find()
			if err != nil {
				return err
			}
			for _, src := range sources {
				var q struct {
					Standard *dto.ExamStandard `json:"standard"`
				}
				if err = json.Unmarshal([]byte(src.QuestionContent), &q); err != nil {
					return err
				}
				standards[src.ID] = q.Standard
			}
		}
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
		if queue {
			q.Standard = standards[item.SourceQuestionID]
		}
		if err := s.autoGradeItem(exam, item, q, queue); err != nil {
			return err
		}
		if item.GradeSource == "" && item.ReviewReason == "" {
			if phase != gradeOffline {
				pending = true
				continue
			}
			item.ReviewReason = "AI 阅卷服务暂不可用，请人工评阅"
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
	next := a.GradingNextAt.Null()
	state := gradeManual
	if pending {
		state = gradeRunning
		when := time.Now()
		if queue {
			when = when.Add(5 * time.Second)
		}
		next = a.GradingNextAt.Value(when)
	}
	updates := []field.AssignExpr{a.GradingState.Value(state), next}
	if queue && (changed || state != attempt.GradingState) {
		updates = append(updates, a.ReviewRevision.Add(1))
	}
	attempt.GradingState = state
	_, err := a.Where(a.ID.Eq(attempt.ID)).UpdateSimple(updates...)
	return err
}

func (s *Service) autoGradeItem(
	exam *model.Exam,
	item *model.ExamPaperItem,
	q dto.ExamQuestionContent,
	queue bool,
) error {
	if !answered(item.Answer) {
		item.GradeSource = "rule"
		item.ReviewComment = "本题未作答"
		if item.Points > 0 {
			item.AwardedPoints = ptr(0)
		}
		return nil
	}
	essay := q.Kind == qkind.QuestionKindEssay
	needKey := !essay && !hasObjectiveKey(q.Kind, q.AnswerKey)
	if !queue && (essay || needKey) {
		return nil
	}
	source := "rule"
	rubric := ""
	if needKey ||
		(essay && q.Standard == nil && (q.AnswerKey.Reference == "" || q.GradingNotes == "")) {
		solution, err := s.gradeJob(exam, item, false, "", q.Standard)
		if err != nil || solution == nil {
			return err
		}
		if solution.Review != "" {
			item.ReviewReason = solution.Review
			return nil
		}
		source = "ai_key"
		rubric = solution.Rubric
		if q.Kind == qkind.QuestionKindFillBlank {
			if q.AnswerKey.Blanks == nil {
				q.AnswerKey.Blanks = make(dto.BlankSettings)
			}
			for id, b := range solution.Blanks {
				if q.AnswerKey.Blanks[id].Answer == "" {
					q.AnswerKey.Blanks[id] = b
				}
			}
		} else if !essay {
			slices.Sort(solution.OptionIDs)
			q.AnswerKey.OptionIDs = solution.OptionIDs
		}
	}
	if !essay && rubric != "" && !objectivelyCorrect(q.Kind, q.AnswerKey, item.Answer) {
		// The independent solution permits semantic equivalents for open blanks.
		rubric += "\n参考答案 " + examJSON(q.AnswerKey.Blanks)
	} else if !essay {
		rubric = ""
	}
	if essay || rubric != "" {
		if q.Standard != nil {
			rubric = q.Standard.Text
		}
		q.Rubric = rubric
		item.QuestionContent = examJSON(q)
		result, err := s.gradeJob(exam, item, true, rubric, q.Standard)
		if err != nil || result == nil {
			return err
		}
		if result.Review != "" {
			item.ReviewReason = result.Review
			return nil
		}
		item.Correct, item.AwardedPoints, item.ReviewComment, item.GradeSource = result.Correct, result.Score, result.Comment, "ai"
		return nil
	}
	correct := objectivelyCorrect(q.Kind, q.AnswerKey, item.Answer)
	item.Correct = &correct
	item.GradeSource = source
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
	if needKey {
		item.QuestionContent = examJSON(q)
	}
	return nil
}

func (s *Service) writeGrade(row *model.ExamPaperItem) error {
	i := s.Q.ExamPaperItem
	updates := []field.AssignExpr{
		i.ReviewReason.Value(row.ReviewReason),
		i.GradeSource.Value(row.GradeSource),
		i.ReviewComment.Value(row.ReviewComment),
	}
	if row.GradeSource == "ai_key" || row.GradeSource == "ai" || row.ReviewReason != "" {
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
		a.GradingNextAt.Null(),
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
		if row.GradeSource == "" || row.GradeSource == "human" {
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
			row.GradeSource = "human"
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
		UpdateSimple(a.GradingState.Value(gradeManual), a.GradingNextAt.Null(), a.ReviewRevision.Add(1))
	return err
}
