package services

import (
	"context"
	"errors"
	"learnify/server/internal/config"
	mailer "learnify/server/internal/mail"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services/entitlement"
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
	admin dto.CreateUserRequest, plans ...uint64,
) (*model.Organization, error) {
	input := dto.PlatformOrganizationRequest{Code: code, Name: name, Admin: admin}
	if len(plans) > 0 {
		input.PlanID = plans[0]
	}
	org, _, err := s.Provision(ctx, input, dto.UserResponse{})
	return org, err
}

func (s *organizationService) Provision(
	ctx context.Context,
	input dto.PlatformOrganizationRequest,
	actor dto.UserResponse,
) (*model.Organization, uint64, error) {
	var recordID uint64
	code, name, admin := input.Code, input.Name, input.Admin
	if sqls.DB() == nil {
		return nil, 0, errors.New("database is not configured")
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
			return nil, 0, httpx.NewError(httpx.CodeInvalidParam, "管理员邮箱格式错误")
		}
	}
	if strings.ContainsFunc(admin.Username, unicode.IsSpace) ||
		len([]rune(admin.DisplayName)) > 64 ||
		len([]rune(admin.Phone)) > 32 {
		return nil, 0, httpx.NewError(httpx.CodeInvalidParam, "请检查用户名、姓名和手机号")
	}
	if !organizationCodePattern.MatchString(code) || len(code) > 64 || name == "" ||
		len([]rune(name)) > 128 ||
		admin.Username == "" ||
		len([]rune(admin.Username)) > 64 ||
		len(admin.Email) > 128 {
		return nil, 0, httpx.NewError(httpx.CodeInvalidParam, "请检查组织名称、编码及管理员用户名")
	}
	byMail := input.ActivationMode == "email"
	if byMail {
		if admin.Email == "" || admin.Password != "" {
			return nil, 0, entitlement.Invalid("邮件激活需要管理员邮箱且不能指定密码")
		}
		if e := mailer.Validate(config.Current()); e != nil {
			return nil, 0, e
		}
		secret, e := newToken()
		if e != nil {
			return nil, 0, e
		}
		admin.Password = secret
	} else if input.ActivationMode != "" && input.ActivationMode != "password" {
		return nil, 0, entitlement.Invalid("账号开通方式错误")
	} else if err := validatePassword(admin.Password); err != nil {
		return nil, 0, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(admin.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, 0, err
	}
	org := &model.Organization{Code: code, Name: name, Enabled: true}
	err = sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if err := q.Organization.Create(org); err != nil {
			return err
		}
		plan := input.PlanID
		if e := entitlement.Provision(tx, org.ID, plan); e != nil {
			return e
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
		if byMail {
			user.MustChangePassword = false
			user.Status = constant.UserStatusPendingActivation
			user.PasswordChangedAt = nil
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
		if err := q.UserRole.Create(&model.UserRole{UserID: user.ID, RoleID: role.ID}); err != nil {
			return err
		}
		if byMail {
			a := &model.AccountActivation{
				OrganizationID: org.ID,
				UserID:         user.ID,
				Email:          *user.Email,
			}
			var e error
			recordID, e = issueActivation(tx, org, user, a, actor)
			return e
		}
		return nil
	})
	return org, recordID, err
}
