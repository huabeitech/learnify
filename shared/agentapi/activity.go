package agentapi

import (
	"bytes"
	"image/jpeg"

	kind "learnify/shared/question/enums"
)

// Activity contains display-safe milestones, never prompts, model reasoning or tool payloads.
type Activity struct {
	Thumbnail []byte         `json:"thumbnail,omitempty"`
	Kinds     map[string]int `json:"kinds,omitempty"`
	Targets   map[string]int `json:"targets,omitempty"`
	Code      string         `json:"code"`
	Count     int            `json:"count,omitempty"`
	Draft     []string       `json:"draft,omitempty"`
}

func (a Activity) Valid() bool {
	if a.Count < 0 || a.Count > 10000000 || len(a.Draft) > 50 {
		return false
	}
	if len(a.Thumbnail) > 0 {
		if a.Code != "images" || len(a.Thumbnail) > 16<<10 {
			return false
		}
		c, err := jpeg.DecodeConfig(bytes.NewReader(a.Thumbnail))
		if err != nil || c.Width > 144 || c.Height > 144 {
			return false
		}
	}
	for _, counts := range []map[string]int{a.Kinds, a.Targets} {
		for key, n := range counts {
			if a.Code != "questions" || !kind.IsValidQuestionKind(key) || n < 0 || n > 10000 {
				return false
			}
		}
	}
	for _, s := range a.Draft {
		if len(s) > 480 {
			return false
		}
	}
	if len(a.Draft) > 0 && a.Code != "questions" && a.Code != "sections" {
		return false
	}
	switch a.Code {
	case "reading",
		"planning",
		"checking",
		"repair",
		"retry",
		"response",
		"received",
		"tool_error",
		"questions",
		"sections",
		"images",
		"verified",
		"read_file",
		"read_image",
		"generate_image",
		"list_files",
		"write_file",
		"edit_file":
		return true
	}
	return false
}
