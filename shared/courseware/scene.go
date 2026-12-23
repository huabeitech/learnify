package courseware

import (
	"bytes"
	"errors"
	"fmt"
	"image/jpeg"
	"regexp"
	"strconv"
	"strings"
)

// The author supplies content only. Runtime controls, scores and checks are derived.
type Scene struct {
	Kind    string  `json:"kind"`
	Title   string  `json:"title"`
	Intro   string  `json:"intro"`
	Items   []Item  `json:"items"`
	Art     string  `json:"art,omitempty"`
	Drawing []Shape `json:"drawing,omitempty"`
	Image   []byte  `json:"image,omitempty"`
}
type Item struct {
	Label  string `json:"label"`
	Detail string `json:"detail"`
	Answer string `json:"answer,omitempty"`
	Other  string `json:"other,omitempty"`
}

// Absolute SVG paths in a 240 × 160 canvas. No markup, URLs, CSS or event attributes.
type Shape struct {
	Path  string `json:"path"`
	Color string `json:"color"`
}

var pathData = regexp.MustCompile(`^M[0-9., MmLlQqTtCcSsVvHhZz-]{2,480}$`)
var paint = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

func ValidDrawing(shapes []Shape) bool {
	if len(shapes) > 24 {
		return false
	}
	for _, v := range shapes {
		if !paint.MatchString(v.Color) || !pathData.MatchString(v.Path) {
			return false
		}
	}
	return true
}

const Version = 3

func Theme(t string) bool {
	switch t {
	case "ocean", "jade", "sunset", "iris", "ink", "sand", "rose", "night":
		return true
	}
	return false
}
func (c Content) Validate() error {
	if c.Version != Version || !Theme(c.Theme) || !has(c.Title, 100) || !fits(c.Subtitle, 300) ||
		c.Minutes < 1 ||
		c.Minutes > 120 ||
		c.Passing < 1 ||
		c.Passing > 100 ||
		len(c.Scenes) < 1 ||
		len(c.Scenes) > 12 {
		return errors.New("课件需要标题、主题和 1 至 12 个任务，请检查时长和通过分数")
	}
	images := 0
	for i, s := range c.Scenes {
		if e := s.validate(); e != nil {
			return fmt.Errorf("任务 %d：%w", i+1, e)
		}
		if len(s.Image) > 0 {
			images++
		}
	}
	if images > 3 {
		return errors.New("每份课件最多使用三张生成图片")
	}
	return nil
}
func (s Scene) validate() error {
	n := len(s.Items)
	if !has(s.Title, 80) || !has(s.Intro, 360) || !fits(s.Art, 260) || !ValidDrawing(s.Drawing) ||
		n < 1 ||
		n > 8 {
		return errors.New("请检查任务标题、说明、插画及 1 至 8 个互动项")
	}
	if len(s.Image) > 0 {
		info, err := jpeg.DecodeConfig(bytes.NewReader(s.Image))
		if err != nil || len(s.Image) > 112<<10 || info.Width > 1024 || info.Height > 1024 {
			return errors.New("插画无效或过大")
		}
	}
	switch s.Kind {
	case "inspect":
		if n != 4 {
			return errors.New("办公室巡查需要四处隐患")
		}
	case "desk", "mail":
		if n != 3 {
			return errors.New("工位或邮件练习需要三项")
		}
	case "sort", "match", "order":
		if n < 2 {
			return errors.New("排序、配对和分类至少需要两项")
		}
	case "dialog", "quiz", "cards", "compare", "checklist", "range":
	default:
		return errors.New("未知互动类型")
	}
	labels := map[string]bool{}
	groups := map[string]bool{}
	for idx, v := range s.Items {
		if !has(v.Detail, 360) {
			return fmt.Errorf("第%d项需要detail反馈说明，最多360字", idx+1)
		}
		if !has(v.Label, 160) || !fits(v.Answer, 160) || !fits(v.Other, 160) ||
			labels[strings.TrimSpace(v.Label)] {
			return errors.New("请提供不重复的内容和反馈")
		}
		labels[strings.TrimSpace(v.Label)] = true
		switch s.Kind {
		case "quiz", "dialog", "compare":
			if !has(v.Answer, 160) || !has(v.Other, 160) ||
				strings.TrimSpace(v.Answer) == strings.TrimSpace(v.Other) {
				return errors.New("每项需要两个不同的回应")
			}
		case "sort", "match":
			if !has(v.Answer, 80) {
				return errors.New("缺少分类或配对内容")
			}
			groups[v.Answer] = true
		case "range":
			x, e := strconv.Atoi(v.Answer)
			if e != nil || x < 0 || x > 100 || strconv.Itoa(x) != v.Answer {
				return errors.New("滑块目标必须是 0 到 100 的整数字符串")
			}
		}
	}
	if s.Kind == "sort" && len(groups) < 2 || s.Kind == "match" && len(groups) != n {
		return errors.New("至少两个分类，配对须一一对应")
	}
	return nil
}

// Steps matches the component controls, including navigation between tasks.
func (c Content) Steps() []string {
	var out []string
	for i, s := range c.Scenes {
		if i > 0 {
			out = append(out, "next")
		}
		for j, item := range s.Items {
			id := strconv.Itoa(j)
			switch s.Kind {
			case "dialog", "quiz", "compare":
				out = append(out, "choice"+strconv.Itoa((i+j+1)%2))
			case "match", "sort":
				out = append(out, "pick"+id, "group"+strconv.Itoa(group(s.Items, item.Answer)))
			case "range":
				out = append(out, "value="+item.Answer, "confirm")
			default:
				out = append(out, "pick"+id)
			}
		}
	}
	return out
}
func group(items []Item, name string) int {
	for i, v := range items {
		if v.Answer == name {
			return i
		}
	}
	return -1
}
