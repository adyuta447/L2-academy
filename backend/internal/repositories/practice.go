package repositories

import (
	"context"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PracticeRepository stores exercise sets, their questions and the submitted attempts.
type PracticeRepository struct{ db *gorm.DB }

// Set returns ErrNotFound for an unknown id.
func (r PracticeRepository) Set(ctx context.Context, id uint) (*models.PracticeSet, error) {
	var set models.PracticeSet
	if err := r.db.WithContext(ctx).Take(&set, id).Error; err != nil {
		return nil, err
	}

	return &set, nil
}

// LockSet is Set holding the row until the transaction ends.
func (r PracticeRepository) LockSet(ctx context.Context, id uint) (*models.PracticeSet, error) {
	var set models.PracticeSet
	if err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Take(&set, id).Error; err != nil {
		return nil, err
	}

	return &set, nil
}

// Sets lists sets of the given skills, newest first; activeOnly hides drafts and withdrawn ones.
func (r PracticeRepository) Sets(ctx context.Context, skills []string, activeOnly bool) ([]models.PracticeSet, error) {
	q := r.db.WithContext(ctx).Where("skill IN ?", skills).Order("id DESC")
	if activeOnly {
		q = q.Where("active")
	}
	var sets []models.PracticeSet
	err := q.Find(&sets).Error

	return sets, err
}

// ActivePretest returns the placement test students take now, or ErrNotFound.
func (r PracticeRepository) ActivePretest(ctx context.Context) (*models.PracticeSet, error) {
	var set models.PracticeSet
	if err := r.db.WithContext(ctx).Where("skill = ? AND active", models.SkillPretest).Order("id DESC").Take(&set).Error; err != nil {
		return nil, err
	}

	return &set, nil
}

// DeactivateOtherPretests keeps a single placement test visible.
func (r PracticeRepository) DeactivateOtherPretests(ctx context.Context, keepID uint) error {
	return r.db.WithContext(ctx).Model(&models.PracticeSet{}).Where("skill = ? AND id <> ?", models.SkillPretest, keepID).Update("active", false).Error
}

// SaveSet inserts or rewrites a set.
func (r PracticeRepository) SaveSet(ctx context.Context, set *models.PracticeSet) error {
	return r.db.WithContext(ctx).Save(set).Error
}

// DeleteSet removes a set with its questions.
func (r PracticeRepository) DeleteSet(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&models.PracticeSet{}, id).Error
}

// AudioInUse reports whether any set points at the stored audio.
func (r PracticeRepository) AudioInUse(ctx context.Context, key string) (bool, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.PracticeSet{}).Where("audio_path = ?", key).Count(&n).Error

	return n > 0, err
}

// Questions returns a set's questions in order, keys included.
func (r PracticeRepository) Questions(ctx context.Context, setID uint) ([]models.PracticeQuestion, error) {
	var questions []models.PracticeQuestion
	err := r.db.WithContext(ctx).Where("set_id = ?", setID).Order("position").Find(&questions).Error

	return questions, err
}

// QuestionCounts maps set id to its number of questions.
func (r PracticeRepository) QuestionCounts(ctx context.Context) (map[uint]int, error) {
	var rows []struct {
		SetID uint
		N     int
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT set_id, count(*) AS n FROM practice_questions GROUP BY set_id`).Scan(&rows).Error; err != nil {
		return nil, err
	}

	out := make(map[uint]int, len(rows))
	for _, row := range rows {
		out[row.SetID] = row.N
	}

	return out, nil
}

// ReplaceQuestions rewrites a draft's questions.
func (r PracticeRepository) ReplaceQuestions(ctx context.Context, setID uint, questions []models.PracticeQuestion) error {
	db := r.db.WithContext(ctx)
	if err := db.Where("set_id = ?", setID).Delete(&models.PracticeQuestion{}).Error; err != nil {
		return err
	}
	if len(questions) == 0 {
		return nil
	}

	return db.Create(&questions).Error
}

// CreateAttempt stores a submission. It reports false, writing nothing, when the user already used the key.
func (r PracticeRepository) CreateAttempt(ctx context.Context, attempt *models.PracticeAttempt) (bool, error) {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "key"}}, DoNothing: true,
	}).Create(attempt)

	return res.RowsAffected == 1, res.Error
}

// AttemptByKey returns ErrNotFound when the user has not submitted under key.
func (r PracticeRepository) AttemptByKey(ctx context.Context, userID uint, key string) (*models.PracticeAttempt, error) {
	var attempt models.PracticeAttempt
	if err := r.db.WithContext(ctx).Where("user_id = ? AND key = ?", userID, key).Take(&attempt).Error; err != nil {
		return nil, err
	}

	return &attempt, nil
}

// Attempt returns ErrNotFound for an unknown id.
func (r PracticeRepository) Attempt(ctx context.Context, id uint) (*models.PracticeAttempt, error) {
	var attempt models.PracticeAttempt
	if err := r.db.WithContext(ctx).Take(&attempt, id).Error; err != nil {
		return nil, err
	}

	return &attempt, nil
}

// AttemptRow is a submission with the set it belongs to.
type AttemptRow struct {
	models.PracticeAttempt
	Skill string
	Title string
}

// Attempts lists a user's submissions, newest first.
func (r PracticeRepository) Attempts(ctx context.Context, userID uint) ([]AttemptRow, error) {
	var rows []AttemptRow
	err := r.db.WithContext(ctx).Model(&models.PracticeAttempt{}).
		Select("practice_attempts.*, s.skill, s.title").Joins("JOIN practice_sets s ON s.id = practice_attempts.set_id").
		Where("practice_attempts.user_id = ?", userID).Order("submitted_at DESC, practice_attempts.id DESC").Find(&rows).Error

	return rows, err
}

// AttemptedSetIDs lists the sets the user has submitted at least once.
func (r PracticeRepository) AttemptedSetIDs(ctx context.Context, userID uint) ([]uint, error) {
	var ids []uint
	err := r.db.WithContext(ctx).Model(&models.PracticeAttempt{}).Where("user_id = ?", userID).Distinct().Pluck("set_id", &ids).Error

	return ids, err
}

// LatestPretestLevel is the level of the user's last placement test, or nil when none was taken.
func (r PracticeRepository) LatestPretestLevel(ctx context.Context, userID uint) (*string, error) {
	var level *string
	err := r.db.WithContext(ctx).Raw(`
		SELECT a.level FROM practice_attempts a JOIN practice_sets s ON s.id = a.set_id
		WHERE a.user_id = ? AND s.skill = ? ORDER BY a.submitted_at DESC, a.id DESC LIMIT 1`, userID, models.SkillPretest).Scan(&level).Error

	return level, err
}

// PracticeProgress counts exercise sets: how many the user has submitted, how many active ones are left, and
// how many are active in total. Only skills with a final submission count.
func (r PracticeRepository) PracticeProgress(ctx context.Context, userID uint) (done, remaining, total int64, err error) {
	var out struct{ Done, Remaining, Total int64 }
	err = r.db.WithContext(ctx).Raw(`
		WITH mine AS (SELECT DISTINCT set_id FROM practice_attempts WHERE user_id = ?)
		SELECT count(*) FILTER (WHERE m.set_id IS NOT NULL)                AS done,
		       count(*) FILTER (WHERE s.active AND m.set_id IS NULL)       AS remaining,
		       count(*) FILTER (WHERE s.active)                            AS total
		FROM practice_sets s LEFT JOIN mine m ON m.set_id = s.id
		WHERE s.skill IN ?`, userID, models.GradableSkills).Scan(&out).Error

	return out.Done, out.Remaining, out.Total, err
}
