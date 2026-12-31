package model

import "time"

// Invitation 同一链接和二维码共用有效期、累计人数及撤销状态。
type Invitation struct {
	ID             uint64     `gorm:"primaryKey"`                   // 邀请 ID
	OrganizationID uint64     `gorm:"not null;index"`               // 所属组织
	DepartmentID   uint64     `gorm:"not null"`                     // 加入部门，0 表示无部门
	Token          string     `gorm:"size:43;uniqueIndex;not null"` // 仅向有新增用户权限的成员展示
	Note           string     `gorm:"size:32;not null"`             // 管理员备注
	Days           int        `gorm:"not null"`                     // 邀请有效天数，0 表示永久
	ExpiresAt      *time.Time // 截止时间，空表示永久
	MaxUses        int        `gorm:"not null"`           // 累计人数上限，0 表示不限
	Joined         int        `gorm:"not null;default:0"` // 累计加入数，停用不返还
	CreatedBy      string     `gorm:"type:uuid;not null"` // 创建人
	CreatedAt      time.Time  // 创建时间
	RevokedBy      *string    `gorm:"type:uuid"` // 撤销人
	RevokedAt      *time.Time // 撤销时间
}
