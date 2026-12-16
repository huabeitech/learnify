package params

import (
	"strconv"

	"learnify/server/internal/pkg/httpx"
)

// QueryFilter explicitly binds an allowed URL parameter to a typed input.
type QueryFilter struct {
	name      string
	read      func(string) error
	skipEmpty bool
}

func Filter[T any](name string, target *T, parse func(string) (T, error)) QueryFilter {
	return QueryFilter{
		name: name,
		read: func(raw string) error {
			value, err := parse(raw)
			if err == nil {
				*target = value
			}
			return err
		},
	}
}

// IgnoringEmpty keeps compatibility with filters that treat an empty value as omitted.
func (f QueryFilter) IgnoringEmpty() QueryFilter {
	f.skipEmpty = true
	return f
}

func (q QueryParams) ReadFilters(filters ...QueryFilter) error {
	for _, filter := range filters {
		value, exists := q.Lookup(filter.name)
		if !exists || (value == "" && filter.skipEmpty) {
			continue
		}
		if err := filter.read(value); err != nil {
			return err
		}
	}
	return nil
}

func PositiveUint64(message string) func(string) (uint64, error) {
	return func(raw string) (uint64, error) {
		value, err := strconv.ParseUint(raw, 10, 64)
		if err != nil || value == 0 {
			return 0, httpx.NewError(httpx.CodeInvalidParam, message)
		}
		return value, nil
	}
}
