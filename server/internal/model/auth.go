package model

import (
	"time"

	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/pkg/enums"

	"gorm.io/gorm"
)

// User 表示系统用户实体。
type User struct {
	ID                 string              `gorm:"type:uuid;primaryKey"`                                                                                                                                           // 用户ID
	OrganizationID     *uint64             `gorm:"index;check:ck_user_identity_v2,(user_type='user' AND coalesce(organization_id,0)>0) OR (user_type='admin' AND (organization_id IS NULL OR organization_id>0))"` // 所属组织ID，普通用户必填，平台管理员可选
	InvitationID       *uint64             `gorm:"index"`                                                                                                                                                          // 原始入组邀请，手动添加时为空
	DepartmentID       *uint64             `gorm:"index"`                                                                                                                                                          // 所属部门ID
	UserType           enums.UserType      `gorm:"type:varchar(16);not null;default:user;index"`                                                                                                                   // 用户类型
	Username           *string             `gorm:"type:varchar(64);uniqueIndex:uk_user_username"`                                                                                                                  // 登录用户名
	Email              *string             `gorm:"type:varchar(128);uniqueIndex:uk_user_email"`                                                                                                                    // 用户邮箱
	Phone              string              `gorm:"type:varchar(32);index:idx_user_phone"`                                                                                                                          // 手机号
	DisplayName        string              `gorm:"type:varchar(128);not null;default:''"`                                                                                                                          // 显示名称
	MustChangePassword bool                `gorm:"not null;default:false"`                                                                                                                                         // 登录后需修改密码
	PasswordHash       string              `gorm:"type:varchar(255);not null"`                                                                                                                                     // 密码哈希
	AvatarURL          string              `gorm:"type:varchar(512);not null;default:''"`                                                                                                                          // 头像地址
	AvatarStorageType  string              `gorm:"not null;default:''"`                                                                                                                                            // 头像存储类型
	AvatarObjectKey    string              `gorm:"not null;default:''"`                                                                                                                                            // 头像对象存储键
	Status             constant.UserStatus `gorm:"not null;default:1;index:idx_user_status"`                                                                                                                       // 账号状态（1启用，2停用，3待激活）
	LastLoginAt        *time.Time          // 最近登录时间
	PasswordChangedAt  *time.Time          // 最近修改密码的时间
	CreatedAt          time.Time           // 创建时间
	UpdatedAt          time.Time           // 更新时间
}

func (u *User) UsernameText() string {
	if u.Username == nil {
		return ""
	}
	return *u.Username
}

// Role 表示组织内的内置或自定义角色。
type Role struct {
	ID             uint64         `gorm:"primaryKey;autoIncrement"`                                                   // 角色ID
	OrganizationID uint64         `gorm:"not null;index;uniqueIndex:uk_role_org_admin,where:role_type = 'org_admin'"` // 所属组织ID，创建后不可修改
	RoleType       enums.RoleType `gorm:"type:varchar(32);not null;default:custom"`                                   // 角色类型
	Name           string         `gorm:"type:varchar(128);not null"`                                                 // 角色名称
	Description    string         `gorm:"type:text"`                                                                  // 角色说明
	CreatedAt      time.Time      // 创建时间
	UpdatedAt      time.Time      // 更新时间
}

// Permission 表示权限实体。
type Permission struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement"`                                  // 权限ID
	Code        string    `gorm:"type:varchar(128);not null;uniqueIndex:uk_permission_code"` // 权限编码
	Name        string    `gorm:"type:varchar(128);not null"`                                // 权限名称
	Module      string    `gorm:"type:varchar(64);not null;index:idx_permission_module"`     // 所属模块
	Description string    `gorm:"type:text"`                                                 // 权限说明
	CreatedAt   time.Time // 创建时间
	UpdatedAt   time.Time // 更新时间
}

// UserRole 表示用户与角色的关联实体。
type UserRole struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement"`                                                       // 关联记录ID
	OrganizationID uint64    `gorm:"not null;index"`                                                                 // 所属组织ID，创建后不可修改
	UserID         string    `gorm:"type:uuid;not null;uniqueIndex:uk_user_role_user_role;index:idx_user_role_user"` // 用户ID
	RoleID         uint64    `gorm:"not null;uniqueIndex:uk_user_role_user_role;index:idx_user_role_role"`           // 角色ID
	CreatedAt      time.Time // 创建时间
}

// RolePermission 表示角色与权限的关联实体。
type RolePermission struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement"`                                                     // 关联记录ID
	OrganizationID uint64    `gorm:"not null;index"`                                                               // 所属组织ID，创建后不可修改
	RoleID         uint64    `gorm:"not null;uniqueIndex:uk_role_permission;index:idx_role_permission_role"`       // 角色ID
	PermissionID   uint64    `gorm:"not null;uniqueIndex:uk_role_permission;index:idx_role_permission_permission"` // 权限ID
	CreatedAt      time.Time // 创建时间
}

// LoginSession 表示登录会话实体，支持用户会话管理与注销控制。
type LoginSession struct {
	Entry              string     `gorm:"type:varchar(16);not null;default:''"`                               // 登录入口
	ID                 uint64     `gorm:"primaryKey;autoIncrement"`                                           // 会话ID
	UserID             string     `gorm:"type:uuid;not null;index:idx_login_session_user"`                    // 用户ID
	ExternalIdentityID *uint64    `gorm:"index"`                                                              // 外部登录身份ID
	TokenHash          string     `gorm:"type:varchar(128);not null;uniqueIndex:uk_login_session_token_hash"` // 会话令牌哈希
	UserAgent          string     `gorm:"type:text"`                                                          // 客户端标识
	ClientIP           string     `gorm:"type:varchar(64);not null;default:''"`                               // 客户端IP
	ExpiresAt          time.Time  `gorm:"not null;index:idx_login_session_expires_at"`                        // 会话过期时间
	RevokedAt          *time.Time `gorm:"index:idx_login_session_revoked_at"`                                 // 会话撤销时间
	CreatedAt          time.Time  // 创建时间
	UpdatedAt          time.Time  // 更新时间
}

// LoginCredentialLog 表示登录凭据审计日志实体。
type LoginCredentialLog struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement"`                                          // 登录日志ID
	UserID        *string   `gorm:"type:uuid;index:idx_login_credential_log_user"`                     // 匹配到的用户ID
	Account       string    `gorm:"type:varchar(128);not null;index:idx_login_credential_log_account"` // 尝试登录的账号
	Method        string    `gorm:"type:varchar(32);not null;default:password"`                        // 登录方式
	Success       bool      `gorm:"not null;index:idx_login_credential_log_success"`                   // 是否登录成功
	FailureReason string    `gorm:"type:varchar(128);not null;default:''"`                             // 登录失败原因
	ClientIP      string    `gorm:"type:varchar(64);not null;default:''"`                              // 请求来源IP
	UserAgent     string    `gorm:"type:text"`                                                         // 客户端标识
	CreatedAt     time.Time `gorm:"not null;index:idx_login_credential_log_created_at"`                // 创建时间
}

func (u User) TenantID() uint64 {
	if u.OrganizationID == nil {
		return 0
	}
	return *u.OrganizationID
}

// BeforeCreate assigns every new user a time-ordered UUID v7.
func (u *User) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&u.ID) }
