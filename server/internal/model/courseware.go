package model

import "time"

// Courseware holds the author's source. Published chapters reference immutable packages.
type Courseware struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	CreatedBy      string `gorm:"type:uuid;not null;index"`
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
	Source         bool
	CreatedAt      time.Time
}

// CoursewareTurn records a conversation turn and, only for changes, an immutable snapshot.
type CoursewareTurn struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	CoursewareID   uint64 `gorm:"not null;index"`
	Prompt         string
	Reply          string
	Revision       int
	Content        string
	CreatedAt      time.Time
}
