package view

import (
	"context"
	"os"
	"strings"
	"testing"

	questioncontent "learnify/shared/question/content"
)

func TestSample(t *testing.T) {
	data, err := os.ReadFile("testdata/sample.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := Render(t.Context(), questioncontent.Document(data), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"分式计算", "katex-html", "<math", "<mfrac>", `aria-label="第 1 空" style="width:8ch"></span>`} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	for _, private := range []string{"schemaVersion", "private_answer_slot", `\frac`, mathUnavailable} {
		if strings.Contains(got, private) {
			t.Errorf("unexpected %s", private)
		}
	}
}

func TestMediaAndEscaping(t *testing.T) {
	doc := questioncontent.Document(
		`{"schemaVersion":1,"doc":{"type":"doc","content":[{"type":"figure","attrs":{"assetId":"secret","instanceId":"private","alt":"<caption>"}},{"type":"paragraph","content":[{"type":"text","text":"<script>","marks":[{"type":"bold"}]}]}]}}`,
	)
	opts := Options{ResolveAssetURL: func(ctx context.Context, id string) (string, error) {
		if id != "secret" {
			t.Fatalf("asset ID %q", id)
		}
		return "/file/a?x=1&y=2", nil
	}}
	got, err := Render(t.Context(), doc, opts)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"&lt;caption&gt;", "<strong>&lt;script&gt;</strong>", "/file/a?x=1&amp;y=2"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(got, "private") || strings.Contains(got, "secret") {
		t.Fatal("internal identifier exposed")
	}
	for _, raw := range []string{"javascript:alert(1)", "//other.host/file", "/\\other.host/file"} {
		opts.ResolveAssetURL = func(context.Context, string) (string, error) { return raw, nil }
		if out, err := Render(t.Context(), doc, opts); err == nil || out != "" {
			t.Errorf("accepted URL %q", raw)
		}
	}
}

func TestInvalidDocument(t *testing.T) {
	doc := questioncontent.Document(
		`{"schemaVersion":2,"doc":{"type":"doc","content":[{"type":"script"}]}}`,
	)
	if got, err := Render(t.Context(), doc, Options{}); err == nil || got != "" {
		t.Fatal("expected rejection")
	}
}

func TestStructuredContent(t *testing.T) {
	cases := []struct{ node, want string }{
		{`{"type":"heading"}`, "<h1>"},
		{
			`{"type":"orderedList","attrs":{"start":3},"content":[{"type":"listItem","content":[{"type":"paragraph"}]}]}`,
			`<ol start="3"><li><p>`,
		},
		{
			`{"type":"bulletList","content":[{"type":"listItem","content":[{"type":"paragraph"}]}]}`,
			"<ul><li>",
		},
		{
			`{"type":"blockquote","content":[{"type":"paragraph","content":[{"type":"hardBreak"}]}]}`,
			"<blockquote><p><br>",
		},
		{`{"type":"codeBlock","content":[{"type":"text","text":"  a\nb"}]}`, "<pre>  a\nb</pre>"},
		{
			`{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableHeader","content":[{"type":"paragraph"}]},{"type":"tableCell","attrs":{"colspan":2},"content":[{"type":"paragraph"}]}]}]}`,
			`</th><td colspan="2">`,
		},
		{
			`{"type":"columns","attrs":{"ratios":[2,1]},"content":[{"type":"column","content":[{"type":"paragraph"}]},{"type":"column","content":[{"type":"paragraph"}]}]}`,
			"minmax(0,2fr) minmax(0,1fr)",
		},
		{
			`{"type":"paragraph","content":[{"type":"inlineImage","attrs":{"assetId":"secret","alt":"图例"}}]}`,
			`<img src="/asset" alt="图例">`,
		},
		{
			`{"type":"figure","attrs":{"assetId":"secret","alt":"图"},"content":[{"type":"caption","content":[{"type":"text","text":"图一"}]}]}`,
			"<figcaption>图一</figcaption>",
		},
		{
			`{"type":"audio","attrs":{"assetId":"secret","label":"听力"}}`,
			`<audio controls src="/asset"`,
		},
		{
			`{"type":"video","attrs":{"assetId":"secret","label":"演示"}}`,
			`<video controls src="/asset"`,
		},
		{
			`{"type":"attachment","attrs":{"assetId":"secret","label":"附件"}}`,
			`<a href="/asset">附件</a>`,
		},
	}
	opts := Options{
		ResolveAssetURL: func(context.Context, string) (string, error) { return "/asset", nil },
	}
	for _, tc := range cases {
		doc := questioncontent.Document(
			`{"schemaVersion":1,"doc":{"type":"doc","content":[` + tc.node + `]}}`,
		)
		got, err := Render(t.Context(), doc, opts)
		if err != nil || !strings.Contains(got, tc.want) {
			t.Errorf("node %s: got %q, error %v", tc.node, got, err)
		}
	}
}

func TestEmptyDocumentRendersNoFeedback(t *testing.T) {
	for _, text := range []string{"", "   ", "\n  \n"} {
		body, err := Render(t.Context(), questioncontent.FromText(text), Options{})
		if err != nil || body != "" {
			t.Fatalf("empty content rendered as %q, %v", body, err)
		}
	}
}
