package agentapi

import "strings"

const (
	ImageAsset         = "image.png"
	PreviewAsset       = "preview.pdf"
	MaxDocumentTargets = 3
	CapabilityText     = "text"
	CapabilityPDF      = "pdf"
	CapabilityDOCX     = "docx"
)

// Each installed document Skill advertises its own workspace-backed task.
// The server still has to register the business consumer of its results.
const documentPrefix = "skill.documents:"

func DocumentSkill(name string) Key { return Key{Kind: documentPrefix + name, Version: 1} }

func (k Key) IsDocumentSkill() bool {
	name, ok := strings.CutPrefix(k.Kind, documentPrefix)
	return ok && ValidSkillName(name) && k == DocumentSkill(name)
}

type DocumentInput struct {
	Materials        []Material `json:"materials"`
	IgnoreUnreadable bool       `json:"ignoreUnreadable"`
}

type DocumentResult[T any] struct {
	Targets []int `json:"targets"`
	Data    T     `json:"data"`
}

type DocumentBatch[T any] struct {
	Progress DocumentProgress    `json:"progress"`
	Blocks   []SourceBlock       `json:"blocks"`
	Results  []DocumentResult[T] `json:"results,omitempty"`
}
type SourceBlock struct {
	Version     string `json:"version,omitempty"`
	Region      []int  `json:"region,omitempty"`
	ID          int    `json:"id"`
	MaterialKey string `json:"materialKey"`
	Location    string `json:"location"`
	Page        int    `json:"page,omitempty"`
	Text        string `json:"text"`
	Unreadable  bool   `json:"unreadable,omitempty"`
}

type DocumentProgress struct {
	Activity            string `json:"activity"`
	PagesRead           int    `json:"pagesRead"`
	TotalPages          int    `json:"totalPages,omitempty"`
	CanIgnoreUnreadable bool   `json:"canIgnoreUnreadable"`
}

type Material struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	Pasted bool   `json:"pasted"`
}
