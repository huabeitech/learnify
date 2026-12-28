package dto

import (
	"time"

	"learnify/server/internal/pkg/enums"
)

type AssignRolesRequest struct {
	ExpectedRoleIDs []uint64 `json:"expectedRoleIds"`
	RoleIDs         []uint64 `json:"roleIds"`
}

type SaveRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateRolePermissionsRequest struct {
	ExpectedPermissionCodes []string `json:"expectedPermissionCodes"`
	PermissionCodes         []string `json:"permissionCodes"`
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
