package model

import (
	"time"

	"learnify/server/internal/pkg/enums"
)

// EmailVerification 每次发送一条记录，保留限频窗口内的历史发送次数。
type EmailVerification struct {
	ID           uint64                         `gorm:"primaryKey"`              // 发送记录 ID
	Purpose      enums.EmailVerificationPurpose `gorm:"not null;size:32"`        // 验证用途
	Email        string                         `gorm:"not null;size:128;index"` // 收件邮箱
	UserID       string                         `gorm:"index"`                   // 换绑用户，其他用途为空
	InvitationID uint64                         // 邀请 ID，其他用途为 0
	CodeHash     string                         // 验证码摘要
	TicketHash   string                         // 分步验证的一次性凭据摘要
	Attempts     int                            // 连续验证失败次数
	Source       string                         `gorm:"index"` // 来源地址摘要
	SentAt       time.Time                      `gorm:"index"` // 发送时间
	ExpiresAt    time.Time                      `gorm:"index"` // 当前验证码或凭据失效时间
	ConsumedAt   *time.Time                     // 完成验证流程的时间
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
