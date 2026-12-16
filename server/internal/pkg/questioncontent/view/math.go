package view

import (
	"context"
	_ "embed"
	"log/slog"

	"learnify/shared/question/math"
)

//go:embed katex/katex.min.css
var mathStyles string

const mathUnavailable = "公式暂时无法显示"

func formula(ctx context.Context, source string, block bool) string {
	markup, err := math.Render(ctx, source, block)
	if err != nil {
		slog.WarnContext(ctx, "formula rendering failed", "error", err)
		markup = mathUnavailable
	}
	tag := "span"
	if block {
		tag = "div"
	}
	return "<" + tag + ` class="qv-math">` + markup + "</" + tag + ">"
}
