package integration

import (
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
)

func TestOnboardingEntrypoints(t *testing.T) {
	f := newTrainingFixture(t)
	const register = "/api/v1/org/auth/registration"
	const inquiry = "/api/v1/org/billing/requests"
	const resolve = "/api/v1/admin/organizations/1/billing/resolve"
	var opts struct {
		Enabled bool `json:"enabled"`
	}
	f.call("GET", register, "", "", httpx.CodeOK, &opts)
	if opts.Enabled {
		t.Fatal("self-registration must be opt-in")
	}
	for _, url := range []string{register, register + "/code", register + "/verify"} {
		f.call("POST", url, "", `{"email":"owner@example.com"}`, httpx.CodeInvalidParam, nil)
	}
	cfg := config.Current()
	cfg.CloudRegistration = true
	config.SetCurrent(&cfg)
	f.call("GET", register, "", "", httpx.CodeOK, &opts)
	if !opts.Enabled {
		t.Fatal("registration not available")
	}
	f.call(
		"POST",
		register,
		"",
		`{"email":"owner@example.com","ticket":"fake","planId":1}`,
		httpx.CodeInvalidParam,
		nil,
	)
	f.call("POST", register+"/code", "", `{"email":"not-an-email"}`, httpx.CodeInvalidParam, nil)
	f.call(
		"POST",
		register+"/verify",
		"",
		`{"email":"owner@example.com","code":"000000"}`,
		httpx.CodeInvalidParam,
		nil,
	)
	f.call("POST", inquiry, "", "{}", httpx.CodeUnauthorized, nil)
	f.call("POST", inquiry, f.peerToken, "{}", httpx.CodeForbidden, nil)
	f.call("POST", inquiry, f.token, "{}", httpx.CodeInvalidParam, nil)
	testServiceInquiry(t, f, inquiry)
	f.call("POST", resolve, "", "{}", httpx.CodeUnauthorized, nil)
	f.call("POST", resolve, f.token, "{}", httpx.CodeForbidden, nil)
}

func testServiceInquiry(t *testing.T, f trainingFixture, inquiry string) {
	t.Helper()
	free := entitlement.Policy{
		Name: "免费版", Code: "free", Edition: enums.PlanEditionFree, Enabled: true,
		Members: 10, Storage: 1024, Mode: enums.CreditModeOnce,
	}
	trial := free
	trial.Name, trial.Code, trial.Edition = "专业版试用", "trial", enums.PlanEditionTrial
	if err := f.db.Create(&model.Plan{Code: trial.Code, Policy: entitlement.JSON(trial), Version: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := f.db.Model(&model.OrganizationEntitlement{}).Where("organization_id = ?", 1).
		Update("policy", entitlement.JSON(free.Service(0, entitlement.Today()))).Error; err != nil {
		t.Fatal(err)
	}

	f.call(
		"POST",
		inquiry,
		f.token,
		`{"trial":true,"phone":"13800138000","email":"owner@example.com"}`,
		httpx.CodeInvalidParam,
		nil,
	)
	f.call(
		"POST",
		inquiry,
		f.token,
		`{"trial":true,"contact":"测试联系人","email":"owner@example.com"}`,
		httpx.CodeInvalidParam,
		nil,
	)
	f.call(
		"POST",
		inquiry,
		f.token,
		`{"contact":"测试联系人","phone":"13800138000","email":"owner@example.com"}`,
		httpx.CodeInvalidParam,
		nil,
	)
	f.call(
		"POST",
		inquiry,
		f.token,
		`{"trial":true,"contact":"测试联系人","phone":"13800138000","email":"owner@example.com"}`,
		httpx.CodeOK,
		nil,
	)
	f.call(
		"POST",
		inquiry,
		f.token,
		`{"members":300,"contact":"测试联系人","phone":"13800138000","email":"owner@example.com"}`,
		httpx.CodeOK,
		nil,
	)
}
