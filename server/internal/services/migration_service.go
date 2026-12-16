package services

import (
	"learnify/server/internal/model"

	"gorm.io/gorm"

	"learnify/server/internal/repositories"
)

type migrationService struct{ database *gorm.DB }

func NewMigrationService(db *gorm.DB) *migrationService {
	return &migrationService{database: db}
}

func (s *migrationService) FindAllOrderByVersionAsc() ([]model.Migration, error) {
	q := repositories.Use(s.database).Migration
	items, err := q.Order(q.Version).Find()
	if err != nil {
		return nil, err
	}
	result := make([]model.Migration, 0, len(items))
	for _, item := range items {
		result = append(result, *item)
	}
	return result, nil
}

func (s *migrationService) Save(record *model.Migration) error {
	return repositories.Use(s.database).Migration.Save(record)
}
