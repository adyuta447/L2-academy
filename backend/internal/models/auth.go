package models

import "time"

// RefreshToken is one link in a rotating chain (a family). Only the sha256 of the token is stored.
type RefreshToken struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	FamilyID  string `gorm:"type:uuid;default:gen_random_uuid()"`
	TokenHash []byte
	Remember  bool
	ExpiresAt time.Time
	RotatedAt *time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

// TableName implements gorm's Tabler.
func (RefreshToken) TableName() string { return "refresh_tokens" }

// PasswordResetToken is the single outstanding reset request of a user (a new request replaces it).
type PasswordResetToken struct {
	UserID    uint `gorm:"primaryKey"`
	TokenHash []byte
	CreatedAt time.Time
}

// TableName implements gorm's Tabler.
func (PasswordResetToken) TableName() string { return "password_reset_tokens" }
