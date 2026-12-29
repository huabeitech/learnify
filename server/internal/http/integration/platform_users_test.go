package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"github.com/google/uuid"
)

func (f *platformFixture) pagination(t *testing.T) {
	tenantUserPage := f.call(
		t,
		"GET",
		"/api/v1/org/users?keyword=OPERATOR&pageSize=1",
		f.tenantLogin.AccessToken,
		"",
		200,
		0,
	)
	var tenantUsers dto.PageResult[dto.UserResponse]
	if err := json.Unmarshal(tenantUserPage, &tenantUsers); err != nil ||
		tenantUsers.Total != 1 || len(tenantUsers.Items) != 1 || tenantUsers.Items[0].ID != f.tenantLogin.User.ID {
		t.Fatalf("tenant user page: %+v, %v", tenantUsers, err)
	}
	for _, path := range []string{
		"/departments", "/users",
		"/training/questions", "/training/papers", "/training/paper-imports",
	} {
		f.call(
			t,
			"GET",
			"/api/v1/org"+path+"?pageSize=101",
			f.tenantLogin.AccessToken,
			"",
			400,
			httpx.CodeInvalidParam,
		)
		raw := f.call(
			t,
			"GET",
			"/api/v1/org"+path+"?page=3&pageSize=1",
			f.tenantLogin.AccessToken,
			"",
			200,
			0,
		)
		var page dto.PageResult[json.RawMessage]
		if err := json.Unmarshal(raw, &page); err != nil || page.Items == nil ||
			len(page.Items) != 0 {
			t.Fatalf("empty page for %s: %s, %v", path, raw, err)
		}
	}
}

func (f *platformFixture) departments(t *testing.T) {
	const path = "/api/v1/org/departments"
	token := f.tenantLogin.AccessToken
	readTree := func() []dto.Department {
		raw := f.call(t, "GET", path+"/tree", token, "", 200, 0)
		var rows []dto.Department
		if err := json.Unmarshal(raw, &rows); err != nil {
			t.Fatal(err)
		}
		return rows
	}
	f.call(t, "GET", path+"/tree", "", "", 401, httpx.CodeUnauthorized)
	f.call(
		t,
		"PUT",
		path+"/1/move",
		f.root.AccessToken,
		`{"targetId":0,"placement":"inside"}`,
		403,
		httpx.CodeForbidden,
	)
	f.call(t, "POST", path, token, `{"name":"A"}`, 201, 0)
	f.call(t, "POST", path, token, `{"name":"B"}`, 201, 0)
	rows := readTree()
	if len(rows) != 2 {
		t.Fatal(rows)
	}
	var overview dto.DepartmentOverview
	rawOverview := f.call(t, "GET", path+"/tree?summary=true", token, "", 200, 0)
	if err := json.Unmarshal(rawOverview, &overview); err != nil ||
		overview.TotalMembers != 1 ||
		len(overview.Departments) != 2 {
		t.Fatalf("overview with unassigned user: %s", rawOverview)
	}
	a, b := rows[0].ID, rows[1].ID
	move := func(id, target uint64, place string, status, code int) {
		f.call(
			t,
			"PUT",
			fmt.Sprintf("%s/%d/move", path, id),
			token,
			fmt.Sprintf(`{"targetId":%d,"placement":%q}`, target, place),
			status,
			code,
		)
	}
	move(b, a, "before", 200, 0)
	if rows := readTree(); rows[0].ID != b {
		t.Fatal(rows)
	}
	move(b, a, "inside", 200, 0)
	renameURL := fmt.Sprintf("%s/%d", path, b)
	f.call(t, "PUT", renameURL, "", `{"name":"C"}`, 401, httpx.CodeUnauthorized)
	f.call(t, "PUT", renameURL, f.root.AccessToken, `{"name":"C"}`, 403, httpx.CodeForbidden)
	f.call(t, "PUT", renameURL, token, `{"name":" "}`, 400, httpx.CodeInvalidParam)
	f.call(t, "PUT", renameURL, token, `{"name":"A"}`, 409, httpx.CodeConflict)
	f.call(t, "PUT", path+"/999999", token, `{"name":"C"}`, 404, httpx.CodeNotFound)
	f.call(t, "PUT", renameURL, token, `{"name":" C "}`, 200, 0)
	move(a, b, "inside", 400, httpx.CodeInvalidParam)
	move(b, 999999, "before", 404, httpx.CodeNotFound)
	q := repositories.Use(tenant.DB(f.db, tenant.WithOrganization(t.Context(), f.org.ID))).User
	if _, err := q.Where(q.ID.Eq(f.tenantLogin.User.ID)).UpdateSimple(q.DepartmentID.Value(b)); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = q.Where(q.ID.Eq(f.tenantLogin.User.ID)).UpdateSimple(q.DepartmentID.Null()) }()
	for _, row := range readTree() {
		if row.ID == b && (row.ParentID != a || row.Members != 1 || row.Name != "C") {
			t.Fatal(row)
		}
	}
	for dept, total := range map[uint64]int64{a: 0, b: 1} {
		raw := f.call(
			t,
			"GET",
			fmt.Sprintf("/api/v1/org/users?departmentId=%d&keyword=operator", dept),
			token,
			"",
			200,
			0,
		)
		var result dto.PageResult[dto.UserResponse]
		if err := json.Unmarshal(raw, &result); err != nil || result.Total != total {
			t.Fatalf("department %d: %s", dept, raw)
		}
	}
	f.call(t, "GET", "/api/v1/org/users?departmentId=abc", token, "", 400, httpx.CodeInvalidParam)
	move(b, 0, "inside", 200, 0)
	for _, row := range readTree() {
		if row.ParentID != 0 {
			t.Fatal(row)
		}
	}
}

func (f *platformFixture) userSearch(t *testing.T) {
	f.call(t, "POST", "/api/v1/auth/login", "", `{}`, 404, httpx.CodeNotFound)
	f.call(
		t,
		"GET",
		"/api/v1/management/users",
		f.tenantLogin.AccessToken,
		"",
		404,
		httpx.CodeNotFound,
	)
	f.call(
		t,
		"GET",
		"/api/v1/learning/folders",
		f.tenantLogin.AccessToken,
		"",
		404,
		httpx.CodeNotFound,
	)
	f.call(t, "GET", "/api/v1/admin/auth/me", f.root.AccessToken, "", 200, 0)
	f.call(
		t,
		"GET",
		"/api/v1/admin/organizations?page=0",
		f.root.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"GET",
		"/api/v1/admin/organizations/99999",
		f.root.AccessToken,
		"",
		404,
		httpx.CodeNotFound,
	)
	f.call(t, "GET", "/api/v1/admin/organizations", f.root.AccessToken, "", 200, 0)

	for _, value := range []string{f.root.User.ID, f.tenantLogin.User.ID} {
		id, err := uuid.Parse(value)
		if err != nil || id.Version() != 7 {
			t.Fatalf("expected UUID v7 user ID: %q", value)
		}
	}
	f.call(t, "GET", "/api/v1/admin/users", "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", "/api/v1/admin/users", f.tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(t, "GET", "/api/v1/admin/users?status=3", f.root.AccessToken, "", 200, httpx.CodeOK)
	for _, query := range []string{"page=0", "pageSize=101", "organizationId=0", "userType=owner", "status=4", "userId=0", "userId=-1", "userId=abc", "userId=1.5", "userId=18446744073709551616"} {
		f.call(
			t,
			"GET",
			"/api/v1/admin/users?"+query,
			f.root.AccessToken,
			"",
			400,
			httpx.CodeInvalidParam,
		)
	}
	f.call(
		t,
		"GET",
		"/api/v1/admin/users?organizationId=99999",
		f.root.AccessToken,
		"",
		404,
		httpx.CodeNotFound,
	)
	for _, tc := range []struct {
		query string
		total int64
		count int
	}{
		{"", 2, 2},
		{"pageSize=1", 2, 1},
		{"pageSize=1&page=3", 2, 0},
		{"userType=admin", 1, 1},
		{fmt.Sprintf("userId=%s", f.root.User.ID), 1, 1},
		{fmt.Sprintf("userId=%s&userType=user", f.root.User.ID), 0, 0},
		{fmt.Sprintf("userId=%s&organizationId=%d", f.root.User.ID, f.org.ID), 0, 0},
		{fmt.Sprintf("userId=%s&keyword=Operator", f.tenantLogin.User.ID), 1, 1},
		{"userId=019a3f25-8100-7000-8000-000000000001", 0, 0},
		{"userType=user&status=1", 1, 1},
		{"status=2", 0, 0},
		{"keyword=Operator", 1, 1},
		{"keyword=operator%40example.test", 1, 1},
		{"keyword=13800138000", 1, 1},
		{fmt.Sprintf("organizationId=%d", f.org.ID), 1, 1},
		{fmt.Sprintf("organizationId=%d&userType=admin&keyword=platform", f.org.ID), 0, 0},
	} {
		raw := f.call(t, "GET", "/api/v1/admin/users?"+tc.query, f.root.AccessToken, "", 200, 0)
		var page dto.PageResult[dto.PlatformUserResponse]
		if err := json.Unmarshal(raw, &page); err != nil {
			t.Fatal(err)
		}
		if page.Total != tc.total || len(page.Items) != tc.count || page.Items == nil {
			t.Fatalf("users query %q: %s", tc.query, raw)
		}
		if bytes.Contains(raw, []byte("password")) || bytes.Contains(raw, []byte("Password")) {
			t.Fatal("user search leaked password fields")
		}
		for _, user := range page.Items {
			if user.UserType == enums.UserTypeUser && user.OrganizationName != f.org.Name {
				t.Fatalf("missing organization label: %+v", user)
			}
			if user.UserType == enums.UserTypeAdmin && user.OrganizationID != nil {
				t.Fatal("platform admin acquired tenant")
			}
		}
	}
}
