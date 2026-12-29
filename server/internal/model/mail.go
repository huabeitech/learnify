package model

import (
	"learnify/server/internal/pkg/enums"
	"time"
)

type AccountActivation struct {
	ID             uint64     `gorm:"primaryKey"` // 凭证ID
	OrganizationID uint64     // 所属组织
	UserID         string     `gorm:"type:uuid;uniqueIndex"` // 待激活管理员
	Email          string     // 本次绑定邮箱
	TokenHash      string     `gorm:"uniqueIndex"` // 激活令牌摘要
	Version        int64      // 人工重新签发时递增
	ExpiresAt      time.Time  // 截止时间
	UsedAt         *time.Time // 自助激活时间
	RevokedAt      *time.Time // 人工改设密码时间
	CreatedBy      string     // 签发人
	CreatedAt      time.Time  // 首次创建时间
	UpdatedAt      time.Time  // 最后更新时间
}

type MailRecord struct {
	ID               uint64           `gorm:"primaryKey"` // 邮件编号
	OrganizationID   uint64           `gorm:"index"`      // 所属组织
	OrganizationName string           // 发送时的组织名称
	Type             enums.MailType   // 邮件类型
	BusinessID       uint64           `gorm:"uniqueIndex:uk_mail_version"` // 业务记录
	BusinessVersion  int64            `gorm:"uniqueIndex:uk_mail_version"` // 签发版本
	Sender           string           // 发件邮箱
	SenderName       string           // 发件人名称
	Recipient        string           // 收件邮箱
	Subject          string           // 主题
	Content          string           `gorm:"type:jsonb"` // 无凭证的模板参数
	PayloadEncrypted string           // 加密的操作链接，终态清除
	Status           enums.MailStatus `gorm:"index:idx_mail_due"` // 投递状态
	Attempts         int              // 已尝试次数
	NextAttemptAt    time.Time        `gorm:"index:idx_mail_due"` // 下次发送时间或发送中的租约截止时间
	LastError        string           // 脱敏错误
	MessageID        string           // SMTP 消息标识
	OperatorID       string           // 触发人ID
	OperatorName     string           // 触发人姓名
	SentAt           *time.Time       // SMTP 接受时间
	CreatedAt        time.Time        `gorm:"index"` // 创建时间
	UpdatedAt        time.Time        // 最后更新时间
}

type MailAttempt struct {
	ID           uint64     `gorm:"primaryKey"`                  // 明细ID
	MailRecordID uint64     `gorm:"uniqueIndex:uk_mail_attempt"` // 邮件编号
	AttemptNo    int        `gorm:"uniqueIndex:uk_mail_attempt"` // 尝试序号
	Success      bool       // 是否成功
	ErrorCode    string     // 错误类型
	ErrorMessage string     // 脱敏原因
	StartedAt    time.Time  // 开始时间
	FinishedAt   *time.Time // 结束时间
	DurationMs   int64      // 耗时毫秒
}
