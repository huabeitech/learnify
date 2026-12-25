package dto

import "time"

type ReviewFilter struct {
	PageQuery
	Collection string
	Keyword    string
	PracticeID uint64
	ItemID     uint64
}

type ReviewSource struct {
	PracticeID uint64 `json:"practiceId"`
	Title      string `json:"title"`
}

type ReviewItem struct {
	ReviewSource
	Question
	ItemID      uint64     `json:"itemId"`
	Unavailable bool       `json:"unavailable,omitempty"`
	Favorite    bool       `json:"favorite"`
	Mastered    bool       `json:"mastered"`
	Mistakes    int        `json:"mistakes"`
	LastWrong   *time.Time `json:"lastWrong,omitempty"`
	Submitted   bool       `json:"submitted"`
	CanReview   bool       `json:"canReview"`
}

type ReviewList struct {
	PageResult[ReviewItem]
	Sources   []ReviewSource `json:"sources"`
	Pending   int            `json:"pending"`
	Mastered  int            `json:"mastered"`
	Available int            `json:"available"`
}

type ReviewAttempt struct {
	Answer      *Answer   `json:"answer"`
	Correct     *bool     `json:"correct,omitempty"`
	SubmittedAt time.Time `json:"submittedAt"`
	Review      bool      `json:"review"`
}

type ReviewSubmission struct {
	ItemID       uint64    `json:"itemId"`
	SubmissionID string    `json:"submissionId"`
	UpdatedAt    time.Time `json:"updatedAt"`
	Answer       *Answer   `json:"answer"`
}

type ReviewDetail struct {
	ReviewItem
	Latest *ReviewAttempt `json:"latest,omitempty"`
}
