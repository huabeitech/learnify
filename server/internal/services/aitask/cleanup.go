package aitask

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/logging"
	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"
)

const (
	cleanupBatch       = 50
	redactionBatch     = 100
	workerRetention    = 7 * 24 * time.Hour
	unclaimedUploadTTL = time.Hour
	disposeTimeout     = 30 * time.Second
	cleanupRetryBase   = 5 * time.Minute
	maxBackoffShift    = 5
)

var released = make(chan struct{}, 1)

// NotifyRelease wakes the local sweeper after the outer transaction commits.
// The database is authoritative if the notification is coalesced or lost.
func NotifyRelease() {
	select {
	case released <- struct{}{}:
	default:
	}
}

func Releases() <-chan struct{} { return released }

// Use the same eligibility predicates to find candidates and to recheck
// them under the task lock before changing ownership.
func dueWorkspaces(q *repositories.Query) repositories.IAIWorkspaceDo {
	w := q.AIWorkspace
	return w.Where(
		w.Status.In(string(model.WorkspaceRetained), string(model.WorkspaceCleaning)),
		w.CleanupAt.Lte(time.Now()),
	)
}

func abandonedTasks(q *repositories.Query, now time.Time) repositories.IAITaskDo {
	a := q.AITask
	return a.Where(
		a.Status.In(string(model.AIQueued), string(model.AIRunning)),
		a.Deadline.Lte(now),
		a.NextRunAt.Lte(now),
	)
}

// Cleanup can run on multiple replicas. A short claim closes the workspace;
// no database lock is held while contacting a storage provider.
func Cleanup(ctx context.Context, db *gorm.DB) error {
	db = db.WithContext(logging.PrivateSQL(ctx))
	q := repositories.Use(db)
	now := time.Now()
	// A compatible worker may never return. Close expired, unowned tasks
	// before sweeping workspaces. A running lease remains authoritative.
	if err := expireAbandoned(db, now); err != nil {
		return err
	}
	spaces, err := dueWorkspaces(q).Order(q.AIWorkspace.CleanupAt).
		Limit(cleanupBatch).
		Find()
	if err != nil {
		return err
	}
	workers := q.AIWorker
	_, err = workers.Where(workers.HeartbeatAt.Lt(now.Add(-workerRetention))).Delete()
	if err != nil {
		return err
	}
	var failures []error
	for _, s := range spaces {
		scoped := tenant.DB(db, tenant.WithOrganization(db.Statement.Context, s.OrganizationID))
		if e := cleanSpace(ctx, scoped, s); e != nil {
			failures = append(failures, e)
		}
	}
	f := q.AIWorkspaceFile
	// Unclaimed business uploads outlive the longest possible request/PUT.
	stale, e := f.Where(f.WorkspaceID.Eq(0), f.UpdatedAt.Lt(now.Add(-unclaimedUploadTTL))).
		Order(f.ID).
		Limit(redactionBatch).
		Find()
	if e != nil {
		return e
	}
	for _, item := range stale {
		scoped := tenant.DB(db, tenant.WithOrganization(db.Statement.Context, item.OrganizationID))
		a := repositories.Use(scoped).AIWorkspaceFile
		info, e := a.Where(a.ID.Eq(item.ID), a.WorkspaceID.Eq(0), a.UpdatedAt.Lt(now.Add(-unclaimedUploadTTL))).
			UpdateSimple(a.Status.Value(string(model.FileDeleting)))
		if e == nil && info.RowsAffected > 0 {
			e = dispose(ctx, scoped, item)
		}
		if e != nil {
			failures = append(failures, e)
		}
	}
	// Stateless tasks also have a finite event and input retention window.
	a := q.AITask
	rows, e := a.Where(
		a.Status.In(
			string(model.AIFailed), string(model.AISucceeded),
			string(model.AIWaiting), string(model.AICancelled),
		),
		a.Deadline.Lte(now), a.Input.Neq("null"),
	).
		Limit(redactionBatch).
		Find()
	if e != nil {
		return e
	}
	for _, t := range rows {
		scoped := tenant.DB(db, tenant.WithOrganization(db.Statement.Context, t.OrganizationID))
		e = scoped.Transaction(func(tx *gorm.DB) error {
			locked, e := LockTask(tx, t.ID, t.CreatedBy)
			if e != nil {
				return e
			}
			if locked.Status != t.Status || locked.Deadline.After(time.Now()) {
				return nil
			}
			return redact(tx, t.ID)
		})
		if e != nil {
			failures = append(failures, e)
		}
	}
	return errors.Join(failures...)
}

func redact(tx *gorm.DB, task uint64) error {
	q := repositories.Use(tx)
	op := q.AITaskOperation
	if _, e := op.Where(op.TaskID.Eq(task)).Delete(); e != nil {
		return e
	}
	ev := q.AITaskEvent
	if _, e := ev.Where(ev.TaskID.Eq(task)).Delete(); e != nil {
		return e
	}
	a := q.AITask
	_, e := a.Where(a.ID.Eq(task)).UpdateSimple(a.Input.Value("null"))
	return e
}

func dispose(ctx context.Context, db *gorm.DB, f *model.AIWorkspaceFile) error {
	if f.Ownership == model.FileOwned {
		timeout, cancel := context.WithTimeout(ctx, disposeTimeout)
		defer cancel()
		if e := location(f).Delete(timeout); e != nil {
			return e
		}
	}
	return db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.Attachment
		if f.Ownership == model.FileOwned && f.AttachmentID != 0 {
			if _, e := a.Where(a.ID.Eq(f.AttachmentID), a.ObjectKey.Eq(f.ObjectKey), a.StorageType.Eq(f.Provider)).Delete(); e != nil {
				return e
			}
		}
		files := q.AIWorkspaceFile
		_, e := files.Where(files.ID.Eq(f.ID), files.WorkspaceID.Eq(f.WorkspaceID)).Delete()
		return e
	})
}

func cleanSpace(ctx context.Context, db *gorm.DB, s *model.AIWorkspace) error {
	claimed := false
	err := db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		a := q.AITask
		t, e := a.Clauses(skipLocked).Where(a.ID.Eq(s.TaskID)).First()
		if errors.Is(e, gorm.ErrRecordNotFound) {
			return nil
		}
		if e != nil {
			return e
		}
		if t.Status.Active() {
			return nil
		}
		w := q.AIWorkspace
		delay := cleanupRetryBase << min(s.Failures, maxBackoffShift)
		info, e := dueWorkspaces(q).Where(w.ID.Eq(s.ID)).UpdateSimple(
			w.Status.Value(string(model.WorkspaceCleaning)),
			w.CleanupAt.Value(time.Now().Add(delay)),
			w.Failures.Value(s.Failures+1),
		)
		claimed = info.RowsAffected > 0
		return e
	})
	if err != nil || !claimed {
		return err
	}
	f := repositories.Use(db).AIWorkspaceFile
	files, e := f.Where(f.WorkspaceID.Eq(s.ID)).Order(f.ID).Find()
	if e != nil {
		return e
	}
	var failures []error
	pending := false
	for _, item := range files {
		// Keep the physical receipt through the upload fence and a second sweep.
		if item.Status == model.FilePending {
			if time.Since(item.UpdatedAt) > uploadTimeout {
				if e = location(item).Delete(ctx); e != nil {
					failures = append(failures, e)
					continue
				}
				if _, e = f.Where(f.ID.Eq(item.ID)).UpdateSimple(f.Status.Value(string(model.FileDeleting))); e != nil {
					return e
				}
			}
			pending = true
			continue
		}
		if item.Status == model.FileDeleting && time.Since(item.UpdatedAt) < uploadTimeout {
			pending = true
			continue
		}
		if e = dispose(ctx, db, item); e != nil {
			failures = append(failures, e)
		}
	}
	if pending || len(failures) > 0 {
		return errors.Join(failures...)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if e := redact(tx, s.TaskID); e != nil {
			return e
		}
		w := q.AIWorkspace
		state := q.AIWorkspaceState
		if _, e := state.Where(state.WorkspaceID.Eq(s.ID)).Delete(); e != nil {
			return e
		}
		_, e := w.Where(w.ID.Eq(s.ID), w.Status.Eq(string(model.WorkspaceCleaning))).
			UpdateSimple(w.Status.Value(string(model.WorkspaceDeleted)), w.Reserved.Value(0), w.Used.Value(0), w.Failures.Value(0))
		return e
	})
}

func expireAbandoned(db *gorm.DB, now time.Time) error {
	tasks, err := abandonedTasks(repositories.Use(db), now).Limit(cleanupBatch).Find()
	if err != nil {
		return err
	}
	for _, row := range tasks {
		scoped := tenant.DB(db, tenant.WithOrganization(db.Statement.Context, row.OrganizationID))
		err = scoped.Transaction(func(tx *gorm.DB) error {
			q := repositories.Use(tx)
			t, e := abandonedTasks(q, now).Clauses(skipLocked).Where(q.AITask.ID.Eq(row.ID)).First()
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return nil
			}
			if e != nil {
				return e
			}
			t.Status = model.AICancelled
			t.ErrorCode = model.AIExpired
			return transition(tx, Definition{}, t, Outcome{})
		})
		if err != nil {
			return err
		}
	}
	return nil
}
