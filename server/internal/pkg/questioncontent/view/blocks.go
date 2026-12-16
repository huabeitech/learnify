package view

import (
	"fmt"
	"strconv"
	"strings"

	questioncontent "learnify/shared/question/content"
)

var blockTags = map[string]string{
	"paragraph": "p", "blockquote": "blockquote", "bulletList": "ul", "listItem": "li",
	"codeBlock": "pre", "tableRow": "tr", "caption": "figcaption", "column": "div",
}

func alignment(value string) string {
	if value == "" {
		return ""
	}
	return "text-align:" + value + ";"
}

func block(n questioncontent.Node) (string, string) {
	a := n.Attrs
	switch n.Type {
	case "heading":
		return "h" + strconv.Itoa(max(1, a.Level)), attr("style", alignment(a.TextAlign))
	case "orderedList":
		start := ""
		if a.Start > 1 {
			start = attr("start", strconv.Itoa(a.Start))
		}
		return "ol", start + attr("type", a.Type)
	case "columns":
		var tracks []string
		for _, ratio := range a.Ratios {
			tracks = append(tracks, fmt.Sprintf("minmax(0,%dfr)", ratio))
		}
		return "div", attr(
			"class",
			"qv-columns",
		) + attr(
			"style",
			"--qv-columns:"+strings.Join(tracks, " "),
		)
	case "tableCell", "tableHeader":
		tag := "td"
		if n.Type == "tableHeader" {
			tag = "th"
		}
		attrs := ""
		if a.Colspan > 1 {
			attrs += attr("colspan", strconv.Itoa(a.Colspan))
		}
		if a.Rowspan > 1 {
			attrs += attr("rowspan", strconv.Itoa(a.Rowspan))
		}
		style := alignment(a.Align)
		if len(a.Colwidth) > 0 {
			width := 0
			for _, w := range a.Colwidth {
				width += w
			}
			style += fmt.Sprintf("width:%dpx", width)
		}
		return tag, attrs + attr("style", style)
	default:
		return blockTags[n.Type], attr("style", alignment(a.TextAlign))
	}
}
