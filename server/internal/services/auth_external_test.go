package services

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/tenant"
)

func TestExternalLoginBindingLifecycle(t *testing.T) {
	ctx := context.Background()
	db := openAuthTestDB(t)
	tenant.Register(db)
	service := AuthService.withDB(db.WithContext(ctx))
	config.SetCurrent(&config.Config{Auth: config.AuthConfig{
		ExternalLoginOrigin: "https://learnify.example",
		ExternalLoginKey:    base64.StdEncoding.EncodeToString(make([]byte, 32)),
	}})
	user := createAuthTestUser(t, db, "existing", constant.UserStatusEnabled)
	email := "existing@example.test"
	if err := db.Model(&user).Update("email", email).Error; err != nil {
		t.Fatal(err)
	}

	const kind = "feishu"
	const credentials = `{"tenantKey":"tenant","appId":"app","appSecret":"secret-one"}`
	adminContext := tenant.WithOrganization(ctx, 1)
	if err := service.SaveExternalLoginProvider(adminContext, 1, kind, credentials, true); err != nil {
		t.Fatal(err)
	}
	items, err := service.ExternalLoginSettings(adminContext, 1)
	if err != nil || len(items) != 1 || !items[0].Enabled {
		t.Fatalf("settings = %#v, error = %v", items, err)
	}
	result, err := json.Marshal(items)
	if err != nil || strings.Contains(string(result), "secret") {
		t.Fatal("settings response exposes application secret")
	}
	providers := service.query().OrganizationLoginProvider
	item, err := providers.Where(providers.OrganizationID.Eq(1), providers.Provider.Eq(kind)).
		First()
	if err != nil || strings.Contains(item.Config, "secret") {
		t.Fatal("provider config was not stored encrypted")
	}

	const browser = "test-browser"
	const callback = "https://learnify.example/api/v1/org/auth/external/callback"
	target, err := service.BeginExternalLogin(ctx, "default", kind, "console", browser, callback)
	if err != nil {
		t.Fatal(err)
	}
	authorize, err := url.Parse(target)
	if err != nil || authorize.Query().Get("redirect_uri") != callback {
		t.Fatalf("unexpected authorization target: %q", target)
	}
	state := authorize.Query().Get("state")
	if _, _, err := service.CompleteExternalLogin(ctx, state, "other-browser", "", callback, dto.RequestMeta{}); !errors.Is(
		err,
		ErrExternalLoginExpired,
	) {
		t.Fatalf("wrong browser error = %v", err)
	}
	if entry, _, err := service.CompleteExternalLogin(ctx, state, browser, "", callback, dto.RequestMeta{}); err == nil ||
		entry != "console" {
		t.Fatalf("cancelled callback entry = %q, error = %v", entry, err)
	}
	if _, _, err := service.CompleteExternalLogin(ctx, state, browser, "", callback, dto.RequestMeta{}); !errors.Is(
		err,
		ErrExternalLoginExpired,
	) {
		t.Fatalf("reused state error = %v", err)
	}

	challenge := func() string {
		t.Helper()
		provider, err := providers.Where(providers.ID.Eq(item.ID)).First()
		if err != nil {
			t.Fatal(err)
		}
		token, err := service.newExternalChallenge(
			ctx,
			*provider,
			"console",
			browser,
			"ou_existing",
		)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	exchange := func(token, email, password string) (dto.LoginResponse, error) {
		return service.ExchangeExternalLogin(
			ctx,
			token,
			browser,
			email,
			password,
			dto.RequestMeta{},
		)
	}

	bind := challenge()
	if _, err := exchange(bind, "", ""); !errors.Is(err, ErrExternalBindingRequired) {
		t.Fatalf("unbound identity error = %v", err)
	}
	if _, err := exchange(bind, email, "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v", err)
	}
	if _, err := exchange(bind, email, "password-123"); !errors.Is(err, ErrExternalLoginExpired) {
		t.Fatalf("reused binding attempt error = %v", err)
	}
	bind = challenge()
	session, err := exchange(bind, email, "password-123")
	if err != nil || session.User.ID != user.ID || session.AccessToken == "" {
		t.Fatalf("binding did not sign in existing user: %v", err)
	}
	if _, _, err := service.CurrentUser(session.AccessToken, enums.UserTypeAdmin); !errors.Is(
		err,
		ErrUnauthorized,
	) {
		t.Fatalf("platform use error = %v", err)
	}
	bindings, err := service.ExternalIdentities(adminContext, 1, user.ID)
	if err != nil || len(bindings) != 1 || bindings[0] != kind {
		t.Fatalf("bindings = %#v, error = %v", bindings, err)
	}
	changedApp := strings.Replace(credentials, `"app"`, `"other-app"`, 1)
	if err := service.SaveExternalLoginProvider(adminContext, 1, kind, changedApp, true); !errors.Is(
		err,
		ErrExternalBindingConflict,
	) {
		t.Fatalf("changed app error = %v", err)
	}
	if err := service.SaveExternalLoginProvider(adminContext, 1, kind, strings.Replace(credentials, "secret-one", "secret-two", 1), true); err != nil {
		t.Fatal(err)
	}

	login := challenge()
	ordinary, err := exchange(login, "", "")
	if err != nil || ordinary.User.ID != user.ID {
		t.Fatalf("login with prior binding failed: %v", err)
	}
	if _, err := exchange(login, "", ""); !errors.Is(err, ErrExternalLoginExpired) {
		t.Fatalf("reused exchange error = %v", err)
	}
	var log model.LoginCredentialLog
	if err := db.Where("user_id = ? AND method = ? AND success = ?", user.ID, kind, true).First(&log).Error; err != nil {
		t.Fatal(err)
	}

	if err := service.SaveExternalLoginProvider(adminContext, 1, kind, "", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := service.CurrentUser(ordinary.AccessToken, ""); !errors.Is(
		err,
		ErrUnauthorized,
	) {
		t.Fatalf("disabled provider session error = %v", err)
	}
	if err := service.SaveExternalLoginProvider(adminContext, 1, kind, "", true); err != nil {
		t.Fatal(err)
	}
	ordinary, err = exchange(challenge(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.UnbindExternalIdentity(adminContext, 1, user.ID, kind); err != nil {
		t.Fatal(err)
	}
	if _, _, err := service.CurrentUser(ordinary.AccessToken, ""); !errors.Is(
		err,
		ErrUnauthorized,
	) {
		t.Fatalf("unbound identity session error = %v", err)
	}
	if _, err := exchange(challenge(), "", ""); !errors.Is(err, ErrExternalBindingRequired) {
		t.Fatalf("unbound identity exchange error = %v", err)
	}
}
