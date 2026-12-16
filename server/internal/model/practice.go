package model

import (
	"time"

	"learnify/shared/question/answers"
)

type Practice struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	Title          string `gorm:"not null"`
	Description    string `gorm:"not null"`
	AllowStudy     bool   `gorm:"not null;default:false"`
	CreatedBy      string `gorm:"not null;type:uuid"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	PublishedAt    *time.Time
	DeadlineAt     *time.Time
}

type PracticeItem struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;index"`
	PracticeID     uint64 `gorm:"not null;uniqueIndex:uk_practice_position;uniqueIndex:uk_practice_question"`
	QuestionID     string `gorm:"type:uuid;not null;uniqueIndex:uk_practice_question"`
	Position       int    `gorm:"not null;uniqueIndex:uk_practice_position"`
}

type PracticeAudience struct {
	ID             uint64  `gorm:"primaryKey"`
	OrganizationID uint64  `gorm:"not null;index"`
	PracticeID     uint64  `gorm:"not null;uniqueIndex:uk_practice_user;uniqueIndex:uk_practice_department;uniqueIndex:uk_practice_all,where:target_type = 'all'"`
	TargetType     string  `gorm:"not null;check:ck_practice_target,(target_type='user' AND user_id IS NOT NULL AND department_id IS NULL) OR (target_type='department' AND user_id IS NULL AND department_id IS NOT NULL) OR (target_type='all' AND user_id IS NULL AND department_id IS NULL)"`
	UserID         *string `gorm:"type:uuid;uniqueIndex:uk_practice_user;index"`
	DepartmentID   *uint64 `gorm:"uniqueIndex:uk_practice_department;index"`
	CreatedBy      string  `gorm:"not null;type:uuid"`
	CreatedAt      time.Time
}

type PracticeProgress struct {
	ID                       uint64    `gorm:"primaryKey"`
	OrganizationID           uint64    `gorm:"not null;index"`
	PracticeID               uint64    `gorm:"not null;uniqueIndex:uk_practice_progress"`
	UserID                   string    `gorm:"type:uuid;not null;uniqueIndex:uk_practice_progress"`
	StartedAt                time.Time `gorm:"not null"`
	CompletedAt              *time.Time
	Round                    int `gorm:"not null;default:1"`
	FirstCompletedAt         *time.Time
	FirstCompletedCount      int64 `gorm:"not null;default:0"`
	FirstCompletedEssayCount int64 `gorm:"not null;default:0"`
	FirstCompletedCorrect    int64 `gorm:"not null;default:0"`
}

type PracticeAnswer struct {
	ID             uint64            `gorm:"primaryKey"`
	OrganizationID uint64            `gorm:"not null;index"`
	ProgressID     uint64            `gorm:"not null;uniqueIndex:uk_practice_answer"`
	PracticeItemID uint64            `gorm:"not null;uniqueIndex:uk_practice_answer"`
	AttemptNo      int               `gorm:"not null;uniqueIndex:uk_practice_answer"`
	Answer         *answers.Response `gorm:"serializer:json;type:jsonb;not null"`
	IsCorrect      *bool             // Applies only to objectively graded answers.
	SubmittedAt    time.Time         `gorm:"not null"`
}
