package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"

	"golang.org/x/crypto/bcrypt"
)

func TestPasswordReset(t *testing.T) {
	db := openAuthTestDB(t)
	setupEmailVerification(t, db)
	user := createAuthTestUser(t, db, "reset", constant.UserStatusEnabled)
	const email = "Reset@example.com"
	if err := db.Model(&user).Updates(map[string]any{"email": email, "must_change_password": true}).Error; err != nil {
		t.Fatal(err)
	}
	session := model.LoginSession{UserID: user.ID, TokenHash: "old"}
	if err := db.Create(&session).Error; err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	issue := func() string {
		recipient, ticket, err := issuePasswordReset(db, "reset@example.com", "ip")
		if err != nil || ticket == "" || recipient != email {
			t.Fatalf("签发失败 %v", err)
		}
		return ticket
	}
	first := issue()
	if _, _, err := issuePasswordReset(db, email, "other"); err == nil {
		t.Fatal("未限制重发")
	}
	if err := db.Model(&model.EmailVerification{}).Where("email = ?", email).Update("sent_at", time.Now().Add(-2*time.Minute)).Error; err != nil {
		t.Fatal(err)
	}
	ticket := issue()
	for _, bad := range []string{"", first, ticket + "x"} {
		if !errors.Is(AuthService.VerifyPasswordReset(ctx, bad), invalidReset) {
			t.Fatal("旧凭据或无效凭据可用")
		}
	}
	if err := AuthService.VerifyPasswordReset(ctx, ticket); err != nil {
		t.Fatal(err)
	}
	if err := AuthService.ConfirmPasswordReset(ctx, ticket, "short"); err == nil {
		t.Fatal("弱密码通过")
	}
	if _, err := AuthService.resetPasswordWithTicket(db, ticket, "changed123"); err != nil {
		t.Fatal(err)
	}
	if _, err := AuthService.resetPasswordWithTicket(db, ticket, "replayed123"); !errors.Is(
		err,
		invalidReset,
	) {
		t.Fatal("链接被重复使用", err)
	}
	if err := db.First(&user).Error; err != nil || user.MustChangePassword ||
		user.PasswordChangedAt == nil ||
		bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte("changed123")) != nil {
		t.Fatal("新密码未生效", err)
	}
	if err := db.First(&session).Error; err != nil || session.RevokedAt == nil {
		t.Fatal("旧会话未失效", err)
	}
}

func TestPasswordResetEligibility(t *testing.T) {
	db := openAuthTestDB(t)
	setupEmailVerification(t, db)
	for _, name := range []string{"missing", "disabled", "pending", "admin", "expired", "changed", "rebound", "disabledorg"} {
		email := name + "@example.com"
		var user model.User
		if name != "missing" {
			status := constant.UserStatusEnabled
			if name == "disabled" {
				status = constant.UserStatusDisabled
			}
			if name == "pending" {
				status = constant.UserStatusPendingActivation
			}
			user = createAuthTestUser(t, db, name, status)
			user.Email = &email
			if name == "admin" {
				user.UserType = enums.UserTypeAdmin
			}
			if err := db.Save(&user).Error; err != nil {
				t.Fatal(err)
			}
		}
		_, ticket, err := issuePasswordReset(db, email, "ip")
		if err != nil {
			t.Fatal(err)
		}
		switch name {
		case "expired":
			err = db.Model(&model.EmailVerification{}).
				Where("email = ?", email).
				Update("expires_at", time.Now().Add(-time.Minute)).
				Error
		case "changed":
			err = db.Model(&user).Update("password_changed_at", time.Now()).Error
		case "rebound":
			err = db.Model(&user).Update("email", "other@example.com").Error
		case "disabledorg":
			err = db.Model(&model.Organization{}).Where("id = ?", 1).Update("enabled", false).Error
		default:
			if ticket != "" {
				t.Fatal(name, "不应签发")
			}
			continue
		}
		if err != nil || ticket == "" ||
			!errors.Is(
				AuthService.VerifyPasswordReset(context.Background(), ticket),
				invalidReset,
			) {
			t.Fatal(name, "身份变更或到期后应失效", err)
		}
	}
}
