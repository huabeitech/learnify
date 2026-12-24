package courseware

import (
	"slices"
	"testing"
)

func TestScene(t *testing.T) {
	q := &Choice{
		Question: "怎么办",
		Options:  []Option{{Text: "甲", Feedback: "理由"}, {Text: "乙", Correct: true, Feedback: "理由"}},
	}
	scene := Scene{
		ID:     "s1",
		Title:  "标题",
		Goal:   "目标",
		Blocks: []Block{{ID: "b1", Text: "案例"}, {ID: "b2", Choice: q}},
	}
	c := Content{
		Version: Version,
		Theme:   "ocean",
		Title:   "课程",
		Minutes: 8,
		Passing: 80,
		Scenes:  []Scene{scene},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(c.Steps(), []string{"b2.choice1", "next"}) {
		t.Fatal(c.Steps())
	}
	c.Scenes = append(c.Scenes, scene)
	if c.Validate() == nil {
		t.Fatal("duplicate scene")
	}
	c.Scenes = c.Scenes[:1]
	q.Options[0].Correct = true
	if c.Validate() == nil {
		t.Fatal("ambiguous answer")
	}
	for _, b := range []Block{
		{ID: "b", Text: "正文", Note: "冲突"},
		{ID: "b", Table: &Table{Headers: []string{"a", "b"}, Rows: [][]string{{"a"}}}},
		{ID: "b", Order: []Point{{"a", "b"}, {"a", "c"}}},
		{ID: "b", Match: []Pair{{"甲", "A", "a"}, {"乙", "A", "b"}}},
		{ID: "b"},
	} {
		if b.Validate() == nil {
			t.Fatalf("accepted %+v", b)
		}
	}
}
