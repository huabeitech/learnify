package model

import "time"

type OrganizationLoginProvider struct {
	ID             uint64 `gorm:"primaryKey;autoIncrement"`
	OrganizationID uint64 `gorm:"not null;uniqueIndex:uk_org_login_provider"`
	Provider       string `gorm:"type:varchar(16);not null;uniqueIndex:uk_org_login_provider"`
	Config         string `gorm:"type:text;not null"`
	Enabled        bool   `gorm:"not null;default:false"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type UserExternalIdentity struct {
	ID                 uint64 `gorm:"primaryKey;autoIncrement"`
	OrganizationID     uint64 `gorm:"not null;index"`
	LoginProviderID    uint64 `gorm:"not null;uniqueIndex:uk_external_identity;uniqueIndex:uk_external_identity_user"`
	UserID             string `gorm:"type:uuid;not null;uniqueIndex:uk_external_identity_user"`
	ExternalUserIDType string `gorm:"type:varchar(16);not null;uniqueIndex:uk_external_identity"`
	ExternalUserID     string `gorm:"type:varchar(255);not null;uniqueIndex:uk_external_identity"`
	CreatedAt          time.Time
}

// ExternalLoginChallenge holds a single-use, browser-bound authorization or exchange.
type ExternalLoginChallenge struct {
	ID              string    `gorm:"type:varchar(64);primaryKey"`
	BrowserHash     string    `gorm:"type:varchar(64);not null"`
	LoginProviderID uint64    `gorm:"not null"`
	ConfigHash      string    `gorm:"type:varchar(64);not null"`
	Entry           string    `gorm:"type:varchar(16);not null"`
	ExternalUserID  string    `gorm:"type:varchar(255);not null"`
	ExpiresAt       time.Time `gorm:"not null;index"`
}
