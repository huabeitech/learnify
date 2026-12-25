package agentapi

import (
	"encoding/json"
	"errors"
	"regexp"
)

// SkillRun is assigned by trusted Server code. Payload is data for the assigned Skill.
var (
	SkillRun    = Key{Kind: "skill.run", Version: 1}
	SkillPython = Key{Kind: "skill.python", Version: 1}
)

const MaxSkillJSON = 64 << 10

var skillName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

type SkillInput struct {
	Skill   string          `json:"skill"`
	Payload json.RawMessage `json:"payload"`
}

func (in SkillInput) Validate() error {
	if len(in.Skill) > 64 || !skillName.MatchString(in.Skill) {
		return errors.New("invalid Skill name")
	}
	return ValidateSkillJSON(in.Payload)
}

func SkillCapability(name string) string { return "skill:" + name }

func ValidateSkillJSON(data json.RawMessage) error {
	var object map[string]json.RawMessage
	if len(data) > MaxSkillJSON || json.Unmarshal(data, &object) != nil || len(object) == 0 {
		return errors.New("expected a non-empty JSON object within 64 KiB")
	}
	return nil
}
