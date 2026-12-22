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
	Admins    []string  `json:"admins"`
	Users     int64     `json:"users"`
	Courses   int64     `json:"courses"`
	Exams     int64     `json:"exams"`
	ID        uint64    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"createdAt"`
}

type OrganizationOption struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}
