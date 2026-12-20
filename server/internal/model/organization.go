package model

import "time"

// Organization 是业务数据和权限的隔离边界；一个用户只属于一个租户。
type Organization struct {
	ID        uint64    `gorm:"primaryKey;autoIncrement"`                                   // 单位ID
	Code      string    `gorm:"type:varchar(64);not null;uniqueIndex:uk_organization_code"` // 单位编码
	Name      string    `gorm:"type:varchar(128);not null"`                                 // 单位名称
	Enabled   bool      `gorm:"not null;default:true"`                                      // 是否启用
	CreatedAt time.Time // 创建时间
	UpdatedAt time.Time // 更新时间
}
