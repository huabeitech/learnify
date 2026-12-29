package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"learnify/server/internal/config"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gen"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountDisabled    = errors.New("account disabled")
	ErrEntryForbidden     = errors.New("account cannot access this entry")
	ErrUnauthorized       = errors.New("unauthorized")
)

var AuthService = &authService{}

type authService struct{ accountScope }

func (s *authService) WithContext(ctx context.Context) *authService {
	return s.withDB(tenant.DB(s.db(), ctx))
}

func (s *authService) withDB(db *gorm.DB) *authService {
	return &authService{accountScope{database: db}}
}

// LoginByEmail authenticates an email for the requested entry type.
func (s *authService) LoginByEmail(
	ctx context.Context,
	email, password string,
	meta dto.RequestMeta,
	userType enums.UserType,
) (dto.LoginResponse, error) {
	return s.loginWithAccount(ctx, email, password, meta, userType, true)
}

func (s *authService) Login(
	ctx context.Context,
	account, password string,
	meta dto.RequestMeta,
	userType enums.UserType,
) (dto.LoginResponse, error) {
	return s.loginWithAccount(ctx, account, password, meta, userType, false)
}

func (s *authService) loginWithAccount(
	ctx context.Context,
	account, password string,
	meta dto.RequestMeta,
	userType enums.UserType,
	byEmail bool,
) (dto.LoginResponse, error) {
	if !enums.IsValidUserType(string(userType)) {
		return dto.LoginResponse{}, ErrInvalidCredentials
	}
	account = strings.TrimSpace(account)
	q := s.query()
	entry := userEntryConditions(q, userType)
	match := q.User.Username.Eq(account)
	if byEmail {
		match = q.User.Email.Eq(account)
	}
	user, err := q.User.Where(match).Where(entry...).First()
	// Resolve a username first, even when it looks like an email address.
	// Never retry another identity after a status or password failure.
	if !byEmail && strings.Contains(account, "@") && errors.Is(err, gorm.ErrRecordNotFound) {
		user, err = q.User.Where(q.User.Email.Eq(account)).Where(entry...).First()
	}
	if userType == enums.UserTypeAdmin {
		l := q.LoginCredentialLog
		attempts := l.Where(l.Account.Eq(account))
		// Username and email attempts share the same limit for a matched administrator.
		if err == nil {
			attempts = attempts.Or(l.UserID.Eq(user.ID))
		}
		failures, e := l.Where(attempts, l.Success.Is(false), l.CreatedAt.Gt(time.Now().Add(-time.Minute))).
			Count()
		if e != nil {
			return dto.LoginResponse{}, e
		}
		if failures >= 8 {
			return dto.LoginResponse{}, httpx.NewError(httpx.CodeTooManyRequests, "尝试次数过多，请一分钟后重试")
		}
	}
	if err != nil {
		s.logCredential(nil, account, false, constant.CredentialFailureInvalidCredentials, meta)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.LoginResponse{}, ErrInvalidCredentials
		}
		return dto.LoginResponse{}, err
	}
	if !s.accountEnabledForEntry(*user, userType) {
		s.logCredential(&user.ID, account, false, constant.CredentialFailureAccountDisabled, meta)
		return dto.LoginResponse{}, ErrAccountDisabled
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		s.logCredential(
			&user.ID,
			account,
			false,
			constant.CredentialFailureInvalidCredentials,
			meta,
		)
		return dto.LoginResponse{}, ErrInvalidCredentials
	}

	return s.issueSession(ctx, user, meta, userType, "password", nil)
}

func (s *authService) issueSession(
	ctx context.Context,
	user *model.User,
	meta dto.RequestMeta,
	userType enums.UserType,
	method string,
	externalIdentityID *uint64,
) (dto.LoginResponse, error) {
	token, err := newToken()
	if err != nil {
		return dto.LoginResponse{}, err
	}
	now := time.Now()
	expiresAt := now.Add(config.Current().SessionTTL())
	err = s.db().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		session := model.LoginSession{Entry: string(userType),
			ExternalIdentityID: externalIdentityID, UserID: user.ID, TokenHash: hashToken(token), UserAgent: meta.UserAgent,
			ClientIP: meta.ClientIP, ExpiresAt: expiresAt,
		}
		if err := q.LoginSession.Create(&session); err != nil {
			return err
		}
		if _, err := q.User.Where(q.User.ID.Eq(user.ID)).Update(q.User.LastLoginAt, now); err != nil {
			return err
		}
		return q.LoginCredentialLog.Create(
			&model.LoginCredentialLog{
				UserID:    &user.ID,
				Account:   user.Username,
				Method:    method,
				Success:   true,
				ClientIP:  meta.ClientIP,
				UserAgent: meta.UserAgent,
				CreatedAt: now,
			},
		)
	})
	if err != nil {
		return dto.LoginResponse{}, err
	}
	user.LastLoginAt = &now
	detail, err := s.userDetailForEntry(*user, userType)
	if err != nil {
		return dto.LoginResponse{}, err
	}
	return dto.LoginResponse{AccessToken: token, ExpiresAt: expiresAt, User: detail}, nil
}

// CurrentUser renders permissions for the requested entry without mutating service scope.
func (s *authService) CurrentUser(
	token string,
	entry enums.UserType,
) (dto.UserResponse, *model.LoginSession, error) {
	q := s.query()
	session, err := q.LoginSession.Where(q.LoginSession.TokenHash.Eq(hashToken(token)), q.LoginSession.RevokedAt.IsNull(), q.LoginSession.ExpiresAt.Gt(time.Now())).
		First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.UserResponse{}, nil, ErrUnauthorized
		}
		return dto.UserResponse{}, nil, err
	}
	if session.Entry == "" || entry == enums.UserTypeAdmin && session.ExternalIdentityID != nil {
		return dto.UserResponse{}, nil, ErrUnauthorized
	}
	user, err := q.User.Where(q.User.ID.Eq(session.UserID)).First()
	if err != nil || !accountEnabled(*user) {
		return dto.UserResponse{}, nil, ErrUnauthorized
	}
	// 普通账号始终依赖组织状态，双身份管理员仅在组织入口检查组织。
	var org *model.Organization
	if user.UserType == enums.UserTypeUser ||
		(entry == enums.UserTypeUser && user.TenantID() != 0) {
		org = s.enabledOrganization(user.TenantID())
		if org == nil {
			return dto.UserResponse{}, nil, ErrUnauthorized
		}
	}
	if session.Entry != string(entry) ||
		(entry == enums.UserTypeAdmin && user.UserType != enums.UserTypeAdmin) ||
		(entry == enums.UserTypeUser && org == nil) {
		return dto.UserResponse{}, nil, ErrEntryForbidden
	}
	if entry == enums.UserTypeUser {
		scoped := organizationUserQuery(s.db(), *user)
		detail, err := organizationUserDetail(scoped, *user, org.Name, true)
		return detail, session, err
	}
	detail, err := s.userDetailForEntry(*user, entry)
	return detail, session, err
}

func (s *authService) Logout(sessionID uint64) error {
	now := time.Now()
	q := s.query()
	_, err := q.LoginSession.Where(q.LoginSession.ID.Eq(sessionID), q.LoginSession.RevokedAt.IsNull()).
		Update(q.LoginSession.RevokedAt, now)
	return err
}

func (s *authService) logCredential(
	userID *string,
	account string,
	success bool,
	failureReason string,
	meta dto.RequestMeta,
) {
	_ = s.query().LoginCredentialLog.Create(
		&model.LoginCredentialLog{
			UserID:        userID,
			Account:       account,
			Success:       success,
			FailureReason: failureReason,
			ClientIP:      meta.ClientIP,
			UserAgent:     meta.UserAgent,
			CreatedAt:     time.Now(),
		},
	)
}

func newToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func hashToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return fmt.Sprintf("%x", digest[:])
}

func (s *authService) enabledOrganization(id uint64) *model.Organization {
	if id == 0 {
		return nil
	}
	q := s.query()
	org, err := q.Organization.Where(q.Organization.ID.Eq(id), q.Organization.Enabled.Is(true)).
		First()
	if err != nil {
		return nil
	}
	return org
}

func accountEnabled(user model.User) bool {
	if user.Status != constant.UserStatusEnabled {
		return false
	}
	switch user.UserType {
	case enums.UserTypeAdmin:
		return user.OrganizationID == nil || user.TenantID() > 0
	case enums.UserTypeUser:
		return user.TenantID() > 0
	default:
		return false
	}
}

// userEntryConditions separates platform privilege from tenant membership.
func userEntryConditions(q *repositories.Query, entry enums.UserType) []gen.Condition {
	if entry == enums.UserTypeAdmin {
		return []gen.Condition{q.User.UserType.Eq(string(enums.UserTypeAdmin))}
	}
	return []gen.Condition{
		q.User.UserType.In(string(enums.UserTypeUser), string(enums.UserTypeAdmin)),
		q.User.OrganizationID.Gt(0),
	}
}

func (s *authService) accountEnabledForEntry(user model.User, entry enums.UserType) bool {
	if !accountEnabled(user) {
		return false
	}
	if entry == enums.UserTypeAdmin {
		return user.UserType == enums.UserTypeAdmin
	}
	return s.enabledOrganization(user.TenantID()) != nil
}

func (s *authService) userDetailForEntry(
	user model.User,
	entry enums.UserType,
) (dto.UserResponse, error) {
	if entry == enums.UserTypeAdmin && user.UserType == enums.UserTypeAdmin {
		// Platform responses do not load tenant roles or inject a tenant scope.
		user.OrganizationID = nil
	}
	return userDetail(s.db(), user, true)
}
