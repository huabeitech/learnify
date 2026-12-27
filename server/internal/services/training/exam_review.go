package training

import (
	"encoding/json"
	"strings"
	"time"

	"gorm.io/gen/field"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	qkind "learnify/shared/question/enums"
)

// The same attempt lock serializes submission, draft edits and final grading.
// A stale grader cannot overwrite an intervening save, even on another question.
func (*trainingService) SaveExamReview(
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
		if err := tx.checkExamRecusal(exam); err != nil {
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
			return tx.regradeStandard(examID, attemptID, in)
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
		if err != nil || !in.Complete {
			return err
		}
		attempt, err = a.Where(a.ID.Eq(attemptID)).First()
		if err != nil {
			return err
		}
		return tx.creditFinal(exam, attempt)
	})
}

func (s *Scope) applyExamReviewEdits(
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
func (s *Scope) regradeStandard(examID, attemptID string, in dto.ExamReviewInput) error {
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
