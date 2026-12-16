package view

import (
	"context"
	"strings"
	"testing"

	"learnify/shared/question/math"
)

func TestMathHTML(t *testing.T) {
	for _, expr := range []string{
		`\int_{-\infty}^{+\infty} e^{-x^2}\,dx = \sqrt{\pi}`,
		`\frac{a}{b}`, `\begin{pmatrix}1&2\\3&4\end{pmatrix}`,
		`\begin{cases}1&x>0\\0&x\le0\end{cases}`, `\text{中文}`,
	} {
		t.Run(expr, func(t *testing.T) {
			t.Parallel()
			for _, block := range []bool{false, true} {
				markup, err := math.Render(t.Context(), expr, block)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(markup, "<math") ||
					!strings.Contains(markup, `class="katex-html"`) ||
					strings.Contains(markup, "<annotation") ||
					strings.Contains(markup, expr) ||
					strings.Contains(markup, `class="katex-display"`) != block {
					t.Fatal("unexpected formula markup", markup)
				}
			}
		})
	}
}

func TestFormulaFailure(t *testing.T) {
	if got := formula(t.Context(), `\unknownPrivateCommand`, false); !strings.Contains(
		got,
		mathUnavailable,
	) ||
		strings.Contains(got, "unknownPrivateCommand") {
		t.Fatal(got)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := math.Render(ctx, "x", true); err == nil {
		t.Fatal("expected cancellation")
	}
}
