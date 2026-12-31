package dto

import "time"

type InvitationInput struct {
	DepartmentID uint64 `json:"departmentId"`
	Note         string `json:"note"`
	Days         int    `json:"days"`
	MaxUses      int    `json:"maxUses"`
}

type Invitation struct {
	InvitationInput
	ID        uint64     `json:"id"`
	Link      string     `json:"link,omitempty"`
	Joined    int        `json:"joined"`
	CreatedAt time.Time  `json:"createdAt"`
	CreatedBy string     `json:"createdBy"`
	ExpiresAt *time.Time `json:"expiresAt"`
	RevokedAt *time.Time `json:"revokedAt"`
}

type InvitationMember struct {
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	JoinedAt time.Time `json:"joinedAt"`
}

type InvitationOptions struct {
	Remaining int64 `json:"remaining"`
	MailReady bool  `json:"mailReady"`
}

type InvitationJoin struct {
	Token string `json:"token"`
	Registration
}

type InvitationPreview struct {
	OrganizationID uint64 `json:"organizationId"`
	Organization   string `json:"organization"`
	Department     string `json:"department"`
}
