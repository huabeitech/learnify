package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http/httptest"
	"strings"
	"testing"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"
)

const renamedRootUsername = "new-root"
const renamedRootEmail = "new-root@example.test"

func (f *platformFixture) overview(t *testing.T, otherTenantLogin dto.LoginResponse) {
	f.call(t, "GET", "/api/v1/admin/overview", f.root.AccessToken, "", 200, 0)
	var photo bytes.Buffer
	if err := png.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	var avatarURL string
	if err := json.Unmarshal(f.call(t, "PUT", "/api/v1/admin/auth/avatar", f.root.AccessToken, photo.String(), 200, 0), &avatarURL); err != nil {
		t.Fatal(err)
	}
	photoReq := httptest.NewRequest("GET", strings.Replace(avatarURL, "/org/", "/admin/", 1), nil)
	photoReq.Header.Set("Authorization", "Bearer "+f.root.AccessToken)
	pic := httptest.NewRecorder()
	f.router.ServeHTTP(pic, photoReq)
	if pic.Code != 200 || pic.Header().Get("Content-Type") != "image/png" {
		t.Fatal("platform avatar unavailable", pic.Code)
	}
	f.call(t, "GET", "/api/v1/admin/logs", f.root.AccessToken, "", 200, 0)
	f.call(
		t,
		"GET",
		"/api/v1/admin/overview",
		otherTenantLogin.AccessToken,
		"",
		403,
		httpx.CodeForbidden,
	)
}

func (f *platformFixture) administrators(t *testing.T, otherTenantLogin dto.LoginResponse) {
	const path = "/api/v1/admin/administrators"
	const body = `{"username":"second","email":"second@example.test","displayName":"Second","password":"Second123"}`
	token := f.root.AccessToken
	f.call(t, "POST", path, "", body, 401, httpx.CodeUnauthorized)
	f.call(t, "POST", path, otherTenantLogin.AccessToken, body, 403, httpx.CodeForbidden)
	f.call(
		t,
		"PATCH",
		path+"/"+f.root.User.ID+"/status",
		token,
		`{"status":2}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		path+"/"+f.root.User.ID+"/reset-password",
		token,
		body,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(t, "PUT", path+"/"+otherTenantLogin.User.ID, token, body, 404, httpx.CodeNotFound)
	var created struct{ ID string }
	if err := json.Unmarshal(f.call(t, "POST", path, token, body, 201, 0), &created); err != nil {
		t.Fatal(err)
	}
	f.call(t, "POST", path, token, body, 400, httpx.CodeInvalidParam)
	target := path + "/" + created.ID
	f.call(
		t,
		"PUT",
		target,
		token,
		`{"displayName":"New","email":"invalid"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"PUT",
		target,
		token,
		`{"username":"tenant-admin","displayName":"New","email":"new@example.test"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"PUT",
		target,
		token,
		`{"username":"renamed-admin","displayName":"New","email":"new@example.test"}`,
		200,
		0,
	)
	f.call(
		t,
		"PUT",
		target,
		token,
		`{"username":"renamed-admin","displayName":"New","email":"new@example.test"}`,
		200,
		0,
	)
	f.call(
		t,
		"PUT",
		path+"/"+f.root.User.ID,
		token,
		fmt.Sprintf(
			`{"username":%q,"displayName":"Root","email":%q}`,
			renamedRootUsername,
			renamedRootEmail,
		),
		200,
		0,
	)
	t.Run("platform administrator lifecycle", func(t *testing.T) {
		if err := services.PlatformService.EnsurePlatformAdmin(t.Context()); err != nil {
			t.Fatal(err)
		}
		if free, err := services.UserService.UsernameAvailable("", f.initial.Username); err != nil ||
			!free {
			t.Fatal("old administrator was recreated", err)
		}
		login := func(password string) string {
			t.Helper()
			result, err := services.AuthService.LoginByEmail(
				t.Context(),
				"new@example.test",
				password,
				dto.RequestMeta{},
				enums.UserTypeAdmin,
			)
			if err != nil {
				t.Fatal(err)
			}
			return result.AccessToken
		}
		old := login("Second123")
		f.call(t, "POST", target+"/reset-password", token, `{"password":"Updated123"}`, 200, 0)
		f.call(t, "GET", "/api/v1/admin/auth/me", old, "", 401, httpx.CodeUnauthorized)
		latest := login("Updated123")
		f.call(t, "PATCH", target+"/status", token, `{"status":2}`, 200, 0)
		if _, err := services.AuthService.LoginByEmail(t.Context(), "new@example.test", "Updated123", dto.RequestMeta{}, enums.UserTypeAdmin); err == nil {
			t.Fatal("disabled administrator logged in")
		}
		f.call(t, "PATCH", target+"/status", token, `{"status":1}`, 200, 0)
		f.call(t, "GET", "/api/v1/admin/auth/me", latest, "", 401, httpx.CodeUnauthorized)
		login("Updated123")
	})
}
