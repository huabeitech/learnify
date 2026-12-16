package migration

import (
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
)

func TestMigrationRollbackRetryAndSkip(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&model.Migration{}); err != nil {
		t.Fatal(err)
	}
	q := repositories.Use(db)
	originalSteps := steps
	steps = nil
	t.Cleanup(func() { steps = originalSteps })
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	count, err := q.Migration.Count()
	if err != nil || count != 0 {
		t.Fatalf("empty registry wrote history: %d, %v", count, err)
	}
	attempts := 0
	register(12, "test step", func(tx *gorm.DB) error {
		attempts++
		if err := tx.Exec("CREATE TABLE test_step (id INTEGER)").Error; err != nil {
			return err
		}
		if attempts == 1 {
			return errors.New("simulated failure")
		}
		return nil
	})
	if err := Migrate(db); err == nil {
		t.Fatal("expected simulated failure")
	}
	if db.Migrator().HasTable("test_step") {
		t.Fatal("failed step was not rolled back")
	}
	record, err := q.Migration.Where(q.Migration.Version.Eq(12)).First()
	if err != nil || record.Success || record.RetryCount != 1 || record.ErrorInfo == "" {
		t.Fatalf("failed seed record: %+v, %v", record, err)
	}

	for range 2 {
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	record, err = q.Migration.Where(q.Migration.Version.Eq(12)).First()
	if err != nil || !record.Success || record.RetryCount != 2 || record.ErrorInfo != "" {
		t.Fatalf("retried seed record: %+v, %v", record, err)
	}
	if attempts != 2 || !db.Migrator().HasTable("test_step") {
		t.Fatalf("unexpected migration result after %d attempts", attempts)
	}
}
