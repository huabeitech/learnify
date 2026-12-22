package scheduler

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/task"
)

func RunScorm(ctx context.Context, db *gorm.DB) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := task.ProcessScorm(ctx, db); err != nil && ctx.Err() == nil {
				slog.Error("process SCORM package", "error", err)
			}
		}
	}
}
