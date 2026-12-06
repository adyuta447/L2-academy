package repositories

import (
	"context"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TokenRepository stores the hashes of refresh and password-reset tokens.
type TokenRepository struct{ db *gorm.DB }

// CreateRefresh inserts a refresh token. An empty FamilyID gets a new one from the database.
func (r TokenRepository) CreateRefresh(ctx context.Context, row *models.RefreshToken) error {
	return r.db.WithContext(ctx).Create(row).Error
}

// FindRefresh returns ErrNotFound for an unknown hash.
func (r TokenRepository) FindRefresh(ctx context.Context, hash []byte) (*models.RefreshToken, error) {
	var row models.RefreshToken
	if err := r.db.WithContext(ctx).Where("token_hash = ?", hash).Take(&row).Error; err != nil {
		return nil, err
	}

	return &row, nil
}

// LockRefresh is FindRefresh holding the row until the transaction ends.
func (r TokenRepository) LockRefresh(ctx context.Context, hash []byte) (*models.RefreshToken, error) {
	var row models.RefreshToken
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("token_hash = ?", hash).Take(&row).Error; err != nil {
		return nil, err
	}

	return &row, nil
}

// MarkRotated records when a token was exchanged.
func (r TokenRepository) MarkRotated(ctx context.Context, row *models.RefreshToken, at time.Time) error {
	return r.db.WithContext(ctx).Model(row).Update("rotated_at", at).Error
}

// RevokeFamily revokes every live token of one rotation chain.
func (r TokenRepository) RevokeFamily(ctx context.Context, familyID string, at time.Time) error {
	return r.db.WithContext(ctx).Model(&models.RefreshToken{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).Update("revoked_at", at).Error
}

// RevokeAllForUser revokes every live refresh token of the user.
func (r TokenRepository) RevokeAllForUser(ctx context.Context, userID uint, at time.Time) error {
	return r.db.WithContext(ctx).Model(&models.RefreshToken{}).
		Where("user_id = ? AND revoked_at IS NULL", userID).Update("revoked_at", at).Error
}

// DeleteExpired removes the user's refresh tokens that can no longer be used.
func (r TokenRepository) DeleteExpired(ctx context.Context, userID uint, now time.Time) error {
	return r.db.WithContext(ctx).Where("user_id = ? AND expires_at < ?", userID, now).Delete(&models.RefreshToken{}).Error
}

// SaveReset stores the user's reset request, replacing the previous one.
func (r TokenRepository) SaveReset(ctx context.Context, row *models.PasswordResetToken) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"token_hash", "created_at"}),
	}).Create(row).Error
}

// FindReset returns ErrNotFound when the user has no outstanding request.
func (r TokenRepository) FindReset(ctx context.Context, userID uint) (*models.PasswordResetToken, error) {
	var row models.PasswordResetToken
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Take(&row).Error; err != nil {
		return nil, err
	}

	return &row, nil
}

// ConsumeReset atomically consumes only the presented, still-valid reset token.
// A replaced or already consumed token must not authorize another password change.
func (r TokenRepository) ConsumeReset(ctx context.Context, userID uint, hash []byte, validAfter time.Time) (bool, error) {
	res := r.db.WithContext(ctx).Where("user_id = ? AND token_hash = ? AND created_at >= ?", userID, hash, validAfter).
		Delete(&models.PasswordResetToken{})
	return res.RowsAffected == 1, res.Error
}

// DeleteReset removes the user's reset request.
func (r TokenRepository) DeleteReset(ctx context.Context, userID uint) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&models.PasswordResetToken{}).Error
}
