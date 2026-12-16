package dto

import (
	"time"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"
)

// PlatformUserQuery is the validated cross-organization user search scope.
type PlatformUserQuery struct {
	PageQuery
	UserID         string
	OrganizationID uint64
	UserType       enums.UserType
	Status         constant.UserStatus
	Keyword        string
}

type PlatformUserResponse struct {
	ID               string              `json:"id"`
	Username         string              `json:"username"`
	DisplayName      string              `json:"displayName"`
	Email            *string             `json:"email"`
	Phone            string              `json:"phone"`
	UserType         enums.UserType      `json:"userType"`
	OrganizationID   *uint64             `json:"organizationId"`
	OrganizationName string              `json:"organizationName"`
	Status           constant.UserStatus `json:"status"`
	LastLoginAt      *time.Time          `json:"lastLoginAt"`
	CreatedAt        time.Time           `json:"createdAt"`
}
