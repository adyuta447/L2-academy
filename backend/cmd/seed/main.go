// Command seed fills the database with development accounts and content. Safe to run repeatedly.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/database"
	"github.com/l2-academy/backend/internal/seed"
	"github.com/l2-academy/backend/internal/storage"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	time.Local = time.UTC

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}

	files, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		return err
	}
	defer files.Close()

	if err := seed.Run(ctx, db, seed.Options{Production: cfg.IsProduction(), Location: cfg.Location, Storage: files}); err != nil {
		return err
	}

	slog.Info("seed complete")

	return nil
}
