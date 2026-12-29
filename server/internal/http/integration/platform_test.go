package integration

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"learnify/server/internal/config"
	serverhttp "learnify/server/internal/http"
	"learnify/server/internal/http/internal/testutil"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/services"

	"gorm.io/gorm"
)

type platformFixture struct {
	db                *gorm.DB
	router            http.Handler
	org               *model.Organization
	initial           config.InitialAdminConfig
	root, tenantLogin dto.LoginResponse
}

func TestPlatformAuthenticationAndTenantManagement(t *testing.T) {
	f := newPlatformFixture(t)
	t.Run("plan version conflict", f.planVersion)
	t.Run("billing visibility and audit", f.billing)
	t.Run("pending usage is independent of recent calls", f.pendingUsage)
	t.Run("login and entry access", f.login)
	t.Run("mail and activation access", f.mail)
	t.Run("tenant pagination", f.pagination)
	t.Run("paper import access", f.paperImport)
	t.Run("department tree and direct members", f.departments)
	t.Run("platform user search", f.userSearch)

	// 先准备第二个组织，便于在课程和试卷场景中直接验证跨组织访问。
	other := f.createOrganization(t)
	f.courses(t, other)
	f.papers(t, other)
	t.Run("organization status and password reset", f.organizationStatus)
	t.Run("overview and avatar", func(t *testing.T) { f.overview(t, other) })

	// 成员编辑需要校验和新增管理员的账号冲突，限流检查使用改名后的管理员账号。
	f.administrators(t, other)
	f.editMember(t, other)
	t.Run("tenant isolation and identity constraints", func(t *testing.T) { f.isolation(t, other) })
	t.Run("logout and login rate limit", f.logoutAndRateLimit)
}

func newPlatformFixture(t *testing.T) *platformFixture {
	t.Helper()
	db := testutil.NewDB(t)
	cfg := config.Config{
		Auth: config.AuthConfig{
			SessionTTLHours:     24,
			ExternalLoginOrigin: "https://learnify.example",
			ExternalLoginKey:    base64.StdEncoding.EncodeToString(make([]byte, 32)),
		},
		AppEnv:  "test",
		Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
	}
	ctx := context.Background()
	initial := config.InitialAdminConfig{
		Username: "platform-root",
		Email:    "platform-root@example.com",
		Password: "Platform-123!",
	}
	cfg.Auth.InitialAdmin = initial
	config.SetCurrent(&cfg)
	if err := services.PlatformService.EnsurePlatformAdmin(ctx); err != nil {
		t.Fatal(err)
	}
	// Startup is idempotent and cannot promote an existing tenant user.
	if err := services.PlatformService.EnsurePlatformAdmin(ctx); err != nil {
		t.Fatal(err)
	}
	org, err := services.OrganizationService.Create(
		ctx,
		"tenant-a",
		"Tenant A",
		dto.CreateUserRequest{
			Username:    "tenant-admin",
			Password:    "Tenant-123!",
			DisplayName: "Tenant Operator",
			Email:       "operator@example.test",
			Phone:       "13800138000",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Auth.InitialAdmin = config.InitialAdminConfig{
		Username: "tenant-admin",
		Password: "Platform-123!",
	}
	if err := services.PlatformService.EnsurePlatformAdmin(ctx); err != nil {
		t.Fatal(err)
	}
	cfg.Auth.InitialAdmin = initial
	if _, err := services.AuthService.Login(ctx, "tenant-admin", "Tenant-123!", dto.RequestMeta{}, enums.UserTypeAdmin); err == nil {
		t.Fatal("tenant account was promoted")
	}
	tenantLogin, err := services.AuthService.Login(ctx,
		"tenant-admin",
		"Tenant-123!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	root, err := services.AuthService.Login(
		ctx,
		initial.Username,
		initial.Password,
		dto.RequestMeta{},
		enums.UserTypeAdmin,
	)
	if err != nil {
		t.Fatal(err)
	}
	if root.User.OrganizationID != nil || len(root.User.RoleIDs) != 0 {
		t.Fatal("platform identity acquired tenant scope")
	}

	return &platformFixture{
		db:          db,
		router:      serverhttp.NewRouter(),
		org:         org,
		initial:     initial,
		root:        root,
		tenantLogin: tenantLogin,
	}
}

func (f *platformFixture) call(
	t *testing.T,
	method, path, token, body string,
	status, code int,
) json.RawMessage {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	var envelope struct {
		Code    int             `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if rec.Code != status || envelope.Code != code || envelope.Message == "" ||
		envelope.Data == nil {
		t.Fatalf("%s %s: status=%d body=%s", method, path, rec.Code, rec.Body.String())
	}
	return envelope.Data
}
