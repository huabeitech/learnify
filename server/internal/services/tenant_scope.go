package services

import (
	"context"

	"gorm.io/gorm"

	"learnify/server/internal/tenant"
)

func (s *userService) WithDB(
	db *gorm.DB,
) *userService {
	copy := *s
	copy.database = db
	return &copy
}
func (s *userService) WithContext(ctx context.Context) *userService {
	return s.WithDB(tenant.DB(s.db(), ctx))
}
