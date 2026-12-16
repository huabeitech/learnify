package model

import "time"

// PaperImport owns the review and publication lifecycle. AITask owns execution.
type PaperImport struct {
	ID                  uint64 `gorm:"primaryKey"`
	OrganizationID      uint64 `gorm:"not null;index:idx_paper_import_history"`
	CreatedBy           string `gorm:"type:uuid;not null;index:idx_paper_import_history"`
	AITaskID            uint64 `gorm:"not null;uniqueIndex"`
	Status              string `gorm:"not null"`
	Activity            string
	ProgressEvents      string `gorm:"type:jsonb;not null;default:'[]'"`
	PagesRead           int
	TotalPages          int
	CanIgnoreUnreadable bool
	ErrorMessage        string
	Title               string
	ItemCount           int
	MatchedCount        int
	PendingCount        int
	TotalPoints         float64
	Revision            int
	PaperID             uint64
	Sources             string    `gorm:"type:jsonb;not null"`
	Draft               string    `gorm:"type:jsonb;not null"`
	ExpiresAt           time.Time `gorm:"index:idx_paper_import_expiry,where:cleaned_at IS NULL"`
	CleanedAt           *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// PaperImportItem has a stable key while its position and question are edited.
type PaperImportItem struct {
	NeedsReview    bool   `gorm:"not null"`
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	ImportID       uint64 `gorm:"not null;uniqueIndex:uk_paper_import_item;index:idx_paper_import_order"`
	ItemKey        string `gorm:"type:uuid;not null;uniqueIndex:uk_paper_import_item"`
	Position       int    `gorm:"not null;index:idx_paper_import_order"`
	Content        string `gorm:"type:jsonb;not null"`
}

// PaperImportSource belongs to one task. Position determines the initial reading order.
type PaperImportSource struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	ImportID       uint64 `gorm:"not null;uniqueIndex:uk_import_source_position"`
	Position       int    `gorm:"not null;uniqueIndex:uk_import_source_position"`
	FileID         uint64
	Name           string
	ContentHash    string
}
