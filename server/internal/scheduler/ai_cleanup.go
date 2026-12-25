package scheduler

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/services/aitask"
	"learnify/server/internal/services/training"
	"learnify/server/internal/task"
)

func RunAgentCleanup(ctx context.Context, db *gorm.DB) {
	tick := time.NewTicker(5 * time.Minute)
	defer tick.Stop()
	for {
		if err := aitask.Cleanup(ctx, db); err != nil && ctx.Err() == nil {
			slog.Error("agent cleanup", "error", err)
		}
		if err := training.CleanupScorm(ctx, db); err != nil && ctx.Err() == nil {
			slog.Error("clean unused SCORM resources", "error", err)
		}
		if err := training.CleanupCourseDocuments(ctx, db); err != nil && ctx.Err() == nil {
			slog.Error("clean unused course documents", "error", err)
		}
		if err := training.CleanupQuestionStudios(ctx, db); err != nil && ctx.Err() == nil {
			slog.Error("clean question studios", "error", err)
		}
		if err := task.CleanupPapers(ctx, db); err != nil && ctx.Err() == nil {
			slog.Error("clean expired paper drafts", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-aitask.Releases():
		}
	}
}
