package agent

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
	"learnify/shared/paperimport"
)

// SQLite cannot reproduce PostgreSQL row and advisory locks. Use an isolated,
// randomly named schema on an explicitly supplied test server. Both workers
// and both uploaders use real connections. No external model call is made.
func TestConcurrentPaperSubmission(t *testing.T) {
	dsn := os.Getenv("LEARNIFY_AGENT_TEST_DSN")
	if dsn == "" {
		t.Skip("supply a test PostgreSQL DSN for concurrent worker checks")
	}
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	pg, e := pgx.ParseConfig(dsn)
	must(e)
	name := "agent_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	pg.RuntimeParams["search_path"] = name
	pool := stdlib.OpenDB(*pg)
	defer pool.Close()
	ctx := t.Context()
	_, e = pool.ExecContext(ctx, "CREATE SCHEMA "+name)
	must(e)
	defer func() {
		_, e := pool.ExecContext(context.Background(), "DROP SCHEMA "+name+" CASCADE")
		if e != nil {
			t.Error(e)
		}
	}()
	db, e := gorm.Open(postgres.New(postgres.Config{Conn: pool}), sqls.DefaultGormConfig())
	must(e)
	must(db.AutoMigrate(model.Models...))
	tenant.Register(db)
	dir := t.TempDir()
	cfg := &config.Config{
		AppEnv: "test",
		Storage: config.StorageConfig{
			Provider: "local",
			Local:    config.LocalStorageConfig{Dir: dir},
		},
	}
	config.SetCurrent(cfg)
	org := model.Organization{Name: "示例", Code: "test"}
	must(db.Create(&org).Error)
	must(entitlement.Provision(db, org.ID, 0))
	user := uuid.NewString()
	scope := tenant.DB(db, tenant.WithOrganization(ctx, org.ID))
	key := uuid.NewString()
	files := []paperimport.File{
		{Name: "one.pdf", Data: []byte("%PDF-1.5 test")},
		{Name: paperimport.PastedName, Data: []byte("answers")},
	}
	workers := []aitask.Worker{testWorker(t, db), testWorker(t, db)}
	var group sync.WaitGroup
	var ids [2]uint64
	var errs [2]error
	start := make(chan struct{})
	for i := range ids {
		group.Go(
			func() {
				<-start
				ids[i], errs[i] = services.PaperService.SubmitImport(
					services.NewScope(scope, user),
					key,
					files...)
			},
		)
	}
	close(start)
	group.Wait()
	for _, err := range errs {
		must(err)
	}
	if ids[0] == 0 || ids[0] != ids[1] {
		t.Fatal("different business IDs", ids)
	}
	if _, e = services.PaperService.SubmitImport(services.NewScope(scope, user), key, files[1], files[0]); e == nil {
		t.Fatal("changed request accepted")
	}
	q := repositories.Use(scope)
	for _, check := range []struct {
		count func() (int64, error)
		want  int64
	}{
		{q.PaperImport.Count, 1}, {q.AITask.Count, 1}, {q.AIWorkspace.Count, 1}, {q.AIWorkspaceFile.Count, 2}, {q.Attachment.Count, 2},
	} {
		n, err := check.count()
		must(err)
		if n != check.want {
			t.Fatalf("got %d rows, expected %d", n, check.want)
		}
	}
	n := 0
	must(filepath.WalkDir(dir, func(_ string, d fs.DirEntry, e error) error {
		if e == nil && !d.IsDir() {
			n++
		}
		return e
	}))
	if n != 2 {
		t.Fatal("staging left duplicate objects", n)
	}
	bound, e := q.PaperImport.Where(q.PaperImport.ID.Eq(ids[0])).First()
	must(e)
	task, e := q.AITask.Where(q.AITask.ID.Eq(bound.AITaskID)).First()
	must(e)
	if task.BusinessID != strconv.FormatUint(bound.ID, 10) || task.Status != "queued" {
		t.Fatal("missing task association")
	}
	limited := workers[0]
	limited.Capabilities = []string{"text"}
	reg := aitask.Registry{services.PaperAgentKey: {}}
	limited.ID = uuid.NewString()
	must(limited.Report(db, model.AIWorker{StartedAt: time.Now(), Status: "ready", Capacity: 1}))
	r, e := reg.Claim(db, limited.ID, uuid.NewString())
	must(e)
	if r != nil {
		t.Fatal("claimed mixed PDF/text with text only")
	}
	var claims atomic.Int32
	for i := range errs {
		group.Go(func() {
			lease, e := reg.Claim(db, workers[i].ID, uuid.NewString())
			errs[i] = e
			if lease != nil {
				claims.Add(1)
			}
		})
	}
	group.Wait()
	for _, err := range errs {
		must(err)
	}
	if claims.Load() != 1 {
		t.Fatal("claimed more than once", claims.Load())
	}
}
