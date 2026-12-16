package bootstrap

import (
	"context"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"

	"testing"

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
	if err := services.UserService.EnsurePlatformAdmin(context.Background(), cfg.Auth.InitialAdmin); err != nil {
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
