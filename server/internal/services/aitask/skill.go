package aitask

import (
	"encoding/json"

	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/shared/agentapi"
)

// SkillPolicy lets trusted business services scope an invocation without
// introducing a separate task kind, transport or Worker handler.
type SkillPolicy struct {
	Authorize    func(*gorm.DB, *model.AITask) error
	ReserveModel func(*gorm.DB, *model.AITask) error
	Payload      func(*gorm.DB, *model.AITask, agentapi.SkillInput) (json.RawMessage, error)
	Validate     func(*gorm.DB, *model.AITask, json.RawMessage) error
}

func SkillTask(policies map[string]SkillPolicy) Definition {
	return Definition{
		Authorize: func(tx *gorm.DB, t *model.AITask) error {
			if t.BusinessType == "" {
				return nil
			}
			policy, ok := policies[t.BusinessType]
			if !ok {
				return ErrForbidden
			}
			if check := policy.Authorize; check != nil {
				return check(tx, t)
			}
			return nil
		},
		ReserveModel: func(tx *gorm.DB, t *model.AITask) error {
			if reserve := policies[t.BusinessType].ReserveModel; reserve != nil {
				return reserve(tx, t)
			}
			return nil
		},
		Input: func(tx *gorm.DB, t *model.AITask) (json.RawMessage, error) {
			var in agentapi.SkillInput
			if json.Unmarshal([]byte(t.Input), &in) != nil {
				return nil, ErrConflict
			}
			if load := policies[t.BusinessType].Payload; load != nil {
				payload, err := load(tx, t, in)
				if err != nil {
					return nil, err
				}
				in.Payload = payload
			}
			if in.Validate() != nil {
				return nil, ErrConflict
			}
			return json.Marshal(in)
		},
		SingleResult: func(tx *gorm.DB, t *model.AITask, data json.RawMessage) error {
			if err := validateSkillResult(tx, t, data); err != nil {
				return err
			}
			if check := policies[t.BusinessType].Validate; check != nil {
				return check(tx, t, data)
			}
			return nil
		},
	}
}

func validateSkillResult(tx *gorm.DB, task *model.AITask, payload json.RawMessage) error {
	key := task.TaskKey()
	if !key.IsSkill() || agentapi.ValidateSkillJSON(payload) != nil {
		return ErrConflict
	}
	if key.ScriptAccess() == agentapi.NoScripts {
		return nil
	}
	// An earlier attempt's reservation cannot authorize this run.
	e := repositories.Use(tx).AITaskEvent
	n, err := scriptReservations(tx, task.ID).Where(e.Attempt.Eq(task.Attempt)).Count()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrConflict
	}
	return nil
}

// CreateSkill queues a Server-authorized Skill invocation inside the caller's
// business transaction. The caller supplies task ownership and idempotency.
func CreateSkill(
	tx *gorm.DB,
	task *model.AITask,
	key Key,
	input agentapi.SkillInput,
	attachments ...uint64,
) error {
	if !key.IsSkill() || input.Validate() != nil || len(input.ImageIDs) != len(attachments) {
		return ErrConflict
	}
	body, err := json.Marshal(input)
	if err != nil {
		return err
	}
	task.Kind, task.Version = key.Kind, key.Version
	task.Input = string(body)
	caps := []string{key.SkillCapability(input.Skill)}
	var quota int64
	if len(attachments) > 0 {
		caps = append(caps, agentapi.SkillImagesCapability)
		quota = agentapi.MaxInput
	}
	task.RequiredCapabilities = JSONList(caps)
	return create(tx, task, quota, attachments)
}
