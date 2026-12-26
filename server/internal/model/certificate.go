package model

import "time"

type Certificate struct {
	ID             uint64    `gorm:"primaryKey"`     // 证书定义
	OrganizationID uint64    `gorm:"not null;index"` // 所属组织
	Name           string    // 名称
	Design         string    `gorm:"type:jsonb;not null"` // 版式和有效期
	Enabled        bool      // 允许新签发
	Public         bool      // 允许匿名查验
	CreatedAt      time.Time // 创建时间
	UpdatedAt      time.Time // 修改时间
}

type CertificateRule struct {
	ID             uint64    `gorm:"primaryKey"`                                 // 规则
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_certificate_source"` // 所属组织
	CertificateID  uint64    `gorm:"not null;index"`                             // 证书
	Source         string    `gorm:"not null;uniqueIndex:uk_certificate_source"` // 来源类型和业务主键
	Enabled        bool      // 是否启用
	EffectiveAt    time.Time // 本次生效时间
	CreatedBy      string    `gorm:"type:uuid"` // 创建人
	UpdatedBy      string    `gorm:"type:uuid"` // 修改人
	CreatedAt      time.Time // 创建时间
	UpdatedAt      time.Time // 修改时间
}

type CertificateIssue struct {
	ID             uint64     `gorm:"primaryKey"`                                     // 签发记录
	OrganizationID uint64     `gorm:"not null;index:idx_certificate_owner"`           // 所属组织
	UserID         string     `gorm:"type:uuid;not null;index:idx_certificate_owner"` // 持有人
	CertificateID  uint64     `gorm:"not null;index"`                                 // 证书
	RuleID         *uint64    `gorm:"index"`                                          // 发放规则，手动颁发为空
	Number         string     `gorm:"uniqueIndex;not null"`                           // 编号
	Token          string     `gorm:"uniqueIndex;not null"`                           // 随机查验标识
	Evidence       string     `gorm:"uniqueIndex;not null"`                           // 达标凭据去重键
	Source         string     // 业务来源
	AttemptID      string     `gorm:"index"` // 考试记录
	Holder         string     // 签发时姓名
	Department     string     // 签发时部门
	Name           string     // 签发时证书名称
	Snapshot       string     `gorm:"type:jsonb;not null"` // 冻结证书内容
	AchievedAt     time.Time  // 达标时间
	ExpiresAt      *time.Time // 失效时间
	CreatedAt      time.Time  // 颁发时间
	CreatedBy      string     // 颁发人
	Note           string     // 颁发说明
	Review         bool       // 待核查
	RevokedAt      *time.Time // 撤销时间
	RevokedBy      string     // 撤销人
	Reason         string     // 撤销原因
}
