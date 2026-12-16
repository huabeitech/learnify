package model

import "time"

// Organization 是业务数据和权限的隔离边界；一个用户只属于一个租户。
type Organization struct {
	ID        uint64 `gorm:"primaryKey;autoIncrement"`
	Code      string `gorm:"type:varchar(64);not null;uniqueIndex:uk_organization_code"`
	Name      string `gorm:"type:varchar(128);not null"`
	Enabled   bool   `gorm:"not null;default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
