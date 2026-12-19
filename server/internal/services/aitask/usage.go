package aitask

import (
	"errors"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/repositories"
	"learnify/shared/agentapi"
)

// Reserve each call before the side effect, including retries. Limits span runs.
func (r *Runtime) reserveCall(tx *gorm.DB, c agentapi.Reserve) error {
	if (c.Tool == "") == (c.Model == "") || len(c.Tool) > 128 || len(c.Model) > 256 {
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
		if reserve := r.definition.ReserveModel; reserve != nil {
			if err := reserve(tx, &r.Task); err != nil {
				return err
			}
		}
		_, e = run.UpdateSimple(q.Model.Value(c.Model), q.ModelCalls.Add(1))
		return e
	}
	if e = event(tx, &r.Task, "tool", c.Tool); e != nil {
		return e
	}
	_, e = run.UpdateSimple(q.ToolCalls.Add(1))
	return e
}

// Only a model reservation in this run may receive a token report.
func (r *Runtime) reportUsage(tx *gorm.DB, id string, c agentapi.Usage) error {
	if uuid.Validate(c.Reservation) != nil || id != agentapi.ReportID(c.Reservation) ||
		c.Input < 0 || c.Output < 0 || c.Input > 1<<30 || c.Output > 1<<30 {
		return ErrConflict
	}
	q := repositories.Use(tx)
	op := q.AITaskOperation
	_, e := op.Where(op.TaskID.Eq(r.Task.ID), op.Attempt.Eq(r.Task.Attempt),
		op.OperationID.Eq(c.Reservation), op.Kind.Eq("reserve")).First()
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return ErrConflict
	}
	if e != nil {
		return e
	}
	run := q.AITaskRun
	_, e = run.Where(run.TaskID.Eq(r.Task.ID), run.Attempt.Eq(r.Task.Attempt)).
		UpdateSimple(run.InputTokens.Add(c.Input), run.OutputTokens.Add(c.Output))
	return e
}
