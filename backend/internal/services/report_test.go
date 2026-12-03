package services

import (
	"testing"
	"time"
)

func TestRemainingTime(t *testing.T) {
	date := func(s string) time.Time {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}

		return d
	}

	for _, tt := range []struct {
		from, to            string
		total, months, days int
	}{
		{"2026-03-10", "2026-03-10", 0, 0, 0},
		{"2026-03-10", "2026-03-25", 15, 0, 15},
		{"2026-03-10", "2026-05-12", 63, 2, 2},
		{"2026-01-31", "2026-02-28", 28, 1, 0}, // a month from the 31st ends with February
		{"2026-03-10", "2027-03-09", 364, 11, 27},
	} {
		total, months, days := remainingTime(date(tt.from), date(tt.to))
		if total != tt.total || months != tt.months || days != tt.days {
			t.Errorf("%s → %s = %d days, %dm %dd; want %d, %dm %dd", tt.from, tt.to, total, months, days, tt.total, tt.months, tt.days)
		}
	}
}
