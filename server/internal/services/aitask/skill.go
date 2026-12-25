package aitask

import (
	"encoding/json"

	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/shared/agentapi"
)

// SkillTask has no public submission route. Business callers must authorize
// the operation, choose the Skill, and validate any result before applying it.
func SkillTask() Definition {
	return Definition{
		FinalResult: true,
		Input: func(_ *gorm.DB, task *model.AITask) (json.RawMessage, error) {
			var in agentapi.SkillInput
			if json.Unmarshal([]byte(task.Input), &in) != nil || in.Validate() != nil {
				return nil, ErrConflict
			}
			return json.Marshal(in)
		},
		SingleResult: func(_ *gorm.DB, _ *model.AITask, payload json.RawMessage) error {
			if agentapi.ValidateSkillJSON(payload) != nil {
				return ErrConflict
			}
			return nil
		},
	}
}

// CreateSkill queues a Server-authorized Skill invocation inside the caller's
// business transaction. The caller supplies task ownership and idempotency.
func CreateSkill(tx *gorm.DB, task *model.AITask, key Key, input agentapi.SkillInput) error {
	if (key != agentapi.SkillRun && key != agentapi.SkillPython) || input.Validate() != nil {
		return ErrConflict
	}
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	task.Kind, task.Version = key.Kind, key.Version
	task.Input = string(body)
	task.RequiredCapabilities = JSONList([]string{agentapi.SkillCapability(input.Skill)})
	return Create(tx, task, 0)
}
