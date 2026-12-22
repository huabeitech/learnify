package courseware

import "testing"

func TestValidateCourse(t *testing.T) {
	q := Page{
		ID:    "q",
		Kind:  "single",
		Title: "选择",
		Items: []Item{{"甲", "说明", true}, {"乙", "说明", false}},
	}
	c := Content{
		Version: 1,
		Title:   "培训",
		Theme:   "tech",
		Minutes: 5,
		Passing: 80,
		Pages:   []Page{{ID: "p", Kind: "article", Title: "介绍", Text: "正文"}, q},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Page){
		func(p *Page) { p.ID = "p" }, func(p *Page) { p.Kind = "multiple" }, func(p *Page) { p.Kind = "script" }, func(p *Page) { p.Items = nil },
	} {
		c.Pages[1] = q
		change(&c.Pages[1])
		if c.Validate() == nil {
			t.Fatalf("unexpected valid page: %+v", c.Pages[1])
		}
	}
}
