package http

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/logging"
	"learnify/server/internal/pkg/httpx"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// handle adapts API handlers that return errors to Gin.
func handle(handler func(*gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := handler(c); err != nil {
			writeError(c, err)
		}
	}
}

func writeError(c *gin.Context, err error) {
	var codeError *httpx.CodeError
	if !errors.As(err, &codeError) {
		var pgError *pgconn.PgError
		switch {
		case strings.Contains(err.Error(), "organization_member_limit"):
			codeError = httpx.NewError(httpx.CodeConflict, "学员名额已满，请先停用不再使用的账号或升级套餐")
		case strings.Contains(err.Error(), "organization_storage_limit"):
			codeError = httpx.NewError(httpx.CodeConflict, "组织存储空间不足")
		case errors.Is(err, gorm.ErrRecordNotFound):
			codeError = httpx.NewError(httpx.CodeNotFound, "记录不存在")
		case errors.Is(err, gorm.ErrDuplicatedKey),
			errors.As(err, &pgError) && pgError.Code == "23505":
			codeError = httpx.NewError(httpx.CodeConflict, "记录已存在")
		default:
			attrs := append(middleware.RequestFields(c), logging.Error(err))
			slog.Error("unhandled http error", attrs...)
			codeError = httpx.NewError(httpx.CodeInternal, "服务暂时不可用")
		}
	}
	httpx.Abort(c, codeError)
}

func recoverPanic(c *gin.Context, recovered any) {
	err, ok := recovered.(error)
	if !ok {
		err = errors.New("http handler panicked")
	}
	attrs := append(middleware.RequestFields(c), logging.Error(err))
	slog.Error("http panic recovered", attrs...)
	httpx.Abort(c, httpx.NewError(httpx.CodeInternal, "服务暂时不可用"))
}

func methodNotAllowed(c *gin.Context) {
	// Gin populates Allow with the registered methods for this path.
	c.Header("Allow", http.MethodOptions+", "+c.Writer.Header().Get("Allow"))
	if c.Request.Method == http.MethodOptions {
		c.Status(http.StatusNoContent)
		return
	}
	httpx.Abort(c, httpx.NewError(httpx.CodeMethodNotAllowed, "请求方法不允许"))
}
