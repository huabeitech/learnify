package agentapi

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
)

// A project Skill edits a virtual set of text files. The business consumer
// supplies the allowlist, renders the candidate and decides when a check is required.
const projectPrefix = "skill.project:"

func ProjectSkill(name string) Key { return Key{Kind: projectPrefix + name, Version: 1} }

func (k Key) IsProjectSkill() bool {
	name, ok := strings.CutPrefix(k.Kind, projectPrefix)
	return ok && ValidSkillName(name) && k == ProjectSkill(name)
}

type ProjectInput struct {
	// ReadOnly files never enter the editable checkpoint or candidate.
	ReadOnly map[string]string `json:"readOnly,omitempty"`
	// A positive character budget requests tool-extracted material snapshots.
	SourceLimit int               `json:"sourceLimit,omitempty"`
	Context     json.RawMessage   `json:"context"`
	Materials   []Material        `json:"materials,omitempty"`
	Files       map[string]string `json:"files"`
	Images      map[string][]byte `json:"images,omitempty"`
}

type ProjectCandidate struct {
	Sources []SourceBlock     `json:"sources,omitempty"`
	Files   map[string]string `json:"files"`
	Images  map[string][]byte `json:"images,omitempty"`
	Output  json.RawMessage   `json:"output"`
}

type ProjectPreview struct {
	Error string            `json:"error,omitempty"`
	Files map[string][]byte `json:"files,omitempty"`
	Test  []string          `json:"test,omitempty"`
}

type BrowserReport struct {
	Screenshot  []byte `json:"screenshot,omitempty"`
	Digest      string `json:"digest,omitempty"`
	Summary     string `json:"summary,omitempty"`
	Issue       string `json:"issue,omitempty"`
	Path        bool   `json:"path,omitempty"`
	Ambiguous   bool   `json:"ambiguous,omitempty"`
	Steps       int    `json:"steps"`
	Unavailable bool   `json:"unavailable,omitempty"`
}

type ProjectUpdate struct {
	Activity  string            `json:"activity"`
	Progress  int               `json:"progress"`
	Candidate *ProjectCandidate `json:"candidate,omitempty"`
	Report    *BrowserReport    `json:"report,omitempty"`
}

// Digest covers both the bytes actually played and the ordered check path.
func (p ProjectPreview) Digest() string {
	b, _ := json.Marshal(p)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
