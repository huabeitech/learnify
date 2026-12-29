package model

import (
	"time"

	"learnify/server/internal/pkg/enums"
)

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

// CreditGrant 积分批次，金额单位为万分之一积分。
type CreditGrant struct {
	ID             uint64     `gorm:"primaryKey"`            // 发放ID
	OrganizationID uint64     `gorm:"uniqueIndex:grant_key"` // 组织
	Key            string     `gorm:"uniqueIndex:grant_key"` // 周期或赠送凭证
	Amount         int64      // 发放总额
	Used           int64      // 已消耗
	Held           int64      // 已预占
	Posted         int64      // 已计入流水的余额（含预占）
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
	InputRate      int64     // 预占时每百万输入 Token 的积分
	OutputRate     int64     // 预占时每百万输出 Token 的积分
	CreditUnits    int64     // 实扣万分之一积分
	Settled        bool      // 已结算
	CreatedAt      time.Time // 调用时间
}

// AIModelRate 按模型名称匹配，* 为默认费率。
type AIModelRate struct {
	Model      string    `gorm:"primaryKey" json:"model"`
	InputRate  int64     `                  json:"inputRate"`
	OutputRate int64     `                  json:"outputRate"`
	UpdatedAt  time.Time `                  json:"updatedAt"`
}

// CreditEntry 不可变的积分流水。变动前余额 = Balance - Delta。
type CreditEntry struct {
	ID             uint64                `gorm:"primaryKey"` // 流水ID
	OrganizationID uint64                `gorm:"index"`      // 组织ID
	GrantID        uint64                // 积分批次ID
	TaskID         uint64                // AI 任务ID，非 AI 变动为 0
	Type           enums.CreditEntryType `gorm:"type:varchar(16);not null"` // 变动类型
	Actor          string                // 操作人
	Reason         string                // 调整备注或 AI 功能编码
	Delta          int64                 // 变动金额，单位为万分之一积分
	Balance        int64                 // 变动后余额，单位为万分之一积分
	CreatedAt      time.Time             // 变动时间
}
