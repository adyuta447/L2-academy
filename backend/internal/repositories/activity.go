package repositories

import (
	"context"

	"gorm.io/gorm"
)

// ActivityRepository stores the daily activity points that feed the learning streak. Days are "YYYY-MM-DD".
type ActivityRepository struct{ db *gorm.DB }

// Record adds one point to the user's day.
func (r ActivityRepository) Record(ctx context.Context, userID uint, day string) error {
	return r.db.WithContext(ctx).Exec(`
		INSERT INTO activity_days (user_id, day, count) VALUES (?, ?::date, 1)
		ON CONFLICT (user_id, day) DO UPDATE SET count = activity_days.count + 1`, userID, day).Error
}

// Days returns the user's whole history as day → points.
func (r ActivityRepository) Days(ctx context.Context, userID uint) (map[string]int, error) {
	var rows []struct {
		Day   string
		Count int
	}
	if err := r.db.WithContext(ctx).Raw(`SELECT to_char(day, 'YYYY-MM-DD') AS day, count FROM activity_days WHERE user_id = ?`, userID).Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.Day] = row.Count
	}

	return counts, nil
}

// CountActive counts the users of role with any activity since the given day.
func (r ActivityRepository) CountActive(ctx context.Context, role, since string) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Raw(`
		SELECT count(DISTINCT a.user_id) FROM activity_days a
		JOIN users u ON u.id = a.user_id
		WHERE u.role = ? AND a.count > 0 AND a.day >= ?::date`, role, since).Scan(&n).Error

	return n, err
}
