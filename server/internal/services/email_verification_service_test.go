package services

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"

	"gorm.io/gorm"
)

type verificationMail struct {
	purpose     enums.EmailVerificationPurpose
	email, code string
}

func setupEmailVerification(t *testing.T, db *gorm.DB) (*config.Config, *verificationMail) {
	t.Helper()
	cfg := &config.Config{
		Auth:              config.AuthConfig{SessionTTLHours: 1},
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
	sqls.SetDB(db)
	config.SetCurrent(cfg)
	mail := &verificationMail{}
	original := EmailVerificationService
	EmailVerificationService.deliver = func(_ context.Context, purpose enums.EmailVerificationPurpose, email, code string) error {
		if len(code) != 6 {
			t.Fatal("验证码长度错误")
		}
		*mail = verificationMail{purpose, email, code}
		return nil
	}
	t.Cleanup(
		func() { EmailVerificationService = original; sqls.SetDB(nil); config.SetCurrent(nil) },
	)
	return cfg, mail
}

func TestEmailVerificationIsolation(t *testing.T) {
	db := openAuthTestDB(t)
	_, mail := setupEmailVerification(t, db)
	service := EmailVerificationService
	registration := emailTarget{
		purpose: enums.EmailVerificationPurposeRegister,
		email:   "a@example.com",
	}
	invitation := emailTarget{
		purpose:      enums.EmailVerificationPurposeInvitation,
		email:        registration.email,
		invitationID: 42,
	}
	change := emailTarget{
		purpose: enums.EmailVerificationPurposeChangeEmail,
		email:   registration.email,
		userID:  "user-a",
	}
	send := func(target emailTarget) error { return service.Send(db, target, "source") }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(send(registration))
	registerCode := mail.code
	if send(invitation) == nil {
		t.Fatal("注册与邀请未共用邮箱限频")
	}
	must(send(change))
	changeCode := mail.code
	other := change
	other.userID = "user-b"
	if send(other) == nil {
		t.Fatal("未按收件邮箱限频")
	}
	next := change
	next.email = "another@example.com"
	if send(next) == nil {
		t.Fatal("未按账号限频")
	}
	apply := func(*gorm.DB) error { return nil }
	if service.VerifyAndConsume(db, other, changeCode, apply) == nil {
		t.Fatal("换绑码可跨账号使用")
	}
	issue := func(*gorm.DB) (bool, error) { return true, nil }
	if _, err := service.Verify(db, invitation, registerCode, issue); err == nil {
		t.Fatal("注册码可用于邀请")
	}
	ticket, err := service.Verify(db, registration, registerCode, issue)
	must(err)
	consume := func(target emailTarget) error {
		return db.Transaction(
			func(tx *gorm.DB) error { return service.Consume(tx, target, ticket) },
		)
	}
	if consume(invitation) == nil {
		t.Fatal("注册凭据可用于邀请")
	}
	must(consume(registration))
	if consume(registration) == nil {
		t.Fatal("凭据重复消费")
	}
	rollback := errors.New("业务更新失败")
	if err = service.VerifyAndConsume(db, change, changeCode, func(*gorm.DB) error { return rollback }); !errors.Is(
		err,
		rollback,
	) {
		t.Fatal(err)
	}
	must(service.VerifyAndConsume(db, change, changeCode, apply))
	if service.VerifyAndConsume(db, change, changeCode, apply) == nil {
		t.Fatal("验证码重复消费")
	}
	must(
		db.Model(&model.EmailVerification{}).
			Where("user_id = ?", change.userID).
			Update("sent_at", time.Now().Add(-2*time.Minute)).
			Error,
	)
	must(send(change))
	old := mail.code
	must(
		db.Model(&model.EmailVerification{}).
			Where("user_id = ?", change.userID).
			Update("sent_at", time.Now().Add(-2*time.Minute)).
			Error,
	)
	must(send(next))
	if service.VerifyAndConsume(db, change, old, apply) == nil {
		t.Fatal("更换目标后旧验证码仍有效")
	}
	must(service.VerifyAndConsume(db, next, mail.code, apply))
}

func TestEmailVerificationSourceLimit(t *testing.T) {
	db := openAuthTestDB(t)
	setupEmailVerification(t, db)
	send := func(i int, source string) error {
		target := emailTarget{
			purpose: enums.EmailVerificationPurposeRegister,
			email:   fmt.Sprintf("test%d@example.com", i),
		}
		return EmailVerificationService.Send(db, target, source)
	}
	for i := range emailSourceLimit {
		if err := send(i, "source"); err != nil {
			t.Fatal(err)
		}
	}
	if send(emailSourceLimit, "source") == nil {
		t.Fatal("未按来源限频")
	}
	if err := send(emailSourceLimit, "another"); err != nil {
		t.Fatal(err)
	}
}

func TestEmailVerificationCleanup(t *testing.T) {
	db := openAuthTestDB(t)
	setupEmailVerification(t, db)
	now := time.Now()
	old := now.Add(-2 * emailSourceWindow)
	expired := now.Add(-time.Minute)
	rows := []model.EmailVerification{
		{Email: "expired@example.com", SentAt: old, ExpiresAt: expired},
		{Email: "recent@example.com", SentAt: now.Add(-2 * time.Minute), ExpiresAt: expired},
		{Email: "ticket@example.com", SentAt: old, ExpiresAt: now.Add(time.Minute)},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	target := emailTarget{purpose: enums.EmailVerificationPurposeRegister, email: "new@example.com"}
	if err := EmailVerificationService.Send(db, target, "source"); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&model.EmailVerification{}).Count(&count).Error; err != nil || count != 4 {
		t.Fatalf("发送时不应清理记录: count=%d err=%v", count, err)
	}
	if err := EmailVerificationService.Cleanup(t.Context(), db); err != nil {
		t.Fatal(err)
	}
	var kept []model.EmailVerification
	if err := db.Order("id").Find(&kept).Error; err != nil {
		t.Fatal(err)
	}
	if len(kept) != 3 || kept[0].ID != rows[1].ID || kept[1].ID != rows[2].ID ||
		kept[2].Email != target.email {
		t.Fatalf("清理后保留记录错误: %+v", kept)
	}
}
