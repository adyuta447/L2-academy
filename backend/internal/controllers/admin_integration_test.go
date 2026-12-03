//go:build integration

package controllers_test

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/testutil"
)

func adminOpt(app *testutil.App) testutil.Opt { return asUser(app, admin) }

func seededTryoutID(t *testing.T, app *testutil.App) uint {
	t.Helper()

	var id uint
	if err := app.DB.Raw(`SELECT id FROM tryouts WHERE code = 'ITP-SIM-01'`).Scan(&id).Error; err != nil || id == 0 {
		t.Fatalf("seeded tryout: %v", err)
	}

	return id
}

func sectionOf(t *testing.T, app *testutil.App, tryoutID uint, kind string) uint {
	t.Helper()

	var id uint
	app.DB.Raw(`SELECT id FROM tryout_sections WHERE tryout_id = ? AND kind = ?`, tryoutID, kind).Scan(&id)
	if id == 0 {
		t.Fatalf("no %s section in tryout %d", kind, tryoutID)
	}

	return id
}

func createDraft(t *testing.T, app *testutil.App, code string) uint {
	t.Helper()

	r := app.Do(http.MethodPost, "/api/admin/tryouts", map[string]any{"code": code, "title": "Draft", "is_active": false}, adminOpt(app))
	if r.Code != 201 {
		t.Fatalf("create draft = %d %s", r.Code, r.Body)
	}

	return uint(r.Data()["tryout"].(map[string]any)["id"].(float64))
}

func TestAdminRoutesRequireTheAdminRole(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student2)

	n := 0
	for _, route := range app.Router.Routes() {
		if !strings.HasPrefix(route.Path, "/api/admin/") {
			continue
		}
		n++

		path := route.Path
		for _, p := range []string{":tryout", ":section", ":stimulus", ":question"} {
			path = strings.ReplaceAll(path, p, "1")
		}
		path = strings.ReplaceAll(path, ":kind", "listening")

		var body any
		if route.Method != http.MethodGet {
			body = `{}`
		}

		if r := app.Do(route.Method, path, body); r.Code != 401 {
			t.Errorf("anonymous %s %s = %d, want 401", route.Method, route.Path, r.Code)
		}
		if r := app.Do(route.Method, path, body, as); r.Code != 403 {
			t.Errorf("student %s %s = %d, want 403", route.Method, route.Path, r.Code)
		}
	}

	if n < 20 {
		t.Errorf("found only %d admin routes, the route table walk is broken", n)
	}
}

func TestAdminDefaults(t *testing.T) {
	app := testutil.NewApp(t)

	r := app.Do(http.MethodGet, "/api/admin/defaults", nil, adminOpt(app))
	secs := r.Data()["default_sections"].([]any)
	first := secs[0].(map[string]any)

	if r.Code != 200 || len(secs) != 3 || first["kind"] != "listening" || first["duration_minutes"] != 35.0 || first["question_count"] != 50.0 {
		t.Errorf("defaults = %d %s", r.Code, r.Body)
	}
	if parts := first["parts"].([]any); len(parts) != 3 || parts[0].(map[string]any)["label"] != "Part A: Short conversations" {
		t.Errorf("listening parts = %v", parts)
	}
}

func TestAdminTryoutLifecycle(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)

	// A lowercase code is normalized (A-50); the three sections come from the blueprint.
	r := app.Do(http.MethodPost, "/api/admin/tryouts", map[string]any{"code": " itp-test-02 ", "title": " Draft ", "description": "", "is_active": false}, as)
	if r.Code != 201 || r.Data()["message"] != "Test created." || r.Data()["redirect"] != "/admin/tryouts" {
		t.Fatalf("create = %d %s", r.Code, r.Body)
	}
	tr := r.Data()["tryout"].(map[string]any)
	id := int(tr["id"].(float64))
	if tr["code"] != "ITP-TEST-02" || tr["title"] != "Draft" || tr["description"] != nil || tr["is_active"] != false {
		t.Errorf("tryout = %v", tr)
	}

	var secs []models.TryoutSection
	app.DB.Where("tryout_id = ?", id).Order("position").Find(&secs)
	if len(secs) != 3 || secs[0].Kind != "listening" || secs[0].DurationSeconds != 2100 || secs[2].DurationSeconds != 3300 {
		t.Errorf("sections = %+v", secs)
	}

	// Validation.
	tests := []struct {
		name string
		body map[string]any
		want map[string]string
	}{
		{"duplicate code", map[string]any{"code": "itp-sim-01", "title": "x"}, map[string]string{"code": "The code has already been taken."}},
		{"bad code", map[string]any{"code": "ab", "title": "x"}, map[string]string{"code": "The code may only contain letters, numbers and dashes, 4 to 16 characters."}},
		{"missing title", map[string]any{"code": "ABCD"}, map[string]string{"title": "The title field is required."}},
		{"blank title", map[string]any{"code": "ABCD", "title": "  "}, map[string]string{"title": "The title field is required."}},
		{"window reversed", map[string]any{"code": "ABCD", "title": "x", "start_at": "2026-12-10T08:00", "end_at": "2026-12-09T08:00"}, map[string]string{"end_at": "The end at must be after the start at."}},
		{"bad date", map[string]any{"code": "ABCD", "title": "x", "start_at": "tomorrow"}, map[string]string{"start_at": "The start at is not a valid date."}},
		{"a new test cannot be active", map[string]any{"code": "ABCD", "title": "x", "is_active": true}, map[string]string{"is_active": "Part A needs 30 questions (has 0)."}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := app.Do(http.MethodPost, "/api/admin/tryouts", tt.body, as)
			if r.Code != 422 {
				t.Fatalf("status = %d: %s", r.Code, r.Body)
			}
			for k, v := range tt.want {
				if r.Data()[k] != v {
					t.Errorf("%s = %v, want %q", k, r.Data()[k], v)
				}
			}
		})
	}

	// Update: an incomplete package cannot go live (A-12); keeping its own code is not a conflict.
	path := fmt.Sprintf("/api/admin/tryouts/%d", id)
	r = app.Do(http.MethodPut, path, map[string]any{"code": "ITP-TEST-02", "title": "Draft", "is_active": true}, as)
	if r.Code != 422 || r.Data()["is_active"] != "Part A needs 30 questions (has 0)." {
		t.Errorf("activate incomplete = %d %s", r.Code, r.Body)
	}
	r = app.Do(http.MethodPut, path, map[string]any{"code": "ITP-TEST-02", "title": "Renamed", "description": "d", "start_at": "2026-12-10T08:00", "end_at": "2026-12-20T08:00:00Z"}, as)
	if r.Code != 200 || r.Data()["message"] != "Test updated." {
		t.Fatalf("update = %d %s", r.Code, r.Body)
	}
	if show := app.Do(http.MethodGet, path, nil, as).Data()["tryout"].(map[string]any); show["title"] != "Renamed" || show["start_at"] != "2026-12-10T08:00:00Z" || show["end_at"] != "2026-12-20T08:00:00Z" {
		t.Errorf("show = %v", show)
	}

	// The seeded package is complete, so it can be saved as active, and the list reports what it holds.
	seeded := seededTryoutID(t, app)
	r = app.Do(http.MethodPut, fmt.Sprintf("/api/admin/tryouts/%d", seeded), map[string]any{"code": "ITP-SIM-01", "title": "L2", "is_active": true}, as)
	if r.Code != 200 {
		t.Errorf("save the complete seeded test as active = %d %s", r.Code, r.Body)
	}

	list := app.Do(http.MethodGet, "/api/admin/tryouts?per_page=1", nil, as).Data()
	items, meta := list["items"].([]any), list["meta"].(map[string]any)
	if len(items) != 1 || meta["total"] != 2.0 || meta["per_page"] != 1.0 || meta["page"] != 1.0 {
		t.Errorf("list = %v", list)
	}
	both := app.Do(http.MethodGet, "/api/admin/tryouts", nil, as).Data()["items"].([]any)
	var sim map[string]any
	for _, it := range both {
		if m := it.(map[string]any); m["code"] == "ITP-SIM-01" {
			sim = m
		}
	}
	if sim["questions_count"] != 140.0 || sim["target_questions_count"] != 140.0 || sim["duration_minutes"] != 115.0 || sim["sections_count"] != 3.0 || sim["sessions_count"] != 1.0 {
		t.Errorf("seeded item = %v", sim)
	}
	for _, q := range []string{"page=0", "page=x", "per_page=0", "per_page=101"} {
		if r := app.Do(http.MethodGet, "/api/admin/tryouts?"+q, nil, as); r.Code != 422 {
			t.Errorf("?%s = %d, want 422", q, r.Code)
		}
	}

	if r := app.Do(http.MethodDelete, path, nil, as); r.Code != 200 || r.Data() != nil {
		t.Errorf("delete = %d %s", r.Code, r.Body)
	}
	for _, p := range []string{path, "/api/admin/tryouts/99999", "/api/admin/tryouts/abc"} {
		if r := app.Do(http.MethodGet, p, nil, as); r.Code != 404 {
			t.Errorf("GET %s after delete = %d, want 404", p, r.Code)
		}
	}
}

func TestAdminTimesAreReadInAppTimezone(t *testing.T) {
	app := testutil.NewApp(t)
	jakarta, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		t.Fatal(err)
	}
	app.Controller.Services.Admin.Location = jakarta

	r := app.Do(http.MethodPost, "/api/admin/tryouts", map[string]any{"code": "TZ-TEST", "title": "x", "start_at": "2026-12-10T08:00", "end_at": "2026-12-10T10:00:00+07:00"}, adminOpt(app))
	tr := r.Data()["tryout"].(map[string]any)

	if tr["start_at"] != "2026-12-10T01:00:00Z" || tr["end_at"] != "2026-12-10T03:00:00Z" {
		t.Errorf("08:00 Jakarta is 01:00Z and an explicit offset is honored, got %v / %v", tr["start_at"], tr["end_at"])
	}
}

func TestAdminSections(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)
	tid := seededTryoutID(t, app)
	base := fmt.Sprintf("/api/admin/tryouts/%d/sections", tid)

	r := app.Do(http.MethodGet, base, nil, as)
	head, secs := r.Data()["tryout"].(map[string]any), r.Data()["sections"].([]any)
	if head["code"] != "ITP-SIM-01" || head["has_sessions"] != true || len(secs) != 3 {
		t.Fatalf("index = %s", r.Body)
	}

	listening := secs[0].(map[string]any)
	if listening["actual_questions_count"] != 50.0 || listening["question_count"] != 50.0 || listening["duration_minutes"] != 35.0 {
		t.Errorf("listening = %v", listening)
	}
	want := []float64{30, 8, 12}
	for i, p := range listening["parts"].([]any) {
		part := p.(map[string]any)
		if part["actual"] != want[i] || part["question_count"] != want[i] {
			t.Errorf("part %v = %v, want %v/%v", part["key"], part, want[i], want[i])
		}
	}
	reading := secs[2].(map[string]any)["parts"].([]any)
	if reading[1].(map[string]any)["key"] != "detail" || reading[1].(map[string]any)["actual"] != 15.0 {
		t.Errorf("reading parts = %v", reading)
	}

	lid := sectionOf(t, app, tid, "listening")
	one := fmt.Sprintf("%s/%d", base, lid)

	if r := app.Do(http.MethodPut, one, map[string]any{"title": "Listening", "duration_minutes": 41.5}, as); r.Code != 200 || r.Data()["message"] != "Section updated." {
		t.Fatalf("update = %d %s", r.Code, r.Body)
	}
	var sec models.TryoutSection
	app.DB.First(&sec, lid)
	if sec.DurationSeconds != 2490 || sec.Title != "Listening" || sec.Kind != "listening" || sec.Position != 1 {
		t.Errorf("section = %+v, want 2490 s, new title, kind and position unchanged", sec)
	}

	for name, body := range map[string]any{"too short": map[string]any{"duration_minutes": 0.5}, "too long": map[string]any{"duration_minutes": 181}, "missing": map[string]any{}, "blank title": map[string]any{"title": " ", "duration_minutes": 5}} {
		if r := app.Do(http.MethodPut, one, body, as); r.Code != 422 {
			t.Errorf("%s = %d, want 422", name, r.Code)
		}
	}

	// A section reached through the wrong tryout does not exist.
	other := createDraft(t, app, "OTHER-01")
	if r := app.Do(http.MethodPut, fmt.Sprintf("/api/admin/tryouts/%d/sections/%d", other, lid), map[string]any{"duration_minutes": 10}, as); r.Code != 404 {
		t.Errorf("a section under another tryout = %d, want 404", r.Code)
	}
}

func wavBytes() []byte {
	return append([]byte("RIFF\x24\x00\x00\x00WAVEfmt \x10\x00\x00\x00"), make([]byte, 40)...)
}

func uploadAudio(app *testutil.App, path string, fields map[string]string, filename string, content []byte, as testutil.Opt) *testutil.Resp {
	app.T.Helper()

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	for k, v := range fields {
		w.WriteField(k, v)
	}
	if content != nil {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="audio"; filename="`+filename+`"`)
		h.Set("Content-Type", "audio/mpeg") // whatever the client claims must not matter
		part, _ := w.CreatePart(h)
		part.Write(content)
	}
	w.Close()

	return app.Do(http.MethodPost, path, b.String(), as, testutil.WithHeader("Content-Type", w.FormDataContentType()))
}

func TestAdminStimuliRules(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)
	tid := createDraft(t, app, "STIM-01")
	listening, structure, reading := sectionOf(t, app, tid, "listening"), sectionOf(t, app, tid, "structure"), sectionOf(t, app, tid, "reading")
	url := func(section uint) string {
		return fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli", tid, section)
	}

	tests := []struct {
		name    string
		section uint
		body    map[string]any
		want    string // the failing field's message, "" for success
		field   string
	}{
		{"structure takes none", structure, map[string]any{"kind": "audio"}, "Structure questions do not use stimuli.", "kind"},
		{"listening needs audio", listening, map[string]any{"kind": "passage", "passage": "x"}, "Listening stimuli must be audio.", "kind"},
		{"reading needs a passage kind", reading, map[string]any{"kind": "audio"}, "Reading stimuli must be passages.", "kind"},
		{"reading needs the passage text", reading, map[string]any{"kind": "passage", "passage": "  "}, "The passage field is required.", "passage"},
		{"unknown kind", listening, map[string]any{"kind": "video"}, "The selected kind is invalid.", "kind"},
		{"duration too long", listening, map[string]any{"kind": "audio", "audio_duration_seconds": 1801}, "The audio duration seconds must be less than or equal to 1800 characters.", "audio_duration_seconds"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := app.Do(http.MethodPost, url(tt.section), tt.body, as)
			if r.Code != 422 || r.Data()[tt.field] == nil {
				t.Errorf("= %d %s, want 422 on %s", r.Code, r.Body, tt.field)
			}
		})
	}

	// Create, auto-position, update and delete.
	a := app.Do(http.MethodPost, url(listening), map[string]any{"kind": "audio", "title": "Talk", "transcript": "T", "audio_duration_seconds": 30}, as)
	b := app.Do(http.MethodPost, url(listening), map[string]any{"kind": "audio"}, as)
	if a.Code != 201 || b.Code != 201 {
		t.Fatalf("create = %d / %d: %s", a.Code, b.Code, a.Body)
	}
	sa, sb := a.Data()["stimulus"].(map[string]any), b.Data()["stimulus"].(map[string]any)
	if sa["position"] != 1.0 || sb["position"] != 2.0 || sa["audio_url"] != nil || sa["questions_count"] != 0.0 {
		t.Errorf("stimuli = %v / %v", sa, sb)
	}

	one := fmt.Sprintf("%s/%v", url(listening), sa["id"])
	r := app.Do(http.MethodPut, one, map[string]any{"kind": "audio", "title": "Talk 2", "transcript": "", "position": 5}, as)
	got := r.Data()["stimulus"].(map[string]any)
	if r.Code != 200 || got["title"] != "Talk 2" || got["transcript"] != nil || got["position"] != 5.0 || got["audio_duration_seconds"] != 30.0 {
		t.Errorf("update = %d %s (an omitted duration must be kept)", r.Code, r.Body)
	}

	idx := app.Do(http.MethodGet, url(listening), nil, as).Data()
	if len(idx["stimuli"].([]any)) != 2 || idx["section"].(map[string]any)["kind"] != "listening" {
		t.Errorf("index = %v", idx)
	}

	if r := app.Do(http.MethodDelete, one, nil, as); r.Code != 200 || r.Data() != nil {
		t.Errorf("delete = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodGet, url(structure), nil, as); r.Code != 200 || len(r.Data()["stimuli"].([]any)) != 0 {
		t.Errorf("structure index = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodPut, fmt.Sprintf("%s/%v", url(reading), sb["id"]), map[string]any{"kind": "audio"}, as); r.Code != 404 {
		t.Errorf("a stimulus reached through another section = %d, want 404", r.Code)
	}
}

func TestAdminAudioUploadAndStreaming(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)
	tid := createDraft(t, app, "AUDIO-01")
	lid := sectionOf(t, app, tid, "listening")
	base := fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli", tid, lid)

	st := app.Do(http.MethodPost, base, map[string]any{"kind": "audio", "title": "A"}, as).Data()["stimulus"].(map[string]any)
	audio := fmt.Sprintf("%s/%v/audio", base, st["id"])

	if r := app.Do(http.MethodGet, audio, nil, as); r.Code != 404 {
		t.Errorf("audio before any upload = %d, want 404", r.Code)
	}

	r := uploadAudio(app, audio, map[string]string{"duration_seconds": "3"}, "ignored.txt", wavBytes(), as)
	if r.Code != 200 {
		t.Fatalf("upload = %d %s", r.Code, r.Body)
	}
	got := r.Data()["stimulus"].(map[string]any)
	if got["audio_url"] != audio || got["audio_duration_seconds"] != 3.0 {
		t.Errorf("stimulus after upload = %v", got)
	}

	var key string
	app.DB.Raw(`SELECT audio_path FROM stimuli WHERE id = ?`, st["id"]).Scan(&key)
	if !strings.HasPrefix(key, fmt.Sprintf("audio/%v-", st["id"])) || !strings.HasSuffix(key, ".wav") {
		t.Errorf("stored key = %q", key)
	}

	served := app.Do(http.MethodGet, audio, nil, as, testutil.WithHeader("Range", "bytes=0-3"))
	if served.Code != 206 || served.Body.String() != "RIFF" || served.Header().Get("Content-Type") != "audio/wav" || served.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("range request = %d %q %s %s", served.Code, served.Body, served.Header().Get("Content-Type"), served.Header().Get("Cache-Control"))
	}

	// Replacing the file removes the old one, and the new duration is unknown unless given.
	r = uploadAudio(app, audio, nil, "b.mp3", []byte("ID3\x03\x00\x00\x00\x00\x00\x00"), as)
	if r.Code != 200 || r.Data()["stimulus"].(map[string]any)["audio_duration_seconds"] != nil {
		t.Errorf("replace = %d %s", r.Code, r.Body)
	}
	if _, err := app.Controller.Storage.Open(key); err == nil {
		t.Error("the replaced audio file was not deleted")
	}

	const badType = "The audio must be an MP3, WAV or OGG file."
	for name, c := range map[string]struct {
		file   []byte
		fields map[string]string
		field  string
		want   string
	}{
		"text file":          {[]byte("just text, not audio"), nil, "audio", badType},
		"png image":          {[]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), nil, "audio", badType},
		"empty":              {[]byte{}, nil, "audio", badType},
		"too large":          {append(wavBytes(), make([]byte, 20<<20)...), nil, "audio", "The audio may not be greater than 20 MB."},
		"missing file":       {nil, nil, "audio", "The audio field is required."},
		"bad duration":       {wavBytes(), map[string]string{"duration_seconds": "0"}, "duration_seconds", "The duration seconds must be between 1 and 1800."},
		"non-numeric length": {wavBytes(), map[string]string{"duration_seconds": "soon"}, "duration_seconds", "The duration seconds must be between 1 and 1800."},
	} {
		r := uploadAudio(app, audio, c.fields, "x.mp3", c.file, as)
		if r.Code != 422 || r.Data()[c.field] != c.want {
			t.Errorf("%s = %d %s, want 422 %q", name, r.Code, r.Body, c.want)
		}
	}

	// A passage stimulus takes no audio.
	rid := sectionOf(t, app, tid, "reading")
	p := app.Do(http.MethodPost, fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli", tid, rid), map[string]any{"kind": "passage", "passage": "Text"}, as).Data()["stimulus"].(map[string]any)
	if r := uploadAudio(app, fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli/%v/audio", tid, rid, p["id"]), nil, "a.wav", wavBytes(), as); r.Code != 422 {
		t.Errorf("audio on a passage = %d, want 422", r.Code)
	}
}

// The seeded stimuli all share one placeholder file. Replacing or deleting one stimulus must never delete
// a file the others still play (A-48).
func TestSharedPlaceholderAudioSurvivesUntilItsLastUser(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)
	const key = "audio/placeholder.wav"
	if err := app.Controller.Storage.Put(key, bytes.NewReader(wavBytes())); err != nil {
		t.Fatal(err)
	}
	app.DB.Exec(`UPDATE stimuli SET audio_path = ? WHERE kind = 'audio'`, key)
	app.DB.Exec(`DELETE FROM tryout_toefl_itp_sessions`) // content with attempts is fixed

	exists := func() bool { _, err := app.Controller.Storage.Open(key); return err == nil }
	tid := seededTryoutID(t, app)
	lid := sectionOf(t, app, tid, "listening")

	var ids []uint
	app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? ORDER BY position`, lid).Scan(&ids)
	audio := func(id uint) string {
		return fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli/%d/audio", tid, lid, id)
	}

	if r := uploadAudio(app, audio(ids[0]), nil, "a.wav", wavBytes(), as); r.Code != 200 {
		t.Fatalf("replace = %d %s", r.Code, r.Body)
	}
	if !exists() {
		t.Fatal("replacing one stimulus deleted the placeholder the other 34 still use")
	}

	// Deleting the tryout (once its demo attempt is gone) releases every file, but only the last user removes the shared one.
	app.DB.Exec(`UPDATE stimuli SET audio_path = NULL WHERE audio_path = ? AND id <> ?`, key, ids[1])
	if r := uploadAudio(app, audio(ids[1]), nil, "b.wav", wavBytes(), as); r.Code != 200 {
		t.Fatalf("replace last = %d", r.Code)
	}
	if exists() {
		t.Error("the placeholder should be removed once no stimulus references it")
	}

	app.DB.Exec(`UPDATE stimuli SET audio_path = ? WHERE id IN (?, ?)`, "audio/shared-a.wav", ids[2], ids[3])
	app.Controller.Storage.Put("audio/shared-a.wav", bytes.NewReader(wavBytes()))
	app.DB.Exec(`DELETE FROM tryout_toefl_itp_sessions`)
	if r := app.Do(http.MethodDelete, fmt.Sprintf("/api/admin/tryouts/%d", tid), nil, as); r.Code != 200 {
		t.Fatalf("delete tryout = %d %s", r.Code, r.Body)
	}
	if _, err := app.Controller.Storage.Open("audio/shared-a.wav"); err == nil {
		t.Error("deleting the tryout should remove the audio files nothing uses any more")
	}
	if n := countRows(app, "questions") + countRows(app, "stimuli") + countRows(app, "tryout_sections"); n != 0 {
		t.Errorf("%d rows left after deleting the only tryout", n)
	}
}

func countRows(app *testutil.App, table string) (n int64) {
	app.DB.Table(table).Count(&n)
	return n
}

func TestAdminQuestionRules(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)
	tid := createDraft(t, app, "QUEST-01")
	sec := func(kind string) uint { return sectionOf(t, app, tid, kind) }
	url := func(kind string) string {
		return fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/questions", tid, sec(kind))
	}

	stim := func(kind, sectionKind string, extra map[string]any) uint {
		body := map[string]any{"kind": kind}
		for k, v := range extra {
			body[k] = v
		}
		r := app.Do(http.MethodPost, fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli", tid, sec(sectionKind)), body, as)
		return uint(r.Data()["stimulus"].(map[string]any)["id"].(float64))
	}
	audio, passage := stim("audio", "listening", nil), stim("passage", "reading", map[string]any{"passage": "P"})
	opts := map[string]any{"A": "a", "B": "b", "C": "c", "D": "d"}
	with := func(base map[string]any, k string, v any) map[string]any {
		out := map[string]any{"prompt": "Q?", "options": opts, "answer_key": "A"}
		for bk, bv := range base {
			out[bk] = bv
		}
		out[k] = v
		return out
	}

	tests := []struct {
		name  string
		kind  string
		body  map[string]any
		field string
		want  string
	}{
		{"listening needs a part", "listening", map[string]any{"prompt": "Q?", "options": opts, "answer_key": "A", "stimulus_id": audio}, "part", "The part field is required."},
		{"listening rejects a structure part", "listening", with(map[string]any{"stimulus_id": audio}, "part", "structure"), "part", "The selected part is invalid."},
		{"listening needs a stimulus", "listening", with(nil, "part", "A"), "stimulus_id", "The stimulus id field is required."},
		{"listening stimulus must be audio in this section", "listening", with(map[string]any{"part": "A"}, "stimulus_id", passage), "stimulus_id", "The selected stimulus id is invalid."},
		{"listening has no question type", "listening", with(map[string]any{"part": "A", "stimulus_id": audio}, "question_type", "detail"), "question_type", "The question type must be empty for this section."},
		{"structure takes no stimulus", "structure", with(map[string]any{"part": "structure"}, "stimulus_id", audio), "stimulus_id", "The stimulus id must be empty for this section."},
		{"reading has no part", "reading", with(map[string]any{"stimulus_id": passage, "question_type": "detail"}, "part", "A"), "part", "The part must be empty for this section."},
		{"reading needs a question type", "reading", with(map[string]any{"stimulus_id": passage}, "x", 1), "question_type", "The question type field is required."},
		{"unknown question type", "reading", with(map[string]any{"stimulus_id": passage}, "question_type", "opinion"), "question_type", "The selected question type is invalid."},
		{"option missing", "structure", with(map[string]any{"part": "structure"}, "options", map[string]any{"A": "a", "B": "b", "C": "c"}), "options.D", "The options.D field is required."},
		{"option too long", "structure", with(map[string]any{"part": "structure"}, "options", map[string]any{"A": strings.Repeat("x", 1001), "B": "b", "C": "c", "D": "d"}), "options.A", "The options.A may not be greater than 1000 characters."},
		{"extra option", "structure", with(map[string]any{"part": "structure"}, "options", map[string]any{"A": "a", "B": "b", "C": "c", "D": "d", "E": "e"}), "options", "The options may only contain A, B, C and D."},
		{"bad key", "structure", with(map[string]any{"part": "structure"}, "answer_key", "E"), "answer_key", "The selected answer key is invalid."},
		{"blank prompt", "structure", with(map[string]any{"part": "structure"}, "prompt", "  "), "prompt", "The prompt field is required."},
		{"prompt too long", "structure", with(map[string]any{"part": "structure"}, "prompt", strings.Repeat("x", 5001)), "prompt", "The prompt may not be greater than 5000 characters."},
		{"markup needs four segments", "structure", with(map[string]any{"part": "written_expression"}, "prompt", "The [A]cat[/A] sat."), "prompt", "The prompt must mark four underlined parts, [A]…[/A] to [D]…[/D], in order."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := app.Do(http.MethodPost, url(tt.kind), tt.body, as)

			if r.Code != 422 || r.Data()[tt.field] != tt.want {
				t.Errorf("= %d %s, want 422 %s = %q", r.Code, r.Body, tt.field, tt.want)
			}
		})
	}

	// Valid questions in each section.
	a := app.Do(http.MethodPost, url("listening"), with(map[string]any{"part": "A", "stimulus_id": audio, "explanation": "Because."}, "x", 1), as)
	b := app.Do(http.MethodPost, url("structure"), map[string]any{
		"part": "written_expression", "answer_key": "B", "prompt": "The [A]cats[/A] [B]sits[/B] on [C]the[/C] [D]mat[/D].", "options": map[string]any{"A": "ignored"},
	}, as)
	c := app.Do(http.MethodPost, url("reading"), with(map[string]any{"stimulus_id": passage, "question_type": "main_idea", "position": 7}, "x", 1), as)
	for i, r := range []*testutil.Resp{a, b, c} {
		if r.Code != 201 {
			t.Fatalf("create %d = %d %s", i, r.Code, r.Body)
		}
	}

	qa := a.Data()["question"].(map[string]any)
	if qa["number"] != 1.0 || qa["part"] != "A" || qa["question_type"] != nil || qa["explanation"] != "Because." || qa["options"].(map[string]any)["C"] != "c" {
		t.Errorf("listening question = %v", qa)
	}
	if qb := b.Data()["question"].(map[string]any); qb["options"].(map[string]any)["B"] != "sits" || qb["options"].(map[string]any)["D"] != "mat" || qb["stimulus_id"] != nil {
		t.Errorf("written expression options must be the underlined segments, got %v", qb["options"])
	}
	if qc := c.Data()["question"].(map[string]any); qc["position"] != 7.0 || qc["question_type"] != "main_idea" || qc["part"] != nil {
		t.Errorf("reading question = %v", qc)
	}

	// Numbering follows (position, id), so a tie on position is broken by the older id.
	first := app.Do(http.MethodPost, url("listening"), with(map[string]any{"part": "B", "stimulus_id": audio, "position": 1}, "x", 1), as)
	if n := first.Data()["question"].(map[string]any)["number"]; n != 2.0 {
		t.Errorf("number = %v, want 2: a tie at position 1 is broken by id, so the older question stays first", n)
	}
	idx := app.Do(http.MethodGet, url("listening"), nil, as).Data()
	qs := idx["questions"].([]any)
	if len(qs) != 2 || qs[0].(map[string]any)["number"] != 1.0 || qs[1].(map[string]any)["number"] != 2.0 || len(idx["stimuli"].([]any)) != 1 {
		t.Errorf("index = %v", idx)
	}
	if idx["section"].(map[string]any)["actual_questions_count"] != 2.0 {
		t.Errorf("section summary = %v", idx["section"])
	}

	// Update and delete.
	qid := int(qa["id"].(float64))
	one := fmt.Sprintf("%s/%d", url("listening"), qid)
	r := app.Do(http.MethodPut, one, with(map[string]any{"part": "C", "stimulus_id": audio, "answer_key": "D", "prompt": "New?"}, "x", 1), as)
	if got := r.Data()["question"].(map[string]any); r.Code != 200 || got["part"] != "C" || got["answer_key"] != "D" || got["prompt"] != "New?" {
		t.Errorf("update = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodDelete, one, nil, as); r.Code != 200 || r.Data() != nil {
		t.Errorf("delete = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodDelete, one, nil, as); r.Code != 404 {
		t.Errorf("second delete = %d, want 404", r.Code)
	}
	if r := app.Do(http.MethodDelete, fmt.Sprintf("%s/%d", url("structure"), qid), nil, as); r.Code != 404 {
		t.Errorf("a question reached through another section = %d, want 404", r.Code)
	}
}

// Once a test has attempts its content is fixed (A-13); a duplicate is how it gets updated.
func TestAdminQuestionsAreFrozenAfterAttempts(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)
	tid := seededTryoutID(t, app)
	sid := sectionOf(t, app, tid, "structure")
	app.DB.Exec(`INSERT INTO tryout_toefl_itp_sessions (user_id, tryout_id, status, current_section, started_at)
	             SELECT id, ?, 'in_progress', 1, now() FROM users WHERE email = ?`, tid, student2)

	var q models.Question
	app.DB.Where("section_id = ? AND part = 'structure'", sid).Order("position").First(&q)
	one := fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/questions/%d", tid, sid, q.ID)
	body := func(over map[string]any) map[string]any {
		out := map[string]any{
			"part": "structure", "prompt": q.Prompt, "answer_key": q.AnswerKey,
			"options": map[string]any{"A": q.OptionA, "B": q.OptionB, "C": q.OptionC, "D": q.OptionD},
		}
		for k, v := range over {
			out[k] = v
		}
		return out
	}

	other := "A"
	if q.AnswerKey == "A" {
		other = "B"
	}
	const msg = "This test already has attempts, so its content is fixed. Duplicate it to make changes."

	for name, change := range map[string]map[string]any{"key": {"answer_key": other}, "wording": {"prompt": "Reworded _____ prompt.", "explanation": "x"}} {
		if r := app.Do(http.MethodPut, one, body(change), as); r.Code != 409 || r.Data()["message"] != msg {
			t.Errorf("changing the %s = %d %s, want 409", name, r.Code, r.Body)
		}
	}
	if r := app.Do(http.MethodDelete, one, nil, as); r.Code != 409 || r.Data()["message"] != msg {
		t.Errorf("delete = %d, want 409", r.Code)
	}
	var after models.Question
	app.DB.First(&after, q.ID)
	if after.Prompt != q.Prompt || after.AnswerKey != q.AnswerKey {
		t.Errorf("stored question = %+v", after)
	}

	dup := app.Do(http.MethodPost, fmt.Sprintf("/api/admin/tryouts/%d/duplicate", tid), map[string]any{"code": "ITP-SIM-02"}, as)
	if dup.Code != 201 {
		t.Fatalf("duplicate = %d %s", dup.Code, dup.Body)
	}
	copyID := int(dup.Data()["tryout"].(map[string]any)["id"].(float64))
	var copied, strays int
	app.DB.Raw(`SELECT count(*) FROM questions q JOIN tryout_sections s ON s.id = q.section_id WHERE s.tryout_id = ?`, copyID).Scan(&copied)
	app.DB.Raw(`SELECT count(*) FROM questions q JOIN tryout_sections s ON s.id = q.section_id JOIN stimuli st ON st.id = q.stimulus_id
	            WHERE s.tryout_id = ? AND st.section_id <> q.section_id`, copyID).Scan(&strays)
	if copied != 140 || strays != 0 {
		t.Errorf("copy holds %d questions, %d pointing at the original's stimuli", copied, strays)
	}
	if r := app.Do(http.MethodPost, fmt.Sprintf("/api/admin/tryouts/%d/duplicate", tid), map[string]any{"code": "ITP-SIM-02"}, as); r.Code != 422 {
		t.Errorf("a taken code = %d, want 422", r.Code)
	}
	order := fmt.Sprintf("/api/admin/tryouts/%d/section-order", copyID)
	if r := app.Do(http.MethodPut, order, map[string]any{"order": []string{"reading", "reading", "listening"}}, as); r.Code != 422 {
		t.Errorf("bad order = %d, want 422", r.Code)
	}
	if r := app.Do(http.MethodPut, order, map[string]any{"order": []string{"listening", "reading", "structure"}}, as); r.Code != 200 {
		t.Errorf("order = %d %s", r.Code, r.Body)
	}

	// The same rule covers the stimulus, and the tryout cannot be deleted at all.
	lid := sectionOf(t, app, tid, "listening")
	var stimID uint
	app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? ORDER BY position LIMIT 1`, lid).Scan(&stimID)
	if r := app.Do(http.MethodDelete, fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli/%d", tid, lid, stimID), nil, as); r.Code != 409 {
		t.Errorf("delete stimulus with attempts = %d, want 409", r.Code)
	}
	if r := app.Do(http.MethodDelete, fmt.Sprintf("/api/admin/tryouts/%d", tid), nil, as); r.Code != 409 || r.Data()["message"] != "This test already has attempts. Deactivate it instead." {
		t.Errorf("delete tryout with attempts = %d %s", r.Code, r.Body)
	}
	if n := countRows(app, "questions"); n != 280 {
		t.Errorf("%d questions left, want 140 and their 140 copies", n)
	}
	if r := app.Do(http.MethodGet, fmt.Sprintf("/api/admin/tryouts/%d/sections", tid), nil, as); r.Data()["tryout"].(map[string]any)["has_sessions"] != true {
		t.Error("has_sessions should be true")
	}
}

func TestAdminScoreConversions(t *testing.T) {
	app := testutil.NewApp(t)
	as := adminOpt(app)

	idx := app.Do(http.MethodGet, "/api/admin/score-conversions", nil, as).Data()
	secs, cefr := idx["sections"].([]any), idx["cefr"].([]any)
	l := secs[0].(map[string]any)
	if len(secs) != 3 || l["kind"] != "listening" || l["min_scaled"] != 31.0 || l["max_scaled"] != 68.0 || l["is_estimate"] != true || len(l["rows"].([]any)) != 51 {
		t.Errorf("listening = %v", l)
	}
	if len(cefr) != 4 || cefr[0].(map[string]any)["level"] != "C1" || cefr[0].(map[string]any)["total_min"] != 620.0 {
		t.Errorf("cefr = %v", cefr)
	}

	rows := func(n int, f func(i int) int) []map[string]int {
		out := make([]map[string]int, n+1)
		for i := range out {
			out[i] = map[string]int{"correct_count": i, "scaled_score": f(i)}
		}
		return out
	}
	linear := func(i int) int { return 31 + i*37/50 }

	if r := app.Do(http.MethodPut, "/api/admin/score-conversions/listening", map[string]any{"is_estimate": false, "rows": rows(50, linear)}, as); r.Code != 200 || r.Data()["message"] != "Conversion table saved." {
		t.Fatalf("save = %d %s", r.Code, r.Body)
	}
	var estimates, total int64
	app.DB.Model(&models.ScoreConversion{}).Where("section_kind = 'listening'").Count(&total)
	app.DB.Model(&models.ScoreConversion{}).Where("section_kind = 'listening' AND is_estimate").Count(&estimates)
	if total != 51 || estimates != 0 {
		t.Errorf("after saving: %d rows, %d still estimates", total, estimates)
	}
	if n := countRows(app, "score_conversions"); n != 51+41+51 {
		t.Errorf("other sections must be untouched, total rows = %d", n)
	}

	dup := rows(50, linear)
	dup[10]["correct_count"] = 9
	bad := map[string]struct {
		kind string
		body map[string]any
	}{
		"too few rows":     {"listening", map[string]any{"is_estimate": true, "rows": rows(49, linear)}},
		"duplicate count":  {"listening", map[string]any{"is_estimate": true, "rows": dup}},
		"above the scale":  {"listening", map[string]any{"is_estimate": true, "rows": rows(50, func(i int) int { return 31 + i*38/50 + 1 })}},
		"below the scale":  {"structure", map[string]any{"is_estimate": true, "rows": rows(40, func(i int) int { return 30 + i })}},
		"reading max 67":   {"reading", map[string]any{"is_estimate": true, "rows": rows(50, func(i int) int { return 31 + i*37/50 })}},
		"decreasing":       {"listening", map[string]any{"is_estimate": true, "rows": rows(50, func(i int) int { return 68 - i*37/50 })}},
		"missing estimate": {"listening", map[string]any{"rows": rows(50, linear)}},
	}
	for name, c := range bad {
		if name == "reading max 67" {
			// 31 + 49*37/50 = 67 and 31 + 50*37/50 = 68: the last row exceeds Reading's maximum of 67.
			c.body["rows"] = rows(50, func(i int) int { return 31 + i*37/50 })
		}
		if r := app.Do(http.MethodPut, "/api/admin/score-conversions/"+c.kind, c.body, as); r.Code != 422 {
			t.Errorf("%s = %d %s, want 422", name, r.Code, r.Body)
		}
	}
	if n := countRows(app, "score_conversions"); n != 51+41+51 {
		t.Errorf("a rejected table changed the data: %d rows", n)
	}
	if r := app.Do(http.MethodPut, "/api/admin/score-conversions/writing", map[string]any{"is_estimate": true, "rows": rows(50, linear)}, as); r.Code != 404 {
		t.Errorf("unknown kind = %d, want 404", r.Code)
	}
}
