package model

import (
	"time"

	"gorm.io/gorm"
)

const (
	CourseStatusDraft    = "draft"
	CourseStatusListed   = "listed"
	CourseStatusUnlisted = "unlisted"
)

type CourseContent struct {
	Title            string `gorm:"not null"`
	Summary          string
	Introduction     string
	CoverURL         string
	CoverStorageType string
	CoverObjectKey   string
}

type Course struct {
	ID             uint64  `gorm:"primaryKey"`
	OrganizationID uint64  `gorm:"not null;index:idx_console_course_org;index:idx_course_org_category"`
	CategoryID     *uint64 `gorm:"index:idx_course_org_category"`
	Status         string  `gorm:"not null;default:draft;check:course_status_check,status IN ('draft','listed','unlisted')"`
	CourseContent
	PublishedBy  *string `gorm:"type:uuid"`
	PublishedAt  *time.Time
	ViewCount    int64     `gorm:"not null;default:0"`
	LearnerCount int64     `gorm:"not null;default:0"`
	CreatedBy    string    `gorm:"not null;type:uuid"`
	UpdatedBy    string    `gorm:"not null;type:uuid"`
	CreatedAt    time.Time `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
	DeletedAt    gorm.DeletedAt
}

// CourseDraft exists only for pending edits after the first publication.
type CourseDraft struct {
	ID             uint64 `gorm:"primaryKey"`
	CourseID       uint64 `gorm:"not null;uniqueIndex"`
	OrganizationID uint64 `gorm:"not null"`
	CourseContent
}

type CourseCategory struct {
	ID             uint64    `gorm:"primaryKey"`
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_course_category_name"`
	Name           string    `gorm:"not null;uniqueIndex:uk_course_category_name;check:course_category_name_check,trim(name) <> ''"`
	SortOrder      int32     `gorm:"not null;default:0"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

type CourseChapter struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null"`
	CourseID       uint64 `gorm:"not null;uniqueIndex:uk_course_chapter_position"`
	IsDraft        bool   `gorm:"not null;default:false;uniqueIndex:uk_course_chapter_position"`
	// SourceID links a pending edit to the existing chapter whose ID survives publication.
	SourceID     *uint64
	Position     int    `gorm:"not null;uniqueIndex:uk_course_chapter_position"`
	Title        string `gorm:"not null"`
	Kind         string `gorm:"not null;check:course_chapter_kind_check,kind IN ('text','pdf')"`
	ContentHTML  *string
	AttachmentID *uint64 `gorm:"index"`
	// PDF chapters use the source directly. DOCX chapters reference an immutable rendered copy.
	PreviewAttachmentID *uint64
	ConvertStatus       string
	ConvertError        string
}

// CourseEnrollment records a learner's enrollment in a course.
type CourseEnrollment struct {
	ID                  uint64 `gorm:"primaryKey"`
	OrganizationID      uint64 `gorm:"not null;index:idx_course_learning_owner"`
	UserID              string `gorm:"type:uuid;not null;index:idx_course_learning_owner;uniqueIndex:uk_course_enrollment_user_course"`
	CourseID            uint64 `gorm:"not null;uniqueIndex:uk_course_enrollment_user_course"`
	LastOpenedChapterID *uint64
	LastOpenedAt        *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// CourseReadingPosition is scoped to the learner's enrollment and source revision.
type CourseReadingPosition struct {
	ID             uint64 `gorm:"primaryKey"`
	OrganizationID uint64 `gorm:"not null;uniqueIndex:uk_course_position"`
	EnrollmentID   uint64 `gorm:"not null;uniqueIndex:uk_course_position"`
	ChapterID      uint64 `gorm:"not null;uniqueIndex:uk_course_position"`
	AttachmentID   uint64 `gorm:"not null"`
	Page           int
	Offset         float64
	UpdatedAt      time.Time
}
