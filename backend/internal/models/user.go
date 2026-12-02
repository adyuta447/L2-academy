// Package models holds the GORM models. Table and column names match the original schema.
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
	Role                  string     `gorm:"size:10;not null;default:user;index" json:"role"`
	Avatar                *string    `gorm:"size:255" json:"avatar"`
	NISN                  *string    `gorm:"column:nisn;size:20" json:"nisn"`
	SchoolName            *string    `gorm:"size:255" json:"school_name"`
	SchoolType            *string    `gorm:"size:50" json:"school_type"`
	Grade                 *string    `gorm:"size:50" json:"grade"`
	GraduationYear        *int       `json:"graduation_year"`
	Province              *string    `gorm:"size:100" json:"province"`
	City                  *string    `gorm:"size:100" json:"city"`
	TargetPtn             *string    `gorm:"size:255" json:"target_ptn"`
	TargetMajor           *string    `gorm:"size:255" json:"target_major"`
	TargetJenjang         *string    `gorm:"size:10" json:"target_jenjang"`
	TargetPtn2            *string    `gorm:"column:target_ptn_2;size:255" json:"target_ptn_2"`
	TargetMajor2          *string    `gorm:"column:target_major_2;size:255" json:"target_major_2"`
	TargetJenjang2        *string    `gorm:"column:target_jenjang_2;size:10" json:"target_jenjang_2"`
	TargetPtn3            *string    `gorm:"column:target_ptn_3;size:255" json:"target_ptn_3"`
	TargetMajor3          *string    `gorm:"column:target_major_3;size:255" json:"target_major_3"`
	TargetJenjang3        *string    `gorm:"column:target_jenjang_3;size:10" json:"target_jenjang_3"`
	TargetPtn4            *string    `gorm:"column:target_ptn_4;size:255" json:"target_ptn_4"`
	TargetMajor4          *string    `gorm:"column:target_major_4;size:255" json:"target_major_4"`
	TargetJenjang4        *string    `gorm:"column:target_jenjang_4;size:10" json:"target_jenjang_4"`
	Bio                   *string    `gorm:"type:text" json:"bio"`
	Password              string     `gorm:"size:255;not null" json:"-"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

// IsAdmin reports whether the user may use the admin area.
func (u User) IsAdmin() bool {
	return u.Role == RoleAdmin
}
