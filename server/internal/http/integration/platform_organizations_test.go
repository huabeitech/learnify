package integration

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"testing"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
)

func (f *platformFixture) organizationStatus(t *testing.T) {
	orgPath := fmt.Sprintf("/api/v1/admin/organizations/%d", f.org.ID)
	f.call(t, "PATCH", orgPath, f.root.AccessToken, `{"name":"Renamed"}`, 200, 0)
	f.call(t, "GET", orgPath+"/users", f.root.AccessToken, "", 200, 0)
	f.call(t, "PATCH", orgPath+"/status", f.root.AccessToken, `{}`, 400, httpx.CodeInvalidParam)
	f.call(t, "PATCH", orgPath+"/status", f.root.AccessToken, `{"enabled":false}`, 200, 0)
	f.call(
		t,
		"GET",
		"/api/v1/org/auth/me",
		f.tenantLogin.AccessToken,
		"",
		401,
		httpx.CodeUnauthorized,
	)
	f.call(t, "PATCH", orgPath+"/status", f.root.AccessToken, `{"enabled":true}`, 200, 0)
	// Re-enabling a tenant never restores revoked sessions.
	f.call(
		t,
		"GET",
		"/api/v1/org/auth/me",
		f.tenantLogin.AccessToken,
		"",
		401,
		httpx.CodeUnauthorized,
	)
	tenantLogin, err := services.AuthService.Login(t.Context(),
		"tenant-admin",
		"Tenant-123!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	f.call(
		t,
		"POST",
		orgPath+"/users/1/reset-password",
		f.root.AccessToken,
		`{"password":"Updated-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		orgPath+"/users/019a3f25-8100-7000-8000-000000000001/reset-password",
		f.root.AccessToken,
		`{"password":"Updated-123!"}`,
		404,
		httpx.CodeNotFound,
	)
	f.call(
		t,
		"POST",
		fmt.Sprintf("%s/users/%s/reset-password", orgPath, f.root.User.ID),
		f.root.AccessToken,
		`{"password":"Updated-123!"}`,
		404,
		httpx.CodeNotFound,
	)
	f.call(
		t,
		"POST",
		fmt.Sprintf("%s/users/%s/reset-password", orgPath, tenantLogin.User.ID),
		f.root.AccessToken,
		`{"password":"Updated-123!"}`,
		200,
		0,
	)
	f.call(
		t,
		"GET",
		"/api/v1/org/auth/me",
		tenantLogin.AccessToken,
		"",
		401,
		httpx.CodeUnauthorized,
	)
}

func (f *platformFixture) createOrganization(t *testing.T) dto.LoginResponse {
	createdData := f.call(
		t,
		"POST",
		"/api/v1/admin/organizations",
		f.root.AccessToken,
		`{"name":"Tenant B","admin":{"username":"admin-b","password":"Tenant-123!","userType":"admin"}}`,
		201,
		0,
	)
	var createdOrg dto.PlatformOrganizationResponse
	if err := json.Unmarshal(createdData, &createdOrg); err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^org-[a-z2-7]{8}$`).MatchString(createdOrg.Code) {
		t.Fatalf("unexpected generated organization code %q", createdOrg.Code)
	}
	for _, tenant := range []struct {
		id    uint64
		code  string
		appID string
	}{
		{f.org.ID, "tenant-a", "existing-app"},
		{createdOrg.ID, createdOrg.Code, "new-app"},
	} {
		const provider = "feishu"
		credentials := fmt.Sprintf(
			`{"tenantKey":"test","appId":%q,"appSecret":"test-secret"}`,
			tenant.appID,
		)
		if err := services.AuthService.SaveExternalLoginProvider(t.Context(), tenant.id, provider, credentials, true); err != nil {
			t.Fatal(err)
		}
		optionsData := f.call(
			t,
			"GET",
			"/api/v1/org/auth/external/options?organizationCode="+tenant.code,
			"",
			"",
			200,
			0,
		)
		var options []dto.ExternalLoginOption
		if err := json.Unmarshal(optionsData, &options); err != nil {
			t.Fatal(err)
		}
		if len(options) != 1 || options[0].Provider != provider || !options[0].Enabled {
			t.Fatalf("unexpected external login options for %q: %s", tenant.code, optionsData)
		}
		target, err := services.AuthService.BeginExternalLogin(
			t.Context(),
			tenant.code,
			provider,
			"portal",
			"test-browser",
			"https://learnify.example/api/v1/org/auth/external/callback",
		)
		if err != nil {
			t.Fatal(err)
		}
		authorize, err := url.Parse(target)
		if err != nil || authorize.Query().Get("client_id") != tenant.appID {
			t.Fatalf("unexpected authorization URL for %q: %q", tenant.code, target)
		}
	}
	otherTenantLogin, err := services.AuthService.Login(t.Context(),
		"admin-b",
		"Tenant-123!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	if !otherTenantLogin.User.MustChangePassword {
		t.Fatal("missing password challenge")
	}
	f.call(t, "GET", recordsPath, otherTenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(
		t,
		"PUT",
		"/api/v1/org/auth/password",
		otherTenantLogin.AccessToken,
		`{"currentPassword":"Tenant-123!","newPassword":"Tenant-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"PUT",
		"/api/v1/org/auth/password",
		otherTenantLogin.AccessToken,
		`{"currentPassword":"Tenant-123!","newPassword":"Updated-456!"}`,
		200,
		0,
	)
	f.call(
		t,
		"GET",
		"/api/v1/org/auth/me",
		otherTenantLogin.AccessToken,
		"",
		401,
		httpx.CodeUnauthorized,
	)
	otherTenantLogin, err = services.AuthService.Login(t.Context(),
		"admin-b",
		"Updated-456!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil || otherTenantLogin.User.MustChangePassword {
		t.Fatal("password challenge not cleared", err)
	}
	return otherTenantLogin
}

func (f *platformFixture) editMember(t *testing.T, otherTenantLogin dto.LoginResponse) {
	orgPath := fmt.Sprintf("/api/v1/admin/organizations/%d", f.org.ID)
	memberPath := fmt.Sprintf(
		"/api/v1/admin/organizations/%d/users/%s",
		*otherTenantLogin.User.OrganizationID,
		otherTenantLogin.User.ID,
	)
	t.Run("edit organization user from platform", func(t *testing.T) {
		const edit = `{"username":"new-member","displayName":"王华","email":"hua@example.test","phone":"13800138001"}`
		token := f.root.AccessToken
		f.call(t, "PUT", memberPath, "", edit, 401, httpx.CodeUnauthorized)
		f.call(t, "PUT", memberPath, otherTenantLogin.AccessToken, edit, 403, httpx.CodeForbidden)
		f.call(
			t,
			"PUT",
			orgPath+"/users/"+otherTenantLogin.User.ID,
			token,
			edit,
			404,
			httpx.CodeNotFound,
		)
		f.call(t, "PUT", memberPath, token, edit, 200, 0)
		for _, invalid := range []string{
			`{"username":"renamed-admin","displayName":"冲突"}`,
			`{"username":"","displayName":"缺少登录标识","email":""}`,
			`{"username":"another","displayName":"无效","email":"bad"}`,
			`{"username":"another","displayName":" "}`,
		} {
			f.call(t, "PUT", memberPath, token, invalid, 400, httpx.CodeInvalidParam)
		}
		var got dto.UserResponse
		if err := json.Unmarshal(f.call(t, "GET", memberPath, token, "", 200, 0), &got); err != nil {
			t.Fatal(err)
		}
		if got.Username != "new-member" || got.DisplayName != "王华" || got.Phone != "13800138001" ||
			(got.Email == nil || *got.Email != "hua@example.test") ||
			!got.IsOrgAdmin {
			t.Fatal("user profile or permissions changed unexpectedly")
		}
		for _, account := range []string{got.Username, *got.Email} {
			login, err := services.AuthService.Login(
				t.Context(), account, "Updated-456!", dto.RequestMeta{}, enums.UserTypeUser,
			)
			if err != nil || login.User.ID != got.ID {
				t.Fatalf("login with updated identifier %q: %v", account, err)
			}
		}
		f.call(
			t,
			"PUT",
			memberPath,
			token,
			fmt.Sprintf(
				`{"username":%q,"displayName":%q,"email":"","phone":""}`,
				otherTenantLogin.User.Username,
				otherTenantLogin.User.DisplayName,
			),
			200,
			0,
		)
	})
	f.call(
		t,
		"PATCH",
		memberPath+"/status",
		f.root.AccessToken,
		`{"status":2}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"GET",
		orgPath+"/users/"+otherTenantLogin.User.ID,
		f.root.AccessToken,
		"",
		404,
		httpx.CodeNotFound,
	)
}

func (f *platformFixture) isolation(t *testing.T, otherTenantLogin dto.LoginResponse) {
	rawUsers := f.call(
		t,
		"GET",
		fmt.Sprintf("/api/v1/admin/users?organizationId=%d&keyword=admin-b", f.org.ID),
		f.root.AccessToken,
		"",
		200,
		0,
	)
	var scopedUsers dto.PageResult[dto.PlatformUserResponse]
	if err := json.Unmarshal(rawUsers, &scopedUsers); err != nil {
		t.Fatal(err)
	}
	if scopedUsers.Total != 0 || len(scopedUsers.Items) != 0 {
		t.Fatalf("keyword escaped organization filter: %s", rawUsers)
	}
	q := repositories.Use(f.db)
	for i, invalid := range []model.User{
		{Username: new("invalid-no-tenant"), UserType: enums.UserTypeUser},
		{Username: new("invalid-type"), UserType: enums.UserType("unknown")},
	} {
		if err := q.User.Create(&invalid); err == nil {
			t.Fatalf("identity constraint accepted case %d", i)
		}
	}

	created, err := q.User.Where(q.User.Username.Eq("admin-b")).First()
	if err != nil || created.UserType != enums.UserTypeUser {
		t.Fatalf("user type escalation: %+v %v", created, err)
	}
}
