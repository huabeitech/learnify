package main

import (
	"regexp"
	"runtime"
	"strings"
	"testing"
)

func TestRenderBanner(t *testing.T) {
	plain := renderBanner("development", "127.0.0.1:8080", false)
	for _, want := range []string{
		logo, "青禾学院 · Learnify", "Version      " + version,
		"Environment  development", "Listen       127.0.0.1:8080",
		"Go Version   " + runtime.Version(),
		"https://qinghe.huabei.pro/", "https://github.com/huabeitech/learnify",
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("missing %q in %s", want, plain)
		}
	}
	if strings.Contains(plain, "\033") {
		t.Fatal("unexpected escape sequence in plain banner")
	}
	colored := renderBanner("development", "127.0.0.1:8080", true)
	ansi := regexp.MustCompile("\033\\[[0-9;]+m")
	if colored == plain || ansi.ReplaceAllString(colored, "") != plain {
		t.Fatal("color should only add ANSI styles")
	}
}
