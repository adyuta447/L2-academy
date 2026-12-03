//go:build integration

package controllers_test

import (
	"net/http"
	"sync"
	"testing"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/testutil"
)

// Acceptance: two devices logging in at the same moment leave exactly one session that can use the API.
func TestConcurrentLoginsLeaveOneSession(t *testing.T) {
	app := testutil.NewApp(t)

	const devices = 4
	cookies := make([][]*http.Cookie, devices)
	var wg sync.WaitGroup
	for i := range devices {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cookies[i] = app.Login(student)
		}()
	}
	wg.Wait()

	access, refresh := 0, 0
	for _, c := range cookies {
		if app.Do(http.MethodGet, "/api/dashboard", nil, testutil.WithCookies(cookieNamed(c, "l2_access"))).Code == http.StatusOK {
			access++
		}
		if app.Do(http.MethodPost, "/api/auth/refresh", `{}`, testutil.WithCookies(cookieNamed(c, "l2_refresh"))).Code == http.StatusOK {
			refresh++
		}
	}
	if access != 1 || refresh != 1 {
		t.Errorf("devices with a working access token = %d, refresh token = %d, want 1 and 1", access, refresh)
	}
}

func TestANewerLoginAndLogoutEndTheOlderSessionAtOnce(t *testing.T) {
	app := testutil.NewApp(t)
	first := testutil.WithCookies(cookieNamed(app.Login(student), "l2_access"))
	second := app.Login(student)
	asSecond := testutil.WithCookies(cookieNamed(second, "l2_access"))

	if r := app.Do(http.MethodGet, "/api/dashboard", nil, first); r.Code != http.StatusUnauthorized {
		t.Errorf("replaced device = %d, want 401", r.Code)
	}
	if r := app.Do(http.MethodGet, "/api/dashboard", nil, asSecond); r.Code != http.StatusOK {
		t.Errorf("current device = %d", r.Code)
	}

	// A Bearer client has no refresh cookie; logout must still end its session.
	bearer := testutil.WithHeader("Authorization", "Bearer "+cookieNamed(second, "l2_access").Value)
	if r := app.Do(http.MethodPost, "/api/auth/logout", nil, bearer); r.Code != http.StatusOK {
		t.Fatalf("logout = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, "/api/dashboard", nil, bearer); r.Code != http.StatusUnauthorized {
		t.Errorf("access token after logout = %d, want 401", r.Code)
	}
}

func TestAUserCannotRaiseTheirOwnRole(t *testing.T) {
	app := testutil.NewApp(t)

	r := app.Do(http.MethodPost, "/api/auth/register", map[string]any{
		"name": "Eve", "email": "eve@l2-academy.test", "password": "password123", "password_confirmation": "password123", "role": "admin",
	})
	if r.Code != http.StatusCreated {
		t.Fatalf("register = %d %s", r.Code, r.Body)
	}
	as := testutil.WithCookies(r.Result().Cookies()...)

	app.Do(http.MethodPatch, "/api/profile", map[string]any{"name": "Eve", "email": "eve@l2-academy.test", "role": "admin"}, as)

	if got := userByEmail(t, app, "eve@l2-academy.test").Role; got != models.RoleUser {
		t.Errorf("role = %q, want user", got)
	}
	if r := app.Do(http.MethodGet, "/api/admin/tryouts", nil, as); r.Code != http.StatusForbidden {
		t.Errorf("admin area = %d, want 403", r.Code)
	}
}
