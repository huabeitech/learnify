package model

import (
	"time"

	"gorm.io/gorm"
)

// ExamEvent stores observed absences, window transfers and review decisions separately from grades.
type ExamEvent struct {
	ID             string    `gorm:"type:uuid;primaryKey"`     // 考试事件ID
	OrganizationID uint64    `gorm:"not null"`                 // 所属单位ID
	AttemptID      string    `gorm:"type:uuid;not null;index"` // 考试记录ID
	Kind           string    `gorm:"not null"`                 // 事件类型
	WindowVersion  int       // 作答窗口版本
	Position       int       // 事件发生时的题目位置
	At             time.Time `gorm:"not null"` // 事件发生时间
	DurationMillis *int64    // 持续时长（毫秒）
	Decision       string    // 处置决定
	Note           string    // 备注
	ActorID        *string   `gorm:"type:uuid"` // 操作人ID
	ActorName      string    // 操作人姓名
}

func (e *ExamEvent) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&e.ID) }
