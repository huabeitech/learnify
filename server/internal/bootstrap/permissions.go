package bootstrap

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"learnify/server/internal/model"
	"learnify/server/internal/pkg/constant"
	"learnify/server/internal/repositories"
)

func ensureBuiltinPermissions(tx *gorm.DB) error {
	q := repositories.Use(tx)
	for _, item := range constant.BuiltinPermissions() {
		permission := model.Permission{
			Code:        item.Code,
			Name:        item.Name,
			Module:      item.Module,
			Description: item.Description,
		}
		if err := q.Permission.Clauses(clause.OnConflict{DoNothing: true}).Create(&permission); err != nil {
			return fmt.Errorf("initialize permission %s: %w", item.Code, err)
		}
	}
	return nil
}
