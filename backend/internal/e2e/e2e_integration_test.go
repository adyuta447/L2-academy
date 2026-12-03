//go:build integration

// Package e2e drives the API over real HTTP the way the frontend does: cookies, CSRF headers and a refresh when
// the access token has expired. The clock is the test's, so nothing sleeps.
package e2e_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/testutil"
	"github.com/l2-academy/backend/internal/toefl"
)

type reply struct {
	Status string
	Code   int
	Data   map[string]any
	Raw    []byte
}

// client is one browser: a cookie jar and the Origin header Next's rewrite forwards.
type client struct {
	t       *testing.T
	app     *testutil.App
	base    string
	cookies map[string]string
}

func newClient(t *testing.T, app *testutil.App, base string) *client {
	return &client{t: t, app: app, base: base, cookies: map[string]string{}}
}

func (c *client) send(method, path string, body any, only map[string]string, headers map[string]string) reply {
	c.t.Helper()

	var reader io.Reader = http.NoBody
	if body != nil {
		raw, _ := json.Marshal(body)
		reader = bytes.NewReader(raw)
	}

	req, _ := http.NewRequest(method, c.base+path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet {
		req.Header.Set("Origin", testutil.TestOrigin)
	}
	for k, v := range headers {
		if v == "" {
			req.Header.Del(k)
		} else {
			req.Header.Set(k, v)
		}
	}

	jar := c.cookies
	if only != nil {
		jar = only
	}
	for name, value := range jar {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()

	if only == nil { // a replay with hand-picked cookies must not disturb the browser's jar
		for _, ck := range resp.Cookies() {
			if ck.MaxAge < 0 || ck.Value == "" {
				delete(c.cookies, ck.Name)
			} else {
				c.cookies[ck.Name] = ck.Value
			}
		}
	}

	raw, _ := io.ReadAll(resp.Body)
	r := reply{Code: resp.StatusCode, Raw: raw}
	var env struct {
		Status string         `json:"status"`
		Data   map[string]any `json:"data"`
	}
	_ = json.Unmarshal(raw, &env)
	r.Status, r.Data = env.Status, env.Data

	return r
}

// call is request.ts: on a 401 from anything but /api/auth/* refresh once and repeat the request once.
func (c *client) call(method, path string, body any) reply {
	c.t.Helper()

	r := c.send(method, path, body, nil, nil)
	if r.Code == http.StatusUnauthorized && !strings.HasPrefix(path, "/api/auth/") {
		if again := c.send(http.MethodPost, "/api/auth/refresh", map[string]any{}, nil, nil); again.Code == http.StatusOK {
			r = c.send(method, path, body, nil, nil)
		}
	}

	return r
}

func (c *client) mustCall(want int, method, path string, body any) reply {
	c.t.Helper()

	r := c.call(method, path, body)
	if r.Code != want {
		c.t.Fatalf("%s %s = %d, want %d: %.300s", method, path, r.Code, want, r.Raw)
	}

	return r
}

func (c *client) login(email string) {
	c.t.Helper()
	c.mustCall(200, "POST", "/api/auth/login", map[string]any{"email": email, "password": "password123", "remember": true})
}

func setup(t *testing.T) (*testutil.App, string) {
	t.Helper()

	app := testutil.NewApp(t)
	srv := httptest.NewServer(app.Router)
	t.Cleanup(srv.Close)
	app.DB.Exec(`DELETE FROM tryout_toefl_itp_sessions`) // the seeded demo attempt would blur the counts below

	return app, srv.URL
}

// (a) Sign up, sign out, sign in, refresh, and a replayed old refresh token burns the whole session family.
func TestAuthLifecycle(t *testing.T) {
	app, base := setup(t)
	c := newClient(t, app, base)

	reg := c.mustCall(201, "POST", "/api/auth/register", map[string]any{"name": "New Student", "email": "new@example.com", "password": "password123", "password_confirmation": "password123"})
	if reg.Data["redirect"] != "/dashboard" || reg.Data["access_token"] == nil || c.cookies["l2_access"] == "" || c.cookies["l2_refresh"] == "" {
		t.Fatalf("register = %s, cookies %v", reg.Raw, c.cookies)
	}
	if strings.Contains(string(reg.Raw), c.cookies["l2_refresh"]) {
		t.Error("the refresh token appeared in a response body")
	}
	if me := c.mustCall(200, "GET", "/api/auth/me", nil); me.Data["user"].(map[string]any)["email"] != "new@example.com" {
		t.Errorf("me = %s", me.Raw)
	}

	c.mustCall(200, "POST", "/api/auth/logout", nil)
	if me := c.mustCall(200, "GET", "/api/auth/me", nil); me.Data["user"] != nil {
		t.Errorf("me after logout = %s", me.Raw)
	}

	c.login("new@example.com")
	oldRefresh := c.cookies["l2_refresh"]

	c.mustCall(200, "POST", "/api/auth/refresh", map[string]any{})
	newRefresh := c.cookies["l2_refresh"]
	if newRefresh == oldRefresh {
		t.Fatal("refresh did not rotate the token")
	}

	// Replaying the old token right away is tolerated (two tabs racing): it earns an access token and nothing more.
	app.Clock.Advance(10 * time.Second)
	if r := c.send("POST", "/api/auth/refresh", map[string]any{}, map[string]string{"l2_refresh": oldRefresh}, nil); r.Code != 200 {
		t.Errorf("replay within the grace window = %d %s", r.Code, r.Raw)
	}

	// Past the window it is theft: the old token fails and so does the new one.
	app.Clock.Advance(31 * time.Second)
	r := c.send("POST", "/api/auth/refresh", map[string]any{}, map[string]string{"l2_refresh": oldRefresh}, nil)
	if r.Code != 401 || r.Data["redirect"] != "/login" {
		t.Errorf("late replay = %d %s, want 401", r.Code, r.Raw)
	}
	if r := c.send("POST", "/api/auth/refresh", map[string]any{}, map[string]string{"l2_refresh": newRefresh}, nil); r.Code != 401 {
		t.Errorf("the live token of a burned family = %d, want 401", r.Code)
	}
}

func scoreOf(t *testing.T, app *testutil.App, correct [3]int) int {
	t.Helper()

	return toefl.Total(toefl.EstimateTable(toefl.Listening)[correct[0]], toefl.EstimateTable(toefl.Structure)[correct[1]], toefl.EstimateTable(toefl.Reading)[correct[2]])
}

// (b) A whole sitting: answers in every section, a section that runs out, the break, finish, result, review, history.
func TestAWholeSitting(t *testing.T) {
	app, base := setup(t)
	c := newClient(t, app, base)
	c.login("siswa2@l2-academy.test")

	token := c.mustCall(201, "POST", "/api/tryouts/ITP-SIM-01/start", nil).Data["token"].(string)
	sitting := "/api/tryout_toefl_itp/" + token
	correct := [3]int{}

	answerSome := func(st map[string]any, section, right, wrong int) {
		t.Helper()
		app.Clock.Advance(5 * time.Minute) // time spent is capped by how long the section has run
		qs := st["questions"].([]any)
		for i := 0; i < right+wrong; i++ {
			id := qs[i].(map[string]any)["id"]

			var key string
			app.DB.Raw(`SELECT answer_key FROM questions WHERE id = ?`, id).Scan(&key)
			pick := key
			if i >= right {
				pick = map[string]string{"A": "B", "B": "C", "C": "D", "D": "A"}[key]
			}

			c.mustCall(200, "POST", sitting+"/answer", map[string]any{"question_id": id, "answer": pick, "is_flagged": i == 0, "time_spent_seconds": 15, "current_index": i})
		}
		correct[section-1] = right
	}

	st := c.mustCall(200, "GET", sitting, nil).Data
	if st["session"].(map[string]any)["status"] != "in_progress" || len(st["questions"].([]any)) != 50 {
		t.Fatalf("show = %.200s", st)
	}
	answerSome(st, 1, 20, 5)

	// Section 1 runs out while the student is away. The access token has expired too, so the client refreshes.
	app.Clock.Advance(35*time.Minute + 6*time.Second)
	st = c.mustCall(200, "GET", sitting, nil).Data
	if st["session"].(map[string]any)["status"] != "section_break" || st["active_section"] != nil || len(st["questions"].([]any)) != 0 {
		t.Fatalf("after the deadline = %v", st["session"])
	}

	// next-section 1/3: from the break into section 2. Answers sent to a locked section are not taken.
	next := func(section any) map[string]any {
		return c.mustCall(200, "POST", sitting+"/next-section", map[string]any{"section_id": section}).Data
	}
	section1 := st["sections"].([]any)[0].(map[string]any)["id"]
	if n := next(section1); n["status"] != "in_progress" || n["current_section"] != 2.0 {
		t.Fatalf("start section 2 = %v", n)
	}
	st = c.mustCall(200, "GET", sitting, nil).Data
	answerSome(st, 2, 15, 5)

	// 2/3: leave section 2 (break); 3/3: start section 3.
	section2 := st["active_section"].(map[string]any)["id"]
	if n := next(section2); n["status"] != "section_break" {
		t.Fatalf("leave section 2 = %v", n)
	}
	if n := next(section2); n["status"] != "in_progress" || n["current_section"] != 3.0 || n["remaining_seconds"] != 3300.0 {
		t.Fatalf("start section 3 = %v", n)
	}
	st = c.mustCall(200, "GET", sitting, nil).Data
	answerSome(st, 3, 30, 0)

	fin := c.mustCall(200, "POST", sitting+"/finish", nil).Data
	want := scoreOf(t, app, correct)
	if fin["total_score"] != float64(want) || fin["redirect"] != "/tryout/result/"+token {
		t.Fatalf("finish = %v, want total %d", fin, want)
	}

	res := c.mustCall(200, "GET", "/api/results/"+token, nil).Data
	secs := res["sections"].([]any)
	if res["score"].(map[string]any)["total"] != float64(want) || secs[0].(map[string]any)["correct"] != 20.0 || secs[0].(map[string]any)["wrong"] != 5.0 ||
		secs[0].(map[string]any)["unanswered"] != 25.0 || secs[1].(map[string]any)["correct"] != 15.0 || secs[2].(map[string]any)["correct"] != 30.0 {
		t.Errorf("result = %v", res["score"])
	}

	ev := c.mustCall(200, "GET", "/api/evaluations/"+token, nil).Data
	items := ev["items"].([]any)
	if first := items[0].(map[string]any); first["is_correct"] != true || first["is_flagged"] != true || first["time_spent_seconds"] != 15.0 {
		t.Errorf("first reviewed item = %v", first)
	}
	if s := ev["session"].(map[string]any); s["correct_count"] != 65.0 || s["wrong_count"] != 10.0 || s["unanswered_count"] != 65.0 {
		t.Errorf("review counts = %v", s)
	}

	hist := c.mustCall(200, "GET", "/api/tryouts/history", nil).Data["items"].([]any)
	if len(hist) != 1 || hist[0].(map[string]any)["token"] != token || hist[0].(map[string]any)["total_score"] != float64(want) {
		t.Errorf("history = %v", hist)
	}
	if r := c.mustCall(409, "GET", sitting, nil); r.Data["redirect"] != "/tryout/result/"+token {
		t.Errorf("show after finishing = %s", r.Raw)
	}
}

// (c) Two hidden-tab strikes end the test.
func TestAntiCheat(t *testing.T) {
	app, base := setup(t)
	c := newClient(t, app, base)
	c.login("siswa1@l2-academy.test")

	token := c.mustCall(201, "POST", "/api/tryouts/ITP-SIM-01/start", nil).Data["token"].(string)
	events := "/api/tryout_toefl_itp/" + token + "/events"

	if r := c.mustCall(200, "POST", events, map[string]any{"type": "visibility_hidden"}); r.Data["strikes"] != 1.0 || r.Data["finished"] != false {
		t.Errorf("first strike = %s", r.Raw)
	}
	r := c.mustCall(200, "POST", events, map[string]any{"type": "visibility_hidden"})
	if r.Data["finished"] != true || r.Data["redirect"] != "/tryout/result/"+token {
		t.Fatalf("second strike = %s", r.Raw)
	}

	res := c.mustCall(200, "GET", "/api/results/"+token, nil).Data
	if res["session"].(map[string]any)["finish_reason"] != "anti_cheat" || res["score"].(map[string]any)["total"] != 310.0 {
		t.Errorf("result = %v", res)
	}
}

// (d) An admin builds a test through the API from the seed pack, publishes it, and the statistics match a hand count.
func TestAdminBuildsAndMeasuresATest(t *testing.T) {
	app, base := setup(t)
	admin := newClient(t, app, base)
	admin.login("admin@l2-academy.test")

	created := admin.mustCall(201, "POST", "/api/admin/tryouts", map[string]any{"code": "e2e-test", "title": "End to end", "is_active": false}).Data["tryout"].(map[string]any)
	tid := fmt.Sprint(int(created["id"].(float64)))
	root := "/api/admin/tryouts/" + tid

	// Not publishable yet.
	if r := admin.mustCall(422, "PUT", root, map[string]any{"code": "E2E-TEST", "title": "End to end", "is_active": true}); r.Data["is_active"] != "Part A needs 30 questions (has 0)." {
		t.Errorf("activating an empty test = %s", r.Raw)
	}

	sectionIDs := map[string]any{}
	for _, s := range admin.mustCall(200, "GET", root+"/sections", nil).Data["sections"].([]any) {
		sectionIDs[s.(map[string]any)["kind"].(string)] = s.(map[string]any)["id"]
	}
	at := func(kind, tail string) string { return fmt.Sprintf("%s/sections/%v/%s", root, sectionIDs[kind], tail) }

	// Copy the seeded stimuli and questions through the admin API.
	var stimuli []struct {
		ID                         uint
		Kind                       string
		Title, Passage, Transcript *string
		AudioDurationSeconds       *int
		SectionKind                string
	}
	app.DB.Raw(`SELECT st.id, st.kind, st.title, st.passage, st.transcript, st.audio_duration_seconds, s.kind AS section_kind
	            FROM stimuli st JOIN tryout_sections s ON s.id = st.section_id JOIN tryouts t ON t.id = s.tryout_id
	            WHERE t.code = 'ITP-SIM-01' ORDER BY s.position, st.position, st.id`).Scan(&stimuli)

	newStimulus := map[uint]any{}
	for _, st := range stimuli {
		body := map[string]any{"kind": st.Kind, "title": st.Title, "passage": st.Passage, "transcript": st.Transcript, "audio_duration_seconds": st.AudioDurationSeconds}
		newStimulus[st.ID] = admin.mustCall(201, "POST", at(st.SectionKind, "stimuli"), body).Data["stimulus"].(map[string]any)["id"]
	}

	var questions []struct {
		StimulusID                                            *uint
		SectionKind                                           string
		Part, QuestionType                                    *string
		Prompt, OptionA, OptionB, OptionC, OptionD, AnswerKey string
		Explanation                                           *string
	}
	app.DB.Raw(`SELECT q.stimulus_id, s.kind AS section_kind, q.part, q.question_type, q.prompt, q.option_a, q.option_b, q.option_c, q.option_d, q.answer_key, q.explanation
	            FROM questions q JOIN tryout_sections s ON s.id = q.section_id JOIN tryouts t ON t.id = s.tryout_id
	            WHERE t.code = 'ITP-SIM-01' ORDER BY s.position, q.position, q.id`).Scan(&questions)
	if len(questions) != 140 {
		t.Fatalf("source has %d questions", len(questions))
	}

	for _, q := range questions {
		body := map[string]any{
			"part": q.Part, "question_type": q.QuestionType, "prompt": q.Prompt, "answer_key": q.AnswerKey, "explanation": q.Explanation,
			"options": map[string]string{"A": q.OptionA, "B": q.OptionB, "C": q.OptionC, "D": q.OptionD},
		}
		if q.StimulusID != nil {
			body["stimulus_id"] = newStimulus[*q.StimulusID]
		}
		admin.mustCall(201, "POST", at(q.SectionKind, "questions"), body)
	}

	admin.mustCall(200, "PUT", root, map[string]any{"code": "E2E-TEST", "title": "End to end", "is_active": true})

	// Two students sit it: one gets the first question right, the other leaves it blank.
	first := questions[0]
	var firstID float64
	for _, q := range admin.mustCall(200, "GET", at("listening", "questions"), nil).Data["questions"].([]any) {
		firstID = q.(map[string]any)["id"].(float64)
		break
	}

	for i, email := range []string{"siswa1@l2-academy.test", "siswa2@l2-academy.test"} {
		student := newClient(t, app, base)
		student.login(email)

		token := student.mustCall(201, "POST", "/api/tryouts/E2E-TEST/start", nil).Data["token"].(string)
		if i == 0 {
			student.mustCall(200, "POST", "/api/tryout_toefl_itp/"+token+"/answer", map[string]any{"question_id": firstID, "answer": first.AnswerKey})
		}
		student.mustCall(200, "POST", "/api/tryout_toefl_itp/"+token+"/finish", nil)
	}

	stats := admin.mustCall(200, "GET", root+"/item-stats", nil).Data
	item := stats["items"].([]any)[0].(map[string]any)
	picks := item["picks"].(map[string]any)

	if stats["completed_sessions"] != 2.0 || len(stats["items"].([]any)) != 140 || item["answer_key"] != first.AnswerKey || item["p_value"] != 0.5 ||
		picks[first.AnswerKey] != 1.0 || picks["blank"] != 1.0 {
		t.Errorf("item-stats = completed %v, first %v", stats["completed_sessions"], item)
	}

	part := admin.mustCall(200, "GET", root+"/participants", nil).Data
	sum := part["summary"].(map[string]any)
	if sum["attempts"] != 2.0 || sum["completed"] != 2.0 || sum["average_total"] == nil || len(part["items"].([]any)) != 2 {
		t.Errorf("participants = %v", sum)
	}
}

// (e) The CSRF rules hold on a real server.
func TestCSRF(t *testing.T) {
	app, base := setup(t)
	c := newClient(t, app, base)
	login := map[string]any{"email": "siswa2@l2-academy.test", "password": "password123"}

	if r := c.send("POST", "/api/auth/login", login, nil, map[string]string{"Origin": ""}); r.Code != 403 || r.Data["message"] != "Cross-site request blocked." {
		t.Errorf("no Origin = %d %s", r.Code, r.Raw)
	}
	if r := c.send("POST", "/api/auth/login", login, nil, map[string]string{"Origin": "https://evil.example"}); r.Code != 403 {
		t.Errorf("foreign Origin = %d", r.Code)
	}
	if r := c.send("POST", "/api/auth/login", login, nil, map[string]string{"Content-Type": "text/plain"}); r.Code != 415 {
		t.Errorf("text/plain = %d %s, want 415", r.Code, r.Raw)
	}
	if r := c.send("POST", "/api/auth/login", login, nil, nil); r.Code != 200 {
		t.Errorf("a proper request = %d %s", r.Code, r.Raw)
	}
}
