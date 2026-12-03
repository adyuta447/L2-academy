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

// Lock holds the user row until the transaction ends. NO KEY UPDATE still lets other rows reference the user.
func (r UserRepository) Lock(ctx context.Context, id uint) error {
	var user models.User

	return r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "NO KEY UPDATE"}).Select("id").Take(&user, id).Error
}

// SetSession records which sign-in may use the account; nil signs it out.
func (r UserRepository) SetSession(ctx context.Context, userID uint, sessionID *string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).UpdateColumn("session_id", sessionID).Error
}

// EndSession signs the account out only if sessionID is still the current sign-in.
func (r UserRepository) EndSession(ctx context.Context, userID uint, sessionID string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).Where("id = ? AND session_id = ?", userID, sessionID).UpdateColumn("session_id", nil).Error
}

// Update writes changes to the row and into user.
func (r UserRepository) Update(ctx context.Context, user *models.User, changes map[string]any) error {
	return r.db.WithContext(ctx).Model(user).Updates(changes).Error
}

// Delete removes the account; everything that belongs to it cascades.
func (r UserRepository) Delete(ctx context.Context, user *models.User) error {
	return r.db.WithContext(ctx).Delete(user).Error
}

// ActiveGrants returns the user's grants running at now, the one that ends last first.
func (r UserRepository) ActiveGrants(ctx context.Context, userID uint, now time.Time) ([]models.AccessGrant, error) {
	var grants []models.AccessGrant
	err := r.db.WithContext(ctx).Where("user_id = ? AND starts_at <= ? AND ends_at > ?", userID, now, now).Order("ends_at DESC, id").Find(&grants).Error

	return grants, err
}

// Grants returns every grant the user ever held, newest first.
func (r UserRepository) Grants(ctx context.Context, userID uint) ([]models.AccessGrant, error) {
	var grants []models.AccessGrant
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("id DESC").Find(&grants).Error

	return grants, err
}

// CreateGrant inserts a grant.
func (r UserRepository) CreateGrant(ctx context.Context, grant *models.AccessGrant) error {
	return r.db.WithContext(ctx).Create(grant).Error
}

// EndGrant closes one of the user's grants at the given time and returns ErrNotFound when it is not theirs.
func (r UserRepository) EndGrant(ctx context.Context, userID, grantID uint, at time.Time) error {
	res := r.db.WithContext(ctx).Model(&models.AccessGrant{}).Where("id = ? AND user_id = ?", grantID, userID).
		Update("ends_at", gorm.Expr("LEAST(ends_at, ?)", at))
	if res.Error == nil && res.RowsAffected == 0 {
		return ErrNotFound
	}

	return res.Error
}
