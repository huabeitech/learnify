package services

import (
	"context"
	"strings"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
)

func (s *platformService) ListUsers(
	ctx context.Context,
	input dto.PlatformUserQuery,
) ([]*model.User, int64, error) {
	q := repositories.Use(sqls.DB())
	query := q.User.WithContext(ctx)
	if input.UserID != "" {
		query = query.Where(q.User.ID.Eq(input.UserID))
	}
	if input.OrganizationID != 0 {
		if _, err := s.Organization(ctx, input.OrganizationID); err != nil {
			return nil, 0, err
		}
		query = query.Where(q.User.OrganizationID.Eq(input.OrganizationID))
	}
	if input.UserType != "" {
		query = query.Where(q.User.UserType.Eq(string(input.UserType)))
	}
	if input.Status != 0 {
		query = query.Where(q.User.Status.Eq(int16(input.Status)))
	}
	if keyword := strings.TrimSpace(input.Keyword); keyword != "" {
		pattern := "%" + keyword + "%"
		query = query.Where(q.User.WithContext(ctx).Where(q.User.Username.Like(pattern)).
			Or(q.User.DisplayName.Like(pattern)).
			Or(q.User.Email.Like(pattern)).Or(q.User.Phone.Like(pattern)))
	}
	return query.Order(q.User.ID.Desc()).FindByPage(input.Offset(), input.PageSize)
}
