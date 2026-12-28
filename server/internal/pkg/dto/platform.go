package dto

import "time"

type PlatformOrganizationRequest struct {
	ActivationMode string            `json:"activationMode"`
	PlanID         uint64            `json:"planId"`
	Code           string            `json:"code"`
	Name           string            `json:"name"`
	Admin          CreateUserRequest `json:"admin"`
}
type PlatformOrganizationUpdate struct {
	Name string `json:"name"`
}
type PlatformOrganizationStatus struct {
	Enabled *bool `json:"enabled"`
}
type PlatformOrganizationResponse struct {
	MailRecordID  uint64    `json:"mailRecordId,omitempty"`
	PlanName      string    `json:"planName"`
	MemberLimit   int64     `json:"memberLimit"`
	ServiceEnd    string    `json:"serviceEnd"`
	ServiceStatus string    `json:"serviceStatus"`
	Admins        []string  `json:"admins"`
	Users         int64     `json:"users"`
	Courses       int64     `json:"courses"`
	Exams         int64     `json:"exams"`
	ID            uint64    `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Enabled       bool      `json:"enabled"`
	CreatedAt     time.Time `json:"createdAt"`
}

type OrganizationOption struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}
