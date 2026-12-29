// Package agent exposes only task-scoped operations to authenticated workers.
package agent

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"learnify/server/internal/aitask"
	"learnify/server/internal/http/internal/routing"
	"learnify/server/internal/http/middleware"
	"learnify/server/internal/logging"
	"learnify/server/internal/pkg/httpx"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services"
	"learnify/shared/agentapi"
)

var registry = taskRegistry()

func taskRegistry() aitask.Registry {
	tasks := aitask.Registry{
		services.QuestionKey:     services.QuestionTask(),
		services.CoursewareKey:   services.CoursewareTask(),
		services.PaperAgentKey:   services.PaperTask(),
		agentapi.DocumentConvert: services.CourseDocumentTask(),
	}
	skills := aitask.SkillTask(map[string]aitask.SkillPolicy{
		services.ExamGradingBusiness: services.ExamGradingPolicy(),
	})
	for key := range agentapi.SkillKeys() {
		tasks[key] = skills
	}
	return tasks
}

const (
	maxInputFiles   = 11
	maxWorkerReport = 16 << 10
	maxFinishBody   = 32 << 10
	maxUsageBody    = 4 << 10
)

// Routes 注册 Agent 专用接口，所有操作都需要验证 Worker 身份。
func Routes(router *gin.Engine) {
	routing.New(router).Route(agentapi.Prefix, func(group *routing.Router) {
		group.Use(middleware.AuthenticateAgent)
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
		// 领取后的任务操作还需校验任务租约。
		group.Route("/tasks/:id", func(tasks *routing.Router) {
			tasks.POST(
				"/renew",
				withTask(
					func(c *gin.Context, r *aitask.Runtime) (any, error) { return nil, r.Renew() },
				),
			)
			tasks.POST("/preview", withTask(func(c *gin.Context, r *aitask.Runtime) (any, error) {
				var candidate agentapi.ProjectCandidate
				if !decode(c, agentapi.MaxCheckpoint, &candidate) {
					return nil, nil
				}
				return r.Preview(candidate)
			}))
			tasks.POST("/commit", command(agentapi.MaxCommit, (*aitask.Runtime).Commit))
			tasks.POST("/finish", command(maxFinishBody, (*aitask.Runtime).Finish))
			tasks.POST("/activity", command(32<<10, (*aitask.Runtime).Activity))
			tasks.POST("/usage/reserve", command(maxUsageBody, (*aitask.Runtime).Reserve))
			tasks.POST("/usage/report", command(maxUsageBody, (*aitask.Runtime).ReportUsage))
			tasks.GET(
				"/checkpoint",
				withTask(
					func(c *gin.Context, r *aitask.Runtime) (any, error) { return r.Checkpoint() },
				),
			)
			tasks.GET("/inputs/:key", withTask(input))
			tasks.PUT("/assets/:key", withTask(asset))
		})
	})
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
		if !decode(c, maxWorkerReport, &w) {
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

func command[T any](
	limit int64,
	execute func(*aitask.Runtime, string, T) (agentapi.Receipt, error),
) gin.HandlerFunc {
	return withTask(func(c *gin.Context, r *aitask.Runtime) (any, error) {
		var cmd T
		if !decode(c, limit, &cmd) {
			return nil, nil
		}
		return execute(r, c.GetHeader(agentapi.OperationHeader), cmd)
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
	if n, e := strconv.Atoi(key); e != nil || n < 1 || n > maxInputFiles {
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
