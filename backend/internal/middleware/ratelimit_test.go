package middleware

import (
	"testing"
	"time"
)

func TestLimitsFixedWindow(t *testing.T) {
	now := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	l := NewLimits()
	l.now = func() time.Time { return now }

	for i := 1; i <= 3; i++ {
		if ok, _ := l.Allow("k", 3, time.Minute); !ok {
			t.Fatalf("hit %d denied, limit is 3", i)
		}
	}

	ok, retry := l.Allow("k", 3, time.Minute)
	if ok || retry != time.Minute {
		t.Fatalf("4th hit = %v, retry %v; want denied with retry 1m", ok, retry)
	}

	now = now.Add(45 * time.Second)
	if ok, retry := l.Allow("k", 3, time.Minute); ok || retry != 15*time.Second {
		t.Errorf("mid-window hit = %v, retry %v; want denied with retry 15s", ok, retry)
	}

	if ok, _ := l.Allow("other", 3, time.Minute); !ok {
		t.Error("a different key was throttled")
	}

	now = now.Add(15 * time.Second)
	if ok, _ := l.Allow("k", 3, time.Minute); !ok {
		t.Error("the window did not reset")
	}
}

func TestLimitsSweepDropsExpiredWindows(t *testing.T) {
	now := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	l := NewLimits()
	l.now = func() time.Time { return now }

	for i := range sweepEvery - 1 {
		l.Allow("old-"+string(rune('a'+i%26))+string(rune('a'+i/26%26)), 1, time.Second)
	}

	now = now.Add(time.Minute)
	l.Allow("fresh", 1, time.Hour) // the sweepEvery-th call triggers the sweep

	if len(l.windows) != 1 {
		t.Errorf("windows after sweep = %d, want only the fresh one", len(l.windows))
	}
}
