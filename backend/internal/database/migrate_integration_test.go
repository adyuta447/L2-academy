//go:build integration

package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/l2-academy/backend/internal/database"
	"github.com/l2-academy/backend/internal/testutil"
)

func TestMigrationsRoundTripAndPendingCheck(t *testing.T) {
	ctx := context.Background()
	gdb := testutil.DB(t)

	db, err := gdb.DB()
	if err != nil {
		t.Fatal(err)
	}

	m, err := database.NewMigrator(db)
	if err != nil {
		t.Fatal(err)
	}

	if err := database.CheckMigrated(ctx, db); err != nil {
		t.Fatalf("freshly migrated database reports %v", err)
	}

	if _, err := m.DownTo(ctx, 0); err != nil {
		t.Fatalf("down to 0: %v", err)
	}
	if err := database.CheckMigrated(ctx, db); !errors.Is(err, database.ErrPendingMigrations) {
		t.Fatalf("after down to 0, CheckMigrated = %v, want ErrPendingMigrations", err)
	}

	if _, err := m.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
	if err := database.CheckMigrated(ctx, db); err != nil {
		t.Fatalf("after up again, CheckMigrated = %v", err)
	}

	var tables int
	if err := gdb.Raw(`SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND tablename = 'users'`).Scan(&tables).Error; err != nil || tables != 1 {
		t.Fatalf("users table present = %d, err = %v", tables, err)
	}
}
