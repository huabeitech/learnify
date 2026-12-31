package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"learnify/server/internal/config"
	serverhttp "learnify/server/internal/http"
	"learnify/server/internal/http/internal/testutil"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/storage"
	"learnify/server/internal/tenant"
)

func TestSelfProfileAPI(t *testing.T) {
	testutil.NewDB(t)
	config.SetCurrent(
		&config.Config{
			AppEnv:  "test",
			Storage: config.StorageConfig{Local: config.LocalStorageConfig{Dir: t.TempDir()}},
			Auth:    config.AuthConfig{SessionTTLHours: 1},
		},
	)
	_, err := services.OrganizationService.Create(
		context.Background(),
		"profile",
		"Profile",
		dto.CreateUserRequest{Username: "profile-user", Password: "password123"},
	)
	if err != nil {
		t.Fatal(err)
	}
	login, err := services.AuthService.Login(context.Background(),
		"profile-user",
		"password123",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	router := serverhttp.NewRouter()
	for _, tc := range []struct {
		method, path, body string
		authenticated      bool
		code               int
	}{
		{"PUT", "/org/auth/profile", `{}`, false, httpx.CodeUnauthorized},
		{"GET", "/org/auth/username-available?username=profile-user", "", true, 0},
		{"GET", "/org/auth/username-available", "", true, httpx.CodeInvalidParam},
		{"PUT", "/org/auth/profile", `{`, true, httpx.CodeInvalidParam},
		{"PUT", "/org/auth/username", `{}`, false, httpx.CodeUnauthorized},
		{"PUT", "/org/auth/username", `{"username":"bad name","currentPassword":"password123"}`, true, httpx.CodeInvalidParam},
		{"PUT", "/org/auth/username", `{"username":"renamed-user","currentPassword":"wrong"}`, true, httpx.CodeInvalidParam},
		{"PUT", "/org/auth/username", `{"username":"Renamed-User","currentPassword":"password123"}`, true, 0},
		{"PUT", "/org/auth/username", `{"username":"renamed-user","currentPassword":"password123"}`, true, httpx.CodeInvalidParam},
		{"PUT", "/org/auth/profile", `{"username":"renamed-user","displayName":"New Name","email":"hello@example.com","phone":"123"}`, true, httpx.CodeInvalidParam},
		{"POST", "/org/auth/email/code", `{}`, false, httpx.CodeUnauthorized},
		{"PUT", "/org/auth/email", `{}`, false, httpx.CodeUnauthorized},
		{"POST", "/org/auth/email/code", `{"email":"bad"}`, true, httpx.CodeInvalidParam},
		{"PUT", "/org/auth/email", `{"email":"new@example.com"}`, true, httpx.CodeInvalidParam},
		{"PUT", "/org/auth/profile", `{"username":"bypass","displayName":"New Name","phone":"123"}`, true, 0},
		{"GET", "/org/auth/me", "", true, 0},
	} {
		req := httptest.NewRequest(tc.method, "/api/v1"+tc.path, bytes.NewBufferString(tc.body))
		req.Header.Set("Content-Type", "application/json")
		if tc.authenticated {
			req.Header.Set("Authorization", "Bearer "+login.AccessToken)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var envelope struct {
			Code    int             `json:"code"`
			Message string          `json:"message"`
			Data    json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if rec.Code != httpx.HTTPStatus(tc.code) || envelope.Code != tc.code ||
			envelope.Data == nil {
			t.Fatalf("%s: %s", tc.path, rec.Body.String())
		}
		if tc.path == "/org/auth/me" {
			var user dto.UserResponse
			if err := json.Unmarshal(envelope.Data, &user); err != nil {
				t.Fatal(err)
			}
			if user.Email != nil || user.Username != "renamed-user" {
				t.Fatalf("existing session not refreshed: %+v", user)
			}
		}
	}
	t.Run("self-service avatar", func(t *testing.T) {
		testSelfAvatar(t, router, login.AccessToken, login.User.ID)
	})
}

func testSelfAvatar(t *testing.T, router http.Handler, token, userID string) {
	call := func(method, path, session string, data []byte, status, code int) json.RawMessage {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewReader(data))
		if session != "" {
			req.Header.Set("Authorization", "Bearer "+session)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: HTTP %d, want %d", method, path, rec.Code, status)
		}
		if rec.Header().Get("Content-Type") == "image/png" {
			if _, err := png.Decode(rec.Body); err != nil {
				t.Fatal(err)
			}
			return nil
		}
		var envelope struct {
			Code int
			Data json.RawMessage
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil ||
			envelope.Code != code ||
			envelope.Data == nil {
			t.Fatalf("unexpected response: %s", rec.Body)
		}
		return envelope.Data
	}
	const path = "/api/v1/org/auth/avatar"
	var pic bytes.Buffer
	if err := png.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	call("PUT", path, "", pic.Bytes(), 401, httpx.CodeUnauthorized)
	call("PUT", path, token, []byte("invalid"), 400, httpx.CodeInvalidParam)
	call("PUT", path, token, make([]byte, (1<<20)+1), 400, httpx.CodeInvalidParam)
	upload := func() string {
		t.Helper()
		var url string
		if err := json.Unmarshal(call("PUT", path, token, pic.Bytes(), 200, 0), &url); err != nil {
			t.Fatal(err)
		}
		return url
	}
	users := repositories.Use(sqls.DB()).User
	first := upload()
	stored, err := users.Where(users.ID.Eq(userID)).First()
	if err != nil {
		t.Fatal(err)
	}
	if stored.AvatarStorageType != storage.Local ||
		!strings.HasPrefix(stored.AvatarObjectKey, "test/user/avatar/") {
		t.Fatal("new avatar is missing its storage location")
	}

	call("GET", first, "", nil, 401, httpx.CodeUnauthorized)
	call("GET", first, token, nil, 200, 0)
	_, err = services.OrganizationService.Create(
		context.Background(),
		"avatar_test",
		"Other",
		dto.CreateUserRequest{Username: "avatar-other", Password: "test-password123"},
	)
	if err != nil {
		t.Fatal(err)
	}
	other, err := services.AuthService.Login(context.Background(),
		"avatar-other",
		"test-password123",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	call("GET", first, other.AccessToken, nil, 404, httpx.CodeNotFound)
	second := upload()
	call("GET", first, token, nil, 404, httpx.CodeNotFound)
	call("GET", second, token, nil, 200, 0)
	var me dto.UserResponse
	if err := json.Unmarshal(call("GET", "/api/v1/org/auth/me", token, nil, 200, 0), &me); err != nil ||
		me.AvatarURL != second {
		t.Fatal("updated avatar missing from current profile")
	}
	t.Run("course manager reads an enrolled learner avatar", func(t *testing.T) {
		ctx := tenant.WithOrganization(context.Background(), *stored.OrganizationID)
		member, err := services.UserService.WithContext(ctx).
			Create(userID, dto.CreateUserRequest{
				Username: "avatar-learner", Password: "test-password123",
			})
		if err != nil {
			t.Fatal(err)
		}
		login, err := services.AuthService.Login(ctx,
			member.Username,
			"test-password123",
			dto.RequestMeta{}, enums.UserTypeUser)
		if err != nil {
			t.Fatal(err)
		}
		var url string
		if err := json.Unmarshal(call("PUT", path, login.AccessToken, pic.Bytes(), 200, 0), &url); err != nil {
			t.Fatal(err)
		}
		call("GET", url, token, nil, 404, httpx.CodeNotFound)
		memberAvatar := "/api/v1/org/users/" + member.ID + "/avatar"
		call("GET", memberAvatar, token, nil, 200, 0)
		call("GET", memberAvatar, "", nil, 401, httpx.CodeUnauthorized)
		call("GET", memberAvatar, other.AccessToken, nil, 404, httpx.CodeNotFound)
		enrolled := repositories.Use(tenant.DB(sqls.DB(), ctx)).CourseEnrollment
		for _, id := range []string{member.ID, userID} {
			if err := enrolled.Create(&model.CourseEnrollment{UserID: id, CourseID: 1}); err != nil {
				t.Fatal(err)
			}
		}
		call("GET", url, token, nil, 200, 0)
		call("GET", url, other.AccessToken, nil, 404, httpx.CodeNotFound)
		call("GET", second, login.AccessToken, nil, 404, httpx.CodeNotFound)
	})

}

func TestOptionalLoginUsername(t *testing.T) {
	f := newPlatformFixture(t)
	token := f.tenantLogin.AccessToken
	const users = "/api/v1/org/users"
	f.call(
		t,
		"POST",
		users,
		token,
		`{"displayName":"缺少凭证","password":"Password123"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		users,
		token,
		`{"displayName":"成员","username":"test@example.com","password":"Password123"}`,
		400,
		httpx.CodeInvalidParam,
	)
	for _, email := range []string{"one@example.test", "two@example.test"} {
		f.call(
			t,
			"POST",
			users,
			token,
			`{"displayName":"成员","email":"`+email+`","password":"Password123"}`,
			201,
			0,
		)
	}
	var n int64
	if err := f.db.Model(&model.User{}).Where("username IS NULL").Count(&n).Error; err != nil ||
		n != 2 {
		t.Fatalf("unset usernames: %d %v", n, err)
	}
	login := func(account string) (dto.LoginResponse, error) {
		return services.AuthService.Login(
			t.Context(),
			account,
			"Password123",
			dto.RequestMeta{},
			enums.UserTypeUser,
		)
	}
	const email = "one@example.test"
	session, err := login(email)
	if err != nil || session.User.Username != "" {
		t.Fatalf("email login: %v", err)
	}
	change := func(name string, status, code int) {
		f.call(
			t,
			"PUT",
			"/api/v1/org/auth/username",
			session.AccessToken,
			`{"username":"`+name+`","currentPassword":"Password123"}`,
			status,
			code,
		)
	}
	change("Tenant-Admin", 400, httpx.CodeInvalidParam)
	change("First_Name", 200, 0)
	change("", 400, httpx.CodeInvalidParam)
	change("new-name", 200, 0)
	if _, err := login("first_name"); err == nil {
		t.Fatal("old account still works")
	}
	for _, account := range []string{"NEW-Name", email} {
		result, err := login(account)
		if err != nil || result.User.ID != session.User.ID || result.User.Username != "new-name" {
			t.Fatalf("login %s: %v", account, err)
		}
	}
}
