package questioncontent

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestTextConversion(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"", ""}, {"\r\n", "\n"}, {" <b>A</b>\r\n\r____  ", " <b>A</b>\n\n____  "},
		{`{"schemaVersion":1}`, `{"schemaVersion":1}`},
	} {
		var d Document
		if err := json.Unmarshal([]byte(FromText(tc.input)), &d); err != nil {
			t.Fatal(err)
		}
		if got := d.Text(); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}

func TestSchemaMatchesEditor(t *testing.T) {
	editor, err := os.ReadFile("../../../web/question-editor/src/question-content.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(editor, schemaBytes) {
		t.Fatal("server and editor schema differ")
	}
}
