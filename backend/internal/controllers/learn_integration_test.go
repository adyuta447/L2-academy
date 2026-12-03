//go:build integration

package controllers_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/testutil"
)

const student2 = "siswa2@l2-academy.test"

func asUser(app *testutil.App, email string) testutil.Opt {
	return testutil.WithCookies(app.Login(email)...)
}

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
	if got[101] != "current" || got[102] != "locked" || len(got) != 4 {
		t.Errorf("A1 lessons = %v, want 101 current and the rest locked", got)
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
	want := map[int]string{301: "done", 302: "done", 303: "done", 304: "current", 305: "locked", 308: "locked"}
	for id, s := range want {
		if got[id] != s {
			t.Errorf("lesson %d = %q, want %q", id, got[id], s)
		}
	}

	wantLevels := []struct {
		done, total int
		locked      bool
	}{{4, 4, false}, {4, 4, false}, {3, 8, false}, {0, 5, true}, {0, 4, true}}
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
	if strings.Contains(r.Body.String(), "correct") {
		t.Errorf("the lesson response leaks quiz answers: %s", r.Body)
	}

	d := r.Data()
	if d["title"] != "Main idea in short conversations" || d["level"] != "B1" || d["skill"] != "listening" ||
		d["position"] != 4.0 || d["total"] != 8.0 || d["next_id"] != 305.0 || d["done"] != false || d["audio"] != nil {
		t.Errorf("lesson = %v", d)
	}
	if n := len(d["sections"].([]any)); n != 3 {
		t.Errorf("sections = %d", n)
	}
	if n := len(d["quiz"].([]any)); n != 3 {
		t.Errorf("quiz = %d", n)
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
	if locked.Code != 403 || locked.Data()["message"] != "Finish the lessons before this one to unlock it." || locked.Data()["redirect"] != "/learn?level=C1" {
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

func quizBody(t *testing.T, app *testutil.App, as testutil.Opt, lesson string, pick func(i int) int) map[string]any {
	t.Helper()

	quiz := app.Do(http.MethodGet, "/api/learn/"+lesson, nil, as).Data()["quiz"].([]any)
	answers := map[string]int{}
	for i, q := range quiz {
		answers[strconv.Itoa(int(q.(map[string]any)["id"].(float64)))] = pick(i)
	}

	return map[string]any{"answers": answers}
}

func TestLearnQuizFlow(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	correct := []int{1, 2, 0}

	activityToday := func() (n int) {
		app.DB.Raw(`SELECT COALESCE(SUM(count), 0) FROM activity_days WHERE user_id = (SELECT id FROM users WHERE email = ?) AND day = CURRENT_DATE`, student).Scan(&n)
		return n
	}
	before := activityToday() // the seeded history already includes a point for today

	// 1 of 3 right: not enough to finish the lesson.
	r := app.Do(http.MethodPost, "/api/learn/304/quiz", quizBody(t, app, as, "304", func(int) int { return 0 }), as)
	d := r.Data()
	if r.Code != 200 || d["score"] != 1.0 || d["total"] != 3.0 {
		t.Fatalf("first attempt = %d %s", r.Code, r.Body)
	}
	for i, a := range d["answers"].([]any) {
		if int(a.(map[string]any)["correct"].(float64)) != correct[i] {
			t.Errorf("answer %d correct = %v, want %d", i, a, correct[i])
		}
	}
	if app.Do(http.MethodGet, "/api/learn/304", nil, as).Data()["done"] != false {
		t.Error("1/3 must not complete the lesson")
	}

	// 2 of 3 passes (score*3 >= total*2).
	r = app.Do(http.MethodPost, "/api/learn/304/quiz", quizBody(t, app, as, "304", func(i int) int { return []int{1, 2, 3}[i] }), as)
	if r.Data()["score"] != 2.0 {
		t.Fatalf("second attempt = %s", r.Body)
	}
	if app.Do(http.MethodGet, "/api/learn/304", nil, as).Data()["done"] != true {
		t.Error("2/3 must complete the lesson")
	}

	var p models.LessonProgress
	if err := app.DB.Where("lesson_id = 304").Take(&p).Error; err != nil {
		t.Fatal(err)
	}
	if p.QuizAttempts != 2 || p.BestScore != 2 || p.CompletedAt == nil {
		t.Errorf("progress = %+v, want 2 attempts, best 2, completed", p)
	}

	// A later worse attempt keeps the best score and the completion.
	app.Do(http.MethodPost, "/api/learn/304/quiz", quizBody(t, app, as, "304", func(int) int { return 3 }), as)
	app.DB.Where("lesson_id = 304").Take(&p)
	if p.BestScore != 2 || p.CompletedAt == nil || p.QuizAttempts != 3 {
		t.Errorf("after a worse attempt: %+v", p)
	}

	// 305 is now the current lesson.
	if got := statuses(t, app.Do(http.MethodGet, "/api/learn?level=B1", nil, as).Data()["lessons"]); got[304] != "done" || got[305] != "current" {
		t.Errorf("after completing 304: %v", got)
	}

	if got := activityToday() - before; got != 3 {
		t.Errorf("activity added today = %d, want 3 (one point per submitted quiz)", got)
	}
}

func TestLearnQuizValidation(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)
	full := quizBody(t, app, as, "304", func(int) int { return 0 })
	answers := full["answers"].(map[string]int)

	missing := map[string]int{}
	n := 0
	for k, v := range answers {
		if n++; n < len(answers) {
			missing[k] = v
		}
	}

	outOfRange := map[string]int{}
	for k := range answers {
		outOfRange[k] = 9
	}

	tests := []struct {
		name      string
		path      string
		body      any
		want      int
		wantField string
	}{
		{"missing answer", "/api/learn/304/quiz", map[string]any{"answers": missing}, 422, "Answer every question."},
		{"option out of range", "/api/learn/304/quiz", map[string]any{"answers": outOfRange}, 422, "The answers are invalid."},
		{"no body", "/api/learn/304/quiz", `{}`, 422, ""},
		{"locked lesson", "/api/learn/501/quiz", full, 403, ""},
		{"unknown lesson", "/api/learn/9999/quiz", full, 404, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := app.Do(http.MethodPost, tt.path, tt.body, as)

			if r.Code != tt.want {
				t.Fatalf("status = %d, want %d: %s", r.Code, tt.want, r.Body)
			}
			if tt.wantField != "" && r.Data()["answers"] != tt.wantField {
				t.Errorf("answers = %v, want %q", r.Data()["answers"], tt.wantField)
			}
		})
	}

	var attempts int64
	app.DB.Model(&models.LessonProgress{}).Where("lesson_id = 304 AND quiz_attempts > 0").Count(&attempts)
	if attempts != 0 {
		t.Error("a rejected quiz must not be recorded")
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
	if p["materials_done"] != 11.0 || p["materials_total"] != 25.0 || p["practices_done"] != 11.0 || p["practices_total"] != 25.0 || p["mock_tests_done"] != 1.0 {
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

	d := app.Do(http.MethodGet, "/api/dashboard", nil, asUser(app, student2)).Data()
	s := d["streak"].(map[string]any)
	if d["access"] != nil || d["last_activity"] != nil || s["current"] != 0.0 || s["longest"] != 0.0 || len(s["activity"].([]any)) != 140 {
		t.Errorf("empty student dashboard = %v", d)
	}
	if d["progress"].(map[string]any)["materials_done"] != 0.0 {
		t.Errorf("progress = %v", d["progress"])
	}

	adm := app.Do(http.MethodGet, "/api/dashboard", nil, asUser(app, admin)).Data()["admin"].(map[string]any)
	if adm["materials"] != 25.0 || adm["practice_sets"] != 25.0 || adm["mock_tests"] != 1.0 || adm["active_learners"] != 1.0 {
		t.Errorf("admin summary = %v (want 25 lessons, 25 practice sets, 1 mock test, 1 active learner)", adm)
	}
}
