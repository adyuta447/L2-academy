package services

import (
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
)

// lessonsFixture is two listening and one reading material per level A1..B1 (listening 101/102, reading 103).
func lessonsFixture() []models.Lesson {
	var ls []models.Lesson
	for li, level := range []string{"A1", "A2", "B1"} {
		base := uint((li + 1) * 100)
		ls = append(ls,
			models.Lesson{ID: base + 1, Skill: "listening", Level: level, Position: 1},
			models.Lesson{ID: base + 2, Skill: "listening", Level: level, Position: 2},
			models.Lesson{ID: base + 3, Skill: "reading", Level: level, Position: 1})
	}
	sortLessons(ls)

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
		{"nothing done: the first of each skill is open", 0, nil,
			map[uint]string{101: "current", 102: "locked", 103: "current", 201: "locked", 203: "locked", 301: "locked"}, []bool{true, false, false}},
		{"finishing one opens only the next of the same skill", 0, []uint{101},
			map[uint]string{101: "done", 102: "current", 103: "current", 201: "locked", 203: "locked"}, []bool{true, false, false}},
		{"one skill moves on to A2 by itself", 0, []uint{103},
			map[uint]string{103: "done", 203: "current", 201: "locked", 303: "locked"}, []bool{true, true, false}},
		{"only the material right before decides", 0, []uint{102},
			map[uint]string{101: "current", 102: "done", 201: "current", 202: "locked"}, []bool{true, true, false}},
		{"placed at B1: lower levels are fully open", 2, []uint{201},
			map[uint]string{101: "open", 102: "open", 103: "open", 201: "done", 202: "open", 301: "current", 302: "locked", 303: "current"}, []bool{true, true, true}},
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

func TestMergeSegmentCountsEachSecondOnce(t *testing.T) {
	var segments [][2]int
	for _, s := range [][2]int{{10, 20}, {0, 5}, {18, 30}, {5, 10}, {12, 14}, {40, 50}} {
		segments = mergeSegment(segments, s[0], s[1])
	}

	if got := covered(segments); got != 40 || len(segments) != 2 {
		t.Errorf("covered = %d in %v, want 40 seconds in [0,30) and [40,50)", got, segments)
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
