package params

import (
	"math"
	"strconv"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
)

// QueryParams reads URL parameters and preserves the distinction between absent and empty values.
type QueryParams struct {
	ctx *gin.Context
}

func NewQueryParams(ctx *gin.Context) QueryParams {
	return QueryParams{ctx: ctx}
}

func (q QueryParams) Get(name string) string {
	return q.ctx.Query(name)
}

func (q QueryParams) Lookup(name string) (string, bool) {
	return q.ctx.GetQuery(name)
}

func (q QueryParams) Page() (dto.PageQuery, error) {
	return q.PageWithDefault(dto.DefaultPageSize)
}

func (q QueryParams) PageWithDefault(defaultSize int) (dto.PageQuery, error) {
	page := dto.PageQuery{Page: 1, PageSize: defaultSize}
	for _, param := range []struct {
		name   string
		target *int
		max    int
	}{
		{"page", &page.Page, math.MaxInt / dto.MaxPageSize},
		{"pageSize", &page.PageSize, dto.MaxPageSize},
	} {
		raw, exists := q.Lookup(param.name)
		if !exists {
			continue
		}
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > param.max {
			return dto.PageQuery{}, httpx.NewError(httpx.CodeInvalidParam, "分页参数错误")
		}
		*param.target = value
	}
	return page, nil
}
