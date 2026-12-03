//go:build integration

package controllers_test

import (
	"bytes"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/testutil"
)

// as signs the user in without bcrypt, using the app clock, so it stays valid however far a test moves time.
func as(app *testutil.App, email string) testutil.Opt {
	var u models.User
	if err := app.DB.Where("email = ?", email).First(&u).Error; err != nil {
		app.T.Fatalf("user %s: %v", email, err)
	}

	if u.SessionID == nil {
		sid := auth.NewSessionID()
		if err := app.DB.Model(&u).UpdateColumn("session_id", sid).Error; err != nil {
			app.T.Fatal(err)
		}
		u.SessionID = &sid
	}

	raw, _, err := app.Controller.Services.Auth.Tokens.IssueAccess(&u, *u.SessionID)
	if err != nil {
		app.T.Fatal(err)
	}

	return testutil.WithCookies(&http.Cookie{Name: middleware.AccessCookie, Value: raw})
}

func startAttempt(t *testing.T, app *testutil.App, email string) string {
	t.Helper()

	r := app.Do(http.MethodPost, "/api/tryouts/ITP-SIM-01/start", nil, as(app, email))
	if r.Code != http.StatusCreated {
		t.Fatalf("start = %d %s", r.Code, r.Body)
	}

	return r.Data()["token"].(string)
}

func questionIn(t *testing.T, app *testutil.App, kind string, i int) uint {
	t.Helper()

	var id uint
	app.DB.Raw(`SELECT q.id FROM questions q JOIN tryout_sections s ON s.id = q.section_id
	            WHERE s.kind = ? ORDER BY q.position, q.id LIMIT 1 OFFSET ?`, kind, i).Scan(&id)

	return id
}

func sectionID(app *testutil.App, kind string) (id uint) {
	app.DB.Raw(`SELECT id FROM tryout_sections WHERE kind = ? LIMIT 1`, kind).Scan(&id)

	return id
}

func TestTryoutCatalog(t *testing.T) {
	app := testutil.NewApp(t)

	if r := app.Do(http.MethodGet, "/api/tryouts", nil); r.Code != 401 {
		t.Errorf("anonymous = %d, want 401", r.Code)
	}

	list := func() map[string]any {
		return app.Do(http.MethodGet, "/api/tryouts", nil, as(app, student2)).Data()["tryouts"].([]any)[0].(map[string]any)
	}
	item := list()
	if item["code"] != "ITP-SIM-01" || item["questions_count"] != 140.0 || item["sections_count"] != 3.0 || item["duration_minutes"] != 115.0 ||
		item["sessions_count"] != 1.0 || item["existing_session"] != nil || item["is_upcoming"] != false || item["is_closed"] != false {
		t.Errorf("item = %v", item)
	}

	r := app.Do(http.MethodGet, "/api/tryouts/itp-sim-01", nil, as(app, student2)) // the code is case-insensitive
	secs := r.Data()["sections"].([]any)
	first := secs[0].(map[string]any)
	if r.Code != 200 || len(secs) != 3 || first["kind"] != "listening" || first["question_count"] != 50.0 || first["duration_minutes"] != 35.0 {
		t.Fatalf("show = %d %s", r.Code, r.Body)
	}
	if part := first["parts"].([]any)[0].(map[string]any); part["label"] != "Part A: Short conversations" || part["question_count"] != 30.0 {
		t.Errorf("part = %v", part)
	}
	if strings.Contains(r.Body.String(), "answer_key") {
		t.Error("the blueprint leaks answer keys")
	}

	token := startAttempt(t, app, student2)
	again := app.Do(http.MethodPost, "/api/tryouts/ITP-SIM-01/start", nil, as(app, student2))
	if again.Code != 200 || again.Data()["token"] != token || again.Data()["redirect"] != "/tryout/exam/"+token {
		t.Errorf("second start = %d %s, want 200 with the same token", again.Code, again.Body)
	}

	if ex := list()["existing_session"].(map[string]any); ex["token"] != token || ex["status"] != "in_progress" || ex["current_section"] != 1.0 || ex["total_score"] != nil {
		t.Errorf("existing_session = %v", ex)
	}
	if other := app.Do(http.MethodGet, "/api/tryouts", nil, as(app, admin)).Data()["tryouts"].([]any)[0].(map[string]any); other["existing_session"] != nil {
		t.Error("one user sees another's session")
	}
	// The demo learner's finished attempt is what they see: its score and level, not the other student's running one.
	if demo := app.Do(http.MethodGet, "/api/tryouts", nil, as(app, student)).Data()["tryouts"].([]any)[0].(map[string]any)["existing_session"].(map[string]any); demo["status"] != "completed" || demo["total_score"] != 533.0 || demo["cefr_level"] != "B1" {
		t.Errorf("demo learner's existing_session = %v", demo)
	}

	// A closed window and a future one are reported and enforced; an inactive test disappears.
	app.DB.Exec(`UPDATE tryouts SET start_at = ?`, app.Clock.Now().Add(time.Hour))
	if it := list(); it["is_upcoming"] != true || it["start_at"] == nil {
		t.Errorf("upcoming flags = %v", it)
	}
	if r := app.Do(http.MethodPost, "/api/tryouts/ITP-SIM-01/start", nil, as(app, student)); r.Code != 409 || !strings.HasPrefix(r.Data()["message"].(string), "This test opens on ") {
		t.Errorf("start before opening = %d %s", r.Code, r.Body)
	}

	app.DB.Exec(`UPDATE tryouts SET start_at = NULL, is_active = false`)
	if n := len(app.Do(http.MethodGet, "/api/tryouts", nil, as(app, student2)).Data()["tryouts"].([]any)); n != 0 {
		t.Errorf("%d inactive tests listed", n)
	}
	for _, p := range []string{"/api/tryouts/ITP-SIM-01", "/api/tryouts/NOPE"} {
		if r := app.Do(http.MethodGet, p, nil, as(app, student2)); r.Code != 404 || r.Data()["message"] != "Test not found." {
			t.Errorf("GET %s = %d %s", p, r.Code, r.Body)
		}
	}
	if r := app.Do(http.MethodPost, "/api/tryouts/ITP-SIM-01/start", nil, as(app, student)); r.Code != 404 {
		t.Errorf("start inactive = %d, want 404", r.Code)
	}
}

var hiddenKeys = regexp.MustCompile(`"(answer_key|explanation|transcript|is_correct)":`)

func TestTryoutToeflItpFlowOverHTTP(t *testing.T) {
	app := testutil.NewApp(t)
	token := startAttempt(t, app, student2)
	url := "/api/tryout_toefl_itp/" + token
	me := func() testutil.Opt { return as(app, student2) }

	show := app.Do(http.MethodGet, url, nil, me())
	if hiddenKeys.Match(show.Body.Bytes()) {
		t.Fatalf("the tryout_toefl_itp response leaks a hidden field: %s", hiddenKeys.Find(show.Body.Bytes()))
	}
	d := show.Data()
	sec := d["active_section"].(map[string]any)
	if show.Code != 200 || sec["remaining_seconds"] != 2100.0 || sec["kind"] != "listening" || len(d["questions"].([]any)) != 50 || d["break_seconds"] != 10.0 {
		t.Fatalf("show = %d %.300s", show.Code, show.Body)
	}
	q := d["questions"].([]any)[0].(map[string]any)
	st := d["stimuli"].([]any)[0].(map[string]any)
	if q["saved_answer"] != nil || len(q["options"].([]any)) != 4 || st["audio_url"] == nil || st["played"] != false {
		t.Errorf("first question / stimulus = %v / %v", q, st)
	}
	qid := q["id"].(float64)

	answer := func(body map[string]any) *testutil.Resp { return app.Do(http.MethodPost, url+"/answer", body, me()) }
	good := map[string]any{"question_id": qid, "answer": "B", "is_flagged": true, "time_spent_seconds": 12, "current_index": 4}

	if r := answer(good); r.Code != 200 || r.Data()["saved"] != true || r.Data()["remaining_seconds"] != 2100.0 {
		t.Errorf("answer = %d %s", r.Code, r.Body)
	}
	if got := app.Do(http.MethodGet, url, nil, me()).Data(); got["session"].(map[string]any)["current_question_index"] != 4.0 ||
		got["questions"].([]any)[0].(map[string]any)["saved_answer"] != "B" {
		t.Error("a reload did not resume the saved answer and position")
	}

	bad := map[string]struct {
		body  map[string]any
		field string
		want  string
	}{
		"bad label":      {map[string]any{"question_id": qid, "answer": "E"}, "answer", "The selected answer is invalid."},
		"no question":    {map[string]any{"answer": "A"}, "question_id", "The question id field is required."},
		"negative time":  {map[string]any{"question_id": qid, "time_spent_seconds": -1}, "time_spent_seconds", "The time spent seconds must be greater than or equal to 0."},
		"unknown":        {map[string]any{"question_id": 99999999, "answer": "A"}, "question_id", "The selected question id is invalid."},
		"negative index": {map[string]any{"question_id": qid, "current_index": -3}, "current_index", "The current index must be greater than or equal to 0."},
	}
	for name, c := range bad {
		if r := answer(c.body); r.Code != 422 || r.Data()[c.field] != c.want {
			t.Errorf("%s = %d %s, want 422 %s = %q", name, r.Code, r.Body, c.field, c.want)
		}
	}
	if r := app.Do(http.MethodPost, url+"/answer", `{"question_id":`, me()); r.Code != 400 {
		t.Errorf("broken JSON = %d, want 400", r.Code)
	}

	other := map[string]any{"question_id": questionIn(t, app, "structure", 0), "answer": "A"}
	if r := answer(other); r.Code != 409 || r.Data()["message"] != "This question is not in the active section." {
		t.Errorf("question of another section = %d %s", r.Code, r.Body)
	}

	// next-section: validation, the break, the second section.
	next := func(body any) *testutil.Resp { return app.Do(http.MethodPost, url+"/next-section", body, me()) }
	if r := next(map[string]any{}); r.Code != 422 || r.Data()["section_id"] == nil {
		t.Errorf("next without section_id = %d %s", r.Code, r.Body)
	}
	tooMany := make([]map[string]any, 61)
	for i := range tooMany {
		tooMany[i] = map[string]any{"question_id": qid}
	}
	if r := next(map[string]any{"section_id": sectionID(app, "listening"), "answers": tooMany}); r.Code != 422 || r.Data()["answers"] == nil {
		t.Errorf("61 answers = %d %s", r.Code, r.Body)
	}
	if r := next(map[string]any{"section_id": sectionID(app, "listening"), "answers": []map[string]any{{"question_id": qid, "answer": "C"}}}); r.Code != 200 || r.Data()["status"] != "section_break" || r.Data()["remaining_seconds"] != nil {
		t.Errorf("leave section 1 = %d %s", r.Code, r.Body)
	}

	// While the break lasts, nothing about the questions is served and answers are refused with a link back.
	brk := app.Do(http.MethodGet, url, nil, me()).Data()
	if brk["active_section"] != nil || len(brk["questions"].([]any)) != 0 || brk["session"].(map[string]any)["status"] != "section_break" {
		t.Errorf("break state = %v", brk)
	}
	if r := answer(good); r.Code != 409 || r.Data()["redirect"] != "/tryout/exam/"+token {
		t.Errorf("answer during the break = %d %s", r.Code, r.Body)
	}

	if r := next(map[string]any{"section_id": sectionID(app, "listening")}); r.Code != 200 || r.Data()["status"] != "in_progress" || r.Data()["current_section"] != 2.0 || r.Data()["remaining_seconds"] != 1500.0 {
		t.Errorf("start section 2 = %d %s", r.Code, r.Body)
	}

	// finish accepts an empty body, is idempotent, and sends everyone to the result afterwards.
	fin := app.Do(http.MethodPost, url+"/finish", nil, me())
	if fin.Code != 200 || fin.Data()["redirect"] != "/tryout/result/"+token || fin.Data()["total_score"] != 310.0 { // nothing but blanks scores the minimum
		t.Fatalf("finish = %d %s", fin.Code, fin.Body)
	}
	if r := app.Do(http.MethodPost, url+"/finish", map[string]any{}, me()); r.Code != 200 || r.Data()["redirect"] != fin.Data()["redirect"] {
		t.Errorf("second finish = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, url, nil, me()); r.Code != 409 || r.Data()["redirect"] != "/tryout/result/"+token || r.Data()["message"] != "This test is already finished." {
		t.Errorf("show after finishing = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodPost, url+"/finish", map[string]any{"answers": []map[string]any{{"question_id": qid, "answer": "Z"}}}, me()); r.Code != 422 {
		t.Errorf("finish with a bad batch item = %d, want 422", r.Code)
	}
}

func TestTryoutToeflItpEventsOverHTTP(t *testing.T) {
	app := testutil.NewApp(t)
	token := startAttempt(t, app, student2)
	url := "/api/tryout_toefl_itp/" + token + "/events"
	post := func(body any) *testutil.Resp { return app.Do(http.MethodPost, url, body, as(app, student2)) }

	var stim uint
	app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? ORDER BY position LIMIT 1`, sectionID(app, "listening")).Scan(&stim)

	for name, body := range map[string]map[string]any{
		"unknown type":       {"type": "teleport"},
		"missing type":       {},
		"meta not an object": {"type": "window_blur", "meta": []int{1}},
		"meta too large":     {"type": "window_blur", "meta": map[string]string{"x": strings.Repeat("y", 1100)}},
		"audio no stimulus":  {"type": "audio_play"},
	} {
		if r := post(body); r.Code != 422 {
			t.Errorf("%s = %d %s, want 422", name, r.Code, r.Body)
		}
	}

	if r := post(map[string]any{"type": "audio_play", "stimulus_id": stim}); r.Code != 200 || r.Data()["strikes"] != 0.0 {
		t.Errorf("first play = %d %s", r.Code, r.Body)
	}
	if r := post(map[string]any{"type": "audio_play", "stimulus_id": stim}); r.Code != 409 || r.Data()["message"] != "This audio has already been played." {
		t.Errorf("second play = %d %s", r.Code, r.Body)
	}
	if r := post(map[string]any{"type": "window_blur", "meta": map[string]any{"ms": 40}}); r.Code != 200 {
		t.Errorf("event after a refused duplicate = %d %s", r.Code, r.Body)
	}

	if r := post(map[string]any{"type": "visibility_hidden"}); r.Code != 200 || r.Data()["strikes"] != 1.0 || r.Data()["finished"] != false || r.Data()["max_strikes"] != 2.0 {
		t.Errorf("first strike = %d %s", r.Code, r.Body)
	}
	r := post(map[string]any{"type": "visibility_hidden"})
	if r.Code != 200 || r.Data()["finished"] != true || r.Data()["redirect"] != "/tryout/result/"+token {
		t.Errorf("second strike = %d %s", r.Code, r.Body)
	}
	if r := post(map[string]any{"type": "window_blur"}); r.Code != 409 {
		t.Errorf("event after the test ended = %d, want 409", r.Code)
	}

	// 429 once a session has logged the maximum.
	token2 := startAttempt(t, app, student)
	var id uint
	app.DB.Raw(`SELECT id FROM tryout_toefl_itp_sessions WHERE token = ?`, token2).Scan(&id)
	app.DB.Exec(`INSERT INTO tryout_toefl_itp_events (session_id, type, section) SELECT ?, 'window_blur', 1 FROM generate_series(1, 500)`, id)
	if r := app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token2+"/events", map[string]any{"type": "window_blur"}, as(app, student)); r.Code != 429 {
		t.Errorf("event 501 = %d %s, want 429", r.Code, r.Body)
	}
}

// Acceptance: an answer after the deadline is refused, the running section follows the server clock, and the
// answers given in time stay.
func TestLateAnswerOverHTTP(t *testing.T) {
	app := testutil.NewApp(t)
	token := startAttempt(t, app, student2)
	url := "/api/tryout_toefl_itp/" + token
	inTime := map[string]any{"question_id": questionIn(t, app, "listening", 1), "answer": "B"}
	if r := app.Do(http.MethodPost, url+"/answer", inTime, as(app, student2)); r.Code != 200 {
		t.Fatalf("answer in time = %d %s", r.Code, r.Body)
	}

	app.Clock.Advance(2100*time.Second + 6*time.Second)
	body := map[string]any{"question_id": questionIn(t, app, "listening", 0), "answer": "A"}
	r := app.Do(http.MethodPost, url+"/answer", body, as(app, student2))
	if r.Code != 409 || r.Data()["message"] != "The time for that section is over." || r.Data()["redirect"] != "/tryout/exam/"+token {
		t.Errorf("late answer = %d %s", r.Code, r.Body)
	}
	if got := app.Do(http.MethodGet, url, nil, as(app, student2)).Data(); got["session"].(map[string]any)["current_section"] != 2.0 ||
		got["active_section"].(map[string]any)["remaining_seconds"] != 1494.0 {
		t.Errorf("the test must have moved on by the server clock: %v %v", got["session"], got["active_section"])
	}
	var stored string
	app.DB.Raw(`SELECT string_agg(a.selected, ',') FROM tryout_toefl_itp_answers a JOIN tryout_toefl_itp_sessions s ON s.id = a.session_id WHERE s.token = ?`, token).Scan(&stored)
	if stored != "B" {
		t.Errorf("stored answers = %q, want only the one given in time", stored)
	}

	var tryout int
	app.DB.Raw(`SELECT tryout_id FROM tryout_toefl_itp_sessions WHERE token = ?`, token).Scan(&tryout)
	events := fmt.Sprintf("/api/admin/tryouts/%d/participants/%s/events", tryout, token)
	r = app.Do(http.MethodGet, events, nil, as(app, admin))
	list, _ := r.Data()["events"].([]any)
	if r.Code != 200 || len(list) != 1 || list[0].(map[string]any)["type"] != "answer_after_deadline" || list[0].(map[string]any)["section"] != 1.0 {
		t.Errorf("admin signals = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, events, nil, as(app, student2)); r.Code != 403 {
		t.Errorf("a student reading signals = %d, want 403", r.Code)
	}
	if r := app.Do(http.MethodPost, url+"/events", map[string]any{"type": "answer_after_deadline"}, as(app, student2)); r.Code != 422 {
		t.Errorf("a client forging a server signal = %d, want 422", r.Code)
	}

	// Once the last deadline has passed the test is finished for good.
	app.Clock.Advance(2 * time.Hour)
	if r := app.Do(http.MethodGet, url, nil, as(app, student2)); r.Code != 409 || r.Data()["redirect"] != "/tryout/result/"+token {
		t.Errorf("show after the last deadline = %d %s", r.Code, r.Body)
	}
}

// sit answers the section that is running (all but the last skip questions), through the API.
func sit(t *testing.T, app *testutil.App, url string, skip int) (sectionID any) {
	t.Helper()

	r := app.Do(http.MethodGet, url, nil, as(app, student2))
	if r.Code != 200 {
		t.Fatalf("state = %d %s", r.Code, r.Body)
	}
	questions := r.Data()["questions"].([]any)
	var answers []map[string]any
	for _, q := range questions[:len(questions)-skip] {
		answers = append(answers, map[string]any{"question_id": q.(map[string]any)["id"], "answer": "C"})
	}
	for _, a := range answers {
		if r := app.Do(http.MethodPost, url+"/answer", a, as(app, student2)); r.Code != 200 {
			t.Fatalf("answer = %d %s", r.Code, r.Body)
		}
	}

	return r.Data()["active_section"].(map[string]any)["id"]
}

// Acceptance: a partial attempt is refused in both export modes; a complete one exports in both, and only the
// second holds the student's answers.
func TestMockTestExport(t *testing.T) {
	app := testutil.NewApp(t)
	app.DB.Exec(`UPDATE questions SET explanation = 'EXPLAINWHY'`)
	app.DB.Exec(`UPDATE stimuli SET transcript = 'TRANSCRIPTTEXT' WHERE kind = 'audio'`)

	export := func(token, mode string) *testutil.Resp {
		return app.Do(http.MethodGet, "/api/tryout_toefl_itp/"+token+"/export?mode="+mode, nil, as(app, student2))
	}
	finish := func(url string) {
		t.Helper()
		if r := app.Do(http.MethodPost, url+"/finish", nil, as(app, student2)); r.Code != 200 {
			t.Fatalf("finish = %d %s", r.Code, r.Body)
		}
	}
	eligible := func(token string) any {
		return app.Do(http.MethodGet, "/api/results/"+token, nil, as(app, student2)).Data()["export_eligible"]
	}
	modes := []string{"questions_explanations", "all_with_user_answers"}

	partial := startAttempt(t, app, student2)
	if r := export(partial, modes[0]); r.Code != 409 {
		t.Errorf("export while sitting = %d, want 409", r.Code)
	}
	sit(t, app, "/api/tryout_toefl_itp/"+partial, 0)
	finish("/api/tryout_toefl_itp/" + partial)
	for _, mode := range modes {
		if r := export(partial, mode); r.Code != 409 {
			t.Errorf("partial attempt, %s = %d, want 409", mode, r.Code)
		}
	}
	if eligible(partial) != false {
		t.Error("an ended partial attempt must not count as exportable")
	}

	complete := startAttempt(t, app, student2)
	url := "/api/tryout_toefl_itp/" + complete
	for range 2 {
		section := sit(t, app, url, 0)
		for range 2 { // leave, then start the next
			if r := app.Do(http.MethodPost, url+"/next-section", map[string]any{"section_id": section}, as(app, student2)); r.Code != 200 {
				t.Fatalf("next = %d %s", r.Code, r.Body)
			}
		}
	}
	sit(t, app, url, 0)
	finish(url)
	if eligible(complete) != true {
		t.Fatal("a fully submitted and answered attempt must be exportable")
	}

	for _, mode := range modes {
		r := export(complete, mode)
		body := r.Body.String()
		if r.Code != 200 || r.Header().Get("Content-Type") != "application/pdf" {
			t.Fatalf("%s = %d %s", mode, r.Code, r.Body)
		}
		for _, want := range []string{"EXPLAINWHY", "TRANSCRIPTTEXT", "Answer key:"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q", mode, want)
			}
		}
		if got := strings.Contains(body, "Your answer: C"); got != (mode == "all_with_user_answers") {
			t.Errorf("%s holds the user's answers = %v", mode, got)
		}
	}
	if r := export(complete, "everything"); r.Code != 422 {
		t.Errorf("unknown mode = %d, want 422", r.Code)
	}
}

// Every route of a session answers 401 to anyone not signed in and 404 to everyone but its owner, admins included.
func TestTryoutToeflItpRoutesAreOwnerOnly(t *testing.T) {
	app := testutil.NewApp(t)
	token := startAttempt(t, app, student2)

	n := 0
	for _, route := range app.Router.Routes() {
		if !strings.HasPrefix(route.Path, "/api/tryout_toefl_itp/") {
			continue
		}
		n++

		path := strings.NewReplacer(":token", token, ":stimulus", "1").Replace(route.Path)
		var body any
		if route.Method != http.MethodGet {
			body = map[string]any{"question_id": 1, "section_id": 1, "type": "window_blur"}
		}

		if r := app.Do(route.Method, path, body); r.Code != 401 {
			t.Errorf("anonymous %s %s = %d, want 401", route.Method, route.Path, r.Code)
		}
		for _, who := range []string{student, admin} {
			if r := app.Do(route.Method, path, body, as(app, who)); r.Code != 404 || r.Data()["message"] != "Exam session not found." {
				t.Errorf("%s %s %s = %d %s, want 404", who, route.Method, route.Path, r.Code, r.Body)
			}
		}
	}
	if n != 7 {
		t.Errorf("found %d tryout_toefl_itp routes, want 7", n)
	}
	if r := app.Do(http.MethodGet, "/api/tryout_toefl_itp/not-a-uuid", nil, as(app, student2)); r.Code != 404 {
		t.Errorf("a malformed token = %d, want 404", r.Code)
	}
}

func TestTryoutToeflItpAudioOverHTTP(t *testing.T) {
	app := testutil.NewApp(t)
	if err := app.Controller.Storage.Put("audio/placeholder.wav", bytes.NewReader(wavBytes())); err != nil {
		t.Fatal(err)
	}
	token := startAttempt(t, app, student2)
	me := func() testutil.Opt { return as(app, student2) }

	var stim, passage uint
	app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? ORDER BY position LIMIT 1`, sectionID(app, "listening")).Scan(&stim)
	app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? LIMIT 1`, sectionID(app, "reading")).Scan(&passage)
	audio := func(id any) string { return fmt.Sprintf("/api/tryout_toefl_itp/%s/stimuli/%v/audio", token, id) }

	whole := app.Do(http.MethodGet, audio(stim), nil, me())
	if whole.Code != 200 || whole.Body.Len() != len(wavBytes()) || whole.Header().Get("Content-Type") != "audio/wav" || whole.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("audio = %d %d bytes %s %s", whole.Code, whole.Body.Len(), whole.Header().Get("Content-Type"), whole.Header().Get("Cache-Control"))
	}
	if r := app.Do(http.MethodGet, audio(stim), nil, me(), testutil.WithHeader("Range", "bytes=0-3")); r.Code != 206 || r.Body.String() != "RIFF" {
		t.Errorf("range = %d %q", r.Code, r.Body)
	}

	for name, c := range map[string]struct {
		id   any
		want int
	}{"a passage": {passage, 404}, "unknown": {99999999, 404}, "not a number": {"abc", 404}} {
		if r := app.Do(http.MethodGet, audio(c.id), nil, me()); r.Code != c.want {
			t.Errorf("%s = %d, want %d", name, r.Code, c.want)
		}
	}

	// Leave section 1: its audio is no longer served, with a JSON explanation rather than a file.
	app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token+"/next-section", map[string]any{"section_id": sectionID(app, "listening")}, me())
	if r := app.Do(http.MethodGet, audio(stim), nil, me()); r.Code != 409 {
		t.Errorf("audio during the break = %d, want 409", r.Code)
	}
	app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token+"/next-section", map[string]any{"section_id": sectionID(app, "listening")}, me())
	if r := app.Do(http.MethodGet, audio(stim), nil, me()); r.Code != 409 || r.Data()["message"] != "This audio is not in the active section." {
		t.Errorf("audio of an earlier section = %d %s", r.Code, r.Body)
	}

	app.Do(http.MethodPost, "/api/tryout_toefl_itp/"+token+"/finish", nil, me())
	if r := app.Do(http.MethodGet, audio(stim), nil, me()); r.Code != 200 {
		t.Errorf("audio after finishing = %d, want 200", r.Code)
	}

	// A missing file is a clean 404, not a 500.
	app.DB.Exec(`UPDATE stimuli SET audio_path = 'audio/gone.wav' WHERE id = ?`, stim)
	if r := app.Do(http.MethodGet, audio(stim), nil, me()); r.Code != 404 {
		t.Errorf("missing file = %d, want 404", r.Code)
	}
}

// An admin lengthening or shortening a section must not move a running attempt's clock (case 20).
func TestAdminDurationChangeLeavesRunningAttempts(t *testing.T) {
	app := testutil.NewApp(t)
	token := startAttempt(t, app, student2)

	r := app.Do(http.MethodPut, fmt.Sprintf("/api/admin/tryouts/%d/sections/%d", seededTryoutID(t, app), sectionID(app, "listening")),
		map[string]any{"duration_minutes": 5}, as(app, admin))
	if r.Code != 200 {
		t.Fatalf("admin update = %d %s", r.Code, r.Body)
	}

	sec := app.Do(http.MethodGet, "/api/tryout_toefl_itp/"+token, nil, as(app, student2)).Data()["active_section"].(map[string]any)
	if sec["allocated_seconds"] != 2100.0 || sec["remaining_seconds"] != 2100.0 {
		t.Errorf("active section = %v, want the 35 minutes the attempt started with", sec)
	}
}
