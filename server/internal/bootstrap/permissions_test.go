package bootstrap

import (
	"context"
	"errors"
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestInitializePermissionsWithPlatformAdminOnly(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(model.Models...); err != nil {
		t.Fatal(err)
	}
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
	cfg := config.Config{
		Auth: config.AuthConfig{
			InitialAdmin: config.InitialAdminConfig{
				Username: "platform",
				Password: "Platform-123!",
				Email:    "platform@example.test",
			},
		},
	}
	config.SetCurrent(&cfg)
	if err := db.Transaction(ensureBuiltinPermissions); err != nil {
		t.Fatal(err)
	}
	rollback := errors.New("rollback bootstrap")
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := services.PlatformService.WithDB(tx).EnsurePlatformAdmin(t.Context()); err != nil {
			return err
		}
		if count, err := repositories.Use(tx).User.Count(); err != nil || count != 1 {
			t.Fatalf("administrator missing inside bootstrap transaction: count=%d err=%v", count, err)
		}
		return rollback
	}); !errors.Is(err, rollback) {
		t.Fatal(err)
	}
	if count, err := repositories.Use(db).User.Count(); err != nil || count != 0 {
		t.Fatalf("administrator persisted after rollback: count=%d err=%v", count, err)
	}
	if err := services.PlatformService.EnsurePlatformAdmin(context.Background()); err != nil {
		t.Fatal(err)
	}
	q := repositories.Use(db)
	for _, query := range []interface{ Count() (int64, error) }{&q.Organization, &q.Role, &q.UserRole, &q.RolePermission} {
		if count, err := query.Count(); err != nil || count != 0 {
			t.Fatalf("unexpected tenant initialization: count=%d err=%v", count, err)
		}
	}
	if count, err := q.Permission.Count(); err != nil ||
		count != int64(len(constant.BuiltinPermissions())) {
		t.Fatalf("unexpected permission count: %d %v", count, err)
	}
	users, err := q.User.Find()
	if err != nil || len(users) != 1 || users[0].UserType != enums.UserTypeAdmin ||
		users[0].OrganizationID != nil {
		t.Fatalf("unexpected bootstrap identities: %+v %v", users, err)
	}
}
