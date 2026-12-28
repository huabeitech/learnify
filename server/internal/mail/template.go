package mail

import (
	"bytes"
	"embed"
	html "html/template"
	"slices"
	text "text/template"
)

type Field struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
type Content struct {
	Title     string  `json:"title"`
	Intro     string  `json:"intro"`
	Highlight *Field  `json:"highlight,omitempty"`
	Fields    []Field `json:"fields"`
	Action    string  `json:"action"`
	Note      string  `json:"note"`
}

func (c Content) Rows() [][]Field { return slices.Collect(slices.Chunk(c.Fields, 2)) }

//go:embed templates/*
var templates embed.FS
var page = html.Must(html.ParseFS(templates, "templates/base.html"))
var plain = text.Must(text.ParseFS(templates, "templates/base.txt"))

func Render(c Content, link string) (string, string, error) {
	data := struct {
		Content
		URL string
	}{c, link}
	var a, b bytes.Buffer
	if err := page.Execute(&a, data); err != nil {
		return "", "", err
	}
	if err := plain.Execute(&b, data); err != nil {
		return "", "", err
	}
	return a.String(), b.String(), nil
}
