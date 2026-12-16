package dto

const DefaultPageSize = 10
const MaxPageSize = 100

type PageQuery struct {
	Page     int
	PageSize int
}

func (q PageQuery) Offset() int { return (q.Page - 1) * q.PageSize }

type PageResult[T any] struct {
	Items []T   `json:"items"`
	Total int64 `json:"total"`
}

func NewPageResult[T any](items []T, total int64) PageResult[T] {
	if items == nil {
		items = []T{}
	}
	return PageResult[T]{Items: items, Total: total}
}
