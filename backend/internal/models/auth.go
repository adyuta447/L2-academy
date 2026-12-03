package models

import "time"

// RefreshToken is one link in a rotating chain (a family). Only the sha256 of the token is stored.
type RefreshToken struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index:refresh_tokens_user_id_idx"`
	FamilyID  string    `gorm:"type:uuid;not null;default:gen_random_uuid();index:refresh_tokens_family_id_idx"`
	TokenHash []byte    `gorm:"type:bytea;not null;uniqueIndex:refresh_tokens_token_hash_key"`
	Remember  bool      `gorm:"not null;default:false"`
	ExpiresAt time.Time `gorm:"not null"`
	RotatedAt *time.Time
	RevokedAt *time.Time
	CreatedAt time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"constraint:refresh_tokens_user_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (RefreshToken) TableName() string { return "refresh_tokens" }

// PasswordResetToken is the single outstanding reset request of a user (a new request replaces it).
type PasswordResetToken struct {
	UserID    uint      `gorm:"primaryKey;autoIncrement:false"`
	TokenHash []byte    `gorm:"type:bytea;not null"`
	CreatedAt time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"constraint:password_reset_tokens_user_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (PasswordResetToken) TableName() string { return "password_reset_tokens" }
