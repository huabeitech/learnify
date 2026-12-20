package model

import "time"

// Migration 记录数据库数据迁移的执行历史与状态。
type Migration struct {
	ID         int64     `gorm:"primaryKey;autoIncrement"`         // 迁移记录ID
	Version    int64     `gorm:"type:bigint;not null;uniqueIndex"` // 迁移版本
	Remark     string    `gorm:"type:text"`                        // 迁移说明
	Success    bool      `gorm:"not null;default:false"`           // 是否执行成功
	ErrorInfo  string    `gorm:"type:text"`                        // 错误详情
	RetryCount int       `gorm:"type:int;not null;default:0"`      // 重试次数
	CreatedAt  time.Time // 创建时间
	UpdatedAt  time.Time // 更新时间
}
