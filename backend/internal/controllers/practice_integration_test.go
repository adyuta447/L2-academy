//go:build integration

package controllers_test

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/l2-academy/backend/internal/testutil"
)

const (
	keyA = "11111111-1111-4111-8111-111111111111"
	keyB = "22222222-2222-4222-8222-222222222222"
)

var wavAudio = []byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00\x40\x1f\x00\x00\x40\x1f\x00\x00\x01\x00\x08\x00data\x00\x00\x00\x00")

func mcq(prompt string, correct int) map[string]any {
	return map[string]any{"type": "mcq", "prompt": prompt, "options": []string{"alpha", "bravo"}, "correct_index": correct, "explanation": "EXPLAINWHY"}
}

// newSet creates a draft through the admin API and returns its id.
func newSet(t *testing.T, app *testutil.App, body map[string]any) int {
	t.Helper()

	r := app.Do(http.MethodPost, "/api/admin/practice-sets", body, as(app, admin))
	if r.Code != 201 {
		t.Fatalf("create set = %d %s", r.Code, r.Body)
	}

	return int(r.Data()["set"].(map[string]any)["id"].(float64))
}

func setQuestions(t *testing.T, app *testutil.App, id int, questions ...map[string]any) {
	t.Helper()

	r := app.Do(http.MethodPut, fmt.Sprintf("/api/admin/practice-sets/%d/questions", id), map[string]any{"questions": questions}, as(app, admin))
	if r.Code != 200 {
		t.Fatalf("set questions = %d %s", r.Code, r.Body)
	}
}

func publishSet(app *testutil.App, id int, body map[string]any) *testutil.Resp {
	body["active"] = true

	return app.Do(http.MethodPut, fmt.Sprintf("/api/admin/practice-sets/%d", id), body, as(app, admin))
}

// publishedStructure is a set with one multiple-choice and one fill-in question.
func publishedStructure(t *testing.T, app *testutil.App) (id int, questionIDs []int) {
	t.Helper()

	body := map[string]any{"skill": "structure", "title": "Verb forms"}
	id = newSet(t, app, body)
	setQuestions(t, app, id, mcq("PROMPTONE", 1),
		map[string]any{"type": "fill_blank", "prompt": "PROMPTTWO ___", "accepted": []string{"SECRETKEY"}, "explanation": "EXPLAINWHY"})
	if r := publishSet(app, id, body); r.Code != 200 {
		t.Fatalf("publish = %d %s", r.Code, r.Body)
	}

	r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d", id), nil, as(app, student2))
	if r.Code != 200 || strings.Contains(r.Body.String(), "SECRETKEY") || strings.Contains(r.Body.String(), "EXPLAINWHY") || strings.Contains(r.Body.String(), "correct") {
		t.Fatalf("show = %d %s, want questions without keys", r.Code, r.Body)
	}
	for _, q := range r.Data()["set"].(map[string]any)["questions"].([]any) {
		questionIDs = append(questionIDs, int(q.(map[string]any)["id"].(float64)))
	}

	return id, questionIDs
}

func practicesDone(app *testutil.App, email string) any {
	return app.Do(http.MethodGet, "/api/dashboard", nil, as(app, email)).Data()["progress"].(map[string]any)["practices_done"]
}

// Acceptance: an abandoned exercise counts for nothing; two final submissions of one attempt give one result.
func TestPracticeIsStoredOnlyOnFinalSubmissionAndOnce(t *testing.T) {
	app := testutil.NewApp(t)
	id, q := publishedStructure(t, app)
	url := fmt.Sprintf("/api/practice/%d/attempts", id)
	me := as(app, student2)

	rows := func() (n int64) {
		app.DB.Raw("SELECT count(*) FROM practice_attempts WHERE set_id = ?", id).Scan(&n)
		return n
	}
	if rows() != 0 || practicesDone(app, student2) != 0.0 {
		t.Fatalf("opening an exercise stored something: %d rows", rows())
	}

	body := map[string]any{"attempt_id": keyA, "answers": []map[string]any{{"question_id": q[0], "selected": 1}, {"question_id": q[1], "text": "wrong"}}}
	var wg sync.WaitGroup
	results := make([]*testutil.Resp, 5)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i] = app.Do(http.MethodPost, url, body, me)
		}()
	}
	wg.Wait()

	created, ids := 0, map[any]bool{}
	for _, r := range results {
		if r.Code != 200 && r.Code != 201 {
			t.Fatalf("submit = %d %s", r.Code, r.Body)
		}
		if r.Code == 201 {
			created++
		}
		ids[r.Data()["result"].(map[string]any)["id"]] = true
	}
	if created != 1 || len(ids) != 1 || rows() != 1 {
		t.Errorf("concurrent submissions: %d created, ids %v, %d rows; want one of each", created, ids, rows())
	}

	// A repeat with different answers still returns what was stored.
	r := app.Do(http.MethodPost, url, map[string]any{"attempt_id": keyA, "answers": []map[string]any{}}, me)
	if d := r.Data()["result"].(map[string]any); r.Code != 200 || d["score"] != 1.0 || d["total"] != 2.0 || !strings.Contains(r.Body.String(), "SECRETKEY") {
		t.Errorf("repeat = %d %s", r.Code, r.Body)
	}
	if practicesDone(app, student2) != 1.0 {
		t.Errorf("practices done = %v", practicesDone(app, student2))
	}

	// A new sitting is a new result, but the set still counts once.
	body["attempt_id"] = keyB
	if r := app.Do(http.MethodPost, url, body, me); r.Code != 201 || rows() != 2 || practicesDone(app, student2) != 1.0 {
		t.Errorf("new sitting = %d, rows %d, done %v", r.Code, rows(), practicesDone(app, student2))
	}

	attempt := int(r.Data()["result"].(map[string]any)["id"].(float64))
	own := fmt.Sprintf("/api/practice-attempts/%d", attempt)
	if r := app.Do(http.MethodGet, own, nil, me); r.Code != 200 {
		t.Errorf("own result = %d", r.Code)
	}
	app.Grant(student)
	if r := app.Do(http.MethodGet, own, nil, as(app, student)); r.Code != 404 {
		t.Errorf("another user's result = %d, want 404", r.Code)
	}
	if r := app.Do(http.MethodGet, own, nil, as(app, admin)); r.Code != 200 {
		t.Errorf("admin = %d", r.Code)
	}

	for name, bad := range map[string]map[string]any{
		"no id":   {"answers": []any{}},
		"bad id":  {"attempt_id": "one", "answers": []any{}},
		"foreign": {"attempt_id": "33333333-3333-4333-8333-333333333333", "answers": []map[string]any{{"question_id": 999999}}},
	} {
		if r := app.Do(http.MethodPost, url, bad, me); r.Code != 422 {
			t.Errorf("%s = %d %s, want 422", name, r.Code, r.Body)
		}
	}

	app.Revoke(student2)
	for _, path := range []string{fmt.Sprintf("/api/practice/%d", id), fmt.Sprintf("/api/practice/%d/export", id), own} {
		if r := app.Do(http.MethodGet, path, nil, me); r.Code != 403 {
			t.Errorf("without access: GET %s = %d, want 403", path, r.Code)
		}
	}
	if r := app.Do(http.MethodPost, url, body, me); r.Code != 403 {
		t.Errorf("without access: submit = %d, want 403", r.Code)
	}
}

func TestPublishedExerciseContentIsFrozen(t *testing.T) {
	app := testutil.NewApp(t)
	id, _ := publishedStructure(t, app)
	adm, url := as(app, admin), fmt.Sprintf("/api/admin/practice-sets/%d", id)

	if r := app.Do(http.MethodPut, url, map[string]any{"skill": "structure", "title": "Changed", "active": true}, adm); r.Code != 409 {
		t.Errorf("editing published content = %d, want 409", r.Code)
	}
	if r := app.Do(http.MethodPut, url+"/questions", map[string]any{"questions": []any{mcq("x", 0)}}, adm); r.Code != 409 {
		t.Errorf("replacing published questions = %d, want 409", r.Code)
	}
	if r := app.Do(http.MethodDelete, url, nil, adm); r.Code != 409 {
		t.Errorf("deleting a published set = %d, want 409", r.Code)
	}
	if r := app.Do(http.MethodPut, url, map[string]any{"skill": "structure", "title": "Verb forms", "active": false}, adm); r.Code != 200 {
		t.Errorf("taking it down = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d", id), nil, as(app, student2)); r.Code != 404 {
		t.Errorf("a withdrawn set = %d, want 404", r.Code)
	}

	r := app.Do(http.MethodPost, url+"/duplicate", nil, adm)
	if r.Code != 201 || len(r.Data()["questions"].([]any)) != 2 || r.Data()["set"].(map[string]any)["published_at"] != nil {
		t.Fatalf("duplicate = %d %s", r.Code, r.Body)
	}

	draft := newSet(t, app, map[string]any{"skill": "reading", "title": "Draft"})
	if r := publishSet(app, draft, map[string]any{"skill": "reading", "title": "Draft"}); r.Code != 422 {
		t.Errorf("publishing an empty set = %d, want 422", r.Code)
	}
	if r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d", draft), nil, as(app, student2)); r.Code != 404 {
		t.Errorf("a draft = %d, want 404", r.Code)
	}
	if r := app.Do(http.MethodDelete, "/api/admin/practice-sets/0", nil, adm); r.Code != 404 {
		t.Errorf("id 0 = %d, want 404", r.Code)
	}
	if r := app.Do(http.MethodPost, "/api/admin/practice-sets", map[string]any{"skill": "reading", "title": "x"}, as(app, student2)); r.Code != 403 {
		t.Errorf("a student writing the bank = %d, want 403", r.Code)
	}
}

func pdfBody(t *testing.T, app *testutil.App, id int) string {
	t.Helper()

	r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d/export", id), nil, as(app, student2))
	if r.Code != 200 || r.Header().Get("Content-Type") != "application/pdf" || !strings.HasPrefix(r.Body.String(), "%PDF-") {
		t.Fatalf("export %d = %d %s", id, r.Code, r.Header().Get("Content-Type"))
	}

	return r.Body.String()
}

func TestExportsAndListeningTranscript(t *testing.T) {
	app := testutil.NewApp(t)
	me, adm := as(app, student2), as(app, admin)

	structure, _ := publishedStructure(t, app)
	if body := pdfBody(t, app, structure); !strings.Contains(body, "PROMPTONE") || !strings.Contains(body, "PROMPTTWO") ||
		strings.Contains(body, "SECRETKEY") || strings.Contains(body, "EXPLAINWHY") {
		t.Error("the structure PDF must hold the questions and none of the keys")
	}

	writing := map[string]any{"skill": "written_expression", "title": "Essay", "passage": "WRITINGPROMPT"}
	essay := newSet(t, app, writing)
	if r := publishSet(app, essay, writing); r.Code != 200 {
		t.Fatalf("publish essay = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, "/api/practice?skill=written_expression", nil, me); r.Code != 200 || len(r.Data()["sets"].([]any)) != 1 {
		t.Errorf("topic list = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d", essay), nil, me); r.Data()["set"].(map[string]any)["passage"] != "WRITINGPROMPT" {
		t.Errorf("topic = %s", r.Body)
	}
	if !strings.Contains(pdfBody(t, app, essay), "WRITINGPROMPT") {
		t.Error("the prompt PDF lacks the prompt")
	}
	if r := app.Do(http.MethodPost, fmt.Sprintf("/api/practice/%d/attempts", essay), map[string]any{"attempt_id": keyB}, me); r.Code != 409 {
		t.Errorf("submitting an essay = %d, want 409 (no grading)", r.Code)
	}

	listening := map[string]any{"skill": "listening", "title": "Talk", "transcript": "TRANSCRIPTTEXT"}
	talk := newSet(t, app, listening)
	setQuestions(t, app, talk, mcq("LISTENQUESTION", 0))
	if r := publishSet(app, talk, listening); r.Code != 422 {
		t.Errorf("publishing without audio = %d", r.Code)
	}

	var form bytes.Buffer
	w := multipart.NewWriter(&form)
	part, _ := w.CreateFormFile("audio", "talk.wav")
	_, _ = part.Write(wavAudio)
	_ = w.Close()
	if r := app.Do(http.MethodPost, fmt.Sprintf("/api/admin/practice-sets/%d/audio", talk), form.String(), adm, testutil.WithHeader("Content-Type", w.FormDataContentType())); r.Code != 200 {
		t.Fatalf("upload audio = %d %s", r.Code, r.Body)
	}
	if r := publishSet(app, talk, listening); r.Code != 200 {
		t.Fatalf("publish listening = %d %s", r.Code, r.Body)
	}

	show := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d", talk), nil, me)
	if show.Code != 200 || strings.Contains(show.Body.String(), "TRANSCRIPTTEXT") {
		t.Errorf("show leaks the transcript: %d %s", show.Code, show.Body)
	}
	for range 3 {
		if r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d/audio", talk), nil, me); r.Code != 200 || r.Body.Len() != len(wavAudio) {
			t.Fatalf("audio = %d", r.Code)
		}
	}
	if r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice/%d/export", talk), nil, me); r.Code != 409 {
		t.Errorf("transcript before submitting = %d, want 409", r.Code)
	}
	r := app.Do(http.MethodPost, fmt.Sprintf("/api/practice/%d/attempts", talk), map[string]any{"attempt_id": keyA}, me)
	if r.Code != 201 || r.Data()["result"].(map[string]any)["transcript"] != "TRANSCRIPTTEXT" {
		t.Errorf("submit = %d %s", r.Code, r.Body)
	}
	if body := pdfBody(t, app, talk); !strings.Contains(body, "TRANSCRIPTTEXT") || strings.Contains(body, "LISTENQUESTION") {
		t.Error("the listening PDF must hold the transcript only")
	}
}

func TestConcurrentPretestSubmissionsStoreOne(t *testing.T) {
	app := testutil.NewApp(t)
	me := as(app, student2)
	setID := int(app.Do(http.MethodGet, "/api/pretest", nil, me).Data()["test"].(map[string]any)["id"].(float64))

	var wg sync.WaitGroup
	for _, key := range []string{keyA, keyB, keyA, keyB} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := app.Do(http.MethodPost, "/api/pretest/attempts", map[string]any{"attempt_id": key, "set_id": setID, "answers": []any{}}, me)
			if r.Code != 200 && r.Code != 201 && r.Code != 409 {
				t.Errorf("submit = %d %s", r.Code, r.Body)
			}
		}()
	}
	wg.Wait()

	var n int
	app.DB.Raw("SELECT count(*) FROM practice_attempts a JOIN users u ON u.id = a.user_id WHERE u.email = ?", student2).Scan(&n)
	if n != 1 {
		t.Errorf("%d placement results, want 1", n)
	}
}

func TestPretestSetsTheLevelAndKeepsItsKeys(t *testing.T) {
	app := testutil.NewApp(t)
	me := as(app, student2)

	r := app.Do(http.MethodGet, "/api/pretest", nil, me)
	if d := r.Data(); r.Code != 200 || d["taken"] != false || d["level"] != nil || strings.Contains(r.Body.String(), "correct") {
		t.Fatalf("before the pretest = %d %s", r.Code, r.Body)
	}
	test := r.Data()["test"].(map[string]any)
	setID := int(test["id"].(float64))
	if r := app.Do(http.MethodGet, "/api/dashboard", nil, me); r.Data()["level"] != nil {
		t.Errorf("dashboard level before = %v, want null", r.Data()["level"])
	}

	// All wrong is a result (A1), which is not the same as not having taken it.
	body := map[string]any{"attempt_id": keyA, "set_id": setID, "answers": []any{}}
	r = app.Do(http.MethodPost, "/api/pretest/attempts", body, me)
	if d := r.Data(); r.Code != 201 || d["level"] != "A1" || d["score"] != 0.0 || strings.Contains(r.Body.String(), "correct") {
		t.Errorf("submit = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, "/api/pretest", nil, me); r.Data()["taken"] != true || r.Data()["level"] != "A1" || r.Data()["test"] != nil {
		t.Errorf("after = %s", r.Body)
	}
	if r := app.Do(http.MethodPost, "/api/pretest/attempts", body, me); r.Code != 200 || r.Data()["level"] != "A1" {
		t.Errorf("the same attempt again = %d %s", r.Code, r.Body)
	}
	again := map[string]any{"attempt_id": keyB, "set_id": setID, "answers": []any{}}
	if r := app.Do(http.MethodPost, "/api/pretest/attempts", again, me); r.Code != 409 || r.Data()["message"] != "You have already taken the placement test." {
		t.Errorf("a retake = %d %s, want 409", r.Code, r.Body)
	}

	// The practice endpoints must not hand out the placement test or its keys.
	app.Grant(student2)
	for _, path := range []string{fmt.Sprintf("/api/practice/%d", setID), fmt.Sprintf("/api/practice/%d/export", setID)} {
		if r := app.Do(http.MethodGet, path, nil, me); r.Code != 404 {
			t.Errorf("GET %s = %d, want 404", path, r.Code)
		}
	}
	if r := app.Do(http.MethodPost, fmt.Sprintf("/api/practice/%d/attempts", setID), body, me); r.Code != 404 {
		t.Errorf("replaying the pretest as practice = %d %s, want 404", r.Code, r.Body)
	}
	var attempt int
	app.DB.Raw("SELECT id FROM practice_attempts WHERE key = ? AND set_id = ? ORDER BY id DESC LIMIT 1", keyA, setID).Scan(&attempt)
	if r := app.Do(http.MethodGet, fmt.Sprintf("/api/practice-attempts/%d", attempt), nil, me); r.Code != 404 {
		t.Errorf("reviewing the pretest = %d, want 404", r.Code)
	}
}
