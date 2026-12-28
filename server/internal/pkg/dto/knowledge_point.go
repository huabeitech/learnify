package dto

import "time"

type KnowledgePointInput struct {
	UpdatedAt   time.Time `json:"updatedAt"`
	ParentID    *uint64   `json:"parentId"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	SortOrder   *int32    `json:"sortOrder"`
}

type KnowledgePoint struct {
	ID          uint64    `json:"id"`
	ParentID    *uint64   `json:"parentId"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SortOrder   int32     `json:"sortOrder"`
	CreatedAt   time.Time `json:"createdAt"`
	CreatedBy   string    `json:"createdBy"`
	UpdatedAt   time.Time `json:"updatedAt"`
	UpdatedBy   string    `json:"updatedBy"`
}
