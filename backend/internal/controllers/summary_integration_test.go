//go:build integration

package controllers_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/testutil"
)

func summary(t *testing.T, app *testutil.App, email string) map[string]any {
	t.Helper()

	r := app.Do(http.MethodGet, "/api/dashboard", nil, as(app, email))
	if r.Code != 200 {
		t.Fatalf("dashboard = %d %s", r.Code, r.Body)
	}

	return r.Data()
}

// Acceptance: opening a material without finishing it moves "last opened" and nothing else, and two sessions of
// study on one day count that day once.
func TestOpeningAMaterialAndStudyingTwiceInADay(t *testing.T) {
	app := testutil.NewApp(t)
	open := func(id int) {
		t.Helper()
		if r := app.Do(http.MethodGet, fmt.Sprintf("/api/learn/%d", id), nil, as(app, student2)); r.Code != 200 {
			t.Fatalf("open %d = %d %s", id, r.Code, r.Body)
		}
	}
	if d := summary(t, app, student2); d["last_activity"] != nil || len(d["streak"].(map[string]any)["active_dates"].([]any)) != 0 {
		t.Fatalf("a new student already has activity: %v", d["last_activity"])
	}

	open(101)
	app.Clock.Advance(time.Minute)
	open(102)

	d := summary(t, app, student2)
	last := d["last_activity"].(map[string]any)
	if last["id"] != 102.0 || last["opened_at"] == "" {
		t.Errorf("last opened = %v", last)
	}
	if d["progress"].(map[string]any)["materials_done"] != 0.0 {
		t.Errorf("opening completed something: %v", d["progress"])
	}
	streak := d["streak"].(map[string]any)
	if len(streak["active_dates"].([]any)) != 1 || streak["current"] != 1.0 {
		t.Errorf("streak = %v, want one day", streak)
	}

	app.Clock.Advance(24 * time.Hour)
	open(101)
	if s := summary(t, app, student2)["streak"].(map[string]any); s["current"] != 2.0 || len(s["active_dates"].([]any)) != 2 {
		t.Errorf("next day = %v", s)
	}
}

func TestSummaryCountsWhatIsLeftInThePlan(t *testing.T) {
	app := testutil.NewApp(t)
	publishedStructure(t, app) // checks the set as siswa2, who must still have access here
	app.Revoke(student2)
	if summary(t, app, student2)["access"] != nil {
		t.Fatal("no plan, no access block")
	}
	now := app.Clock.Now()
	grant(t, app, student2, map[string]any{"kind": "private_class", "class_name": "Rombel A", "starts_at": rfc3339(now)})

	d := summary(t, app, student2)
	access := d["access"].(map[string]any)
	if access["materials_remaining"] != nil || access["practices_remaining"] != 1.0 {
		t.Errorf("class access = %v, want practice only", access)
	}
	if r := access["remaining"].(map[string]any); r["months"] != 12.0 || r["days"] != 0.0 || access["days_left"].(float64) < 365 {
		t.Errorf("remaining = %v, %v days", r, access["days_left"])
	}
	if d["pretest_taken"] != false || d["level"] != nil {
		t.Errorf("pretest = %v %v", d["pretest_taken"], d["level"])
	}

	grant(t, app, student2, map[string]any{"kind": "subscription", "plan": "Basic", "ends_at": rfc3339(now.AddDate(0, 1, 0))})
	access = summary(t, app, student2)["access"].(map[string]any)
	cover := access["coverage"].(map[string]any)
	if access["materials_remaining"] != 20.0 || cover["materials"] != rfc3339(now.AddDate(0, 1, 0).Truncate(time.Second)) || cover["practice"] == cover["materials"] {
		t.Errorf("both grants = %v", access)
	}
}

func TestPublishedArticlesAndAdminProgress(t *testing.T) {
	app := testutil.NewApp(t)
	app.DB.Exec(`UPDATE posts SET published_at = ? WHERE slug = 'toefl-structure'`, app.Clock.Now().AddDate(0, 0, 1))
	me, adm := as(app, student2), as(app, admin)

	featured := summary(t, app, student2)["featured_posts"].([]any)
	if len(featured) != 1 || featured[0].(map[string]any)["slug"] != "listening-habits" {
		t.Errorf("featured = %v, a scheduled article must wait", featured)
	}
	if r := app.Do(http.MethodGet, "/api/posts/listening-habits", nil, me); r.Code != 200 || r.Data()["post"].(map[string]any)["body"] == "" {
		t.Errorf("article = %d %s", r.Code, r.Body)
	}
	for _, slug := range []string{"toefl-structure", "nothing"} {
		if r := app.Do(http.MethodGet, "/api/posts/"+slug, nil, me); r.Code != 404 {
			t.Errorf("%s = %d, want 404", slug, r.Code)
		}
	}

	id := userByEmail(t, app, student).ID
	r := app.Do(http.MethodGet, fmt.Sprintf("/api/admin/users/%d/progress", id), nil, adm)
	if r.Code != 200 || r.Data()["summary"].(map[string]any)["level"] != "B1" || len(r.Data()["mock_tests"].([]any)) != 1 || len(r.Data()["practice_attempts"].([]any)) != 1 {
		t.Errorf("participant = %d %s", r.Code, r.Body)
	}
	r = app.Do(http.MethodGet, "/api/admin/summary", nil, adm)
	levels, _ := r.Data()["levels"].(map[string]any)
	if r.Code != 200 || r.Data()["participants"] != 2.0 || r.Data()["mock_tests_completed"] != 1.0 || levels["B1"] != 1.0 || levels["untested"] != 1.0 {
		t.Errorf("aggregate = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, "/api/admin/users", nil, adm); r.Code != 200 || len(r.Data()["users"].([]any)) != 2 {
		t.Errorf("users = %d %s", r.Code, r.Body)
	}
	for _, path := range []string{"/api/admin/summary", "/api/admin/users", fmt.Sprintf("/api/admin/users/%d/progress", id)} {
		if r := app.Do(http.MethodGet, path, nil, me); r.Code != 403 {
			t.Errorf("student on %s = %d, want 403", path, r.Code)
		}
	}
	if r := app.Do(http.MethodGet, "/api/admin/users/999999/progress", nil, adm); r.Code != 404 {
		t.Errorf("unknown user = %d", r.Code)
	}
}
