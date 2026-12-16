package view

import (
	"fmt"
	"html"

	questioncontent "learnify/shared/question/content"
)

var markTags = map[string]string{
	"bold":        "strong",
	"italic":      "em",
	"strike":      "s",
	"underline":   "u",
	"code":        "code",
	"superscript": "sup",
	"subscript":   "sub",
}

func (r *renderer) inline(n questioncontent.Node) error {
	switch n.Type {
	case "hardBreak":
		r.WriteString("<br>")
	case "blank":
		width := n.Attrs.WidthCh
		if width == 0 {
			width = 10
		}
		r.blankNumber++
		fmt.Fprintf(
			r,
			`<span class="qv-blank" aria-label="第 %d 空" style="width:%dch"></span>`,
			r.blankNumber,
			width,
		)
	case "text":
		tags := make([]string, 0, len(n.Marks))
		for _, m := range n.Marks {
			tag, attrs := markTags[m.Type], ""
			switch m.Type {
			case "textStyle":
				tag, attrs = "span", attr("style", "color:"+m.Attrs.Color)
			case "highlight":
				tag = "mark"
				if m.Attrs.Color != "" {
					attrs = attr("style", "background-color:"+m.Attrs.Color)
				}
			case "link":
				tag, attrs = "a", attr("href", m.Attrs.Href)+attr("title", m.Attrs.Title)
				if m.Attrs.Target == "_blank" {
					attrs += ` target="_blank" rel="noopener noreferrer"`
				}
			}
			r.WriteString("<" + tag + attrs + ">")
			tags = append(tags, tag)
		}
		r.WriteString(html.EscapeString(n.Text))
		for i := len(tags) - 1; i >= 0; i-- {
			r.WriteString("</" + tags[i] + ">")
		}
	}
	return nil
}
