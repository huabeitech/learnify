package model

import (
	"time"

	"learnify/shared/question/answers"
)

type QuestionFavorite struct {
	ID             uint64    `gorm:"primaryKey"`                                          // 收藏ID
	OrganizationID uint64    `gorm:"not null;uniqueIndex:uk_question_favorite"`           // 所属组织ID
	UserID         string    `gorm:"type:uuid;not null;uniqueIndex:uk_question_favorite"` // 学员ID
	QuestionID     string    `gorm:"type:uuid;not null;uniqueIndex:uk_question_favorite"` // 试题ID
	PracticeID     uint64    `gorm:"not null"`                                            // 收藏来源练习ID
	CreatedAt      time.Time // 收藏时间
}

type QuestionMistake struct {
	ID               uint64            `gorm:"primaryKey"`                                         // 错题ID
	OrganizationID   uint64            `gorm:"not null;uniqueIndex:uk_question_mistake"`           // 所属组织ID
	UserID           string            `gorm:"type:uuid;not null;uniqueIndex:uk_question_mistake"` // 学员ID
	QuestionID       string            `gorm:"type:uuid;not null;uniqueIndex:uk_question_mistake"` // 试题ID
	PracticeID       uint64            `gorm:"not null"`                                           // 最近答错的来源练习ID
	WrongCount       int               `gorm:"not null"`                                           // 累计答错次数
	LastWrongAt      time.Time         `gorm:"not null"`                                           // 最近答错时间
	LastAnswer       *answers.Response `gorm:"serializer:json;type:jsonb;not null"`                // 最近一次作答内容
	LastCorrect      bool              `gorm:"not null"`                                           // 最近一次是否答对
	LastAnsweredAt   time.Time         `gorm:"not null"`                                           // 最近作答时间
	LastSubmissionID *string           `gorm:"type:uuid"`                                          // 最近一次独立复习的请求标识，原练习作答为空
	MasteredAt       *time.Time        // 标记掌握时间
	CreatedAt        time.Time         // 首次收录时间
	UpdatedAt        time.Time         // 更新时间
}
