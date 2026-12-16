package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func TestHandlerErrorResponses(t *testing.T) {
	cases := []struct {
		name    string
		err     error
		status  int
		code    int
		message string
	}{
		{"business", httpx.NewError(httpx.CodeForbidden, "无权操作"), 403, httpx.CodeForbidden, "无权操作"},
		{
			"wrapped business",
			fmt.Errorf("context: %w", httpx.NewError(httpx.CodeConflict, "已发布")),
			409,
			httpx.CodeConflict,
			"已发布",
		},
		{
			"user validation",
			services.ErrInvalidRole,
			400,
			httpx.CodeInvalidParam,
			"invalid role ID",
		},
		{
			"wrapped validation",
			fmt.Errorf("context: %w", services.ErrInvalidPermission),
			400,
			httpx.CodeInvalidParam,
			"invalid permission code",
		},
		{
			"missing",
			fmt.Errorf("query: %w", gorm.ErrRecordNotFound),
			404,
			httpx.CodeNotFound,
			"记录不存在",
		},
		{
			"postgres duplicate",
			fmt.Errorf("create: %w", &pgconn.PgError{Code: "23505"}),
			409,
			httpx.CodeConflict,
			"记录已存在",
		},
		{"gorm duplicate", gorm.ErrDuplicatedKey, 409, httpx.CodeConflict, "记录已存在"},
		{"unknown", errors.New("database connection failed"), 500, httpx.CodeInternal, "服务暂时不可用"},
		{
			"password text is not validation",
			errors.New("database password authentication failed"),
			500,
			httpx.CodeInternal,
			"服务暂时不可用",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			router := gin.New()
			router.GET("/", handle(func(*gin.Context) error { return tc.err }))
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
			var body httpx.Body
			if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if response.Code != tc.status || body.Code != tc.code || body.Message != tc.message ||
				body.Data != nil {
				t.Fatalf("response = %d %s", response.Code, response.Body.String())
			}
		})
	}
}

func TestHandlerErrorPreservesData(t *testing.T) {
	router := gin.New()
	router.GET("/", handle(func(*gin.Context) error {
		return fmt.Errorf(
			"save: %w",
			httpx.NewErrorData(httpx.CodeInvalidParam, "参数错误", map[string]string{"field": "name"}),
		)
	}))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest("GET", "/", nil))
	var body struct {
		Code int               `json:"code"`
		Data map[string]string `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != 400 || body.Code != httpx.CodeInvalidParam || body.Data["field"] != "name" {
		t.Fatalf("response = %d %s", response.Code, response.Body.String())
	}
}
