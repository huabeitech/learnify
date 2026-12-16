package view

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed katex/fonts/*.woff2
var mathFonts embed.FS

func MathFont(name string) ([]byte, error) {
	if !fs.ValidPath(name) || strings.Contains(name, "/") || !strings.HasSuffix(name, ".woff2") {
		return nil, fs.ErrNotExist
	}
	return mathFonts.ReadFile("katex/fonts/" + name)
}
