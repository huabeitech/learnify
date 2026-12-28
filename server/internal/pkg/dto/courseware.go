package dto

import (
	"time"

	cw "learnify/shared/courseware"
)

type CoursewareResponse struct {
	DraftID     uint64             `json:"draftId,omitempty"`
	DraftTitle  string             `json:"draftTitle,omitempty"`
	DraftIssue  string             `json:"draftIssue,omitempty"`
	Issue       string             `json:"issue,omitempty"`
	Sources     []CoursewareSource `json:"sources,omitempty"`
	Files       []string           `json:"files,omitempty"`
	Partial     string             `json:"partial,omitempty"`
	Prompt      string             `json:"prompt,omitempty"`
	Turns       []cw.Turn          `json:"turns,omitempty"`
	ID          uint64             `json:"id"`
	Title       string             `json:"title"`
	Status      string             `json:"status"`
	Progress    int                `json:"progress"`
	Activity    string             `json:"activity"`
	Revision    int                `json:"revision"`
	UpdatedAt   time.Time          `json:"updatedAt"`
	Legacy      bool               `json:"legacy,omitempty"`
	Activities  []string           `json:"activities,omitempty"`
	Subtitle    string             `json:"subtitle,omitempty"`
	CourseTitle string             `json:"courseTitle,omitempty"`
}

type CoursewareSource struct {
	ID   uint64 `json:"id"`
	Name string `json:"name"`
}

type CoursewareActionRequest struct {
	BaseRevision *int   `json:"baseRevision"`
	TurnID       uint64 `json:"turnId"`
	DraftID      uint64 `json:"draftId"`
	Revision     int    `json:"revision"`
	Name         string `json:"name"`
	Instruction  string `json:"instruction"`
	Key          string `json:"key"`
}
