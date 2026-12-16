package services

import (
	"gorm.io/gen"
	"gorm.io/gorm"
)

func affected(result gen.ResultInfo, err error) error {
	if err != nil {
		return err
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
