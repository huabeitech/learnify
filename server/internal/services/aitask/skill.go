package aitask

import (
	"encoding/json"

	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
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
		SingleResult: func(tx *gorm.DB, task *model.AITask, payload json.RawMessage) error {
			if agentapi.ValidateSkillJSON(payload) != nil {
				return ErrConflict
			}
			if task.Kind != agentapi.SkillRun.Kind {
				// An earlier attempt's reservation cannot authorize this run.
				e := repositories.Use(tx).AITaskEvent
				n, err := e.Where(e.TaskID.Eq(task.ID), e.Attempt.Eq(task.Attempt), e.Kind.Eq("tool"), e.Name.In("run_script", "execute_python")).
					Count()
				if err != nil {
					return err
				}
				if n == 0 {
					return ErrConflict
				}
			}
			return nil
		},
	}
}

// CreateSkill queues a Server-authorized Skill invocation inside the caller's
// business transaction. The caller supplies task ownership and idempotency.
func CreateSkill(tx *gorm.DB, task *model.AITask, key Key, input agentapi.SkillInput) error {
	if !key.IsSkill() || input.Validate() != nil {
		return ErrConflict
	}
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	task.Kind, task.Version = key.Kind, key.Version
	task.Input = string(body)
	task.RequiredCapabilities = JSONList([]string{key.SkillCapability(input.Skill)})
	return Create(tx, task, 0)
}
