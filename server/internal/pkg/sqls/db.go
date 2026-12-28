package sqls

import (
	"fmt"

	"learnify/server/internal/tenant"

	"learnify/server/internal/logging"
	"learnify/server/internal/repositories"

	"gorm.io/driver/postgres"
	"gorm.io/gen"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

var (
	currentDB            *gorm.DB
	currentDBInitialized bool
)

// SetDB sets the process-wide database connection during application startup.
// A nil database is valid when no DSN is configured.
func SetDB(db *gorm.DB) {
	currentDB = db
	currentDBInitialized = true
	if db != nil {
		tenant.Register(db)
		repositories.SetDefault(db)
	}
}

// DB returns the process-wide database connection.
func DB() *gorm.DB {
	if !currentDBInitialized {
		panic("database not initialized")
	}
	return currentDB
}

func OpenDatabase(dsn string) error {
	if dsn == "" {
		SetDB(nil)
		return nil
	}

	db, err := gorm.Open(postgres.Open(dsn), DefaultGormConfig())
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	SetDB(db)
	return nil
}

// DefaultGormConfig returns the shared GORM configuration for all application databases.
func DefaultGormConfig() *gorm.Config {
	return &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
		Logger:         logging.NewGormLogger(),
	}
}

// Affected returns the write error or gorm.ErrRecordNotFound if no rows were affected.
func Affected(result gen.ResultInfo, err error) error {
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
