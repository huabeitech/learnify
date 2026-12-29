package model

import (
	"learnify/server/internal/pkg/enums"
	"time"
)

type CourseScormPackage struct {
	ID                 uint64                   `gorm:"primaryKey"`           // 课件 ID
	OrganizationID     uint64                   `gorm:"not null;index"`       // 组织 ID
	AttachmentID       uint64                   `gorm:"not null;uniqueIndex"` // ZIP 附件 ID
	CoursewareID       *uint64                  `gorm:"uniqueIndex:uk_courseware_revision"`
	CoursewareRevision int                      `gorm:"uniqueIndex:uk_courseware_revision"`
	Title              string                   // 课件标题
	Version            string                   // SCORM 版本
	Manifest           string                   `gorm:"type:jsonb;not null;default:'{}'"` // 学习单元和资源目录
	Status             enums.ScormPackageStatus `gorm:"not null;index"`                   // 处理状态
	Error              string                   // 处理失败原因
	CreatedAt          time.Time                // 上传时间
	UpdatedAt          time.Time                // 状态更新时间
}

type CourseScormProgress struct {
	ID               uint64                `gorm:"primaryKey"`                                   // 记录 ID
	OrganizationID   uint64                `gorm:"not null;index"`                               // 组织 ID
	EnrollmentID     uint64                `gorm:"not null;uniqueIndex:uk_scorm_progress"`       // 报名记录 ID
	ChapterID        uint64                `gorm:"not null;uniqueIndex:uk_scorm_progress;index"` // 章节 ID
	PackageID        uint64                `gorm:"not null;uniqueIndex:uk_scorm_progress"`       // 课件 ID
	ItemID           string                `gorm:"not null;uniqueIndex:uk_scorm_progress"`       // 单元标识
	Title            string                // 学习单元标题
	CompletionStatus enums.ScormCompletion // 完成状态
	SuccessStatus    enums.ScormSuccess    // 考核状态
	ScoreRaw         *float64              // 原始成绩
	ScoreMin         *float64              // 最低成绩
	ScoreMax         *float64              // 最高成绩
	ScoreScaled      *float64              // 标准化成绩
	ProgressMeasure  *float64              // 单元进度比例
	TotalSeconds     int64                 // 课件累计用时（秒）
	RuntimeData      string                `gorm:"type:jsonb;not null"` // 运行时快照
	Revision         uint64                // 保存序号
	StartedAt        time.Time             // 首次学习时间
	LastOpenedAt     time.Time             // 最近打开时间
	CompletedAt      *time.Time            // 首次完成时间
	PassedAt         *time.Time            // 首次通过时间
	UpdatedAt        time.Time             // 最近保存时间
}
