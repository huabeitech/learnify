package scheduler

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/services/training"
)

func RunExams(ctx context.Context, db *gorm.DB) {
	tick := time.NewTicker(5 * time.Second)
	defer tick.Stop()
	cleanup := time.NewTicker(time.Hour)
	defer cleanup.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-cleanup.C:
			if err := training.ClearExamEvents(ctx, db); err != nil && ctx.Err() == nil {
				slog.Error("clear exam events", "error", err)
			}
		case <-tick.C:
			if err := training.SettleExpiredExams(ctx, db); err != nil && ctx.Err() == nil {
				slog.Error("settle expired exams", "error", err)
			}
			if err := training.ProcessExamGrading(ctx, db); err != nil && ctx.Err() == nil {
				slog.Error("process exam grading", "error", err)
			}
		}
	}
}
