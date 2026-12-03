//go:build integration

package controllers_test

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/testutil"
)

const student2 = "siswa2@l2-academy.test"

// asUser reuses the account's current sign-in: logging in again would end the session other requests hold.
func asUser(app *testutil.App, email string) testutil.Opt { return as(app, email) }

func statuses(t *testing.T, lessons any) map[int]string {
	t.Helper()

	out := map[int]string{}
	for _, l := range lessons.([]any) {
		m := l.(map[string]any)
		out[int(m["id"].(float64))] = m["status"].(string)
	}

	return out
}

func TestLearnIndexForANewStudent(t *testing.T) {
	app := testutil.NewApp(t)

	r := app.Do(http.MethodGet, "/api/learn", nil, asUser(app, student2))
	if r.Code != 200 {
		t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	d := r.Data()

	if d["placement"] != nil || d["level"] != "A1" {
		t.Errorf("placement=%v level=%v, want null and A1 (A-17)", d["placement"], d["level"])
	}
	got := statuses(t, d["lessons"])
	if got[101] != "current" || got[102] != "current" || got[103] != "current" || len(got) != 3 {
		t.Errorf("A1 materials = %v, want the first of each skill current (speaking is not a material skill)", got)
	}

	levels := d["levels"].([]any)
	for i, want := range []bool{false, true, true, true, true} {
		if l := levels[i].(map[string]any); l["locked"] != want {
			t.Errorf("level %v locked = %v, want %v", l["level"], l["locked"], want)
		}
	}
}

func TestLearnIndexForTheDemoLearner(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	d := app.Do(http.MethodGet, "/api/learn?level=B1", nil, as).Data()
	if d["level"] != "B1" {
		t.Errorf("level = %v", d["level"])
	}

	got := statuses(t, d["lessons"])
	want := map[int]string{301: "done", 302: "done", 303: "done", 304: "current", 305: "current", 307: "current", 308: "locked"}
	for id, s := range want {
		if got[id] != s {
			t.Errorf("lesson %d = %q, want %q", id, got[id], s)
		}
	}

	wantLevels := []struct {
		done, total int
		locked      bool
	}{{3, 3, false}, {3, 3, false}, {3, 7, false}, {0, 4, true}, {0, 3, true}}
	for i, w := range wantLevels {
		l := d["levels"].([]any)[i].(map[string]any)
		if int(l["done"].(float64)) != w.done || int(l["total"].(float64)) != w.total || l["locked"] != w.locked {
			t.Errorf("level %v = %v, want done=%d total=%d locked=%v", l["level"], l, w.done, w.total, w.locked)
		}
	}

	if fallback := app.Do(http.MethodGet, "/api/learn?level=Z9", nil, as).Data(); fallback["level"] != "B1" {
		t.Errorf("an invalid level should fall back to the working level (the placement, B1), got %v", fallback["level"])
	}
	if r := app.Do(http.MethodGet, "/api/learn", nil); r.Code != 401 {
		t.Errorf("anonymous = %d, want 401", r.Code)
	}
}

func TestLearnShow(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	r := app.Do(http.MethodGet, "/api/learn/304", nil, as)
	if r.Code != 200 {
		t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	if strings.Contains(r.Body.String(), "correct") || strings.Contains(r.Body.String(), "prompt") {
		t.Errorf("the lesson response leaks the quiz: %s", r.Body)
	}

	d := r.Data()
	if d["title"] != "Main idea in short conversations" || d["level"] != "B1" || d["skill"] != "listening" ||
		d["position"] != 4.0 || d["total"] != 3.0 || d["next_id"] != 308.0 || d["done"] != false || d["audio"] != nil {
		t.Errorf("lesson = %v", d)
	}
	if n := len(d["sections"].([]any)); n != 3 {
		t.Errorf("sections = %d", n)
	}
	if q := d["quiz"].(map[string]any); q["unlocked"] != false || q["total"] != 3.0 {
		t.Errorf("quiz = %v", q)
	}
	if v := d["video"].(map[string]any); v["url"] != "/api/learn/304/video" || v["completed"] != false {
		t.Errorf("video = %v", v)
	}

	if done := app.Do(http.MethodGet, "/api/learn/301", nil, as).Data(); done["done"] != true {
		t.Errorf("lesson 301 done = %v", done["done"])
	}
	if last := app.Do(http.MethodGet, "/api/learn/308", nil, as); last.Code != 403 {
		t.Errorf("a locked lesson = %d, want 403", last.Code)
	}
}

func TestLearnShowGuards(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	locked := app.Do(http.MethodGet, "/api/learn/501", nil, as)
	if locked.Code != 403 || locked.Data()["message"] != "Finish the material before this one to unlock it." || locked.Data()["redirect"] != "/learn?level=C1" {
		t.Errorf("locked = %d %s", locked.Code, locked.Body)
	}
	for _, id := range []string{"9999", "abc", "0", "-1"} {
		if r := app.Do(http.MethodGet, "/api/learn/"+id, nil, as); r.Code != 404 {
			t.Errorf("/api/learn/%s = %d, want 404", id, r.Code)
		}
	}
}

func TestLearnShowRecordsLastViewed(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student2)

	app.Do(http.MethodGet, "/api/learn/101", nil, as)

	d := app.Do(http.MethodGet, "/api/dashboard", nil, as).Data()
	last, _ := d["last_activity"].(map[string]any)
	if last == nil || last["id"] != 101.0 || last["kind"] != "material" || last["level"] != "A1" {
		t.Errorf("last_activity = %v", d["last_activity"])
	}
}

// watch reports the whole video of a material, moving the clock far enough for that to be believable.
func watch(t *testing.T, app *testutil.App, as testutil.Opt, lesson, seconds int) {
	t.Helper()

	url := fmt.Sprintf("/api/learn/%d/progress", lesson)
	app.Do(http.MethodGet, fmt.Sprintf("/api/learn/%d", lesson), nil, as)
	app.Clock.Advance(time.Duration(seconds) * time.Second)
	if r := app.Do(http.MethodPost, url, map[string]any{"from": 0, "to": seconds}, as); r.Code != 200 || r.Data()["completed"] != true {
		t.Fatalf("watch %d = %d %s", lesson, r.Code, r.Body)
	}
}

func questionIDs(t *testing.T, app *testutil.App, as testutil.Opt, lesson int) []int {
	t.Helper()

	r := app.Do(http.MethodGet, fmt.Sprintf("/api/learn/%d/quiz", lesson), nil, as)
	if r.Code != 200 {
		t.Fatalf("quiz %d = %d %s", lesson, r.Code, r.Body)
	}
	if strings.Contains(r.Body.String(), "explanation") {
		t.Fatalf("unanswered questions carry their discussion: %s", r.Body)
	}

	var ids []int
	for _, q := range r.Data()["questions"].([]any) {
		ids = append(ids, int(q.(map[string]any)["id"].(float64)))
	}

	return ids
}

// Acceptance: the next material stays closed while the video is unfinished, and while only two questions are
// answered; the third answer opens it even though one answer was wrong.
func TestNextMaterialUnlocksAfterVideoAndThreeAnswers(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student2)

	const first, next, seconds = 101, 201, 4
	denied := func(when string) {
		t.Helper()
		for _, path := range []string{"/api/learn/201", "/api/learn/201/video", "/api/learn/201/quiz"} {
			if r := app.Do(http.MethodGet, path, nil, as); r.Code != 403 {
				t.Errorf("%s: GET %s = %d, want 403", when, path, r.Code)
			}
		}
	}

	denied("before anything")
	app.Do(http.MethodGet, "/api/learn/101", nil, as)
	app.Clock.Advance(time.Minute)
	if r := app.Do(http.MethodPost, "/api/learn/101/progress", map[string]any{"from": 0, "to": 2}, as); r.Data()["completed"] != false {
		t.Fatalf("half a video = %s", r.Body)
	}
	if r := app.Do(http.MethodGet, "/api/learn/101/quiz", nil, as); r.Code != 403 || r.Data()["message"] != "Finish watching the video to unlock the quiz." {
		t.Errorf("quiz before the video = %d %s", r.Code, r.Body)
	}
	denied("video unfinished")

	watch(t, app, as, first, seconds)
	denied("video watched, nothing answered")

	ids := questionIDs(t, app, as, first)
	answer := func(q, selected int) map[string]any {
		t.Helper()
		r := app.Do(http.MethodPost, fmt.Sprintf("/api/learn/101/quiz/%d", q), map[string]any{"selected": selected}, as)
		if r.Code != 200 {
			t.Fatalf("answer = %d %s", r.Code, r.Body)
		}

		return r.Data()
	}

	if d := answer(ids[0], 1); d["correct"] != true || d["explanation"] == "" || d["answered"] != 1.0 {
		t.Errorf("right answer = %v", d)
	}
	if d := answer(ids[1], 0); d["correct"] != false || d["completed"] != false {
		t.Errorf("wrong answer = %v", d)
	}
	// Sending a question again changes nothing: the first answer stands and the count stays.
	if d := answer(ids[1], 2); d["correct"] != false || d["selected"] != 0.0 || d["answered"] != 2.0 {
		t.Errorf("repeat = %v", d)
	}
	denied("two questions answered")

	if d := answer(ids[2], 3); d["correct"] != false || d["completed"] != true {
		t.Errorf("third answer = %v", d)
	}
	for _, path := range []string{"/api/learn/201", "/api/learn/201/video"} {
		if r := app.Do(http.MethodGet, path, nil, as); r.Code != 200 {
			t.Errorf("after three answers: GET %s = %d %s", path, r.Code, r.Body)
		}
	}
}

func TestVideoProgressCannotOutrunTheClock(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student2)
	app.DB.Exec("UPDATE lessons SET video_seconds = 600 WHERE id = 101")

	app.Do(http.MethodGet, "/api/learn/101", nil, as)
	claim := func() map[string]any {
		return app.Do(http.MethodPost, "/api/learn/101/progress", map[string]any{"from": 0, "to": 600}, as).Data()
	}

	if d := claim(); d["completed"] != false || d["watched_seconds"] != 5.0 {
		t.Errorf("a ten-minute video claimed at once = %v", d)
	}
	app.Clock.Advance(5 * time.Minute) // at most double speed
	if d := claim(); d["completed"] != true {
		t.Errorf("after five minutes = %v", d)
	}
	for name, body := range map[string]map[string]any{"backwards": {"from": 9, "to": 3}, "past the end": {"from": 600, "to": 700}} {
		if r := app.Do(http.MethodPost, "/api/learn/101/progress", body, as); r.Code != 422 {
			t.Errorf("%s = %d, want 422", name, r.Code)
		}
	}
}

func uploadVideo(app *testutil.App, as testutil.Opt, id int, seconds string, content []byte) *testutil.Resp {
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	part, _ := w.CreateFormFile("video", "lesson.mp4")
	_, _ = part.Write(content)
	_ = w.Close()

	return app.Do(http.MethodPost, fmt.Sprintf("/api/admin/materials/%d/video?duration_seconds=%s", id, seconds),
		body.String(), as, testutil.WithHeader("Content-Type", w.FormDataContentType()))
}

// mp4Header is enough for content sniffing to recognise an MP4.
var mp4Header = []byte("\x00\x00\x00\x18ftypmp42\x00\x00\x00\x00mp42isom\x00\x00\x00\x08free")

func TestAdminPublishesAMaterialOnlyWhenComplete(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, admin)

	body := map[string]any{"skill": "listening", "level": "C1", "position": 30, "title": "Lectures"}
	r := app.Do(http.MethodPost, "/api/admin/materials", body, as)
	if r.Code != 201 {
		t.Fatalf("create = %d %s", r.Code, r.Body)
	}
	id := int(r.Data()["material"].(map[string]any)["id"].(float64))
	url := fmt.Sprintf("/api/admin/materials/%d", id)

	publish := func() *testutil.Resp {
		body["published"] = true
		return app.Do(http.MethodPut, url, body, as)
	}
	question := map[string]any{"prompt": "Q?", "options": []string{"a", "b"}, "correct_index": 1, "explanation": "Because."}
	quiz := func(n int) *testutil.Resp {
		qs := []any{}
		for range n {
			qs = append(qs, question)
		}

		return app.Do(http.MethodPut, url+"/quiz", map[string]any{"questions": qs}, as)
	}

	if r := publish(); r.Code != 422 {
		t.Errorf("publish without video = %d %s", r.Code, r.Body)
	}
	if r := uploadVideo(app, as, id, "60", []byte("not a video")); r.Code != 422 {
		t.Errorf("a text file as video = %d %s", r.Code, r.Body)
	}
	if r := uploadVideo(app, as, id, "60", mp4Header); r.Code != 200 {
		t.Fatalf("upload = %d %s", r.Code, r.Body)
	}
	if r := publish(); r.Code != 422 {
		t.Errorf("publish without a quiz = %d %s", r.Code, r.Body)
	}
	if r := quiz(2); r.Code != 422 {
		t.Errorf("two questions = %d %s", r.Code, r.Body)
	}
	if r := quiz(3); r.Code != 200 {
		t.Fatalf("three questions = %d %s", r.Code, r.Body)
	}
	if r := publish(); r.Code != 200 {
		t.Fatalf("publish = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, url+"/video", nil, as); r.Code != 200 || r.Header().Get("Content-Type") != "video/mp4" {
		t.Errorf("preview = %d %s", r.Code, r.Header().Get("Content-Type"))
	}
	if r := app.Do(http.MethodPost, "/api/admin/materials", map[string]any{"skill": "speaking", "level": "C1", "position": 1, "title": "x"}, as); r.Code != 422 {
		t.Errorf("speaking material = %d", r.Code)
	}
	if r := app.Do(http.MethodPost, "/api/admin/materials", map[string]any{"skill": "listening", "level": "C1", "position": 30, "title": "x"}, as); r.Code != 422 {
		t.Errorf("a taken position = %d", r.Code)
	}
	if r := app.Do(http.MethodPost, "/api/admin/materials", body, asUser(app, student2)); r.Code != 403 {
		t.Errorf("a student creating material = %d", r.Code)
	}
}

func TestDashboardForTheDemoLearner(t *testing.T) {
	app := testutil.NewApp(t)

	r := app.Do(http.MethodGet, "/api/dashboard", nil, asUser(app, student))
	if r.Code != 200 {
		t.Fatalf("status %d: %s", r.Code, r.Body)
	}
	d := r.Data()

	if d["level"] != "B1" || d["admin"] != nil {
		t.Errorf("level=%v admin=%v, want the demo attempt's B1 and no admin summary", d["level"], d["admin"])
	}

	p := d["progress"].(map[string]any)
	if p["materials_done"] != 9.0 || p["materials_total"] != 20.0 || p["mock_tests_done"] != 1.0 {
		t.Errorf("progress = %v", p)
	}

	s := d["streak"].(map[string]any)
	activity := s["activity"].([]any)
	if s["current"] != 3.0 || s["longest"] != 3.0 || len(activity) != 140 {
		t.Errorf("streak current=%v longest=%v days=%d", s["current"], s["longest"], len(activity))
	}
	if activity[139] != 1.0 || activity[138] != 2.0 || activity[137] != 5.0 || activity[136] != 0.0 {
		t.Errorf("the last days of activity = %v", activity[136:])
	}

	a := d["access"].(map[string]any)
	if a["kind"] != "subscription" || a["plan"] != "Pro D" || a["ends_at"] == nil {
		t.Errorf("access = %v", a)
	}
	if _, has := a["class_name"]; has {
		t.Errorf("a subscription must not carry class_name: %v", a)
	}

	last := d["last_activity"].(map[string]any)
	if last["id"] != 304.0 || last["title"] != "Main idea in short conversations" || last["skill"] != "listening" || last["level"] != "B1" {
		t.Errorf("last_activity = %v", last)
	}

	posts := d["featured_posts"].([]any)
	if len(posts) != 2 || posts[0].(map[string]any)["slug"] != "listening-habits" {
		t.Errorf("featured_posts = %v", posts)
	}
}

func TestDashboardForAnEmptyStudentAndForAdmin(t *testing.T) {
	app := testutil.NewApp(t)
	app.Revoke(student2)

	d := app.Do(http.MethodGet, "/api/dashboard", nil, asUser(app, student2)).Data()
	s := d["streak"].(map[string]any)
	if d["access"] != nil || d["last_activity"] != nil || s["current"] != 0.0 || s["longest"] != 0.0 || len(s["activity"].([]any)) != 140 {
		t.Errorf("empty student dashboard = %v", d)
	}
	if d["progress"].(map[string]any)["materials_done"] != 0.0 {
		t.Errorf("progress = %v", d["progress"])
	}

	adm := app.Do(http.MethodGet, "/api/dashboard", nil, asUser(app, admin)).Data()["admin"].(map[string]any)
	if adm["materials"] != 20.0 || adm["mock_tests"] != 1.0 || adm["active_learners"] != 1.0 {
		t.Errorf("admin summary = %v (want 20 published materials, 1 mock test, 1 active learner)", adm)
	}
}
