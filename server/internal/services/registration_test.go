package services

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
)

func TestCloudOnboarding(t *testing.T) {
	ctx := context.Background()
	db := openAuthTestDB(t).WithContext(ctx)
	sqls.SetDB(db)
	cfg := config.Config{
		PublicWebURL:      "https://app.example.com",
		MailEncryptionKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
		SMTP: config.SMTPConfig{
			Host:     "localhost",
			Port:     465,
			Username: "test",
			Password: "test",
			From:     "test@example.com",
		},
	}
	config.SetCurrent(&cfg)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	var code string
	s := registrationService{send: func(_ context.Context, email, value string) error {
		if email != "test@example.com" || len(value) != 6 {
			t.Fatal("incorrect mail")
		}
		code = value
		return nil
	}}
	in := dto.Registration{Email: "Test@example.com", Name: "测试组织", Password: "Password123"}
	send := func() error { return s.SendCode(ctx, in.Email, "localhost") }
	if send() == nil {
		t.Fatal("registration enabled by default")
	}
	cfg.CloudRegistration = true
	must(send())
	if send() == nil {
		t.Fatal("allowed a second send")
	}
	old := code
	in.Code = "xxxxxx"
	for range 5 {
		if _, e := s.Verify(ctx, in); e == nil {
			t.Fatal("invalid code accepted")
		}
	}
	in.Code = old
	if _, e := s.Verify(ctx, in); e == nil {
		t.Fatal("attempt limit ignored")
	}
	resend := func() {
		must(
			db.Model(&model.RegistrationChallenge{}).
				Where("email=?", "test@example.com").
				Update("sent_at", time.Now().Add(-time.Hour)).
				Error,
		)
		must(send())
		in.Code = code
	}
	resend()
	must(
		db.Model(&model.RegistrationChallenge{}).
			Where("email=?", "test@example.com").
			Update("expires_at", time.Now().Add(-time.Hour)).
			Error,
	)
	if _, e := s.Verify(ctx, in); e == nil {
		t.Fatal("expired code accepted")
	}
	resend()
	proof, e := s.Verify(ctx, in)
	must(e)
	if _, e = s.Verify(ctx, in); e == nil || proof.Ticket == "" {
		t.Fatal("code replay")
	}
	in.Ticket = proof.Ticket
	complete := func() (dto.LoginResponse, error) { return s.Complete(ctx, in, dto.RequestMeta{}) }
	if _, e = complete(); e == nil {
		t.Fatal("missing free plan must not provision unlimited entitlement")
	}
	for _, edition := range []enums.PlanEdition{enums.PlanEditionFree, enums.PlanEditionTrial} {
		policy := entitlement.Policy{
			Name:        string(edition),
			Code:        string(edition),
			Enabled:     true,
			Edition:     edition,
			Members:     10,
			Storage:     1024,
			CreditUnits: 100 * entitlement.Unit,
			Mode:        enums.CreditModeOnce,
		}
		must(db.Create(&model.Plan{Code: policy.Code, Policy: entitlement.JSON(policy)}).Error)
	}
	login, e := complete()
	must(e)
	if !login.User.IsOrgAdmin || login.AccessToken == "" || login.User.OrganizationID == nil {
		t.Fatal("missing admin session")
	}
	if _, e = complete(); e == nil {
		t.Fatal("ticket replay")
	}
	resend()
	known, e := s.Verify(ctx, in)
	must(e)
	if !known.Existing || known.Ticket != "" {
		t.Fatal("allowed duplicate")
	}
	id := *login.User.OrganizationID
	summary := func() dto.BillingSummary {
		v, err := BillingService.Summary(ctx, id, false)
		must(err)
		return v
	}
	free := summary()
	if !free.TrialAvailable || free.Members != 1 || free.Service.Edition != enums.PlanEditionFree ||
		free.Available != 100*entitlement.Unit {
		t.Fatalf("initial service %+v", free)
	}
	req := dto.ServiceInquiry{
		Members: 500,
		Email:   in.Email,
		Phone:   "13800000000",
		Contact: "Li",
		Trial:   true,
	}
	apply := func() error { return BillingService.Inquire(ctx, login.User, req) }
	other := login.User
	other.IsOrgAdmin = false
	if BillingService.Inquire(ctx, other, req) == nil {
		t.Fatal("non-admin submission")
	}
	must(apply())
	if apply() == nil {
		t.Fatal("duplicate application")
	}
	pending := summary()
	if pending.Service.Edition != enums.PlanEditionFree || len(pending.Requests) != 1 {
		t.Fatal("premature trial")
	}
	decision := dto.ServiceDecision{ID: pending.Requests[0].ID, Feedback: "请补充"}
	resolve := func() error { return BillingService.Resolve(ctx, id, "operator", decision) }
	must(resolve())
	if resolve() == nil {
		t.Fatal("decision replay")
	}
	must(apply())
	decision = dto.ServiceDecision{ID: summary().Requests[0].ID, Accepted: true}
	must(resolve())
	trial := summary()
	if trial.Service.Edition != enums.PlanEditionTrial || trial.Service.Members != 10 ||
		trial.Service.End != entitlement.Date(entitlement.Today()).
			AddDate(0, 0, 13).
			Format(time.DateOnly) {
		t.Fatal("trial policy")
	}
	trial.Service.End = "2020-01-01"
	must(
		db.Model(&model.OrganizationEntitlement{}).
			Where("organization_id=?", id).
			Update("policy", entitlement.JSON(trial.Service)).
			Error,
	)
	if summary().Service.Edition != enums.PlanEditionFree || apply() == nil {
		t.Fatal("trial repeated after expiry")
	}
	req.Trial = false
	must(apply())
	decision.ID = summary().Requests[0].ID
	must(resolve())
	if summary().Service.Edition != enums.PlanEditionFree {
		t.Fatal("inquiry activated paid service")
	}
}
