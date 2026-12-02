package middleware

import (
	"sync"
	"time"
)

const sweepEvery = 1000

// Limits is a fixed-window rate limiter keyed by an arbitrary string.
// shortcut: in-memory, one instance only; move to Redis when the API runs on more than one instance.
type Limits struct {
	mu      sync.Mutex
	now     func() time.Time
	windows map[string]window
	calls   int
}

type window struct {
	count   int
	resetAt time.Time
}

// NewLimits returns an empty limiter.
func NewLimits() *Limits {
	return &Limits{now: time.Now, windows: make(map[string]window)}
}

// Allow counts one hit on key. When more than limit hits land in a window it returns
// ok=false and how long until the window resets.
func (l *Limits) Allow(key string, limit int, span time.Duration) (ok bool, retryAfter time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()

	l.calls++
	if l.calls%sweepEvery == 0 {
		for k, w := range l.windows {
			if !now.Before(w.resetAt) {
				delete(l.windows, k)
			}
		}
	}

	w, found := l.windows[key]
	if !found || !now.Before(w.resetAt) {
		w = window{resetAt: now.Add(span)}
	}

	w.count++
	l.windows[key] = w

	if w.count > limit {
		return false, w.resetAt.Sub(now)
	}

	return true, 0
}
