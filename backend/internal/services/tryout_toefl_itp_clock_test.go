package services

import (
	"fmt"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
)

func TestAdvance(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	at := func(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }
	durations := []int{100, 200, 300}
	running := func(section, started, deadline int) sectionClock {
		return sectionClock{StatusInProgress, section, at(started), at(deadline)}
	}
	paused := sectionClock{StatusSectionBreak, 1, at(0), at(60)}

	tests := []struct {
		name   string
		from   sectionClock
		now    int
		want   sectionClock
		closed []ranOut
	}{
		{"on the deadline nothing moves", running(1, 0, 100), 100, running(1, 0, 100), nil},
		{"one second late: the next started at the deadline", running(1, 0, 100), 101, running(2, 100, 300), []ranOut{{1, at(100)}}},
		{"two missed deadlines keep the schedule", running(1, 0, 100), 350, running(3, 300, 600), []ranOut{{1, at(100)}, {2, at(300)}}},
		{"everything missed ends at the last deadline", running(1, 0, 100), 9999,
			sectionClock{StatusCompleted, 3, at(300), at(600)}, []ranOut{{1, at(100)}, {2, at(300)}, {3, at(600)}}},
		{"a break still running", paused, 50, paused, nil},
		{"a break that ran out starts the next section when it ended", paused, 100, running(2, 60, 260), nil},
	}

	for _, tt := range tests {
		got, closed := advance(tt.from, durations, at(tt.now))
		if got != tt.want || fmt.Sprint(closed) != fmt.Sprint(tt.closed) {
			t.Errorf("%s:\n got %v %v\nwant %v %v", tt.name, got, closed, tt.want, tt.closed)
		}
	}
}

func TestExportEligible(t *testing.T) {
	done := func(outcomes ...string) (log []models.SectionOutcome) {
		for _, o := range outcomes {
			log = append(log, models.SectionOutcome{Outcome: o})
		}

		return log
	}

	if !exportEligible(done("submitted", "submitted", "submitted"), 0) {
		t.Error("a fully submitted, fully answered attempt qualifies")
	}
	for name, ok := range map[string]bool{
		"partial":   exportEligible(done("submitted"), 0),
		"timed out": exportEligible(done("submitted", "time_up", "submitted"), 0),
		"blank":     exportEligible(done("submitted", "submitted", "submitted"), 1),
		"no log":    exportEligible(nil, 0),
	} {
		if ok {
			t.Errorf("%s must not qualify", name)
		}
	}
}
