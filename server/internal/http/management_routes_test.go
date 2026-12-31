package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/http/internal/routing"
	"learnify/server/internal/http/internal/testutil"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"

	"github.com/gin-gonic/gin"
)

// Exercise every registered management route with an authenticated learner.
func TestManagementRoutesDenyLearner(t *testing.T) {
	token := newLearnerSession(t)
	router := gin.New()
	routing.New(router).
		With(middleware.AuthenticateOrg).
		Route("/api/v1/org", registerManagementRoutes)
	routes := router.Routes()
	if len(routes) == 0 {
		t.Fatal("no management routes registered")
	}
	for _, r := range routes {
		req := httptest.NewRequest(r.Method, r.Path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var body httpx.Body
		if rec.Code != http.StatusForbidden || json.Unmarshal(rec.Body.Bytes(), &body) != nil ||
			body.Code != httpx.CodeForbidden ||
			body.Message != "没有操作权限" {
			t.Errorf("%s %s: got %d %s", r.Method, r.Path, rec.Code, rec.Body)
		}
	}
}

func newLearnerSession(t *testing.T) string {
	t.Helper()
	db := testutil.NewDB(t)
	tenant.Register(db)
	cfg := config.Config{Auth: config.AuthConfig{SessionTTLHours: 1}}
	cfg.Scorm.PlayerOrigin = "https://player.example.org"
	config.SetCurrent(&cfg)
	t.Cleanup(func() { config.SetCurrent(nil) })
	ctx := t.Context()
	const password = "password123"
	org, err := services.OrganizationService.Create(
		ctx,
		"routes",
		"路由测试",
		dto.CreateUserRequest{Username: "owner", Password: password},
	)
	if err != nil {
		t.Fatal(err)
	}
	scoped := tenant.DB(db, tenant.WithOrganization(ctx, org.ID))
	u := repositories.Use(scoped).User
	owner, err := u.Where(u.Username.Eq("owner")).First()
	if err != nil {
		t.Fatal(err)
	}
	learner := model.User{Username: new("learner"), PasswordHash: owner.PasswordHash}
	if err := u.Create(&learner); err != nil {
		t.Fatal(err)
	}
	login, err := services.AuthService.Login(
		ctx,
		learner.UsernameText(),
		password,
		dto.RequestMeta{},
		enums.UserTypeUser,
	)
	if err != nil {
		t.Fatal(err)
	}
	return login.AccessToken
}
