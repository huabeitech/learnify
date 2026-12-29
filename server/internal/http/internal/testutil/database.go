// Package testutil provides the database shared by HTTP test fixtures.
package testutil

import (
	"testing"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/sqls"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// NewDB installs an isolated in-memory database for the duration of a serial test.
func NewDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := db.AutoMigrate(model.Models...); err != nil {
		t.Fatal(err)
	}
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
	return db
}
