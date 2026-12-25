package courseware

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"

	"learnify/server/internal/pkg/scorm"
	cw "learnify/shared/courseware"
)

func TestWebArchive(t *testing.T) {
	const end = "</script><script>unexpected()</script>"
	c := cw.Content{
		Version: cw.Version,
		Title:   "A & B",
		HTML:    `<button data-action="done">完成</button>`,
		CSS:     "button{border-radius:8px}",
		JS:      `document.querySelector('button').onclick=()=>lesson.finish(100)`,
		Steps:   []string{"done"}, Passing: 80,
		Subtitle:     end,
		Verification: &cw.Verification{Steps: 1},
	}
	preview, err := cw.Preview(c)
	if err != nil || strings.Contains(preview, end) ||
		!strings.Contains(preview, "sandbox=\"allow-scripts\"") {
		t.Fatal("unsafe preview", err)
	}
	data, err := cw.Pack(c)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	m, err := scorm.Parse(z, 100, 10<<20, 1<<20)
	if err != nil || m.Version != "2004" || len(m.Items) != 1 || m.Items[0].Entry != "index.html" {
		t.Fatal(m, err)
	}
	for _, name := range []string{"index.html", "learnify-sandbox.html"} {
		f, err := z.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(f)
		f.Close()
		if err != nil || bytes.Contains(body, []byte(end)) {
			t.Fatal(name, err)
		}
		if name != "index.html" &&
			(bytes.Contains(body, []byte("new Worker(")) || !bytes.Contains(body, []byte("default-src 'none'"))) {
			t.Fatal("missing renderer isolation")
		}
	}
}
