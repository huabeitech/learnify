package training

import (
	"slices"
	"strings"

	"learnify/server/internal/services/aitask"
	"learnify/shared/question/answers"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"
)

// No identity, exam ID or other answers cross the model boundary.
type gradeInput struct {
	Kind        qkind.QuestionKind                  `json:"kind"`
	Stem        questioncontent.Document            `json:"stem"`
	Options     map[uint64]questioncontent.Document `json:"options,omitempty"`
	Known       answers.Key                         `json:"known"`
	Notes       questioncontent.Document            `json:"notes,omitempty"`
	Explanation questioncontent.Document            `json:"explanation,omitempty"`
	BlankIDs    []string                            `json:"blankIds,omitempty"`
	// A nil response means solve independently. A grading request contains one answer only.
	Response  *answers.Response `json:"response,omitempty"`
	Rubric    string            `json:"rubric,omitempty"`
	Points    int               `json:"points,omitempty"`
	Candidate *gradeResult      `json:"candidate,omitempty"`
}

type gradeResult struct {
	Review    string                `json:"review,omitempty"`
	OptionIDs []uint64              `json:"optionIds,omitempty"`
	Blanks    answers.BlankSettings `json:"blanks,omitempty"`
	Rubric    string                `json:"rubric,omitempty"`
	Correct   *bool                 `json:"correct,omitempty"`
	Score     *int                  `json:"score,omitempty"`
	Comment   string                `json:"comment,omitempty"`
}

const (
	maxReviewBytes       = 600
	maxCommentBytes      = 3000
	maxRubricBytes       = 16000
	maxBlankAlternatives = 30
)

func (r gradeResult) validate(in gradeInput) error {
	if len(r.Review) > maxReviewBytes || len(r.Comment) > maxCommentBytes ||
		len(r.Rubric) > maxRubricBytes ||
		strings.ContainsRune(r.Review+r.Comment+r.Rubric, 0) {
		return aitask.ErrConflict
	}
	hasKey := len(r.OptionIDs)+len(r.Blanks) > 0 || r.Rubric != ""
	hasMark := r.Correct != nil || r.Score != nil || r.Comment != ""
	switch {
	case r.Review != "":
		if strings.TrimSpace(r.Review) == "" || hasKey || hasMark {
			return aitask.ErrConflict
		}
		return nil
	case in.Response != nil:
		if hasKey || r.Correct == nil || strings.TrimSpace(r.Comment) == "" {
			return aitask.ErrConflict
		}
		return r.validateScore(in)
	case hasMark:
		return aitask.ErrConflict
	default:
		return r.validateSolution(in)
	}
}

func (r gradeResult) validateScore(in gradeInput) error {
	if in.Points == 0 {
		if r.Score != nil {
			return aitask.ErrConflict
		}
		return nil
	}
	if r.Score == nil || *r.Score < 0 || *r.Score > in.Points ||
		*r.Correct != (*r.Score == in.Points) {
		return aitask.ErrConflict
	}
	if in.Kind != qkind.QuestionKindEssay && *r.Score != 0 && *r.Score != in.Points {
		return aitask.ErrConflict
	}
	return nil
}

func (r gradeResult) validateSolution(in gradeInput) error {
	switch in.Kind {
	case qkind.QuestionKindEssay:
		if strings.TrimSpace(r.Rubric) == "" || len(r.OptionIDs)+len(r.Blanks) > 0 {
			return aitask.ErrConflict
		}
	case qkind.QuestionKindFillBlank:
		if len(r.Blanks) != len(in.BlankIDs) || len(r.OptionIDs) > 0 {
			return aitask.ErrConflict
		}
		for _, id := range in.BlankIDs {
			b, ok := r.Blanks[id]
			if !ok || strings.TrimSpace(b.Answer) == "" ||
				len(b.Alternatives) > maxBlankAlternatives ||
				strings.ContainsRune(b.Answer, 0) {
				return aitask.ErrConflict
			}
			for _, alt := range b.Alternatives {
				if strings.TrimSpace(alt) == "" || strings.ContainsRune(alt, 0) {
					return aitask.ErrConflict
				}
			}
			if k := in.Known.Blanks[id]; k.Answer != "" && k.Answer != b.Answer {
				return aitask.ErrConflict
			}
		}
	default:
		if r.Rubric != "" || len(r.Blanks) != 0 ||
			(in.Kind == qkind.QuestionKindMultipleChoice && len(r.OptionIDs) < 2) ||
			(in.Kind != qkind.QuestionKindMultipleChoice && len(r.OptionIDs) != 1) {
			return aitask.ErrConflict
		}
		for i, id := range r.OptionIDs {
			if _, ok := in.Options[id]; !ok || slices.Contains(r.OptionIDs[:i], id) {
				return aitask.ErrConflict
			}
		}
	}
	return nil
}
