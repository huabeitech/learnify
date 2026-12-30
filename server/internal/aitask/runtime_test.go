package aitask

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
	"learnify/shared/agentapi"
)

func (reg Registry) claim(db *gorm.DB) (*Runtime, error) {
	return (Worker{ID: uuid.NewString(), Registry: reg}).claim(
		context.Background(),
		db,
		uuid.NewString(),
	)
}

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func setup(t *testing.T) (*gorm.DB, *gorm.DB) {
	t.Helper()
	db, e := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	must(t, e)
	conn, e := db.DB()
	must(t, e)
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = conn.Close() })
	must(t, db.AutoMigrate(model.Models...))
	tenant.Register(db)
	must(t, entitlement.Provision(db, 11, 0))
	config.SetCurrent(
		&config.Config{
			AppEnv: "test",
			Storage: config.StorageConfig{
				Provider: "local",
				Local:    config.LocalStorageConfig{Dir: t.TempDir()},
			},
		},
	)
	return db, tenant.DB(db, tenant.WithOrganization(t.Context(), 11))
}

func submit(t *testing.T, db *gorm.DB, quota int64) model.AITask {
	t.Helper()
	a := model.AITask{
		Kind:        "summary",
		Version:     1,
		RequestKey:  uuid.NewString(),
		CreatedBy:   uuid.NewString(),
		RequestHash: "revision1",
	}
	must(t, db.Transaction(func(tx *gorm.DB) error { return Create(tx, &a, quota) }))
	return a
}

func TestSummaryAgent(t *testing.T) {
	db, scope := setup(t)
	for _, quota := range []int64{0, 100} {
		a := submit(t, scope, quota)
		retry := a
		retry.ID = 0
		must(t, Create(scope, &retry, quota))
		if retry.ID != a.ID {
			t.Fatal("duplicate task")
		}
		retry.ID = 0
		retry.RequestHash = "different"
		if !errors.Is(Create(scope, &retry, quota), ErrConflict) {
			t.Fatal("changed request accepted")
		}
		registry := Registry{{Kind: "summary", Version: 1}: {}}
		r, e := registry.claim(db)
		must(t, e)
		if quota > 0 {
			if e := r.Write(func(tx *gorm.DB) error { return r.Save(tx, "summary", "result", 0, "one") }); e != nil {
				t.Fatal(e)
			}
			var text string
			rev, e := r.Load("summary", "result", &text)
			must(t, e)
			if text != "one" || rev != 1 {
				t.Fatalf("bad checkpoint %q", text)
			}
			if !errors.Is(
				r.Write(
					func(tx *gorm.DB) error { return r.Save(tx, "summary", "result", 0, "two") },
				),
				ErrConflict,
			) {
				t.Fatal("stale update")
			}
		}
		op := uuid.NewString()
		for range 2 {
			_, e = r.Reserve(op, agentapi.Reserve{Tool: "summarize"})
			must(t, e)
		}
		_, e = r.Finish(uuid.NewString(), agentapi.Finish{Status: "succeeded"})
		must(t, e)
		events, err := registry.Events(scope, a.ID, a.CreatedBy, 0)
		must(t, err)
		if len(events) < 3 || events[len(events)-1].Name != "succeeded" {
			t.Fatal("missing status history")
		}
		delta, err := registry.Events(scope, a.ID, a.CreatedBy, events[len(events)-2].ID)
		must(t, err)
		if len(delta) != 1 || delta[0].ID != events[len(events)-1].ID {
			t.Fatal("event cursor")
		}
		if _, err = registry.Events(scope, a.ID, uuid.NewString(), 0); !errors.Is(
			err,
			gorm.ErrRecordNotFound,
		) {
			t.Fatal("another user read events")
		}
		q := repositories.Use(scope)
		w := q.AIWorkspace
		spaces, e := w.Where(w.TaskID.Eq(a.ID)).Count()
		must(t, e)
		if (spaces == 1) != (quota > 0) {
			t.Fatal("unexpected workspace")
		}
		row, e := LockTask(scope, a.ID, a.CreatedBy)
		must(t, e)
		if row.Status != "succeeded" {
			t.Fatal(row)
		}
		if _, e = LockTask(tenant.DB(db, tenant.WithOrganization(t.Context(), 12)), a.ID, a.CreatedBy); !errors.Is(
			e,
			gorm.ErrRecordNotFound,
		) {
			t.Fatal("tenant escape")
		}
		if _, e = LockTask(scope, a.ID, uuid.NewString()); !errors.Is(e, gorm.ErrRecordNotFound) {
			t.Fatal("owner escape")
		}
		n, e := q.PaperImport.Count()
		must(t, e)
		if n != 0 {
			t.Fatal("summary created paper records")
		}
	}
}

func TestTakeoverAdoptionAndCleanup(t *testing.T) {
	db, scope := setup(t)
	a := submit(t, scope, 10)
	registry := Registry{
		{Kind: "summary", Version: 1}: Definition{},
	}
	first, e := registry.claim(db)
	must(t, e)
	if first == nil {
		t.Fatal("no claim")
	}
	ctx := t.Context()
	ref, e := first.Put(ctx, "out/a.png", "asset", []byte("one"), nil)
	must(t, e)
	other, e := first.Put(ctx, "out/b.txt", "temporary", []byte("two"), nil)
	must(t, e)
	if _, e = first.Put(ctx, "out/b.txt", "temporary", []byte("oops"), nil); !errors.Is(
		e,
		ErrConflict,
	) {
		t.Fatal(e)
	}
	if _, e = first.Put(ctx, "../hidden", "asset", []byte("one"), nil); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	if _, e = first.Put(ctx, "out/c.txt", "temporary", []byte("large"), nil); !errors.Is(
		e,
		ErrLimit,
	) {
		t.Fatal(e)
	}
	q := repositories.Use(scope)
	task := q.AITask
	_, e = task.Where(task.ID.Eq(a.ID)).
		UpdateSimple(task.NextRunAt.Value(time.Now().Add(-time.Minute)))
	must(t, e)
	second, e := registry.claim(db)
	must(t, e)
	if second == nil || second.Task.Attempt != 2 {
		t.Fatal("not reclaimed")
	}
	if e = first.Renew(); !errors.Is(e, ErrLease) {
		t.Fatal(e)
	}
	again, e := second.Put(ctx, "out/a.png", "asset", []byte("one"), nil)
	must(t, e)
	if again != ref {
		t.Fatal("duplicate object")
	}
	src, _, e := second.Open(ctx, "out/a.png")
	must(t, e)
	b, e := io.ReadAll(src)
	must(t, e)
	_ = src.Close()
	if string(b) != "one" {
		t.Fatal("wrong content")
	}
	f := q.AIWorkspaceFile
	temp, e := f.Where(f.Operation.Eq(other)).First()
	must(t, e)
	adopted, e := f.Where(f.Operation.Eq(ref)).First()
	must(t, e)
	must(t, second.Write(func(tx *gorm.DB) error {
		tsk := second.Task
		tsk.Status = "succeeded"
		return transition(tx, second.definition, &tsk, Outcome{})
	}))
	injected := errors.New("rollback")
	e = scope.Transaction(func(tx *gorm.DB) error {
		_, e := Adopt(tx, a.ID, []string{ref})
		if e != nil {
			return e
		}
		return injected
	})
	if !errors.Is(e, injected) {
		t.Fatal(e)
	}
	must(t, scope.Transaction(func(tx *gorm.DB) error {
		refs, e := Adopt(tx, a.ID, []string{ref, ref})
		if e != nil {
			return e
		}
		if len(refs) != 1 {
			return ErrConflict
		}
		return Release(tx, a.ID)
	}))
	must(t, Release(scope, a.ID))
	// Fail one physical delete. The receipt and quota must survive for retry.
	_, e = f.Where(f.ID.Eq(temp.ID)).UpdateSimple(f.Provider.Value("missing"))
	must(t, e)
	if Cleanup(ctx, db) == nil {
		t.Fatal("lost physical delete error")
	}
	pending, e := f.Where(f.ID.Eq(temp.ID)).First()
	must(t, e)
	if pending.Status != "ready" {
		t.Fatal("deleted a failed receipt")
	}
	_, e = f.Where(f.ID.Eq(temp.ID)).UpdateSimple(f.Provider.Value(temp.Provider))
	must(t, e)
	wq := q.AIWorkspace
	_, e = wq.Where(wq.TaskID.Eq(a.ID)).
		UpdateSimple(wq.CleanupAt.Value(time.Now().Add(-time.Minute)))
	must(t, e)
	must(t, Cleanup(ctx, db))
	must(t, Cleanup(ctx, db))
	if _, e = location(temp).Stat(ctx); !errors.Is(e, fs.ErrNotExist) {
		t.Fatal(e)
	}
	_, e = location(adopted).Stat(ctx)
	must(t, e)
	space := q.AIWorkspace
	w, e := space.Where(space.TaskID.Eq(a.ID)).First()
	must(t, e)
	if w.Status != "deleted" || w.Used != 0 || w.Reserved != 0 {
		t.Fatal(w)
	}
}

func TestCancelledPendingUpload(t *testing.T) {
	db, scope := setup(t)
	a := submit(t, scope, 10)
	registry := Registry{
		{Kind: "summary", Version: 1}: Definition{},
	}
	r, e := registry.claim(db)
	must(t, e)
	q := repositories.Use(scope)
	w, e := Space(scope, a.ID)
	must(t, e)
	file, e := reserve(scope, storage.AgentWorkspace, "late.png", []byte("abc"))
	must(t, e)
	file.WorkspaceID = w.ID
	file.UpdatedAt = time.Now().Add(-time.Hour)
	must(t, q.AIWorkspaceFile.Create(file))
	must(t, registry.Cancel(scope, a.ID, a.CreatedBy))
	if !errors.Is(r.Renew(), ErrLease) {
		t.Fatal("cancelled writer")
	}
	must(t, Cleanup(t.Context(), db))
	after, e := q.AIWorkspaceFile.Where(q.AIWorkspaceFile.ID.Eq(file.ID)).First()
	must(t, e)
	if after.Status != "deleting" {
		t.Fatal(after.Status)
	}
	must(t, upload(t.Context(), file, []byte("abc"), false))
	ws := q.AIWorkspace
	must(
		t,
		scope.Model(&model.AIWorkspaceFile{}).
			Where("id = ?", file.ID).
			UpdateColumn("updated_at", time.Now().Add(-time.Hour)).
			Error,
	)
	_, e = ws.Where(ws.ID.Eq(w.ID)).UpdateSimple(ws.CleanupAt.Value(time.Now().Add(-time.Hour)))
	must(t, e)

	must(t, Cleanup(t.Context(), db))
	_, e = location(file).Stat(t.Context())
	if !errors.Is(e, fs.ErrNotExist) {
		t.Fatal("late file not removed", e)
	}
}

func TestDiscardUnclaimedInputs(t *testing.T) {
	_, scope := setup(t)
	ctx := t.Context()
	first, e := StageInput(scope, storage.AgentWorkspace, "item.txt", []byte("one"))
	must(t, e)
	extra, e := StageInput(scope, storage.AgentWorkspace, "item.txt", []byte("two"))
	must(t, e)
	_, e = AcceptInput(scope, uuid.NewString(), "item.txt", []byte("one"), first.ID)
	must(t, e)
	DiscardInputs(scope, []*model.AIWorkspaceFile{first, extra})
	if _, e = location(extra).Stat(ctx); !errors.Is(e, fs.ErrNotExist) {
		t.Fatal("unbound file survived", e)
	}
	_, e = location(first).Stat(ctx)
	must(t, e)
}

func TestNoLeaseRevivalAfterPostponement(t *testing.T) {
	db, scope := setup(t)
	a := submit(t, scope, 10)
	reg := Registry{
		{Kind: "summary", Version: 1}: {},
	}
	r, e := reg.claim(db)
	must(t, e)
	task := repositories.Use(scope).AITask
	_, e = task.Where(task.ID.Eq(a.ID)).
		UpdateSimple(task.NextRunAt.Value(time.Now().Add(-time.Minute)))
	must(t, e)
	other := Registry{}
	_, e = other.claim(db)
	must(t, e)
	if !errors.Is(r.Renew(), ErrLease) {
		t.Fatal("stale lease revived")
	}
}

func TestRevokedPermissionStopsWrites(t *testing.T) {
	db, scope := setup(t)
	a := submit(t, scope, 10)
	active := true
	denied := errors.New("revoked")
	reg := Registry{{Kind: "summary", Version: 1}: {
		Authorize: func(*gorm.DB, *model.AITask) error {
			if !active {
				return denied
			}
			return nil
		},
	}}
	r, e := reg.claim(db)
	must(t, e)
	active = false
	_, e = r.Put(t.Context(), "out.txt", "output", []byte("out"), nil)
	if !errors.Is(e, ErrForbidden) {
		t.Fatal("revoked writer", e)
	}
	_, e = r.Finish(uuid.NewString(), agentapi.Finish{Status: "succeeded"})
	if !errors.Is(e, ErrForbidden) {
		t.Fatal("unauthorized completion", e)
	}
	task, e := LockTask(scope, a.ID, a.CreatedBy)
	must(t, e)
	if task.Status != "failed" || task.ErrorCode != "permission" {
		t.Fatal(task)
	}
}

func TestWorkerInterruptionAndExpiry(t *testing.T) {
	db, scope := setup(t)
	a := submit(t, scope, 100)
	key := Key{Kind: "summary", Version: 1}
	def := Definition{}
	worker := Worker{ID: uuid.NewString(), Registry: Registry{{Kind: "summary", Version: 2}: def}}
	r, e := worker.claim(t.Context(), db, uuid.NewString())
	must(t, e)
	if r != nil {
		t.Fatal("wrong version claimed task")
	}
	worker.Registry[key] = def
	r, e = worker.claim(t.Context(), db, uuid.NewString())
	must(t, e)
	if r == nil {
		t.Fatal("missing lease")
	}
	_, e = r.Finish(uuid.NewString(), agentapi.Finish{Status: "release"})
	must(t, e)
	q := repositories.Use(scope)
	attempt, e := q.AITaskRun.First()
	must(t, e)
	if attempt.WorkerID != worker.ID || attempt.Status != "interrupted" {
		t.Fatal("lost execution identity")
	}
	next, e := worker.claim(t.Context(), db, uuid.NewString())
	must(t, e)
	if next == nil || next.Task.Attempt != 2 || next.Task.ID != a.ID {
		t.Fatal("not requeued")
	}
	if !errors.Is(r.Renew(), ErrLease) {
		t.Fatal("old worker wrote")
	}
	task := q.AITask
	past := time.Now().Add(-time.Minute)
	_, e = task.Where(task.ID.Eq(a.ID)).
		UpdateSimple(task.Deadline.Value(past), task.NextRunAt.Value(past))
	must(t, e)
	must(t, Cleanup(t.Context(), db))
	space, e := q.AIWorkspace.First()
	must(t, e)
	if space.Status != "deleted" {
		t.Fatal("abandoned workspace", space.Status)
	}
}

func TestClaimMatchesVersionPairsAndCapabilities(t *testing.T) {
	db, scope := setup(t)
	create := func(kind string, version int, capability string) uint64 {
		task := model.AITask{
			Kind: kind, Version: version, RequestKey: uuid.NewString(), CreatedBy: uuid.NewString(),
			RequestHash: "test", RequiredCapabilities: JSONList([]string{capability}),
		}
		must(t, Create(scope, &task, 0))
		return task.ID
	}
	create("summary", 2, "text")
	create("extract", 1, "text")
	create("summary", 1, "pdf")
	create("extract", 2, "pdf")
	want := create("extract", 2, "text")
	w := Worker{ID: uuid.NewString(), Capabilities: []string{"text"},
		Registry: Registry{{Kind: "summary", Version: 1}: {}, {Kind: "extract", Version: 2}: {}},
	}
	rt, err := w.claim(t.Context(), db, uuid.NewString())
	must(t, err)
	if rt == nil || rt.Task.ID != want {
		t.Fatal("selected an unsupported task")
	}
	rt, err = w.claim(t.Context(), db, uuid.NewString())
	must(t, err)
	if rt != nil {
		t.Fatalf("unexpected second task: %d", rt.Task.ID)
	}
}

func TestWorkerCapabilitiesAreNotPooled(t *testing.T) {
	workers := Workers{{agentapi.CapabilityPDF: true}, {agentapi.CapabilityDOCX: true}}
	if !workers.Supports() || !workers.Supports(agentapi.CapabilityDOCX) ||
		Workers(nil).Supports() {
		t.Fatal("unexpected worker availability")
	}
	if workers.Supports(agentapi.CapabilityPDF, agentapi.CapabilityDOCX) {
		t.Fatal("capabilities from separate workers combined")
	}
	workers[1][agentapi.CapabilityPDF] = true
	if !workers.Supports(agentapi.CapabilityPDF, agentapi.CapabilityDOCX) {
		t.Fatal("worker with all capabilities did not match")
	}
}
