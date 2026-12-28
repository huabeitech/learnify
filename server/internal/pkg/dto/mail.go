package dto

import "time"

type MailQuery struct {
	PageQuery
	Keyword, Status, Type, Start, End string
}

type MailSummary struct {
	ID               uint64     `json:"id"`
	OrganizationID   uint64     `json:"organizationId"`
	OrganizationName string     `json:"organizationName"`
	Recipient        string     `json:"recipient"`
	Subject          string     `json:"subject"`
	Type             string     `json:"type"`
	Status           string     `json:"status"`
	Attempts         int        `json:"attempts"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	SentAt           *time.Time `json:"sentAt"`
	CanResend        bool       `json:"canResend"`
}

type MailAttempt struct {
	Number     int        `json:"number"`
	Success    bool       `json:"success"`
	Error      string     `json:"error"`
	StartedAt  time.Time  `json:"startedAt"`
	FinishedAt *time.Time `json:"finishedAt"`
	Duration   int64      `json:"duration"`
}

type MailDetail struct {
	MailSummary
	Sender        string        `json:"sender"`
	Operator      string        `json:"operator"`
	Pending       bool          `json:"pending"`
	NextAttemptAt time.Time     `json:"nextAttemptAt"`
	LastError     string        `json:"lastError"`
	History       []MailAttempt `json:"history"`
	Preview       string        `json:"preview"`
}
