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

func TestConversationContract(t *testing.T) {
	msg := Update{Intent: Outline, Reply: "待确认"}
	if !msg.Acceptable(Input{}) {
		t.Fatal("outline routing")
	}
	c := Content{
		Version:      Version,
		Title:        "试学",
		HTML:         "<button>结束</button>",
		JS:           "lesson.finish()",
		Passing:      80,
		Steps:        []string{"finish"},
		Verification: &Verification{Steps: 1},
	}
	generated := Update{Intent: Generate, Reply: "已制作", Content: &c}
	if !generated.Acceptable(Input{}) {
		t.Fatal("generation routing")
	}
	msg.Content = &c
	if msg.Acceptable(Input{}) {
		t.Fatal("reply overwrote a draft")
	}
	other := c
	other.CSS = "body{color:red}"
	verify := generated
	verify.Intent = Verify
	if verify.Acceptable(Input{Course: &other}) || !verify.Acceptable(Input{Course: &c}) {
		t.Fatal("verification changed the source")
	}
	c.Steps = nil
	c.Verification = &Verification{Issue: "缺少试学路径"}
	if !generated.Acceptable(Input{}) || c.Verified() {
		t.Fatal("lost the draft")
	}
	if _, err := Preview(c); err != nil {
		t.Fatal(err)
	}
	if _, err := Pack(c); err == nil {
		t.Fatal("exported draft")
	}
	c.Steps = []string{"finish"}
	if _, err := Pack(c); err == nil {
		t.Fatal("exported without passing")
	}
}

func TestRestoreRequiresExistingSnapshot(t *testing.T) {
	in := Input{Revision: 2, BaseRevision: 2, Course: &Content{}}
	u := Update{Intent: Restore, Restore: 1, Reply: "恢复第一版"}
	if !u.Acceptable(in) || u.Acceptable(Input{}) {
		t.Fatal("invalid restore context")
	}
	for _, id := range []int{-1, 0, 2, 3} {
		u.Restore = id
		if u.Acceptable(in) {
			t.Fatal("accepted invalid target", id)
		}
	}
	in.BaseRevision = 0
	u.Restore = 2
	if !u.Acceptable(in) {
		t.Fatal("cannot return from draft to saved version")
	}
	u.Content = &Content{}
	if u.Acceptable(in) {
		t.Fatal("agent supplied source during restore")
	}
}
