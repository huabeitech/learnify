package aitask

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
)

const (
	maxWorkerName    = 200
	maxWorkerVersion = 128
)

func (reg Registry) worker(id string, keys []Key, caps []string) Worker {
	w := Worker{ID: id, Registry: Registry{}, Capabilities: caps}
	for _, key := range keys {
		if def, ok := reg[key]; ok {
			w.Registry[key] = def
		}
	}
	return w
}

func (reg Registry) Report(db *gorm.DB, info agentapi.Worker, register bool) error {
	if uuid.Validate(info.ID) != nil || len(info.Name) > maxWorkerName ||
		len(info.Version) > maxWorkerVersion ||
		info.Capacity < 1 ||
		info.Capacity > agentapi.MaxWorkerCapacity ||
		info.RunningCount < 0 ||
		info.RunningCount > info.Capacity ||
		!info.Status.Valid() {
		return ErrConflict
	}
	w := reg.worker(info.ID, info.Agents, info.Capabilities)
	if len(w.Registry) == 0 {
		return ErrConflict
	}
	row := model.AIWorker{
		ID:           w.ID,
		Name:         info.Name,
		Version:      info.Version,
		StartedAt:    info.StartedAt,
		Status:       info.Status,
		Capacity:     info.Capacity,
		RunningCount: info.RunningCount,
	}
	if register {
		return w.Report(db, row)
	}
	a := repositories.Use(db).AIWorker
	result, e := a.Where(a.ID.Eq(info.ID)).
		UpdateSimple(
			a.Status.Value(string(info.Status)),
			a.Capabilities.Value(JSONList(info.Capabilities)),
			a.HeartbeatAt.Value(time.Now()),
			a.RunningCount.Value(info.RunningCount),
		)
	if e != nil {
		return e
	}
	if result.RowsAffected != 1 {
		return ErrConflict
	}
	return nil
}

// Serialize only requests for the same worker. A lost claim response must
// return the original lease, even if this worker now has no free slot.
func (reg Registry) Claim(db *gorm.DB, workerID, claimID string) (*agentapi.Task, error) {
	if uuid.Validate(workerID) != nil || uuid.Validate(claimID) != nil {
		return nil, ErrConflict
	}
	var reply *agentapi.Task
	err := db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.AIWorker
		row, e := availableWorkers(tx).Clauses(lock).Where(a.ID.Eq(workerID)).
			First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return ErrLease
		}
		if e != nil {
			return e
		}
		run, e := reg.claimRun(tx, row, claimID)
		if e != nil || run == nil {
			return e
		}
		if run.WorkerID != workerID || run.Status != model.AIRunning {
			return ErrLease
		}
		scoped := tenant.DB(tx, tenant.WithOrganization(tx.Statement.Context, run.OrganizationID))
		task := repositories.Use(scoped).AITask
		t, e := task.Clauses(lock).Where(task.ID.Eq(run.TaskID)).First()
		if e != nil {
			return e
		}
		if !active(t, run.Attempt) {
			return ErrLease
		}
		key := t.TaskKey()
		def, ok := reg[key]
		if !ok {
			return ErrConflict
		}
		if def.authorize(scoped, t) != nil {
			return ErrForbidden
		}
		input := json.RawMessage(t.Input)
		if def.Input != nil {
			input, e = def.Input(scoped, t)
			if e != nil {
				return e
			}
		}
		limits := config.Current().Agent.Limits()
		reply = &agentapi.Task{
			Key:        key,
			ID:         t.ID,
			Attempt:    t.Attempt,
			LeaseToken: run.LeaseToken,
			Deadline: minDeadline(
				t.Deadline,
				run.StartedAt.Add(time.Duration(limits.MaxMinutes)*time.Minute),
			),
			Limits: agentapi.Limits{MaxPages: limits.MaxPages},
			Input:  input,
		}
		return nil
	})
	return reply, err
}

// Replays return the original run before checking capacity, even when the last
// free slot was consumed by the first request.
func (reg Registry) claimRun(
	tx *gorm.DB,
	row *model.AIWorker,
	claimID string,
) (*model.AITaskRun, error) {
	q := repositories.Use(tx)
	runs, tasks := q.AITaskRun, q.AITask
	find := func() (*model.AITaskRun, error) { return runs.Where(runs.ClaimID.Eq(claimID)).First() }
	run, err := find()
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return run, err
	}
	count, err := runs.Where(runs.WorkerID.Eq(row.ID), runs.Status.Eq(string(model.AIRunning))).
		Join(tasks, tasks.ID.EqCol(runs.TaskID)).
		Where(tasks.NextRunAt.Gt(time.Now())).Count()
	if err != nil || count >= int64(row.Capacity) {
		return nil, err
	}
	var keys []Key
	var caps []string
	if json.Unmarshal([]byte(row.Agents), &keys) != nil ||
		json.Unmarshal([]byte(row.Capabilities), &caps) != nil {
		return nil, ErrConflict
	}
	rt, err := reg.worker(row.ID, keys, caps).claim(tx.Statement.Context, tx, claimID)
	if err != nil || rt == nil {
		return nil, err
	}
	return find()
}

func minDeadline(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func active(t *model.AITask, attempt int) bool {
	now := time.Now()
	return t.Status == model.AIRunning && t.Attempt == attempt && t.NextRunAt.After(now) &&
		t.Deadline.After(now)
}

// Resolve tenant and owner exclusively from the issued lease. Every
// operation rechecks ownership inside its own task lock.
func (reg Registry) Resolve(db *gorm.DB, id uint64, worker, token string) (*Runtime, error) {
	if id == 0 || uuid.Validate(token) != nil || uuid.Validate(worker) != nil {
		return nil, ErrLease
	}
	a := repositories.Use(db).AITaskRun
	run, e := a.Where(a.TaskID.Eq(id), a.WorkerID.Eq(worker), a.LeaseToken.Eq(token)).First()
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return nil, ErrLease
	}
	if e != nil {
		return nil, e
	}
	db = tenant.DB(db, tenant.WithOrganization(db.Statement.Context, run.OrganizationID))
	q := repositories.Use(db).AITask
	t, e := q.Where(q.ID.Eq(id), q.Attempt.Eq(run.Attempt)).First()
	if errors.Is(e, gorm.ErrRecordNotFound) {
		return nil, ErrLease
	}
	if e != nil {
		return nil, e
	}
	d, ok := reg[t.TaskKey()]
	if !ok {
		return nil, ErrConflict
	}
	return &Runtime{db: db, Task: *t, definition: d}, nil
}

func (r *Runtime) Renew() error {
	return r.Write(func(tx *gorm.DB) error {
		a := repositories.Use(tx).AITask
		_, e := a.Where(a.ID.Eq(r.Task.ID)).UpdateSimple(a.NextRunAt.Value(time.Now().Add(lease)))
		return e
	})
}

func (r *Runtime) Checkpoint() (agentapi.Checkpoint, error) {
	var cp agentapi.Checkpoint
	rev, e := r.Load(checkpointNamespace, checkpointKey, &cp.State)
	cp.Revision = rev
	return cp, e
}
