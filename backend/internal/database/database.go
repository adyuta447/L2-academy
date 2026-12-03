// Package database opens the PostgreSQL connection and keeps the schema in step with the models.
package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Connect opens PostgreSQL at dsn.
func Connect(dsn string) (*gorm.DB, error) {
	return gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.New(log.New(os.Stderr, "", log.LstdFlags), logger.Config{
			SlowThreshold: 200 * time.Millisecond,
			LogLevel:      logger.Warn,
			// A missing row is an expected answer (unknown email), not a fault, and must not fill the log.
			IgnoreRecordNotFoundError: true,
			// Log "$1" instead of values: emails and tokens must not end up in logs.
			ParameterizedQueries: true,
		}),
		TranslateError: true,
	})
}

// renameExamTables carries a database created while the attempts were still called "exam". AutoMigrate cannot
// rename: it would create empty tryout_toefl_itp_* tables and the existing attempts would vanish from the app.
const renameExamTables = `
DO $$
DECLARE
	part text;
	r    record;
BEGIN
	FOREACH part IN ARRAY ARRAY['sessions', 'answers', 'events'] LOOP
		CONTINUE WHEN to_regclass('exam_' || part) IS NULL OR to_regclass('tryout_toefl_itp_' || part) IS NOT NULL;
		EXECUTE format('ALTER TABLE %I RENAME TO %I', 'exam_' || part, 'tryout_toefl_itp_' || part);

		-- Constraints first (their indexes follow), then the other indexes and the id sequence.
		FOR r IN SELECT conname AS name FROM pg_constraint
			WHERE conrelid = to_regclass('tryout_toefl_itp_' || part) AND starts_with(conname, 'exam_') LOOP
			EXECUTE format('ALTER TABLE %I RENAME CONSTRAINT %I TO %I',
				'tryout_toefl_itp_' || part, r.name, 'tryout_toefl_itp_' || substr(r.name, 6));
		END LOOP;
		FOR r IN SELECT indexname AS name FROM pg_indexes
			WHERE schemaname = current_schema() AND tablename = 'tryout_toefl_itp_' || part AND starts_with(indexname, 'exam_') LOOP
			EXECUTE format('ALTER INDEX %I RENAME TO %I', r.name, 'tryout_toefl_itp_' || substr(r.name, 6));
		END LOOP;
		IF to_regclass('exam_' || part || '_id_seq') IS NOT NULL THEN
			EXECUTE format('ALTER SEQUENCE %I RENAME TO %I', 'exam_' || part || '_id_seq', 'tryout_toefl_itp_' || part || '_id_seq');
		END IF;
	END LOOP;
END $$`

// dropOutdated removes what AutoMigrate would neither change nor drop: constraints and indexes whose definition moved.
const dropOutdated = `
DO $$
BEGIN
	-- materials are ordered per skill now, so (level, position) is no longer unique
	IF to_regclass('lessons_level_position_key') IS NOT NULL THEN
		ALTER TABLE lessons DROP CONSTRAINT IF EXISTS lessons_level_position_key;
		DROP INDEX IF EXISTS lessons_level_position_key;
	END IF;
	-- the event types grew; the check has a new name, so only the old one goes
	IF EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'tryout_toefl_itp_events_type_check') THEN
		ALTER TABLE tryout_toefl_itp_events DROP CONSTRAINT tryout_toefl_itp_events_type_check;
	END IF;
END $$`

// Migrate creates missing tables, columns, indexes and constraints with GORM AutoMigrate.
// It never drops a column, so removing a model field leaves the data in place.
func Migrate(db *gorm.DB) error {
	// One transaction: a migration that fails leaves the schema as it was.
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(renameExamTables).Error; err != nil {
			return fmt.Errorf("rename exam tables: %w", err)
		}
		if err := tx.Exec(dropOutdated).Error; err != nil {
			return fmt.Errorf("drop outdated constraints: %w", err)
		}

		return tx.AutoMigrate(
			&models.User{}, &models.RefreshToken{}, &models.PasswordResetToken{},
			&models.Lesson{}, &models.LessonQuizQuestion{}, &models.LessonProgress{}, &models.LessonQuizAnswer{},
			&models.ActivityDay{}, &models.AccessGrant{}, &models.Post{},
			&models.Tryout{}, &models.TryoutSection{}, &models.Stimulus{}, &models.Question{},
			&models.TryoutToeflItpSession{}, &models.TryoutToeflItpAnswer{}, &models.TryoutToeflItpEvent{},
			&models.ScoreConversion{}, &models.CefrCutScore{},
			&models.PracticeSet{}, &models.PracticeQuestion{}, &models.PracticeAttempt{},
		)
	})
	if err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	return nil
}
