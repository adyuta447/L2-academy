// Command api runs the L2 Academy JSON API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/database"
	"github.com/l2-academy/backend/internal/handlers"
	"github.com/l2-academy/backend/internal/mail"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/router"
	"github.com/l2-academy/backend/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// pgx returns timestamptz in the local zone; UTC keeps every JSON time ending in Z.
	// Business zones come from APP_TIMEZONE instead.
	time.Local = time.UTC

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// JSON in production for log collectors, readable text while developing.
	var logHandler slog.Handler = slog.NewTextHandler(os.Stderr, nil)
	if cfg.IsProduction() {
		logHandler = slog.NewJSONHandler(os.Stderr, nil)
	}
	slog.SetDefault(slog.New(logHandler))

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	if err := database.CheckMigrated(context.Background(), sqlDB); err != nil {
		return err
	}

	tokens, err := auth.NewTokens(cfg.JWTSecret)
	if err != nil {
		return err
	}

	files, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		return err
	}
	defer files.Close()

	handler := &handlers.Handler{DB: db, Config: cfg, Auth: tokens, Mail: mail.New(cfg), Limits: middleware.NewLimits(), Storage: files}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router.New(handler),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	slog.Info("API listening", "addr", srv.Addr, "env", cfg.AppEnv)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	return nil
}
