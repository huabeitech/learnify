package model

import (
	"time"

	"learnify/shared/question/answers"
)

type PracticeReview struct {
	ID             uint64     `gorm:"primaryKey"`                                        // 复习状态ID
	OrganizationID uint64     `gorm:"not null;uniqueIndex:uk_practice_review"`           // 所属组织ID
	UserID         string     `gorm:"type:uuid;not null;uniqueIndex:uk_practice_review"` // 学员ID
	QuestionID     string     `gorm:"type:uuid;not null;uniqueIndex:uk_practice_review"` // 题库试题ID
	FavoriteItemID *uint64    // 收藏来源练习题目ID
	FavoritedAt    *time.Time // 收藏时间
	MasteredAt     *time.Time // 最近标记掌握时间
	RemovedAt      *time.Time // 最近移出错题本时间
}

type PracticeReviewAnswer struct {
	ID             uint64            `gorm:"primaryKey"`                                                                // 记录ID
	OrganizationID uint64            `gorm:"not null;index:idx_review_user"`                                            // 所属组织ID
	UserID         string            `gorm:"type:uuid;not null;index:idx_review_user;uniqueIndex:uk_review_submission"` // 学员ID
	PracticeItemID uint64            `gorm:"not null;index:idx_review_user"`                                            // 来源练习题目ID
	SubmissionID   *string           `gorm:"type:uuid;uniqueIndex:uk_review_submission"`                                // 复习提交标识，原练习归档为空
	Answer         *answers.Response `gorm:"serializer:json;type:jsonb;not null"`                                       // 提交答案
	IsCorrect      *bool             // 是否答对
	SubmittedAt    time.Time         `gorm:"not null"` // 提交时间
}
