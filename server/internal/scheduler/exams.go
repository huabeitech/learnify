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
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if err := training.SettleExpiredExams(ctx, db); err != nil && ctx.Err() == nil {
				slog.Error("settle expired exams", "error", err)
			}
		}
	}
}
