// Package aitask owns scheduling and persistence for remote workers.
package aitask

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/config"
	"learnify/server/internal/logging"
	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
)

const lease = agentapi.LeaseDuration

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
	// FinalResult completes a task in the same transaction as SingleResult.
	FinalResult bool
	// SingleResult tasks have no workspace and publish one validated JSON result.
	SingleResult func(*gorm.DB, *model.AITask, json.RawMessage) error
	ReserveModel func(*gorm.DB, *model.AITask) error
	Authorize    func(*gorm.DB, *model.AITask) error
	Input        func(*gorm.DB, *model.AITask) (json.RawMessage, error)
	Commit       func(*gorm.DB, *model.AITask, json.RawMessage) error
	Project      func(*gorm.DB, *model.AITask, Outcome) (time.Time, error)
}

type Registry map[Key]Definition
type Outcome struct{ Message string }
type Runtime struct {
	Task       model.AITask
	db         *gorm.DB
	definition Definition
}

func event(tx *gorm.DB, t *model.AITask, kind, name string) error {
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
	if tenant.ID(tx) == 0 || t.Kind == "" || t.Version < 1 || t.RequestKey == "" ||
		t.RequestHash == "" ||
		t.CreatedBy == "" ||
		quota < 0 {
		return ErrConflict
	}
	if t.RequiredCapabilities == "" {
		t.RequiredCapabilities = "[]"
	}
	t.Status = "queued"
	t.NextRunAt = time.Now()
	if t.Deadline.IsZero() {
		t.Deadline = t.NextRunAt.Add(24 * time.Hour)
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
		if e := q.AIWorkspace.Create(&model.AIWorkspace{TaskID: t.ID, Quota: quota, Status: "active", ExpiresAt: t.Deadline, CleanupAt: t.Deadline}); e != nil {
			return e
		}
	}
	return event(tx, t, "status", "queued")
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
	d, ok := registry[Key{Kind: t.Kind, Version: t.Version}]
	if !ok {
		return nil, ErrConflict
	}
	if d.Authorize != nil {
		if e = d.Authorize(db, t); e != nil {
			return nil, e
		}
	}
	ev := q.AITaskEvent
	return ev.Where(ev.TaskID.Eq(id), ev.ID.Gt(after)).Order(ev.ID).Limit(100).Find()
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
		if auth := r.definition.Authorize; auth != nil && auth(tx, t) != nil {
			return ErrForbidden
		}
		return fn(tx)
	})
}

func endRun(tx *gorm.DB, t *model.AITask, status string) error {
	a := repositories.Use(tx).AITaskRun
	_, err := a.Where(a.TaskID.Eq(t.ID), a.Attempt.Eq(t.Attempt), a.Status.Eq("running")).
		UpdateSimple(a.Status.Value(status), a.FinishedAt.Value(time.Now()))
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
	if t.Status != "running" && t.Status != "queued" {
		if e := endRun(tx, t, t.Status); e != nil {
			return e
		}
		w := q.AIWorkspace
		next := "retained"
		clean := when
		if t.Status == "cancelled" {
			clean = time.Now()
		}
		if _, e := w.Where(w.TaskID.Eq(t.ID), w.Status.In("active", "retained")).UpdateSimple(w.Status.Value(next), w.ExpiresAt.Value(when), w.CleanupAt.Value(clean)); e != nil {
			return e
		}
	}
	if _, e := a.Where(a.ID.Eq(t.ID)).UpdateSimple(
		a.Status.Value(t.Status),
		a.Attempt.Value(t.Attempt),
		a.NextRunAt.Value(t.NextRunAt),
		a.Result.Value(t.Result),
		a.Deadline.Value(when),
		a.ErrorCode.Value(t.ErrorCode),
	); e != nil {
		return e
	}
	return event(tx, t, "status", t.Status)
}

func (worker Worker) claim(ctx context.Context, db *gorm.DB, claimID string) (*Runtime, error) {
	db = db.WithContext(logging.PrivateSQL(ctx))
	registry := worker.Registry
	var rt *Runtime
	// Bound slot-lock and query waits independently of the execution deadline.
	claimCtx, cancel := context.WithTimeout(db.Statement.Context, 5*time.Second)
	defer cancel()
	err := db.WithContext(claimCtx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.AITask
		now := time.Now()
		var supported repositories.IAITaskDo
		for key := range registry {
			match := a.Where(a.Kind.Eq(key.Kind), a.Version.Eq(key.Version))
			if supported == nil {
				supported = match
			} else {
				supported = supported.Or(match)
			}
		}
		if supported == nil {
			return nil
		}
		// JSON array containment isn't supported by the generated string field.
		// SQLite is used by the in-memory service tests.
		var caps gen.Condition = field.NewUnsafeFieldRaw("? <@ ?::jsonb", a.RequiredCapabilities.RawExpr(), JSONList(worker.Capabilities))
		if tx.Name() == "sqlite" {
			caps = field.NewUnsafeFieldRaw(
				"? IS NOT NULL AND NOT EXISTS (SELECT 1 FROM json_each(?) WHERE value NOT IN (SELECT value FROM json_each(?)))",
				a.RequiredCapabilities.RawExpr(),
				a.RequiredCapabilities.RawExpr(),
				JSONList(worker.Capabilities),
			)
		}
		t, e := a.Clauses(skipLocked).Where(supported, caps).
			Where(a.Status.In("queued", "running"), a.NextRunAt.Lte(now)).
			Order(a.NextRunAt, a.ID).
			First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil
		}
		if e != nil {
			return e
		}
		tx = tenant.DB(tx, tenant.WithOrganization(tx.Statement.Context, t.OrganizationID))
		q = repositories.Use(tx)
		a = q.AITask
		d := registry[Key{Kind: t.Kind, Version: t.Version}]
		// Close the old run before postponing or taking over the task.
		if t.Status == "running" {
			if e = endRun(tx, t, "interrupted"); e != nil {
				return e
			}
			t.Status = "queued"
		}
		// Serialize slot checks per organization without blocking unrelated tenants.
		if tx.Name() == "postgres" {
			if e = tx.Exec("SELECT pg_advisory_xact_lock(?)", -int64(t.OrganizationID)).Error; e != nil {
				return e
			}
		}
		n, e := a.Where(a.Status.Eq("running"), a.NextRunAt.Gt(now)).Count()
		if e != nil {
			return e
		}
		if n >= int64(config.Current().Agent.Limits().MaxConcurrent) {
			_, e = a.Where(a.ID.Eq(t.ID)).
				UpdateSimple(a.Status.Value("queued"), a.NextRunAt.Value(now.Add(5*time.Second)))
			return e
		}
		if !t.Deadline.After(now) || t.Attempt >= 12 {
			t.Status = "failed"
			t.ErrorCode = "limit"
			return transition(tx, d, t, Outcome{Message: ErrLimit.Error()})
		}
		if d.Authorize != nil && d.Authorize(tx, t) != nil {
			t.Status = "failed"
			t.ErrorCode = "permission"
			return transition(tx, d, t, Outcome{Message: "任务权限已失效"})
		}
		t.Attempt++
		t.Status = "running"
		t.NextRunAt = now.Add(lease)
		run := model.AITaskRun{
			WorkerID:   worker.ID,
			TaskID:     t.ID,
			Attempt:    t.Attempt,
			ClaimID:    claimID,
			LeaseToken: uuid.NewString(),
			Status:     "running",
			StartedAt:  now,
		}
		if e = q.AITaskRun.Create(&run); e != nil {
			return e
		}
		if e = transition(tx, d, t, Outcome{}); e != nil {
			return e
		}
		runCtx := tenant.WithOrganization(db.Statement.Context, t.OrganizationID)
		rt = &Runtime{Task: *t, db: tenant.DB(db, runCtx), definition: d}
		return nil
	})
	return rt, err
}

// Resume requires a locked task and the owning business to validate the request.
func Resume(tx *gorm.DB, t *model.AITask, input string) error {
	if (t.Status != "failed" && t.Status != "waiting") || !t.Deadline.After(time.Now()) ||
		t.Attempt >= 12 {
		return ErrClosed
	}
	q := repositories.Use(tx)
	w := q.AIWorkspace
	space, e := w.Clauses(lock).Where(w.TaskID.Eq(t.ID)).First()
	if e == nil {
		if space.Status != "retained" || !space.CleanupAt.After(time.Now()) {
			return ErrClosed
		}
		if _, e = w.Where(w.ID.Eq(space.ID)).UpdateSimple(w.Status.Value("active")); e != nil {
			return e
		}
	} else if !errors.Is(e, gorm.ErrRecordNotFound) {
		return e
	}
	a := q.AITask
	if _, e = a.Where(a.ID.Eq(t.ID)).UpdateSimple(
		a.Status.Value("queued"),
		a.Input.Value(input),
		a.ErrorCode.Value(""),
		a.NextRunAt.Value(time.Now()),
	); e != nil {
		return e
	}
	return event(tx, t, "status", "queued")
}

func (registry Registry) Cancel(db *gorm.DB, id uint64, user string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		t, e := LockTask(tx, id, user)
		if e != nil {
			return e
		}
		if t.Status == "cancelled" {
			return nil
		}
		if t.Status == "succeeded" {
			return ErrClosed
		}
		d, ok := registry[Key{Kind: t.Kind, Version: t.Version}]
		if !ok {
			return ErrConflict
		}
		if d.Authorize != nil {
			if e = d.Authorize(tx, t); e != nil {
				return e
			}
		}
		t.Status = "cancelled"
		return transition(tx, d, t, Outcome{Message: "任务已取消"})
	})
}
