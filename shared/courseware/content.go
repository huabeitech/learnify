// Package courseware is the versioned lesson and application formats.
package courseware

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"learnify/shared/agentapi"
)

var Key = agentapi.Key{Kind: "courseware.generate", Version: 1}

type Settings struct {
	Web          bool   `json:"web,omitempty"`
	Auto         bool   `json:"auto,omitempty"`
	Title        string `json:"title"`
	Prompt       string `json:"prompt"`
	Audience     string `json:"audience"`
	Minutes      int    `json:"minutes"`
	Theme        string `json:"theme"`
	Interactive  bool   `json:"interactive"`
	Images       bool   `json:"images"`
	SourceImages bool   `json:"sourceImages"`
	Strict       bool   `json:"strict"`
	Questions    int    `json:"questions"`
	Passing      int    `json:"passing"`
}
type Input struct {
	Course      *Content `json:"course,omitempty"`
	Focus       string   `json:"focus,omitempty"`
	History     []Turn   `json:"history,omitempty"`
	Settings    Settings `json:"settings"`
	Files       []string `json:"files"`
	Page        *Page    `json:"page,omitempty"`
	Instruction string   `json:"instruction,omitempty"`
}
type Update struct {
	Reply      string   `json:"reply,omitempty"`
	AnswerOnly bool     `json:"answerOnly,omitempty"`
	Stage      string   `json:"stage"`
	Progress   int      `json:"progress"`
	Content    *Content `json:"content,omitempty"`
}
type Content struct {
	App      *Application `json:"app,omitempty"`
	Warnings []string     `json:"warnings,omitempty"`
	Version  int          `json:"version"`
	Title    string       `json:"title"`
	Subtitle string       `json:"subtitle"`
	Theme    string       `json:"theme"`
	Minutes  int          `json:"minutes"`
	Passing  int          `json:"passing"`
	Cover    string       `json:"cover,omitempty"`
	Pages    []Page       `json:"pages"`
}
type Page struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Text   string `json:"text"`
	Image  string `json:"image,omitempty"`
	Source string `json:"source,omitempty"`
	Items  []Item `json:"items"`
}
type Item struct {
	Text     string `json:"text"`
	Feedback string `json:"feedback"`
	Correct  bool   `json:"correct"`
}

func fits(
	v string,
	n int,
) bool {
	return utf8.RuneCountInString(v) <= n && !strings.ContainsRune(v, 0)
}
func has(v string, n int) bool { return fits(v, n) && strings.TrimSpace(v) != "" }

func theme(
	v string,
) bool {
	return slices.Contains([]string{"tech", "business", "green", "safety"}, v)
}
func (s Settings) Validate() error {
	if !has(s.Title, 100) || !fits(s.Prompt, 3000) || !fits(s.Audience, 120) || s.Minutes < 5 ||
		s.Minutes > 30 ||
		(!theme(s.Theme) && s.Theme != "auto") ||
		s.Questions < 0 ||
		s.Questions > 20 ||
		s.Passing < 1 ||
		s.Passing > 100 {
		return errors.New("请检查主题、风格、时长（5–30 分钟）、题量（0–20）和通过分数")
	}
	return nil
}

func (p Page) Quiz() bool { return slices.Contains([]string{"single", "multiple", "boolean"}, p.Kind) }
func (p Page) Practice() bool {
	return slices.Contains([]string{"scenario", "judgment", "practice"}, p.Kind)
}
func (p Page) Validate() error {
	if !has(p.Title, 160) || !fits(p.Text, 1500) || !fits(p.Source, 500) || !fits(p.Image, 80) ||
		len(p.Items) > 8 {
		return errors.New("请检查标题、文字长度和选项数量")
	}
	n := len(p.Items)
	if p.Kind == "article" || p.Kind == "notice" {
		if !has(p.Text, 1500) || n != 0 {
			return errors.New("请输入正文，不需要选项")
		}
		return nil
	}
	if !p.Quiz() && !p.Practice() &&
		!slices.Contains(
			[]string{"goals", "cards", "steps", "compare", "summary", "hotspot", "flip"},
			p.Kind,
		) {
		return errors.New("不支持的页面类型")
	}
	if n == 0 {
		return errors.New("请添加内容项")
	}
	if (p.Kind == "boolean" || p.Kind == "judgment" || p.Kind == "compare") && n != 2 {
		return errors.New("该页面需要两项内容")
	}
	correct := 0
	seen := map[string]bool{}
	for _, v := range p.Items {
		k := strings.TrimSpace(v.Text)
		if seen[k] || !has(k, 300) || !has(v.Feedback, 600) {
			return errors.New("请填写不重复的内容及对应说明或解析")
		}
		seen[k] = true
		if v.Correct {
			correct++
		}
	}
	if p.Quiz() || p.Practice() {
		if n < 2 || correct < 1 || p.Kind != "multiple" && correct != 1 ||
			p.Kind == "multiple" && correct < 2 {
			return errors.New("至少两个选项，单选或判断须有一个正确答案，多选至少两个")
		}
	}
	return nil
}
func (c Content) Questions() int {
	n := 0
	for _, p := range c.Pages {
		if p.Quiz() {
			n++
		}
	}
	return n
}
func (c Content) Validate() error {
	if c.App != nil || c.Version == 2 {
		return c.validateApp()
	}
	if c.Version != 1 || !has(c.Title, 100) || !fits(c.Subtitle, 300) || !fits(c.Cover, 80) ||
		!theme(c.Theme) ||
		c.Minutes < 5 ||
		c.Minutes > 30 ||
		c.Passing < 1 ||
		c.Passing > 100 ||
		len(c.Pages) < 1 ||
		len(c.Pages) > 40 ||
		c.Questions() > 20 ||
		c.Questions() == len(c.Pages) {
		return errors.New("请检查课件标题、主题和页数（至少一个教学页，最多 40 页，其中测验最多 20 题）")
	}
	seen := map[string]bool{}
	for i, p := range c.Pages {
		if !has(p.ID, 64) || seen[p.ID] {
			return errors.New("页面编号缺失或重复")
		}
		seen[p.ID] = true
		if err := p.Validate(); err != nil {
			return fmt.Errorf("第 %d 页：%w", i+1, err)
		}
	}
	return nil
}
func (c *Content) Images() []*string {
	refs := []*string{&c.Cover}
	for i := range c.Pages {
		refs = append(refs, &c.Pages[i].Image)
	}
	return refs
}

type Turn struct {
	Prompt   string `json:"prompt"`
	Reply    string `json:"reply"`
	Revision int    `json:"revision"`
}
