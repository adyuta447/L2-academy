// Package models holds the GORM models. The tags are the database schema: database.Migrate builds the tables from them.
package models

import "time"

// User roles. The database CHECK constraint accepts exactly these two.
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)

// User is a student or an administrator.
type User struct {
	ID                    uint       `gorm:"primaryKey" json:"id"`
	Name                  string     `gorm:"size:255;not null" json:"name"`
	Username              *string    `gorm:"size:255;uniqueIndex" json:"username"`
	Email                 string     `gorm:"size:255;not null;uniqueIndex" json:"email"`
	EmailVerifiedAt       *time.Time `json:"email_verified_at"`
	PhoneNumber           *string    `gorm:"size:20;uniqueIndex" json:"phone_number"`
	PhoneNumberVerifiedAt *time.Time `json:"phone_number_verified_at"`
	LastActiveAt          *time.Time `json:"last_active_at"`
	Role                  string     `gorm:"size:10;not null;default:user;index;check:users_role_check,role IN ('user','admin')" json:"role"`
	Avatar                *string    `gorm:"size:255" json:"avatar"`
	Bio                   *string    `gorm:"type:text" json:"bio"`
	Password              string     `gorm:"size:255;not null" json:"-"`
	// SessionID is the one sign-in that may use the account (the refresh token family). NULL means signed out.
	SessionID *string   `gorm:"type:uuid" json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// IsAdmin reports whether the user may use the admin area.
func (u User) IsAdmin() bool {
	return u.Role == RoleAdmin
}
