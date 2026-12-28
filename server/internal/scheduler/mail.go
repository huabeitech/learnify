package scheduler

import (
	"context"
	"learnify/server/internal/task"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

func RunMail(ctx context.Context, db *gorm.DB) {
	t := time.NewTicker(2 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if e := task.ExecuteMail(ctx, db); e != nil && ctx.Err() == nil {
				slog.Error("邮件任务处理失败", "error", e)
			}
		}
	}
}
