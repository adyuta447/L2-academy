package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

// RefreshGrace is how long a just-rotated token may be presented again (two tabs refreshing at once).
const RefreshGrace = 30 * time.Second

// ErrInvalidRefresh means the refresh token is unknown, expired, revoked or was reused after its grace period.
var ErrInvalidRefresh = errors.New("invalid refresh token")

// Rotation is the outcome of a successful RotateRefresh.
type Rotation struct {
	UserID    uint
	SessionID string
	Remember  bool
	// Refresh is the replacement token. It is empty when the presented token was rotated moments ago:
	// the caller then only gets a new access token, and the browser already holds the newer refresh token.
	Refresh string
}

func (s *AuthService) issueRefresh(ctx context.Context, store *repositories.Store, userID uint, remember bool, familyID *string) (string, error) {
	raw := rand.Text()
	now := s.Tokens.Now()

	row := models.RefreshToken{
		UserID:    userID,
		TokenHash: auth.HashToken(raw),
		Remember:  remember,
		ExpiresAt: now.Add(auth.RefreshMaxAge(remember)),
		CreatedAt: now,
	}
	if familyID != nil {
		row.FamilyID = *familyID
	}

	if err := store.Tokens.CreateRefresh(ctx, &row); err != nil {
		return "", fmt.Errorf("store refresh token: %w", err)
	}

	return raw, nil
}

// RotateRefresh exchanges a refresh token for a new one in the same family.
// Presenting an already-rotated token within RefreshGrace is tolerated; later it revokes the whole family.
func (s *AuthService) RotateRefresh(ctx context.Context, raw string) (Rotation, error) {
	// Identify the account before taking locks, then use the same user -> token
	// lock order as login and password reset. Re-read the token under its lock.
	known, err := s.Store.Tokens.FindRefresh(ctx, auth.HashToken(raw))
	if errors.Is(err, repositories.ErrNotFound) {
		return Rotation{}, ErrInvalidRefresh
	}
	if err != nil {
		return Rotation{}, fmt.Errorf("find refresh token: %w", err)
	}
	var (
		out    Rotation
		reused bool
	)

	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Users.Lock(ctx, known.UserID); err != nil {
			if errors.Is(err, repositories.ErrNotFound) {
				return ErrInvalidRefresh
			}
			return fmt.Errorf("lock user: %w", err)
		}
		cur, err := tx.Tokens.LockRefresh(ctx, auth.HashToken(raw))
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrInvalidRefresh
		}
		if err != nil {
			return fmt.Errorf("find refresh token: %w", err)
		}

		now := s.Tokens.Now()
		if cur.RevokedAt != nil || !cur.ExpiresAt.After(now) {
			return ErrInvalidRefresh
		}

		user, err := tx.Users.Find(ctx, cur.UserID)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrInvalidRefresh
		}
		if err != nil {
			return fmt.Errorf("load user: %w", err)
		}
		if user.SessionID == nil || *user.SessionID != cur.FamilyID { // a newer login replaced this one
			return ErrInvalidRefresh
		}

		if cur.RotatedAt != nil {
			if now.Sub(*cur.RotatedAt) <= RefreshGrace {
				out = Rotation{UserID: cur.UserID, SessionID: cur.FamilyID, Remember: cur.Remember}

				return nil
			}

			// Revoking must commit, so signal reuse after the transaction instead of returning an error.
			reused = true

			if err := tx.Tokens.RevokeFamily(ctx, cur.FamilyID, now); err != nil {
				return fmt.Errorf("revoke refresh family: %w", err)
			}
			if err := tx.Users.EndSession(ctx, cur.UserID, cur.FamilyID); err != nil {
				return fmt.Errorf("end compromised session: %w", err)
			}

			return nil
		}

		if err := tx.Tokens.MarkRotated(ctx, cur, now); err != nil {
			return fmt.Errorf("mark refresh token rotated: %w", err)
		}

		next, err := s.issueRefresh(ctx, tx, cur.UserID, cur.Remember, &cur.FamilyID)
		if err != nil {
			return err
		}
		out = Rotation{UserID: cur.UserID, SessionID: cur.FamilyID, Remember: cur.Remember, Refresh: next}

		return nil
	})
	if err != nil {
		return Rotation{}, err
	}
	if reused {
		return Rotation{}, ErrInvalidRefresh
	}

	return out, nil
}

// Refresh trades a refresh token for a new access token and, usually, a rotated refresh token.
func (s *AuthService) Refresh(ctx context.Context, raw string) (*Session, error) {
	rotation, err := s.RotateRefresh(ctx, raw)
	if errors.Is(err, ErrInvalidRefresh) {
		return nil, err
	}
	if err != nil {
		return nil, fmt.Errorf("rotate: %w", err)
	}

	user, err := s.Store.Users.Find(ctx, rotation.UserID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, ErrInvalidRefresh
	}
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}

	access, expiresAt, err := s.Tokens.IssueAccess(user, rotation.SessionID)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	return &Session{User: user, Access: access, ExpiresAt: expiresAt, Refresh: rotation.Refresh, Remember: rotation.Remember}, nil
}

// Logout ends the sign-in raw belongs to. An unknown token is a no-op, so logout stays idempotent.
func (s *AuthService) Logout(ctx context.Context, raw string) error {
	cur, err := s.Store.Tokens.FindRefresh(ctx, auth.HashToken(raw))
	if errors.Is(err, repositories.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find refresh token: %w", err)
	}

	return s.EndSession(ctx, cur.UserID, cur.FamilyID)
}

// EndSession revokes one sign-in: its refresh tokens and its access tokens.
func (s *AuthService) EndSession(ctx context.Context, userID uint, sessionID string) error {
	if err := s.Store.Tokens.RevokeFamily(ctx, sessionID, s.Tokens.Now()); err != nil {
		return fmt.Errorf("revoke refresh family: %w", err)
	}
	if err := s.Store.Users.EndSession(ctx, userID, sessionID); err != nil {
		return fmt.Errorf("end session: %w", err)
	}

	return nil
}

// rememberOf reports whether raw belongs to a "remember me" login. An unknown token counts as not remembered.
func (s *AuthService) rememberOf(ctx context.Context, raw string) bool {
	cur, err := s.Store.Tokens.FindRefresh(ctx, auth.HashToken(raw))

	return err == nil && cur.Remember
}

// endSessions signs the account out everywhere.
func (s *AuthService) endSessions(ctx context.Context, store *repositories.Store, userID uint) error {
	if err := store.Tokens.RevokeAllForUser(ctx, userID, s.Tokens.Now()); err != nil {
		return fmt.Errorf("revoke user refresh tokens: %w", err)
	}
	if err := store.Users.SetSession(ctx, userID, nil); err != nil {
		return fmt.Errorf("clear session: %w", err)
	}

	return nil
}
