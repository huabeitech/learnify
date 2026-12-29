package http

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"mime"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/services"
	"learnify/server/internal/tenant"
	questioncontent "learnify/shared/question/content"
	qkind "learnify/shared/question/enums"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func TestPlatformAuthenticationAndTenantManagement(t *testing.T) {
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
	router := NewRouter()
	call := func(method, path, token, body string, status, code int) json.RawMessage {
		t.Helper()
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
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
		if rec.Code != status || envelope.Code != code || envelope.Message == "" ||
			envelope.Data == nil {
			t.Fatalf("%s %s: status=%d body=%s", method, path, rec.Code, rec.Body.String())
		}
		return envelope.Data
	}
	t.Run("plan version conflict", func(t *testing.T) {
		const path = "/api/v1/admin/plans"
		token := root.AccessToken
		list := func() dto.Plan {
			t.Helper()
			var plans dto.PageResult[dto.Plan]
			if err := json.Unmarshal(call("GET", path, token, "", 200, 0), &plans); err != nil ||
				plans.Total != 1 || len(plans.Items) != 1 {
				t.Fatal(plans, err)
			}
			return plans.Items[0]
		}
		call(
			"POST",
			path,
			token,
			`{"code":"demo","edition":"custom","name":"Basic","mode":"once","members":5}`,
			200,
			0,
		)
		var options dto.PageResult[dto.Plan]
		if err := json.Unmarshal(call("GET", path+"?options=true", token, "", 200, 0), &options); err != nil ||
			options.Total != 1 ||
			len(options.Items) != 1 {
			t.Fatal(options, err)
		}
		plan := list()
		if plan.ID == 0 || plan.Version != 1 || plan.Features == nil {
			t.Fatal(plan)
		}
		plan.Name = "Standard"
		body, err := json.Marshal(plan)
		if err != nil {
			t.Fatal(err)
		}
		call("POST", path, token, string(body), 200, 0)
		call("POST", path, token, string(body), 400, httpx.CodeInvalidParam)
		if updated := list(); updated.Version != 2 || updated.Name != plan.Name {
			t.Fatal(updated)
		}
	})
	t.Run("billing visibility and audit", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/admin/organizations/%d/billing", org.ID)
		token := root.AccessToken
		var initial dto.BillingSummary
		if err := json.Unmarshal(call("GET", path, token, "", 200, 0), &initial); err != nil ||
			initial.Logs == nil || len(initial.Logs) != 0 || initial.Usage == nil {
			t.Fatal(initial, err)
		}
		body := fmt.Sprintf(
			`{"version":%d,"gift":21,"reason":"线下增购 · 内部备注","request":%q}`,
			initial.Version,
			uuid.NewString(),
		)
		call("POST", path, token, body, 200, 0)
		call("POST", path, token, body, 400, httpx.CodeInvalidParam)
		usage := model.TokenUsage{
			OrganizationID: org.ID,
			TaskID:         33,
			Reservation:    uuid.NewString(),
			Allocation:     "[]",
		}
		if err := db.Create(&usage).Error; err != nil {
			t.Fatal(err)
		}
		var full dto.BillingSummary
		if err := json.Unmarshal(call("GET", path, token, "", 200, 0), &full); err != nil ||
			len(full.Logs) != 1 || full.Logs[0].Actor != root.User.Username ||
			full.Version != initial.Version+1 || full.Available != initial.Available+21 {
			t.Fatal(full, err)
		}
		// 流水按组织隔离，组织端不暴露后台备注和其他组织的数据。
		if err := db.Create(&model.CreditEntry{OrganizationID: org.ID + 100, Delta: 123, Reason: "other"}).Error; err != nil {
			t.Fatal(err)
		}
		var entries dto.PageResult[dto.CreditEntry]
		if err := json.Unmarshal(call("GET", "/api/v1/org/billing/credits?page=1&pageSize=10", tenantLogin.AccessToken, "", 200, 0), &entries); err != nil ||
			entries.Total != 1 ||
			len(entries.Items) != 1 ||
			entries.Items[0].Delta != 21 ||
			entries.Items[0].Actor != "" ||
			entries.Items[0].Type != enums.CreditEntryTypeGift ||
			entries.Items[0].Reason != "" {
			t.Fatal(entries, err)
		}
		call(
			"POST",
			"/api/v1/admin/model-rates",
			token,
			`{"model":"demo","inputRate":0,"outputRate":400}`,
			400,
			httpx.CodeInvalidParam,
		)
		call(
			"POST",
			"/api/v1/admin/model-rates",
			token,
			`{"model":"demo","inputRate":100,"outputRate":300,"create":true}`,
			200,
			0,
		)
		call(
			"POST",
			"/api/v1/admin/model-rates",
			token,
			`{"model":"demo","inputRate":100,"outputRate":400}`,
			200,
			0,
		)
		const ratePath = "/api/v1/admin/model-rates"
		var page dto.PageResult[dto.ModelRate]
		if err := json.Unmarshal(call("GET", ratePath, token, "", 200, 0), &page); err != nil ||
			page.Total != 1 || len(page.Items) != 1 || page.Items[0].OutputRate != 400 {
			t.Fatal(page, err)
		}
		call(
			"POST",
			ratePath,
			token,
			`{"model":"demo","inputRate":1,"outputRate":2,"create":true}`,
			409,
			httpx.CodeConflict,
		)
		call(
			"POST",
			ratePath,
			token,
			`{"model":"other","inputRate":3,"outputRate":4,"create":true}`,
			200,
			0,
		)
		call("GET", ratePath+"?page=0", token, "", 400, httpx.CodeInvalidParam)
		if err := json.Unmarshal(call("GET", ratePath+"?page=1&pageSize=1&keyword=dem", token, "", 200, 0), &page); err != nil ||
			page.Total != 1 ||
			len(page.Items) != 1 ||
			page.Items[0].OutputRate != 400 {
			t.Fatal(page, err)
		}
		if err := json.Unmarshal(call("GET", ratePath+"?page=2&pageSize=1", token, "", 200, 0), &page); err != nil ||
			page.Total != 2 ||
			len(page.Items) != 1 ||
			page.Items[0].Model != "other" {
			t.Fatal(page, err)
		}
		var mine struct {
			Logs  json.RawMessage              `json:"logs"`
			Usage []map[string]json.RawMessage `json:"usage"`
		}
		data := call("GET", "/api/v1/org/billing", tenantLogin.AccessToken, "", 200, 0)
		if err := json.Unmarshal(data, &mine); err != nil {
			t.Fatal(err)
		}
		if mine.Logs != nil || len(mine.Usage) != 1 {
			t.Fatal(string(data))
		}
		entry := mine.Usage[0]
		if string(entry["taskId"]) != "33" || entry["createdAt"] == nil ||
			entry["allocation"] != nil || entry["reservation"] != nil {
			t.Fatal(string(data))
		}
		var logs dto.PageResult[dto.PlatformOperationLog]
		data = call(
			"GET",
			fmt.Sprintf("/api/v1/admin/logs?organizationId=%d&pageSize=1", org.ID),
			token,
			"",
			200,
			0,
		)
		if err := json.Unmarshal(data, &logs); err != nil {
			t.Fatal(err)
		}
		if logs.Total != 2 || len(logs.Items) != 1 {
			t.Fatal(logs)
		}
		last := logs.Items[0]
		if last.Success || last.Action != "entitlement:update" ||
			last.OperatorID != root.User.ID || last.ClientIP == "" {
			t.Fatal(last)
		}
	})
	t.Run("pending usage is independent of recent calls", func(t *testing.T) {
		path := fmt.Sprintf("/api/v1/admin/organizations/%d/reconcile", org.ID)
		token := root.AccessToken
		call("GET", path, "", "", 401, httpx.CodeUnauthorized)
		call("GET", path, tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
		call("GET", path+"?page=0", token, "", 400, httpx.CodeInvalidParam)
		old := time.Now().Add(-2 * time.Hour)
		rows := []model.TokenUsage{
			{
				OrganizationID: org.ID,
				Reservation:    uuid.NewString(),
				Allocation:     "[]",
				CreatedAt:      old,
				Model:          "old",
			},
			{
				OrganizationID: org.ID + 100,
				Reservation:    uuid.NewString(),
				Allocation:     "[]",
				CreatedAt:      old,
			},
		}
		for range 50 {
			rows = append(
				rows,
				model.TokenUsage{
					OrganizationID: org.ID,
					Reservation:    uuid.NewString(),
					Allocation:     "[]",
					Settled:        true,
				},
			)
		}
		if err := db.Create(&rows).Error; err != nil {
			t.Fatal(err)
		}
		var summary dto.BillingSummary
		data := call(
			"GET",
			fmt.Sprintf("/api/v1/admin/organizations/%d/billing", org.ID),
			token,
			"",
			200,
			0,
		)
		if err := json.Unmarshal(data, &summary); err != nil || len(summary.Usage) != 50 ||
			summary.Usage[49].ID <= rows[0].ID {
			t.Fatal(err, string(data))
		}
		var page dto.PageResult[dto.PendingUsage]
		data = call("GET", path+"?pageSize=1", token, "", 200, 0)
		if err := json.Unmarshal(data, &page); err != nil || len(page.Items) != 1 ||
			page.Items[0].ID != rows[0].ID ||
			page.Items[0].Model != "old" || page.Items[0].WaitSeconds != 0 {
			t.Fatal(err, string(data))
		}
		confirm := func(id uint64, status, code int) {
			t.Helper()
			call("POST", path, token, fmt.Sprintf(`{"id":%d,"reason":"核对未消耗"}`, id), status, code)
		}
		confirm(rows[1].ID, 404, httpx.CodeNotFound)
		confirm(rows[0].ID, 200, 0)
		confirm(rows[0].ID, 409, httpx.CodeConflict)
		data = call("GET", path, token, "", 200, 0)
		if err := json.Unmarshal(data, &page); err != nil {
			t.Fatal(err)
		}
		for _, row := range page.Items {
			if row.ID == rows[0].ID || row.ID == rows[1].ID || row.WaitSeconds <= 0 {
				t.Fatal(string(data))
			}
		}
	})
	call("POST", "/api/v1/admin/auth/login", "", `{}`, 400, httpx.CodeInvalidParam)
	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"username":"platform-root","password":"Platform-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"invalid","password":"Platform-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"missing@example.com","password":"Platform-123!"}`,
		401,
		httpx.CodeUnauthorized,
	)
	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"platform-root@example.com","password":"wrong-password"}`,
		401,
		httpx.CodeUnauthorized,
	)
	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":" platform-root@example.com ","password":"Platform-123!"}`,
		200,
		httpx.CodeOK,
	)

	call(
		"POST",
		"/api/v1/admin/auth/login",
		"",
		`{"email":"operator@example.test","password":"Tenant-123!"}`,
		401,
		httpx.CodeUnauthorized,
	)
	call(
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
		call("POST", loginPath, "", body, 400, httpx.CodeInvalidParam)
	}
	for _, body := range []string{
		`{"account":"platform-root","password":"Platform-123!"}`,
		`{"account":"platform-root@example.com","password":"Platform-123!"}`,
		`{"account":"tenant-admin","password":"wrong"}`,
	} {
		call("POST", loginPath, "", body, 401, httpx.CodeUnauthorized)
	}
	const adminLoginPath = "/api/v1/admin/auth/login"
	call(
		"POST",
		adminLoginPath,
		"",
		`{"account":"platform-root","email":"platform-root@example.com","password":"Platform-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	call("POST", adminLoginPath, "",
		`{"account":"tenant-admin","password":"Tenant-123!"}`,
		401, httpx.CodeUnauthorized)
	for _, account := range []string{" platform-root ", " platform-root@example.com "} {
		body := fmt.Sprintf(`{"account":"%s","password":"Platform-123!"}`, account)
		data := call("POST", adminLoginPath, "", body, 200, httpx.CodeOK)
		var result dto.LoginResponse
		if err := json.Unmarshal(data, &result); err != nil ||
			result.User.ID != root.User.ID || result.AccessToken == "" {
			t.Fatalf(
				"unexpected platform login for %q: user=%s err=%v",
				account,
				result.User.ID,
				err,
			)
		}
		call("POST", "/api/v1/admin/auth/logout", result.AccessToken, "", 200, httpx.CodeOK)
	}
	for _, account := range []string{" tenant-admin ", " operator@example.test "} {
		body := fmt.Sprintf(`{"account":"%s","password":"Tenant-123!"}`, account)
		data := call("POST", loginPath, "", body, 200, httpx.CodeOK)
		var result dto.LoginResponse
		if err := json.Unmarshal(data, &result); err != nil ||
			result.User.ID != tenantLogin.User.ID ||
			result.AccessToken == "" {
			t.Fatalf("unexpected login for %q: user=%s err=%v", account, result.User.ID, err)
		}
		call("POST", "/api/v1/org/auth/logout", result.AccessToken, "", 200, httpx.CodeOK)
	}
	call("GET", "/api/v1/admin/organizations", "", "", 401, httpx.CodeUnauthorized)
	call(
		"GET",
		"/api/v1/admin/organizations",
		tenantLogin.AccessToken,
		"",
		403,
		httpx.CodeForbidden,
	)
	call("GET", "/api/v1/org/users", root.AccessToken, "", 403, httpx.CodeForbidden)
	mailPath := "/api/v1/admin/mail-records"
	call("GET", mailPath, "", "", 401, httpx.CodeUnauthorized)
	call("GET", mailPath, tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	call("GET", mailPath, root.AccessToken, "", 200, httpx.CodeOK)
	call("GET", mailPath+"?status=unknown", root.AccessToken, "", 400, httpx.CodeInvalidParam)
	call("GET", mailPath+"?start=invalid", root.AccessToken, "", 400, httpx.CodeInvalidParam)
	call("GET", mailPath+"/123", root.AccessToken, "", 404, httpx.CodeNotFound)
	call("POST", mailPath+"/123/resend", tenantLogin.AccessToken, "{}", 403, httpx.CodeForbidden)
	call("POST", "/api/v1/public/activation/verify", "", "{}", 400, httpx.CodeInvalidParam)
	tenantUserPage := call(
		"GET",
		"/api/v1/org/users?keyword=OPERATOR&pageSize=1",
		tenantLogin.AccessToken,
		"",
		200,
		0,
	)
	var tenantUsers dto.PageResult[dto.UserResponse]
	if err := json.Unmarshal(tenantUserPage, &tenantUsers); err != nil ||
		tenantUsers.Total != 1 || len(tenantUsers.Items) != 1 || tenantUsers.Items[0].ID != tenantLogin.User.ID {
		t.Fatalf("tenant user page: %+v, %v", tenantUsers, err)
	}
	for _, path := range []string{
		"/departments", "/users",
		"/training/questions", "/training/papers", "/training/paper-imports",
	} {
		call(
			"GET",
			"/api/v1/org"+path+"?pageSize=101",
			tenantLogin.AccessToken,
			"",
			400,
			httpx.CodeInvalidParam,
		)
		raw := call(
			"GET",
			"/api/v1/org"+path+"?page=3&pageSize=1",
			tenantLogin.AccessToken,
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

	t.Run("paper import access", func(t *testing.T) {
		const path = "/api/v1/org/training/paper-imports"
		for _, r := range []struct{ method, suffix string }{{"GET", ""}, {"POST", ""}, {"GET", "/7"}, {"GET", "/7/source"}, {"GET", "/7/items"}, {"PATCH", "/7/draft"}, {"POST", "/7/publish"}, {"POST", "/7/retry"}} {
			call(r.method, path+r.suffix, "", "{}", 401, httpx.CodeUnauthorized)
			call(r.method, path+r.suffix, root.AccessToken, "{}", 403, httpx.CodeForbidden)
		}
		call("GET", path+"/invalid", tenantLogin.AccessToken, "", 400, httpx.CodeInvalidParam)
		call("GET", path+"/7", tenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
		call("POST", path, tenantLogin.AccessToken, "{}", 400, httpx.CodeInvalidParam)
	})
	t.Run("department tree and direct members", func(t *testing.T) {
		const path = "/api/v1/org/departments"
		token := tenantLogin.AccessToken
		readTree := func() []dto.Department {
			raw := call("GET", path+"/tree", token, "", 200, 0)
			var rows []dto.Department
			if err := json.Unmarshal(raw, &rows); err != nil {
				t.Fatal(err)
			}
			return rows
		}
		call("GET", path+"/tree", "", "", 401, httpx.CodeUnauthorized)
		call(
			"PUT",
			path+"/1/move",
			root.AccessToken,
			`{"targetId":0,"placement":"inside"}`,
			403,
			httpx.CodeForbidden,
		)
		call("POST", path, token, `{"name":"A"}`, 201, 0)
		call("POST", path, token, `{"name":"B"}`, 201, 0)
		rows := readTree()
		if len(rows) != 2 {
			t.Fatal(rows)
		}
		var overview dto.DepartmentOverview
		rawOverview := call("GET", path+"/tree?summary=true", token, "", 200, 0)
		if err := json.Unmarshal(rawOverview, &overview); err != nil ||
			overview.TotalMembers != 1 ||
			len(overview.Departments) != 2 {
			t.Fatalf("overview with unassigned user: %s", rawOverview)
		}
		a, b := rows[0].ID, rows[1].ID
		move := func(id, target uint64, place string, status, code int) {
			call(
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
		call("PUT", renameURL, "", `{"name":"C"}`, 401, httpx.CodeUnauthorized)
		call("PUT", renameURL, root.AccessToken, `{"name":"C"}`, 403, httpx.CodeForbidden)
		call("PUT", renameURL, token, `{"name":" "}`, 400, httpx.CodeInvalidParam)
		call("PUT", renameURL, token, `{"name":"A"}`, 409, httpx.CodeConflict)
		call("PUT", path+"/999999", token, `{"name":"C"}`, 404, httpx.CodeNotFound)
		call("PUT", renameURL, token, `{"name":" C "}`, 200, 0)
		move(a, b, "inside", 400, httpx.CodeInvalidParam)
		move(b, 999999, "before", 404, httpx.CodeNotFound)
		q := repositories.Use(tenant.DB(db, tenant.WithOrganization(ctx, org.ID))).User
		if _, err := q.Where(q.ID.Eq(tenantLogin.User.ID)).UpdateSimple(q.DepartmentID.Value(b)); err != nil {
			t.Fatal(err)
		}
		defer func() { _, _ = q.Where(q.ID.Eq(tenantLogin.User.ID)).UpdateSimple(q.DepartmentID.Null()) }()
		for _, row := range readTree() {
			if row.ID == b && (row.ParentID != a || row.Members != 1 || row.Name != "C") {
				t.Fatal(row)
			}
		}
		for dept, total := range map[uint64]int64{a: 0, b: 1} {
			raw := call(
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
		call("GET", "/api/v1/org/users?departmentId=abc", token, "", 400, httpx.CodeInvalidParam)
		move(b, 0, "inside", 200, 0)
		for _, row := range readTree() {
			if row.ParentID != 0 {
				t.Fatal(row)
			}
		}
	})
	coursesPath := "/api/v1/org/training/courses"
	call("GET", coursesPath, "", "", 401, httpx.CodeUnauthorized)
	call("GET", coursesPath, root.AccessToken, "", 403, httpx.CodeForbidden)
	call("GET", coursesPath+"?page=0", tenantLogin.AccessToken, "", 400, httpx.CodeInvalidParam)
	call("POST", coursesPath, tenantLogin.AccessToken, `{"title":""}`, 400, httpx.CodeInvalidParam)
	call(
		"POST",
		coursesPath,
		tenantLogin.AccessToken,
		`{"title":"缺少摘要"}`,
		400,
		httpx.CodeInvalidParam,
	)
	var createdDraft dto.SavedCourseDraft
	rawCreated := call(
		"POST",
		coursesPath,
		tenantLogin.AccessToken,
		`{"title":"入门课程","summary":"认识课程的基本内容","introduction":"<p>课程简介</p>"}`,
		201,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCreated, &createdDraft); err != nil || createdDraft.CourseID == 0 ||
		createdDraft.Lessons == nil ||
		createdDraft.Summary != "认识课程的基本内容" || createdDraft.Introduction != "<p>课程简介</p>" {
		t.Fatalf("create draft response: %s, %v", rawCreated, err)
	}
	var coursePage dto.PageResult[dto.CourseListItem]
	rawCourses := call(
		"GET",
		coursesPath+"?pageSize=1",
		tenantLogin.AccessToken,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCourses, &coursePage); err != nil || coursePage.Total != 1 ||
		len(coursePage.Items) != 1 {
		t.Fatalf("course page: %+v, %v", coursePage, err)
	}
	course := coursePage.Items[0]
	if course.Status != "draft" || course.ID != createdDraft.CourseID ||
		course.HasChanges || course.Summary != createdDraft.Summary ||
		course.UpdatedBy != "Tenant Operator" {
		t.Fatalf("created draft: %+v", course)
	}
	coursePath := fmt.Sprintf("%s/%d", coursesPath, course.ID)
	draftPath := coursePath + "/draft"
	currentDraft := func() dto.SavedCourseDraft {
		t.Helper()
		var draft dto.SavedCourseDraft
		raw := call("GET", coursePath+"/editable", tenantLogin.AccessToken, "", 200, httpx.CodeOK)
		if err := json.Unmarshal(raw, &draft); err != nil {
			t.Fatal(err)
		}
		return draft
	}
	publish := func(d dto.SavedCourseDraft, status, code int) {
		t.Helper()
		call(
			"POST",
			coursePath+"/publish",
			tenantLogin.AccessToken,
			fmt.Sprintf(`{"updatedAt":%q}`, d.UpdatedAt.Format(time.RFC3339Nano)),
			status,
			code,
		)
	}
	call("GET", coursePath+"/editable", root.AccessToken, "", 403, httpx.CodeForbidden)
	if draft := currentDraft(); draft.PublishIssue == "" || draft.Introduction != "<p>课程简介</p>" {
		t.Fatalf("incomplete editable draft: %+v", draft)
	}
	publish(createdDraft, 400, httpx.CodeInvalidParam)
	for _, lessons := range []string{
		`[{"title":"目录","kind":"folder"}]`,
		`[{"title":"章节","kind":"text","children":[{"title":"子章节","kind":"text"}]}]`,
		`[{"title":"章节","kind":"text","parentId":1}]`,
	} {
		body := fmt.Sprintf(`{"title":"入门课程","summary":"认识课程的基本内容","lessons":%s}`, lessons)
		call("POST", coursesPath, tenantLogin.AccessToken, body, 400, httpx.CodeInvalidParam)
	}
	first := fmt.Sprintf(
		`{"baseUpdatedAt":%q,"title":"入门课程","summary":"认识课程的基本内容","lessons":[{"title":"第一节","kind":"text","content":"<h1>初始正文</h1>"}]}`,
		createdDraft.UpdatedAt.Format(time.RFC3339Nano),
	)
	var savedDraft dto.SavedCourseDraft
	rawSaved := call("PUT", draftPath, tenantLogin.AccessToken, first, 200, httpx.CodeOK)
	if err := json.Unmarshal(rawSaved, &savedDraft); err != nil ||
		savedDraft.CourseID != course.ID ||

		len(savedDraft.Lessons) != 1 {
		t.Fatalf("save draft response: %s, %v", rawSaved, err)
	}
	next := fmt.Sprintf(
		`{"baseUpdatedAt":%q,"title":"入门课程","summary":"认识课程的基本内容","lessons":[{"title":"第一节","kind":"text","content":"<h1>初始正文</h1>"}]}`,
		savedDraft.UpdatedAt.Format(time.RFC3339Nano),
	)
	call("PUT", draftPath, tenantLogin.AccessToken, next, 200, httpx.CodeOK)
	call("PUT", draftPath, tenantLogin.AccessToken, first, 409, httpx.CodeConflict)
	publish(createdDraft, 409, httpx.CodeConflict)
	firstDraft := currentDraft()
	publish(firstDraft, 200, httpx.CodeOK)
	publish(firstDraft, 409, httpx.CodeConflict)
	before := call("GET", coursePath, tenantLogin.AccessToken, "", 200, httpx.CodeOK)
	base := currentDraft()
	if base.HasChanges || base.Status != "listed" {
		t.Fatalf("not listed: %+v", base)
	}
	second := fmt.Sprintf(
		`{"baseUpdatedAt":%q,"title":"更新后的课程","summary":"新版摘要","lessons":[{"title":"第二版","kind":"text","content":"<p>更新</p>"}]}`,
		base.UpdatedAt.Format(time.RFC3339Nano),
	)
	call("PUT", draftPath, tenantLogin.AccessToken, second, 200, httpx.CodeOK)
	rawCourses = call(
		"GET",
		coursesPath+"?keyword=更新后的课程",
		tenantLogin.AccessToken,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCourses, &coursePage); err != nil || coursePage.Total != 1 ||
		coursePage.Items[0].Title != "入门课程" || !coursePage.Items[0].HasChanges {
		t.Fatalf("draft search: %s, %v", rawCourses, err)
	}
	if current := call("GET", coursePath, tenantLogin.AccessToken, "", 200, httpx.CodeOK); !bytes.Equal(
		before,
		current,
	) {
		t.Fatalf("saving a draft changed the published course: %s", current)
	}
	secondDraft := currentDraft()
	publish(secondDraft, 200, httpx.CodeOK)
	var currentCourse dto.CourseDetail
	rawCurrent := call(
		"GET",
		fmt.Sprintf("%s/%d", coursesPath, course.ID),
		tenantLogin.AccessToken,
		"",
		200,
		httpx.CodeOK,
	)
	if err := json.Unmarshal(rawCurrent, &currentCourse); err != nil ||
		currentCourse.Title != "更新后的课程" || currentCourse.Summary != "新版摘要" {
		t.Fatalf("current course: %+v, %v", currentCourse, err)
	}
	const recordsPath = "/api/v1/org/training/course-enrollments"
	var recordAvatarPath string
	t.Run("course categories preserve content and enrollment", func(t *testing.T) {
		const categoriesPath = "/api/v1/org/training/course-categories"
		token := tenantLogin.AccessToken
		call("GET", categoriesPath, root.AccessToken, "", 403, httpx.CodeForbidden)
		call("GET", coursesPath+"?categoryId=-1", token, "", 400, httpx.CodeInvalidParam)
		overview := func() dto.CourseCategoryOverview {
			t.Helper()
			var result dto.CourseCategoryOverview
			raw := call("GET", categoriesPath, token, "", 200, httpx.CodeOK)
			if err := json.Unmarshal(raw, &result); err != nil {
				t.Fatal(err)
			}
			return result
		}
		call("POST", categoriesPath, token, `{"name":"入门"}`, 201, httpx.CodeOK)
		call("POST", categoriesPath, token, `{"name":" 入门 "}`, 409, httpx.CodeConflict)
		call("POST", categoriesPath, token, `{"name":"进阶"}`, 201, httpx.CodeOK)
		initial := overview()
		if initial.Total != 1 || initial.Uncategorized != 1 || len(initial.Categories) != 2 {
			t.Fatalf("unexpected initial overview: %+v", initial)
		}
		first, second := initial.Categories[0], initial.Categories[1]
		firstPath := fmt.Sprintf("%s/%d", categoriesPath, first.ID)
		call("PUT", firstPath, token, `{"name":"基础"}`, 200, httpx.CodeOK)
		call("PUT", firstPath+"/move", token, fmt.Sprintf(
			`{"targetId":%d,"placement":"after"}`, second.ID,
		), 200, httpx.CodeOK)
		moved := overview().Categories
		if moved[0].ID != second.ID || moved[1].ID != first.ID || moved[1].Name != "基础" {
			t.Fatalf("unexpected category order: %+v", moved)
		}

		call("GET", coursesPath+"?status=invalid", token, "", 400, httpx.CodeInvalidParam)
		call("PUT", coursePath+"/listed", token, `{}`, 400, httpx.CodeInvalidParam)
		call(
			"PUT",
			coursePath+"/listed",
			root.AccessToken,
			`{"listed":true}`,
			403,
			httpx.CodeForbidden,
		)
		call("PUT", coursePath+"/listed", token, `{"listed":true}`, 200, httpx.CodeOK)
		joinPath := fmt.Sprintf("/api/v1/org/courses/library/%d/join", course.ID)
		var enrollment uint64
		if err := json.Unmarshal(call("POST", joinPath, token, "", 200, httpx.CodeOK), &enrollment); err != nil {
			t.Fatal(err)
		}
		t.Run("managed enrollment records", func(t *testing.T) {
			call("POST", joinPath, token, "", 200, httpx.CodeOK)
			call("GET", recordsPath, "", "", 401, httpx.CodeUnauthorized)
			call("GET", recordsPath, root.AccessToken, "", 403, httpx.CodeForbidden)
			call("GET", recordsPath+"?from=invalid", token, "", 400, httpx.CodeInvalidParam)
			var records dto.PageResult[dto.CourseEnrollmentRecord]
			raw := call(
				"GET",
				recordsPath+"?learner=tenant-admin&pageSize=1",
				token,
				"",
				200,
				httpx.CodeOK,
			)
			if err := json.Unmarshal(raw, &records); err != nil || records.Total != 1 ||
				len(records.Items) != 1 {
				t.Fatalf("unexpected course enrollments: %s", raw)
			}
			row := records.Items[0]
			if row.ID != enrollment || row.Name != tenantLogin.User.DisplayName ||
				row.DepartmentName != "" ||
				row.Title != currentCourse.Title ||
				row.EnrolledAt.IsZero() ||
				row.Avatar != "" ||
				bytes.Contains(raw, []byte("tenant-admin")) {
				t.Fatalf("unexpected enrollment details: %s", raw)
			}
			var picture bytes.Buffer
			if err := png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
				t.Fatal(err)
			}
			scoped := services.UserService.WithContext(tenant.WithOrganization(ctx, org.ID))
			recordAvatarPath, err = scoped.UpdateAvatar(tenantLogin.User, picture.Bytes())
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest("GET", recordAvatarPath, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, req)
			if _, err := png.Decode(response.Body); response.Code != 200 ||
				response.Header().Get("Content-Type") != "image/png" ||
				err != nil {
				t.Fatalf("reading enrollment avatar: HTTP %d, %v", response.Code, err)
			}
			raw = call("GET", recordsPath, token, "", 200, httpx.CodeOK)
			if err := json.Unmarshal(raw, &records); err != nil || len(records.Items) != 1 ||
				records.Items[0].Avatar != recordAvatarPath {
				t.Fatalf("missing enrollment avatar: %s", raw)
			}
			for _, filter := range []string{"department=missing", "title=missing", "until=2000-01-01T00:00:00Z", "page=2"} {
				raw = call("GET", recordsPath+"?"+filter, token, "", 200, httpx.CodeOK)
				if err := json.Unmarshal(raw, &records); err != nil || len(records.Items) != 0 {
					t.Fatalf("unexpected filtered enrollment page: %s", raw)
				}
			}
		})
		learningPath := fmt.Sprintf("/api/v1/org/courses/learning/%d", enrollment)
		for _, action := range []string{"visit", "complete"} {
			path := fmt.Sprintf(
				"%s/chapters/%d/%s",
				learningPath,
				currentCourse.Lessons[0].ID,
				action,
			)
			call("PUT", path, token, "", 404, httpx.CodeNotFound)
		}
		publishedDetail := call("GET", learningPath, token, "", 200, httpx.CodeOK)

		assignment := fmt.Sprintf(
			`{"categoryId":%d,"baseUpdatedAt":%q}`,
			first.ID,
			currentDraft().UpdatedAt.Format(time.RFC3339Nano),
		)
		call("PUT", coursePath+"/category", token, assignment, 200, httpx.CodeOK)
		call("PUT", coursePath+"/category", token, assignment, 409, httpx.CodeConflict)
		if current := call("GET", learningPath, token, "", 200, httpx.CodeOK); !bytes.Equal(
			publishedDetail,
			current,
		) {
			t.Fatalf("changing category altered the published course detail: %s", current)
		}
		call("DELETE", firstPath, token, "", 409, httpx.CodeConflict)
		call("POST", coursesPath, token, fmt.Sprintf(
			`{"title":"分类草稿","summary":"按分类浏览课程","categoryId":%d}`, first.ID,
		), 201, httpx.CodeOK)
		filter := fmt.Sprintf("?categoryId=%d&status=listed", first.ID)
		var result dto.PageResult[dto.CourseListItem]
		raw := call("GET", coursesPath+filter, token, "", 200, httpx.CodeOK)
		if err := json.Unmarshal(raw, &result); err != nil || result.Total != 1 ||
			len(result.Items) != 1 || result.Items[0].ID != course.ID ||
			result.Items[0].CategoryID == nil || *result.Items[0].CategoryID != first.ID {
			t.Fatalf("unexpected published course after category change: %s", raw)
		}
		editablePath := coursePath + "/editable"
		var editable dto.SavedCourseDraft
		raw = call("GET", editablePath, token, "", 200, httpx.CodeOK)
		if err := json.Unmarshal(raw, &editable); err != nil || editable.CategoryID == nil ||
			*editable.CategoryID != first.ID || editable.Title != currentCourse.Title {
			t.Fatalf("editable course should include its category and published content: %s", raw)
		}
		draftInput := fmt.Sprintf(
			`{"baseUpdatedAt":%q,"title":"分类及内容修改","summary":"新版摘要","categoryId":0}`,
			editable.UpdatedAt.Format(time.RFC3339Nano),
		)
		raw = call("PUT", draftPath, token, draftInput, 200, httpx.CodeOK)
		var edited dto.SavedCourseDraft
		if err := json.Unmarshal(raw, &edited); err != nil || edited.CategoryID != nil ||
			edited.Title != "分类及内容修改" {
			t.Fatalf("draft save should persist both changes: %s", raw)
		}
		raw = call(
			"GET",
			coursesPath+"?status=listed",
			token,
			"",
			200,
			httpx.CodeOK,
		)
		if err := json.Unmarshal(raw, &result); err != nil || len(result.Items) != 1 ||
			result.Items[0].Status != "listed" || !result.Items[0].HasChanges || result.Items[0].Summary != editable.Summary {
			t.Fatalf("pending course should display the published summary: %s", raw)
		}
		if current := call("GET", learningPath, token, "", 200, httpx.CodeOK); !bytes.Equal(
			publishedDetail,
			current,
		) {
			t.Fatalf("draft save altered the published course detail: %s", current)
		}
		discard := func(at time.Time, status, code int) {
			call(
				"DELETE",
				draftPath,
				token,
				fmt.Sprintf(`{"updatedAt":%q}`, at.Format(time.RFC3339Nano)),
				status,
				code,
			)
		}
		discard(editable.UpdatedAt, 409, httpx.CodeConflict)
		discard(edited.UpdatedAt, 200, httpx.CodeOK)
		if reset := currentDraft(); reset.HasChanges || reset.Title != currentCourse.Title {
			t.Fatalf("failed to discard: %+v", reset)
		}
		call("DELETE", firstPath, token, "", 409, httpx.CodeConflict)
		call(
			"DELETE",
			fmt.Sprintf("%s/%d", categoriesPath, second.ID),
			token,
			"",
			200,
			httpx.CodeOK,
		)
		if current := overview(); current.Uncategorized != 1 || current.Categories[0].Count != 1 {
			t.Fatalf("unexpected final overview: %+v", current)
		}
	})

	t.Run("soft delete an unlisted course", func(t *testing.T) {
		token := tenantLogin.AccessToken
		call("DELETE", coursePath, "", "", 401, httpx.CodeUnauthorized)
		call("DELETE", coursePath, root.AccessToken, "", 403, httpx.CodeForbidden)
		call("DELETE", coursesPath+"/invalid", token, "", 400, httpx.CodeInvalidParam)
		call("PUT", coursePath+"/listed", token, `{"listed":true}`, 200, httpx.CodeOK)
		var before dto.CourseCategoryOverview
		categoriesPath := "/api/v1/org/training/course-categories"
		if err := json.Unmarshal(call("GET", categoriesPath, token, "", 200, httpx.CodeOK), &before); err != nil {
			t.Fatal(err)
		}
		call("DELETE", coursePath, token, "", 409, httpx.CodeConflict)
		call("PUT", coursePath+"/listed", token, `{"listed":false}`, 200, httpx.CodeOK)
		call("DELETE", coursePath, token, "", 200, httpx.CodeOK)
		call("DELETE", coursePath, token, "", 404, httpx.CodeNotFound)
		for _, path := range []string{coursePath, coursePath + "/editable"} {
			call("GET", path, token, "", 404, httpx.CodeNotFound)
		}
		call(
			"PUT",
			coursePath+"/listed",
			token,
			`{"listed":true}`,
			400,
			httpx.CodeInvalidParam,
		)
		var overview dto.CourseCategoryOverview
		raw := call("GET", categoriesPath, token, "", 200, httpx.CodeOK)
		if err := json.Unmarshal(raw, &overview); err != nil || overview.Total != before.Total-1 ||
			overview.Uncategorized != before.Uncategorized-1 {
			t.Fatalf("deleted course included in category totals: %s", raw)
		}
		var list dto.PageResult[dto.CourseListItem]
		raw = call("GET", coursesPath+"?status=listed", token, "", 200, httpx.CodeOK)
		if err := json.Unmarshal(raw, &list); err != nil || list.Total != 0 ||
			len(list.Items) != 0 {
			t.Fatalf("deleted course visible in management list: %s", raw)
		}
		var draft dto.SavedCourseDraft
		raw = call(
			"POST",
			coursesPath,
			token,
			`{"title":"草稿","summary":"即将删除的草稿"}`,
			201,
			httpx.CodeOK,
		)
		if err := json.Unmarshal(raw, &draft); err != nil {
			t.Fatal(err)
		}
		call(
			"DELETE",
			fmt.Sprintf("%s/%d", coursesPath, draft.CourseID),
			token,
			"",
			200,
			httpx.CodeOK,
		)
	})

	papersPath := "/api/v1/org/training/papers"
	paperService := services.NewScope(
		tenant.DB(db, tenant.WithOrganization(ctx, org.ID)),
		tenantLogin.User.ID,
	)

	if err := services.QuestionService.Save(paperService, []dto.Question{{
		Kind: qkind.QuestionKindSingleChoice, Stem: questioncontent.FromText("请选择正确选项"), Explanation: questioncontent.FromText("参考材料"),
		AnswerKey: dto.AnswerKey{OptionIDs: []uint64{1}}, Options: []dto.Choice{{Content: questioncontent.FromText("选项甲"), ClientID: 1}, {Content: questioncontent.FromText("选项乙")}},
	}}); err != nil {
		t.Fatal(err)
	}
	questions, err := services.QuestionService.List(paperService, "", 0)
	if err != nil || len(questions) != 1 {
		t.Fatalf("question fixture: %+v, %v", questions, err)
	}
	if err := services.PaperService.Save(paperService, dto.Material{
		NamedItem: dto.NamedItem{Name: "培训试卷"},
		Items:     []dto.MaterialItem{{QuestionID: questions[0].ID, Points: 10}},
	}); err != nil {
		t.Fatal(err)
	}
	papers, err := services.PaperService.List(
		paperService,
		dto.PageQuery{Page: 1, PageSize: 10},
		"", nil,
	)
	if err != nil || len(papers.Items) != 1 {
		t.Fatalf("paper fixture: %+v, %v", papers, err)
	}
	paper := papers.Items[0]
	t.Run("question display and authoring", func(t *testing.T) {
		path := "/api/v1/org/training/questions"
		token := tenantLogin.AccessToken
		list := call("GET", path, token, "", 200, httpx.CodeOK)
		if strings.Contains(string(list), "schemaVersion") {
			t.Fatal("list exposed source document")
		}
		var rows dto.PageResult[struct {
			Stem, Explanation string
			Options           []struct{ Content string }
		}]
		if err := json.Unmarshal(list, &rows); err != nil {
			t.Fatal(err)
		}
		if len(rows.Items) != 1 || !strings.Contains(rows.Items[0].Stem, "<p>请选择正确选项</p>") ||
			!strings.Contains(rows.Items[0].Options[0].Content, "<p>选项甲</p>") {
			t.Fatal("missing rendered question or option")
		}
		sourcePath := fmt.Sprintf("%s/%s/source", path, questions[0].ID)
		call("GET", sourcePath, "", "", 401, httpx.CodeUnauthorized)
		call("GET", path+"/1/source", token, "", 400, httpx.CodeInvalidParam)
		var source dto.Question
		if err := json.Unmarshal(call("GET", sourcePath, token, "", 200, httpx.CodeOK), &source); err != nil ||
			source.Stem.Text() != "请选择正确选项" {
			t.Fatal("invalid editor source", err)
		}
		var preview string
		if err := json.Unmarshal(call("POST", path+"/preview", token, string(source.Stem), 200, httpx.CodeOK), &preview); err != nil ||
			preview != rows.Items[0].Stem {
			t.Fatal("preview differs from saved question", err)
		}
	})
	t.Run("paper categories", func(t *testing.T) {
		categoriesPath := "/api/v1/org/training/paper-categories"
		token := tenantLogin.AccessToken
		call("GET", categoriesPath, "", "", 401, httpx.CodeUnauthorized)
		call("GET", categoriesPath, root.AccessToken, "", 403, httpx.CodeForbidden)
		call("POST", categoriesPath, token, `{"name":"   "}`, 400, httpx.CodeInvalidParam)
		call("POST", categoriesPath, token, `{"name":"  物理 "}`, 201, httpx.CodeOK)
		call("POST", categoriesPath, token, `{"name":"物理"}`, 409, httpx.CodeConflict)
		overview := func() dto.PaperCategoryOverview {
			t.Helper()
			var result dto.PaperCategoryOverview
			if err := json.Unmarshal(call("GET", categoriesPath, token, "", 200, httpx.CodeOK), &result); err != nil {
				t.Fatal(err)
			}
			return result
		}
		initialCategories := overview()
		if initialCategories.Total != 1 || initialCategories.Uncategorized != 1 ||
			len(initialCategories.Categories) != 1 ||
			initialCategories.Categories[0].Name != "物理" {
			t.Fatalf("unexpected categories: %+v", initialCategories)
		}
		categoryID := initialCategories.Categories[0].ID
		categoryPath := fmt.Sprintf("%s/%d", categoriesPath, categoryID)
		movePath := fmt.Sprintf("%s/%d/category", papersPath, paper.ID)
		call("PUT", categoryPath, token, `{"name":"力学"}`, 200, httpx.CodeOK)
		call("PUT", movePath, token, `{}`, 400, httpx.CodeInvalidParam)
		call(
			"PUT",
			movePath,
			token,
			fmt.Sprintf(`{"categoryId":%d}`, categoryID),
			200,
			httpx.CodeOK,
		)
		call(
			"PUT",
			papersPath+"/category",
			token,
			`{"paperIds":[],"categoryId":0}`,
			400,
			httpx.CodeInvalidParam,
		)
		call(
			"PUT",
			papersPath+"/category",
			token,
			fmt.Sprintf(`{"paperIds":[%d],"categoryId":%d}`, paper.ID, categoryID),
			200,
			httpx.CodeOK,
		)
		call(
			"PUT",
			papersPath+"/category",
			token,
			fmt.Sprintf(`{"paperIds":[%d,999999],"categoryId":0}`, paper.ID),
			404,
			httpx.CodeNotFound,
		)
		call("DELETE", categoryPath, token, "", 409, httpx.CodeConflict)
		categorized := overview()
		if categorized.Uncategorized != 0 || categorized.Total != 1 ||
			categorized.Categories[0].Count != 1 {
			t.Fatalf("incorrect category counts: %+v", categorized)
		}
		type paperView struct {
			VersionID  uint64
			CategoryID *uint64
			Items      []struct{ Title string }
		}
		filtered := func(query string) dto.PageResult[paperView] {
			t.Helper()
			var result dto.PageResult[paperView]
			if err := json.Unmarshal(call("GET", papersPath+"?"+query, token, "", 200, httpx.CodeOK), &result); err != nil {
				t.Fatal(err)
			}
			return result
		}
		matched := filtered(fmt.Sprintf("categoryId=%d&keyword=培训", categoryID))
		if matched.Total != 1 || len(matched.Items) != 1 ||
			len(
				matched.Items[0].Items,
			) != 1 || !strings.Contains(matched.Items[0].Items[0].Title, "<p>请选择正确选项</p>") || matched.Items[0].VersionID != paper.VersionID ||
			matched.Items[0].CategoryID == nil ||
			*matched.Items[0].CategoryID != categoryID {
			t.Fatalf("unexpected classified paper: %+v", matched)
		}
		if filtered("categoryId=0").Total != 0 ||
			filtered(fmt.Sprintf("categoryId=%d&keyword=未知", categoryID)).Total != 0 {
			t.Fatal("paper filters ignored")
		}
		call("GET", papersPath+"?categoryId=-1", token, "", 400, httpx.CodeInvalidParam)
		foreign := services.NewScope(
			tenant.DB(db, tenant.WithOrganization(ctx, org.ID+100)),
			tenantLogin.User.ID,
		)
		if err := services.PaperService.SaveCategory(foreign, 0, "力学"); err != nil {
			t.Fatal(err)
		}
		other, err := services.PaperService.Categories(foreign)
		if err != nil || other.Total != 0 || len(other.Categories) != 1 {
			t.Fatalf("foreign overview: %+v %v", other, err)
		}
		if err := services.PaperService.SetCategories(paperService, []uint64{paper.ID}, other.Categories[0].ID); err == nil {
			t.Fatal("accepted foreign category")
		}
		if err := services.PaperService.SetCategories(foreign, []uint64{paper.ID}, 0); err == nil {
			t.Fatal("updated foreign paper")
		}
		call("PUT", movePath, token, `{"categoryId":0}`, 200, httpx.CodeOK)
		call("DELETE", categoryPath, token, "", 200, httpx.CodeOK)
		if restored := overview(); restored.Uncategorized != 1 || len(restored.Categories) != 0 {
			t.Fatalf("unexpected after removal: %+v", restored)
		}
	})
	pdfPath := fmt.Sprintf("%s/%d/pdf", papersPath, paper.ID)
	call("GET", pdfPath, "", "", 401, httpx.CodeUnauthorized)
	call("GET", pdfPath, root.AccessToken, "", 403, httpx.CodeForbidden)
	call("GET", papersPath+"/invalid/pdf", tenantLogin.AccessToken, "", 400, httpx.CodeInvalidParam)
	call("GET", papersPath+"/99999/pdf", tenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
	call("GET", pdfPath+"?versionId=", tenantLogin.AccessToken, "", 400, httpx.CodeInvalidParam)
	call(
		"GET",
		fmt.Sprintf("%s?versionId=%d", pdfPath, paper.VersionID+1),
		tenantLogin.AccessToken,
		"",
		409,
		httpx.CodeConflict,
	)
	call(
		"GET",
		pdfPath+"?includeAnswers=invalid",
		tenantLogin.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	for _, tc := range []struct{ query, filename string }{
		{"", "培训试卷.pdf"},
		{"&includeAnswers=false", "培训试卷.pdf"},
		{"&includeAnswers=true", "培训试卷（含答案）.pdf"},
	} {
		pdfRequest := httptest.NewRequest(
			"GET",
			fmt.Sprintf("%s?versionId=%d%s", pdfPath, paper.VersionID, tc.query),
			nil,
		)
		pdfRequest.Header.Set("Authorization", "Bearer "+tenantLogin.AccessToken)
		pdfResponse := httptest.NewRecorder()
		router.ServeHTTP(pdfResponse, pdfRequest)
		disposition, dispositionParams, err := mime.ParseMediaType(
			pdfResponse.Header().Get("Content-Disposition"),
		)
		if pdfResponse.Code != 200 ||
			pdfResponse.Header().Get("Content-Type") != "application/pdf" ||
			!bytes.HasPrefix(pdfResponse.Body.Bytes(), []byte("%PDF-")) ||
			err != nil ||
			disposition != "attachment" ||
			dispositionParams["filename"] != tc.filename {
			t.Fatalf(
				"paper PDF: status=%d headers=%v bytes=%d",
				pdfResponse.Code,
				pdfResponse.Header(),
				pdfResponse.Body.Len(),
			)
		}
	}

	call("POST", "/api/v1/auth/login", "", `{}`, 404, httpx.CodeNotFound)
	call("GET", "/api/v1/management/users", tenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
	call("GET", "/api/v1/learning/folders", tenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
	call("GET", "/api/v1/admin/auth/me", root.AccessToken, "", 200, 0)
	call(
		"GET",
		"/api/v1/admin/organizations?page=0",
		root.AccessToken,
		"",
		400,
		httpx.CodeInvalidParam,
	)
	call("GET", "/api/v1/admin/organizations/99999", root.AccessToken, "", 404, httpx.CodeNotFound)
	call("GET", "/api/v1/admin/organizations", root.AccessToken, "", 200, 0)

	for _, value := range []string{root.User.ID, tenantLogin.User.ID} {
		id, err := uuid.Parse(value)
		if err != nil || id.Version() != 7 {
			t.Fatalf("expected UUID v7 user ID: %q", value)
		}
	}
	call("GET", "/api/v1/admin/users", "", "", 401, httpx.CodeUnauthorized)
	call("GET", "/api/v1/admin/users", tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	call("GET", "/api/v1/admin/users?status=3", root.AccessToken, "", 200, httpx.CodeOK)
	for _, query := range []string{"page=0", "pageSize=101", "organizationId=0", "userType=owner", "status=4", "userId=0", "userId=-1", "userId=abc", "userId=1.5", "userId=18446744073709551616"} {
		call("GET", "/api/v1/admin/users?"+query, root.AccessToken, "", 400, httpx.CodeInvalidParam)
	}
	call(
		"GET",
		"/api/v1/admin/users?organizationId=99999",
		root.AccessToken,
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
		{fmt.Sprintf("userId=%s", root.User.ID), 1, 1},
		{fmt.Sprintf("userId=%s&userType=user", root.User.ID), 0, 0},
		{fmt.Sprintf("userId=%s&organizationId=%d", root.User.ID, org.ID), 0, 0},
		{fmt.Sprintf("userId=%s&keyword=Operator", tenantLogin.User.ID), 1, 1},
		{"userId=019a3f25-8100-7000-8000-000000000001", 0, 0},
		{"userType=user&status=1", 1, 1},
		{"status=2", 0, 0},
		{"keyword=Operator", 1, 1},
		{"keyword=operator%40example.test", 1, 1},
		{"keyword=13800138000", 1, 1},
		{fmt.Sprintf("organizationId=%d", org.ID), 1, 1},
		{fmt.Sprintf("organizationId=%d&userType=admin&keyword=platform", org.ID), 0, 0},
	} {
		raw := call("GET", "/api/v1/admin/users?"+tc.query, root.AccessToken, "", 200, 0)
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
			if user.UserType == enums.UserTypeUser && user.OrganizationName != org.Name {
				t.Fatalf("missing organization label: %+v", user)
			}
			if user.UserType == enums.UserTypeAdmin && user.OrganizationID != nil {
				t.Fatal("platform admin acquired tenant")
			}
		}
	}
	orgPath := fmt.Sprintf("/api/v1/admin/organizations/%d", org.ID)
	call("PATCH", orgPath, root.AccessToken, `{"name":"Renamed"}`, 200, 0)
	call("GET", orgPath+"/users", root.AccessToken, "", 200, 0)
	call("PATCH", orgPath+"/status", root.AccessToken, `{}`, 400, httpx.CodeInvalidParam)
	call("PATCH", orgPath+"/status", root.AccessToken, `{"enabled":false}`, 200, 0)
	call("GET", "/api/v1/org/auth/me", tenantLogin.AccessToken, "", 401, httpx.CodeUnauthorized)
	call("PATCH", orgPath+"/status", root.AccessToken, `{"enabled":true}`, 200, 0)
	// Re-enabling a tenant never restores revoked sessions.
	call("GET", "/api/v1/org/auth/me", tenantLogin.AccessToken, "", 401, httpx.CodeUnauthorized)
	tenantLogin, err = services.AuthService.Login(ctx,
		"tenant-admin",
		"Tenant-123!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	call(
		"POST",
		orgPath+"/users/1/reset-password",
		root.AccessToken,
		`{"password":"Updated-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	call(
		"POST",
		orgPath+"/users/019a3f25-8100-7000-8000-000000000001/reset-password",
		root.AccessToken,
		`{"password":"Updated-123!"}`,
		404,
		httpx.CodeNotFound,
	)
	call(
		"POST",
		fmt.Sprintf("%s/users/%s/reset-password", orgPath, root.User.ID),
		root.AccessToken,
		`{"password":"Updated-123!"}`,
		404,
		httpx.CodeNotFound,
	)
	call(
		"POST",
		fmt.Sprintf("%s/users/%s/reset-password", orgPath, tenantLogin.User.ID),
		root.AccessToken,
		`{"password":"Updated-123!"}`,
		200,
		0,
	)
	call("GET", "/api/v1/org/auth/me", tenantLogin.AccessToken, "", 401, httpx.CodeUnauthorized)
	createdData := call(
		"POST",
		"/api/v1/admin/organizations",
		root.AccessToken,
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
		{org.ID, "tenant-a", "existing-app"},
		{createdOrg.ID, createdOrg.Code, "new-app"},
	} {
		const provider = "feishu"
		credentials := fmt.Sprintf(
			`{"tenantKey":"test","appId":%q,"appSecret":"test-secret"}`,
			tenant.appID,
		)
		if err := services.AuthService.SaveExternalLoginProvider(ctx, tenant.id, provider, credentials, true); err != nil {
			t.Fatal(err)
		}
		optionsData := call(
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
			ctx,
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
	otherTenantLogin, err := services.AuthService.Login(ctx,
		"admin-b",
		"Tenant-123!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil {
		t.Fatal(err)
	}
	if !otherTenantLogin.User.MustChangePassword {
		t.Fatal("missing password challenge")
	}
	call("GET", recordsPath, otherTenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	call(
		"PUT",
		"/api/v1/org/auth/password",
		otherTenantLogin.AccessToken,
		`{"currentPassword":"Tenant-123!","newPassword":"Tenant-123!"}`,
		400,
		httpx.CodeInvalidParam,
	)
	call(
		"PUT",
		"/api/v1/org/auth/password",
		otherTenantLogin.AccessToken,
		`{"currentPassword":"Tenant-123!","newPassword":"Updated-456!"}`,
		200,
		0,
	)
	call(
		"GET",
		"/api/v1/org/auth/me",
		otherTenantLogin.AccessToken,
		"",
		401,
		httpx.CodeUnauthorized,
	)
	otherTenantLogin, err = services.AuthService.Login(ctx,
		"admin-b",
		"Updated-456!",
		dto.RequestMeta{}, enums.UserTypeUser)
	if err != nil || otherTenantLogin.User.MustChangePassword {
		t.Fatal("password challenge not cleared", err)
	}
	call("GET", "/api/v1/admin/overview", root.AccessToken, "", 200, 0)
	var photo bytes.Buffer
	if err := png.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	var avatarURL string
	if err := json.Unmarshal(call("PUT", "/api/v1/admin/auth/avatar", root.AccessToken, photo.String(), 200, 0), &avatarURL); err != nil {
		t.Fatal(err)
	}
	photoReq := httptest.NewRequest("GET", strings.Replace(avatarURL, "/org/", "/admin/", 1), nil)
	photoReq.Header.Set("Authorization", "Bearer "+root.AccessToken)
	pic := httptest.NewRecorder()
	router.ServeHTTP(pic, photoReq)
	if pic.Code != 200 || pic.Header().Get("Content-Type") != "image/png" {
		t.Fatal("platform avatar unavailable", pic.Code)
	}
	call("GET", "/api/v1/admin/logs", root.AccessToken, "", 200, 0)
	call(
		"GET",
		"/api/v1/admin/overview",
		otherTenantLogin.AccessToken,
		"",
		403,
		httpx.CodeForbidden,
	)
	const renamedRootUsername = "new-root"
	const renamedRootEmail = "new-root@example.test"
	t.Run("platform administrator lifecycle", func(t *testing.T) {
		const path = "/api/v1/admin/administrators"
		const body = `{"username":"second","email":"second@example.test","displayName":"Second","password":"Second123"}`
		token := root.AccessToken
		call("POST", path, "", body, 401, httpx.CodeUnauthorized)
		call("POST", path, otherTenantLogin.AccessToken, body, 403, httpx.CodeForbidden)
		call(
			"PATCH",
			path+"/"+root.User.ID+"/status",
			token,
			`{"status":2}`,
			400,
			httpx.CodeInvalidParam,
		)
		call(
			"POST",
			path+"/"+root.User.ID+"/reset-password",
			token,
			body,
			400,
			httpx.CodeInvalidParam,
		)
		call("PUT", path+"/"+otherTenantLogin.User.ID, token, body, 404, httpx.CodeNotFound)
		var created struct{ ID string }
		if err := json.Unmarshal(call("POST", path, token, body, 201, 0), &created); err != nil {
			t.Fatal(err)
		}
		call("POST", path, token, body, 400, httpx.CodeInvalidParam)
		target := path + "/" + created.ID
		call(
			"PUT",
			target,
			token,
			`{"displayName":"New","email":"invalid"}`,
			400,
			httpx.CodeInvalidParam,
		)
		call(
			"PUT",
			target,
			token,
			`{"username":"tenant-admin","displayName":"New","email":"new@example.test"}`,
			400,
			httpx.CodeInvalidParam,
		)
		call(
			"PUT",
			target,
			token,
			`{"username":"renamed-admin","displayName":"New","email":"new@example.test"}`,
			200,
			0,
		)
		call(
			"PUT",
			target,
			token,
			`{"username":"renamed-admin","displayName":"New","email":"new@example.test"}`,
			200,
			0,
		)
		call(
			"PUT",
			path+"/"+root.User.ID,
			token,
			fmt.Sprintf(
				`{"username":%q,"displayName":"Root","email":%q}`,
				renamedRootUsername,
				renamedRootEmail,
			),
			200,
			0,
		)
		if err := services.PlatformService.EnsurePlatformAdmin(ctx); err != nil {
			t.Fatal(err)
		}
		if free, err := services.UserService.UsernameAvailable("", initial.Username); err != nil ||
			!free {
			t.Fatal("old administrator was recreated", err)
		}
		login := func(password string) string {
			t.Helper()
			result, err := services.AuthService.LoginByEmail(
				ctx,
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
		call("POST", target+"/reset-password", token, `{"password":"Updated123"}`, 200, 0)
		call("GET", "/api/v1/admin/auth/me", old, "", 401, httpx.CodeUnauthorized)
		latest := login("Updated123")
		call("PATCH", target+"/status", token, `{"status":2}`, 200, 0)
		if _, err := services.AuthService.LoginByEmail(ctx, "new@example.test", "Updated123", dto.RequestMeta{}, enums.UserTypeAdmin); err == nil {
			t.Fatal("disabled administrator logged in")
		}
		call("PATCH", target+"/status", token, `{"status":1}`, 200, 0)
		call("GET", "/api/v1/admin/auth/me", latest, "", 401, httpx.CodeUnauthorized)
		login("Updated123")
	})
	memberPath := fmt.Sprintf(
		"/api/v1/admin/organizations/%d/users/%s",
		*otherTenantLogin.User.OrganizationID,
		otherTenantLogin.User.ID,
	)
	t.Run("edit organization user from platform", func(t *testing.T) {
		const edit = `{"username":"new-member","displayName":"王华","email":"hua@example.test","phone":"13800138001"}`
		token := root.AccessToken
		call("PUT", memberPath, "", edit, 401, httpx.CodeUnauthorized)
		call("PUT", memberPath, otherTenantLogin.AccessToken, edit, 403, httpx.CodeForbidden)
		call(
			"PUT",
			orgPath+"/users/"+otherTenantLogin.User.ID,
			token,
			edit,
			404,
			httpx.CodeNotFound,
		)
		call("PUT", memberPath, token, edit, 200, 0)
		for _, invalid := range []string{
			`{"username":"renamed-admin","displayName":"冲突"}`,
			`{"username":"another","displayName":"冲突","email":"new@example.test"}`,
			`{"username":"another","displayName":"无效","email":"bad"}`,
			`{"username":"another","displayName":" "}`,
		} {
			call("PUT", memberPath, token, invalid, 400, httpx.CodeInvalidParam)
		}
		var got dto.UserResponse
		if err := json.Unmarshal(call("GET", memberPath, token, "", 200, 0), &got); err != nil {
			t.Fatal(err)
		}
		if got.Username != "new-member" || got.DisplayName != "王华" || got.Phone != "13800138001" ||
			got.Email == nil ||
			*got.Email != "hua@example.test" ||
			!got.IsOrgAdmin {
			t.Fatal("user profile or permissions changed unexpectedly")
		}
		call(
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
	call(
		"PATCH",
		memberPath+"/status",
		root.AccessToken,
		`{"status":2}`,
		400,
		httpx.CodeInvalidParam,
	)
	call(
		"GET",
		orgPath+"/users/"+otherTenantLogin.User.ID,
		root.AccessToken,
		"",
		404,
		httpx.CodeNotFound,
	)
	var otherRecords dto.PageResult[dto.CourseEnrollmentRecord]
	rawRecords := call("GET", recordsPath, otherTenantLogin.AccessToken, "", 200, httpx.CodeOK)
	if err := json.Unmarshal(rawRecords, &otherRecords); err != nil || otherRecords.Total != 0 ||
		len(otherRecords.Items) != 0 {
		t.Fatalf("unexpected records for another tenant: %s", rawRecords)
	}
	call("GET", recordAvatarPath, otherTenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
	call("GET", pdfPath, otherTenantLogin.AccessToken, "", 404, httpx.CodeNotFound)
	call("GET", coursePath, otherTenantLogin.AccessToken, "", 404, httpx.CodeNotFound)

	rawUsers := call(
		"GET",
		fmt.Sprintf("/api/v1/admin/users?organizationId=%d&keyword=admin-b", org.ID),
		root.AccessToken,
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
	q := repositories.Use(db)
	for i, invalid := range []model.User{
		{Username: "invalid-no-tenant", UserType: enums.UserTypeUser},
		{Username: "invalid-type", UserType: enums.UserType("unknown")},
	} {
		if err := q.User.Create(&invalid); err == nil {
			t.Fatalf("identity constraint accepted case %d", i)
		}
	}

	created, err := q.User.Where(q.User.Username.Eq("admin-b")).First()
	if err != nil || created.UserType != enums.UserTypeUser {
		t.Fatalf("user type escalation: %+v %v", created, err)
	}
	call("POST", "/api/v1/admin/auth/logout", root.AccessToken, "", 200, 0)
	call("GET", "/api/v1/admin/auth/me", root.AccessToken, "", 401, httpx.CodeUnauthorized)
	for _, account := range []string{renamedRootUsername, renamedRootEmail} {
		for range 4 {
			if err := q.LoginCredentialLog.Create(&model.LoginCredentialLog{
				Account: account,
				UserID:  &root.User.ID,
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, account := range []string{renamedRootUsername, renamedRootEmail} {
		body := fmt.Sprintf(`{"account":%q,"password":%q}`, account, initial.Password)
		call("POST", adminLoginPath, "", body, 429, httpx.CodeTooManyRequests)
	}
}

func TestPlatformAdminWithTenantUsesEntryPermissions(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(model.Models...); err != nil {
		t.Fatal(err)
	}
	sqls.SetDB(db)
	t.Cleanup(func() { sqls.SetDB(nil) })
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
	router := NewRouter()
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
		Username:     "dual-colleague",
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
			colleague.Username,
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
		colleague.Username,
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
