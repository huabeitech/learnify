package migration

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"learnify/server/internal/model"
	"learnify/server/internal/repositories"
)

type step struct {
	version int64
	remark  string
	apply   func(*gorm.DB) error
}

var steps []step

func register(version int64, remark string, apply func(*gorm.DB) error) {
	if len(steps) > 0 && steps[len(steps)-1].version >= version {
		panic(fmt.Sprintf("migration versions must increase: %d", version))
	}
	steps = append(steps, step{version, remark, apply})
}

// Migrate runs inside the startup transaction after the database lock is held.
func Migrate(db *gorm.DB) error {
	history := repositories.Use(db).Migration
	records, err := history.Order(history.Version).Find()
	if err != nil {
		return err
	}
	byVersion := make(map[int64]model.Migration, len(records))
	for _, record := range records {
		byVersion[record.Version] = *record
	}
	for _, step := range steps {
		record := byVersion[step.version]
		if record.Success {
			continue
		}
		record.Version = step.version
		record.Remark = step.remark
		record.RetryCount++
		record.UpdatedAt = time.Now()
		if record.ID == 0 {
			record.CreatedAt = record.UpdatedAt
		}
		// Write the success marker and data together so a failed marker cannot leave partial changes.
		err := db.Transaction(func(tx *gorm.DB) error {
			if err := step.apply(tx); err != nil {
				return err
			}
			success := record
			success.Success = true
			success.ErrorInfo = ""
			return repositories.Use(tx).Migration.Save(&success)
		})
		if err != nil {
			record.ErrorInfo = err.Error()
			return fmt.Errorf(
				"migration %d: %w",
				step.version,
				errors.Join(err, history.Save(&record)),
			)
		}
	}
	return nil
}
