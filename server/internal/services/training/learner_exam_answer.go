package training

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode"

	"gorm.io/gen/field"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	qkind "learnify/shared/question/enums"
)

func (*trainingService) SaveLearnerExamCurrentQuestion(
	s *Scope,
	examID, attemptID string,
	itemID uint64,
) error {
	if itemID == 0 {
		return invalid("卷面题目 ID 无效")
	}
	submitted := false
	err := s.withLearnerAttempt(
		examID,
		attemptID,
		func(tx *Scope, _ *model.Exam, attempt *model.ExamAttempt, _ time.Time) error {
			if attempt.Status == enums.ExamAttemptStatusSubmitted {
				submitted = true
				return nil
			}
			if attempt.CurrentPaperItemID != nil && *attempt.CurrentPaperItemID == itemID {
				return nil
			}
			q := tx.Q.ExamPaperItem
			count, err := q.Where(q.ExamPaperID.Eq(attempt.ExamPaperID), q.ID.Eq(itemID)).Count()
			if err != nil {
				return err
			}
			if count == 0 {
				return httpx.NewError(httpx.CodeNotFound, "卷面题目不存在")
			}
			a := tx.Q.ExamAttempt
			_, err = a.Where(a.ID.Eq(attempt.ID)).UpdateSimple(a.CurrentPaperItemID.Value(itemID))
			return err
		},
	)
	if err != nil {
		return err
	}
	// Return the conflict after committing any timeout settlement.
	if submitted {
		return conflict("考试已结束")
	}
	return nil
}

func (*trainingService) SaveLearnerExamAnswer(
	s *Scope,
	examID, attemptID string,
	itemID uint64,
	in dto.LearnerExamAnswer,
) (*dto.LearnerExamAnswer, error) {
	if in.Revision < 0 || in.Revision >= 2147483647 {
		return nil, invalid("答案或修订号无效")
	}
	var saved *dto.LearnerExamAnswer
	err := s.withLearnerAttempt(
		examID,
		attemptID,
		func(tx *Scope, exam *model.Exam, attempt *model.ExamAttempt, now time.Time) error {
			if attempt.Status == enums.ExamAttemptStatusSubmitted {
				return nil
			}
			q := tx.Q.ExamPaperItem
			item, err := q.Where(q.ExamPaperID.Eq(attempt.ExamPaperID), q.ID.Eq(itemID)).First()
			if err != nil {
				return err
			}
			var content dto.ExamQuestionContent
			if err := json.Unmarshal([]byte(item.QuestionContent), &content); err != nil {
				return err
			}
			if err := validateAnswer(content.Kind, content.AnswerKey, content.Options, in.Answer); err != nil {
				return err
			}
			if !answered(in.Answer) {
				in.Answer = nil
			}
			if item.AnswerRevision != in.Revision {
				if item.AnswerRevision != in.Revision+1 || !item.Answer.Equal(in.Answer) {
					return conflict("答案已在其他页面更新，请刷新后重试")
				}
				saved = &dto.LearnerExamAnswer{Answer: item.Answer, Revision: item.AnswerRevision}
				return nil
			}
			_, err = q.Where(q.ID.Eq(item.ID)).
				UpdateSimple(q.Answer.Value(in.Answer), q.AnswerRevision.Value(in.Revision+1), q.AnswerSavedAt.Value(now))
			if err == nil {
				saved = &dto.LearnerExamAnswer{Answer: in.Answer, Revision: in.Revision + 1}
			}
			return err
		},
	)
	return saved, err
}

// Match the browser's String.trim() for both answering and grading. ECMAScript
// treats the byte order mark as whitespace and the Unicode NEXT LINE as text.
func hasEssayAnswer(answer string) bool {
	return strings.ContainsFunc(answer, func(r rune) bool {
		return r == '\u0085' || (r != '\ufeff' && !unicode.IsSpace(r))
	})
}

func answered(r *dto.Answer) bool {
	return r != nil &&
		(len(r.OptionIDs) > 0 || hasBlankResponse(r.Blanks) || hasEssayAnswer(r.TextValue()))
}

func validateAnswer(
	kind qkind.QuestionKind,
	key dto.AnswerKey,
	options []dto.Choice,
	r *dto.Answer,
) error {
	if r == nil {
		return nil
	}
	switch kind {
	case qkind.QuestionKindEssay:
		if r.Text == nil || r.OptionIDs != nil || r.Blanks != nil ||
			strings.ContainsRune(*r.Text, '\x00') {
			return invalid("请提交有效的问答题文本")
		}
	case qkind.QuestionKindFillBlank:
		if r.Blanks == nil || r.OptionIDs != nil || r.Text != nil {
			return invalid("请按空位提交答案")
		}
		return validateBlankResponses(key.Blanks, r.Blanks)
	default:
		if r.OptionIDs == nil || r.Blanks != nil || r.Text != nil {
			return invalid("当前题型只能提交选项")
		}
		if len(r.OptionIDs) > len(options) ||
			(kind != qkind.QuestionKindMultipleChoice && len(r.OptionIDs) > 1) {
			return invalid("所选答案数量无效")
		}
		slices.Sort(r.OptionIDs)
		for i, id := range r.OptionIDs {
			if (i > 0 && r.OptionIDs[i-1] == id) ||
				!slices.ContainsFunc(options, func(o dto.Choice) bool { return id == o.ID }) {
				return invalid("所选选项无效")
			}
		}
	}
	return nil
}

// Fill-in questions are scored as one unit. A partial key cannot grade the question.
func hasObjectiveKey(kind qkind.QuestionKind, key dto.AnswerKey) bool {
	switch kind {
	case qkind.QuestionKindEssay:
		return false
	case qkind.QuestionKindFillBlank:
		for _, blank := range key.Blanks {
			if blank.Answer == "" {
				return false
			}
		}
		return len(key.Blanks) > 0
	default:
		return len(key.OptionIDs) > 0
	}
}

func objectivelyCorrect(kind qkind.QuestionKind, key dto.AnswerKey, r *dto.Answer) bool {
	if r == nil {
		return false
	}
	if kind == qkind.QuestionKindFillBlank {
		return blankAnswersCorrect(key.Blanks, r.Blanks)
	}
	return len(r.OptionIDs) > 0 && slices.Equal(key.OptionIDs, r.OptionIDs)
}

func (*trainingService) SubmitLearnerExam(s *Scope, examID, attemptID string) error {
	return s.withLearnerAttempt(
		examID,
		attemptID,
		func(tx *Scope, exam *model.Exam, attempt *model.ExamAttempt, now time.Time) error {
			if attempt.Status == enums.ExamAttemptStatusSubmitted {
				return nil
			}
			return tx.gradeLearnerExam(exam, attempt, now, enums.ExamSubmitTypeManual)
		},
	)
}

func (s *Scope) withLearnerAttempt(
	examID, attemptID string,
	fn func(*Scope, *model.Exam, *model.ExamAttempt, time.Time) error,
) error {
	return s.Tx(func(tx *Scope) error {
		e := tx.Q.Exam
		exam, err := tx.learnerExams().Where(e.ID.Eq(examID)).First()
		if err != nil {
			return err
		}
		attempt, err := tx.lockLearnerAttempt(examID, attemptID)
		if err != nil {
			return err
		}
		if exam.Integrity != nil && (s.ExamWindow == "" || s.ExamWindow != attempt.WindowKey) {
			return conflict("请在有效作答窗口继续考试")
		}
		now := time.Now()
		if err := tx.settleExpiredExam(exam, attempt, now); err != nil {
			return err
		}
		return fn(tx, exam, attempt, now)
	})
}

func (s *Scope) settleExpiredExam(
	exam *model.Exam,
	attempt *model.ExamAttempt,
	now time.Time,
) error {
	if attempt.Status != enums.ExamAttemptStatusInProgress || now.Before(attempt.DeadlineAt) {
		return nil
	}
	return s.gradeLearnerExam(exam, attempt, attempt.DeadlineAt, enums.ExamSubmitTypeTimeout)
}

// The caller holds the attempt lock. Saving, submitting and timeouts share it.
func (s *Scope) gradeLearnerExam(
	exam *model.Exam,
	attempt *model.ExamAttempt,
	submittedAt time.Time,
	kind enums.ExamSubmitType,
) error {
	q, a := s.Q.ExamPaperItem, s.Q.ExamAttempt
	items, err := q.Where(q.ExamPaperID.Eq(attempt.ExamPaperID)).Find()
	if err != nil {
		return err
	}
	if exam.AIGrading {
		return s.submitAIExam(exam, attempt, submittedAt, kind, items)
	}
	if len(items) == 0 || exam.PassScore == nil {
		return errExamPaper
	}
	pendingReview := false
	score := 0
	var fullCredit, zeroCredit []uint64
	for _, item := range items {
		var question dto.ExamQuestionContent

		if err := json.Unmarshal([]byte(item.QuestionContent), &question); err != nil {
			return err
		}
		if question.Kind == qkind.QuestionKindEssay {
			if !hasEssayAnswer(item.Answer.TextValue()) {
				zeroCredit = append(zeroCredit, item.ID)
			} else {
				pendingReview = true
			}
			continue
		}
		// Without a key, award participation credit only for a non-empty response.
		award := answered(item.Answer)
		if hasObjectiveKey(question.Kind, question.AnswerKey) {
			award = objectivelyCorrect(question.Kind, question.AnswerKey, item.Answer)
		}
		if award {
			fullCredit = append(fullCredit, item.ID)
			score += item.Points
		} else {
			zeroCredit = append(zeroCredit, item.ID)
		}
	}
	if len(fullCredit) > 0 {
		if _, err := q.Where(q.ID.In(fullCredit...)).UpdateSimple(q.AwardedPoints.SetCol(q.Points)); err != nil {
			return err
		}
	}
	if len(zeroCredit) > 0 {
		if _, err := q.Where(q.ID.In(zeroCredit...)).UpdateSimple(q.AwardedPoints.Value(0)); err != nil {
			return err
		}
	}
	updates := []field.AssignExpr{
		a.Status.Value(string(enums.ExamAttemptStatusSubmitted)), a.SubmitType.Value(string(kind)),
		a.SubmittedAt.Value(submittedAt)}
	var finalScore *int
	var passed *bool
	if !pendingReview {
		finalScore, passed = &score, ptr(score >= *exam.PassScore)
		updates = append(updates, a.Score.Value(score), a.Passed.Value(*passed))
	}
	_, err = a.Where(a.ID.Eq(attempt.ID)).UpdateSimple(updates...)
	if err == nil {
		attempt.Status, attempt.Score, attempt.Passed = enums.ExamAttemptStatusSubmitted, finalScore, passed
		attempt.SubmitType, attempt.SubmittedAt = &kind, &submittedAt
		return s.creditFinal(exam, attempt)
	}
	return err
}
