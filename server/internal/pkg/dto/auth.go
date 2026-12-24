package dto

import (
	"time"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"
)

// RequestMeta carries request metadata needed for credential audit logging.
type RequestMeta struct {
	ClientIP  string
	UserAgent string
}

type LoginRequest struct {
	Account  string `json:"account"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type CreateUserRequest struct {
	MustChangePassword bool    `json:"-"`
	DepartmentID       *uint64 `json:"departmentId"`
	Username           string  `json:"username"`
	Password           string  `json:"password"`
	Email              string  `json:"email"`
	Phone              string  `json:"phone"`
	DisplayName        string  `json:"displayName"`
}

type UserEditSnapshot struct {
	DepartmentID uint64 `json:"departmentId"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	DisplayName  string `json:"displayName"`
}

type UpdateUserRequest struct {
	Expected     *UserEditSnapshot `json:"expected"`
	DepartmentID *uint64           `json:"departmentId"`
	Email        string            `json:"email"`
	Phone        string            `json:"phone"`
	DisplayName  string            `json:"displayName"`
}

type UpdateUserStatusRequest struct {
	Status constant.UserStatus `json:"status"`
}

type ResetPasswordRequest struct {
	Password string `json:"password"`
}

type AssignRolesRequest struct {
	ExpectedRoleIDs []uint64 `json:"expectedRoleIds"`
	RoleIDs         []uint64 `json:"roleIds"`
}

type CreateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateRolePermissionsRequest struct {
	ExpectedPermissionCodes []string `json:"expectedPermissionCodes"`
	PermissionCodes         []string `json:"permissionCodes"`
}

type UserResponse struct {
	DepartmentName     string              `json:"departmentName,omitempty"`
	MustChangePassword bool                `json:"mustChangePassword,omitempty"`
	OrganizationName   string              `json:"organizationName,omitempty"`
	DepartmentID       *uint64             `json:"departmentId"`
	UserType           enums.UserType      `json:"userType"`
	OrganizationID     *uint64             `json:"organizationId"`
	RoleNames          []string            `json:"roleNames"`
	Manageable         bool                `json:"manageable"`
	ID                 string              `json:"id"`
	Username           string              `json:"username"`
	Email              *string             `json:"email"`
	Phone              string              `json:"phone"`
	DisplayName        string              `json:"displayName"`
	AvatarURL          string              `json:"avatarUrl"`
	Status             constant.UserStatus `json:"status"`
	LastLoginAt        *time.Time          `json:"lastLoginAt"`
	RoleIDs            []uint64            `json:"roleIds"`
	IsOrgAdmin         bool                `json:"isOrgAdmin"`
	Permissions        []string            `json:"permissions"`
	CreatedAt          time.Time           `json:"createdAt"`
}

type LoginResponse struct {
	AccessToken string       `json:"accessToken"`
	ExpiresAt   time.Time    `json:"expiresAt"`
	User        UserResponse `json:"user"`
}

type RoleResponse struct {
	ID          uint64         `json:"id"`
	RoleType    enums.RoleType `json:"roleType"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}

type PermissionResponse struct {
	ModuleName   string    `json:"moduleName"`
	Dependencies []string  `json:"dependencies"`
	Delegable    bool      `json:"delegable"`
	ID           uint64    `json:"id"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Module       string    `json:"module"`
	Description  string    `json:"description"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type RolePermissionsResponse struct {
	PermissionCodes []string `json:"permissionCodes"`
}

func RolesFromModels(values []model.Role) []RoleResponse {
	result := make([]RoleResponse, 0, len(values))
	for _, value := range values {
		result = append(
			result,
			RoleResponse{
				ID:          value.ID,
				RoleType:    value.RoleType,
				Name:        value.Name,
				Description: value.Description,
				CreatedAt:   value.CreatedAt,
				UpdatedAt:   value.UpdatedAt,
			},
		)
	}
	return result
}

func PermissionsFromModels(values []model.Permission) []PermissionResponse {
	result := make([]PermissionResponse, 0, len(values))
	for _, value := range values {
		definition, ok := constant.Permission(value.Code)
		if !ok {
			continue
		}
		result = append(
			result,
			PermissionResponse{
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

// UpdateProfileRequest contains only self-service editable fields.
type UpdateProfileRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
}
