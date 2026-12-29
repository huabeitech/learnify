package dto

import "time"

type PlatformOrganizationRequest struct {
	ActivationMode string            `json:"activationMode"`
	PlanID         uint64            `json:"planId"`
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
	PendingRequests int       `json:"pendingRequests,omitempty"`
	MailRecordID    uint64    `json:"mailRecordId,omitempty"`
	PlanName        string    `json:"planName"`
	MemberLimit     int64     `json:"memberLimit"`
	ServiceEnd      string    `json:"serviceEnd"`
	ServiceStatus   string    `json:"serviceStatus"`
	Admins          []string  `json:"admins"`
	Users           int64     `json:"users"`
	Courses         int64     `json:"courses"`
	Exams           int64     `json:"exams"`
	ID              uint64    `json:"id"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Enabled         bool      `json:"enabled"`
	CreatedAt       time.Time `json:"createdAt"`
}

type OrganizationOption struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
}

type PlatformOverview struct {
	Organizations int64 `json:"organizations"`
	Enabled       int64 `json:"enabled"`
	Users         int64 `json:"users"`
	Courses       int64 `json:"courses"`
	Exams         int64 `json:"exams"`
}

type PlatformOperationLog struct {
	ID             uint64    `json:"id"`
	OperatorID     string    `json:"operatorId"`
	OperatorName   string    `json:"operatorName"`
	OrganizationID uint64    `json:"organizationId"`
	Action         string    `json:"action"`
	Target         string    `json:"target"`
	Success        bool      `json:"success"`
	ClientIP       string    `json:"clientIp"`
	CreatedAt      time.Time `json:"createdAt"`
}
