package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

// The catalogue rows are the repository's own: services add nothing to them.
type (
	TryoutSummary   = repositories.TryoutSummary
	ExistingSession = repositories.ExistingSession
)

// TryoutService is the catalogue of test packages a student chooses from.
type TryoutService struct {
	Store *repositories.Store
	Now   func() time.Time
}

// CatalogueItem is a package with the user's own attempt at it, if any.
type CatalogueItem struct {
	TryoutSummary
	Existing   *ExistingSession
	IsUpcoming bool
	IsClosed   bool
}

func (s *TryoutService) item(summary TryoutSummary, existing map[uint]ExistingSession) CatalogueItem {
	now := s.Now()
	item := CatalogueItem{
		TryoutSummary: summary,
		IsUpcoming:    summary.StartAt != nil && now.Before(*summary.StartAt),
		IsClosed:      summary.EndAt != nil && now.After(*summary.EndAt),
	}
	if e, ok := existing[summary.ID]; ok {
		item.Existing = &e
	}

	return item
}

// List returns the active packages, newest first.
func (s *TryoutService) List(ctx context.Context, userID uint) ([]CatalogueItem, error) {
	rows, err := s.Store.Tryouts.ActiveSummaries(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tryouts: %w", err)
	}

	ids := make([]uint, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	existing, err := s.Store.TryoutToeflItp.Existing(ctx, userID, ids)
	if err != nil {
		return nil, fmt.Errorf("existing sessions: %w", err)
	}

	out := make([]CatalogueItem, len(rows))
	for i, r := range rows {
		out[i] = s.item(r, existing)
	}

	return out, nil
}

// Show returns one active package with its sections.
func (s *TryoutService) Show(ctx context.Context, userID uint, code string) (*CatalogueItem, []models.TryoutSection, error) {
	summary, err := s.Store.Tryouts.ActiveSummary(ctx, strings.ToUpper(code))
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil, &NotFoundError{Message: "Test not found."}
	}
	if err != nil {
		return nil, nil, fmt.Errorf("load tryout: %w", err)
	}

	sections, err := orderedSections(ctx, s.Store, summary.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("sections: %w", err)
	}

	existing, err := s.Store.TryoutToeflItp.Existing(ctx, userID, []uint{summary.ID})
	if err != nil {
		return nil, nil, fmt.Errorf("existing sessions: %w", err)
	}

	item := s.item(*summary, existing)

	return &item, sections, nil
}
