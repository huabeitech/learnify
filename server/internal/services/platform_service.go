package services

import (
	"context"
	"strings"
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/enums"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
	"learnify/server/internal/tenant"

	"gorm.io/gorm"
)

var PlatformService = &platformService{}

type platformService struct{}

func (s *platformService) Organizations(
	ctx context.Context,
	page dto.PageQuery,
	keyword, status string,
) ([]*model.Organization, int64, error) {
	q := repositories.Use(sqls.DB())
	query := q.Organization.WithContext(ctx)
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		query = query.Where(
			q.Organization.WithContext(ctx).
				Where(q.Organization.Name.Like("%" + keyword + "%")).
				Or(q.Organization.Code.Like("%" + keyword + "%")),
		)
	}
	if status != "" {
		if status != "enabled" && status != "disabled" {
			return nil, 0, httpx.NewError(httpx.CodeInvalidParam, "单位状态错误")
		}
		query = query.Where(q.Organization.Enabled.Is(status == "enabled"))
	}
	return query.Order(q.Organization.ID.Desc()).FindByPage(page.Offset(), page.PageSize)
}

func (s *platformService) Organization(
	ctx context.Context,
	id uint64,
) (*model.Organization, error) {
	q := repositories.Use(sqls.DB())
	return q.Organization.WithContext(ctx).Where(q.Organization.ID.Eq(id)).First()
}
func (s *platformService) RenameOrganization(ctx context.Context, id uint64, name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 128 {
		return httpx.NewError(httpx.CodeInvalidParam, "租户名称不能为空且不能超过128字")
	}
	q := repositories.Use(sqls.DB())
	return affected(
		q.Organization.WithContext(ctx).
			Where(q.Organization.ID.Eq(id)).
			UpdateSimple(q.Organization.Name.Value(name)),
	)
}

func (s *platformService) SetOrganizationEnabled(
	ctx context.Context,
	id uint64,
	enabled bool,
) error {
	return sqls.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		q := repositories.Use(tx)
		if err := affected(q.Organization.Where(q.Organization.ID.Eq(id)).UpdateSimple(q.Organization.Enabled.Value(enabled))); err != nil {
			return err
		}
		if enabled {
			return nil
		}
		users, err := q.User.Where(q.User.OrganizationID.Eq(id)).
			Find()
		if err != nil {
			return err
		}
		ids := make([]string, 0, len(users))
		for _, user := range users {
			ids = append(ids, user.ID)
		}
		if len(ids) == 0 {
			return nil
		}
		_, err = q.LoginSession.Where(q.LoginSession.UserID.In(ids...), q.LoginSession.Entry.Eq(string(enums.UserTypeUser)), q.LoginSession.RevokedAt.IsNull()).
			UpdateSimple(q.LoginSession.RevokedAt.Value(time.Now()))
		return err
	})
}
func (s *platformService) Users(ctx context.Context, orgID uint64) ([]dto.UserResponse, error) {
	if _, err := s.Organization(ctx, orgID); err != nil {
		return nil, err
	}
	return UserService.WithContext(tenant.WithOrganization(ctx, orgID)).ListUsers()
}

func (s *platformService) ResetPassword(
	ctx context.Context,
	orgID uint64, userID string,
	password string,
) error {
	if err := validatePassword(password); err != nil {
		return httpx.NewError(httpx.CodeInvalidParam, "密码至少8位且包含字母与数字")
	}
	if _, err := s.Organization(ctx, orgID); err != nil {
		return err
	}
	err := UserService.WithContext(tenant.WithOrganization(ctx, orgID)).
		resetPassword(userID, password)
	return err
}
