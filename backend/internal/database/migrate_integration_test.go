//go:build integration

package database_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/database"
	"github.com/l2-academy/backend/internal/testutil"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// ddlRecorder collects every statement that would change the schema.
type ddlRecorder struct {
	logger.Interface
	statements []string
}

func (r *ddlRecorder) Trace(_ context.Context, _ time.Time, fc func() (string, int64), _ error) {
	sql, _ := fc()
	for _, verb := range []string{"CREATE ", "ALTER ", "DROP "} {
		if strings.HasPrefix(strings.TrimSpace(sql), verb) {
			r.statements = append(r.statements, sql)
		}
	}
}

// A model tag that AutoMigrate cannot match against PostgreSQL would run DDL on every start.
func TestMigrateAgainChangesNothing(t *testing.T) {
	db := testutil.DB(t) // already migrated once

	rec := &ddlRecorder{Interface: logger.Discard}
	if err := database.Migrate(db.Session(&gorm.Session{Logger: rec})); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}

	if len(rec.statements) != 0 {
		t.Errorf("second Migrate ran %d schema statements:\n%s", len(rec.statements), strings.Join(rec.statements, "\n"))
	}
}

// A database from before the exam → tryout_toefl_itp rename keeps its attempts.
func TestMigrateRenamesExamTables(t *testing.T) {
	db := testutil.Reset(t)

	for _, sql := range []string{
		`INSERT INTO users (name, email, password) VALUES ('a', 'a@example.test', 'x')`,
		`INSERT INTO tryouts (code, title) VALUES ('OLD-01', 'old')`,
		`INSERT INTO tryout_toefl_itp_sessions (user_id, tryout_id, status, started_at) VALUES (1, 1, 'in_progress', now())`,
		// back to the old names
		`ALTER TABLE tryout_toefl_itp_sessions RENAME TO exam_sessions`,
		`ALTER TABLE exam_sessions RENAME CONSTRAINT tryout_toefl_itp_sessions_check TO exam_sessions_check`,
		`ALTER INDEX tryout_toefl_itp_sessions_one_active_idx RENAME TO exam_sessions_one_active_idx`,
		`ALTER SEQUENCE tryout_toefl_itp_sessions_id_seq RENAME TO exam_sessions_id_seq`,
	} {
		if err := db.Exec(sql).Error; err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
	}

	if err := database.Migrate(db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	var sessions, leftovers int
	if err := db.Raw(`SELECT count(*) FROM tryout_toefl_itp_sessions`).Scan(&sessions).Error; err != nil || sessions != 1 {
		t.Errorf("sessions after rename = %d (err %v), want the 1 old row", sessions, err)
	}
	err := db.Raw(`SELECT (SELECT count(*) FROM pg_class WHERE starts_with(relname, 'exam_'))
		+ (SELECT count(*) FROM pg_constraint WHERE starts_with(conname, 'exam_'))`).Scan(&leftovers).Error
	if err != nil || leftovers != 0 {
		t.Errorf("objects still named exam_* = %d (err %v)", leftovers, err)
	}
}
