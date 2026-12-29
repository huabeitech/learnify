package integration

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
)

const adminLoginPath = "/api/v1/admin/auth/login"

func (f *platformFixture) login(t *testing.T) {
	f.call(t, "POST", "/api/v1/admin/auth/login", "", `{}`, 400, httpx.CodeInvalidParam)
	f.call(
		t,
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"username":"platform-root","password":"Platform-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"invalid","password":"Platform-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"missing@example.com","password":"Platform-123!"}`,
		401,
		httpx.CodeUnauthorized,
	)
	f.call(
		t,
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"platform-root@example.com","password":"wrong-password"}`,
		401,
		httpx.CodeUnauthorized,
	)
	f.call(
		t,
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":" platform-root@example.com ","password":"Platform-123!"}`,
		200,
		httpx.CodeOK,
	)

	f.call(
		t,
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"operator@example.test","password":"Tenant-123!"}`,
		401,
		httpx.CodeUnauthorized,
	)
	f.call(
		t,
		"POST",
		"/api/v1/org/auth/login",
		"",
		`{"email":"platform-root@example.com","password":"Platform-123!"}`,
		401,
		httpx.CodeUnauthorized,
	)
	const loginPath = "/api/v1/org/auth/login"
	for _, body := range []string{
		`{"account":"  ","password":"Tenant-123!"}`,
		`{"account":"tenant-admin","password":""}`,
		`{"account":"tenant-admin","email":"operator@example.test","password":"Tenant-123!"}`,
		fmt.Sprintf(`{"account":"%s","password":"Tenant-123!"}`, strings.Repeat("a", 129)),
	} {
		f.call(t, "POST", loginPath, "", body, 400, httpx.CodeInvalidParam)
	}
	for _, body := range []string{
		`{"account":"platform-root","password":"Platform-123!"}`,
		`{"account":"platform-root@example.com","password":"Platform-123!"}`,
		`{"account":"tenant-admin","password":"wrong"}`,
	} {
		f.call(t, "POST", loginPath, "", body, 401, httpx.CodeUnauthorized)
	}
	f.call(
		t,
		"POST",
		adminLoginPath,
		"",
		`{"account":"platform-root","email":"platform-root@example.com","password":"Platform-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(t, "POST", adminLoginPath, "",
		`{"account":"tenant-admin","password":"Tenant-123!"}`,
		401, httpx.CodeUnauthorized)
	for _, account := range []string{" platform-root ", " platform-root@example.com "} {
		body := fmt.Sprintf(`{"account":"%s","password":"Platform-123!"}`, account)
		data := f.call(t, "POST", adminLoginPath, "", body, 200, httpx.CodeOK)
		var result dto.LoginResponse
		if err := json.Unmarshal(data, &result); err != nil ||
			result.User.ID != f.root.User.ID || result.AccessToken == "" {
			t.Fatalf(
				"unexpected platform login for %q: user=%s err=%v",
				account,
				result.User.ID,
				err,
			)
		}
		f.call(t, "POST", "/api/v1/admin/auth/logout", result.AccessToken, "", 200, httpx.CodeOK)
	}
	for _, account := range []string{" tenant-admin ", " operator@example.test "} {
		body := fmt.Sprintf(`{"account":"%s","password":"Tenant-123!"}`, account)
		data := f.call(t, "POST", loginPath, "", body, 200, httpx.CodeOK)
		var result dto.LoginResponse
		if err := json.Unmarshal(data, &result); err != nil ||
			result.User.ID != f.tenantLogin.User.ID ||
			result.AccessToken == "" {
			t.Fatalf("unexpected login for %q: user=%s err=%v", account, result.User.ID, err)
		}
		f.call(t, "POST", "/api/v1/org/auth/logout", result.AccessToken, "", 200, httpx.CodeOK)
	}
	f.call(t, "GET", "/api/v1/admin/organizations", "", "", 401, httpx.CodeUnauthorized)
	f.call(
		t,
		"GET",
		"/api/v1/admin/organizations",
		f.tenantLogin.AccessToken,
		"",
		403,
		httpx.CodeForbidden,
	)
	f.call(t, "GET", "/api/v1/org/users", f.root.AccessToken, "", 403, httpx.CodeForbidden)
}

func (f *platformFixture) mail(t *testing.T) {
	mailPath := "/api/v1/admin/mail-records"
	f.call(t, "GET", mailPath, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", mailPath, f.tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(t, "GET", mailPath, f.root.AccessToken, "", 200, httpx.CodeOK)
	f.call(
		t,
		"GET",
		mailPath+"?status=unknown",
		f.root.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	f.call(t, "GET", mailPath+"?start=invalid", f.root.AccessToken, "", 400, httpx.CodeInvalidParam)
	f.call(t, "GET", mailPath+"/123", f.root.AccessToken, "", 404, httpx.CodeNotFound)
	f.call(
		t,
		"POST",
		mailPath+"/123/resend",
		f.tenantLogin.AccessToken,
		"{}",
		403,
		httpx.CodeForbidden,
	)
	f.call(t, "POST", "/api/v1/public/activation/verify", "", "{}", 400, httpx.CodeInvalidParam)
}

func (f *platformFixture) logoutAndRateLimit(t *testing.T) {
	q := repositories.Use(f.db)
	f.call(t, "POST", "/api/v1/admin/auth/logout", f.root.AccessToken, "", 200, 0)
	f.call(t, "GET", "/api/v1/admin/auth/me", f.root.AccessToken, "", 401, httpx.CodeUnauthorized)
	for _, account := range []string{renamedRootUsername, renamedRootEmail} {
		for range 4 {
			if err := q.LoginCredentialLog.Create(&model.LoginCredentialLog{
				Account: account,
				UserID:  &f.root.User.ID,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, account := range []string{renamedRootUsername, renamedRootEmail} {
		body := fmt.Sprintf(`{"account":%q,"password":%q}`, account, f.initial.Password)
		f.call(t, "POST", adminLoginPath, "", body, 429, httpx.CodeTooManyRequests)
	}
}
