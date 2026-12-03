//go:build integration

package services_test

import (
	"sync"
	"testing"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/seed"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/testutil"
)

// Two tabs refreshing with the same token at the same instant must both succeed, and only one may mint a new refresh token.
func TestConcurrentRotationYieldsOneNewToken(t *testing.T) {
	db := testutil.Reset(t)
	if err := seed.Run(t.Context(), db, seed.Options{}); err != nil {
		t.Fatal(err)
	}
	var user models.User
	if err := db.Order("id").First(&user).Error; err != nil {
		t.Fatal(err)
	}

	tokens, err := auth.NewTokens("integration-test-secret-0123456789")
	if err != nil {
		t.Fatal(err)
	}
	accounts := &services.AuthService{Store: repositories.New(db), Tokens: tokens}
	session, err := accounts.NewSession(t.Context(), &user, false)
	if err != nil {
		t.Fatal(err)
	}
	raw := session.Refresh

	const racers = 4
	results := make([]services.Rotation, racers)
	errs := make([]error, racers)

	var wg sync.WaitGroup
	for i := range racers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = accounts.RotateRefresh(t.Context(), raw)
		}()
	}
	wg.Wait()

	minted := 0
	for i := range racers {
		if errs[i] != nil {
			t.Fatalf("racer %d: %v", i, errs[i])
		}
		if results[i].Refresh != "" {
			minted++
		}
	}
	if minted != 1 {
		t.Errorf("%d racers minted a refresh token, want exactly 1", minted)
	}

	var live int64
	db.Model(&models.RefreshToken{}).Where("revoked_at IS NULL AND rotated_at IS NULL").Count(&live)
	if live != 1 {
		t.Errorf("live refresh tokens = %d, want 1", live)
	}
}
