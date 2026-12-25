package aitask

import (
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
	"gorm.io/gen/field"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/logging"
	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
)

// Match versioned pairs. Separate IN clauses would admit combinations that
// the Worker never registered.
func (worker Worker) nextTask(tx *gorm.DB, now time.Time) (*model.AITask, error) {
	a := repositories.Use(tx).AITask
	keys := slices.Collect(maps.Keys(worker.Registry))
	if len(keys) == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	match := func(key Key) repositories.IAITaskDo {
		return a.Where(a.Kind.Eq(key.Kind), a.Version.Eq(key.Version))
	}
	// Start with Where. A single OR clause in GORM can also disjoin
	// the capability predicate from the version constraint.
	supported := match(keys[0])
	for _, key := range keys[1:] {
		supported = supported.Or(match(key))
	}
	caps := JSONList(worker.Capabilities)
	required := a.RequiredCapabilities.RawExpr()
	// GORM Gen has no JSON array containment filter. SQLite backs the in-memory tests.
	matches := field.NewUnsafeFieldRaw("? <@ ?::jsonb", required, caps)
	if tx.Name() == "sqlite" {
		matches = field.NewUnsafeFieldRaw(
			"? IS NOT NULL AND NOT EXISTS (SELECT 1 FROM json_each(?) WHERE value NOT IN (SELECT value FROM json_each(?)))",
			required,
			required,
			caps,
		)
	}
	return a.Clauses(skipLocked).Where(supported, matches).
		Where(a.Status.In(string(model.AIQueued), string(model.AIRunning)), a.NextRunAt.Lte(now)).
		Order(a.NextRunAt, a.ID).First()
}

func (worker Worker) claim(ctx context.Context, db *gorm.DB, claimID string) (*Runtime, error) {
	db = db.WithContext(logging.PrivateSQL(ctx))
	var rt *Runtime
	// Bound slot-lock and query waits independently of the execution deadline.
	claimCtx, cancel := context.WithTimeout(db.Statement.Context, claimTimeout)
	defer cancel()
	err := db.WithContext(claimCtx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		t, e := worker.nextTask(tx, now)
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil
		}
		if e != nil {
			return e
		}
		tx = tenant.DB(tx, tenant.WithOrganization(tx.Statement.Context, t.OrganizationID))
		q := repositories.Use(tx)
		a := q.AITask
		d, ok := worker.Registry[t.TaskKey()]
		if !ok {
			return ErrConflict
		}
		// Close the old run before postponing or taking over the task.
		if t.Status == model.AIRunning {
			if e = endRun(tx, t, model.AIInterrupted); e != nil {
				return e
			}
			t.Status = model.AIQueued
		}
		// Serialize slot checks per organization without blocking unrelated tenants.
		if tx.Name() == "postgres" {
			if e = tx.Exec("SELECT pg_advisory_xact_lock(?)", -int64(t.OrganizationID)).Error; e != nil {
				return e
			}
		}
		n, e := a.Where(a.Status.Eq(string(model.AIRunning)), a.NextRunAt.Gt(now)).Count()
		if e != nil {
			return e
		}
		if n >= int64(config.Current().Agent.Limits().MaxConcurrent) {
			_, e = a.Where(a.ID.Eq(t.ID)).
				UpdateSimple(a.Status.Value(string(model.AIQueued)), a.NextRunAt.Value(now.Add(capacityRetryDelay)))
			return e
		}
		if !t.Deadline.After(now) || t.Attempt >= maxAttempts {
			t.Status = model.AIFailed
			t.ErrorCode = model.AILimit
			return transition(tx, d, t, Outcome{Message: ErrLimit.Error()})
		}
		if d.authorize(tx, t) != nil {
			t.Status = model.AIFailed
			t.ErrorCode = model.AIPermission
			return transition(tx, d, t, Outcome{Message: ErrForbidden.Error()})
		}
		t.Attempt++
		t.Status = model.AIRunning
		t.NextRunAt = now.Add(lease)
		run := model.AITaskRun{
			WorkerID:   worker.ID,
			TaskID:     t.ID,
			Attempt:    t.Attempt,
			ClaimID:    claimID,
			LeaseToken: uuid.NewString(),
			Status:     model.AIRunning,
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
