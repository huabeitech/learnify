package courseware

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Exactly one payload per block. Lists are ordered pairs of a heading and
// explanation; only the presentation differs between cards and a timeline.
type Block struct {
	ID     string      `json:"id"`
	Text   string      `json:"text,omitempty"`
	Note   string      `json:"note,omitempty"`
	Steps  []Point     `json:"steps,omitempty"`
	Cards  []Point     `json:"cards,omitempty"`
	Table  *Table      `json:"table,omitempty"`
	Choice *Choice     `json:"choice,omitempty"`
	Order  []Point     `json:"order,omitempty"`
	Range  *Experiment `json:"range,omitempty"`
	Match  []Pair      `json:"match,omitempty"`
}
type Experiment struct {
	Question string `json:"question"`
	Min      int    `json:"min"`
	Max      int    `json:"max"`
	Target   int    `json:"target"`
	Unit     string `json:"unit"`
	Feedback string `json:"feedback"`
}

type Point struct {
	Title string `json:"title"`
	Body  string `json:"body"`
}
type Table struct {
	Headers []string   `json:"headers"`
	Rows    [][]string `json:"rows"`
}
type Pair struct {
	Term     string `json:"term"`
	Meaning  string `json:"meaning"`
	Feedback string `json:"feedback"`
}
type Choice struct {
	Speaker  string   `json:"speaker,omitempty"`
	Question string   `json:"question"`
	Options  []Option `json:"options"`
}
type Option struct {
	Text     string  `json:"text"`
	Correct  bool    `json:"correct"`
	Feedback string  `json:"feedback"`
	Response string  `json:"response,omitempty"`
	FollowUp *Choice `json:"followUp,omitempty"`
}

func (b Block) Validate() error {
	count := 0
	for _, present := range []bool{b.Text != "", b.Note != "", b.Steps != nil, b.Cards != nil, b.Order != nil, b.Table != nil, b.Choice != nil, b.Match != nil, b.Range != nil} {
		if present {
			count++
		}
	}
	if count != 1 {
		return errors.New("每个块只允许一种内容")
	}
	switch {
	case b.Text != "":
		if !has(b.Text, 800) {
			return errors.New("正文需要 1 至 800 字")
		}
	case b.Note != "":
		if !has(b.Note, 400) {
			return errors.New("重点提示需要 1 至 400 字")
		}
	case b.Range != nil:
		r := b.Range
		if !has(r.Question, 400) || !has(r.Feedback, 400) || !fits(r.Unit, 20) ||
			r.Min < -1000000 ||
			r.Max > 1000000 ||
			r.Min >= r.Max ||
			r.Target < r.Min ||
			r.Target > r.Max {
			return errors.New("数值实验需要可达的整数目标、问题和反馈")
		}
	case b.Choice != nil:
		return b.Choice.validate(0)
	case b.Table != nil:
		t := b.Table
		if len(t.Headers) < 2 || len(t.Headers) > 5 || len(t.Rows) < 1 || len(t.Rows) > 12 {
			return errors.New("表格需要 2 至 5 列及 1 至 12 行")
		}
		for _, row := range append([][]string{t.Headers}, t.Rows...) {
			if len(row) != len(t.Headers) {
				return errors.New("表格行与列数不匹配")
			}
			for _, cell := range row {
				if !has(cell, 240) {
					return errors.New("请检查表格内容")
				}
			}
		}
	case b.Match != nil:
		terms, meanings := map[string]bool{}, map[string]bool{}
		if len(b.Match) < 2 || len(b.Match) > 8 {
			return errors.New("需要 2 至 8 组配对")
		}
		for _, p := range b.Match {
			a, z := strings.TrimSpace(p.Term), strings.TrimSpace(p.Meaning)
			if !has(a, 120) || !has(z, 160) || !has(p.Feedback, 300) || terms[a] || z != p.Meaning {
				return errors.New("配对需要唯一的词条、对应解释和反馈")
			}
			terms[a], meanings[z] = true, true
		}
		if len(meanings) < 2 {
			return errors.New("至少需要两个不同的配对目标")
		}
	default:
		for _, list := range [][]Point{b.Steps, b.Cards, b.Order} {
			if list == nil {
				continue
			}
			if len(list) < 2 || len(list) > 10 {
				return errors.New("需要 2 至 10 个内容项")
			}
			seen := map[string]bool{}
			for _, p := range list {
				title := strings.TrimSpace(p.Title)
				if !has(title, 120) || !has(p.Body, 400) || seen[title] {
					return errors.New("每项需要唯一标题及具体说明")
				}
				seen[title] = true
			}
		}
	}
	return nil
}

func (q Choice) validate(depth int) error {
	if depth > 2 || !has(q.Question, 400) || !fits(q.Speaker, 60) || len(q.Options) < 2 ||
		len(q.Options) > 5 {
		return errors.New("每题需要问题、2 至 5 个选项，对话最多三轮")
	}
	seen := map[string]bool{}
	correct := 0
	for _, o := range q.Options {
		key := strings.TrimSpace(o.Text)
		if !has(key, 240) || seen[key] || !has(o.Feedback, 400) || !fits(o.Response, 300) {
			return errors.New("每个选项需要独立文案和具体反馈")
		}
		seen[key] = true
		if o.Correct {
			correct++
		}
		if o.FollowUp != nil {
			if !o.Correct {
				return errors.New("错误选项用 response 描述后果，正确选项才可继续追问")
			}
			if err := o.FollowUp.validate(depth + 1); err != nil {
				return err
			}
		}
	}
	if correct != 1 {
		return errors.New("必须恰有一个正确选项")
	}
	return nil
}

func (b Block) actions() []string {
	var ids []string
	for i := range b.Cards {
		ids = append(ids, "card"+strconv.Itoa(i))
	}
	for i := range b.Order {
		ids = append(ids, "order"+strconv.Itoa(i))
	}
	if b.Range != nil {
		ids = append(ids, "value="+strconv.Itoa(b.Range.Target), "confirm")
	}
	targets := map[string]string{}
	for i, p := range b.Match {
		if targets[p.Meaning] == "" {
			targets[p.Meaning] = "meaning" + strconv.Itoa(i)
		}
		ids = append(ids, "term"+strconv.Itoa(i), targets[p.Meaning])
	}
	for q := b.Choice; q != nil; {
		options := q.Options
		q = nil
		for i, o := range options {
			if o.Correct {
				ids = append(ids, fmt.Sprintf("choice%d", i))
				q = o.FollowUp
				break
			}
		}
	}
	return ids
}
