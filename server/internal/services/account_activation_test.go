package services

import (
	"context"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
)

func TestActivationLifecycle(t *testing.T) {
	ctx := context.Background()
	db := openAuthTestDB(t).WithContext(ctx)
	sqls.SetDB(db)
	cfg := config.Config{
		PublicWebURL:      "https://app.example.com",
		MailEncryptionKey: base64.StdEncoding.EncodeToString(make([]byte, 32)),
	}
	config.SetCurrent(&cfg)
	actor := dto.UserResponse{ID: "operator", Username: "admin"}
	req := dto.PlatformOrganizationRequest{
		Code:           "new",
		Name:           "新组织",
		ActivationMode: "email",
		Admin:          dto.CreateUserRequest{Username: "newadmin", Email: "old@example.com"},
	}
	if _, _, e := OrganizationService.Provision(ctx, req, actor); e == nil {
		t.Fatal("missing SMTP accepted")
	}
	cfg.SMTP = config.SMTPConfig{
		Host:     "smtp.example.com",
		Port:     465,
		Username: "mail",
		Password: "mock",
		From:     "support@example.com",
	}
	org, id, e := OrganizationService.Provision(ctx, req, actor)
	if e != nil || id == 0 {
		t.Fatal(id, e)
	}
	var a model.AccountActivation
	if e = db.First(&a).Error; e != nil {
		t.Fatal(e)
	}
	var r model.MailRecord
	if e = db.First(&r, id).Error; e != nil || r.PayloadEncrypted == "" ||
		strings.Contains(r.Content, "token=") {
		t.Fatal("unsafe payload", e)
	}
	if e = PlatformService.ResetPassword(ctx, org.ID, a.UserID, "Password123"); e == nil {
		t.Fatal("pending reset")
	}
	if e = PlatformService.SetStatus(ctx, org.ID, actor.ID, a.UserID, constant.UserStatusEnabled); e == nil {
		t.Fatal("pending enabled")
	}
	if _, e = ChangeActivation(ctx, ActivationChange{OrganizationID: org.ID, UserID: a.UserID, Action: "resend"}, actor); e == nil {
		t.Fatal("cooldown bypassed")
	}
	change := ActivationChange{
		OrganizationID: org.ID,
		UserID:         a.UserID,
		Action:         "email",
		Email:          "new@example.com",
	}
	newID, e := ChangeActivation(ctx, change, actor)
	if e != nil || newID == id {
		t.Fatal("replace address", e)
	}
	if e = db.First(&r, id).Error; e != nil || r.Status != "cancelled" || r.PayloadEncrypted != "" {
		t.Fatal("old mail not cancelled", e)
	}
	if e = db.First(&a, a.ID).Error; e != nil || a.Version != 2 || a.Email != change.Email {
		t.Fatal("new version", e)
	}
	if e = db.Model(&model.MailRecord{}).Where("id = ?", newID).Updates(map[string]any{"status": "sent", "payload_encrypted": ""}).Error; e != nil {
		t.Fatal(e)
	}
	if e = db.Model(&a).UpdateColumn("updated_at", time.Now().Add(-time.Hour)).Error; e != nil {
		t.Fatal(e)
	}
	resend := ActivationChange{RecordID: newID, Action: "resend"}
	if _, e = ChangeActivation(ctx, resend, actor); e != nil {
		t.Fatal(e)
	}
	if _, e = ChangeActivation(ctx, resend, actor); e == nil {
		t.Fatal("stale version resent")
	}
	token := "known-test-token"
	if e = db.Model(&a).Updates(map[string]any{"token_hash": hashToken(token), "expires_at": time.Now().Add(-time.Minute)}).Error; e != nil {
		t.Fatal(e)
	}
	if _, e = Activate(ctx, token, "", false); e == nil {
		t.Fatal("expired")
	}
	if e = db.Model(&a).Update("expires_at", time.Now().Add(time.Hour)).Error; e != nil {
		t.Fatal(e)
	}
	if e = PlatformService.SetOrganizationEnabled(ctx, org.ID, false); e != nil {
		t.Fatal(e)
	}
	if _, e = Activate(ctx, token, "", false); e == nil {
		t.Fatal("disabled")
	}
	if e = PlatformService.SetOrganizationEnabled(ctx, org.ID, true); e != nil {
		t.Fatal(e)
	}
	if _, e = Activate(ctx, token, "", false); e != nil {
		t.Fatal(e)
	}
	if _, e = Activate(ctx, token, "weak", true); e == nil {
		t.Fatal("weak password")
	}
	if _, e = Activate(ctx, token, "Password123", true); e != nil {
		t.Fatal(e)
	}
	if _, e = Activate(ctx, token, "Password234", true); e == nil {
		t.Fatal("token replay")
	}
	var user model.User
	if e = db.First(&user, "id=?", a.UserID).Error; e != nil ||
		user.Status != constant.UserStatusEnabled ||
		user.MustChangePassword {
		t.Fatal("activation failed", e)
	}
	req.Code = "another"
	req.Admin.Username = "other"
	org, id, e = OrganizationService.Provision(ctx, req, actor)
	if e != nil {
		t.Fatal(e)
	}
	var other model.AccountActivation
	if e = db.Where("organization_id=?", org.ID).First(&other).Error; e != nil {
		t.Fatal(e)
	}
	change = ActivationChange{
		OrganizationID: org.ID,
		UserID:         other.UserID,
		Action:         "password",
		Password:       "Manual1234",
	}
	if _, e = ChangeActivation(ctx, change, actor); e != nil {
		t.Fatal(e)
	}
	var manual model.User
	if e = db.First(&manual, "id=?", other.UserID).Error; e != nil || !manual.MustChangePassword ||
		manual.Status != constant.UserStatusEnabled {
		t.Fatal("manual fallback", e)
	}
	detail, e := MailRecord(ctx, id)
	if e != nil || detail.Status != "cancelled" || detail.CanResend ||
		strings.Contains(detail.Preview, "token=") {
		t.Fatal("invalid receipt", e)
	}
}
