// Package view renders validated question documents as standalone HTML fragments.
package view

import (
	"context"
	_ "embed"
	"fmt"
	"html"
	"strings"

	questioncontent "learnify/shared/question/content"
)

//go:embed style.css
var stylesheet string

func Stylesheet() string { return mathStyles + "\n" + stylesheet }

func StylesheetBytes() []byte { return []byte(Stylesheet()) }

type Options struct {
	ResolveAssetURL func(context.Context, string) (string, error)
}

func Render(ctx context.Context, doc questioncontent.Document, opts Options) (string, error) {
	root, err := doc.Parse()
	if err != nil {
		return "", err
	}
	// Empty editor paragraphs must not create a visible answer or explanation.
	if !hasContent(root) {
		return "", nil
	}
	r := renderer{ctx: ctx, opts: opts}
	if err := r.node(root); err != nil {
		return "", err
	}
	return r.String(), nil
}

func hasContent(node questioncontent.Node) bool {
	switch node.Type {
	case "doc", "paragraph":
		for _, child := range node.Content {
			if hasContent(child) {
				return true
			}
		}
		return false
	case "hardBreak":
		return false
	case "text":
		return strings.TrimSpace(node.Text) != ""
	default:
		return true
	}
}

type renderer struct {
	blankNumber int
	strings.Builder
	ctx  context.Context
	opts Options
}

func attr(key, value string) string {
	if value == "" {
		return ""
	}
	return " " + key + "=\"" + html.EscapeString(value) + "\""
}

func (r *renderer) children(n questioncontent.Node) error {
	for _, child := range n.Content {
		if err := r.node(child); err != nil {
			return err
		}
	}
	return nil
}

func (r *renderer) element(tag, attrs string, n questioncontent.Node) error {
	var (
		open  = "<" + tag + attrs + ">"
		close = "</" + tag + ">"
	)
	r.WriteString(open)
	err := r.children(n)
	r.WriteString(close)
	return err
}

func (r *renderer) node(n questioncontent.Node) error {
	if err := r.ctx.Err(); err != nil {
		return err
	}
	switch n.Type {
	case "doc":
		return r.element("div", attr("class", "question-view"), n)
	case "table":
		r.WriteString(`<div class="qv-table">`)
		err := r.element("table", "", n)
		r.WriteString("</div>")
		return err
	case "text", "hardBreak", "blank":
		return r.inline(n)
	case "figure", "inlineImage", "audio", "video", "attachment":
		return r.media(n)
	case "inlineMath", "blockMath":
		r.WriteString(formula(r.ctx, n.Attrs.Latex, n.Type == "blockMath"))
		return nil
	default:
		tag, attrs := block(n)
		if tag == "" {
			return fmt.Errorf("unsupported question node %q", n.Type)
		}
		return r.element(tag, attrs, n)
	}
}
