package model

import (
	"time"

	"learnify/shared/question/answers"
)

type Practice struct {
	ID             uint64     `gorm:"primaryKey"`             // 练习ID
	OrganizationID uint64     `gorm:"not null;index"`         // 所属组织ID
	Title          string     `gorm:"not null"`               // 练习标题
	Description    string     `gorm:"not null"`               // 练习说明
	AllowStudy     bool       `gorm:"not null;default:false"` // 是否允许学习模式
	PublishedAt    *time.Time // 发布时间
	DeadlineAt     *time.Time // 练习截止时间
	CreatedBy      string     `gorm:"not null;type:uuid"` // 创建人ID
	CreatedAt      time.Time  // 创建时间
	UpdatedAt      time.Time  // 更新时间
}

type PracticeItem struct {
	ID             uint64 `gorm:"primaryKey"`                                                                 // 练习题目ID
	OrganizationID uint64 `gorm:"not null;index"`                                                             // 所属组织ID
	PracticeID     uint64 `gorm:"not null;uniqueIndex:uk_practice_position;uniqueIndex:uk_practice_question"` // 练习ID
	QuestionID     string `gorm:"type:uuid;not null;uniqueIndex:uk_practice_question"`                        // 题库试题ID
	Position       int    `gorm:"not null;uniqueIndex:uk_practice_position"`                                  // 题目顺序
}

type PracticeAudience struct {
	ID             uint64    `gorm:"primaryKey"`                                                                                                                                                                                                                                                    // 练习范围记录ID
	OrganizationID uint64    `gorm:"not null;index"`                                                                                                                                                                                                                                                // 所属组织ID
	PracticeID     uint64    `gorm:"not null;uniqueIndex:uk_practice_user;uniqueIndex:uk_practice_department;uniqueIndex:uk_practice_all,where:target_type = 'all'"`                                                                                                                                // 练习ID
	TargetType     string    `gorm:"not null;check:ck_practice_target,(target_type='user' AND user_id IS NOT NULL AND department_id IS NULL) OR (target_type='department' AND user_id IS NULL AND department_id IS NOT NULL) OR (target_type='all' AND user_id IS NULL AND department_id IS NULL)"` // 范围类型
	UserID         *string   `gorm:"type:uuid;uniqueIndex:uk_practice_user;index"`                                                                                                                                                                                                                  // 指定用户ID
	DepartmentID   *uint64   `gorm:"uniqueIndex:uk_practice_department;index"`                                                                                                                                                                                                                      // 指定部门ID
	CreatedBy      string    `gorm:"not null;type:uuid"`                                                                                                                                                                                                                                            // 创建人ID
	CreatedAt      time.Time // 创建时间
}

type PracticeProgress struct {
	ID                       uint64     `gorm:"primaryKey"`                                          // 练习进度ID
	OrganizationID           uint64     `gorm:"not null;index"`                                      // 所属组织ID
	PracticeID               uint64     `gorm:"not null;uniqueIndex:uk_practice_progress"`           // 练习ID
	UserID                   string     `gorm:"type:uuid;not null;uniqueIndex:uk_practice_progress"` // 学员ID
	Round                    int        `gorm:"not null;default:1"`                                  // 当前练习轮次
	StartedAt                time.Time  `gorm:"not null"`                                            // 开始练习时间
	CompletedAt              *time.Time // 本轮完成时间
	FirstCompletedAt         *time.Time // 首次完成时间
	FirstCompletedCount      int64      `gorm:"not null;default:0"` // 首次完成时的题目数
	FirstCompletedEssayCount int64      `gorm:"not null;default:0"` // 首次完成时的主观题数
	FirstCompletedCorrect    int64      `gorm:"not null;default:0"` // 首次完成时的答对题数
	ArchivedAnswered         int64      `gorm:"not null;default:0"` // 已重置轮次的累计答题数
}

type PracticeAnswer struct {
	ID             uint64            `gorm:"primaryKey"`                              // 作答记录ID
	OrganizationID uint64            `gorm:"not null;index"`                          // 所属组织ID
	ProgressID     uint64            `gorm:"not null;uniqueIndex:uk_practice_answer"` // 练习进度ID
	PracticeItemID uint64            `gorm:"not null;uniqueIndex:uk_practice_answer"` // 练习题目ID
	AttemptNo      int               `gorm:"not null;uniqueIndex:uk_practice_answer"` // 作答次数
	Answer         *answers.Response `gorm:"serializer:json;type:jsonb;not null"`     // 学员答案
	IsCorrect      *bool             // 是否答对
	SubmittedAt    time.Time         `gorm:"not null"` // 提交时间
}
