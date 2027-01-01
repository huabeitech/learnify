package scheduler

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"learnify/server/internal/aitask"
	"learnify/server/internal/config"
	"learnify/server/internal/services"
	"learnify/server/internal/task"
)

func Run(ctx context.Context, db *gorm.DB) {
	c := newScheduler(ctx, db)
	c.Start()
	run(ctx, db, "同步组织套餐", task.RefreshBilling)

	sweep(ctx, func() {
		run(ctx, db, "agent cleanup", aitask.Cleanup)
		run(ctx, db, "clean unused SCORM resources", services.CleanupScorm)
		run(ctx, db, "clean unused course documents", services.CleanupCourseDocuments)
		run(ctx, db, "clean question studios", services.CleanupQuestionStudios)
		run(ctx, db, "clean expired paper drafts", task.CleanupPapers)
	})
	<-c.Stop().Done()
}

// 启动、定期唤醒和事务提交后的释放通知共用同一个清理循环。
func sweep(ctx context.Context, cleanup func()) {
	for ctx.Err() == nil {
		cleanup()
		select {
		case <-ctx.Done():
			return
		case <-aitask.Releases():
		}
	}
}

func newScheduler(ctx context.Context, db *gorm.DB) *cron.Cron {
	c := cron.New(cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)))
	// 同一业务的处理与清理需要串行，避免同时操作同一批数据。
	var imports, exams sync.Mutex
	c.Schedule(
		cron.Every(time.Hour),
		cron.FuncJob(func() { run(ctx, db, "同步组织套餐", task.RefreshBilling) }),
	)
	c.Schedule(cron.Every(time.Second), serial(&imports, func() {
		run(ctx, db, "execute import", task.Execute)
	}))
	c.Schedule(cron.Every(time.Hour), cron.FuncJob(func() {
		run(ctx, db, "清理过期邮箱验证记录", services.EmailVerificationService.Cleanup)
	}))
	c.Schedule(cron.Every(time.Hour), serial(&imports, func() {
		run(ctx, db, "clean expired imports", task.Cleanup)
	}))
	c.Schedule(cron.Every(5*time.Second), serial(&exams, func() {
		run(ctx, db, "settle expired exams", services.ExamAttemptService.SettleExpired)
		run(ctx, db, "process exam grading", services.GradingService.Process)
	}))
	c.Schedule(cron.Every(time.Hour), serial(&exams, func() {
		run(ctx, db, "clear exam events", services.ClearExamEvents)
	}))
	c.Schedule(cron.Every(2*time.Second), cron.FuncJob(func() {
		run(ctx, db, "邮件任务处理失败", task.ExecuteMail)
	}))
	c.Schedule(cron.Every(5*time.Minute), cron.FuncJob(aitask.NotifyRelease))
	if scorm := config.Scorm(); scorm.PlayerOrigin != "" {
		for range scorm.Workers {
			c.Schedule(cron.Every(2*time.Second), cron.FuncJob(func() {
				run(ctx, db, "process SCORM package", task.ProcessScorm)
			}))
		}
	}
	return c
}

func serial(mu *sync.Mutex, fn func()) cron.Job {
	return cron.FuncJob(func() {
		mu.Lock()
		defer mu.Unlock()
		fn()
	})
}

func run(
	ctx context.Context,
	db *gorm.DB,
	message string,
	fn func(context.Context, *gorm.DB) error,
) {
	if ctx.Err() != nil {
		return
	}
	if err := fn(ctx, db); err != nil && ctx.Err() == nil {
		slog.Error(message, "error", err)
	}
}
