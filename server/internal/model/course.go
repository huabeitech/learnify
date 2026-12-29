package model

import (
	"learnify/server/internal/pkg/enums"
	"time"

	"gorm.io/gorm"
)

const (
	CourseCompletionManual   = "manual"
	CourseCompletionDuration = "duration"
	CourseStatusDraft        = "draft"
	CourseStatusListed       = "listed"
	CourseStatusUnlisted     = "unlisted"
)

type CourseContent struct {
	Standalone             bool    // 独立课件课程
	Title                  string  `gorm:"not null"` // 课程标题
	Summary                string  // 课程摘要
	Introduction           string  // 课程介绍
	CoverURL               string  // 封面地址
	CoverStorageType       string  // 封面存储类型
	CoverObjectKey         string  // 封面对象存储键
	Sequential             bool    `gorm:"not null;default:false"`  // 是否按顺序学习
	CompletionMode         string  `gorm:"not null;default:manual"` // 章节完成方式
	DefaultRequiredSeconds int     `gorm:"not null;default:300"`    // 默认章节最低学习时长（秒）
	FinalExamID            *string `gorm:"type:uuid"`               // 结业考核ID，空表示无需考核
}

type Course struct {
	ID             uint64         `gorm:"primaryKey"`                                                                               // 课程ID
	OrganizationID uint64         `gorm:"not null;index:idx_console_course_org;index:idx_course_org_category"`                      // 所属组织ID
	CategoryID     *uint64        `gorm:"index:idx_course_org_category"`                                                            // 课程分类ID
	Status         string         `gorm:"not null;default:draft;check:course_status_check,status IN ('draft','listed','unlisted')"` // 上架状态
	CourseContent                 // 课程展示内容
	PublishedBy    *string        `gorm:"type:uuid"` // 发布人ID
	PublishedAt    *time.Time     // 发布时间
	ViewCount      int64          `gorm:"not null;default:0"` // 浏览次数
	LearnerCount   int64          `gorm:"not null;default:0"` // 学习人数
	CreatedBy      string         `gorm:"not null;type:uuid"` // 创建人ID
	CreatedAt      time.Time      `gorm:"not null"`           // 创建时间
	UpdatedBy      string         `gorm:"not null;type:uuid"` // 更新人ID
	UpdatedAt      time.Time      `gorm:"not null"`           // 更新时间
	DeletedAt      gorm.DeletedAt // 软删除时间
}

// CourseDraft exists only for pending edits after the first publication.
type CourseDraft struct {
	ID             uint64 `gorm:"primaryKey"`           // 草稿ID
	OrganizationID uint64 `gorm:"not null"`             // 所属组织ID
	CourseID       uint64 `gorm:"not null;uniqueIndex"` // 所属课程ID
	CourseContent         // 待发布的课程内容
}

type CourseCategory struct {
	ID             uint64    `gorm:"primaryKey"`                                                                                     // 课程分类ID
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_course_category_name"`                                                   // 所属组织ID
	Name           string    `gorm:"not null;uniqueIndex:uk_course_category_name;check:course_category_name_check,trim(name) <> ''"` // 分类名称
	SortOrder      int32     `gorm:"not null;default:0"`                                                                             // 排序值
	CreatedAt      time.Time `gorm:"not null"`                                                                                       // 创建时间
	UpdatedAt      time.Time `gorm:"not null"`                                                                                       // 更新时间
}

type CourseChapter struct {
	ID                  uint64           `gorm:"primaryKey"`                                                    // 章节ID
	OrganizationID      uint64           `gorm:"not null"`                                                      // 所属组织ID
	CourseID            uint64           `gorm:"not null;uniqueIndex:uk_course_chapter_position"`               // 课程ID
	IsDraft             bool             `gorm:"not null;default:false;uniqueIndex:uk_course_chapter_position"` // 是否为草稿章节
	SourceID            *uint64          // 草稿对应的原章节ID，发布时沿用该ID
	Position            int              `gorm:"not null;uniqueIndex:uk_course_chapter_position"`                      // 章节顺序
	Title               string           `gorm:"not null"`                                                             // 章节标题
	Kind                enums.LessonKind `gorm:"not null;check:ck_course_chapter_kind,kind IN ('text','pdf','scorm')"` // 章节类型
	ScormPackageID      *uint64          `gorm:"index"`                                                                // 课件包 ID
	ScormRule           string           // 课件完成条件
	RequiredSeconds     *int             // 最低学习时长（秒），为空时继承课程设置
	ContentHTML         *string          // 图文章节正文
	AttachmentID        *uint64          `gorm:"index"` // 源文件附件ID
	PreviewAttachmentID *uint64          // DOCX转换后的预览附件ID，PDF直接使用源文件
	ConvertStatus       string           // 预览转换状态
	ConvertError        string           // 转换失败原因
}

// CourseEnrollment records a learner's enrollment in a course.
type CourseEnrollment struct {
	ID                  uint64     `gorm:"primaryKey"`                                                                                      // 选课记录ID
	OrganizationID      uint64     `gorm:"not null;index:idx_course_learning_owner"`                                                        // 所属组织ID
	UserID              string     `gorm:"type:uuid;not null;index:idx_course_learning_owner;uniqueIndex:uk_course_enrollment_user_course"` // 学员ID
	CourseID            uint64     `gorm:"not null;uniqueIndex:uk_course_enrollment_user_course"`                                           // 课程ID
	StartedAt           *time.Time // 首次学习时间
	ChaptersCompletedAt *time.Time // 学完全部章节的时间
	PassedAttemptID     *string    `gorm:"type:uuid"` // 结业考核通过记录ID
	CompletedAt         *time.Time // 课程完成时间
	LastOpenedChapterID *uint64    // 最近打开的章节ID
	LastOpenedAt        *time.Time // 最近打开章节的时间
	CreatedAt           time.Time  // 创建时间
	UpdatedAt           time.Time  // 更新时间
}

type CourseChapterProgress struct {
	ID             uint64     `gorm:"primaryKey"`                                                                         // 章节学习记录ID
	OrganizationID uint64     `gorm:"not null;index:idx_progress_org_chapter"`                                            // 所属组织ID
	EnrollmentID   uint64     `gorm:"not null;uniqueIndex:uk_progress_enrollment_chapter"`                                // 选课记录ID
	ChapterID      uint64     `gorm:"not null;uniqueIndex:uk_progress_enrollment_chapter;index:idx_progress_org_chapter"` // 章节ID
	StudySeconds   int64      `gorm:"not null;default:0"`                                                                 // 累计有效学习时长（秒）
	StartedAt      time.Time  `gorm:"not null"`                                                                           // 首次学习时间
	LastStudiedAt  time.Time  `gorm:"not null"`                                                                           // 最近学习时间
	CompletedAt    *time.Time // 章节完成时间
}

// CourseReadingPosition is scoped to the learner's enrollment and source revision.
type CourseReadingPosition struct {
	ID             uint64    `gorm:"primaryKey"`                              // 阅读位置ID
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_course_position"` // 所属组织ID
	EnrollmentID   uint64    `gorm:"not null;uniqueIndex:uk_course_position"` // 选课记录ID
	ChapterID      uint64    `gorm:"not null;uniqueIndex:uk_course_position"` // 章节ID
	AttachmentID   uint64    `gorm:"not null"`                                // 标识文件版本的源附件ID
	Page           int       // 阅读页码
	Offset         float64   // 页内偏移比例（0到1）
	UpdatedAt      time.Time // 更新时间
}

type DailyStudy struct {
	ID             uint64 `gorm:"primaryKey"`                                    // 记录ID
	OrganizationID uint64 `gorm:"not null;uniqueIndex:uk_daily_study"`           // 所属组织ID
	UserID         string `gorm:"type:uuid;not null;uniqueIndex:uk_daily_study"` // 学员ID
	Day            string `gorm:"size:10;not null;uniqueIndex:uk_daily_study"`   // 服务端本地日期 YYYY-MM-DD
	Seconds        int64  `gorm:"not null"`                                      // 当日有效学习时长（秒）
}
