package courseware

import "testing"

func TestRules(t *testing.T) {
	s := Scene{
		Kind:  "sort",
		Title: "整理",
		Intro: "归类",
		Items: []Item{
			{Label: "甲", Detail: "A", Answer: "一"},
			{Label: "乙", Detail: "B", Answer: "二"},
		},
	}
	c := Content{
		Version: Version,
		Title:   "安全",
		Theme:   "night",
		Minutes: 5,
		Passing: 80,
		Scenes:  []Scene{s},
	}
	if err := c.Validate(); err != nil || len(c.Steps()) != 4 {
		t.Fatal(err)
	}
	for _, kind := range []string{"script", "desk", "inspect", "range", "dialog"} {
		c.Scenes[0].Kind = kind
		if c.Validate() == nil {
			t.Fatal(kind)
		}
	}
	if ValidDrawing([]Shape{{Path: "M2 1<script>", Color: "#123456"}}) ||
		ValidDrawing([]Shape{{Path: "M2 1", Color: "url(x)"}}) {
		t.Fatal("unsafe artwork")
	}
}
