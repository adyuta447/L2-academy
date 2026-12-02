package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	refreshTTL         = 7 * 24 * time.Hour
	refreshRememberTTL = 30 * 24 * time.Hour

	// RefreshGrace is how long a just-rotated token may be presented again (two tabs refreshing at once).
	RefreshGrace = 30 * time.Second
)

// ErrInvalidRefresh means the refresh token is unknown, expired, revoked or was reused after its grace period.
var ErrInvalidRefresh = errors.New("invalid refresh token")

// Rotation is the outcome of a successful RotateRefresh.
type Rotation struct {
	UserID   uint
	Remember bool
	// Refresh is the replacement token. It is empty when the presented token was rotated moments ago:
	// the caller then only gets a new access token, and the browser already holds the newer refresh token.
	Refresh string
}

// RefreshMaxAge is the lifetime of a refresh token (and of its cookie when remember is set).
func RefreshMaxAge(remember bool) time.Duration {
	if remember {
		return refreshRememberTTL
	}

	return refreshTTL
}

func hashToken(raw string) []byte {
	h := sha256.Sum256([]byte(raw))

	return h[:]
}

// IssueRefresh stores a new refresh token and returns its raw value. A nil familyID starts a new family.
func (t *Tokens) IssueRefresh(ctx context.Context, db *gorm.DB, userID uint, remember bool, familyID *string) (string, error) {
	raw := rand.Text()
	now := t.now()

	row := models.RefreshToken{
		UserID:    userID,
		TokenHash: hashToken(raw),
		Remember:  remember,
		ExpiresAt: now.Add(RefreshMaxAge(remember)),
		CreatedAt: now,
	}
	if familyID != nil {
		row.FamilyID = *familyID
	}

	if err := db.WithContext(ctx).Create(&row).Error; err != nil {
		return "", fmt.Errorf("store refresh token: %w", err)
	}

	return raw, nil
}

// RotateRefresh exchanges a refresh token for a new one in the same family.
// Presenting an already-rotated token within RefreshGrace is tolerated; later it revokes the whole family.
func (t *Tokens) RotateRefresh(ctx context.Context, db *gorm.DB, raw string) (Rotation, error) {
	var (
		out    Rotation
		reused bool
	)

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var cur models.RefreshToken

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", hashToken(raw)).Take(&cur).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidRefresh
		}
		if err != nil {
			return fmt.Errorf("find refresh token: %w", err)
		}

		now := t.now()
		if cur.RevokedAt != nil || !cur.ExpiresAt.After(now) {
			return ErrInvalidRefresh
		}

		if cur.RotatedAt != nil {
			if now.Sub(*cur.RotatedAt) <= RefreshGrace {
				out = Rotation{UserID: cur.UserID, Remember: cur.Remember}

				return nil
			}

			// Revoking must commit, so signal reuse after the transaction instead of returning an error.
			reused = true

			return revokeFamily(tx, cur.FamilyID, now)
		}

		if err := tx.Model(&cur).Update("rotated_at", now).Error; err != nil {
			return fmt.Errorf("mark refresh token rotated: %w", err)
		}

		next, err := t.IssueRefresh(ctx, tx, cur.UserID, cur.Remember, &cur.FamilyID)
		if err != nil {
			return err
		}
		out = Rotation{UserID: cur.UserID, Remember: cur.Remember, Refresh: next}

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

// RevokeFamily revokes every token in the family of raw. An unknown token is a no-op (logout stays idempotent).
func (t *Tokens) RevokeFamily(ctx context.Context, db *gorm.DB, raw string) error {
	var cur models.RefreshToken

	err := db.WithContext(ctx).Where("token_hash = ?", hashToken(raw)).Take(&cur).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find refresh token: %w", err)
	}

	return revokeFamily(db.WithContext(ctx), cur.FamilyID, t.now())
}

// RememberOf reports whether raw belongs to a "remember me" login, so a replacement session keeps the same lifetime.
// An unknown token counts as not remembered.
func (t *Tokens) RememberOf(ctx context.Context, db *gorm.DB, raw string) bool {
	var cur models.RefreshToken
	if err := db.WithContext(ctx).Where("token_hash = ?", hashToken(raw)).Take(&cur).Error; err != nil {
		return false
	}

	return cur.Remember
}

// RevokeAllForUser revokes every live refresh token of the user (password change or reset).
func (t *Tokens) RevokeAllForUser(ctx context.Context, db *gorm.DB, userID uint) error {
	err := db.WithContext(ctx).Model(&models.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", t.now()).Error
	if err != nil {
		return fmt.Errorf("revoke user refresh tokens: %w", err)
	}

	return nil
}

// DeleteExpired removes the user's refresh tokens that can no longer be used.
func (t *Tokens) DeleteExpired(ctx context.Context, db *gorm.DB, userID uint) error {
	err := db.WithContext(ctx).Where("user_id = ? AND expires_at < ?", userID, t.now()).Delete(&models.RefreshToken{}).Error
	if err != nil {
		return fmt.Errorf("delete expired refresh tokens: %w", err)
	}

	return nil
}

func revokeFamily(tx *gorm.DB, familyID string, now time.Time) error {
	err := tx.Model(&models.RefreshToken{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", now).Error
	if err != nil {
		return fmt.Errorf("revoke refresh family: %w", err)
	}

	return nil
}
