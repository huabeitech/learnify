package courseware

import (
	"errors"
	"strings"

	"learnify/shared/agentapi"
)

// WebKey keeps application projects off workers that only understand pages.
var WebKey = agentapi.Key{Kind: Key.Kind, Version: 2}

// Application is a virtual three-file project. Script runs in a dedicated
// worker and receives state and actions only. Test is a successful user path.
type Application struct {
	HTML   string   `json:"html"`
	CSS    string   `json:"css"`
	Script string   `json:"script"`
	Test   []string `json:"test"`
}

func (c Content) validateApp() error {
	a := c.App
	if c.Version != 2 || a == nil || len(c.Pages) != 0 || c.Cover != "" || !has(c.Title, 100) ||
		!fits(c.Subtitle, 300) ||
		c.Minutes < 1 ||
		c.Minutes > 120 ||
		c.Passing < 1 ||
		c.Passing > 100 {
		return errors.New("请检查应用标题、时长和通过分数")
	}
	if !has(a.CSS, 60000) || !has(a.Script, 120000) || !fits(a.HTML, 60000) ||
		len(a.HTML)+len(a.CSS)+len(a.Script) > 240000 ||
		!strings.Contains(a.Script, "render") ||
		!strings.Contains(a.Script, "act") {
		return errors.New("请提供完整的样式、render 和 act 函数，项目总大小不超过 240 KB")
	}
	if len(a.Test) == 0 || len(a.Test) > 60 {
		return errors.New("请提供 1 到 60 步试学路径")
	}
	for _, step := range a.Test {
		if !has(step, 160) {
			return errors.New("试学操作无效")
		}
	}
	return nil
}
