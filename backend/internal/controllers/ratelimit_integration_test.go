//go:build integration

package controllers_test

import (
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/l2-academy/backend/internal/testutil"
)

// Each endpoint answers normally up to its limit and then 429 with Retry-After (PLAN §5.1).
func TestRateLimits(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		call  func(app *testutil.App, i int) *testutil.Resp
	}{
		{"register", 10, func(app *testutil.App, i int) *testutil.Resp {
			return app.Do(http.MethodPost, "/api/auth/register", map[string]any{
				"name": "N", "email": fmt.Sprintf("r%d@example.com", i), "password": "password123", "password_confirmation": "password123"})
		}},
		{"reset-password", 10, func(app *testutil.App, i int) *testutil.Resp {
			return app.Do(http.MethodPost, "/api/auth/reset-password", map[string]any{
				"token": "x", "email": "a@b.co", "password": "password123", "password_confirmation": "password123"})
		}},
		{"confirm-password", 6, func(app *testutil.App, i int) *testutil.Resp {
			return app.Do(http.MethodPost, "/api/auth/confirm-password", map[string]any{"password": "wrong-password"}, as(app, student))
		}},
		{"verification-notification", 6, func(app *testutil.App, i int) *testutil.Resp {
			return app.Do(http.MethodPost, "/api/auth/email/verification-notification", nil, as(app, student2))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := testutil.NewApp(t)
			app.DB.Exec(`UPDATE users SET email_verified_at = NULL`)

			for i := 1; i <= tt.limit; i++ {
				if r := tt.call(app, i); r.Code == http.StatusTooManyRequests {
					t.Fatalf("call %d of %d was already limited", i, tt.limit)
				}
			}

			r := tt.call(app, tt.limit+1)
			retry, err := strconv.Atoi(r.Header().Get("Retry-After"))
			if r.Code != http.StatusTooManyRequests || err != nil || retry < 1 {
				t.Errorf("call %d = %d Retry-After %q %s, want 429 with a wait", tt.limit+1, r.Code, r.Header().Get("Retry-After"), r.Body)
			}
		})
	}
}

// The limit is per user: one student's confirm-password attempts do not lock out another.
func TestRateLimitsArePerUser(t *testing.T) {
	app := testutil.NewApp(t)

	for range 7 {
		app.Do(http.MethodPost, "/api/auth/confirm-password", map[string]any{"password": "wrong"}, as(app, student))
	}
	if r := app.Do(http.MethodPost, "/api/auth/confirm-password", map[string]any{"password": "password123"}, as(app, student2)); r.Code != 200 {
		t.Errorf("another user's confirm-password = %d, want 200", r.Code)
	}
}

func TestEventsAreLimitedPerSession(t *testing.T) {
	app := testutil.NewApp(t)
	token := startAttempt(t, app, student2)
	other := startAttempt(t, app, student)

	post := func(token, email string) int {
		return app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token+"/events", map[string]any{"type": "window_blur"}, as(app, email)).Code
	}
	for i := 1; i <= 60; i++ {
		if code := post(token, student2); code != 200 {
			t.Fatalf("event %d = %d", i, code)
		}
	}
	if code := post(token, student2); code != 429 {
		t.Errorf("event 61 = %d, want 429", code)
	}
	if code := post(other, student); code != 200 {
		t.Errorf("another session's event = %d, want 200", code)
	}
}

func TestEveryResponseCarriesTheSecurityHeaders(t *testing.T) {
	app := testutil.NewApp(t)

	for name, r := range map[string]*testutil.Resp{
		"success":   app.Do(http.MethodGet, "/api/health", nil),
		"401":       app.Do(http.MethodGet, "/api/dashboard", nil),
		"404 route": app.Do(http.MethodGet, "/api/nope", nil),
		"405":       app.Do(http.MethodDelete, "/api/health", nil),
	} {
		for k, want := range map[string]string{"X-Content-Type-Options": "nosniff", "Referrer-Policy": "same-origin", "Cache-Control": "no-store"} {
			if got := r.Header().Get(k); got != want {
				t.Errorf("%s: %s = %q, want %q", name, k, got, want)
			}
		}
		if r.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s: no X-Request-ID", name)
		}
	}

	if r := app.Do(http.MethodGet, "/api/health", nil, testutil.WithHeader("X-Request-ID", "trace-42")); r.Header().Get("X-Request-ID") != "trace-42" {
		t.Errorf("a safe request id was not echoed: %q", r.Header().Get("X-Request-ID"))
	}
}
