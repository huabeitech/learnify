package model

import "time"

type OrganizationLoginProvider struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement"`                                    // 登录配置ID
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_org_login_provider"`                  // 所属单位ID
	Provider       string    `gorm:"type:varchar(16);not null;uniqueIndex:uk_org_login_provider"` // 登录服务商
	Config         string    `gorm:"type:text;not null"`                                          // 服务商配置
	Enabled        bool      `gorm:"not null;default:false"`                                      // 是否启用
	CreatedAt      time.Time // 创建时间
	UpdatedAt      time.Time // 更新时间
}

type UserExternalIdentity struct {
	ID                 uint64    `gorm:"primaryKey;autoIncrement"`                                                        // 外部身份记录ID
	OrganizationID     uint64    `gorm:"not null;index"`                                                                  // 所属单位ID
	LoginProviderID    uint64    `gorm:"not null;uniqueIndex:uk_external_identity;uniqueIndex:uk_external_identity_user"` // 登录配置ID
	UserID             string    `gorm:"type:uuid;not null;uniqueIndex:uk_external_identity_user"`                        // 本地用户ID
	ExternalUserIDType string    `gorm:"type:varchar(16);not null;uniqueIndex:uk_external_identity"`                      // 外部用户标识类型
	ExternalUserID     string    `gorm:"type:varchar(255);not null;uniqueIndex:uk_external_identity"`                     // 外部用户标识
	CreatedAt          time.Time // 创建时间
}

// ExternalLoginChallenge holds a single-use, browser-bound authorization or exchange.
type ExternalLoginChallenge struct {
	ID              string    `gorm:"type:varchar(64);primaryKey"` // 登录挑战ID
	BrowserHash     string    `gorm:"type:varchar(64);not null"`   // 浏览器标识哈希
	LoginProviderID uint64    `gorm:"not null"`                    // 登录配置ID
	ConfigHash      string    `gorm:"type:varchar(64);not null"`   // 登录配置哈希
	Entry           string    `gorm:"type:varchar(16);not null"`   // 登录入口
	ExternalUserID  string    `gorm:"type:varchar(255);not null"`  // 外部用户标识
	ExpiresAt       time.Time `gorm:"not null;index"`              // 挑战过期时间
}
