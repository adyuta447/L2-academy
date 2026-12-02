package database

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"

	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// ErrPendingMigrations means the schema is behind the code.
var ErrPendingMigrations = errors.New("pending migrations: run `go run ./cmd/migrate up`")

// NewMigrator returns the goose provider over the embedded migrations.
func NewMigrator(db *sql.DB) (*goose.Provider, error) {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open embedded migrations: %w", err)
	}

	p, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithSlog(slog.Default()))
	if err != nil {
		return nil, fmt.Errorf("create migrator: %w", err)
	}

	return p, nil
}

// CheckMigrated fails with ErrPendingMigrations unless every migration has been applied.
func CheckMigrated(ctx context.Context, db *sql.DB) error {
	p, err := NewMigrator(db)
	if err != nil {
		return err
	}

	pending, err := p.HasPending(ctx)
	if err != nil {
		return fmt.Errorf("check pending migrations: %w", err)
	}
	if pending {
		return ErrPendingMigrations
	}

	return nil
}
