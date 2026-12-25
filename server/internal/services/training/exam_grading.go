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

const (
	manualReviewReason = "AI 阅卷服务暂不可用，请人工评阅"
	gradeManual        = "manual"
	gradeDone          = "done"
)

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

	var manual []*model.ExamPaperItem
	for _, item := range items {
		var q dto.ExamQuestionContent
		if err := json.Unmarshal([]byte(item.QuestionContent), &q); err != nil {
			return err
		}
		if answered(item.Answer) && !hasObjectiveKey(q.Kind, q.AnswerKey) {
			manual = append(manual, item)
			continue
		}
		gradeByRule(item, q)
		if err := s.writeGrade(item); err != nil {
			return err
		}
	}
	if len(manual) == 0 {
		return s.completeGrading(exam, attempt, items, "")
	}
	if err := s.prepareManualReview(exam.ID, manual); err != nil {
		return err
	}
	attempt.GradingState = gradeManual
	_, err := a.Where(a.ID.Eq(attempt.ID)).UpdateSimple(a.GradingState.Value(gradeManual))
	return err
}

// A reviewer may have corrected the standard after the learner opened the paper.
func (s *Service) prepareManualReview(examID string, manual []*model.ExamPaperItem) error {
	ids := make([]uint64, len(manual))
	for i, item := range manual {
		ids[i] = item.SourceQuestionID
	}
	f := s.Q.ExamSourceQuestion
	sources, err := f.Select(f.ID, f.QuestionContent).
		Where(f.ExamID.Eq(examID), f.ID.In(ids...)).Find()
	if err != nil {
		return err
	}
	standards := make(map[uint64]*dto.ExamStandard, len(sources))
	for _, src := range sources {
		var source struct {
			Standard *dto.ExamStandard `json:"standard"`
		}
		if err := json.Unmarshal([]byte(src.QuestionContent), &source); err != nil {
			return err
		}
		standards[src.ID] = source.Standard
	}
	i := s.Q.ExamPaperItem
	for _, item := range manual {
		updates := []field.AssignExpr{i.ReviewReason.Value(manualReviewReason)}
		if standard := standards[item.SourceQuestionID]; standard != nil {
			var q dto.ExamQuestionContent
			if err := json.Unmarshal([]byte(item.QuestionContent), &q); err != nil {
				return err
			}
			q.Standard = standard
			updates = append(updates, i.QuestionContent.Value(examJSON(q)))
		}
		if _, err := i.Where(i.ID.Eq(item.ID)).UpdateSimple(updates...); err != nil {
			return err
		}
	}
	return nil
}

func gradeByRule(item *model.ExamPaperItem, q dto.ExamQuestionContent) {
	if !answered(item.Answer) {
		item.GradeSource = "rule"
		item.ReviewComment = "本题未作答"
		if item.Points > 0 {
			item.AwardedPoints = ptr(0)
		}
		return
	}
	correct := objectivelyCorrect(q.Kind, q.AnswerKey, item.Answer)
	item.Correct = &correct
	item.GradeSource = "rule"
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
		UpdateSimple(a.GradingState.Value(gradeManual), a.ReviewRevision.Add(1))
	return err
}
