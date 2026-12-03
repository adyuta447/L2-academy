//go:build integration

package controllers_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/testutil"
)

func rfc3339(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// grant records a grant through the admin API and returns its id.
func grant(t *testing.T, app *testutil.App, email string, body map[string]any) uint {
	t.Helper()

	r := app.Do(http.MethodPost, fmt.Sprintf("/api/admin/users/%d/access-grants", userByEmail(t, app, email).ID), body, as(app, admin))
	if r.Code != http.StatusCreated {
		t.Fatalf("grant = %d %s", r.Code, r.Body)
	}

	return uint(r.Data()["grant"].(map[string]any)["id"].(float64))
}

// Acceptance: the subscription ends while the study-group grant still runs; practice and mock tests stay open
// through the group grant, and once that ends too, access is refused.
func TestRombelKeepsPracticeAndMockTestsAfterTheSubscriptionEnds(t *testing.T) {
	app := testutil.NewApp(t)
	app.Revoke(student2)
	now := app.Clock.Now()

	grant(t, app, student2, map[string]any{"kind": "subscription", "plan": "Basic", "starts_at": rfc3339(now.AddDate(0, -1, 0)), "ends_at": rfc3339(now.Add(time.Hour))})
	grant(t, app, student2, map[string]any{"kind": "private_class", "class_name": "Rombel A", "starts_at": rfc3339(now)})

	start := func() int {
		return app.Do(http.MethodPost, "/api/tryouts/ITP-SIM-01/start", nil, as(app, student2)).Code
	}
	materials := func() int { return app.Do(http.MethodGet, "/api/learn/101", nil, as(app, student2)).Code }

	if materials() != http.StatusOK || start() != http.StatusCreated {
		t.Fatal("both grants running: materials and mock test must be open")
	}

	set, _ := publishedStructure(t, app)
	practice := func() int {
		return app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d", set), nil, as(app, student2)).Code
	}

	app.Clock.Advance(2 * time.Hour) // the subscription is over
	if got := practice(); got != http.StatusOK {
		t.Errorf("practice through the study group = %d, want 200", got)
	}
	if got := materials(); got != http.StatusForbidden {
		t.Errorf("materials with only the study group = %d, want 403", got)
	}
	if got := start(); got != http.StatusOK {
		t.Errorf("mock test through the study group = %d, want 200", got)
	}

	app.Clock.Advance(366 * 24 * time.Hour) // past the 12 months of the study group
	if got := practice(); got != http.StatusForbidden {
		t.Errorf("practice after both grants = %d, want 403", got)
	}
	r := app.Do(http.MethodPost, "/api/tryouts/ITP-SIM-01/start", nil, as(app, student2))
	if r.Code != http.StatusForbidden || r.Data()["message"] != "You do not have active access to mock tests." {
		t.Errorf("after both grants = %d %s, want 403", r.Code, r.Body)
	}
}

func TestPrivateClassGrantLastsTwelveCalendarMonths(t *testing.T) {
	app := testutil.NewApp(t)
	url := fmt.Sprintf("/api/admin/users/%d/access-grants", userByEmail(t, app, student2).ID)

	r := app.Do(http.MethodPost, url, map[string]any{
		"kind": "private_class", "class_name": "Privat", "starts_at": "2028-02-29T00:00:00Z", "ends_at": "2040-01-01T00:00:00Z", "features": []string{"materials"},
	}, as(app, admin))
	g, _ := r.Data()["grant"].(map[string]any)
	if r.Code != 201 || g["ends_at"] != "2029-02-28T00:00:00Z" || fmt.Sprint(g["features"]) != "[practice mock_test]" {
		t.Errorf("class grant = %d %s, want 12 months and only practice + mock_test", r.Code, r.Body)
	}

	for name, body := range map[string]map[string]any{
		"kind":     {"kind": "gift"},
		"plan":     {"kind": "subscription", "ends_at": "2040-01-01T00:00:00Z"},
		"ends_at":  {"kind": "subscription", "plan": "P"},
		"features": {"kind": "subscription", "plan": "P", "ends_at": "2040-01-01T00:00:00Z", "features": []string{"everything"}},
	} {
		if r := app.Do(http.MethodPost, url, body, as(app, admin)); r.Code != 422 || r.Data()[name] == nil {
			t.Errorf("%s = %d %s, want 422 on it", name, r.Code, r.Body)
		}
	}

	if r := app.Do(http.MethodPost, url, map[string]any{"kind": "private_class", "class_name": "x"}, as(app, student2)); r.Code != 403 {
		t.Errorf("a student granting access = %d, want 403", r.Code)
	}
}
