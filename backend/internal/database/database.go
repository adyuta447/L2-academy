// Package database opens the PostgreSQL connection and runs the versioned SQL migrations.
package database

import (
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens PostgreSQL at dsn.
func Connect(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			SlowThreshold: 200 * time.Millisecond,
			LogLevel:      logger.Warn,
			// A missing row is an expected answer (unknown email), not a fault, and must not fill the log.
			IgnoreRecordNotFoundError: true,
			// Log "$1" instead of values: emails and tokens must not end up in logs.
			ParameterizedQueries: true,
		}),
		TranslateError: true,
	})
}
