// Package questiongen defines the interchange format of the question studio.
// Only the server can assign item keys and change adoption or publication state.
package questiongen

import (
	"errors"
	"strings"

	"learnify/shared/question/answers"
	kind "learnify/shared/question/enums"
)

type Item struct {
	Key         string                 `json:"key,omitempty"`
	Kind        kind.QuestionKind      `json:"kind"`
	Stem        string                 `json:"stem"`
	Options     []string               `json:"options,omitempty"`
	Correct     []int                  `json:"correct,omitempty"` // One-based positions, never database IDs.
	Blanks      []answers.BlankSetting `json:"blanks,omitempty"`
	Reference   string                 `json:"reference,omitempty"`
	Grading     string                 `json:"grading,omitempty"`
	Explanation string                 `json:"explanation"`
	Points      int                    `json:"points"`
	Topic       string                 `json:"topic,omitempty"`
	Source      int                    `json:"source,omitempty"`
	Page        int                    `json:"page,omitempty"`
	Quote       string                 `json:"quote,omitempty"`
	Issue       string                 `json:"issue,omitempty"`
	Manual      bool                   `json:"manual,omitempty"`
	Excluded    bool                   `json:"excluded,omitempty"`
}

func (q Item) Validate() error {
	if strings.TrimSpace(q.Stem) == "" || q.Points < 1 || q.Points > int(kind.QuestionPointsMax) ||
		!kind.IsValidQuestionKind(string(q.Kind)) {
		return errors.New("请检查题干、题型与分值")
	}
	if (q.Kind == kind.QuestionKindEssay || q.Kind == kind.QuestionKindFillBlank) &&
		(len(q.Options) > 0 || len(q.Correct) > 0) ||
		q.Kind != kind.QuestionKindFillBlank && len(q.Blanks) > 0 ||
		q.Kind != kind.QuestionKindEssay && (q.Reference != "" || q.Grading != "") {
		return errors.New("题型与答案格式不一致")
	}
	switch q.Kind {
	case kind.QuestionKindEssay:
		if strings.TrimSpace(q.Reference) == "" || strings.TrimSpace(q.Grading) == "" {
			return errors.New("请填写参考答案和评分说明")
		}
	case kind.QuestionKindFillBlank:
		if len(q.Blanks) == 0 || strings.Count(q.Stem, "____") != len(q.Blanks) {
			return errors.New("请用四个下划线表示每个空，空数须与答案一致")
		}
		for _, b := range q.Blanks {
			if strings.TrimSpace(b.Answer) == "" {
				return errors.New("请填写每空的标准答案")
			}
		}
	default:
		if len(q.Options) < 2 || len(q.Options) > 26 || len(q.Correct) == 0 {
			return errors.New("请检查选项和答案")
		}
		if q.Kind == kind.QuestionKindTrueFalse &&
			(len(q.Options) != 2 || q.Options[0] != "正确" || q.Options[1] != "错误") {
			return errors.New("判断题选项必须依次为正确、错误")
		}
		if (q.Kind == kind.QuestionKindMultipleChoice) != (len(q.Correct) > 1) {
			return errors.New("请检查正确选项数量")
		}
		seen := map[int]bool{}
		for _, n := range q.Correct {
			if n < 1 || n > len(q.Options) || seen[n] {
				return errors.New("正确答案无效")
			}
			seen[n] = true
		}
		opts := map[string]bool{}
		for _, v := range q.Options {
			v = strings.TrimSpace(v)
			if v == "" || opts[v] {
				return errors.New("选项为空或重复")
			}
			opts[v] = true
		}
	}
	return nil
}
