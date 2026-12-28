package dto

import (
	"encoding/json"
	"time"

	kind "learnify/shared/question/enums"
	gen "learnify/shared/questiongen"
)

type GenerateQuestionsRequest struct {
	Counts map[kind.QuestionKind]int `json:"counts,omitempty"`
	Total  int                       `json:"total,omitempty"`

	ID       uint64   `json:"id"`
	Revision int      `json:"revision"`
	Prompt   string   `json:"prompt"`
	Focus    string   `json:"focus"`
	Key      string   `json:"key"`
	Chapters []uint64 `json:"chapters"`
}

type QuestionStudioActionRequest struct {
	Revision   int       `json:"revision"`
	Restore    int       `json:"restore"`
	Title      string    `json:"title"`
	Key        string    `json:"key"`
	Points     int       `json:"points"`
	Question   *Question `json:"question"`
	Item       *gen.Item `json:"item"`
	Paper      bool      `json:"paper"`
	CategoryID *uint64   `json:"categoryId"`
}

type QuestionStudioTurn struct {
	Prompt   string `json:"prompt"`
	Reply    string `json:"reply"`
	Files    string `json:"files"`
	Focus    string `json:"focus"`
	Revision *int   `json:"revision"`
}

type QuestionStudioSummary struct {
	ID        uint64               `json:"id"`
	Title     string               `json:"title"`
	Items     []gen.Item           `json:"items"`
	Revision  int                  `json:"revision"`
	Status    string               `json:"status"`
	Turns     []QuestionStudioTurn `json:"turns,omitempty"`
	Sources   []string             `json:"sources,omitempty"`
	PaperID   *uint64              `json:"paperId,omitempty"`
	UpdatedAt time.Time            `json:"updatedAt"`
	ExpiresAt time.Time            `json:"expiresAt"`
}

type QuestionStudioResponse struct {
	QuestionStudioSummary
	Preview  json.RawMessage `json:"preview"`
	Editable []Question      `json:"editable"`
}
