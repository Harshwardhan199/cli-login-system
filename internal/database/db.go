package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"cli-login-system/internal/config"
	"cli-login-system/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect connects to the PostgreSQL database with retry logic
// and automatically runs GORM AutoMigrate.
func Connect(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	// Configure GORM logger
	gormLogger := logger.New(
		log.New(os.Stdout, "", log.LstdFlags),
		logger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  logger.Error,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	gormConfig := &gorm.Config{
		Logger: gormLogger,
	}

	var (
		db  *gorm.DB
		err error
	)

	const (
		maxRetries   = 10
		retryDelay   = 2 * time.Second
	)

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), gormConfig)
		if err == nil {
			log.Printf(
				"Successfully connected to PostgreSQL database at %s:%s",
				cfg.DBHost,
				cfg.DBPort,
			)
			break
		}

		log.Printf(
			"Failed to connect to database (attempt %d/%d): %v",
			attempt,
			maxRetries,
			err,
		)

		if attempt < maxRetries {
			time.Sleep(retryDelay)
		}
	}

	if err != nil {
		return nil, fmt.Errorf(
			"unable to establish database connection after %d retries: %w",
			maxRetries,
			err,
		)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Session{},
	); err != nil {
		return nil, fmt.Errorf(
			"failed to auto-migrate database schema: %w",
			err,
		)
	}

	return db, nil
}