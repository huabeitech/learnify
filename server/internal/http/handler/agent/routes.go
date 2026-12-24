// Package agent exposes only task-scoped operations to authenticated workers.
package agent

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image/png"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"learnify/server/internal/http/middleware"
	"learnify/server/internal/logging"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/shared/agentapi"
	"learnify/shared/courseware"
	"learnify/shared/questiongen"
)

var registry = aitask.Registry{
	training.ExamGradeKey:    training.ExamGradeTask(),
	training.PaperAgentKey:   training.PaperTask(),
	questiongen.Key:          training.QuestionTask(),
	courseware.Key:           training.CoursewareTask(),
	agentapi.DocumentConvert: training.CourseDocumentTask(),
}

func Routes(router *gin.Engine) {
	group := router.Group(agentapi.Prefix, middleware.AuthenticateAgent)
	group.POST("/workers/register", report(true))
	group.POST("/workers/heartbeat", report(false))
	group.POST("/tasks/claim", func(c *gin.Context) {
		t, e := registry.Claim(
			database(c),
			c.GetHeader(agentapi.WorkerHeader),
			c.GetHeader(agentapi.OperationHeader),
		)
		respond(c, t, e)
	})
	tasks := group.Group("/tasks/:id")
	tasks.POST(
		"/renew",
		withTask(func(c *gin.Context, r *aitask.Runtime) (any, error) { return nil, r.Renew() }),
	)
	tasks.POST("/commit", command[agentapi.Commit](agentapi.MaxCommit))
	tasks.POST("/finish", command[agentapi.Finish](32<<10))
	tasks.POST("/usage/reserve", command[agentapi.Reserve](4096))
	tasks.POST("/usage/report", command[agentapi.Usage](4096))
	tasks.GET(
		"/checkpoint",
		withTask(func(c *gin.Context, r *aitask.Runtime) (any, error) { return r.Checkpoint() }),
	)
	tasks.GET("/inputs/:key", withTask(input))
	tasks.PUT("/assets/:key", withTask(asset))
}

func database(c *gin.Context) *gorm.DB {
	return sqls.DB().WithContext(logging.PrivateSQL(c.Request.Context()))
}

func report(register bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		// A preflight checks credentials and connectivity without registering.
		if register && c.Query("check") == "1" {
			respond(c, nil, nil)
			return
		}
		var w agentapi.Worker
		if !decode(c, 16<<10, &w) {
			return
		}
		respond(c, nil, registry.Report(database(c), w, register))
	}
}

func withTask(fn func(*gin.Context, *aitask.Runtime) (any, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, _ := strconv.ParseUint(c.Param("id"), 10, 64)
		r, err := registry.Resolve(
			database(c),
			id,
			c.GetHeader(agentapi.WorkerHeader),
			c.GetHeader(agentapi.LeaseHeader),
		)
		if err != nil {
			respond(c, nil, err)
			return
		}
		data, err := fn(c, r)
		if !c.Writer.Written() {
			respond(c, data, err)
		}
	}
}

func command[T any](limit int64) gin.HandlerFunc {
	return withTask(func(c *gin.Context, r *aitask.Runtime) (any, error) {
		var cmd T
		if !decode(c, limit, &cmd) {
			return nil, nil
		}
		return r.Apply(c.GetHeader(agentapi.OperationHeader), cmd)
	})
}

func decode(c *gin.Context, limit int64, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, limit))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.Decode(new(any)) != io.EOF {
		respond(c, nil, aitask.ErrConflict)
		return false
	}
	return true
}

func input(c *gin.Context, r *aitask.Runtime) (any, error) {
	key := c.Param("key")
	if n, e := strconv.Atoi(key); e != nil || n < 1 || n > 11 {
		return nil, aitask.ErrConflict
	}
	src, size, e := r.Open(c.Request.Context(), "inputs/"+key)
	if e != nil {
		return nil, e
	}
	defer src.Close()
	c.Header("Content-Length", strconv.FormatInt(size, 10))
	c.Header("Content-Type", "application/octet-stream")
	c.Header("Cache-Control", "no-store")
	_, e = io.Copy(c.Writer, src)
	return nil, e
}

func asset(c *gin.Context, r *aitask.Runtime) (any, error) {
	key := c.Param("key")
	if r.Task.Kind == agentapi.DocumentConvert.Kind {
		if key != "preview.pdf" {
			return nil, aitask.ErrConflict
		}
		data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, agentapi.MaxPreview))
		if err != nil {
			return nil, aitask.ErrLimit
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) || !bytes.Contains(data, []byte("%%EOF")) {
			return nil, aitask.ErrConflict
		}
		ref, err := r.Put(
			c.Request.Context(),
			training.CoursePreviewPath(r.Task.Attempt),
			"asset",
			data,
			nil,
		)
		return agentapi.Receipt{Asset: ref}, err
	}
	if len(key) > 128 || strings.ContainsAny(key, "/\\%") || !strings.HasSuffix(key, ".png") {
		return nil, aitask.ErrConflict
	}
	origin, err := base64.RawURLEncoding.DecodeString(c.GetHeader(agentapi.OriginHeader))
	if err != nil || len(origin) > 4096 || !json.Valid(origin) {
		return nil, aitask.ErrConflict
	}
	data, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, agentapi.MaxAsset))
	if err != nil {
		return nil, aitask.ErrLimit
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width > 2600 || cfg.Height > 2600 {
		return nil, aitask.ErrConflict
	}
	ref, err := r.Put(c.Request.Context(), "assets/"+key, "asset", data, json.RawMessage(origin))
	return agentapi.Receipt{Asset: ref}, err
}

func respond(c *gin.Context, data any, err error) {
	if err != nil {
		switch {
		case errors.Is(err, aitask.ErrForbidden):
			data = httpx.NewError(httpx.CodeForbidden, "任务权限已失效")
		case errors.Is(err, aitask.ErrLease):
			data = httpx.NewError(httpx.CodeConflict, "执行权已失效")
		case errors.Is(err, aitask.ErrConflict):
			data = httpx.NewError(httpx.CodeInvalidParam, "任务请求无效或修订冲突")
		case errors.Is(err, aitask.ErrLimit):
			data = httpx.NewError(httpx.CodeRequestTooLarge, "资源达到上限")
		case errors.Is(err, fs.ErrNotExist),
			errors.Is(err, gorm.ErrRecordNotFound),
			errors.Is(err, aitask.ErrClosed):
			data = httpx.NewError(httpx.CodeNotFound, "任务资料不可用")
		default:
			slog.Error("agent operation failed", "route", c.FullPath(), "error", err)
			data = httpx.NewError(httpx.CodeInternal, "执行服务暂不可用")
		}
	}
	c.Header("Cache-Control", "no-store")
	_ = httpx.WriteJSON(c, data)
}
