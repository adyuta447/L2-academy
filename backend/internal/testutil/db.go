//go:build integration

// Package testutil holds helpers for integration tests that need the real PostgreSQL.
package testutil

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/database"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

const defaultTestURL = "postgres://l2:l2secret@localhost:5432/l2_academy_test?sslmode=disable"

// testDBName guards Reset: it truncates every table, so it must never run against a dev or prod database.
var testDBName = regexp.MustCompile(`^[a-z0-9_]+_test$`)

var (
	once    sync.Once
	shared  *gorm.DB
	initErr error
)

// DB returns the shared test database, creating and migrating it on first use.
func DB(t *testing.T) *gorm.DB {
	t.Helper()

	once.Do(func() { shared, initErr = open() })
	if initErr != nil {
		t.Fatalf("test database: %v", initErr)
	}

	return shared
}

// Reset empties every table (except goose's) and restarts identities, then returns the database.
func Reset(t *testing.T) *gorm.DB {
	t.Helper()

	db := DB(t)

	var tables []string
	err := db.Raw(`SELECT tablename FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'goose_db_version'`).Scan(&tables).Error
	if err != nil {
		t.Fatalf("list tables: %v", err)
	}
	if len(tables) == 0 {
		return db
	}

	quoted := make([]string, len(tables))
	for i, name := range tables {
		quoted[i] = `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
	}

	if err := db.Exec("TRUNCATE TABLE " + strings.Join(quoted, ", ") + " RESTART IDENTITY CASCADE").Error; err != nil {
		t.Fatalf("truncate: %v", err)
	}

	return db
}

func open() (*gorm.DB, error) {
	auth.BcryptCost = bcrypt.MinCost // hashing at production cost would make the suite crawl

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = defaultTestURL
	}

	u, err := url.Parse(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse TEST_DATABASE_URL: %w", err)
	}

	name := strings.TrimPrefix(u.Path, "/")
	if !testDBName.MatchString(name) {
		return nil, fmt.Errorf("refusing to use database %q: its name must end in _test", name)
	}

	if err := createIfMissing(u, name); err != nil {
		return nil, err
	}

	db, err := database.Connect(dsn)
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	m, err := database.NewMigrator(sqlDB)
	if err != nil {
		return nil, err
	}

	if _, err := m.Up(context.Background()); err != nil {
		return nil, fmt.Errorf("migrate test database: %w", err)
	}

	return db, nil
}

// createIfMissing connects to the maintenance database and creates name when absent.
func createIfMissing(u *url.URL, name string) error {
	admin := *u
	admin.Path = "/postgres"

	db, err := gorm.Open(postgres.Open(admin.String()), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	var exists bool
	if err := db.Raw("SELECT EXISTS (SELECT 1 FROM pg_database WHERE datname = ?)", name).Scan(&exists).Error; err != nil {
		return err
	}
	if exists {
		return nil
	}

	// name is validated against testDBName, so interpolating it is safe (CREATE DATABASE takes no parameters).
	return db.Exec("CREATE DATABASE " + name).Error
}
