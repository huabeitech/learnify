package dto

import (
	"time"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"
)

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

// UpdateProfileRequest contains only self-service editable fields.
type UpdateProfileRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
}
