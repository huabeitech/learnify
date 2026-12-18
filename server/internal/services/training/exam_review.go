package training

import (
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gen/field"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	qkind "learnify/shared/question/enums"
)

// The same attempt lock serializes submission, draft edits and final grading.
// A stale grader cannot overwrite an intervening save, even on another question.
func (s *Service) SaveExamReview(examID, attemptID string, in dto.ExamReviewInput) error {
	if in.Revision < 0 {
		return invalid("阅卷修订号无效")
	}
	return s.Tx(func(tx *Service) error {
		a, e, q := tx.Q.ExamAttempt, tx.Q.Exam, tx.Q.ExamPaperItem
		exam, err := e.Where(e.ID.Eq(examID), e.PublishedAt.IsNotNull()).First()
		if err != nil {
			return err
		}
		if err := tx.checkExamRecusal(exam); err != nil {
			return err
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
			return tx.reviewAIExam(exam, attempt, rows, in)
		}
		if err := tx.applyExamReviewEdits(rows, in.Items); err != nil {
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
		return err
	})
}

func (s *Service) applyExamReviewEdits(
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
