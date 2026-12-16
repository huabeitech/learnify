package model

import "time"

// AITask owns scheduling, independently of the consuming business object.
type AITask struct {
	RequiredCapabilities string `gorm:"type:jsonb"`
	ID                   uint64 `gorm:"primaryKey"`
	OrganizationID       uint64 `gorm:"not null;uniqueIndex:uk_ai_request;index:idx_ai_concurrency"`
	CreatedBy            string `gorm:"type:uuid;not null;uniqueIndex:uk_ai_request"`
	Kind                 string `gorm:"not null;uniqueIndex:uk_ai_request"`
	Version              int
	RequestKey           string `gorm:"not null;uniqueIndex:uk_ai_request"`
	RequestHash          string
	BusinessType         string `gorm:"index:idx_ai_business"`
	BusinessID           string `gorm:"index:idx_ai_business"`
	Status               string `gorm:"index:idx_ai_queue;index:idx_ai_concurrency"`
	Attempt              int
	Deadline             time.Time
	NextRunAt            time.Time `gorm:"index:idx_ai_queue"`
	Input                string    `gorm:"type:jsonb;not null"`
	Result               string    `gorm:"type:jsonb;not null"`
	ErrorCode            string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type AITaskRun struct {
	WorkerID       string `gorm:"type:uuid;default:null;index"`
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	TaskID         uint64 `gorm:"uniqueIndex:uk_ai_attempt"`
	Attempt        int    `gorm:"uniqueIndex:uk_ai_attempt"`
	Status         string
	Model          string
	ClaimID        string `gorm:"type:uuid;uniqueIndex"`
	LeaseToken     string `gorm:"type:uuid;uniqueIndex"`
	InputTokens    int
	OutputTokens   int
	ModelCalls     int
	ToolCalls      int
	StartedAt      time.Time
	FinishedAt     *time.Time
}

type AITaskEvent struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	TaskID         uint64 `gorm:"index:idx_ai_events"`
	Attempt        int
	Kind           string
	Name           string
	CreatedAt      time.Time
}

type AIWorkspace struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	TaskID         uint64 `gorm:"not null;uniqueIndex"`
	Status         string
	Quota          int64
	Used           int64
	Reserved       int64
	ExpiresAt      time.Time
	CleanupAt      time.Time `gorm:"index"`
	Failures       int
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// WorkspaceID zero denotes a staged input awaiting business acceptance.
type AIWorkspaceFile struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	WorkspaceID    uint64 `gorm:"not null;uniqueIndex:uk_ai_path"`
	Path           string `gorm:"not null;uniqueIndex:uk_ai_path"`
	Operation      string
	Purpose        string
	Ownership      string
	Status         string `gorm:"index:idx_ai_pending"`
	Provider       string
	ObjectKey      string
	Size           int64
	Digest         string
	Origin         string `gorm:"type:jsonb"`
	AttachmentID   uint64
	CreatedAt      time.Time
	UpdatedAt      time.Time `gorm:"index:idx_ai_pending"`
}

type AIWorkspaceState struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	WorkspaceID    uint64 `gorm:"not null;uniqueIndex:uk_ai_state"`
	Namespace      string `gorm:"not null;uniqueIndex:uk_ai_state"`
	Key            string `gorm:"not null;uniqueIndex:uk_ai_state"`
	Revision       int
	Value          string `gorm:"type:jsonb;not null"`
	UpdatedAt      time.Time
}

// QuestionAsset is the permanent ownership record after business publication.
type QuestionAsset struct {
	ID             string `gorm:"primaryKey;type:uuid"`
	OrganizationID uint64 `gorm:"not null;index"`
	PaperID        uint64 `gorm:"not null;index"`
	AttachmentID   uint64 `gorm:"not null;uniqueIndex"`
	CreatedAt      time.Time
}

// AIWorker describes an execution process, independent of any organization.
type AIWorker struct {
	ID           string `gorm:"type:uuid;primaryKey"`
	Name         string
	Version      string
	Status       string
	Capabilities string `gorm:"type:jsonb;not null"`
	Agents       string `gorm:"type:jsonb;not null"`
	Capacity     int
	RunningCount int
	StartedAt    time.Time
	HeartbeatAt  time.Time `gorm:"index"`
	UpdatedAt    time.Time
}

// AITaskOperation is a small receipt, scoped to one execution attempt.
type AITaskOperation struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	TaskID         uint64 `gorm:"not null;uniqueIndex:uk_ai_operation"`
	Attempt        int    `gorm:"not null;uniqueIndex:uk_ai_operation"`
	OperationID    string `gorm:"type:uuid;not null;uniqueIndex:uk_ai_operation"`
	Kind           string
	Digest         string
	Receipt        string `gorm:"type:jsonb;not null"`
	CreatedAt      time.Time
}
