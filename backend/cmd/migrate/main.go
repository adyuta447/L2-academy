// Command migrate applies the versioned SQL migrations: up | down | status.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/database"
	"github.com/pressly/goose/v3"
)

const usage = "usage: migrate up | down | status"

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "up" && os.Args[1] != "down" && os.Args[1] != "status") {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}

	if err := run(context.Background(), os.Args[1]); err != nil {
		slog.Error("migrate failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, command string) error {
	time.Local = time.UTC

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	gdb, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}

	db, err := gdb.DB()
	if err != nil {
		return err
	}
	defer db.Close()

	p, err := database.NewMigrator(db)
	if err != nil {
		return err
	}

	switch command {
	case "up":
		_, err = p.Up(ctx)
	case "down":
		_, err = p.Down(ctx)
	case "status":
		var all []*goose.MigrationStatus
		if all, err = p.Status(ctx); err == nil {
			for _, s := range all {
				fmt.Printf("%05d  %-8s  %s\n", s.Source.Version, s.State, s.Source.Path)
			}
		}
	}

	return err
}
