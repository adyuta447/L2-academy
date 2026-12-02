package seed

import (
	"log/slog"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// DevPassword is the shared password of the development accounts. Never used in production.
const DevPassword = "password123"

var devUsers = []struct{ name, email, role string }{
	{"Admin L2", "admin@l2-academy.test", models.RoleAdmin},
	{"Siswa Satu", "siswa1@l2-academy.test", models.RoleUser},
	{"Siswa Dua", "siswa2@l2-academy.test", models.RoleUser},
}

func seedUsers(tx *gorm.DB, opts Options) error {
	if opts.Production {
		slog.Info("seed: production, skipping demo accounts")
		return nil
	}

	hash, err := auth.HashPassword(DevPassword)
	if err != nil {
		return err
	}

	now := time.Now()
	for _, u := range devUsers {
		user := models.User{Name: u.name, Email: u.email, Role: u.role, Password: hash, EmailVerifiedAt: &now}

		err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "email"}}, DoNothing: true}).Create(&user).Error
		if err != nil {
			return err
		}
	}

	return nil
}
