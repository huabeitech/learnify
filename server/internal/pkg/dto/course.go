package dto

import (
	"time"

	"learnify/server/internal/pkg/enums"
)

type CourseStats struct {
	ViewCount    int64 `json:"viewCount"`
	LearnerCount int64 `json:"learnerCount"`
}

type CourseListItem struct {
	CourseStats
	Status      string    `json:"status"`
	HasChanges  bool      `json:"hasChanges"`
	ID          uint64    `json:"id"`
	CategoryID  *uint64   `json:"categoryId"`
	CoverURL    string    `json:"coverUrl"`
	Summary     string    `json:"summary"`
	Standalone  bool      `json:"standalone"`
	LessonCount int       `json:"lessonCount"`
	Title       string    `json:"title"`
	UpdatedBy   string    `json:"updatedBy"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type CourseEnrollmentRecord struct {
	LearningProgress
	ID                     uint64     `json:"id"`
	Avatar                 string     `json:"avatar"`
	Name                   string     `json:"name"`
	DepartmentName         string     `json:"departmentName"`
	Title                  string     `json:"title"`
	EnrolledAt             time.Time  `json:"enrolledAt"`
	LastOpenedAt           *time.Time `json:"lastOpenedAt,omitempty"`
	LastOpenedChapterTitle string     `json:"lastOpenedChapterTitle,omitempty"`
}

type CourseEnrollmentFilter struct {
	State                         string
	CompletedFrom, CompletedUntil time.Time
	Learner                       string
	Title                         string
	Department                    string
	From                          time.Time
	Until                         time.Time
}

type CourseCategory struct {
	NamedItem
	SortOrder int32 `json:"sortOrder"`
	Count     int64 `json:"count"`
}

type CourseCategoryOverview struct {
	Categories    []CourseCategory `json:"categories"`
	Total         int64            `json:"total"`
	Uncategorized int64            `json:"uncategorized"`
}

type CourseDetail struct {
	Sequential             bool   `json:"sequential"`
	Standalone             bool   `json:"standalone"`
	CompletionMode         string `json:"completionMode"`
	DefaultRequiredSeconds int    `json:"defaultRequiredSeconds"`

	Title        string         `json:"title"`
	CoverURL     string         `json:"coverUrl"`
	Summary      string         `json:"summary"`
	Introduction string         `json:"introduction"`
	LessonCount  int            `json:"lessonCount"`
	Lessons      []CourseLesson `json:"lessons"`
}

type SavedCourseDraft struct {
	FinalPaperTitle string           `json:"finalPaperTitle,omitempty"`
	FinalExamConfig *FinalExamConfig `json:"finalExamConfig,omitempty"`
	PublishIssue    string           `json:"publishIssue"`
	CourseID        uint64           `json:"courseId"`
	CategoryID      *uint64          `json:"categoryId"`
	CourseDetail
	Status     string    `json:"status"`
	HasChanges bool      `json:"hasChanges"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

type CourseDocument struct {
	Hint   string `json:"hint,omitempty"`
	ID     uint64 `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

type ReadingPosition struct {
	AttachmentID uint64  `json:"attachmentId"`
	Page         int     `json:"page"`
	Offset       float64 `json:"offset"`
}

type CourseLesson struct {
	Scorm           *ScormPackage `json:"scorm,omitempty"`
	ScormRule       string        `json:"scormRule,omitempty"`
	ScormResults    []ScormResult `json:"scormResults,omitempty"`
	RequiredSeconds *int          `json:"requiredSeconds"`
	Locked          bool          `json:"locked,omitempty"`
	ChapterProgress

	ConvertStatus string           `json:"convertStatus,omitempty"`
	ConvertError  string           `json:"convertError,omitempty"`
	Position      *ReadingPosition `json:"position,omitempty"`

	ID             uint64           `json:"id"`
	Title          string           `json:"title"`
	Kind           enums.LessonKind `json:"kind"`
	Content        *string          `json:"content"`
	AttachmentID   *uint64          `json:"attachmentId"`
	AttachmentName string           `json:"attachmentName"`
}

type CourseDraftInput struct {
	FinalExamConfig        *FinalExamConfig `json:"finalExamConfig,omitempty"`
	Sequential             bool             `json:"sequential"`
	Standalone             bool             `json:"standalone"`
	CompletionMode         string           `json:"completionMode"`
	DefaultRequiredSeconds int              `json:"defaultRequiredSeconds"`

	CategoryID    *uint64             `json:"categoryId"`
	Summary       string              `json:"summary"`
	Introduction  *string             `json:"introduction"`
	RemoveCover   bool                `json:"removeCover"`
	BaseUpdatedAt time.Time           `json:"baseUpdatedAt"`
	Title         string              `json:"title"`
	Lessons       []CourseLessonInput `json:"lessons"`
}

type CourseLessonInput struct {
	ScormPackageID  uint64 `json:"scormPackageId"`
	ScormRule       string `json:"scormRule"`
	RequiredSeconds *int   `json:"requiredSeconds"`

	ID           uint64           `json:"id"`
	Title        string           `json:"title"`
	Kind         enums.LessonKind `json:"kind"`
	Content      string           `json:"content"`
	AttachmentID uint64           `json:"attachmentId"`
	UploadKey    string           `json:"uploadKey"`
}

type LearningItem struct {
	CourseID   uint64     `json:"courseId"`
	Standalone bool       `json:"standalone"`
	Library    bool       `json:"library,omitempty"`
	Required   bool       `json:"required"`
	DeadlineAt *time.Time `json:"deadlineAt,omitempty"`
	LearningProgress
	CourseStats
	Listed       bool   `json:"listed"`
	ID           uint64 `json:"id"`
	Title        string `json:"title"`
	Summary      string `json:"summary,omitempty"`
	Introduction string `json:"introduction,omitempty"`
	CoverURL     string `json:"coverUrl,omitempty"`
	LessonCount  int    `json:"lessonCount"`
}
type LearningDetail struct {
	CourseID     uint64              `json:"courseId,omitempty"`
	Requirements []CourseRequirement `json:"requirements,omitempty"`
	LearningProgress
	LastChapterID uint64 `json:"lastChapterId,omitempty"`
	CourseStats
	CourseDetail
	EnrollmentID uint64 `json:"enrollmentId,omitempty"`
}

type ChapterProgress struct {
	StudySeconds int64      `json:"studySeconds"`
	StartedAt    *time.Time `json:"startedAt,omitempty"`
	CompletedAt  *time.Time `json:"completedAt,omitempty"`
}
type LearningProgress struct {
	FinalExam *FinalExam `json:"finalExam,omitempty"   gorm:"-"`
	ChapterProgress
	ChapterCount          int     `json:"chapterCount"`
	CompletedChapterCount int     `json:"completedChapterCount"`
	Progress              float64 `json:"progress"`
}
type StudyInput struct {
	BaseSeconds *int64 `json:"baseSeconds,omitempty"` // 本次计时前服务端已确认的章节学习秒数
	Seconds     int    `json:"seconds"`
	Complete    bool   `json:"complete"`
}
type StudyResult struct {
	ChapterProgress
	CourseCompleted bool `json:"courseCompleted"`
}
