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
	"learnify/server/internal/services/entitlement"
	"learnify/shared/agentapi"
)

const (
	checkpointNamespace = "agent"
	checkpointKey       = "checkpoint"
	maxFinishMessage    = 4096
)

type operation func(*gorm.DB, *model.AITask, *agentapi.Receipt) error

func (r *Runtime) Commit(id string, c agentapi.Commit) (agentapi.Receipt, error) {
	return r.apply(
		id,
		model.AICommit,
		c,
		func(tx *gorm.DB, t *model.AITask, receipt *agentapi.Receipt) error {
			revision, err := r.commit(tx, t, c)
			receipt.Revision = revision
			return err
		},
	)
}

func (r *Runtime) Finish(id string, c agentapi.Finish) (agentapi.Receipt, error) {
	return r.apply(
		id,
		model.AIFinish,
		c,
		func(tx *gorm.DB, t *model.AITask, _ *agentapi.Receipt) error {
			return r.finish(tx, t, c)
		},
	)
}

func (r *Runtime) Reserve(id string, c agentapi.Reserve) (agentapi.Receipt, error) {
	kind := model.AIReserveModel
	if c.Tool != "" {
		kind = model.AIReserveTool
	}
	return r.apply(
		id,
		kind,
		c,
		func(tx *gorm.DB, _ *model.AITask, receipt *agentapi.Receipt) error {
			return r.reserveCall(tx, id, c, receipt)
		},
	)
}

func (r *Runtime) ReportUsage(id string, c agentapi.Usage) (agentapi.Receipt, error) {
	return r.apply(
		id,
		model.AIReportUsage,
		c,
		func(tx *gorm.DB, _ *model.AITask, _ *agentapi.Receipt) error {
			return r.reportUsage(tx, id, c)
		},
	)
}

// Store the side effect and receipt in the same transaction. A retry can
// recover a lost receipt even after the operation has closed the lease.
func (r *Runtime) apply(
	id string,
	kind model.AIOperationKind,
	payload any,
	execute operation,
) (agentapi.Receipt, error) {
	var receipt agentapi.Receipt
	if uuid.Validate(id) != nil {
		return receipt, ErrConflict
	}
	body, e := json.Marshal(payload)
	if e != nil {
		return receipt, ErrConflict
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(body))
	var denied error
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
		// The worker acknowledges a rejected reservation with FinishFailed.
		// The server has already finalized this attempt. Keep its quota reason.
		if t.Status == model.AIFailed && t.ErrorCode == model.AIQuota {
			if finish, ok := payload.(agentapi.Finish); ok &&
				finish.Status == agentapi.FinishFailed {
				return nil
			}
		}
		if !active(t, r.Task.Attempt) {
			return ErrLease
		}
		if r.definition.authorize(tx, t) != nil {
			denied = ErrForbidden
			t.Status = model.AIFailed
			t.ErrorCode = model.AIPermission
			return transition(tx, r.definition, t, Outcome{Message: ErrForbidden.Error()})
		}
		if err := execute(tx, t, &receipt); err != nil {
			if errors.Is(err, entitlement.ErrBudget) {
				denied = ErrLimit
				t.Status = model.AIFailed
				t.ErrorCode = model.AIQuota
				return transition(tx, r.definition, t, Outcome{Message: err.Error()})
			}
			return err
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
	if e == nil {
		return receipt, denied
	}
	return receipt, e
}

func (r *Runtime) commit(tx *gorm.DB, t *model.AITask, c agentapi.Commit) (int, error) {
	if validate := r.definition.SingleResult; validate != nil {
		if c.ExpectedRevision != 0 || len(c.Checkpoint) != 0 || t.Result != "{}" ||
			len(c.Payload) == 0 {
			return 0, ErrConflict
		}
		if err := validate(tx, t, c.Payload); err != nil {
			return 0, err
		}
		t.Result = string(c.Payload)
		t.Status = model.AISucceeded
		return 1, transition(tx, r.definition, t, Outcome{})
	}
	if r.definition.Commit == nil || len(c.Payload) == 0 {
		return 0, ErrConflict
	}
	rev := c.ExpectedRevision
	if len(c.Checkpoint) > 0 {
		if c.Checkpoint[0] != '{' {
			return 0, ErrConflict
		}
		if err := r.Save(tx, checkpointNamespace, checkpointKey, rev, c.Checkpoint); err != nil {
			return 0, err
		}
		rev++
	} else {
		q := repositories.Use(tx).AIWorkspaceState
		space, err := Space(tx, t.ID)
		if err != nil {
			return 0, err
		}
		state, err := q.Where(
			q.WorkspaceID.Eq(space.ID),
			q.Namespace.Eq(checkpointNamespace),
			q.Key.Eq(checkpointKey),
		).Select(q.Revision).First()
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, err
		}
		current := 0
		if err == nil {
			current = state.Revision
		}
		if current != rev {
			return 0, ErrConflict
		}
	}
	return rev, r.definition.Commit(tx, t, c.Payload)
}

func (r *Runtime) finish(tx *gorm.DB, t *model.AITask, f agentapi.Finish) error {
	if len(f.Message) > maxFinishMessage {
		return ErrConflict
	}
	switch f.Status {
	case agentapi.FinishRelease:
		if err := endRun(tx, t, model.AIInterrupted); err != nil {
			return err
		}
		t.Status = model.AIQueued
		t.NextRunAt = time.Now()
	case agentapi.FinishSucceeded:
		if r.definition.SingleResult != nil {
			return ErrConflict
		}
		t.Status = model.AISucceeded
	case agentapi.FinishFailed:
		t.Status = model.AIFailed
		t.ErrorCode = model.AIExecution
		if f.Message == "" {
			f.Message = "后台处理失败，请重试"
		}
	default:
		return ErrConflict
	}
	return transition(tx, r.definition, t, Outcome{Message: f.Message})
}

// Activity uses the same attempt, authorization and idempotency fences as commits.
func (r *Runtime) Activity(id string, a agentapi.Activity) (agentapi.Receipt, error) {
	return r.apply(
		id,
		"activity",
		a,
		func(tx *gorm.DB, t *model.AITask, _ *agentapi.Receipt) error {
			if !t.TaskKey().IsProjectSkill() || !a.Valid() {
				return ErrConflict
			}
			ev := repositories.Use(tx).AITaskEvent
			n, err := ev.Where(ev.TaskID.Eq(t.ID), ev.Kind.Eq("activity")).Count()
			if err != nil {
				return err
			}
			if n >= 512 {
				return ErrLimit
			}
			b, err := json.Marshal(a)
			if err != nil {
				return err
			}
			return event(tx, t, "activity", string(b))
		},
	)
}
