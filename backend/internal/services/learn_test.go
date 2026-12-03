package services

import (
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
)

// lessonsFixture is two A1 lessons, two A2, two B1 (ids 101,102,201,202,301,302).
func lessonsFixture() []models.Lesson {
	var ls []models.Lesson
	for li, level := range []string{"A1", "A2", "B1"} {
		for pos := 1; pos <= 2; pos++ {
			ls = append(ls, models.Lesson{ID: uint((li+1)*100 + pos), Level: level, Position: pos})
		}
	}

	return ls
}

func TestLessonStatuses(t *testing.T) {
	tests := []struct {
		name     string
		working  int
		done     []uint
		want     map[uint]string
		unlocked []bool // for A1, A2, B1
	}{
		{"nothing done, working level A1", 0, nil,
			map[uint]string{101: "current", 102: "locked", 201: "locked", 202: "locked", 301: "locked", 302: "locked"}, []bool{true, false, false}},
		{"A1 half done", 0, []uint{101},
			map[uint]string{101: "done", 102: "current", 201: "locked", 202: "locked", 301: "locked", 302: "locked"}, []bool{true, false, false}},
		{"A1 finished opens A2", 0, []uint{101, 102},
			map[uint]string{101: "done", 102: "done", 201: "current", 202: "locked", 301: "locked", 302: "locked"}, []bool{true, true, false}},
		{"placed at B1: lower levels are fully open", 2, nil,
			map[uint]string{101: "open", 102: "open", 201: "open", 202: "open", 301: "current", 302: "locked"}, []bool{true, true, true}},
		{"placed at B1 with lower lessons done", 2, []uint{101, 201, 301},
			map[uint]string{101: "done", 102: "open", 201: "done", 202: "open", 301: "done", 302: "current"}, []bool{true, true, true}},
		{"a completed lesson in a locked level still shows done", 0, []uint{301},
			map[uint]string{101: "current", 102: "locked", 201: "locked", 202: "locked", 301: "done", 302: "locked"}, []bool{true, false, false}},
		{"everything done", 0, []uint{101, 102, 201, 202, 301, 302},
			map[uint]string{101: "done", 102: "done", 201: "done", 202: "done", 301: "done", 302: "done"}, []bool{true, true, true}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			done := map[uint]bool{}
			for _, id := range tt.done {
				done[id] = true
			}

			got, unlocked := lessonStatuses(lessonsFixture(), tt.working, done)

			for id, want := range tt.want {
				if got[id] != want {
					t.Errorf("lesson %d = %q, want %q", id, got[id], want)
				}
			}
			for i, want := range tt.unlocked {
				if unlocked[i] != want {
					t.Errorf("level %s unlocked = %v, want %v", cefrLevels[i], unlocked[i], want)
				}
			}
		})
	}
}

func TestStreaks(t *testing.T) {
	today := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	day := func(offset int) string { return today.AddDate(0, 0, offset).Format(time.DateOnly) }

	tests := []struct {
		name         string
		counts       map[string]int
		wantCurrent  int
		wantLongest  int
		wantActivity []int // last 4 days, oldest first
	}{
		{"no activity", map[string]int{}, 0, 0, []int{0, 0, 0, 0}},
		{"active today and yesterday", map[string]int{day(0): 2, day(-1): 1}, 2, 2, []int{0, 0, 1, 2}},
		{"streak survives a day without activity yet", map[string]int{day(-1): 1, day(-2): 1, day(-3): 4}, 3, 3, []int{4, 1, 1, 0}},
		{"a gap of one full day breaks it", map[string]int{day(-2): 1, day(-3): 1}, 0, 2, []int{1, 1, 0, 0}},
		{"longest is in the past", map[string]int{day(0): 1, day(-10): 1, day(-11): 1, day(-12): 1, day(-13): 1}, 1, 4, []int{0, 0, 0, 1}},
		{"zero counts are not activity", map[string]int{day(0): 0, day(-1): 0}, 0, 0, []int{0, 0, 0, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := currentStreak(tt.counts, today); got != tt.wantCurrent {
				t.Errorf("currentStreak = %d, want %d", got, tt.wantCurrent)
			}
			if got := longestStreak(tt.counts); got != tt.wantLongest {
				t.Errorf("longestStreak = %d, want %d", got, tt.wantLongest)
			}

			got := activityWindow(tt.counts, today, 4)
			for i, want := range tt.wantActivity {
				if got[i] != want {
					t.Errorf("activity = %v, want %v", got, tt.wantActivity)
					break
				}
			}
		})
	}
}

func TestActivityWindowLength(t *testing.T) {
	if n := len(activityWindow(nil, time.Now(), activityDays)); n != 140 {
		t.Errorf("window = %d days, want 140", n)
	}
}

func TestLocalDateUsesTheBusinessTimezone(t *testing.T) {
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}

	// 18:00 UTC on Dec 2 is already 01:00 on Dec 3 in Jakarta (UTC+7).
	got := localDate(time.Date(2026, 12, 2, 18, 0, 0, 0, time.UTC), jakarta)
	if want := time.Date(2026, 12, 3, 0, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Errorf("localDate = %s, want %s", got, want)
	}
}
