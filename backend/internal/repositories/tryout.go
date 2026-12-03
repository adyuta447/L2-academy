package repositories

import (
	"context"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
)

// TryoutRepository reads and writes test packages and their sections.
type TryoutRepository struct{ db *gorm.DB }

// TryoutSummary is an active package as the student catalogue lists it.
type TryoutSummary struct {
	ID              uint
	Code            string
	Title           string
	Description     *string
	StartAt         *time.Time
	EndAt           *time.Time
	QuestionsCount  int
	SectionsCount   int
	DurationSeconds int
	SessionsCount   int
}

const activeSummary = `
	SELECT t.id, t.code, t.title, t.description, t.start_at, t.end_at,
	       (SELECT count(*) FROM questions q JOIN tryout_sections s ON s.id = q.section_id WHERE s.tryout_id = t.id) AS questions_count,
	       (SELECT count(*) FROM tryout_sections s WHERE s.tryout_id = t.id) AS sections_count,
	       (SELECT COALESCE(sum(s.duration_seconds), 0) FROM tryout_sections s WHERE s.tryout_id = t.id) AS duration_seconds,
	       (SELECT count(*) FROM tryout_toefl_itp_sessions e WHERE e.tryout_id = t.id AND e.status = 'completed') AS sessions_count
	FROM tryouts t WHERE t.is_active`

// ActiveSummaries lists the active packages, newest first.
func (r TryoutRepository) ActiveSummaries(ctx context.Context) ([]TryoutSummary, error) {
	var rows []TryoutSummary
	err := r.db.WithContext(ctx).Raw(activeSummary + ` ORDER BY t.id DESC`).Scan(&rows).Error

	return rows, err
}

// ActiveSummary returns one active package by code, or ErrNotFound.
func (r TryoutRepository) ActiveSummary(ctx context.Context, code string) (*TryoutSummary, error) {
	var rows []TryoutSummary
	if err := r.db.WithContext(ctx).Raw(activeSummary+` AND t.code = ?`, code).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, ErrNotFound
	}

	return &rows[0], nil
}

// FindActiveByCode returns ErrNotFound for an unknown or inactive code.
func (r TryoutRepository) FindActiveByCode(ctx context.Context, code string) (*models.Tryout, error) {
	var t models.Tryout
	if err := r.db.WithContext(ctx).Where("code = ? AND is_active", code).Take(&t).Error; err != nil {
		return nil, err
	}

	return &t, nil
}

// Find returns ErrNotFound for an unknown id.
func (r TryoutRepository) Find(ctx context.Context, id uint) (*models.Tryout, error) {
	var t models.Tryout
	if err := r.db.WithContext(ctx).First(&t, id).Error; err != nil {
		return nil, err
	}

	return &t, nil
}

// Count counts every package.
func (r TryoutRepository) Count(ctx context.Context) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Tryout{}).Count(&n).Error

	return n, err
}

// AdminTryoutSummary is a package as the admin list shows it.
type AdminTryoutSummary struct {
	ID              uint
	Code            string
	Title           string
	Description     *string
	StartAt         *time.Time
	EndAt           *time.Time
	IsActive        bool
	CreatedAt       time.Time
	QuestionsCount  int
	DurationSeconds int
	SectionsCount   int
	SessionsCount   int
}

// AdminSummaries returns one page of every package, newest first.
func (r TryoutRepository) AdminSummaries(ctx context.Context, limit, offset int) ([]AdminTryoutSummary, error) {
	var rows []AdminTryoutSummary
	err := r.db.WithContext(ctx).Raw(`
		SELECT t.id, t.code, t.title, t.description, t.start_at, t.end_at, t.is_active, t.created_at,
		  (SELECT count(*) FROM questions q JOIN tryout_sections s ON s.id = q.section_id WHERE s.tryout_id = t.id) AS questions_count,
		  (SELECT COALESCE(sum(s.duration_seconds), 0) FROM tryout_sections s WHERE s.tryout_id = t.id) AS duration_seconds,
		  (SELECT count(*) FROM tryout_sections s WHERE s.tryout_id = t.id) AS sections_count,
		  (SELECT count(*) FROM tryout_toefl_itp_sessions e WHERE e.tryout_id = t.id) AS sessions_count
		FROM tryouts t ORDER BY t.created_at DESC, t.id DESC LIMIT ? OFFSET ?`, limit, offset).Scan(&rows).Error

	return rows, err
}

// CodeTaken reports whether another package uses code.
func (r TryoutRepository) CodeTaken(ctx context.Context, code string, exceptID uint) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.Tryout{}).Where("code = ? AND id <> ?", code, exceptID).Count(&n).Error

	return n > 0, err
}

// Create inserts a package.
func (r TryoutRepository) Create(ctx context.Context, t *models.Tryout) error {
	return r.db.WithContext(ctx).Create(t).Error
}

// Update writes changes to the package.
func (r TryoutRepository) Update(ctx context.Context, t *models.Tryout, changes map[string]any) error {
	return r.db.WithContext(ctx).Model(t).Updates(changes).Error
}

// Delete removes the package with its sections, stimuli and questions; attempts make it fail with ErrForeignKey.
func (r TryoutRepository) Delete(ctx context.Context, t *models.Tryout) error {
	return r.db.WithContext(ctx).Delete(t).Error
}

// Sections returns the package's sections in sitting order.
func (r TryoutRepository) Sections(ctx context.Context, tryoutID uint) ([]models.TryoutSection, error) {
	var sections []models.TryoutSection
	err := r.db.WithContext(ctx).Where("tryout_id = ?", tryoutID).Order("position").Find(&sections).Error

	return sections, err
}

// Section returns ErrNotFound when the section is not part of the package.
func (r TryoutRepository) Section(ctx context.Context, id, tryoutID uint) (*models.TryoutSection, error) {
	var s models.TryoutSection
	if err := r.db.WithContext(ctx).Where("id = ? AND tryout_id = ?", id, tryoutID).First(&s).Error; err != nil {
		return nil, err
	}

	return &s, nil
}

// CreateSection inserts a section.
func (r TryoutRepository) CreateSection(ctx context.Context, s *models.TryoutSection) error {
	return r.db.WithContext(ctx).Create(s).Error
}

// UpdateSection writes changes to the section.
func (r TryoutRepository) UpdateSection(ctx context.Context, s *models.TryoutSection, changes map[string]any) error {
	return r.db.WithContext(ctx).Model(s).Updates(changes).Error
}
