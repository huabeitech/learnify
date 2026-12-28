package questioncontent

import (
	"strings"
	"testing"
)

func TestStudioPreviewFormat(t *testing.T) {
	blanks := FormattedBlankStem("计算 $x$\n```python\nx = ____ + ____\n```")
	if _, err := blanks.Parse(); err != nil || strings.Contains(string(blanks), "```") ||
		strings.Join(blanks.BlankIDs(), ",") != "blank1,blank2" {
		t.Fatalf("invalid code blanks %s: %v", blanks, err)
	}
	for text, node := range map[string]string{
		"求 $x^2$ 的值": "inlineMath", "|x|y|\n|---|---|\n|1|2|": "tableHeader", "程序\n\n```py\nprint(1)\n```": "codeBlock", "- 甲\n- 乙": "bulletList",
	} {
		if doc := string(FormattedText(text)); !strings.Contains(
			doc,
			`"type":"`+node+`"`,
		) {
			t.Errorf("%s: %s", node, doc)
		}
	}
	if doc := string(FormattedText("文本\n![image](https://example.invalid)")); strings.Contains(
		doc,
		`"type":"image"`,
	) {
		t.Fatal("accepted external image")
	}
}
