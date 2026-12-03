// Command migrate creates or updates the tables from the GORM models. The API does the same when it starts.
package main

import (
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/database"
)

func main() {
	// AutoMigrate only goes forward: refuse "down" and friends instead of silently migrating up.
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: migrate (no arguments)")
		os.Exit(2)
	}

	if err := run(); err != nil {
		slog.Error("migrate failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	time.Local = time.UTC

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	return database.Migrate(db)
}
