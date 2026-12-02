// Package activity records the daily activity points that feed the learning streak.
package activity

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Record adds one point to the user's day, where the day is the calendar date in loc (APP_TIMEZONE).
func Record(tx *gorm.DB, userID uint, now time.Time, loc *time.Location) error {
	day := now.In(loc).Format(time.DateOnly)

	err := tx.Exec(`
		INSERT INTO activity_days (user_id, day, count) VALUES (?, ?::date, 1)
		ON CONFLICT (user_id, day) DO UPDATE SET count = activity_days.count + 1`, userID, day).Error
	if err != nil {
		return fmt.Errorf("record activity: %w", err)
	}

	return nil
}
