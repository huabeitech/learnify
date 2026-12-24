package services

import (
	"context"
	"errors"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var OrganizationService = &organizationService{}

var organizationCodePattern = regexp.MustCompile(`^[a-z0-9_-]+$`)

type organizationService struct{}

// Create provisions a tenant and its first administrator atomically. This is
// an operator-only entry point; no tenant-facing HTTP route exposes it.
func (s *organizationService) Create(
	ctx context.Context,
	code, name string,
	admin dto.CreateUserRequest,
) (*model.Organization, error) {
	if sqls.DB() == nil {
		return nil, errors.New("database is not configured")
	}
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	admin.Username = strings.TrimSpace(admin.Username)
	admin.Email = strings.TrimSpace(admin.Email)
	admin.DisplayName = strings.TrimSpace(admin.DisplayName)
	admin.Phone = strings.TrimSpace(admin.Phone)
	if admin.Email != "" {
		addr, e := mail.ParseAddress(admin.Email)
		if e != nil || addr.Address != admin.Email {
			return nil, httpx.NewError(httpx.CodeInvalidParam, "管理员邮箱格式错误")
		}
	}
	if strings.ContainsFunc(admin.Username, unicode.IsSpace) ||
		len([]rune(admin.DisplayName)) > 64 ||
		len([]rune(admin.Phone)) > 32 {
		return nil, httpx.NewError(httpx.CodeInvalidParam, "请检查用户名、姓名和手机号")
	}
	if !organizationCodePattern.MatchString(code) || len(code) > 64 || name == "" ||
		len([]rune(name)) > 128 ||
		admin.Username == "" ||
		len([]rune(admin.Username)) > 64 ||
		len(admin.Email) > 128 {
		return nil, httpx.NewError(httpx.CodeInvalidParam, "请检查组织名称、编码及管理员用户名")
	}
	if err := validatePassword(admin.Password); err != nil {
		return nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	org := &model.Organization{Code: code, Name: name, Enabled: true}
	err = sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if err := q.Organization.Create(org); err != nil {
			return err
		}
		q = repositories.Use(tenant.DB(tx, tenant.WithOrganization(ctx, org.ID)))
		now := time.Now()
		user := &model.User{
			Username: admin.Username, MustChangePassword: admin.MustChangePassword,
			DisplayName:       admin.DisplayName,
			PasswordHash:      string(hash),
			Status:            constant.UserStatusEnabled,
			PasswordChangedAt: &now,
			Phone:             admin.Phone,
		}
		if user.DisplayName == "" {
			user.DisplayName = user.Username
		}
		if admin.Email != "" {
			user.Email = &admin.Email
		}
		if err := q.User.Create(user); err != nil {
			return err
		}
		role := &model.Role{
			RoleType:    enums.RoleTypeOrgAdmin,
			Name:        constant.RoleSuperAdminName,
			Description: constant.RoleSuperAdminDescription,
		}
		if err := q.Role.Create(role); err != nil {
			return err
		}
		return q.UserRole.Create(&model.UserRole{UserID: user.ID, RoleID: role.ID})
	})
	return org, err
}

func (s *organizationService) EachEnabled(
	ctx context.Context,
	fn func(context.Context) error,
) error {
	q := repositories.Use(sqls.DB())
	orgs, err := q.Organization.WithContext(ctx).Where(q.Organization.Enabled.Is(true)).Find()
	if err != nil {
		return err
	}
	var errs []error
	for _, org := range orgs {
		if err := fn(tenant.WithOrganization(ctx, org.ID)); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
func (s *organizationService) Enabled(id uint64) bool {
	q := repositories.Use(sqls.DB())
	_, err := q.Organization.Where(q.Organization.ID.Eq(id), q.Organization.Enabled.Is(true)).
		First()
	return id != 0 && err == nil
}
