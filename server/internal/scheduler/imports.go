package scheduler

import (
	"context"
	"log/slog"
	"time"

	"learnify/server/internal/task"

	"gorm.io/gorm"
)

func RunImports(ctx context.Context, db *gorm.DB) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	cleanup := time.NewTicker(time.Hour)
	defer cleanup.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-cleanup.C:
			if err := task.Cleanup(ctx, db); err != nil {
				slog.Error("clean expired imports", "error", err)
			}
		case <-tick.C:
			if err := task.Execute(ctx, db); err != nil && ctx.Err() == nil {
				slog.Error("execute import", "error", err)
			}
		}
	}
}
