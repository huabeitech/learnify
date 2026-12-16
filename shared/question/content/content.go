package questioncontent

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	js "github.com/santhosh-tekuri/jsonschema/v6"
)

// Document holds the serialized schema object used by PostgreSQL JSONB columns.
type Document string

//go:embed schema.json
var schemaBytes []byte
var schema = func() *js.Schema {
	c := js.NewCompiler()
	v, err := js.UnmarshalJSON(bytes.NewReader(schemaBytes))
	if err != nil {
		panic(err)
	}
	if err = c.AddResource("schema.json", v); err != nil {
		panic(err)
	}
	s, err := c.Compile("schema.json")
	if err != nil {
		panic(err)
	}
	return s
}()

func FromText(s string) Document {
	lines := strings.Split(
		strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n"),
		"\n",
	)
	paragraphs := make([]any, 0, len(lines))
	for _, line := range lines {
		p := map[string]any{"type": "paragraph"}
		if line != "" {
			p["content"] = []any{map[string]string{"type": "text", "text": line}}
		}
		paragraphs = append(paragraphs, p)
	}
	raw, _ := json.Marshal(
		map[string]any{
			"schemaVersion": 1,
			"doc":           map[string]any{"type": "doc", "content": paragraphs},
		},
	)
	return Document(raw)
}

func (d Document) MarshalJSON() ([]byte, error) { return json.RawMessage(d).MarshalJSON() }
func (d *Document) UnmarshalJSON(p []byte) error {
	v, err := js.UnmarshalJSON(bytes.NewReader(p))
	if err != nil {
		return err
	}
	if err = schema.Validate(v); err != nil {
		return fmt.Errorf("无效的试题正文: %w", err)
	}
	*d = Document(p)
	return nil
}

type node struct {
	Type    string
	Text    string
	Attrs   struct{ Latex, Label, Alt string }
	Content []node
}

func (n node) summary() string {
	switch n.Type {
	case "text":
		return n.Text
	case "hardBreak":
		return "\n"
	case "inlineMath", "blockMath":
		return n.Attrs.Latex
	case "blank":
		return "____"
	}
	if n.Attrs.Latex != "" {
		return n.Attrs.Latex
	}
	if n.Attrs.Alt != "" {
		return n.Attrs.Alt
	}
	if n.Attrs.Label != "" {
		return n.Attrs.Label
	}
	sep := "\n"
	switch n.Type {
	case "paragraph", "heading", "codeBlock":
		sep = ""
	case "tableRow":
		sep = "\t"
	}
	parts := make([]string, len(n.Content))
	for i, v := range n.Content {
		parts[i] = v.summary()
	}
	return strings.Join(parts, sep)
}

func (d Document) Text() string {
	var v struct{ Doc node }
	if json.Unmarshal([]byte(d), &v) != nil {
		return ""
	}
	return v.Doc.summary()
}
