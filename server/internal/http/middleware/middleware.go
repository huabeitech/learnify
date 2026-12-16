package middleware

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"learnify/server/internal/pkg/httpx"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const requestIDHeader = "X-Request-ID"

func RequestID(c *gin.Context) {
	id := c.GetHeader(requestIDHeader)
	if id == "" {
		id = uuid.NewString()
	}
	c.Header(requestIDHeader, id)
}

func Gzip() gin.HandlerFunc {
	return gzip.Gzip(
		gzip.DefaultCompression,
		gzip.WithCustomShouldCompressFn(func(c *gin.Context) bool {
			if strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
				return true
			}
			c.Writer.Header().Add("Vary", "Accept-Encoding")
			return false
		}),
	)
}

func Logger(c *gin.Context) {
	started := time.Now()
	c.Next()

	path := c.FullPath()
	if path == "" {
		path = c.Request.URL.Path
	}
	attrs := []any{
		"request_id", c.Writer.Header().Get(requestIDHeader),
		"method", c.Request.Method,
		"path", path,
		"status", c.Writer.Status(),
		"latency_ms", time.Since(started).Milliseconds(),
		"remote_ip", c.ClientIP(),
	}
	if c.Writer.Status() >= 500 {
		slog.Warn("http request completed", attrs...)
	} else {
		slog.Info("http request completed", attrs...)
	}
}

// RequestFields returns safe request attributes for error and recover logs.
func RequestFields(c *gin.Context) []any {
	return []any{
		"request_id", c.Writer.Header().Get(requestIDHeader),
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"remote_ip", c.ClientIP(),
	}
}

// BodyLimit bounds small request bodies before decoding, including chunked requests.
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		tooLarge := httpx.NewError(httpx.CodeRequestTooLarge, "请求内容过大")
		if c.Request.ContentLength > maxBytes {
			httpx.Abort(c, tooLarge)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes))
		var sizeError *http.MaxBytesError
		switch {
		case errors.As(err, &sizeError):
			httpx.Abort(c, tooLarge)
		case err != nil:
			httpx.Abort(c, httpx.NewError(httpx.CodeInvalidParam, "无法读取请求内容"))
		default:
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
		}
	}
}
