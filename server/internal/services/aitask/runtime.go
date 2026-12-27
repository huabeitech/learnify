// Package aitask owns scheduling and persistence for remote workers.
package aitask

import (
	"encoding/json"
	"errors"
	"learnify/server/internal/services/entitlement"
	"strconv"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
)

const (
	lease               = agentapi.LeaseDuration
	maxAttempts         = 12
	defaultTaskLifetime = 24 * time.Hour
	claimTimeout        = 5 * time.Second
	capacityRetryDelay  = 5 * time.Second
)

var (
	lock         = clause.Locking{Strength: "UPDATE"}
	skipLocked   = clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}
	ErrForbidden = errors.New("任务权限已失效")
	ErrLease     = errors.New("执行权已失效")
	ErrLimit     = errors.New("任务达到资源上限，请拆分资料")
	ErrConflict  = errors.New("重复操作的内容或版本不一致")
	ErrClosed    = errors.New("工作空间已关闭或过期")
)

type Key = agentapi.Key

type Definition struct {
	Preview      func(*model.AITask, agentapi.ProjectCandidate) (agentapi.ProjectPreview, error)
	ReserveModel func(*gorm.DB, *model.AITask) error
	// SingleResult tasks can read inputs and publish one validated JSON result.
	SingleResult func(*gorm.DB, *model.AITask, json.RawMessage) error
	Authorize    func(*gorm.DB, *model.AITask) error
	Input        func(*gorm.DB, *model.AITask) (json.RawMessage, error)
	Commit       func(*gorm.DB, *model.AITask, json.RawMessage) error
	Project      func(*gorm.DB, *model.AITask, Outcome) (time.Time, error)
}

func (d Definition) authorize(tx *gorm.DB, t *model.AITask) error {
	if d.Authorize == nil {
		return nil
	}
	return d.Authorize(tx, t)
}

type Registry map[Key]Definition
type Outcome struct{ Message string }
type Runtime struct {
	Task       model.AITask
	db         *gorm.DB
	definition Definition
}

func event(tx *gorm.DB, t *model.AITask, kind model.AIEventKind, name string) error {
	return repositories.Use(
		tx,
	).AITaskEvent.Create(
		&model.AITaskEvent{TaskID: t.ID, Attempt: t.Attempt, Kind: kind, Name: name},
	)
}

// FindRequest checks idempotency before expensive input uploads. Create repeats
// this check on a unique-key conflict to cover concurrent submissions.
func FindRequest(db *gorm.DB, t *model.AITask) (*model.AITask, error) {
	if tenant.ID(db) == 0 {
		return nil, tenant.ErrScope
	}
	a := repositories.Use(db).AITask
	old, err := a.Where(a.CreatedBy.Eq(t.CreatedBy), a.Kind.Eq(t.Kind), a.RequestKey.Eq(t.RequestKey)).
		First()
	if err != nil {
		return nil, err
	}
	if old.RequestHash != t.RequestHash {
		return nil, ErrConflict
	}
	return old, nil
}

// Create is called inside the business transaction. A zero quota opts out of persistence.
func Create(tx *gorm.DB, t *model.AITask, quota int64) error {
	return create(tx, t, quota, nil)
}

// Attach references only on the winning insert, never on an idempotent replay.
func create(tx *gorm.DB, t *model.AITask, quota int64, inputs []uint64) error {
	if tenant.ID(tx) == 0 || t.Kind == "" || t.Version < 1 || t.RequestKey == "" ||
		t.RequestHash == "" ||
		t.CreatedBy == "" ||
		quota < 0 {
		return ErrConflict
	}
	if f := entitlement.Feature(t.TaskKey()); f != "" {
		if err := entitlement.Preflight(tx, tenant.ID(tx), f); err != nil {
			return err
		}
	}
	if t.RequiredCapabilities == "" {
		t.RequiredCapabilities = "[]"
	}
	t.Status = model.AIQueued
	t.NextRunAt = time.Now()
	if t.Deadline.IsZero() {
		t.Deadline = t.NextRunAt.Add(defaultTaskLifetime)
	}
	if t.Input == "" {
		t.Input = "{}"
	}
	t.Result = "{}"
	q := repositories.Use(tx)
	if e := q.AITask.Clauses(clause.OnConflict{DoNothing: true}).Create(t); e != nil {
		return e
	}
	if t.ID == 0 {
		old, e := FindRequest(tx, t)
		if e != nil {
			return e
		}
		*t = *old
		return nil
	}
	if quota > 0 {
		space := model.AIWorkspace{
			TaskID: t.ID, Quota: quota, Status: model.WorkspaceActive,
			ExpiresAt: t.Deadline, CleanupAt: t.Deadline,
		}
		if e := q.AIWorkspace.Create(&space); e != nil {
			return e
		}
		for i, id := range inputs {
			if err := Reference(tx, space.ID, id, "inputs/"+strconv.Itoa(i+1)); err != nil {
				return err
			}
		}
	}
	return event(tx, t, model.AIStatusEvent, string(model.AIQueued))
}

func LockTask(tx *gorm.DB, id uint64, user string) (*model.AITask, error) {
	if tenant.ID(tx) == 0 {
		return nil, tenant.ErrScope
	}
	a := repositories.Use(tx).AITask
	return a.Clauses(lock).Where(a.ID.Eq(id), a.CreatedBy.Eq(user)).First()
}

// Events returns an incremental, owner-scoped audit of tool and status changes.
func (registry Registry) Events(
	db *gorm.DB,
	id uint64,
	user string,
	after uint64,
) ([]*model.AITaskEvent, error) {
	if tenant.ID(db) == 0 {
		return nil, tenant.ErrScope
	}
	q := repositories.Use(db)
	a := q.AITask
	t, e := a.Where(a.ID.Eq(id), a.CreatedBy.Eq(user)).First()
	if e != nil {
		return nil, e
	}
	d, ok := registry[t.TaskKey()]
	if !ok {
		return nil, ErrConflict
	}
	if e := d.authorize(db, t); e != nil {
		return nil, e
	}
	ev := q.AITaskEvent
	return ev.Where(ev.TaskID.Eq(id), ev.ID.Gt(after)).Order(ev.ID).Limit(100).Find()
}

// Preview is a pure rendering of an immutable input and a transient candidate.
// Resolve has checked the lease and organization. This operation cannot publish.
func (r *Runtime) Preview(candidate agentapi.ProjectCandidate) (agentapi.ProjectPreview, error) {
	if r.definition.Preview == nil || !r.Task.TaskKey().IsProjectSkill() ||
		agentapi.ValidateSkillJSON(candidate.Output) != nil {
		return agentapi.ProjectPreview{}, ErrConflict
	}
	return r.definition.Preview(&r.Task, candidate)
}

// Write fences every tool side effect, including delayed results of old runs.
func (r *Runtime) Write(fn func(*gorm.DB) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		t, e := LockTask(tx, r.Task.ID, r.Task.CreatedBy)
		if e != nil {
			return e
		}
		if !active(t, r.Task.Attempt) {
			return ErrLease
		}
		if r.definition.authorize(tx, t) != nil {
			return ErrForbidden
		}
		return fn(tx)
	})
}

func endRun(tx *gorm.DB, t *model.AITask, status model.AITaskStatus) error {
	a := repositories.Use(tx).AITaskRun
	_, err := a.Where(a.TaskID.Eq(t.ID), a.Attempt.Eq(t.Attempt), a.Status.Eq(string(model.AIRunning))).
		UpdateSimple(a.Status.Value(string(status)), a.FinishedAt.Value(time.Now()))
	return err
}

func transition(tx *gorm.DB, d Definition, t *model.AITask, o Outcome) error {
	q := repositories.Use(tx)
	a := q.AITask

	when := t.Deadline
	if d.Project != nil {
		until, e := d.Project(tx, t, o)
		if e != nil {
			return e
		}
		if !until.IsZero() {
			when = until
		}
	}
	if !t.Status.Active() {
		if e := endRun(tx, t, t.Status); e != nil {
			return e
		}
		w := q.AIWorkspace
		clean := when
		if t.Status == model.AICancelled {
			clean = time.Now()
		}
		_, e := w.Where(
			w.TaskID.Eq(t.ID),
			w.Status.In(string(model.WorkspaceActive), string(model.WorkspaceRetained)),
		).UpdateSimple(
			w.Status.Value(string(model.WorkspaceRetained)),
			w.ExpiresAt.Value(when),
			w.CleanupAt.Value(clean),
		)
		if e != nil {
			return e
		}
	}
	if _, e := a.Where(a.ID.Eq(t.ID)).UpdateSimple(
		a.Status.Value(string(t.Status)),
		a.Attempt.Value(t.Attempt),
		a.NextRunAt.Value(t.NextRunAt),
		a.Result.Value(t.Result),
		a.Deadline.Value(when),
		a.ErrorCode.Value(string(t.ErrorCode)),
	); e != nil {
		return e
	}
	return event(tx, t, model.AIStatusEvent, string(t.Status))
}

// Resume requires a locked task and the owning business to validate the request.
func Resume(tx *gorm.DB, t *model.AITask, input string) error {
	if (t.Status != model.AIFailed && t.Status != model.AIWaiting) ||
		!t.Deadline.After(time.Now()) ||
		t.Attempt >= maxAttempts {
		return ErrClosed
	}
	q := repositories.Use(tx)
	w := q.AIWorkspace
	space, e := w.Clauses(lock).Where(w.TaskID.Eq(t.ID)).First()
	if e == nil {
		if space.Status != model.WorkspaceRetained || !space.CleanupAt.After(time.Now()) {
			return ErrClosed
		}
		if _, e = w.Where(w.ID.Eq(space.ID)).UpdateSimple(w.Status.Value(string(model.WorkspaceActive))); e != nil {
			return e
		}
	} else if !errors.Is(e, gorm.ErrRecordNotFound) {
		return e
	}
	a := q.AITask
	if _, e = a.Where(a.ID.Eq(t.ID)).UpdateSimple(
		a.Status.Value(string(model.AIQueued)),
		a.Input.Value(input),
		a.ErrorCode.Value(""),
		a.NextRunAt.Value(time.Now()),
	); e != nil {
		return e
	}
	return event(tx, t, model.AIStatusEvent, string(model.AIQueued))
}

func (registry Registry) Cancel(db *gorm.DB, id uint64, user string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		t, e := LockTask(tx, id, user)
		if e != nil {
			return e
		}
		if t.Status == model.AICancelled {
			return nil
		}
		if t.Status == model.AISucceeded {
			return ErrClosed
		}
		d, ok := registry[t.TaskKey()]
		if !ok {
			return ErrConflict
		}
		if e := d.authorize(tx, t); e != nil {
			return e
		}
		t.Status = model.AICancelled
		return transition(tx, d, t, Outcome{Message: "任务已取消"})
	})
}
