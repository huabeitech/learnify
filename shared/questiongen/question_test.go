package questiongen

import "testing"

func TestQuestionAnswers(t *testing.T) {
	q := Item{
		Kind:    "multiple_choice",
		Stem:    "选多项",
		Options: []string{"甲", "乙", "丙"},
		Correct: []int{2, 3},
		Points:  1,
		Source:  1,
		Quote:   "原文",
	}
	if q.Validate() != nil {
		t.Fatal(q)
	}
	for _, ans := range [][]int{{1}, {1, 1}, {0, 2}, {1, 4}} {
		q.Correct = ans
		if q.Validate() == nil {
			t.Fatal(ans)
		}
	}
}
