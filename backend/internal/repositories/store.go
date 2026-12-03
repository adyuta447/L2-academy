// Package repositories performs every database operation. It holds no business rules: services decide,
// repositories read and write.
package repositories

import (
	"context"
	"fmt"

	"gorm.io/gorm"
)

// The errors services react to, so they need not import GORM.
var (
	ErrNotFound   = gorm.ErrRecordNotFound
	ErrDuplicate  = gorm.ErrDuplicatedKey
	ErrForeignKey = gorm.ErrForeignKeyViolated
)

// Store groups the repositories over one database handle, so one transaction can span several of them.
type Store struct {
	db *gorm.DB

	Users          UserRepository
	Tokens         TokenRepository
	Learn          LearnRepository
	Activity       ActivityRepository
	Tryouts        TryoutRepository
	Content        ContentRepository
	Scores         ScoreRepository
	TryoutToeflItp TryoutToeflItpRepository
	Practice       PracticeRepository
}

// New returns the repositories over db, which may itself be a transaction.
func New(db *gorm.DB) *Store {
	return &Store{
		db:             db,
		Users:          UserRepository{db},
		Tokens:         TokenRepository{db},
		Learn:          LearnRepository{db},
		Activity:       ActivityRepository{db},
		Tryouts:        TryoutRepository{db},
		Content:        ContentRepository{db},
		Scores:         ScoreRepository{db},
		TryoutToeflItp: TryoutToeflItpRepository{db},
		Practice:       PracticeRepository{db},
	}
}

// Transaction runs fn on repositories bound to one transaction: an error rolls everything back.
func (s *Store) Transaction(ctx context.Context, fn func(tx *Store) error) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { return fn(New(tx)) })
}

// SavePoint and RollbackTo undo part of a transaction. Only call them on the store Transaction passes in.
func (s *Store) SavePoint(name string) error { return s.db.SavePoint(name).Error }

// RollbackTo discards what happened after SavePoint(name).
func (s *Store) RollbackTo(name string) error { return s.db.RollbackTo(name).Error }

// Ping reports whether the database answers.
func (s *Store) Ping(ctx context.Context) error {
	sqlDB, err := s.db.DB()
	if err != nil {
		return fmt.Errorf("database handle: %w", err)
	}

	return sqlDB.PingContext(ctx)
}
