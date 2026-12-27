package model

import "time"

type TrialApplication struct {
	ID                   uint64     `gorm:"primaryKey"` // 申请ID
	OrganizationName     string     // 组织名称
	ContactName          string     // 联系人
	Phone                string     // 手机号
	Email                string     `gorm:"index"`       // 规范化邮箱
	ActiveEmail          *string    `gorm:"uniqueIndex"` // 待处理邮箱，关闭后释放
	EstimatedSize        string     // 人数区间
	Description          string     // 使用需求
	Status               string     `gorm:"index"` // pending, opened, closed
	Remark               string     // 平台备注
	OpenedOrganizationID *uint64    `gorm:"uniqueIndex"` // 已开通组织
	AdminUserID          string     // 初始管理员
	OperatorID           string     // 操作人
	ProcessedAt          *time.Time // 处理时间
	CreatedAt            time.Time  // 申请时间
	UpdatedAt            time.Time  // 更新时间
}

type AccountActivation struct {
	ID        uint64     `gorm:"primaryKey"`  // 凭证ID
	UserID    string     `gorm:"uniqueIndex"` // 每个账号只保留最新凭证
	TokenHash string     `gorm:"uniqueIndex"` // 凭证摘要
	ExpiresAt time.Time  // 截止时间
	UsedAt    *time.Time // 激活时间
	CreatedAt time.Time  // 签发时间
}
