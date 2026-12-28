package services

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/externallogin"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const ExternalLoginLifetime = 10 * time.Minute

var ErrExternalLoginExpired = errors.New("第三方登录已过期，请重新登录")
var ErrExternalBindingRequired = errors.New("请验证已有账号以绑定第三方身份")
var ErrExternalBindingConflict = errors.New("已有身份绑定，请先解除原绑定")

func ExternalLoginOrigin() (string, error) {
	raw := config.Current().Auth.ExternalLoginOrigin
	origin, err := url.Parse(raw)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" || origin.User != nil ||
		origin.RawQuery != "" || origin.ForceQuery || origin.Fragment != "" ||
		(origin.Path != "" && origin.Path != "/") {
		return "", externallogin.ErrConfig
	}
	return "https://" + origin.Host, nil
}

func configurationCipher() (cipher.AEAD, error) {
	key, err := base64.StdEncoding.DecodeString(config.Current().Auth.ExternalLoginKey)
	if err != nil || len(key) != 32 {
		return nil, externallogin.ErrConfig
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func configurationContext(p model.OrganizationLoginProvider) []byte {
	return []byte(p.Provider + ":" + strconv.FormatUint(p.OrganizationID, 10))
}

func openLoginProvider(p model.OrganizationLoginProvider) (externallogin.Provider, error) {
	aead, err := configurationCipher()
	if err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(p.Config)
	if err != nil || len(data) < aead.NonceSize() {
		return nil, externallogin.ErrConfig
	}
	nonce := data[:aead.NonceSize()]
	raw, err := aead.Open(nil, nonce, data[aead.NonceSize():], configurationContext(p))
	if err != nil {
		return nil, externallogin.ErrConfig
	}
	return externallogin.Parse(p.Provider, string(raw))
}

func (s *authService) ExternalLoginOptions(
	ctx context.Context,
	orgCode string,
) ([]dto.ExternalLoginOption, error) {
	options := []dto.ExternalLoginOption{}
	if _, err := ExternalLoginOrigin(); err != nil {
		return options, nil
	}
	if _, err := configurationCipher(); err != nil {
		return options, nil
	}
	q := repositories.Use(s.db().WithContext(ctx))
	org, err := q.Organization.Where(q.Organization.Code.Eq(orgCode), q.Organization.Enabled.Is(true)).
		First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return options, nil
	}
	if err != nil {
		return nil, err
	}
	p := q.OrganizationLoginProvider
	items, err := p.Where(p.OrganizationID.Eq(org.ID), p.Enabled.Is(true)).Order(p.Provider).Find()
	for _, item := range items {
		options = append(options, dto.ExternalLoginOption{Provider: item.Provider, Enabled: true})
	}
	return options, err
}

func (s *authService) ExternalLoginSettings(
	ctx context.Context,
	orgID uint64,
) ([]dto.ExternalLoginOption, error) {
	q := repositories.Use(s.db().WithContext(ctx))
	p := q.OrganizationLoginProvider
	items, err := p.Where(p.OrganizationID.Eq(orgID)).Order(p.Provider).Find()
	if err != nil {
		return nil, err
	}
	options := make([]dto.ExternalLoginOption, 0, len(items))
	for _, item := range items {
		cfg, err := openLoginProvider(*item)
		if err != nil {
			return nil, err
		}
		options = append(
			options,
			dto.ExternalLoginOption{
				Provider: item.Provider,
				Enabled:  item.Enabled,
				Config:   cfg.PublicConfig(),
			},
		)
	}
	return options, nil
}

func (s *authService) SaveExternalLoginProvider(
	ctx context.Context,
	orgID uint64,
	kind, raw string,
	enabled bool,
) error {
	if _, err := ExternalLoginOrigin(); err != nil {
		return err
	}
	aead, err := configurationCipher()
	if err != nil {
		return err
	}
	return s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		// Serialize first-time setup for this tenant as well as updates.
		if _, err := q.Organization.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(q.Organization.ID.Eq(orgID), q.Organization.Enabled.Is(true)).First(); err != nil {
			return err
		}
		p := q.OrganizationLoginProvider
		item, err := p.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(p.OrganizationID.Eq(orgID), p.Provider.Eq(kind)).
			First()
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		newItem := item == nil
		if newItem {
			item = &model.OrganizationLoginProvider{
				OrganizationID: orgID,
				Provider:       kind,
				Enabled:        enabled,
			}
		}
		if raw != "" || newItem {
			next, err := externallogin.Parse(kind, raw)
			if err != nil {
				return err
			}
			if !newItem {
				ids := q.UserExternalIdentity
				count, err := ids.Where(ids.LoginProviderID.Eq(item.ID)).Count()
				if err != nil {
					return err
				}
				if count > 0 {
					current, err := openLoginProvider(*item)
					if err != nil {
						return err
					}
					if current.Namespace() != next.Namespace() {
						return ErrExternalBindingConflict
					}
				}
			}
		} else {
			current, err := openLoginProvider(*item)
			if err != nil {
				return err
			}
			data, err := json.Marshal(current)
			if err != nil {
				return err
			}
			raw = string(data)
		}
		// A fresh ciphertext also invalidates authorization requests still in flight.
		nonce := make([]byte, aead.NonceSize())
		if _, err := rand.Read(nonce); err != nil {
			return err
		}
		item.Config = base64.StdEncoding.EncodeToString(
			aead.Seal(nonce, nonce, []byte(raw), configurationContext(*item)),
		)
		if newItem {
			return p.Create(item)
		}
		if _, err := p.Where(p.ID.Eq(item.ID)).UpdateSimple(p.Config.Value(item.Config), p.Enabled.Value(enabled)); err != nil {
			return err
		}
		ch := q.ExternalLoginChallenge
		if _, err := ch.Where(ch.LoginProviderID.Eq(item.ID)).Delete(); err != nil {
			return err
		}
		if !enabled {
			ids, sessions := q.UserExternalIdentity, q.LoginSession
			_, err := sessions.Where(
				sessions.RevokedAt.IsNull(),
				sessions.Columns(sessions.ExternalIdentityID).
					In(q.UserExternalIdentity.Where(ids.LoginProviderID.Eq(item.ID)).Select(ids.ID)),
			).
				Update(sessions.RevokedAt, time.Now())
			return err
		}
		return nil
	})
}

func (s *authService) BeginExternalLogin(
	ctx context.Context,
	orgCode, kind, entry, browser, redirect string,
) (string, error) {
	q := repositories.Use(s.db().WithContext(ctx))
	org, err := q.Organization.Where(q.Organization.Code.Eq(orgCode), q.Organization.Enabled.Is(true)).
		First()
	if err != nil {
		return "", err
	}
	p := q.OrganizationLoginProvider
	item, err := p.Where(p.OrganizationID.Eq(org.ID), p.Provider.Eq(kind), p.Enabled.Is(true)).
		First()
	if err != nil {
		return "", err
	}
	provider, err := openLoginProvider(*item)
	if err != nil {
		return "", err
	}
	state, err := s.newExternalChallenge(ctx, *item, entry, browser, "")
	if err != nil {
		return "", err
	}
	return provider.Authorize(redirect, state), nil
}

func (s *authService) newExternalChallenge(
	ctx context.Context,
	item model.OrganizationLoginProvider,
	entry, browser, identity string,
) (string, error) {
	token, err := newToken()
	if err != nil {
		return "", err
	}
	q := repositories.Use(s.db().WithContext(ctx))
	ch := q.ExternalLoginChallenge
	now := time.Now()
	if _, err := ch.Where(ch.ExpiresAt.Lte(now)).Delete(); err != nil {
		return "", err
	}
	return token, ch.Create(&model.ExternalLoginChallenge{
		ID: hashToken(token), BrowserHash: hashToken(browser), LoginProviderID: item.ID,
		ConfigHash: hashToken(
			item.Config,
		), Entry: entry, ExternalUserID: identity, ExpiresAt: now.Add(ExternalLoginLifetime),
	})
}

func challengeLookup(
	q *repositories.Query,
	token, browser string,
	exchange bool,
) (*model.ExternalLoginChallenge, error) {
	if token == "" || browser == "" || len(token) > 128 || len(browser) > 128 {
		return nil, ErrExternalLoginExpired
	}
	ch := q.ExternalLoginChallenge
	query := ch.Where(
		ch.ID.Eq(hashToken(token)),
		ch.BrowserHash.Eq(hashToken(browser)),
		ch.ExpiresAt.Gt(time.Now()),
	)
	if exchange {
		query = query.Where(ch.ExternalUserID.Neq(""))
	} else {
		query = query.Where(ch.ExternalUserID.Eq(""))
	}
	row, err := query.First()
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrExternalLoginExpired
	}
	return row, err
}

func consumeChallenge(q *repositories.Query, id string) error {
	ch := q.ExternalLoginChallenge
	res, err := ch.Where(ch.ID.Eq(id), ch.ExpiresAt.Gt(time.Now())).Delete()
	err = sqls.Affected(res, err)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrExternalLoginExpired
	}
	return err
}

func providerForChallenge(
	q *repositories.Query,
	ch *model.ExternalLoginChallenge,
	lock bool,
) (*model.OrganizationLoginProvider, error) {
	p := q.OrganizationLoginProvider
	query := p.Where(p.ID.Eq(ch.LoginProviderID), p.Enabled.Is(true))
	if lock {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	item, err := query.First()
	if errors.Is(err, gorm.ErrRecordNotFound) ||
		(err == nil && hashToken(item.Config) != ch.ConfigHash) {
		return nil, ErrExternalLoginExpired
	}
	return item, err
}

func (s *authService) CompleteExternalLogin(
	ctx context.Context,
	state, browser, code, redirect string,
	meta dto.RequestMeta,
) (string, string, error) {
	q := repositories.Use(s.db().WithContext(ctx))
	ch, err := challengeLookup(q, state, browser, false)
	if err != nil {
		return "", "", err
	}
	if err := consumeChallenge(q, ch.ID); err != nil {
		return ch.Entry, "", err
	}
	item, err := providerForChallenge(q, ch, false)
	if err != nil {
		return ch.Entry, "", err
	}
	provider, err := openLoginProvider(*item)
	if err != nil {
		return ch.Entry, "", err
	}
	if code == "" || len(code) > 4096 {
		return ch.Entry, "", externallogin.ErrIdentity
	}
	providerContext, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	identity, err := provider.Identity(providerContext, redirect, code)
	if err != nil {
		s.logExternalFailure(item.Provider, nil, "", "provider_identity", meta)
		return ch.Entry, "", err
	}
	token, err := s.newExternalChallenge(ctx, *item, ch.Entry, browser, identity)
	return ch.Entry, token, err
}

func (s *authService) ExchangeExternalLogin(
	ctx context.Context,
	token, browser, email, password string,
	meta dto.RequestMeta,
) (dto.LoginResponse, error) {
	var response dto.LoginResponse
	q := repositories.Use(s.db().WithContext(ctx))
	ch, err := challengeLookup(q, token, browser, true)
	if err != nil {
		return response, err
	}
	// Consume a binding attempt before password validation, including failed attempts.
	bind := email != "" || password != ""
	if bind {
		if err := consumeChallenge(q, ch.ID); err != nil {
			return response, err
		}
	}
	var method string
	var auditUser *string
	err = s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		item, err := providerForChallenge(q, ch, true)
		if err != nil {
			return err
		}
		method = item.Provider
		identityType := "userid"
		if item.Provider == externallogin.Feishu {
			identityType = "open_id"
		}
		ids := q.UserExternalIdentity
		identity, err := ids.Where(ids.OrganizationID.Eq(item.OrganizationID), ids.LoginProviderID.Eq(item.ID),
			ids.ExternalUserIDType.Eq(identityType),
			ids.ExternalUserID.Eq(ch.ExternalUserID)).
			First()
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		u := q.User
		query := u.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(u.OrganizationID.Eq(item.OrganizationID), u.UserType.Eq(string(enums.UserTypeUser)))
		if identity == nil {
			if !bind {
				return ErrExternalBindingRequired
			}
			query = query.Where(u.Email.Eq(strings.TrimSpace(email)))
		} else {
			if bind {
				return ErrExternalBindingConflict
			}
			query = query.Where(u.ID.Eq(identity.UserID))
		}
		user, err := query.First()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidCredentials
		}
		if err != nil {
			return err
		}
		auditUser = &user.ID
		service := s.withDB(tx)
		if !service.accountEnabledForEntry(*user, enums.UserTypeUser) {
			return ErrAccountDisabled
		}
		if identity == nil {
			if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
				return ErrInvalidCredentials
			}
			count, err := ids.Where(ids.LoginProviderID.Eq(item.ID), ids.UserID.Eq(user.ID)).Count()
			if err != nil {
				return err
			}
			if count != 0 {
				return ErrExternalBindingConflict
			}
			identity = &model.UserExternalIdentity{
				OrganizationID: item.OrganizationID, LoginProviderID: item.ID, UserID: user.ID,
				ExternalUserIDType: identityType, ExternalUserID: ch.ExternalUserID,
			}
			if err := ids.Create(identity); err != nil {
				return err
			}
		}
		if !bind {
			if err := consumeChallenge(q, ch.ID); err != nil {
				return err
			}
		}
		response, err = service.issueSession(
			ctx,
			user,
			meta,
			enums.UserTypeUser,
			method,
			&identity.ID,
		)
		return err
	})
	if err != nil && method != "" {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			s.logExternalFailure(method, auditUser, email, "invalid_credentials", meta)
		case errors.Is(err, ErrAccountDisabled):
			s.logExternalFailure(method, auditUser, "", "account_disabled", meta)
		}
	}
	return response, err
}

func (s *authService) logExternalFailure(
	method string,
	userID *string,
	account, reason string,
	meta dto.RequestMeta,
) {
	_ = s.query().LoginCredentialLog.Create(&model.LoginCredentialLog{
		Method: method, UserID: userID, Account: account, FailureReason: reason, ClientIP: meta.ClientIP, UserAgent: meta.UserAgent,
	})
}

func (s *authService) ExternalIdentities(
	ctx context.Context,
	orgID uint64,
	userID string,
) ([]string, error) {
	q := repositories.Use(s.db().WithContext(ctx))
	ids, p := q.UserExternalIdentity, q.OrganizationLoginProvider
	result := []string{}
	err := p.Select(p.Provider).Where(p.OrganizationID.Eq(orgID),
		p.Columns(p.ID).
			In(ids.Where(ids.OrganizationID.Eq(orgID), ids.UserID.Eq(userID)).Select(ids.LoginProviderID)),
	).
		Order(p.Provider).Scan(&result)
	return result, err
}

func (s *authService) UnbindExternalIdentity(
	ctx context.Context,
	orgID uint64,
	userID, kind string,
) error {
	return s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		p := q.OrganizationLoginProvider
		provider, err := p.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(p.OrganizationID.Eq(orgID), p.Provider.Eq(kind)).
			First()
		if err != nil {
			return err
		}
		ids := q.UserExternalIdentity
		identity, err := ids.Where(ids.OrganizationID.Eq(orgID), ids.LoginProviderID.Eq(provider.ID), ids.UserID.Eq(userID)).
			First()
		if err != nil {
			return err
		}
		sessions := q.LoginSession
		if _, err := sessions.Where(sessions.ExternalIdentityID.Eq(identity.ID), sessions.RevokedAt.IsNull()).Update(sessions.RevokedAt, time.Now()); err != nil {
			return err
		}
		ch := q.ExternalLoginChallenge
		if _, err := ch.Where(ch.LoginProviderID.Eq(provider.ID), ch.ExternalUserID.Eq(identity.ExternalUserID)).Delete(); err != nil {
			return err
		}
		_, err = ids.Where(ids.ID.Eq(identity.ID)).Delete()
		return err
	})
}
