package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"github.com/glebarez/sqlite"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestLoginAndPasswordChangeRevokesSession(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte("original-password-123"),
		bcrypt.MinCost,
	)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{
		Username:     new("admin"),
		DisplayName:  constant.RoleSuperAdminName,
		PasswordHash: string(passwordHash),
		Status:       constant.UserStatusEnabled,
	}
	role := model.Role{RoleType: enums.RoleTypeOrgAdmin, Name: constant.RoleSuperAdminName}
	permission := model.Permission{
		Code:   "user:view",
		Name:   "管理用户",
		Module: "user",
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&role).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&permission).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.RolePermission{RoleID: role.ID, PermissionID: permission.ID}).Error; err != nil {
		t.Fatal(err)
	}

	service := AuthService
	result, err := service.Login(context.Background(),
		"admin",
		"original-password-123",
		dto.RequestMeta{ClientIP: "127.0.0.1"}, enums.UserTypeUser)
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if result.AccessToken == "" || result.User.Username != "admin" {
		t.Fatalf("unexpected login result: %+v", result)
	}
	if len(result.User.Permissions) != len(constant.BuiltinPermissions()) {
		t.Fatalf("permissions = %#v", result.User.Permissions)
	}

	if err := UserService.ChangePassword(user.ID, "original-password-123", "updated-password-123"); err != nil {
		t.Fatalf("ChangePassword() error = %v", err)
	}
	if _, _, err := service.CurrentUser(result.AccessToken, ""); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("CurrentUser() error = %v, want ErrUnauthorized", err)
	}
	if _, err := service.Login(context.Background(), "admin", "updated-password-123", dto.RequestMeta{}, enums.UserTypeUser); err != nil {
		t.Fatalf("Login() with updated password error = %v", err)
	}

	var logs []model.LoginCredentialLog
	if err := db.Order("id ASC").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != 2 || !logs[0].Success || !logs[1].Success {
		t.Fatalf("credential logs = %#v", logs)
	}
}

func TestLoginFailureCreatesCredentialLog(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	service := AuthService
	if _, err := service.Login(context.Background(), "missing", "wrong-password", dto.RequestMeta{}, enums.UserTypeUser); !errors.Is(
		err,
		ErrInvalidCredentials,
	) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
	var log model.LoginCredentialLog
	if err := db.First(&log).Error; err != nil {
		t.Fatal(err)
	}
	if log.Success || log.UserID != nil ||
		log.FailureReason != constant.CredentialFailureInvalidCredentials {
		t.Fatalf("credential log = %+v", log)
	}
}

func TestUpdateUserUpdatesProfileWithoutUsername(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	user := createAuthTestUser(t, db, "admin", constant.UserStatusEnabled)

	email := "admin@example.com"
	if err := db.Model(&user).Update("email", email).Error; err != nil {
		t.Fatal(err)
	}
	if err := UserService.UpdateProfile(user.ID, dto.UpdateProfileRequest{DisplayName: "changed", Email: "other@example.com"}); err == nil {
		t.Fatal("accepted email change")
	}
	original := &dto.UserEditSnapshot{DisplayName: user.DisplayName, Phone: user.Phone}
	if user.Email != nil {
		original.Email = *user.Email
	}
	updated, err := UserService.Update(user.ID, user.ID, dto.UpdateUserRequest{
		Expected:    original,
		DisplayName: "系统管理员",

		Phone: "13800000000",
	})
	if err != nil {
		t.Fatalf("UpdateUser() error = %v", err)
	}
	if updated.Username != "admin" || updated.DisplayName != "系统管理员" ||
		updated.Email == nil || *updated.Email != "admin@example.com" ||
		updated.Phone != "13800000000" {
		t.Fatalf("updated user = %+v", updated)
	}

	if _, err := UserService.Update(user.ID, user.ID, dto.UpdateUserRequest{
		Expected: original, DisplayName: "旧页面保存",
	}); err == nil {
		t.Fatal("stale profile edit cleared the new phone number")
	}
	var stored model.User
	if err := db.First(&stored, "id = ?", user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.UsernameText() != "admin" || stored.DisplayName != "系统管理员" ||
		stored.Email == nil || *stored.Email != "admin@example.com" ||
		stored.Phone != "13800000000" {
		t.Fatalf("stored user = %+v", stored)
	}
}

func TestUpdateUserLoginIdentifiers(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	actor := createAuthTestUser(t, db, "admin", constant.UserStatusEnabled)
	member := createAuthTestUser(t, db, "member", constant.UserStatusEnabled)
	email := "admin@example.com"
	if err := db.Model(&actor).Update("email", email).Error; err != nil {
		t.Fatal(err)
	}
	input := dto.UpdateUserRequest{
		DisplayName: member.DisplayName,
		Username:    new(" New-Member "),
		Email:       new("ADMIN@example.com"),
		Expected: &dto.UserEditSnapshot{
			DisplayName: member.DisplayName,
			Username:    member.Username,
		},
	}
	if _, err := UserService.Update(actor.ID, member.ID, input); err == nil {
		t.Fatal("accepted a duplicate email")
	}
	input.Email = new("member@example.com")
	updated, err := UserService.Update(actor.ID, member.ID, input)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Username != "new-member" || stringValue(updated.Email) != "member@example.com" {
		t.Fatalf("updated login identifiers = %q, %v", updated.Username, updated.Email)
	}
	if _, err := UserService.Update(actor.ID, member.ID, input); err == nil {
		t.Fatal("accepted an edit based on a stale login account")
	}
	input.Expected = nil
	input.Username = new("")
	input.Email = new("")
	if _, err := UserService.Update(actor.ID, member.ID, input); err == nil {
		t.Fatal("cleared both login identifiers")
	}
	input.Email = nil
	updated, err = UserService.Update(actor.ID, member.ID, input)
	if err != nil || updated.Username != "" || stringValue(updated.Email) != "member@example.com" {
		t.Fatalf("clearing username: updated = %+v, err = %v", updated, err)
	}
}

func TestSetUserStatusProtectsCurrentAndLastAdmin(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	admin := createAuthTestUser(t, db, "admin", constant.UserStatusEnabled)

	if err := UserService.SetStatus(admin.ID, admin.ID, constant.UserStatusDisabled); !errors.Is(
		err,
		ErrCannotDisableSelf,
	) {
		t.Fatalf("SetUserStatus() error = %v, want ErrCannotDisableSelf", err)
	}
	if err := ensureCanDisableUser(UserService.query(), admin.ID); !errors.Is(
		err,
		ErrLastEnabledAdmin,
	) {
		t.Fatalf("SetUserStatus() error = %v, want ErrLastEnabledAdmin", err)
	}
}

func TestSetUserStatusDisablesUserAndRevokesSessions(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	admin := createAuthTestUser(t, db, "admin", constant.UserStatusEnabled)
	if err := entitlement.Provision(db, 1, 0); err != nil {
		t.Fatal(err)
	}
	user := createAuthTestUser(t, db, "operator", constant.UserStatusEnabled)
	session := model.LoginSession{
		UserID:    user.ID,
		TokenHash: "token",
		ExpiresAt: time.Now().Add(time.Hour),
	}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}

	if err := UserService.SetStatus(admin.ID, user.ID, constant.UserStatusDisabled); err != nil {
		t.Fatalf("SetUserStatus() error = %v", err)
	}

	var stored model.User
	if err := db.First(&stored, "id = ?", user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if stored.Status != constant.UserStatusDisabled {
		t.Fatalf("status = %v, want disabled", stored.Status)
	}
	if err := UserService.SetStatus(admin.ID, user.ID, constant.UserStatusPendingActivation); err == nil {
		t.Fatal("ordinary account moved to pending activation")
	}
	if err := UserService.SetStatus(admin.ID, user.ID, constant.UserStatusEnabled); err != nil {
		t.Fatal(err)
	}
	if err := db.First(&stored, "id = ?", user.ID).Error; err != nil ||
		stored.Status != constant.UserStatusEnabled {
		t.Fatalf("enable: status=%v err=%v", stored.Status, err)
	}
	var storedSession model.LoginSession
	if err := db.First(&storedSession, session.ID).Error; err != nil {
		t.Fatal(err)
	}
	if storedSession.RevokedAt == nil {
		t.Fatal("session was not revoked")
	}
}

func TestCreateRoleListPermissionsAndUpdateRolePermissions(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	actor := createAuthTestUser(t, db, "actor", constant.UserStatusEnabled)
	permissions := []model.Permission{
		{Code: "role:view", Name: "查看角色", Module: "role"},
		{
			Code:   "user:view",
			Name:   "管理用户",
			Module: "user",
		},
	}
	for i := range permissions {
		if err := db.Create(&permissions[i]).Error; err != nil {
			t.Fatal(err)
		}
	}

	role, err := RoleService.Create(actor.ID, dto.SaveRoleRequest{
		Name:        "运维人员",
		Description: "维护账号",
	})
	if err != nil {
		t.Fatalf("CreateRole() error = %v", err)
	}
	if role.RoleType != enums.RoleTypeCustom {
		t.Fatalf("role = %+v", role)
	}

	listed, err := RoleService.ListPermissions()
	if err != nil {
		t.Fatalf("ListPermissions() error = %v", err)
	}
	if len(listed) != 2 || listed[0].Code != "user:view" ||
		listed[1].Code != "role:view" {
		t.Fatalf("permissions = %+v", listed)
	}

	err = RoleService.UpdatePermissions(actor.ID, role.ID, dto.UpdateRolePermissionsRequest{
		PermissionCodes: []string{"role:view", "role:view"}, ExpectedPermissionCodes: []string{},
	})
	if err != nil {
		t.Fatalf("UpdateRolePermissions() error = %v", err)
	}
	if err := RoleService.UpdatePermissions(actor.ID, role.ID, dto.UpdateRolePermissionsRequest{
		PermissionCodes: []string{}, ExpectedPermissionCodes: []string{},
	}); err == nil {
		t.Fatal("accepted stale role permissions")
	}
	codes, err := RoleService.PermissionCodes(role.ID)
	if err != nil {
		t.Fatalf("RolePermissionCodes() error = %v", err)
	}
	if len(codes) != 1 || codes[0] != "role:view" {
		t.Fatalf("permission codes = %#v", codes)
	}
}

func TestRolePermissionValidation(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	actor := createAuthTestUser(t, db, "actor", constant.UserStatusEnabled)
	admin := model.Role{RoleType: enums.RoleTypeOrgAdmin, Name: constant.RoleSuperAdminName}
	if err := db.Where("role_type = ?", enums.RoleTypeOrgAdmin).First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	rolePermission := model.Permission{
		Code:   "role:view",
		Name:   "查看角色",
		Module: "role",
	}
	if err := db.Create(&rolePermission).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := RoleService.Create(actor.ID, dto.SaveRoleRequest{Name: " "}); err == nil {
		t.Fatal("accepted blank role name")
	}
	custom, err := RoleService.Create(actor.ID, dto.SaveRoleRequest{Name: admin.Name})
	if err != nil || custom.RoleType != enums.RoleTypeCustom {
		t.Fatalf("custom role with administrator name: %+v, %v", custom, err)
	}
	if err := RoleService.UpdatePermissions(actor.ID, admin.ID, dto.UpdateRolePermissionsRequest{PermissionCodes: []string{"role:view"}}); !errors.Is(
		err,
		ErrAdminPermission,
	) {
		t.Fatalf("UpdateRolePermissions() error = %v, want ErrAdminPermission", err)
	}
	if err := RoleService.UpdatePermissions(actor.ID, admin.ID, dto.UpdateRolePermissionsRequest{PermissionCodes: []string{"unknown:permission"}}); !errors.Is(
		err,
		ErrInvalidPermission,
	) {
		t.Fatalf("UpdateRolePermissions() error = %v, want ErrInvalidPermission", err)
	}
}

func setAuthTestConfig(t *testing.T) {
	t.Helper()
	config.SetCurrent(&config.Config{Auth: config.AuthConfig{SessionTTLHours: 1}})
}

func openAuthTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(model.Models...); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.Organization{ID: 1, Code: "default", Name: "默认组织", Enabled: true}).Error; err != nil {
		t.Fatal(err)
	}
	return db.WithContext(tenant.WithOrganization(context.Background(), 1))
}

func createAuthTestUser(
	t *testing.T,
	db *gorm.DB,
	username string,
	status constant.UserStatus,
) model.User {
	t.Helper()
	passwordHash, err := bcrypt.GenerateFromPassword([]byte("password-123"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user := model.User{
		Username:     &username,
		DisplayName:  username,
		PasswordHash: string(passwordHash),
		Status:       status,
	}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	role := model.Role{RoleType: enums.RoleTypeOrgAdmin, Name: constant.RoleSuperAdminName}
	if err := db.Where("role_type = ?", role.RoleType).FirstOrCreate(&role).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&model.UserRole{UserID: user.ID, RoleID: role.ID}).Error; err != nil {
		t.Fatal(err)
	}
	return user
}

func TestLoginByEmail(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	user := createAuthTestUser(t, db, "email-user", constant.UserStatusEnabled)
	email := "email-user@example.com"
	if err := db.Model(&user).Update("email", email).Error; err != nil {
		t.Fatal(err)
	}
	for _, account := range []string{user.UsernameText(), "missing@example.com"} {
		if _, err := AuthService.LoginByEmail(context.Background(), account, "password-123", dto.RequestMeta{}, enums.UserTypeUser); !errors.Is(
			err,
			ErrInvalidCredentials,
		) {
			t.Fatalf("LoginByEmail(%q) error = %v", account, err)
		}
	}
	result, err := AuthService.LoginByEmail(context.Background(),
		" "+email+" ",
		"password-123",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	if result.User.ID != user.ID {
		t.Fatalf("unexpected user: %+v", result.User)
	}
}

func TestTenantLoginWithUsernameOrEmail(t *testing.T) {
	setAuthTestConfig(t)
	db := openAuthTestDB(t)
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
	ctx := context.Background()
	q := repositories.Use(db)
	user := createAuthTestUser(t, db, "learner", constant.UserStatusEnabled)
	if result, err := AuthService.Login(ctx, user.UsernameText(), "password-123", dto.RequestMeta{}, enums.UserTypeUser); err != nil ||
		result.User.ID != user.ID {
		t.Fatalf("username without email: user=%s err=%v", result.User.ID, err)
	}
	const email = "learner@example.test"
	if _, err := q.User.Where(q.User.ID.Eq(user.ID)).UpdateSimple(q.User.Email.Value(email)); err != nil {
		t.Fatal(err)
	}
	for _, account := range []string{" learner ", " " + email + " "} {
		result, err := AuthService.Login(
			ctx,
			account,
			"password-123",
			dto.RequestMeta{},
			enums.UserTypeUser,
		)
		if err != nil || result.User.ID != user.ID {
			t.Fatalf("login %q: user=%s err=%v", account, result.User.ID, err)
		}
	}

	result, err := AuthService.LoginByEmail(
		ctx,
		email,
		"password-123",
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	if err != nil || result.User.ID != user.ID {
		t.Fatalf("explicit email: user=%s err=%v", result.User.ID, err)
	}
}
