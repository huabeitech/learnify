package services

import (
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	qkind "learnify/shared/question/enums"

	"gorm.io/gen/field"
)

func (*examAttemptService) SaveCurrentQuestion(
	s *Scope,
	examID, attemptID string,
	itemID uint64,
) error {
	if itemID == 0 {
		return invalid("卷面题目 ID 无效")
	}
	submitted := false
	err := ExamAttemptService.withLearnerAttempt(s,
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

func (*examAttemptService) SaveAnswer(
	s *Scope,
	examID, attemptID string,
	itemID uint64,
	in dto.LearnerExamAnswer,
) (*dto.LearnerExamAnswer, error) {
	if in.Revision < 0 || in.Revision >= 2147483647 {
		return nil, invalid("答案或修订号无效")
	}
	var saved *dto.LearnerExamAnswer
	err := ExamAttemptService.withLearnerAttempt(s,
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

func (*examAttemptService) Submit(s *Scope, examID, attemptID string) error {
	return ExamAttemptService.withLearnerAttempt(s,
		examID,
		attemptID,
		func(tx *Scope, exam *model.Exam, attempt *model.ExamAttempt, now time.Time) error {
			if attempt.Status == enums.ExamAttemptStatusSubmitted {
				return nil
			}
			return ExamAttemptService.gradeLearnerExam(
				tx,
				exam,
				attempt,
				now,
				enums.ExamSubmitTypeManual,
			)
		},
	)
}

func (*examAttemptService) withLearnerAttempt(
	s *Scope,
	examID, attemptID string,
	fn func(*Scope, *model.Exam, *model.ExamAttempt, time.Time) error,
) error {
	return s.Tx(func(tx *Scope) error {
		e := tx.Q.Exam
		exam, err := ExamAttemptService.learnerExams(tx).Where(e.ID.Eq(examID)).First()
		if err != nil {
			return err
		}
		attempt, err := ExamAttemptService.lockLearnerAttempt(tx, examID, attemptID)
		if err != nil {
			return err
		}
		if exam.Integrity != nil && (s.ExamWindow == "" || s.ExamWindow != attempt.WindowKey) {
			return conflict("请在有效作答窗口继续考试")
		}
		now := time.Now()
		if err := ExamAttemptService.settleExpiredExam(tx, exam, attempt, now); err != nil {
			return err
		}
		return fn(tx, exam, attempt, now)
	})
}

func (*examAttemptService) settleExpiredExam(
	s *Scope,
	exam *model.Exam,
	attempt *model.ExamAttempt,
	now time.Time,
) error {
	if attempt.Status != enums.ExamAttemptStatusInProgress || now.Before(attempt.DeadlineAt) {
		return nil
	}
	return ExamAttemptService.gradeLearnerExam(
		s,
		exam,
		attempt,
		attempt.DeadlineAt,
		enums.ExamSubmitTypeTimeout,
	)
}

// The caller holds the attempt lock. Saving, submitting and timeouts share it.
func (*examAttemptService) gradeLearnerExam(
	s *Scope,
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
		return GradingService.submitAIExam(s, exam, attempt, submittedAt, kind, items)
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
		return CourseService.creditFinal(s, exam, attempt)
	}
	return err
}

func (*examAttemptService) createLearnerExamPaper(s *Scope, exam *model.Exam, number int) error {
	r, q := s.Q.ExamRule, s.Q.ExamSourceQuestion
	rule, err := r.Where(r.ExamID.Eq(exam.ID)).First()
	if err != nil {
		return err
	}
	sources, err := q.Where(q.ExamID.Eq(exam.ID)).Order(q.PaperItemPosition, q.ID).Find()
	if err != nil {
		return err
	}
	items, err := buildLearnerExamItems(rule, sources)
	if err != nil {
		return err
	}
	policy, err := examIntegrity(exam)
	if err != nil {
		return err
	}
	var code *string
	if policy != nil {
		if s.ExamWindow != "" {
			if _, err = httpx.ParseUUID(s.ExamWindow); err != nil {
				return err
			}
		}
		var b [6]byte
		crand.Read(b[:])
		code = ptr(hex.EncodeToString(b[:]))
		if err := shuffleExamItems(items, *policy); err != nil {
			return err
		}
	}
	total := 0
	for _, item := range items {
		if !exam.AIGrading && item.Points < 1 {
			return errExamPaper
		}
		total += item.Points
	}
	if len(items) == 0 || total != *exam.TotalScore {
		return errExamPaper
	}
	now := time.Now()
	if exam.EndAt != nil && !now.Before(*exam.EndAt) {
		return conflict("考试已截止")
	}
	paper := &model.ExamPaper{ExamID: exam.ID, UserID: s.User, GeneratedAt: now,
		QuestionCount: len(items), TotalScore: total}
	if err := s.Q.ExamPaper.Create(paper); err != nil {
		return err
	}
	for i, item := range items {
		item.ExamPaperID, item.Position, item.ExamRuleID = paper.ID, i+1, rule.ID
	}
	if err := s.Q.ExamPaperItem.CreateInBatches(items, 100); err != nil {
		return err
	}
	deadline := now.Add(time.Duration(*exam.DurationSeconds) * time.Second)
	if exam.EndAt != nil && exam.EndAt.Before(deadline) {
		deadline = *exam.EndAt
	}
	return s.Q.ExamAttempt.Create(&model.ExamAttempt{
		ExamID: exam.ID, UserID: s.User, ExamPaperID: paper.ID, AttemptNo: number,
		TraceCode: code, WindowKey: s.ExamWindow,
		StartedAt: now, DeadlineAt: deadline, Status: enums.ExamAttemptStatusInProgress,
	})
}

func shuffleExamItems(items []*model.ExamPaperItem, policy dto.ExamIntegrity) error {
	if policy.ShuffleQuestions {
		rand.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })
	}
	if !policy.ShuffleOptions {
		return nil
	}
	for _, item := range items {
		var content dto.ExamQuestionContent
		if err := json.Unmarshal([]byte(item.QuestionContent), &content); err != nil {
			return err
		}
		if !content.AllowShuffle {
			continue
		}
		opts := content.Options
		rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
		item.QuestionContent = examJSON(content)
	}
	return nil
}

func buildLearnerExamItems(
	rule *model.ExamRule,
	sources []*model.ExamSourceQuestion,
) ([]*model.ExamPaperItem, error) {
	var items []*model.ExamPaperItem
	if rule.RuleType == nil {
		return nil, errExamPaper
	}
	switch *rule.RuleType {
	case enums.ExamRuleTypeFixedPaper:
		for _, source := range sources {
			if source.PaperItemPoints == nil || *source.PaperItemPoints < 0 ||
				source.PaperItemPosition == nil {
				return nil, errExamPaper
			}
			items = append(items, &model.ExamPaperItem{SourceQuestionID: source.ID,
				Points: *source.PaperItemPoints, QuestionContent: source.QuestionContent})
		}
	case enums.ExamRuleTypeRandomRules:
		var config dto.ExamRuleConfig
		if err := json.Unmarshal([]byte(rule.Config), &config); err != nil {
			return nil, err
		}
		groupIndex := make(map[int]int, len(config.Groups))
		candidates := make([][]uint64, len(config.Groups))
		limits := make([]int, len(config.Groups))
		for i, group := range config.Groups {
			groupIndex[group.ID], limits[i] = i, group.QuestionCount
		}
		rand.Shuffle(
			len(sources),
			func(i, j int) { sources[i], sources[j] = sources[j], sources[i] },
		)
		for _, source := range sources {
			var matches []dto.ExamRuleMatch
			if err := json.Unmarshal([]byte(source.RuleMatches), &matches); err != nil {
				return nil, err
			}
			for _, match := range matches {
				if i, ok := groupIndex[match.GroupID]; ok {
					candidates[i] = append(candidates[i], source.ID)
				}
			}
		}
		owners, matched := matchExamGroups(candidates, limits)
		if !slices.Equal(matched, limits) {
			return nil, errExamPaper
		}
		byGroup := make([][]*model.ExamPaperItem, len(config.Groups))
		for _, source := range sources {
			if i, ok := owners[source.ID]; ok {
				group := config.Groups[i]
				byGroup[i] = append(byGroup[i], &model.ExamPaperItem{SourceQuestionID: source.ID,
					RuleGroupID: &group.ID, Points: group.PointsPerQuestion, QuestionContent: source.QuestionContent})
			}
		}
		for _, group := range byGroup {
			items = append(items, group...)
		}
	default:
		return nil, errExamPaper
	}
	return items, nil
}
