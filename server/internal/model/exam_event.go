package model

import (
	"time"

	"gorm.io/gorm"
)

// ExamEvent stores observed absences, window transfers and review decisions separately from grades.
type ExamEvent struct {
	ID             string `gorm:"type:uuid;primaryKey"`
	OrganizationID uint64 `gorm:"not null"`
	AttemptID      string `gorm:"type:uuid;not null;index"`
	Kind           string `gorm:"not null"`
	WindowVersion  int
	Position       int
	At             time.Time `gorm:"not null"`
	DurationMillis *int64
	Decision       string
	Note           string
	ActorID        *string `gorm:"type:uuid"`
	ActorName      string
}

func (e *ExamEvent) BeforeCreate(_ *gorm.DB) error { return assignUUIDv7(&e.ID) }
