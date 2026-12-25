package agentapi

import (
	"encoding/json"
	"errors"
	"regexp"
)

// SkillRun is assigned by trusted Server code. Payload is data for the assigned Skill.
var (
	SkillRun    = Key{Kind: "skill.run", Version: 1}
	SkillScript = Key{Kind: "skill.script", Version: 1}
	SkillPython = Key{Kind: "skill.python", Version: 1}
)

const MaxSkillJSON = 64 << 10

var skillName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

func ValidSkillName(name string) bool { return len(name) <= 64 && skillName.MatchString(name) }

type SkillInput struct {
	Skill   string          `json:"skill"`
	Payload json.RawMessage `json:"payload"`
}

func (in SkillInput) Validate() error {
	if !ValidSkillName(in.Skill) {
		return errors.New("invalid Skill name")
	}
	return ValidateSkillJSON(in.Payload)
}

func (k Key) IsSkill() bool {
	return k == SkillRun || k == SkillScript || k == SkillPython
}

// The same name may be installed with different privileges on another Worker.
func (k Key) SkillCapability(name string) string { return k.Kind + ":" + name }

const MaxScriptCalls = 3

func ValidateSkillJSON(data json.RawMessage) error {
	var object map[string]json.RawMessage
	if len(data) > MaxSkillJSON || json.Unmarshal(data, &object) != nil || len(object) == 0 {
		return errors.New("expected a non-empty JSON object within 64 KiB")
	}
	return nil
}
