//go:build integration

package services_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/testutil"
	"gorm.io/gorm"
)

// Force both requests to read the same outstanding token before either can
// change the password. Only the transaction that consumes it may succeed.
func TestConcurrentPasswordResetConsumesTokenOnce(t *testing.T) {
	db := testutil.Reset(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	store := repositories.New(db)
	user := models.User{Name: "Reset race", Email: "reset-race@example.test", Password: "unused", Role: models.RoleUser}
	if err := store.Users.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}
	tokens, err := auth.NewTokens("integration-test-secret-0123456789")
	if err != nil {
		t.Fatal(err)
	}
	raw, hash := auth.NewResetToken()
	if err := store.Tokens.SaveReset(ctx, &models.PasswordResetToken{UserID: user.ID, TokenHash: hash, CreatedAt: tokens.Now()}); err != nil {
		t.Fatal(err)
	}

	var reads atomic.Int32
	ready := make(chan struct{})
	const callback = "test:reset_read_barrier"
	if err := db.Callback().Query().After("gorm:query").Register(callback, func(tx *gorm.DB) {
		if tx.Statement.Table != "password_reset_tokens" {
			return
		}
		if reads.Add(1) == 2 {
			close(ready)
		}
		select {
		case <-ready:
		case <-ctx.Done():
			tx.AddError(ctx.Err())
		}
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Callback().Query().Remove(callback) })

	accounts := &services.AuthService{Store: store, Tokens: tokens}
	var wg sync.WaitGroup
	var results [2]error
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = accounts.ResetPassword(ctx, user.Email, raw, fmt.Sprintf("replacement-password-%d", i))
		}()
	}
	wg.Wait()
	winner := -1
	for i, err := range results {
		if err == nil {
			if winner != -1 {
				t.Fatal("the same reset token changed the password twice")
			}
			winner = i
		} else {
			var invalid services.ValidationError
			if !errors.As(err, &invalid) {
				t.Fatalf("unexpected reset error: %v", err)
			}
		}
	}
	if winner == -1 {
		t.Fatal("neither reset succeeded")
	}
	saved, err := store.Users.Find(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !auth.CheckPassword(saved.Password, fmt.Sprintf("replacement-password-%d", winner)) {
		t.Fatal("stored password does not match the successful request")
	}
}
