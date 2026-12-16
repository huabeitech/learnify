package view

import (
	"errors"
	"fmt"
	"html"
	"net/url"
	"strings"

	questioncontent "learnify/shared/question/content"
)

func (r *renderer) media(n questioncontent.Node) error {
	a := n.Attrs
	var raw string
	if r.opts.ResolveAssetURL != nil {
		var err error
		raw, err = r.opts.ResolveAssetURL(r.ctx, a.AssetID)
		if err != nil {
			return fmt.Errorf("resolve question asset: %w", err)
		}
	}
	if raw == "" {
		// Documents can outlive their media provider. Preserve the readable label and caption.
		label := a.Label
		if label == "" {
			label = a.Alt
		}
		r.WriteString("<span>" + html.EscapeString(label) + "（资源不可用）</span>")
		if n.Type == "figure" {
			return r.element("figure", "", n)
		}
		return nil
	}
	png := (n.Type == "inlineImage" || n.Type == "figure") &&
		strings.HasPrefix(raw, "data:image/png;base64,iVBORw0KGgo")
	if !png && !validAssetURL(raw) {
		return errors.New("invalid question asset URL")
	}
	src := attr("src", raw)
	switch n.Type {
	case "figure":
		width := a.WidthPct
		if width == 0 {
			width = 100
		}
		align := a.Align
		if align == "" {
			align = "center"
		}
		r.WriteString(
			"<figure" + attr(
				"class",
				"qv-"+align,
			) + attr(
				"style",
				fmt.Sprintf("width:%d%%", width),
			) + ">",
		)
		r.WriteString("<img" + src + attr("alt", a.Alt) + ">")
		if err := r.children(n); err != nil {
			return err
		}
		r.WriteString("</figure>")
	case "inlineImage":
		r.WriteString("<img" + src + attr("alt", a.Alt) + ">")
	case "attachment":
		r.WriteString("<a" + attr("href", raw) + ">" + html.EscapeString(a.Label) + "</a>")
	default:
		r.WriteString(
			"<figure><" + n.Type + " controls" + src + attr(
				"aria-label",
				a.Label,
			) + "></" + n.Type + "><figcaption>" + html.EscapeString(
				a.Label,
			) + "</figcaption></figure>",
		)
	}
	return nil
}

func validAssetURL(raw string) bool {
	if raw == "" || strings.TrimSpace(raw) != raw || strings.Contains(raw, `\`) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if u.IsAbs() {
		return (u.Scheme == "https" || u.Scheme == "http") && u.Host != ""
	}
	return strings.HasPrefix(raw, "/") && !strings.HasPrefix(raw, "//")
}
