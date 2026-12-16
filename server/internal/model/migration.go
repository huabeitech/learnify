package model

import "time"

// Migration 记录数据库数据迁移的执行历史与状态。
type Migration struct {
	ID         int64  `gorm:"primaryKey;autoIncrement"`
	Version    int64  `gorm:"type:bigint;not null;uniqueIndex"` // Version 表示迁移版本号
	Remark     string `gorm:"type:text"`                        // Remark 表示迁移说明
	Success    bool   `gorm:"not null;default:false"`           // Success 表示迁移是否成功
	ErrorInfo  string `gorm:"type:text"`                        // ErrorInfo 表示失败时错误信息
	RetryCount int    `gorm:"type:int;not null;default:0"`      // RetryCount 表示重试次数
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
