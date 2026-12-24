package questiongen

import "testing"

func TestFocusedQuestion(t *testing.T) {
	q := Item{
		Key:     "a",
		Kind:    "single_choice",
		Stem:    "选一项",
		Options: []string{"甲", "乙"},
		Correct: []int{1},
		Points:  1,
	}
	other := q
	other.Key = "b"
	in := Input{Focus: "a", Items: []Item{q, other}}
	for _, r := range []Result{{Mode: "answer", Reply: "请澄清"}, {Mode: "edit", Items: []Item{q}}} {
		if err := r.Validate(in); err != nil {
			t.Fatal(err)
		}
	}
	for _, r := range []Result{{Mode: "edit", Items: []Item{other}}, {Mode: "edit", Items: []Item{q, other}}, {Mode: "replace", Items: []Item{q}}, {Mode: "append", Items: []Item{q}}} {
		if r.Validate(in) == nil {
			t.Fatalf("accepted out-of-scope edit: %+v", r)
		}
	}
}

func TestQuestionAnswersAndEvidence(t *testing.T) {
	q := Item{
		Kind:    "multiple_choice",
		Stem:    "选多项",
		Options: []string{"甲", "乙", "丙"},
		Correct: []int{2, 3},
		Points:  1,
		Source:  1,
		Quote:   "原文",
	}
	if q.Validate() != nil || !q.HasEvidence([]Source{{Text: "资料原文"}}) ||
		q.HasEvidence([]Source{{Text: "无关"}}) {
		t.Fatal(q)
	}
	for _, ans := range [][]int{{1}, {1, 1}, {0, 2}, {1, 4}} {
		q.Correct = ans
		if q.Validate() == nil {
			t.Fatal(ans)
		}
	}
}
