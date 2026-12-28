package sqls

import (
	"testing"

	"learnify/server/internal/model"

	"github.com/glebarez/sqlite"
	"gorm.io/gen"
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

func TestAffected(t *testing.T) {
	for _, tc := range []struct {
		name      string
		result    gen.ResultInfo
		err, want error
	}{
		{"write error takes precedence", gen.ResultInfo{Error: gorm.ErrInvalidData}, gorm.ErrInvalidDB, gorm.ErrInvalidDB},
		{"result error", gen.ResultInfo{Error: gorm.ErrInvalidData}, nil, gorm.ErrInvalidData},
		{"no rows", gen.ResultInfo{}, nil, gorm.ErrRecordNotFound},
		{"updated", gen.ResultInfo{RowsAffected: 1}, nil, nil},
	} {
		if got := Affected(tc.result, tc.err); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
