package integration

import (
	"bytes"
	"encoding/base64"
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
	"learnify/server/internal/services"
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

func TestServiceActivationMail(t *testing.T) {
	f := newPlatformFixture(t)
	cfg := config.Current()
	cfg.SMTP = config.SMTPConfig{
		Host:     "smtp.example.test",
		Port:     465,
		Username: "sender",
		Password: "test",
		From:     "sender@example.test",
	}
	cfg.CloudRegistration = true
	cfg.PublicWebURL = "https://app.example.test"
	config.SetCurrent(&cfg)
	if err := entitlement.SeedDefaults(f.db); err != nil {
		t.Fatal(err)
	}
	plan := func(code string) entitlement.Service {
		var row model.Plan
		if err := f.db.Where("code = ?", code).Take(&row).Error; err != nil {
			t.Fatal(err)
		}
		p, err := entitlement.FromPlan(f.db, row.ID, entitlement.Today())
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	if err := f.db.Model(&model.OrganizationEntitlement{}).Where("organization_id = ?", f.org.ID).Update("policy", entitlement.JSON(plan("free"))).Error; err != nil {
		t.Fatal(err)
	}
	path := fmt.Sprintf("/api/v1/admin/organizations/%d/billing", f.org.ID)
	token := f.root.AccessToken
	for i, trial := range []bool{false, true} {
		row := model.ServiceRequest{
			OrganizationID: f.org.ID,
			Trial:          trial,
			Contact:        "陈老师",
			Email:          "contact@example.test",
		}
		if err := f.db.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
		body := fmt.Sprintf(`{"id":%d,"accepted":true}`, row.ID)
		f.call(t, "POST", path+"/resolve", token, body, 200, 0)
		f.call(t, "POST", path+"/resolve", token, body, 409, httpx.CodeConflict)
		var count int64
		if err := f.db.Model(&model.MailRecord{}).Count(&count).Error; err != nil ||
			count != int64(i) {
			t.Fatal(count, err)
		}
	}
	pro := plan("pro-100")
	update := func(v int64, p entitlement.Service) {
		t.Helper()
		body, err := json.Marshal(
			dto.UpdateBillingRequest{Version: v, Service: p, Reason: "开通专业版"},
		)
		if err != nil {
			t.Fatal(err)
		}
		f.call(t, "POST", path, token, string(body), 200, 0)
		f.call(t, "POST", path, token, string(body), 400, httpx.CodeInvalidParam)
	}
	update(2, pro)
	update(3, pro)
	var records []model.MailRecord
	if err := f.db.Order("id").Find(&records).Error; err != nil || len(records) != 2 {
		t.Fatal(records, err)
	}
	for i, want := range []struct {
		kind   enums.MailType
		email  string
		fields []string
	}{
		{enums.MailTypeTrialApproved, "contact@example.test", []string{"陈老师", "14 天", "10 人", "1 GB", "共 100 积分", "自动转为免费版"}},
		{enums.MailTypeProActivated, "operator@example.test", []string{"专业版 100 人", "50 GB", "每月 1,000 积分", "SCORM 课件"}},
	} {
		r := records[i]
		if r.Type != want.kind || r.Recipient != want.email || r.Status != enums.MailStatusPending {
			t.Fatal(r)
		}
		for _, part := range append(want.fields, "进入组织管理端", f.org.Name) {
			if !bytes.Contains([]byte(r.Content), []byte(part)) {
				t.Fatal(part, r.Content)
			}
		}
	}

	update(4, plan("free"))
	future := pro.Policy.Service(
		pro.PlanID,
		entitlement.Date(entitlement.Today()).AddDate(0, 0, 7).Format(time.DateOnly),
	)
	update(5, future)
	var scheduled model.MailRecord
	if err := f.db.Last(&scheduled).Error; err != nil ||
		scheduled.Status != enums.MailStatusPending ||
		!scheduled.NextAttemptAt.Equal(entitlement.Date(future.Start)) {
		t.Fatal(scheduled, err)
	}
	update(6, plan("free"))
	if err := f.db.First(&scheduled, scheduled.ID).Error; err != nil ||
		scheduled.Status != enums.MailStatusCancelled {
		t.Fatal(scheduled, err)
	}
	cfg.MailEncryptionKey = base64.StdEncoding.EncodeToString(make([]byte, 32))
	config.SetCurrent(&cfg)
	org, activationID, err := services.OrganizationService.Provision(
		t.Context(),
		dto.PlatformOrganizationRequest{
			Name: "新组织", PlanID: pro.PlanID, ActivationMode: "email",
			Admin: dto.CreateUserRequest{Username: "new-admin", Email: "new@example.test"},
		},
		f.root.User,
	)
	if err != nil {
		t.Fatal(err)
	}
	var created []model.MailRecord
	if err = f.db.Where("organization_id = ?", org.ID).Order("id").Find(&created).Error; err != nil ||
		len(created) != 2 ||
		created[0].ID != activationID ||
		created[0].Type != enums.MailTypeActivation ||
		created[1].Type != enums.MailTypeProActivated ||
		created[1].Recipient != "new@example.test" {
		t.Fatal(created, err)
	}
}
