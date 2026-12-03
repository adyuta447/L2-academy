package repositories

import (
	"context"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
)

// ScoreRepository reads and writes the conversion tables and CEFR cut scores.
type ScoreRepository struct{ db *gorm.DB }

// Conversions returns every row of every table.
func (r ScoreRepository) Conversions(ctx context.Context) ([]models.ScoreConversion, error) {
	var rows []models.ScoreConversion
	err := r.db.WithContext(ctx).Order("section_kind, correct_count").Find(&rows).Error

	return rows, err
}

// CutScores returns the CEFR cut scores, highest level first.
func (r ScoreRepository) CutScores(ctx context.Context) ([]models.CefrCutScore, error) {
	var rows []models.CefrCutScore
	err := r.db.WithContext(ctx).Order("total_min DESC").Find(&rows).Error

	return rows, err
}

// ReplaceConversions swaps one section's whole table in a single transaction.
func (r ScoreRepository) ReplaceConversions(ctx context.Context, kind string, rows []models.ScoreConversion) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("section_kind = ?", kind).Delete(&models.ScoreConversion{}).Error; err != nil {
			return err
		}

		return tx.Create(&rows).Error
	})
}
