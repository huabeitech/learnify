package services

import (
	"context"
	"strings"

	"learnify/server/internal/config"
	"learnify/server/internal/entitlement"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type registrationService struct{}

var RegistrationService = &registrationService{}

func registrationUsername() string {
	return "user_" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
}

func onboardingTarget(raw string, invitationID uint64) (emailTarget, error) {
	purpose := enums.EmailVerificationPurposeRegister
	if invitationID != 0 {
		purpose = enums.EmailVerificationPurposeInvitation
	} else if !config.Current().CloudRegistration {
		return emailTarget{}, invalid("当前站点未开放自助注册")
	}
	email, err := validatedEmail(strings.ToLower(raw))
	return emailTarget{purpose: purpose, email: email, invitationID: invitationID}, err
}

func (*registrationService) SendCode(ctx context.Context, raw, ip string) error {
	target, err := onboardingTarget(raw, 0)
	if err != nil {
		return err
	}
	return EmailVerificationService.Send(sqls.DB().WithContext(ctx), target, ip)
}

// 邮箱所有权验证通过后才返回账号状态。登录时用户名优先，需同时检查两个字段。
func registrationAccount(tx *gorm.DB, email string, orgID uint64) (dto.RegistrationProof, error) {
	u, err := emailLoginAccount(tx, email)
	if err != nil || u == nil {
		return dto.RegistrationProof{}, err
	}
	return dto.RegistrationProof{
		Existing:          true,
		SameOrganization:  orgID != 0 && u.OrganizationID != nil && *u.OrganizationID == orgID,
		Disabled:          orgID != 0 && u.Status == constant.UserStatusDisabled,
		PendingActivation: u.Status == constant.UserStatusPendingActivation,
	}, nil
}

func (*registrationService) Verify(
	ctx context.Context,
	in dto.Registration,
) (dto.RegistrationProof, error) {
	return verifyOnboarding(ctx, in, 0, 0)
}

func verifyOnboarding(
	ctx context.Context,
	in dto.Registration,
	invitationID, orgID uint64,
) (dto.RegistrationProof, error) {
	var out dto.RegistrationProof
	target, err := onboardingTarget(in.Email, invitationID)
	if err != nil {
		return out, err
	}
	ticket, err := EmailVerificationService.Verify(
		sqls.DB().WithContext(ctx),
		target,
		in.Code,
		func(tx *gorm.DB) (bool, error) {
			account, e := registrationAccount(tx, target.email, orgID)
			out = account
			return !account.Existing, e
		},
	)
	if err != nil {
		return dto.RegistrationProof{}, err
	}
	out.Ticket = ticket
	return out, nil
}

func consumeOnboarding(tx *gorm.DB, target emailTarget, ticket string) error {
	if err := EmailVerificationService.Consume(tx, target, ticket); err != nil {
		return err
	}
	match, err := emailLoginAccount(tx, target.email)
	if err != nil {
		return err
	}
	if match != nil {
		return conflict("此邮箱已注册，请直接登录")
	}
	return nil
}

func cloudPlan(tx *gorm.DB, edition enums.PlanEdition) (entitlement.Service, error) {
	p := repositories.Use(tx).Plan
	row, err := p.Clauses(clause.Locking{Strength: "SHARE"}).
		Where(p.Code.Eq(string(edition))).
		First()
	if err != nil {
		return entitlement.Service{}, err
	}
	service, err := entitlement.FromPlan(tx, row.ID, entitlement.Today())
	if err != nil || service.Edition != edition || row.ID == 0 {
		return service, invalid("当前套餐暂不可用")
	}
	return service, nil
}

func (*registrationService) Complete(
	ctx context.Context,
	in dto.Registration,
	meta dto.RequestMeta,
) (dto.LoginResponse, error) {
	var out dto.LoginResponse
	target, err := onboardingTarget(in.Email, 0)
	if err != nil {
		return out, err
	}
	err = sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if e := consumeOnboarding(tx, target, in.Ticket); e != nil {
			return e
		}
		free, e := cloudPlan(tx, enums.PlanEditionFree)
		if e != nil {
			return e
		}
		input := dto.PlatformOrganizationRequest{
			Name:           in.Name,
			PlanID:         free.PlanID,
			ActivationMode: "password",
			Admin: dto.CreateUserRequest{
				Username:    registrationUsername(),
				Email:       target.email,
				Password:    in.Password,
				DisplayName: "组织管理员",
			},
		}
		org, _, e := OrganizationService.provision(tx, ctx, input, dto.UserResponse{}, "")
		if e != nil {
			return e
		}
		user, e := q.User.Where(q.User.OrganizationID.Eq(org.ID), q.User.Username.Eq(input.Admin.Username)).
			First()
		if e != nil {
			return e
		}
		out, e = AuthService.withDB(tx).
			issueSession(ctx, user, meta, enums.UserTypeUser, "password", nil)
		if e != nil {
			return e
		}
		return nil
	})
	return out, err
}
