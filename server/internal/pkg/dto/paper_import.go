package dto

import (
	"learnify/server/internal/pkg/enums"
	"time"

	"learnify/shared/paperimport"
)

type PaperSourceBlock = paperimport.PaperSourceBlock
type PaperImportItem struct {
	DefaultPoints      bool     `json:"defaultPoints,omitempty"`
	Modified           bool     `json:"modified,omitempty"`
	Key                string   `json:"key"`
	Label              string   `json:"label"`
	Sources            []int    `json:"sources"`
	ExplanationSources []int    `json:"explanationSources,omitempty"`
	GradingSources     []int    `json:"gradingSources,omitempty"`
	AnswerSources      []int    `json:"answerSources"`
	Question           Question `json:"question"`
	Points             float64  `json:"points"`
	Excluded           bool     `json:"excluded"`
	Problem            string   `json:"problem,omitempty"`
}

type PaperImportDraft struct {
	Title string            `json:"title"`
	Items []PaperImportItem `json:"items"`
}

type PaperImportEvent struct {
	Kind string    `json:"kind"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

type PaperImportProgress struct {
	WaitingForWorker    bool               `json:"waitingForWorker,omitempty"`
	Events              []PaperImportEvent `json:"events,omitempty"`
	Activity            string             `json:"activity"`
	PagesRead           int                `json:"pagesRead"`
	TotalPages          int                `json:"totalPages,omitempty"`
	CanIgnoreUnreadable bool               `json:"canIgnoreUnreadable"`
}

type PaperImportSummary struct {
	Progress     PaperImportProgress     `json:"progress"`
	Title        string                  `json:"title"`
	ItemCount    int                     `json:"itemCount"`
	PendingCount int                     `json:"pendingCount"`
	TotalPoints  float64                 `json:"totalPoints"`
	Expired      bool                    `json:"expired"`
	ID           uint64                  `json:"id"`
	Materials    []PaperMaterial         `json:"materials"`
	MatchedCount int                     `json:"matchedCount"`
	Status       enums.PaperImportStatus `json:"status"`
	Error        string                  `json:"error"`
	Revision     int                     `json:"revision"`
	PaperID      uint64                  `json:"paperId"`
	CreatedAt    time.Time               `json:"createdAt"`
	ExpiresAt    time.Time               `json:"expiresAt"`
}

type PaperImportDetail struct {
	PaperImportSummary
	Images map[string]string  `json:"images,omitempty"`
	Blocks []PaperSourceBlock `json:"blocks"`
	Draft  PaperImportDraft   `json:"draft"`
}

type PaperMaterial = paperimport.PaperMaterial

type SavePaperImportRequest struct {
	Revision int              `json:"revision"`
	Order    []string         `json:"order"`
	Draft    PaperImportDraft `json:"draft"`
}
