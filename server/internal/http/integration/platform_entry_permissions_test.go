package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"learnify/server/internal/config"
	serverhttp "learnify/server/internal/http"
	"learnify/server/internal/http/internal/testutil"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
)

func TestPlatformAdminWithTenantUsesEntryPermissions(t *testing.T) {
	db := testutil.NewDB(t)
	config.SetCurrent(&config.Config{Auth: config.AuthConfig{SessionTTLHours: 24}})
	ctx := context.Background()
	org, err := services.OrganizationService.Create(
		ctx,
		"dual",
		"Dual tenant",
		dto.CreateUserRequest{
			Username: "dual-admin",
			Email:    "dual@example.test",
			Password: "Password-123!",
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	other, err := services.OrganizationService.Create(
		ctx,
		"other-dual",
		"Other tenant",
		dto.CreateUserRequest{Username: "other-dual", Password: "Password-123!"},
	)
	if err != nil {
		t.Fatal(err)
	}
	q := repositories.Use(db)
	if _, err := q.User.Where(q.User.Username.Eq("dual-admin")).UpdateSimple(q.User.UserType.Value(string(enums.UserTypeAdmin))); err != nil {
		t.Fatal(err)
	}
	router := serverhttp.NewRouter()
	call := func(method, path, token, body string, status int) json.RawMessage {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		var envelope struct {
			Code int             `json:"code"`
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &envelope); err != nil {
			t.Fatal(err)
		}
		if rec.Code != status || (status == 200 && envelope.Code != 0) || envelope.Data == nil {
			t.Fatalf("%s %s: %d %s", method, path, rec.Code, rec.Body.String())
		}
		return envelope.Data
	}
	var tenantLogin, platformLogin dto.LoginResponse
	if err := json.Unmarshal(call("POST", "/api/v1/org/auth/login", "", `{"email":"dual@example.test","password":"Password-123!"}`, 200), &tenantLogin); err != nil {
		t.Fatal(err)
	}
	if tenantLogin.User.OrganizationID == nil || *tenantLogin.User.OrganizationID != org.ID ||
		len(tenantLogin.User.RoleIDs) != 1 ||
		!tenantLogin.User.IsOrgAdmin {
		t.Fatalf("tenant permissions: %+v", tenantLogin.User)
	}
	if err := json.Unmarshal(call("POST", "/api/v1/admin/auth/login", "", `{"email":"dual@example.test","password":"Password-123!"}`, 200), &platformLogin); err != nil {
		t.Fatal(err)
	}
	if platformLogin.User.OrganizationID != nil || len(platformLogin.User.RoleIDs) != 0 ||
		len(platformLogin.User.Permissions) != 0 {
		t.Fatalf("platform permissions: %+v", platformLogin.User)
	}
	// Even a dual-role account needs a separate login for each entry.
	call("GET", "/api/v1/org/auth/me", platformLogin.AccessToken, "", 403)
	call("GET", "/api/v1/admin/auth/me", tenantLogin.AccessToken, "", 403)
	call("GET", "/api/v1/admin/organizations", platformLogin.AccessToken, "", 200)
	otherRole, err := q.Role.Where(q.Role.OrganizationID.Eq(other.ID)).First()
	if err != nil {
		t.Fatal(err)
	}
	call(
		"GET",
		fmt.Sprintf("/api/v1/org/roles/%d/permissions", otherRole.ID),
		tenantLogin.AccessToken,
		"",
		404,
	)
	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"other-dual@example.test","password":"Password-123!"}`,
		401,
	)
	// A tenant administrator cannot reset a platform administrator's credentials.
	scoped := repositories.Use(tenant.DB(db, tenant.WithOrganization(ctx, org.ID)))
	bound, err := q.User.Where(q.User.ID.Eq(tenantLogin.User.ID)).First()
	if err != nil {
		t.Fatal(err)
	}
	colleague := &model.User{
		Username:     new("dual-colleague"),
		PasswordHash: bound.PasswordHash,
		Status:       bound.Status,
	}
	if err := scoped.User.Create(colleague); err != nil {
		t.Fatal(err)
	}
	role, err := scoped.Role.Where(scoped.Role.RoleType.Eq(string(enums.RoleTypeOrgAdmin))).First()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("edit role metadata", func(t *testing.T) {
		const rolesPath = "/api/v1/org/roles"
		var custom dto.RoleResponse
		if err := json.Unmarshal(call("POST", rolesPath, tenantLogin.AccessToken, `{"name":"Coach"}`, 201), &custom); err != nil {
			t.Fatal(err)
		}
		path := fmt.Sprintf("%s/%d", rolesPath, custom.ID)
		const body = `{"roleType":"org_admin","name":" Trainer ","description":"Training staff"}`
		call("PUT", path, "", body, 401)
		call("PUT", path, tenantLogin.AccessToken, `{"name":" "}`, 400)
		call("PUT", fmt.Sprintf("%s/%d", rolesPath, role.ID), tenantLogin.AccessToken, body, 403)
		call(
			"PUT",
			fmt.Sprintf("%s/%d", rolesPath, otherRole.ID),
			tenantLogin.AccessToken,
			body,
			404,
		)
		var updated dto.RoleResponse
		if err := json.Unmarshal(call("PUT", path, tenantLogin.AccessToken, body, 200), &updated); err != nil ||
			updated.ID != custom.ID ||
			updated.RoleType != enums.RoleTypeCustom ||
			updated.Name != "Trainer" ||
			updated.Description != "Training staff" {
			t.Fatalf("updated role: %+v, %v", updated, err)
		}
		member, err := services.AuthService.Login(ctx,
			colleague.UsernameText(),
			"Password-123!",
			dto.RequestMeta{}, enums.UserTypeUser)
		if err != nil {
			t.Fatal(err)
		}
		var detail dto.RoleResponse
		if err := json.Unmarshal(call("GET", path, tenantLogin.AccessToken, "", 200), &detail); err != nil ||
			detail != updated {
			t.Fatalf("role detail after update: %+v, %v", detail, err)
		}
		call("GET", rolesPath+"/invalid", tenantLogin.AccessToken, "", 400)
		call("GET", path, "", "", 401)
		call("GET", path, member.AccessToken, "", 403)
		call("GET", fmt.Sprintf("%s/%d", rolesPath, otherRole.ID), tenantLogin.AccessToken, "", 404)
		call("PUT", path, member.AccessToken, body, 403)

		assignPath := "/api/v1/org/users/" + colleague.ID + "/roles"
		call(
			"PUT",
			assignPath,
			tenantLogin.AccessToken,
			fmt.Sprintf(`{"roleIds":[%d,%d]}`, custom.ID, custom.ID),
			200,
		)
		call(
			"PUT",
			assignPath,
			tenantLogin.AccessToken,
			fmt.Sprintf(`{"roleIds":[%d]}`, otherRole.ID),
			400,
		)
		call("PUT", assignPath, tenantLogin.AccessToken, `{}`, 400)
		call("PUT", assignPath, tenantLogin.AccessToken, `{"expectedRoleIds":[],"roleIds":[]}`, 409)
		var assigned dto.UserResponse
		if err := json.Unmarshal(call("GET", "/api/v1/org/auth/me", member.AccessToken, "", 200), &assigned); err != nil ||
			assigned.IsOrgAdmin ||
			len(assigned.RoleIDs) != 1 ||
			assigned.RoleIDs[0] != custom.ID {
			t.Fatalf("role assignment after rejected updates: %+v, %v", assigned, err)
		}
		second := dto.RoleResponse{}
		if err := json.Unmarshal(call("POST", rolesPath, tenantLogin.AccessToken, `{"name":"Second"}`, 201), &second); err != nil {
			t.Fatal(err)
		}
		memberPath := fmt.Sprintf("%s/%d", assignPath, second.ID)
		users := "/api/v1/org/users?"
		checkList := func(filter string, count int64) {
			t.Helper()
			var page dto.PageResult[dto.UserResponse]
			path := fmt.Sprintf("%s%s=%d&keyword=dual-colleague", users, filter, second.ID)
			if err := json.Unmarshal(call("GET", path, tenantLogin.AccessToken, "", 200), &page); err != nil ||
				page.Total != count ||
				int64(len(page.Items)) != count {
				t.Fatalf("membership page: %+v, %v", page, err)
			}
		}
		checkList("excludeRoleId", 1)
		call("GET", users+"roleId=abc", tenantLogin.AccessToken, "", 400)
		call(
			"GET",
			fmt.Sprintf("%sroleId=%d", users, otherRole.ID),
			tenantLogin.AccessToken,
			"",
			404,
		)
		call("PUT", memberPath, "", "", 401)
		call("PUT", memberPath, member.AccessToken, "", 403)
		call(
			"PUT",
			fmt.Sprintf("%s/%d", assignPath, otherRole.ID),
			tenantLogin.AccessToken,
			"",
			404,
		)
		call("PUT", memberPath, tenantLogin.AccessToken, "", 200)
		call("PUT", memberPath, tenantLogin.AccessToken, "", 200)
		checkList("roleId", 1)
		checkList("excludeRoleId", 0)
		call("DELETE", memberPath, tenantLogin.AccessToken, "", 200)
		checkList("roleId", 0)
		if err := json.Unmarshal(call("GET", "/api/v1/org/auth/me", member.AccessToken, "", 200), &assigned); err != nil ||
			len(assigned.RoleIDs) != 1 ||
			assigned.RoleIDs[0] != custom.ID {
			t.Fatalf("unrelated role lost: %+v, %v", assigned, err)
		}
		call(
			"DELETE",
			fmt.Sprintf("/api/v1/org/users/%s/roles/%d", tenantLogin.User.ID, role.ID),
			tenantLogin.AccessToken,
			"",
			400,
		)
		call("PUT", assignPath, tenantLogin.AccessToken, `{"roleIds":[]}`, 200)
		call(
			"PUT",
			"/api/v1/org/users/"+tenantLogin.User.ID+"/roles",
			tenantLogin.AccessToken,
			`{"roleIds":[]}`,
			400,
		)
	})
	if err := scoped.UserRole.Create(&model.UserRole{UserID: colleague.ID, RoleID: role.ID}); err != nil {
		t.Fatal(err)
	}
	colleagueLogin, err := services.AuthService.Login(ctx,
		colleague.UsernameText(),
		"Password-123!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	call(
		"POST",
		fmt.Sprintf("/api/v1/org/users/%s/reset-password", bound.ID),
		colleagueLogin.AccessToken,
		`{"password":"Other-password-123!"}`,
		403,
	)
	// Platform privilege alone grants no tenant role or permission.
	if _, err := scoped.UserRole.Where(scoped.UserRole.UserID.Eq(bound.ID)).Delete(); err != nil {
		t.Fatal(err)
	}
	call("GET", "/api/v1/org/users", tenantLogin.AccessToken, "", 403)
	call("GET", "/api/v1/admin/organizations", platformLogin.AccessToken, "", 200)

	if err := services.PlatformService.SetOrganizationEnabled(ctx, org.ID, false); err != nil {
		t.Fatal(err)
	}
	call("GET", "/api/v1/org/auth/me", tenantLogin.AccessToken, "", 401)
	call(
		"POST",
		"/api/v1/org/auth/login",
		"",
		`{"email":"dual@example.test","password":"Password-123!"}`,
		401,
	)
	call("GET", "/api/v1/admin/auth/me", platformLogin.AccessToken, "", 200)
	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"dual@example.test","password":"Password-123!"}`,
		200,
	)
}
