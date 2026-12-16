package renders

import (
	"context"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/repositories"
)

func PlatformOrganization(value *model.Organization) dto.PlatformOrganizationResponse {
	return dto.PlatformOrganizationResponse{
		ID:        value.ID,
		Code:      value.Code,
		Name:      value.Name,
		Enabled:   value.Enabled,
		CreatedAt: value.CreatedAt,
	}
}

func PlatformOrganizations(
	values []*model.Organization,
	total int64,
) dto.PageResult[dto.PlatformOrganizationResponse] {
	items := make([]dto.PlatformOrganizationResponse, 0, len(values))
	for _, value := range values {
		items = append(items, PlatformOrganization(value))
	}
	return dto.PageResult[dto.PlatformOrganizationResponse]{Items: items, Total: total}
}

// PlatformUsers resolves organization labels in one batch without tenant roles.
func PlatformUsers(
	ctx context.Context,
	values []*model.User,
	total int64,
) (dto.PageResult[dto.PlatformUserResponse], error) {
	result := dto.PageResult[dto.PlatformUserResponse]{
		Items: make([]dto.PlatformUserResponse, 0, len(values)),
		Total: total,
	}
	ids := make([]uint64, 0, len(values))
	for _, value := range values {
		if value.OrganizationID != nil {
			ids = append(ids, *value.OrganizationID)
		}
	}
	names := map[uint64]string{}
	if len(ids) > 0 {
		q := repositories.Use(sqls.DB())
		orgs, err := q.Organization.WithContext(ctx).Where(q.Organization.ID.In(ids...)).Find()
		if err != nil {
			return result, err
		}
		for _, org := range orgs {
			names[org.ID] = org.Name
		}
	}
	for _, value := range values {
		name := ""
		if value.OrganizationID != nil {
			name = names[*value.OrganizationID]
		}
		result.Items = append(result.Items, dto.PlatformUserResponse{
			ID: value.ID, Username: value.Username, DisplayName: value.DisplayName,
			Email: value.Email, Phone: value.Phone, UserType: value.UserType,
			OrganizationID: value.OrganizationID, OrganizationName: name, Status: value.Status,
			LastLoginAt: value.LastLoginAt, CreatedAt: value.CreatedAt,
		})
	}
	return result, nil
}
