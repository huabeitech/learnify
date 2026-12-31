package renders

import (
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/dto"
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

func PlatformUsers(
	values []*model.User,
	names map[uint64]string,
	total int64,
) dto.PageResult[dto.PlatformUserResponse] {
	items := make([]dto.PlatformUserResponse, 0, len(values))
	for _, value := range values {
		name := ""
		if value.OrganizationID != nil {
			name = names[*value.OrganizationID]
		}
		items = append(items, dto.PlatformUserResponse{
			ID: value.ID, Username: value.UsernameText(), DisplayName: value.DisplayName,
			Email: value.Email, Phone: value.Phone, UserType: value.UserType,
			OrganizationID: value.OrganizationID, OrganizationName: name, Status: value.Status,
			LastLoginAt: value.LastLoginAt, CreatedAt: value.CreatedAt,
		})
	}
	return dto.NewPageResult(items, total)
}
