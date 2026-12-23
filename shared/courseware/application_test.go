package courseware

import (
	"strings"
	"testing"
)

func TestApplication(t *testing.T) {
	c := Content{
		Version: 2,
		Title:   "摄影实验室",
		Minutes: 10,
		Passing: 80,
		App: &Application{
			CSS:    "p{}",
			Script: "function render(){}function act(){}",
			Test:   []string{"ev=1", "shoot"},
		},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*Content){
		func(v *Content) { v.Version = 1 },
		func(v *Content) { v.Pages = []Page{{ID: "a"}} },
		func(v *Content) { v.App.Test = nil },
		func(v *Content) { v.App.Script = strings.Repeat("render act ", 13000) },
		func(v *Content) { v.App = nil },
	} {
		next := c
		app := *c.App
		next.App = &app
		change(&next)
		if next.Validate() == nil {
			t.Fatal("invalid application accepted")
		}
	}
}
