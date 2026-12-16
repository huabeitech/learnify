package math

import (
	"context"
	_ "embed"
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"
)

// KaTeX 0.16.47 matches the question editor's pinned dependency.
//
//go:embed katex.min.js
var katexJS string

type mathRuntime struct {
	vm     *goja.Runtime
	render goja.Callable
}

var runtimePool = sync.OnceValues(func() (chan mathRuntime, error) {
	program, err := goja.Compile("katex.min.js", katexJS, false)
	if err != nil {
		return nil, err
	}
	pool := make(chan mathRuntime, min(4, runtime.GOMAXPROCS(0)))
	for range cap(pool) {
		vm := goja.New()
		if _, err := vm.RunProgram(program); err != nil {
			return nil, err
		}
		value, err := vm.RunString(`(source, displayMode) => katex.renderToString(source, {
			displayMode, output: "htmlAndMathml", throwOnError: true, trust: false, strict: "ignore"
		})`)
		if err != nil {
			return nil, err
		}
		render, ok := goja.AssertFunction(value)
		if !ok {
			return nil, errors.New("KaTeX render wrapper is not callable")
		}
		pool <- mathRuntime{vm, render}
	}
	return pool, nil
})

func Render(ctx context.Context, source string, block bool) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	pool, err := runtimePool()
	if err != nil {
		return "", err
	}
	var worker mathRuntime
	select {
	case worker = <-pool:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	defer func() { pool <- worker }()
	// Each runtime has one owner until any pending interrupt has completed.
	runCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	done := make(chan struct{})
	stop := context.AfterFunc(runCtx, func() { worker.vm.Interrupt(runCtx.Err()); close(done) })
	defer func() {
		if !stop() {
			<-done
		}
		worker.vm.ClearInterrupt()
	}()
	value, err := worker.render(
		goja.Undefined(),
		worker.vm.ToValue(source),
		worker.vm.ToValue(block),
	)
	if err != nil {
		return "", errors.New(err.Error())
	}
	// KaTeX escapes annotation text. Remove the generated TeX annotation while
	// retaining the presentation MathML used by assistive technology.
	markup := value.String()
	start, annotation, found := strings.Cut(markup, `<annotation encoding="application/x-tex">`)
	if found {
		_, end, closed := strings.Cut(annotation, "</annotation>")
		if !closed {
			return "", errors.New("incomplete KaTeX annotation")
		}
		markup = start + end
	}
	return markup, nil
}

// ValidateMath checks imported notation with the same renderer used in previews.
func ValidateMath(ctx context.Context, source string, block bool) error {
	_, err := Render(ctx, source, block)
	return err
}
