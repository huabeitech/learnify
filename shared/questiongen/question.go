// Package questiongen defines the interchange format of the question studio.
// Only the server can assign item keys and change adoption or publication state.
package questiongen

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"learnify/shared/agentapi"
	"learnify/shared/question/answers"
	kind "learnify/shared/question/enums"
)

var Key = agentapi.Key{Kind: "question.generate", Version: 1}

type Source struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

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
	Quote       string                 `json:"quote,omitempty"`
	Issue       string                 `json:"issue,omitempty"`
	Manual      bool                   `json:"manual,omitempty"`
	Excluded    bool                   `json:"excluded,omitempty"`
}

type Input struct {
	Prompt      string   `json:"prompt"`
	Focus       string   `json:"focus,omitempty"`
	Files       []string `json:"files,omitempty"`
	Sources     []Source `json:"sources,omitempty"`
	Items       []Item   `json:"items,omitempty"`
	History     []string `json:"history,omitempty"`
	Revision    int      `json:"revision"`
	CourseBased bool     `json:"courseBased,omitempty"`
}

type Result struct {
	Reply   string   `json:"reply"`
	Title   string   `json:"title"`
	Mode    string   `json:"mode"`
	Items   []Item   `json:"items"`
	Sources []Source `json:"sources,omitempty"`
}

func (q Item) Validate() error {
	if strings.TrimSpace(q.Stem) == "" || q.Points < 1 || q.Points > 100000 ||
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

func (r Result) Validate(in Input) error {
	size := 0
	for _, s := range r.Sources {
		size += utf8.RuneCountInString(s.Text)
	}
	if len(r.Sources) != len(in.Sources)+len(in.Files) || size > 50000 || len(r.Sources) > 5 {
		return errors.New("请检查参考资料数量和长度")
	}
	for i, s := range in.Sources {
		if s != r.Sources[i] {
			return errors.New("原始依据不可修改")
		}
	}
	if r.Mode == "answer" && len(r.Items) == 0 && strings.TrimSpace(r.Reply) != "" {
		return nil
	}
	if len(r.Items) == 0 || len(r.Items) > 100 {
		return errors.New("请生成 1 到 100 道题")
	}
	if in.Focus != "" && (len(r.Items) != 1 || r.Mode != "edit" || r.Items[0].Key != in.Focus) {
		return errors.New("只修改引用题目，保留其 key")
	}
	switch r.Mode {
	case "append":
		if len(in.Items)+len(r.Items) > 100 {
			return errors.New("每卷最多 100 题")
		}
	case "replace":
	case "edit":
		keys := map[string]bool{}
		for _, q := range in.Items {
			keys[q.Key] = true
		}
		for _, q := range r.Items {
			if !keys[q.Key] {
				return errors.New("请返回未重复的原题 key")
			}
			delete(keys, q.Key)
		}
	default:
		return errors.New("不支持的操作")
	}
	for i, q := range r.Items {
		if e := q.Validate(); e != nil {
			return fmt.Errorf("第%d题：%w", i+1, e)
		}
	}
	return nil
}

func (q Item) HasEvidence(s []Source) bool {
	return q.Source > 0 && q.Source <= len(s) && strings.TrimSpace(q.Quote) != "" &&
		strings.Contains(s[q.Source-1].Text, q.Quote)
}
