package models

import (
	"slices"
	"time"
)

// What an access grant can open.
const (
	FeatureMaterials = "materials"
	FeaturePractice  = "practice"
	FeatureMockTest  = "mock_test"

	GrantSubscription = "subscription"
	GrantPrivateClass = "private_class"

	// PrivateClassMonths is how long a private class or study group opens its features.
	PrivateClassMonths = 12
)

// Features lists everything a subscription can include.
var Features = []string{FeatureMaterials, FeaturePractice, FeatureMockTest}

// AccessGrant is a subscription plan or private class a user holds from StartsAt until EndsAt.
type AccessGrant struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null;index:access_grants_user_id_ends_at_idx,priority:1"`
	Kind      string    `gorm:"type:varchar(20);not null;check:access_grants_kind_check,kind IN ('subscription','private_class')"`
	Plan      *string   `gorm:"type:varchar(100)"`
	ClassName *string   `gorm:"type:varchar(255);check:access_grants_check,(kind = 'subscription' AND plan IS NOT NULL) OR (kind = 'private_class' AND class_name IS NOT NULL)"`
	StartsAt  time.Time `gorm:"not null;default:now()"`
	EndsAt    time.Time `gorm:"not null;index:access_grants_user_id_ends_at_idx,priority:2,sort:desc"`
	// Included is the scope of a subscription package. A private class ignores it, see Scope.
	Included  []string  `gorm:"column:features;type:jsonb;serializer:json;not null;default:'[\"materials\", \"practice\", \"mock_test\"]'"`
	CreatedAt time.Time `gorm:"not null;default:now()"`

	User *User `gorm:"constraint:access_grants_user_id_fkey,OnDelete:CASCADE" json:"-"`
}

// TableName implements gorm's Tabler.
func (AccessGrant) TableName() string { return "access_grants" }

// Scope is what the grant opens. A private class opens practice and mock tests, nothing else.
func (g AccessGrant) Scope() []string {
	if g.Kind == GrantPrivateClass {
		return []string{FeaturePractice, FeatureMockTest}
	}

	return slices.Clone(g.Included)
}

// ActiveAt reports whether the grant runs at t. The end is exclusive.
func (g AccessGrant) ActiveAt(t time.Time) bool { return !t.Before(g.StartsAt) && t.Before(g.EndsAt) }
