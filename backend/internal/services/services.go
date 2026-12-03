// Package services holds the business rules and owns the transactions. It knows nothing about HTTP: controllers
// turn the errors below into responses, and repositories do the reading and writing.
package services

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/mail"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/storage"
)

// Services is every use case of the API over one database.
type Services struct {
	Auth           *AuthService
	Profile        *ProfileService
	Learn          *LearnService
	Dashboard      *DashboardService
	Tryouts        *TryoutService
	TryoutToeflItp *TryoutToeflItpService
	Admin          *AdminService
	Access         *AccessService
	Practice       *PracticeService

	store *repositories.Store
}

// New wires the services. Time comes from tokens.Now everywhere, so a test that moves the clock moves it all.
func New(store *repositories.Store, cfg config.Config, tokens *auth.Tokens, mailer mail.Sender, files storage.Storage) *Services {
	accounts := &AuthService{Store: store, Tokens: tokens, Mail: mailer, AppURL: cfg.AppURL}
	learn := &LearnService{Store: store, Now: tokens.Now, Location: cfg.Location}

	return &Services{
		Auth:           accounts,
		Profile:        &ProfileService{Store: store, Auth: accounts, Storage: files, Location: cfg.Location},
		Learn:          learn,
		Dashboard:      &DashboardService{Store: store, Now: tokens.Now, Location: cfg.Location},
		Tryouts:        &TryoutService{Store: store, Now: tokens.Now},
		TryoutToeflItp: &TryoutToeflItpService{Store: store, Now: tokens.Now, Location: cfg.Location},
		Admin:          &AdminService{Store: store, Storage: files, Location: cfg.Location, Now: tokens.Now},
		Practice:       &PracticeService{Store: store, Now: tokens.Now, Location: cfg.Location},
		Access:         &AccessService{Store: store, Now: tokens.Now, Location: cfg.Location},
		store:          store,
	}
}

// Ping reports whether the database answers.
func (s *Services) Ping(ctx context.Context) error { return s.store.Ping(ctx) }

// ── errors ─────────────────────────────────────────────────────────────────

// NotFoundError is something that does not exist, or belongs to someone else (R1).
type NotFoundError struct{ Message string }

func (e *NotFoundError) Error() string { return e.Message }

// ConflictError is a request that is valid but not allowed in the current state.
type ConflictError struct{ Message, Redirect string }

func (e *ConflictError) Error() string { return e.Message }

// ForbiddenError is something the user may not open yet.
type ForbiddenError struct{ Message, Redirect string }

func (e *ForbiddenError) Error() string { return e.Message }

// ValidationError maps a request field to what is wrong with it.
type ValidationError map[string]string

func (e ValidationError) Error() string { return fmt.Sprint(map[string]string(e)) }

func invalid(field, message string) ValidationError { return ValidationError{field: message} }

// ── shared helpers ─────────────────────────────────────────────────────────

// blankToNil turns an empty or whitespace-only optional field into NULL.
func blankToNil(s *string) *string {
	if s == nil {
		return nil
	}
	if v := strings.TrimSpace(*s); v != "" {
		return &v
	}

	return nil
}

// recordActivity adds one point to the user's day, where the day is the calendar date in loc (APP_TIMEZONE).
func recordActivity(ctx context.Context, store *repositories.Store, userID uint, now time.Time, loc *time.Location) error {
	if err := store.Activity.Record(ctx, userID, now.In(loc).Format(time.DateOnly)); err != nil {
		return fmt.Errorf("record activity: %w", err)
	}

	return nil
}

// formatTime is how every payload writes a time: RFC3339 in UTC, ending in Z (A-33).
func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339) }
