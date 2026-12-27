package bootstrap

import (
	"context"
	"errors"
	"learnify/server/internal/services/entitlement"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/config"
	"learnify/server/internal/logging"
	"learnify/server/internal/migration"
	"learnify/server/internal/model"
	"learnify/server/internal/pkg/sqls"
	"learnify/server/internal/services"
)

func InitConfig(configPath string) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		slog.Error("load config failed", "error", err)
		return err
	}
	config.SetCurrent(&cfg)
	if err := logging.Init(cfg.Logger); err != nil {
		return err
	}
	return nil
}

func InitDB() error {
	cfg := config.Current().DB
	if cfg.Type != "postgres" {
		return errors.New("only postgres is supported")
	}
	if cfg.DSN == "" {
		return errors.New("configure DB_DSN before starting Learnify")
	}
	if err := sqls.OpenDatabase(cfg.DSN); err != nil {
		return err
	}
	pool, err := sqls.DB().DB()
	if err != nil {
		return err
	}
	pool.SetMaxOpenConns(cfg.MaxOpenConns)
	pool.SetMaxIdleConns(cfg.MaxIdleConns)
	pool.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeSeconds) * time.Second)
	pool.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTimeSeconds) * time.Second)
	return nil
}

func InitMigrations() error {
	var migrationErr error
	err := sqls.DB().Transaction(func(tx *gorm.DB) error {
		// GORM Gen cannot express a PostgreSQL advisory lock. Serialize schema and seed changes across server processes.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", int64(0x4c6561726e)).Error; err != nil {
			return err
		}
		if err := tx.AutoMigrate(model.Models...); err != nil {
			return err
		}
		if err := entitlement.Init(tx); err != nil {
			return err
		}
		// AutoMigrate creates the expanded check but cannot replace the old two-value check.
		const oldSubmitCheck = "ck_exam_attempt_submit_type"
		migrator := tx.Migrator()
		if migrator.HasConstraint(&model.CourseChapter{}, "course_chapter_kind_check") {
			if err := migrator.DropConstraint(&model.CourseChapter{}, "course_chapter_kind_check"); err != nil {
				return err
			}
		}
		if migrator.HasConstraint(&model.ExamAttempt{}, oldSubmitCheck) {
			if err := migrator.DropConstraint(&model.ExamAttempt{}, oldSubmitCheck); err != nil {
				return err
			}
		}
		if err := ensureBuiltinPermissions(tx); err != nil {
			return err
		}
		if migrationErr = migration.Migrate(tx); migrationErr != nil {
			// Each step runs in a savepoint. Commit its failure record so startup can retry it.
			return nil
		}
		return services.UserService.WithDB(tx).
			EnsurePlatformAdmin(context.Background(), config.Current().Auth.InitialAdmin)
	})
	return errors.Join(migrationErr, err)
}
