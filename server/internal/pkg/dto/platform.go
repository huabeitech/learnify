package dto

import "time"

type PlatformOrganizationRequest struct {
	Code  string            `json:"code"`
	Name  string            `json:"name"`
	Admin CreateUserRequest `json:"admin"`
}
type PlatformOrganizationUpdate struct {
	Name string `json:"name"`
}
type PlatformOrganizationStatus struct {
	Enabled *bool `json:"enabled"`
}
type PlatformOrganizationResponse struct {
	ID        uint64    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
}
