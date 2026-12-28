package services

import (
	"slices"
	"strings"

	"learnify/server/internal/pkg/dto"
)

func (v studioDraft) previewQuestions() []dto.Question {
	rows := make([]dto.Question, len(v.Items))
	for i, item := range v.Items {
		q, edited := v.Edits[item.Key]
		if !edited {
			q = studioQuestion(item)
			for j := range q.Options {
				q.Options[j].ID, q.Options[j].ClientID = q.Options[j].ClientID, 0
			}
		}
		rows[i] = q
	}
	return rows
}

func normalizeBlankSettings(ids []string, key *dto.AnswerKey) error {
	if len(ids) == 0 {
		return invalid("请在题干中插入至少一个空位")
	}
	// Keep every stem ID, including blanks without a key, so learner responses
	// can be checked against the stem even when no answers are provided.
	if key.Blanks == nil {
		key.Blanks = make(dto.BlankSettings, len(ids))
	}
	settings := key.Blanks
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return invalid("题干空位 ID 重复")
		}
		seen[id] = true
		setting := settings[id]
		setting.Answer = strings.TrimSpace(setting.Answer)
		unique := map[string]bool{setting.Answer: true}
		alternatives := make([]string, 0, len(setting.Alternatives))
		for _, text := range setting.Alternatives {
			text = strings.TrimSpace(text)
			if text != "" && !unique[text] {
				alternatives = append(alternatives, text)
				unique[text] = true
			}
		}
		setting.Alternatives = alternatives
		settings[id] = setting
	}
	if len(settings) != len(ids) {
		return invalid("填空答案与题干中的空位不一致")
	}
	return nil
}

func validateBlankResponses(settings dto.BlankSettings, responses map[string]string) error {
	for id := range responses {
		if _, ok := settings[id]; !ok {
			return invalid("提交的空位不存在")
		}
	}
	return nil
}

func hasBlankResponse(responses map[string]string) bool {
	for _, value := range responses {
		if strings.TrimSpace(value) != "" {
			return true
		}
	}
	return false
}

func blankAnswersCorrect(settings dto.BlankSettings, responses map[string]string) bool {
	for id, setting := range settings {
		answer := strings.TrimSpace(responses[id])
		if answer == "" ||
			(answer != setting.Answer && !slices.Contains(setting.Alternatives, answer)) {
			return false
		}
	}
	return len(settings) > 0
}
