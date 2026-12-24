package courseware

import (
	"strings"
	"testing"
)

func TestWebSource(t *testing.T) {
	c := Content{
		Version: Version,
		Title:   "安全培训",
		Passing: 80,
		HTML:    "<article>知识点</article>",
		CSS:     "article{border-radius:20px}",
		JS:      "lesson.finish(100)",
		Steps:   []string{"read=已读"},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	v := c
	v.Verification = &Verification{Steps: 1}
	if !c.SameDraft(v) {
		t.Fatal("verification changed the source")
	}
	v.CSS = "article{border-radius:0}"
	if c.SameDraft(v) {
		t.Fatal("CSS-only change lost")
	}
	for _, mutate := range []func(*Content){
		func(x *Content) { x.HTML = "<iframe src='https://example.com'></iframe>" },
		func(x *Content) { x.HTML = "<script>alert()</script>" },
		func(x *Content) { x.JS = "" },
		func(x *Content) { x.HTML = "<img src='asset:missing'>" },
		func(x *Content) { x.Steps = []string{"button[disabled]"} },
		func(x *Content) { x.Version = 4 },
	} {
		invalid := c
		mutate(&invalid)
		if _, err := Pack(invalid); err == nil {
			t.Fatal("accepted invalid source", invalid)
		}
	}
}

func TestSandboxSourceNeverBecomesHostMarkup(t *testing.T) {
	c := Content{
		Version: Version,
		Title:   "试听",
		Passing: 80,
		HTML:    "<button>点击</button>",
		JS:      `const label="</script><script>wrongOrigin()</script>"`,
		Steps:   []string{"test_action_only"},
	}
	preview, err := Preview(c)
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{preview, string(PlaybackFiles(c)["index.html"])} {
		if strings.Contains(body, "<script>wrongOrigin") ||
			strings.Contains(body, "test_action_only") ||
			!strings.Contains(body, `sandbox="allow-scripts"`) {
			t.Fatal("unexpected content in trusted host")
		}
	}
}
