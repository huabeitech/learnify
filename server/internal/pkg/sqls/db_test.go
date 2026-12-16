package sqls

import (
	"testing"

	"learnify/server/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestDBReturnsInitializedDatabase(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}

	SetDB(db)
	if got := DB(); got != db {
		t.Fatal("DB() did not return the initialized database")
	}
}

func TestGormConfigUsesSingularTableNames(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), DefaultGormConfig())
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.LoginSession{}); err != nil {
		t.Fatalf("auto migrate: %v", err)
	}
	for _, table := range []string{"user", "login_session"} {
		if !db.Migrator().HasTable(table) {
			t.Errorf("expected singular table %q", table)
		}
	}
}

func TestDBAllowsNoDatabase(t *testing.T) {
	SetDB(nil)
	if got := DB(); got != nil {
		t.Fatalf("DB() = %v, want nil", got)
	}
}

func TestOpenDatabaseRegistersNoDatabaseWhenDSNIsEmpty(t *testing.T) {
	if err := OpenDatabase(""); err != nil {
		t.Fatalf("OpenDatabase() error = %v", err)
	}
	if got := DB(); got != nil {
		t.Fatalf("DB() = %v, want nil", got)
	}
}
