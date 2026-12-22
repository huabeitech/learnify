package training

import (
	crand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"math/rand/v2"
	"slices"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
)

func (s *Service) createLearnerExamPaper(exam *model.Exam, number int) error {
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
