package repositories

import (
	"context"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// UserRepository reads and writes users and the plans they hold.
type UserRepository struct{ db *gorm.DB }

// Find returns ErrNotFound for an unknown id.
func (r UserRepository) Find(ctx context.Context, id uint) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Take(&user, id).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// FindByEmail expects an already normalised address.
func (r UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).Take(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// ValueTaken reports whether another user already has value in column. exceptID 0 means any user.
func (r UserRepository) ValueTaken(ctx context.Context, column, value string, exceptID uint) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.User{}).
		Where(clause.Eq{Column: clause.Column{Name: column}, Value: value}).Where("id <> ?", exceptID).Count(&n).Error

	return n > 0, err
}

// Create inserts user and fills in its id.
func (r UserRepository) Create(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// Update writes changes to the row and into user.
func (r UserRepository) Update(ctx context.Context, user *models.User, changes map[string]any) error {
	return r.db.WithContext(ctx).Model(user).Updates(changes).Error
}

// Delete removes the account; everything that belongs to it cascades.
func (r UserRepository) Delete(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Delete(user).Error
}

// ActiveAccess returns the user's longest-running unexpired plan or class, or ErrNotFound.
func (r UserRepository) ActiveAccess(ctx context.Context, userID uint, now time.Time) (*models.AccessGrant, error) {
	var grant models.AccessGrant
	if err := r.db.WithContext(ctx).Where("user_id = ? AND ends_at > ?", userID, now).Order("ends_at DESC").Take(&grant).Error; err != nil {
		return nil, err
	}

	return &grant, nil
}
