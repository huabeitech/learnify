package services

import (
	"context"
	"testing"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/tenant"
)

func TestEmailChange(t *testing.T) {
	db := openAuthTestDB(t)
	tenant.Register(db)
	_, mail := setupEmailVerification(t, db)
	user := createAuthTestUser(t, db, "member", constant.UserStatusEnabled)
	s := UserService.WithDB(db)
	in := dto.ChangeEmailRequest{Email: "first@example.com", CurrentPassword: "password-123"}
	var notified string
	send := func() error { return s.SendEmailChangeCode(user.ID, in.Email, "localhost") }
	change := func() error {
		return s.changeEmail(
			user.ID,
			in,
			func(_ context.Context, email string) error { notified = email; return nil },
		)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	advance := func(d time.Duration) {
		must(
			db.Model(&model.EmailVerification{}).
				Where("user_id = ?", user.ID).
				Updates(map[string]any{"sent_at": time.Now().Add(-d), "expires_at": time.Now().Add(emailCodeTTL - d)}).
				Error,
		)
	}
	must(send())
	if mail.email != in.Email || mail.purpose != enums.EmailVerificationPurposeChangeEmail {
		t.Fatal("换绑邮件用途错误")
	}
	if send() == nil {
		t.Fatal("no cooldown")
	}
	in.Code = mail.code
	in.Email = "wrong@example.com"
	if change() == nil {
		t.Fatal("wrong address")
	}
	in.Email = "first@example.com"
	in.CurrentPassword = "bad"
	if change() == nil {
		t.Fatal("wrong password")
	}
	in.CurrentPassword = "password-123"
	must(change())
	if notified != "" || change() == nil {
		t.Fatal("first binding or replay")
	}
	login := func(email string) (dto.LoginResponse, error) {
		return AuthService.Login(
			context.Background(),
			email,
			in.CurrentPassword,
			dto.RequestMeta{},
			enums.UserTypeUser,
		)
	}
	session, err := login(in.Email)
	must(err)
	in.Email = "next@example.com"
	advance(2 * time.Minute)
	must(send())
	in.Code = "xxxxxx"
	for range emailAttemptLimit {
		if change() == nil {
			t.Fatal("wrong code")
		}
	}
	in.Code = mail.code
	if change() == nil {
		t.Fatal("attempt limit")
	}
	advance(2 * time.Minute)
	must(send())
	advance(11 * time.Minute)
	in.Code = mail.code
	if change() == nil {
		t.Fatal("expired code")
	}
	must(send())
	in.Code = mail.code
	must(change())
	if _, err = login("first@example.com"); err == nil {
		t.Fatal("old email still accepted")
	}
	_, err = login(in.Email)
	must(err)
	_, _, err = AuthService.CurrentUser(session.AccessToken, enums.UserTypeUser)
	must(err)
	if notified != "first@example.com" {
		t.Fatal("missing old address notice")
	}
	must(
		s.UpdateProfile(
			user.ID,
			dto.UpdateProfileRequest{Username: user.Username, DisplayName: "updated"},
		),
	)
	var stored model.User
	must(db.First(&stored, "id = ?", user.ID).Error)
	if stored.Email == nil || *stored.Email != in.Email {
		t.Fatal("email lost")
	}
}
