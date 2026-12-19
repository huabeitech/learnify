// Package examgrading defines the per-question contract, without account or exam identifiers.
package examgrading

import (
	"errors"
	"slices"
	"strings"

	"learnify/shared/agentapi"
	"learnify/shared/question/answers"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

var Key = agentapi.Key{Kind: "exam_grading", Version: 1}

type Input struct {
	Kind        qkind.QuestionKind                  `json:"kind"`
	Stem        questioncontent.Document            `json:"stem"`
	Options     map[uint64]questioncontent.Document `json:"options,omitempty"`
	Known       answers.Key                         `json:"known"`
	Notes       questioncontent.Document            `json:"notes,omitempty"`
	Explanation questioncontent.Document            `json:"explanation,omitempty"`
	BlankIDs    []string                            `json:"blankIds,omitempty"`
	// A nil response means solve independently. A grading request contains one answer only.
	Response    *answers.Response `json:"response,omitempty"`
	Rubric      string            `json:"rubric,omitempty"`
	Points      int               `json:"points,omitempty"`
	Images      map[string]string `json:"images,omitempty"`
	Unavailable bool              `json:"unavailable,omitempty"`
	Completed   bool              `json:"completed,omitempty"`
}

type Result struct {
	Review    string                `json:"review,omitempty"`
	OptionIDs []uint64              `json:"optionIds,omitempty"`
	Blanks    answers.BlankSettings `json:"blanks,omitempty"`
	Rubric    string                `json:"rubric,omitempty"`
	Correct   *bool                 `json:"correct,omitempty"`
	Score     *int                  `json:"score,omitempty"`
	Comment   string                `json:"comment,omitempty"`
}

var ErrInvalid = errors.New("批卷结果与题目或评分规则不符")

func (r Result) Validate(in Input) error {
	if len(r.Review) > 600 || len(r.Comment) > 3000 || len(r.Rubric) > 16000 ||
		strings.ContainsRune(r.Review+r.Comment+r.Rubric, 0) {
		return ErrInvalid
	}
	if r.Review != "" {
		if strings.TrimSpace(r.Review) == "" || r.Comment != "" {
			return ErrInvalid
		}
		if r.Score != nil || r.Correct != nil || len(r.OptionIDs)+len(r.Blanks) > 0 ||
			r.Rubric != "" {
			return ErrInvalid
		}
		return nil
	}
	if in.Response != nil {
		if r.Correct == nil || strings.TrimSpace(r.Comment) == "" ||
			len(r.OptionIDs)+len(r.Blanks) > 0 ||
			r.Rubric != "" {
			return ErrInvalid
		}
		if in.Points == 0 {
			if r.Score != nil {
				return ErrInvalid
			}
		} else if r.Score == nil || *r.Score < 0 || *r.Score > in.Points || *r.Correct != (*r.Score == in.Points) || (in.Kind != qkind.QuestionKindEssay && *r.Score != 0 && *r.Score != in.Points) {
			return ErrInvalid
		}
		return nil
	}
	if r.Correct != nil || r.Score != nil || r.Comment != "" {
		return ErrInvalid
	}
	switch in.Kind {
	case qkind.QuestionKindEssay:
		if strings.TrimSpace(r.Rubric) == "" || len(r.OptionIDs)+len(r.Blanks) > 0 {
			return ErrInvalid
		}
	case qkind.QuestionKindFillBlank:
		if len(r.Blanks) != len(in.BlankIDs) || len(r.OptionIDs) > 0 {
			return ErrInvalid
		}
		for _, id := range in.BlankIDs {
			b, ok := r.Blanks[id]
			if !ok || strings.TrimSpace(b.Answer) == "" || len(b.Alternatives) > 30 ||
				strings.ContainsRune(b.Answer, 0) {
				return ErrInvalid
			}
			for _, alt := range b.Alternatives {
				if strings.TrimSpace(alt) == "" || strings.ContainsRune(alt, 0) {
					return ErrInvalid
				}
			}
			if k := in.Known.Blanks[id]; k.Answer != "" && k.Answer != b.Answer {
				return ErrInvalid
			}
		}
	default:
		if r.Rubric != "" || len(r.Blanks) != 0 ||
			(in.Kind == qkind.QuestionKindMultipleChoice && len(r.OptionIDs) < 2) ||
			(in.Kind != qkind.QuestionKindMultipleChoice && len(r.OptionIDs) != 1) {
			return ErrInvalid
		}
		for i, id := range r.OptionIDs {
			if _, ok := in.Options[id]; !ok || slices.Contains(r.OptionIDs[:i], id) {
				return ErrInvalid
			}
		}
	}
	return nil
}
