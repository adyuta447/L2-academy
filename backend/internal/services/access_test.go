package services

import (
	"testing"
	"time"
)

func TestAddMonthsCountsCalendarMonths(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.Parse(time.DateOnly, s)
		if err != nil {
			t.Fatal(err)
		}

		return v
	}

	for start, want := range map[string]string{
		"2026-01-15": "2027-01-15",
		"2028-02-29": "2029-02-28", // no 29 February the next year
		"2027-02-28": "2028-02-28",
		"2026-12-31": "2027-12-31",
	} {
		if got := addMonths(at(start), 12, time.UTC); !got.Equal(at(want)) {
			t.Errorf("addMonths(%s, 12) = %s, want %s", start, got.Format(time.DateOnly), want)
		}
	}
}
