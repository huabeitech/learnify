package services

import (
	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services/entitlement"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestTrialLifecycle(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), sqls.DefaultGormConfig())
	if err != nil {
		t.Fatal(err)
	}
	if err = db.AutoMigrate(model.Models...); err != nil {
		t.Fatal(err)
	}
	policy := entitlement.Policy{
		Name:     "试用版",
		Code:     "trial",
		Enabled:  true,
		Members:  10,
		Storage:  1024,
		Features: entitlement.Features,
		Mode:     "once",
		Tokens:   1000000,
	}
	if err = db.Create(&model.Plan{Code: "trial", Version: 1, Policy: entitlement.JSON(policy)}).Error; err != nil {
		t.Fatal(err)
	}
	checkTrialLifecycle(t, db)
}

func checkTrialLifecycle(t *testing.T, db *gorm.DB) {
	ctx := t.Context()
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatal(tx.Error)
	}
	defer tx.Rollback()
	sqls.SetDB(tx)
	defer sqls.SetDB(nil)
	config.SetCurrent(&config.Config{Auth: config.AuthConfig{SessionTTLHours: 24}, AppEnv: "test"})
	contact := TrialContact{
		Name:    "示例学院",
		Contact: "测试老师",
		Phone:   "13800000000",
		Email:   "trial@example.test",
	}
	apply := func() uint64 {
		t.Helper()
		for range 2 {
			if err := ApplyTrial(ctx, TrialForm{TrialContact: contact}); err != nil {
				t.Fatal(err)
			}
		}
		rows, n, err := Trials(ctx, dto.PageQuery{Page: 1, PageSize: 10}, contact.Email, "pending")
		if err != nil || n != 1 {
			t.Fatalf("pending applications %d: %v", n, err)
		}
		return rows[0].ID
	}
	id := apply()
	process := func(action string, version int64) (Delivery, error) {
		return ProcessTrial(
			ctx,
			id,
			"reviewer",
			TrialAction{TrialContact: contact, Action: action, Version: version},
		)
	}
	if _, err := process("close", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := process("open", 1); err == nil {
		t.Fatal("opened closed application")
	}
	id = apply()
	if _, err := process("open", 0); err == nil {
		t.Fatal("accepted stale plan")
	}
	out, err := process("open", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = process("open", 1); err == nil {
		t.Fatal("opened twice")
	}
	var account model.User
	if err = tx.Where("email = ?", contact.Email).First(&account).Error; err != nil {
		t.Fatal(err)
	}
	if account.Status != constant.UserStatusPendingActivation ||
		UserService.accountEnabled(account) {
		t.Fatal("new account must await activation")
	}
	for _, status := range []constant.UserStatus{constant.UserStatusEnabled, constant.UserStatusDisabled, constant.UserStatusPendingActivation} {
		if err := PlatformService.SetStatus(ctx, out.OrganizationID, "reviewer", account.ID, status); err == nil {
			t.Fatalf("pending account accepted status %d", status)
		}
	}
	checkPending := func(want bool) {
		t.Helper()
		rows, n, err := Trials(ctx, dto.PageQuery{Page: 1, PageSize: 10}, contact.Email, "opened")
		if err != nil || n != 1 || rows[0].Pending != want {
			t.Fatalf("expected pending=%v, rows=%d, err=%v", want, n, err)
		}
	}
	checkPending(true)
	p, _, err := entitlement.Load(tx, out.OrganizationID, false)
	if err != nil || !p.Trial || !p.Active() || p.Start != entitlement.Today() ||
		p.End != entitlement.Date(p.Start).AddDate(0, 0, 13).Format(time.DateOnly) ||
		p.Members != 10 ||
		p.Tokens != 1000000 ||
		p.Storage != 1024 ||
		len(p.Features) != 5 {
		t.Fatalf("unexpected trial %+v: %v", p, err)
	}
	link, err := process("link", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ActivateTrial(ctx, out.Token, "", false); err == nil {
		t.Fatal("old token valid")
	}
	if email, e := ActivateTrial(ctx, link.Token, "", false); e != nil || email != contact.Email {
		t.Fatalf("verify: %v", e)
	}
	if _, err = ActivateTrial(ctx, link.Token, "abc", true); err == nil {
		t.Fatal("weak password accepted")
	}
	if err = tx.Model(&model.AccountActivation{}).Where("token_hash=?", trialTokenHash(link.Token)).Update("expires_at", time.Now().Add(-time.Hour)).Error; err != nil {
		t.Fatal(err)
	}
	const password = "Trial-123!"
	if _, err = ActivateTrial(ctx, link.Token, password, true); err == nil {
		t.Fatal("expired link accepted")
	}
	link, err = process("link", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ActivateTrial(ctx, link.Token, password, true); err != nil {
		t.Fatal(err)
	}
	if _, err = ActivateTrial(ctx, link.Token, password, true); err == nil {
		t.Fatal("token replay")
	}
	if _, err = process("link", 1); err == nil {
		t.Fatal("reissued after activation")
	}
	checkPending(false)
	if _, err = UserService.Login(ctx, contact.Email, password, dto.RequestMeta{}); err != nil {
		t.Fatal(err)
	}
	id = apply()
	if _, err = process("open", 1); err == nil {
		t.Fatal("duplicate account")
	}
}
