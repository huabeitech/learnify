package renders

import (
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/dto"
)

func Role(value model.Role) dto.RoleResponse {
	return dto.RoleResponse{
		ID:          value.ID,
		RoleType:    value.RoleType,
		Name:        value.Name,
		Description: value.Description,
		CreatedAt:   value.CreatedAt,
		UpdatedAt:   value.UpdatedAt,
	}
}

func Roles(values []model.Role) []dto.RoleResponse {
	result := make([]dto.RoleResponse, 0, len(values))
	for _, value := range values {
		result = append(result, Role(value))
	}
	return result
}

func Permissions(values []model.Permission) []dto.PermissionResponse {
	result := make([]dto.PermissionResponse, 0, len(values))
	for _, value := range values {
		definition, ok := constant.Permission(value.Code)
		if !ok {
			continue
		}
		result = append(
			result,
			dto.PermissionResponse{
				ModuleName:   definition.ModuleName,
				Dependencies: definition.Dependencies,
				Delegable:    definition.Delegable,
				ID:           value.ID,
				Code:         value.Code,
				Name:         value.Name,
				Module:       value.Module,
				Description:  value.Description,
				CreatedAt:    value.CreatedAt,
				UpdatedAt:    value.UpdatedAt,
			},
		)
	}
	return result
}
