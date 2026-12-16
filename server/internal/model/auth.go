package model

import (
	"time"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"

	"gorm.io/gorm"
)

// User 表示系统用户实体。
type User struct {
	ID                string              `gorm:"type:uuid;primaryKey"`
	OrganizationID    *uint64             `gorm:"index;check:ck_user_identity_v2,(user_type='user' AND coalesce(organization_id,0)>0) OR (user_type='admin' AND (organization_id IS NULL OR organization_id>0))"` // 普通用户必须绑定租户；平台管理员可选绑定一个租户。
	DepartmentID      *uint64             `gorm:"index"`
	UserType          enums.UserType      `gorm:"type:varchar(16);not null;default:user;index"`
	Username          string              `gorm:"type:varchar(64);not null;uniqueIndex:uk_user_username"` // Username 表示登录用户名
	Email             *string             `gorm:"type:varchar(128);uniqueIndex:uk_user_email"`            // Email 表示用户邮箱
	Phone             string              `gorm:"type:varchar(32);index:idx_user_phone"`                  // Phone 表示用户手机号
	DisplayName       string              `gorm:"type:varchar(128);not null;default:''"`                  // DisplayName 表示展示名称
	PasswordHash      string              `gorm:"type:varchar(255);not null"`                             // PasswordHash 表示加密后的密码
	AvatarURL         string              `gorm:"type:varchar(512);not null;default:''"`                  // AvatarURL 表示用户头像链接
	AvatarStorageType string              `gorm:"not null;default:''"`
	AvatarObjectKey   string              `gorm:"not null;default:''"`
	Status            constant.UserStatus `gorm:"not null;default:1;index:idx_user_status"` // Status 表示用户状态（1启用、2停用）
	LastLoginAt       *time.Time          // LastLoginAt 表示最近登录时间
	PasswordChangedAt *time.Time          // PasswordChangedAt 表示密码最近变更时间
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// Role 表示单位内的内置或自定义角色。
type Role struct {
	OrganizationID uint64         `gorm:"not null;index;uniqueIndex:uk_role_org_admin,where:role_type = 'org_admin'"` // OrganizationID 表示所属租户，创建后不可修改。
	ID             uint64         `gorm:"primaryKey;autoIncrement"`
	RoleType       enums.RoleType `gorm:"type:varchar(32);not null;default:custom"`
	Name           string         `gorm:"type:varchar(128);not null"` // Name 表示角色名称
	Description    string         `gorm:"type:text"`                  // Description 表示角色说明
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// Permission 表示权限实体。
type Permission struct {
	ID          uint64 `gorm:"primaryKey;autoIncrement"`
	Code        string `gorm:"type:varchar(128);not null;uniqueIndex:uk_permission_code"` // Code 表示权限编码
	Name        string `gorm:"type:varchar(128);not null"`                                // Name 表示权限名称
	Module      string `gorm:"type:varchar(64);not null;index:idx_permission_module"`     // Module 表示所属模块
	Description string `gorm:"type:text"`                                                 // Description 表示权限说明
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// UserRole 表示用户与角色的关联实体。
type UserRole struct {
	OrganizationID uint64 `gorm:"not null;index"` // OrganizationID 表示所属租户，创建后不可修改。
	ID             uint64 `gorm:"primaryKey;autoIncrement"`
	UserID         string `gorm:"type:uuid;not null;uniqueIndex:uk_user_role_user_role;index:idx_user_role_user"` // UserID 表示用户 ID
	RoleID         uint64 `gorm:"not null;uniqueIndex:uk_user_role_user_role;index:idx_user_role_role"`           // RoleID 表示角色 ID
	CreatedAt      time.Time
}

// RolePermission 表示角色与权限的关联实体。
type RolePermission struct {
	OrganizationID uint64 `gorm:"not null;index"` // OrganizationID 表示所属租户，创建后不可修改。
	ID             uint64 `gorm:"primaryKey;autoIncrement"`
	RoleID         uint64 `gorm:"not null;uniqueIndex:uk_role_permission;index:idx_role_permission_role"`       // RoleID 表示角色 ID
	PermissionID   uint64 `gorm:"not null;uniqueIndex:uk_role_permission;index:idx_role_permission_permission"` // PermissionID 表示权限 ID
	CreatedAt      time.Time
}

// LoginSession 表示登录会话实体，支持用户会话管理与注销控制。
type LoginSession struct {
	ExternalIdentityID *uint64    `gorm:"index"`
	ID                 uint64     `gorm:"primaryKey;autoIncrement"`
	UserID             string     `gorm:"type:uuid;not null;index:idx_login_session_user"`                    // UserID 表示关联用户
	TokenHash          string     `gorm:"type:varchar(128);not null;uniqueIndex:uk_login_session_token_hash"` // TokenHash 表示会话 Token 的哈希
	UserAgent          string     `gorm:"type:text"`                                                          // UserAgent 表示会话对应的 User-Agent
	ClientIP           string     `gorm:"type:varchar(64);not null;default:''"`                               // ClientIP 表示客户端 IP
	ExpiresAt          time.Time  `gorm:"not null;index:idx_login_session_expires_at"`                        // ExpiresAt 表示会话过期时间
	RevokedAt          *time.Time `gorm:"index:idx_login_session_revoked_at"`                                 // RevokedAt 表示会话撤销时间
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// LoginCredentialLog 表示登录凭据审计日志实体。
type LoginCredentialLog struct {
	Method        string    `gorm:"type:varchar(32);not null;default:password"`
	ID            uint64    `gorm:"primaryKey;autoIncrement"`
	UserID        *string   `gorm:"type:uuid;index:idx_login_credential_log_user"`                     // UserID 表示登录用户（可空）
	Account       string    `gorm:"type:varchar(128);not null;index:idx_login_credential_log_account"` // Account 表示尝试登录的账号
	Success       bool      `gorm:"not null;index:idx_login_credential_log_success"`                   // Success 表示本次登录是否成功
	FailureReason string    `gorm:"type:varchar(128);not null;default:''"`                             // FailureReason 表示失败原因
	ClientIP      string    `gorm:"type:varchar(64);not null;default:''"`                              // ClientIP 表示请求来源 IP
	UserAgent     string    `gorm:"type:text"`                                                         // UserAgent 表示浏览器/客户端信息
	CreatedAt     time.Time `gorm:"not null;index:idx_login_credential_log_created_at"`
}

func (u User) TenantID() uint64 {
	if u.OrganizationID == nil {
		return 0
	}
	return *u.OrganizationID
}

// BeforeCreate assigns every new user a time-ordered UUID v7.
func (u *User) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&u.ID) }
