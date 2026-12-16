package model

import "time"

type ImportTask struct {
	ID                 uint64 `gorm:"primaryKey"`
	OrganizationID     uint64 `gorm:"not null;uniqueIndex:uk_import_request;index:idx_import_history"`
	CreatedBy          string `gorm:"type:uuid;not null;uniqueIndex:uk_import_request"`
	RequestKey         string `gorm:"type:uuid;not null;uniqueIndex:uk_import_request"`
	RequestHash        string
	Kind               string `gorm:"index:idx_import_history"`
	SchemaVersion      int
	CommitMode         string
	Options            string `gorm:"type:jsonb"`
	SourceAttachmentID uint64
	SourceFileName     string
	Status             string `gorm:"index:idx_import_queue"`
	TotalCount         int
	SuccessCount       int
	FailureCount       int
	ErrorMessage       string
	AttemptCount       int
	NextRunAt          time.Time `gorm:"index:idx_import_queue"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
	ExpiresAt          *time.Time `gorm:"index"`
	FinishedAt         *time.Time
}

type ImportTaskItem struct {
	ID             uint64
	OrganizationID uint64 `gorm:"not null;index"`
	TaskID         uint64 `gorm:"uniqueIndex:uk_import_item;not null"`
	ItemNo         int    `gorm:"uniqueIndex:uk_import_item;not null"`
	SourceRow      int
	Status         string
	ErrorMessage   string
}
