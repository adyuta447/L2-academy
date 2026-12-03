//go:build integration

package controllers_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/testutil"
)

func demoToken(t *testing.T, app *testutil.App) string {
	t.Helper()

	r := app.Do(http.MethodGet, "/api/tryouts/history", nil, as(app, student))
	items := r.Data()["items"].([]any)
	if r.Code != 200 || len(items) != 1 {
		t.Fatalf("history = %d %s", r.Code, r.Body)
	}

	return items[0].(map[string]any)["token"].(string)
}

func TestHistoryOfTheDemoLearner(t *testing.T) {
	app := testutil.NewApp(t)

	r := app.Do(http.MethodGet, "/api/tryouts/history", nil, as(app, student))
	d := r.Data()
	item := d["items"].([]any)[0].(map[string]any)

	// "history" must not be read as a test code (a route collision would answer "Test not found.").
	if r.Code != 200 || d["meta"].(map[string]any)["total"] != 1.0 || d["meta"].(map[string]any)["per_page"] != 20.0 {
		t.Fatalf("history = %d %s", r.Code, r.Body)
	}
	if item["total_score"] != 533.0 || item["cefr_level"] != "B1" || item["finish_reason"] != "submitted" || item["correct_count"] != 85.0 ||
		item["wrong_count"] != 0.0 || item["unanswered_count"] != 55.0 || item["total_questions"] != 140.0 || item["accuracy"] != 60.7 {
		t.Errorf("item = %v", item)
	}
	if tr := item["tryout"].(map[string]any); tr["code"] != "ITP-SIM-01" {
		t.Errorf("tryout = %v", tr)
	}
	secs := item["sections"].([]any)
	if len(secs) != 3 || secs[0].(map[string]any)["scaled_score"] != 53.0 || secs[1].(map[string]any)["correct"] != 25.0 || secs[2].(map[string]any)["total"] != 50.0 {
		t.Errorf("sections = %v", secs)
	}

	// Another student sees none of it; paging and its validation follow the admin lists.
	if n := len(app.Do(http.MethodGet, "/api/tryouts/history", nil, as(app, student2)).Data()["items"].([]any)); n != 0 {
		t.Errorf("student2 sees %d attempts", n)
	}
	for _, q := range []string{"page=0", "per_page=101", "per_page=x"} {
		if r := app.Do(http.MethodGet, "/api/tryouts/history?"+q, nil, as(app, student)); r.Code != 422 {
			t.Errorf("?%s = %d, want 422", q, r.Code)
		}
	}
	if r := app.Do(http.MethodGet, "/api/tryouts/history", nil); r.Code != 401 {
		t.Errorf("anonymous = %d, want 401", r.Code)
	}

	// Newest first, and a second page.
	token := startAttempt(t, app, student)
	app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token+"/finish", nil, as(app, student))
	two := app.Do(http.MethodGet, "/api/tryouts/history?per_page=1&page=1", nil, as(app, student)).Data()
	if first := two["items"].([]any)[0].(map[string]any); first["token"] != token || first["total_score"] != 310.0 || first["cefr_level"] != "A1" || first["accuracy"] != 0.0 {
		t.Errorf("newest = %v", first)
	}
	if rest := app.Do(http.MethodGet, "/api/tryouts/history?per_page=1&page=2", nil, as(app, student)).Data(); rest["items"].([]any)[0].(map[string]any)["total_score"] != 533.0 || rest["meta"].(map[string]any)["total"] != 2.0 {
		t.Errorf("page 2 = %v", rest)
	}
}

func TestResultOverHTTP(t *testing.T) {
	app := testutil.NewApp(t)
	token := demoToken(t, app)

	r := app.Do(http.MethodGet, "/api/results/"+token, nil, as(app, student))
	d := r.Data()
	score, secs := d["score"].(map[string]any), d["sections"].([]any)

	if r.Code != 200 || score["total"] != 533.0 || score["cefr"] != "B1" || score["min"] != 310.0 || score["max"] != 677.0 || score["is_estimate"] != true {
		t.Fatalf("result = %d %.400s", r.Code, r.Body)
	}
	if l := secs[0].(map[string]any); l["kind"] != "listening" || l["scaled_score"] != 53.0 || l["cefr"] != "B1" || l["min"] != 31.0 || l["max"] != 68.0 || l["unanswered"] != 20.0 {
		t.Errorf("listening = %v", l)
	}
	if secs[2].(map[string]any)["max"] != 67.0 {
		t.Error("Reading's maximum is 67")
	}
	if len(d["breakdown"].([]any)) != 10 || !strings.HasPrefix(d["disclaimer"].(string), "Unofficial TOEFL ITP-style practice score. Not an ETS score.") {
		t.Errorf("breakdown/disclaimer = %v / %v", len(d["breakdown"].([]any)), d["disclaimer"])
	}
	if sess := d["session"].(map[string]any); sess["status"] != "completed" || sess["finish_reason"] != "submitted" || sess["total_time_seconds"] != 3120.0 { // 52 minutes of playing the demo attempt
		t.Errorf("session = %v", sess)
	}
	if hiddenKeys.Match(r.Body.Bytes()) {
		t.Errorf("a result carries a hidden field: %s", hiddenKeys.Find(r.Body.Bytes()))
	}
}

func TestEvaluationOverHTTP(t *testing.T) {
	app := testutil.NewApp(t)
	token := demoToken(t, app)

	r := app.Do(http.MethodGet, "/api/evaluations/"+token, nil, as(app, student))
	d := r.Data()
	items := d["items"].([]any)
	first := items[0].(map[string]any)

	if r.Code != 200 || len(items) != 140 || len(d["sections"].([]any)) != 3 {
		t.Fatalf("evaluation = %d, %d items", r.Code, len(items))
	}
	if s := d["session"].(map[string]any); s["total_score"] != 533.0 || s["correct_count"] != 85.0 || s["wrong_count"] != 0.0 || s["unanswered_count"] != 55.0 || s["total_questions"] != 140.0 {
		t.Errorf("session = %v", s)
	}

	// The demo learner got the first question right; they are the whole cohort, so p is 1 and their option is 100%.
	if first["is_correct"] != true || first["your_answer"] != first["correct_answer"] || first["p_value"] != 1.0 || first["number"] != 1.0 || first["explanation"] == nil {
		t.Errorf("first item = %v", first)
	}
	for _, o := range first["options"].([]any) {
		opt := o.(map[string]any)
		if opt["is_correct"] == true && (opt["pick_count"] != 1.0 || opt["pick_percentage"] != 100.0) {
			t.Errorf("correct option = %v", opt)
		}
	}
	if last := items[139].(map[string]any); last["number"] != 50.0 || last["is_answered"] != false || last["p_value"] != 0.0 {
		t.Errorf("last item = %v", last)
	}
	stim := d["stimuli"].([]any)[0].(map[string]any)
	if stim["transcript"] == nil || !strings.HasPrefix(stim["audio_url"].(string), "/api/tryout_toefl_itp/"+token+"/stimuli/") {
		t.Errorf("stimulus = %v", stim)
	}
}

// Results, evaluations and attempts belong to their owner alone, and wait for the finish (§7.2 cases 14 and 15).
func TestResultAndEvaluationAccess(t *testing.T) {
	app := testutil.NewApp(t)
	done := demoToken(t, app)
	running := startAttempt(t, app, student2)

	for _, route := range []string{"/api/results/", "/api/evaluations/"} {
		if r := app.Do(http.MethodGet, route+done, nil); r.Code != 401 {
			t.Errorf("anonymous %s = %d, want 401", route, r.Code)
		}
		for _, who := range []string{student2, admin} {
			if r := app.Do(http.MethodGet, route+done, nil, as(app, who)); r.Code != 404 || r.Data()["message"] != "Exam session not found." {
				t.Errorf("%s %s%s = %d %s, want 404", who, route, "<token>", r.Code, r.Body)
			}
		}

		r := app.Do(http.MethodGet, route+running, nil, as(app, student2))
		if r.Code != 409 || r.Data()["message"] != "Finish the test to see your result." || r.Data()["redirect"] != "/tryout/exam/"+running {
			t.Errorf("%s before finishing = %d %s", route, r.Code, r.Body)
		}
		if r := app.Do(http.MethodGet, route+"not-a-uuid", nil, as(app, student)); r.Code != 404 {
			t.Errorf("%s with a malformed token = %d, want 404", route, r.Code)
		}
	}
}

// A completed last section shows its result without anyone calling finish (the lazy expiry also covers results).
func TestResultAfterTheLastSectionTimesOut(t *testing.T) {
	app := testutil.NewApp(t)
	token := startAttempt(t, app, student2)
	app.DB.Exec(`UPDATE tryout_toefl_itp_sessions SET status = 'in_progress', current_section = 3, section_deadline_at = ? WHERE token = ?`, app.Clock.Now().Add(-time.Minute), token)

	r := app.Do(http.MethodGet, "/api/results/"+token, nil, as(app, student2))
	if r.Code != 200 || r.Data()["session"].(map[string]any)["finish_reason"] != "time_up" || r.Data()["score"].(map[string]any)["total"] != 310.0 {
		t.Errorf("result = %d %.300s", r.Code, r.Body)
	}
}

// Statistics against numbers worked out by hand (§7.2): three attempts on question 1 answering A, A and nothing.
func TestAdminParticipantsAndItemStats(t *testing.T) {
	app := testutil.NewApp(t)
	root := adminOpt(app)
	app.DB.Exec(`DELETE FROM tryout_toefl_itp_sessions`)
	tid := seededTryoutID(t, app)
	q := questionIn(t, app, "listening", 0)

	var key string
	app.DB.Raw(`SELECT answer_key FROM questions WHERE id = ?`, q).Scan(&key)

	for i, email := range []string{student, student2, admin} {
		token := startAttempt(t, app, email)
		if i < 2 {
			app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token+"/answer", map[string]any{"question_id": q, "answer": "A"}, as(app, email))
		}
		app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token+"/finish", nil, as(app, email))
	}
	if r := app.Do(http.MethodPost, "/api/tryouts/ITP-SIM-01/start", nil, as(app, student)); r.Code != 201 { // one still running
		t.Fatalf("start = %d", r.Code)
	}

	stats := app.Do(http.MethodGet, fmt.Sprintf("/api/admin/tryouts/%d/item-stats", tid), nil, root)
	d := stats.Data()
	items := d["items"].([]any)
	first := items[0].(map[string]any)
	picks := first["picks"].(map[string]any)

	if stats.Code != 200 || d["completed_sessions"] != 3.0 || len(items) != 140 {
		t.Fatalf("item-stats = %d, completed %v, %d items", stats.Code, d["completed_sessions"], len(items))
	}
	wantP := 0.0
	if key == "A" {
		wantP = 0.667
	}
	if first["question_id"] != float64(q) || first["number"] != 1.0 || first["section_kind"] != "listening" || first["answer_key"] != key || first["p_value"] != wantP ||
		picks["A"] != 2.0 || picks["B"] != 0.0 || picks["blank"] != 1.0 {
		t.Errorf("first item = %v", first)
	}

	part := app.Do(http.MethodGet, fmt.Sprintf("/api/admin/tryouts/%d/participants", tid), nil, root)
	pd := part.Data()
	sum := pd["summary"].(map[string]any)
	rows := pd["items"].([]any)

	if part.Code != 200 || sum["attempts"] != 4.0 || sum["completed"] != 3.0 || sum["average_total"] != 310.0 || len(rows) != 4 || pd["meta"].(map[string]any)["total"] != 4.0 {
		t.Fatalf("participants = %d %s", part.Code, part.Body)
	}
	if dist := sum["cefr_distribution"].(map[string]any); dist["A1"] != 3.0 || dist["B1"] != 0.0 || len(dist) != 5 {
		t.Errorf("cefr distribution = %v", dist)
	}
	if avg := sum["average_by_section"].(map[string]any); avg["listening"] != 31.0 || avg["structure"] != 31.0 || avg["reading"] != 31.0 {
		t.Errorf("section averages = %v", avg)
	}
	newest := rows[0].(map[string]any)
	if newest["status"] != "in_progress" || newest["total_score"] != nil || newest["completed_at"] != nil || newest["user"].(map[string]any)["email"] != student || newest["strikes"] != 0.0 {
		t.Errorf("newest attempt = %v", newest)
	}
	if done := rows[3].(map[string]any); done["status"] != "completed" || done["finish_reason"] != "submitted" || done["cefr_level"] != "A1" || done["listening_score"] != 31.0 {
		t.Errorf("a finished attempt = %v", done)
	}

	// An empty test: no cohort, no p-values, null averages.
	empty := createDraft(t, app, "EMPTY-01")
	if e := app.Do(http.MethodGet, fmt.Sprintf("/api/admin/tryouts/%d/participants", empty), nil, root).Data()["summary"].(map[string]any); e["attempts"] != 0.0 || e["average_total"] != nil {
		t.Errorf("empty summary = %v", e)
	}
	if r := app.Do(http.MethodGet, "/api/admin/tryouts/99999/item-stats", nil, root); r.Code != 404 {
		t.Errorf("unknown test = %d, want 404", r.Code)
	}
	if r := app.Do(http.MethodGet, fmt.Sprintf("/api/admin/tryouts/%d/participants?per_page=2&page=2", tid), nil, root); len(r.Data()["items"].([]any)) != 2 {
		t.Errorf("page 2 = %s", r.Body)
	}
}
