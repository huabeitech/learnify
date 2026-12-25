package model

import "time"

// Courseware holds the author's source. Published chapters reference immutable packages.
type Courseware struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	CreatedBy      string `gorm:"type:uuid;not null;index"`
	Name           string // 自定义创作记录名称
	Title          string
	Settings       string `gorm:"type:jsonb;not null"`
	Content        string `gorm:"type:jsonb;not null"`
	Revision       int
	AITaskID       uint64 `gorm:"uniqueIndex"`
	Status         string
	Activity       string
	Progress       int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type CoursewareAsset struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	CoursewareID   uint64 `gorm:"not null;index"`
	AttachmentID   uint64 `gorm:"not null;uniqueIndex"`
	CreatedAt      time.Time
}

// CoursewareTurn records a conversation turn and, only for changes, an immutable snapshot.
type CoursewareTurn struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	CoursewareID   uint64 `gorm:"not null;index"`
	Intent         string // 本轮回答、提纲或生成结果的类型
	Prompt         string
	Focus          string // 历史对话引用的内容
	Activities     string // 本轮制作过程摘要，按执行顺序保存
	Files          string // 本轮参考资料名称列表
	Reply          string
	Revision       int
	Content        string
	CreatedAt      time.Time
}
