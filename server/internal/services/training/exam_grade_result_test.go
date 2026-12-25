package training

import (
	"testing"

	"learnify/shared/question/answers"
	qkind "learnify/shared/question/enums"
)

func TestGradeScoreContract(t *testing.T) {
	in := gradeInput{
		Kind:     qkind.QuestionKindEssay,
		Response: &answers.Response{Text: ptr("答")},
		Points:   10,
	}
	mark := gradeResult{Correct: ptr(false), Score: ptr(6), Comment: "部分正确"}
	if mark.validate(in) != nil {
		t.Fatal("partial essay credit rejected")
	}
	for _, score := range []int{-1, 10, 11} {
		invalid := mark
		invalid.Score = &score
		if invalid.validate(in) == nil {
			t.Fatal("accepted inconsistent score", score)
		}
	}
	in.Kind = qkind.QuestionKindFillBlank
	if mark.validate(in) == nil {
		t.Fatal("partial credit on an objective question")
	}
	in.Points = 0
	if mark.validate(in) == nil {
		t.Fatal("unscored item received points")
	}
	mark.Score = nil
	if mark.validate(in) != nil {
		t.Fatal("unscored mark rejected")
	}
	mark.Review = "需核实"
	if mark.validate(in) == nil {
		t.Fatal("manual review cannot include a mark")
	}
}

func TestGradeFillBlankPreservesTeacherKey(t *testing.T) {
	in := gradeInput{Kind: qkind.QuestionKindFillBlank, BlankIDs: []string{"a", "b"},
		Known: answers.Key{
			Blanks: answers.BlankSettings{"a": {Answer: "一", Alternatives: []string{"1"}}},
		}}
	r := gradeResult{Blanks: answers.BlankSettings{"a": {Answer: "一"}, "b": {Answer: "二"}}}
	if r.validate(in) != nil {
		t.Fatal("valid key rejected")
	}
	merged := r.merge(in.Known)
	if len(in.Known.Blanks) != 1 || len(merged.Blanks["a"].Alternatives) != 1 ||
		merged.Blanks["b"].Answer != "二" {
		t.Fatal(merged, in.Known)
	}
	r.Blanks["a"] = answers.BlankSetting{Answer: "三"}
	if r.validate(in) == nil {
		t.Fatal("replaced teacher answer")
	}
	delete(r.Blanks, "a")
	if r.validate(in) == nil {
		t.Fatal("accepted incomplete key")
	}
}
