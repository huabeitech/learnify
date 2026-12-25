package aitask

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/shared/agentapi"
)

// Apply commits the side effect and its small receipt together. Check the
// receipt before the status so a finished run can acknowledge a lost reply.
func (r *Runtime) Apply(id string, command any) (agentapi.Receipt, error) {
	var receipt agentapi.Receipt
	if uuid.Validate(id) != nil {
		return receipt, ErrConflict
	}
	body, e := json.Marshal(command)
	if e != nil {
		return receipt, ErrConflict
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(body))
	kind := ""
	switch c := command.(type) {
	case agentapi.Commit:
		kind = "commit"
	case agentapi.Finish:
		kind = "finish"
	case agentapi.Reserve:
		kind = "reserve"
		if c.Tool != "" {
			kind = "tool"
		}
	case agentapi.Usage:
		kind = "usage"
	default:
		return receipt, ErrConflict
	}
	denied := false
	e = r.db.Transaction(func(tx *gorm.DB) error {
		t, e := LockTask(tx, r.Task.ID, r.Task.CreatedBy)
		if e != nil {
			return e
		}
		if t.Attempt != r.Task.Attempt {
			return ErrLease
		}
		op := repositories.Use(tx).AITaskOperation
		prior, e := op.Where(op.TaskID.Eq(t.ID), op.Attempt.Eq(t.Attempt), op.OperationID.Eq(id)).
			First()
		if e == nil {
			if prior.Kind != kind || prior.Digest != digest {
				return ErrConflict
			}
			return json.Unmarshal([]byte(prior.Receipt), &receipt)
		}
		if !errors.Is(e, gorm.ErrRecordNotFound) {
			return e
		}
		if !active(t, r.Task.Attempt) {
			return ErrLease
		}
		if auth := r.definition.Authorize; auth != nil && auth(tx, t) != nil {
			denied = true
			t.Status = "failed"
			t.ErrorCode = "permission"
			return transition(tx, r.definition, t, Outcome{Message: ErrForbidden.Error()})
		}
		switch c := command.(type) {
		case agentapi.Commit:
			receipt.Revision, e = r.commit(tx, t, c)
		case agentapi.Finish:
			e = r.finish(tx, t, c)
		case agentapi.Reserve:
			e = r.reserveCall(tx, c)
		case agentapi.Usage:
			e = r.reportUsage(tx, id, c)
		}
		if e != nil {
			return e
		}
		data, _ := json.Marshal(receipt)
		return op.Create(
			&model.AITaskOperation{
				TaskID:      t.ID,
				Attempt:     t.Attempt,
				OperationID: id,
				Kind:        kind,
				Digest:      digest,
				Receipt:     string(data),
			},
		)
	})
	if e == nil && denied {
		return receipt, ErrForbidden
	}
	return receipt, e
}

func (r *Runtime) commit(tx *gorm.DB, t *model.AITask, c agentapi.Commit) (int, error) {
	if c.Diagnostic != "" {
		if len(c.Diagnostic) > 128 || len(c.Payload)+len(c.Checkpoint) != 0 {
			return 0, ErrConflict
		}
		return 0, event(tx, t, "diagnostic", c.Diagnostic)
	}
	if validate := r.definition.SingleResult; validate != nil {
		if c.ExpectedRevision != 0 || len(c.Checkpoint) != 0 || t.Result != "{}" ||
			len(c.Payload) == 0 {
			return 0, ErrConflict
		}
		if err := validate(tx, t, c.Payload); err != nil {
			return 0, err
		}
		// Persist the result before acknowledging the operation. A resumed worker
		// can then finish without paying for a second inference.
		a := repositories.Use(tx).AITask
		_, err := a.Where(a.ID.Eq(t.ID)).UpdateSimple(a.Result.Value(string(c.Payload)))
		if err == nil && r.definition.FinalResult {
			t.Result = string(c.Payload)
			t.Status = "succeeded"
			err = transition(tx, r.definition, t, Outcome{})
		}
		return 1, err
	}
	if r.definition.Commit == nil || len(c.Payload) == 0 {
		return 0, ErrConflict
	}
	rev := c.ExpectedRevision
	if len(c.Checkpoint) > 0 {
		if c.Checkpoint[0] != '{' {
			return 0, ErrConflict
		}
		if err := r.Save(tx, "agent", "checkpoint", rev, c.Checkpoint); err != nil {
			return 0, err
		}
		rev++
	} else {
		q := repositories.Use(tx).AIWorkspaceState
		space, err := Space(tx, t.ID)
		if err != nil {
			return 0, err
		}
		state, err := q.Where(q.WorkspaceID.Eq(space.ID), q.Namespace.Eq("agent"), q.Key.Eq("checkpoint")).Select(q.Revision).First()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if rev != 0 {
				return 0, ErrConflict
			}
		} else if err != nil {
			return 0, err
		} else if state.Revision != rev {
			return 0, ErrConflict
		}
	}
	return rev, r.definition.Commit(tx, t, c.Payload)
}

func (r *Runtime) finish(tx *gorm.DB, t *model.AITask, f agentapi.Finish) error {
	if len(f.Message) > 4096 {
		return ErrConflict
	}
	switch f.Status {
	case "release":
		if err := endRun(tx, t, "interrupted"); err != nil {
			return err
		}
		t.Status = "queued"
		t.NextRunAt = time.Now()
	case "succeeded":
		if r.definition.FinalResult {
			return ErrConflict
		}
		if r.definition.SingleResult != nil && t.Result == "{}" {
			return ErrConflict
		}
		t.Status = f.Status
	case "failed":
		t.Status = f.Status
		t.ErrorCode = "execution"
		if f.Message == "" {
			f.Message = "后台处理失败，请重试"
		}
	default:
		return ErrConflict
	}
	return transition(tx, r.definition, t, Outcome{Message: f.Message})
}
