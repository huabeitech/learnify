package model

import "time"

type Plan struct {
	ID        uint64    `gorm:"primaryKey"`  // 套餐ID
	Code      string    `gorm:"uniqueIndex"` // 编码
	Policy    string    `gorm:"type:jsonb"`  // 套餐配置
	Version   int64     // 版本
	UpdatedAt time.Time // 更新时间
}
type OrganizationEntitlement struct {
	ID             uint64    `gorm:"primaryKey"`  // 权益ID
	OrganizationID uint64    `gorm:"uniqueIndex"` // 组织
	Policy         string    `gorm:"type:jsonb"`  // 生效配置及模板快照
	Version        int64     // 版本
	UpdatedAt      time.Time // 更新时间
}
type EntitlementChange struct {
	ID             uint64    `gorm:"primaryKey"` // 变更ID
	OrganizationID uint64    `gorm:"index"`      // 组织
	Actor          string    // 操作人
	Detail         string    `gorm:"type:jsonb"` // 调整详情
	CreatedAt      time.Time // 变更时间
}
type TokenGrant struct {
	ID             uint64     `gorm:"primaryKey"`            // 发放ID
	OrganizationID uint64     `gorm:"uniqueIndex:grant_key"` // 组织
	Key            string     `gorm:"uniqueIndex:grant_key"` // 周期或赠送凭证
	Amount         int64      // 总量
	Used           int64      // 已消耗
	Held           int64      // 已预占
	End            *time.Time // 到期时间
	CreatedAt      time.Time  // 创建时间
}
type TokenUsage struct {
	ID             uint64    `gorm:"primaryKey"`  // 消费ID
	OrganizationID uint64    `gorm:"index"`       // 组织
	Reservation    string    `gorm:"uniqueIndex"` // 调用预约
	TaskID         uint64    // 任务
	Actor          string    // 发起人
	Feature        string    // 增值功能
	Model          string    // 模型
	Allocation     string    `gorm:"type:jsonb"` // 预占分摊
	Input          int64     // 输入
	Output         int64     // 输出
	Settled        bool      // 已结算
	CreatedAt      time.Time // 调用时间
}
