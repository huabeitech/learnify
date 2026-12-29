package integration

import (
	"testing"

	"learnify/server/internal/config"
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
	f.call("POST", resolve, "", "{}", httpx.CodeUnauthorized, nil)
	f.call("POST", resolve, f.token, "{}", httpx.CodeForbidden, nil)
}
