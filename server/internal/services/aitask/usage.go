package aitask

import (
	"errors"
	"learnify/server/internal/services/entitlement"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/shared/agentapi"
)

const (
	maxToolName       = 128
	maxModelName      = 256
	maxReportedTokens = 1 << 30
)

// The budget spans all lease attempts. A result must be backed by a reservation
// in the current attempt, so only that check filters by attempt.
func scriptReservations(tx *gorm.DB, id uint64) repositories.IAITaskEventDo {
	e := repositories.Use(tx).AITaskEvent
	return e.Where(e.TaskID.Eq(id), e.Kind.Eq(string(model.AIToolEvent)),
		e.Name.In(agentapi.ToolRunScript, agentapi.ToolExecutePython))
}

// Reserve each call before the side effect, including retries. Limits span runs.
func (r *Runtime) reserveCall(
	tx *gorm.DB,
	id string,
	c agentapi.Reserve,
	receipt *agentapi.Receipt,
) error {
	if (c.Tool == "") == (c.Model == "") || len(c.Tool) > maxToolName ||
		len(c.Model) > maxModelName {
		return ErrConflict
	}
	q := repositories.Use(tx).AITaskRun
	rows, e := q.Where(q.TaskID.Eq(r.Task.ID)).Find()
	if e != nil {
		return e
	}
	calls, tools, tokens := 0, 0, 0
	for _, run := range rows {
		calls += run.ModelCalls
		tools += run.ToolCalls
		tokens += run.InputTokens + run.OutputTokens
	}
	limits := config.Current().Agent.Limits()
	if (c.Model != "" && calls >= limits.MaxModelCalls) || tools >= limits.MaxToolCalls ||
		tokens >= limits.MaxTokens {
		return ErrLimit
	}
	run := q.Where(q.TaskID.Eq(r.Task.ID), q.Attempt.Eq(r.Task.Attempt))
	if c.Model != "" {
		if err := entitlement.Reserve(tx, &r.Task, id, c, receipt); err != nil {
			if errors.Is(err, entitlement.ErrReservationDenied) {
				return ErrLimit
			}
			return err
		}
		if reserve := r.definition.ReserveModel; reserve != nil {
			if err := reserve(tx, &r.Task); err != nil {
				return err
			}
		}
		if r.Task.TaskKey().IsProjectSkill() {
			if e = event(tx, &r.Task, "model", "started"); e != nil {
				return e
			}
		}
		_, e = run.UpdateSimple(q.Model.Value(c.Model), q.ModelCalls.Add(1))
		return e
	}
	// Task rows are locked by apply, including across lease takeovers.
	if c.Tool == agentapi.ToolExecutePython || c.Tool == agentapi.ToolRunScript {
		key := r.Task.TaskKey()
		if !key.ScriptAccess().Allows(c.Tool) {
			return ErrConflict
		}
		count, err := scriptReservations(tx, r.Task.ID).Count()
		if err != nil {
			return err
		}
		if count >= agentapi.MaxScriptCalls {
			return ErrLimit
		}
	}
	if e = event(tx, &r.Task, model.AIToolEvent, c.Tool); e != nil {
		return e
	}
	_, e = run.UpdateSimple(q.ToolCalls.Add(1))
	return e
}

// Only a model reservation in this run may receive a token report.
func (r *Runtime) reportUsage(tx *gorm.DB, id string, c agentapi.Usage) error {
	if uuid.Validate(c.Reservation) != nil || id != agentapi.ReportID(c.Reservation) ||
		c.Input < 0 || c.Output < 0 || c.Input > maxReportedTokens || c.Output > maxReportedTokens {
		return ErrConflict
	}
	q := repositories.Use(tx)
	op := q.AITaskOperation
	_, e := op.Where(op.TaskID.Eq(r.Task.ID), op.Attempt.Eq(r.Task.Attempt),
		op.OperationID.Eq(c.Reservation), op.Kind.Eq(string(model.AIReserveModel))).First()
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	if err := entitlement.Settle(tx, r.Task.OrganizationID, c.Reservation, int64(c.Input), int64(c.Output)); err != nil {
		return err
	}
	run := q.AITaskRun
	_, e = run.Where(run.TaskID.Eq(r.Task.ID), run.Attempt.Eq(r.Task.Attempt)).
		UpdateSimple(run.InputTokens.Add(c.Input), run.OutputTokens.Add(c.Output))
	return e
}
