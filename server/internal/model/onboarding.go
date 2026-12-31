package model

import "time"

// RegistrationChallenge 每个邮箱保留最近一次验证，发送新验证码时旧凭据失效。
type RegistrationChallenge struct {
	Email        string    `gorm:"primaryKey;size:128"` // 注册邮箱
	InvitationID uint64    `gorm:"not null;default:0"`  // 绑定的学员邀请，0 表示云端注册组织
	CodeHash     string    // 验证码摘要
	TicketHash   string    // 验证后一次性凭据摘要
	Attempts     int       // 连续验证失败次数
	ExpiresAt    time.Time `gorm:"index"` // 当前凭据失效时间
	SentAt       time.Time // 最近发送时间
	Source       string    `gorm:"index"` // 来源地址摘要
}

// ServiceRequest 组织管理员提交的专业版试用申请或线下购买咨询。
type ServiceRequest struct {
	ID             uint64     `gorm:"primaryKey"` // 申请 ID
	OrganizationID uint64     `gorm:"index"`      // 申请组织
	ApplicantID    string     // 提交人 ID
	Trial          bool       // 是否申请试用，否表示咨询购买
	Members        int        // 意向人数，不影响试用额度
	Contact        string     // 联系人
	Phone          string     // 联系电话
	Email          string     // 联系邮箱
	Note           string     // 需求说明
	CreatedAt      time.Time  // 提交时间
	ResolvedAt     *time.Time `gorm:"index"` // 处理时间，空表示待处理
	Accepted       bool       // 试用通过或咨询已跟进
	Feedback       string     // 处理说明
	Operator       string     // 处理人
}
