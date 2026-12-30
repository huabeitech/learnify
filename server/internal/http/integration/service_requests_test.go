package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
)

func TestPlatformServiceRequests(t *testing.T) {
	f := newPlatformFixture(t)
	const path = "/api/v1/admin/service-requests"
	token := f.root.AccessToken
	f.call(t, "GET", path, "", "", 401, httpx.CodeUnauthorized)
	f.call(t, "GET", path, f.tenantLogin.AccessToken, "", 403, httpx.CodeForbidden)
	for _, bad := range []string{"status=bad", "kind=bad", "start=no", "start=2026-03-02&end=2026-03-01"} {
		f.call(t, "GET", path+"?"+bad, token, "", 400, httpx.CodeInvalidParam)
	}
	now := time.Date(2026, 3, 1, 16, 0, 0, 0, time.UTC)
	for i := 0; i < 13; i++ {
		row := model.ServiceRequest{
			OrganizationID: f.org.ID,
			Trial:          i != 12,
			Contact:        "张三",
			Email:          "applicant@example.test",
			CreatedAt:      now,
		}
		if i > 0 {
			row.ResolvedAt = &now
			row.Accepted = i != 1
			row.Operator = "operator"
		}
		if err := f.db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	const orgs = "/api/v1/admin/organizations"
	f.call(t, "GET", orgs+"?status=pending", token, "", 400, httpx.CodeInvalidParam)
	for _, url := range []string{orgs, fmt.Sprintf("%s/%d", orgs, f.org.ID), fmt.Sprintf("%s/%d/billing", orgs, f.org.ID)} {
		data := f.call(t, "GET", url, token, "", 200, 0)
		if bytes.Contains(data, []byte(`"pendingRequests":`)) ||
			bytes.Contains(data, []byte(`"requests":`)) {
			t.Fatalf("unexpected service requests in %s", url)
		}
	}
	for query, want := range map[string]int{
		"status=pending&keyword=tenant-a":                    1,
		"status=approved&kind=trial":                         10,
		"status=returned":                                    1,
		"status=followed&kind=purchase":                      1,
		"end=2026-03-01":                                     0,
		"keyword=missing":                                    0,
		"start=2026-03-02&end=2026-03-02&page=2&pageSize=10": 13,
	} {
		var got dto.PageResult[dto.PlatformServiceRequest]
		data := f.call(t, "GET", path+"?"+query, token, "", 200, 0)
		if err := json.Unmarshal(data, &got); err != nil || got.Total != int64(want) ||
			got.Items == nil ||
			want > 0 && (len(got.Items) == 0 || got.Items[0].OrganizationName != f.org.Name) ||
			want == 13 && len(got.Items) != 3 {
			t.Fatalf("%s %s", query, data)
		}
	}

	resolve := fmt.Sprintf("/api/v1/admin/organizations/%d/billing/resolve", f.org.ID)
	body := `{"id":1,"accepted":false,"feedback":"请补充信息"}`
	f.call(t, "POST", resolve, token, body, 400, httpx.CodeInvalidParam)
	cfg := config.Current()
	cfg.SMTP = config.SMTPConfig{
		Host:     "smtp.example.test",
		Port:     465,
		Username: "sender",
		Password: "test",
		From:     "sender@example.test",
	}
	cfg.CloudRegistration = true
	config.SetCurrent(&cfg)
	free := entitlement.Policy{
		Name:    "免费版",
		Code:    "free",
		Edition: enums.PlanEditionFree,
		Enabled: true,
	}
	trial := free
	trial.Code, trial.Edition = "trial", enums.PlanEditionTrial
	if err := f.db.Create(&model.Plan{Code: trial.Code, Policy: entitlement.JSON(trial), Version: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := f.db.Model(&model.OrganizationEntitlement{}).Where("organization_id = ?", f.org.ID).
		Update("policy", entitlement.JSON(free.Service(0, entitlement.Today()))).Error; err != nil {
		t.Fatal(err)
	}
	f.call(t, "POST", resolve, token, body, 200, 0)
	f.call(t, "POST", resolve, token, body, 409, httpx.CodeConflict)
	var records []model.MailRecord
	if err := f.db.Find(&records).Error; err != nil || len(records) != 1 {
		t.Fatalf("mail records: count=%d, err=%v", len(records), err)
	}
	record := records[0]
	if record.Recipient != "applicant@example.test" || record.Type != enums.MailTypeTrialRejected ||
		record.Status != enums.MailStatusPending || record.BusinessID != 1 {
		t.Fatalf("unexpected mail record: %+v", record)
	}
	const mails = "/api/v1/admin/mail-records"
	f.call(t, "GET", mails+"?type=trial_rejected", token, "", 200, 0)
	detail := f.call(t, "GET", fmt.Sprintf("%s/%d", mails, record.ID), token, "", 200, 0)
	if !bytes.Contains(detail, []byte("请补充信息")) {
		t.Fatalf("rejection reason missing from mail preview: %s", detail)
	}
	billing := f.call(t, "GET", "/api/v1/org/billing", f.tenantLogin.AccessToken, "", 200, 0)
	if bytes.Contains(billing, []byte("请补充信息")) {
		t.Fatalf("rejection reason exposed in tenant billing: %s", billing)
	}
	f.call(
		t,
		"POST",
		"/api/v1/org/billing/requests",
		f.tenantLogin.AccessToken,
		`{"trial":true,"contact":"张三","phone":"13800138000","email":"applicant@example.test"}`,
		200,
		0,
	)
	var history dto.PageResult[dto.PlatformServiceRequest]
	data := f.call(t, "GET", path+"?status=returned", token, "", 200, 0)
	if err := json.Unmarshal(data, &history); err != nil || len(history.Items) != 2 ||
		history.Items[1].Feedback != "请补充信息" ||
		history.Items[1].Operator != f.root.User.Username {
		t.Fatalf("history: %s", data)
	}
}
