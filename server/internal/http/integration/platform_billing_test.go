package integration

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"

	"github.com/google/uuid"
)

func (f *platformFixture) planVersion(t *testing.T) {
	const path = "/api/v1/admin/plans"
	token := f.root.AccessToken
	list := func() dto.Plan {
		t.Helper()
		var plans dto.PageResult[dto.Plan]
		if err := json.Unmarshal(f.call(t, "GET", path, token, "", 200, 0), &plans); err != nil ||
			plans.Total != 1 || len(plans.Items) != 1 {
			t.Fatal(plans, err)
		}
		return plans.Items[0]
	}
	f.call(
		t,
		"POST",
		path,
		token,
		`{"code":"demo","edition":"custom","name":"Basic","mode":"once","members":5}`,
		200,
		0,
	)
	var options dto.PageResult[dto.Plan]
	if err := json.Unmarshal(f.call(t, "GET", path+"?options=true", token, "", 200, 0), &options); err != nil ||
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
	f.call(t, "POST", path, token, string(body), 200, 0)
	f.call(t, "POST", path, token, string(body), 400, httpx.CodeInvalidParam)
	if updated := list(); updated.Version != 2 || updated.Name != plan.Name {
		t.Fatal(updated)
	}
}

func (f *platformFixture) billing(t *testing.T) {
	path := fmt.Sprintf("/api/v1/admin/organizations/%d/billing", f.org.ID)
	token := f.root.AccessToken
	var initial dto.BillingSummary
	if err := json.Unmarshal(f.call(t, "GET", path, token, "", 200, 0), &initial); err != nil ||
		initial.Logs == nil || len(initial.Logs) != 0 || initial.Usage == nil {
		t.Fatal(initial, err)
	}
	body := fmt.Sprintf(
		`{"version":%d,"gift":21,"reason":"线下增购 · 内部备注","request":%q}`,
		initial.Version,
		uuid.NewString(),
	)
	f.call(t, "POST", path, token, body, 200, 0)
	f.call(t, "POST", path, token, body, 400, httpx.CodeInvalidParam)
	usage := model.TokenUsage{
		OrganizationID: f.org.ID,
		TaskID:         33,
		Reservation:    uuid.NewString(),
		Allocation:     "[]",
	}
	if err := f.db.Create(&usage).Error; err != nil {
		t.Fatal(err)
	}
	var full dto.BillingSummary
	if err := json.Unmarshal(f.call(t, "GET", path, token, "", 200, 0), &full); err != nil ||
		len(full.Logs) != 1 || full.Logs[0].Actor != f.root.User.Username ||
		full.Version != initial.Version+1 || full.Available != initial.Available+21 {
		t.Fatal(full, err)
	}
	// 流水按组织隔离，组织端不暴露后台备注和其他组织的数据。
	if err := f.db.Create(&model.CreditEntry{OrganizationID: f.org.ID + 100, Delta: 123, Reason: "other"}).Error; err != nil {
		t.Fatal(err)
	}
	var entries dto.PageResult[dto.CreditEntry]
	if err := json.Unmarshal(f.call(t, "GET", "/api/v1/org/billing/credits?page=1&pageSize=10", f.tenantLogin.AccessToken, "", 200, 0), &entries); err != nil ||
		entries.Total != 1 ||
		len(entries.Items) != 1 ||
		entries.Items[0].Delta != 21 ||
		entries.Items[0].Actor != "" ||
		entries.Items[0].Type != enums.CreditEntryTypeGift ||
		entries.Items[0].Reason != "" {
		t.Fatal(entries, err)
	}
	f.call(
		t,
		"POST",
		"/api/v1/admin/model-rates",
		token,
		`{"model":"demo","inputRate":0,"outputRate":400}`,
		400,
		httpx.CodeInvalidParam,
	)
	f.call(
		t,
		"POST",
		"/api/v1/admin/model-rates",
		token,
		`{"model":"demo","inputRate":100,"outputRate":300,"create":true}`,
		200,
		0,
	)
	f.call(
		t,
		"POST",
		"/api/v1/admin/model-rates",
		token,
		`{"model":"demo","inputRate":100,"outputRate":400}`,
		200,
		0,
	)
	const ratePath = "/api/v1/admin/model-rates"
	var page dto.PageResult[dto.ModelRate]
	if err := json.Unmarshal(f.call(t, "GET", ratePath, token, "", 200, 0), &page); err != nil ||
		page.Total != 1 || len(page.Items) != 1 || page.Items[0].OutputRate != 400 {
		t.Fatal(page, err)
	}
	f.call(
		t,
		"POST",
		ratePath,
		token,
		`{"model":"demo","inputRate":1,"outputRate":2,"create":true}`,
		409,
		httpx.CodeConflict,
	)
	f.call(
		t,
		"POST",
		ratePath,
		token,
		`{"model":"other","inputRate":3,"outputRate":4,"create":true}`,
		200,
		0,
	)
	f.call(t, "GET", ratePath+"?page=0", token, "", 400, httpx.CodeInvalidParam)
	if err := json.Unmarshal(f.call(t, "GET", ratePath+"?page=1&pageSize=1&keyword=dem", token, "", 200, 0), &page); err != nil ||
		page.Total != 1 ||
		len(page.Items) != 1 ||
		page.Items[0].OutputRate != 400 {
		t.Fatal(page, err)
	}
	if err := json.Unmarshal(f.call(t, "GET", ratePath+"?page=2&pageSize=1", token, "", 200, 0), &page); err != nil ||
		page.Total != 2 ||
		len(page.Items) != 1 ||
		page.Items[0].Model != "other" {
		t.Fatal(page, err)
	}
	var mine struct {
		Logs  json.RawMessage              `json:"logs"`
		Usage []map[string]json.RawMessage `json:"usage"`
	}
	data := f.call(t, "GET", "/api/v1/org/billing", f.tenantLogin.AccessToken, "", 200, 0)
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
	data = f.call(
		t,
		"GET",
		fmt.Sprintf("/api/v1/admin/logs?organizationId=%d&pageSize=1", f.org.ID),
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
		last.OperatorID != f.root.User.ID || last.ClientIP == "" {
		t.Fatal(last)
	}
}

func (f *platformFixture) pendingUsage(t *testing.T) {
	path := fmt.Sprintf("/api/v1/admin/organizations/%d/reconcile", f.org.ID)
	token := f.root.AccessToken
	f.call(t, "GET", path, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", path, f.tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	f.call(t, "GET", path+"?page=0", token, "", 400, httpx.CodeInvalidParam)
	old := time.Now().Add(-2 * time.Hour)
	rows := []model.TokenUsage{
		{
			OrganizationID: f.org.ID,
			Reservation:    uuid.NewString(),
			Allocation:     "[]",
			CreatedAt:      old,
			Model:          "old",
		},
		{
			OrganizationID: f.org.ID + 100,
			Reservation:    uuid.NewString(),
			Allocation:     "[]",
			CreatedAt:      old,
		},
	}
	for range 50 {
		rows = append(
			rows,
			model.TokenUsage{
				OrganizationID: f.org.ID,
				Reservation:    uuid.NewString(),
				Allocation:     "[]",
				Settled:        true,
			},
		)
	}
	if err := f.db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	var summary dto.BillingSummary
	data := f.call(
		t,
		"GET",
		fmt.Sprintf("/api/v1/admin/organizations/%d/billing", f.org.ID),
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
	data = f.call(t, "GET", path+"?pageSize=1", token, "", 200, 0)
	if err := json.Unmarshal(data, &page); err != nil || len(page.Items) != 1 ||
		page.Items[0].ID != rows[0].ID ||
		page.Items[0].Model != "old" || page.Items[0].WaitSeconds != 0 {
		t.Fatal(err, string(data))
	}
	confirm := func(id uint64, status, code int) {
		t.Helper()
		f.call(t, "POST", path, token, fmt.Sprintf(`{"id":%d,"reason":"核对未消耗"}`, id), status, code)
	}
	confirm(rows[1].ID, 404, httpx.CodeNotFound)
	confirm(rows[0].ID, 200, 0)
	confirm(rows[0].ID, 409, httpx.CodeConflict)
	data = f.call(t, "GET", path, token, "", 200, 0)
	if err := json.Unmarshal(data, &page); err != nil {
		t.Fatal(err)
	}
	for _, row := range page.Items {
		if row.ID == rows[0].ID || row.ID == rows[1].ID || row.WaitSeconds <= 0 {
			t.Fatal(string(data))
		}
	}
}
