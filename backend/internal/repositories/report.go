package repositories

import (
	"context"
	"time"

	"github.com/l2-academy/backend/internal/models"
)

// Totals are the figures over every student account.
type Totals struct {
	Participants       int64 `json:"participants"`
	Subscribers        int64 `json:"subscribers"` // holding any grant that is running
	MaterialsCompleted int64 `json:"materials_completed"`
	PracticesCompleted int64 `json:"practices_completed"` // distinct (student, set)
	MockTestsCompleted int64 `json:"mock_tests_completed"`
}

// StudentTotals adds up what students have done.
func (r UserRepository) StudentTotals(ctx context.Context, now time.Time) (Totals, error) {
	var t Totals
	err := r.db.WithContext(ctx).Raw(`
		WITH s AS (SELECT id FROM users WHERE role = @role)
		SELECT (SELECT count(*) FROM s) AS participants,
		       (SELECT count(DISTINCT user_id) FROM access_grants WHERE user_id IN (SELECT id FROM s) AND starts_at <= @now AND ends_at > @now) AS subscribers,
		       (SELECT count(*) FROM lesson_progress WHERE user_id IN (SELECT id FROM s) AND completed_at IS NOT NULL) AS materials_completed,
		       (SELECT count(DISTINCT (a.user_id, a.set_id)) FROM practice_attempts a JOIN practice_sets p ON p.id = a.set_id
		         WHERE a.user_id IN (SELECT id FROM s) AND p.skill IN @skills) AS practices_completed,
		       (SELECT count(*) FROM tryout_toefl_itp_sessions WHERE user_id IN (SELECT id FROM s) AND status = 'completed') AS mock_tests_completed`,
		map[string]any{"role": models.RoleUser, "now": now, "skills": models.GradableSkills}).Scan(&t).Error

	return t, err
}

// LevelCounts maps a level to the students whose latest placement test gave it.
func (r UserRepository) LevelCounts(ctx context.Context) (map[string]int64, error) {
	var rows []struct {
		Level string
		N     int64
	}
	err := r.db.WithContext(ctx).Raw(`
		SELECT level, count(*) AS n FROM (
			SELECT DISTINCT ON (a.user_id) a.level FROM practice_attempts a
			JOIN practice_sets p ON p.id = a.set_id JOIN users u ON u.id = a.user_id
			WHERE p.skill = ? AND u.role = ? ORDER BY a.user_id, a.submitted_at DESC, a.id DESC
		) latest WHERE level IS NOT NULL GROUP BY level`, models.SkillPretest, models.RoleUser).Scan(&rows).Error

	out := make(map[string]int64, len(rows))
	for _, row := range rows {
		out[row.Level] = row.N
	}

	return out, err
}

// Students returns one page of student accounts by id, and how many there are.
func (r UserRepository) Students(ctx context.Context, limit, offset int) ([]models.User, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.User{}).Where("role = ?", models.RoleUser)

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var users []models.User
	err := q.Order("id").Limit(limit).Offset(offset).Find(&users).Error

	return users, total, err
}
