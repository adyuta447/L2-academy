// Package seed fills the database with development accounts and content. Every step is idempotent.
package seed

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"github.com/l2-academy/backend/internal/storage"
	"gorm.io/gorm"
)

// Options controls what Run writes.
type Options struct {
	// Production skips the demo accounts (A-30); content is still seeded.
	Production bool
	// Location is the zone that decides which calendar day activity belongs to. Defaults to UTC.
	Location *time.Location
	// Now overrides the clock, for tests.
	Now func() time.Time
	// Storage receives the placeholder listening audio. Nil skips writing it.
	Storage storage.Storage
}

func (o Options) now() time.Time {
	if o.Now != nil {
		return o.Now()
	}

	return time.Now()
}

func (o Options) location() *time.Location {
	if o.Location != nil {
		return o.Location
	}

	return time.UTC
}

// Run seeds everything inside one transaction, so a failure leaves nothing half-written.
func Run(ctx context.Context, db *gorm.DB, opts Options) error {
	// Files are not transactional; writing the placeholder first means a failed run leaves at most one harmless file.
	if opts.Storage != nil {
		if err := ensurePlaceholderAudio(opts.Storage); err != nil {
			return fmt.Errorf("seed placeholder audio: %w", err)
		}
		if !opts.Production {
			if err := opts.Storage.Put(placeholderVideoKey, bytes.NewReader(placeholderVideo)); err != nil {
				return fmt.Errorf("seed placeholder video: %w", err)
			}
		}
	}

	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := seedUsers(tx, opts); err != nil {
			return fmt.Errorf("seed users: %w", err)
		}
		if err := seedLessons(tx); err != nil {
			return fmt.Errorf("seed lessons: %w", err)
		}
		if err := seedPosts(tx, opts.now()); err != nil {
			return fmt.Errorf("seed posts: %w", err)
		}
		if err := seedReferenceData(tx); err != nil {
			return fmt.Errorf("seed reference data: %w", err)
		}
		if err := seedTryout(tx); err != nil {
			return fmt.Errorf("seed tryout: %w", err)
		}
		if !opts.Production {
			if err := publishDevLessons(tx); err != nil {
				return fmt.Errorf("publish dev lessons: %w", err)
			}
			if err := seedDemoLearner(tx, opts); err != nil {
				return fmt.Errorf("seed demo learner: %w", err)
			}
			if err := seedDemoPretest(tx, opts); err != nil {
				return fmt.Errorf("seed demo pretest: %w", err)
			}
			if err := seedDemoSession(ctx, tx, opts); err != nil {
				return fmt.Errorf("seed demo session: %w", err)
			}
		}

		return nil
	})
}
