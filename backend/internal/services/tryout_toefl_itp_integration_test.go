//go:build integration

package services_test

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/testutil"
	"github.com/l2-academy/backend/internal/toefl"
)

const (
	studentEmail = "siswa2@l2-academy.test"
	otherEmail   = "siswa1@l2-academy.test"
	code         = "ITP-SIM-01"
)

var ctx = context.Background()

// env is the seeded test, one student and a service on the fake clock.
type env struct {
	t    *testing.T
	app  *testutil.App
	svc  *services.TryoutToeflItpService
	user uint
	tid  uint
}

func newEnv(t *testing.T) *env {
	t.Helper()

	app := testutil.NewApp(t)
	e := &env{t: t, app: app, svc: &services.TryoutToeflItpService{Store: repositories.New(app.DB), Now: app.Clock.Now, Location: time.UTC}}
	e.user = e.userID(studentEmail)
	app.DB.Exec(`DELETE FROM tryout_toefl_itp_sessions`) // the seeded demo attempt would blur every count below
	app.DB.Raw(`SELECT id FROM tryouts WHERE code = ?`, code).Scan(&e.tid)

	return e
}

func (e *env) userID(email string) (id uint) {
	e.app.DB.Raw(`SELECT id FROM users WHERE email = ?`, email).Scan(&id)

	return id
}

func (e *env) start() string {
	e.t.Helper()

	token, _, err := e.svc.Start(ctx, e.user, code)
	if err != nil {
		e.t.Fatalf("start: %v", err)
	}

	return token
}

func (e *env) section(position int) (id uint) {
	e.app.DB.Raw(`SELECT id FROM tryout_sections WHERE tryout_id = ? AND position = ?`, e.tid, position).Scan(&id)

	return id
}

// question is the i-th (0-based) question of a section in display order.
func (e *env) question(position, i int) (id uint) {
	e.app.DB.Raw(`SELECT id FROM questions WHERE section_id = ? ORDER BY position, id LIMIT 1 OFFSET ?`, e.section(position), i).Scan(&id)

	return id
}

func (e *env) key(question uint) (k string) {
	e.app.DB.Raw(`SELECT answer_key FROM questions WHERE id = ?`, question).Scan(&k)

	return k
}

func (e *env) row(token string) (s models.TryoutToeflItpSession) {
	e.app.DB.Where("token = ?", token).First(&s)

	return s
}

func (e *env) count(query string, args ...any) (n int64) {
	e.app.DB.Raw(query, args...).Scan(&n)

	return n
}

func (e *env) next(token string, section int) *services.Progress {
	e.t.Helper()

	p, err := e.svc.NextSection(ctx, e.user, token, e.section(section), nil)
	if err != nil {
		e.t.Fatalf("next-section from %d: %v", section, err)
	}

	return p
}

// advanceTo walks forward (leave, then start) until section n is running.
func (e *env) advanceTo(token string, n int) {
	e.t.Helper()

	for s := e.row(token).CurrentSection; s < n; s++ {
		e.next(token, s)
		e.next(token, s)
	}
}

func ans(q uint, a string) services.Answer {
	return services.Answer{QuestionID: q, Answer: &a}
}

func conflict(t *testing.T, err error, message string) *services.ConflictError {
	t.Helper()

	var c *services.ConflictError
	if !errors.As(err, &c) {
		t.Fatalf("err = %v, want a conflict", err)
	}
	if message != "" && c.Message != message {
		t.Errorf("conflict message = %q, want %q", c.Message, message)
	}

	return c
}

func field(t *testing.T, err error, name string) {
	t.Helper()

	var v services.ValidationError
	if !errors.As(err, &v) || v[name] == "" {
		t.Fatalf("err = %v, want a field error on %s", err, name)
	}
}

func TestStart(t *testing.T) {
	e := newEnv(t)
	today := func() int64 {
		return e.count(`SELECT COALESCE(sum(count), 0) FROM activity_days WHERE user_id = ?`, e.user)
	}
	before := today()

	first, created, err := e.svc.Start(ctx, e.user, " itp-sim-01 ") // the code is normalized
	if err != nil || !created {
		t.Fatalf("first start = %v created=%v", err, created)
	}
	again, created, err := e.svc.Start(ctx, e.user, code)
	if err != nil || created || again != first {
		t.Errorf("second start = %s created=%v err=%v, want the same token and 200", again, created, err)
	}

	sess := e.row(first)
	if sess.Status != "in_progress" || sess.CurrentSection != 1 || sess.SectionDeadlineAt == nil || sess.SectionDeadlineAt.Sub(sess.StartedAt) != 2100*time.Second {
		t.Errorf("session = %+v, want section 1 running with a 35 minute deadline", sess)
	}
	if n := today() - before; n != 1 {
		t.Errorf("start recorded %d activity points, want 1 (a resume must not add one)", n)
	}

	if _, _, err := e.svc.Start(ctx, e.user, "NOPE-01"); !errors.Is(err, services.ErrSessionNotFound) {
		t.Errorf("unknown code = %v, want not found", err)
	}
	e.app.DB.Exec(`UPDATE tryouts SET is_active = false WHERE id = ?`, e.tid)
	for _, user := range []uint{e.user, e.userID(otherEmail)} {
		if _, _, err := e.svc.Start(ctx, user, code); !errors.Is(err, services.ErrSessionNotFound) {
			t.Errorf("starting an inactive test = %v, want not found", err)
		}
	}
	if _, err := e.svc.State(ctx, e.user, first); err != nil {
		t.Errorf("a running attempt must survive its test being deactivated: %v", err)
	}
}

func TestStartParallelCreatesOneSession(t *testing.T) {
	e := newEnv(t)
	user := e.userID(otherEmail)

	tokens := make([]string, 6)
	var wg sync.WaitGroup
	for i := range tokens {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tokens[i], _, _ = e.svc.Start(ctx, user, code)
		}()
	}
	wg.Wait()

	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_sessions WHERE user_id = ? AND status <> 'completed'`, user); n != 1 {
		t.Fatalf("%d unfinished sessions, want 1", n)
	}
	for i, tok := range tokens {
		if tok == "" || tok != tokens[0] {
			t.Errorf("start %d returned %q, want %q", i, tok, tokens[0])
		}
	}
}

func TestStartWindow(t *testing.T) {
	e := newEnv(t)
	now := e.app.Clock.Now()

	e.app.DB.Exec(`UPDATE tryouts SET start_at = ? WHERE id = ?`, now.Add(time.Hour), e.tid)
	_, _, err := e.svc.Start(ctx, e.user, code)
	if c := conflict(t, err, ""); !strings.HasPrefix(c.Message, "This test opens on ") {
		t.Errorf("message = %q", c.Message)
	}

	e.app.DB.Exec(`UPDATE tryouts SET start_at = ?, end_at = ? WHERE id = ?`, now.Add(-2*time.Hour), now.Add(time.Hour), e.tid)
	token := e.start()

	// The window closing does not cut off a running attempt, but nobody new gets in.
	e.app.DB.Exec(`UPDATE tryouts SET end_at = ? WHERE id = ?`, now.Add(-time.Minute), e.tid)
	if again, created, err := e.svc.Start(ctx, e.user, code); err != nil || created || again != token {
		t.Errorf("resume after close = %s %v %v", again, created, err)
	}
	_, _, err = e.svc.Start(ctx, e.userID(otherEmail), code)
	conflict(t, err, "This test has closed.")
}

var forbidden = regexp.MustCompile(`"(answer_key|explanation|transcript|is_correct)"`)

func TestStateNeverCarriesTheAnswers(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	sizes := map[int]int{1: 50, 2: 40, 3: 50}

	for section := 1; section <= 3; section++ {
		e.advanceTo(token, section)

		st, err := e.svc.State(ctx, e.user, token)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(st)

		if forbidden.Match(raw) {
			t.Errorf("section %d state leaks a hidden field: %s", section, forbidden.Find(raw))
		}
		if got := len(st.Questions); got != sizes[section] {
			t.Errorf("section %d has %d questions, want %d", section, got, sizes[section])
		}
		if st.Questions[0].Number != 1 || st.Questions[len(st.Questions)-1].Number != sizes[section] || len(st.Questions[0].Options) != 4 {
			t.Errorf("section %d numbering/options wrong: %+v", section, st.Questions[0])
		}
		if section == 2 && len(st.Stimuli) != 0 {
			t.Errorf("structure has %d stimuli, want none", len(st.Stimuli))
		}
		if section != 2 && len(st.Stimuli) == 0 {
			t.Errorf("section %d has no stimuli", section)
		}
		if st.ActiveSection == nil || st.ActiveSection.Position != section || st.Session.TotalSections != 3 || st.Session.MaxStrikes != 2 {
			t.Errorf("state = %+v / %+v", st.ActiveSection, st.Session)
		}
	}

	// The break screen carries no questions at all, and the empty lists are [] not null.
	e.app.Clock.Advance(time.Minute)
	e.app.DB.Exec(`UPDATE tryout_toefl_itp_sessions SET status = 'in_progress', current_section = 2 WHERE token = ?`, token)
	e.next(token, 2)

	st, _ := e.svc.State(ctx, e.user, token)
	raw, _ := json.Marshal(st)
	if st.Session.Status != "section_break" || st.ActiveSection != nil || len(st.Questions) != 0 || !strings.Contains(string(raw), `"questions":[]`) || !strings.Contains(string(raw), `"stimuli":[]`) {
		t.Errorf("break state = %s", raw)
	}
	if st.NextSection == nil || st.NextSection.Position != 3 || st.NextSection.QuestionCount != 50 {
		t.Errorf("next section = %+v", st.NextSection)
	}
	if got := []string{st.Sections[0].Status, st.Sections[1].Status, st.Sections[2].Status}; strings.Join(got, ",") != "locked,locked,upcoming" {
		t.Errorf("section steps during the break = %v", got)
	}
}

func TestAnswerOnTheDeadlineIsAccepted(t *testing.T) {
	e := newEnv(t)
	token := e.start()

	e.app.Clock.Advance(2100 * time.Second)
	remaining, err := e.svc.SaveAnswer(ctx, e.user, token, ans(e.question(1, 0), "B"), 0)
	if err != nil || remaining != 0 {
		t.Errorf("answer on the deadline = %d, %v; want accepted with 0 s left", remaining, err)
	}
}

// Acceptance: an answer after the deadline is refused, the running section follows the server clock, and the
// earlier answers stay.
func TestAnswerAfterTheDeadlineIsRefusedAndRecorded(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	if _, err := e.svc.SaveAnswer(ctx, e.user, token, ans(e.question(1, 0), "A"), 0); err != nil {
		t.Fatal(err)
	}
	deadline := *e.row(token).SectionDeadlineAt

	e.app.Clock.Advance(2100*time.Second + time.Second)
	_, err := e.svc.SaveAnswer(ctx, e.user, token, ans(e.question(1, 1), "B"), 0)
	if c := conflict(t, err, "The time for that section is over."); c.Redirect != "/tryout/exam/"+token {
		t.Errorf("redirect = %q", c.Redirect)
	}

	s := e.row(token)
	if s.Status != "in_progress" || s.CurrentSection != 2 || !s.SectionStartedAt.Equal(deadline) || !s.SectionDeadlineAt.Equal(deadline.Add(25*time.Minute)) {
		t.Errorf("session = %s / %d from %v, want section 2 running since %v", s.Status, s.CurrentSection, s.SectionStartedAt, deadline)
	}
	if len(s.SectionLog) != 1 || s.SectionLog[0].Outcome != "time_up" || !s.SectionLog[0].EndedAt.Equal(deadline) {
		t.Errorf("section log = %+v", s.SectionLog)
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_answers`); n != 1 {
		t.Errorf("%d answers stored, want only the one given in time", n)
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_events WHERE type = 'answer_after_deadline' AND section = 1 AND NOT is_strike`); n != 1 {
		t.Errorf("%d late-answer signals, want 1 that survives the refusal", n)
	}

	// Resending what is already saved changes nothing, so it is not a signal.
	_, _ = e.svc.SaveAnswer(ctx, e.user, token, ans(e.question(1, 0), "A"), 0)
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_events`); n != 1 {
		t.Errorf("%d signals after a harmless resend", n)
	}
}

// Several missed deadlines are applied at once and the running section keeps its original timetable.
func TestMissedDeadlinesFollowTheOriginalSchedule(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	start := e.app.Clock.Now()

	e.app.Clock.Advance((2100 + 1500 + 100) * time.Second)
	st, err := e.svc.State(ctx, e.user, token)
	if err != nil || st.Session.CurrentSection != 3 || st.ActiveSection.RemainingSeconds != 3300-100 {
		t.Fatalf("state = %+v, %v; want section 3 with 3200 s left", st, err)
	}
	if d := e.row(token).SectionDeadlineAt; !d.Equal(start.Add((2100 + 1500 + 3300) * time.Second)) {
		t.Errorf("deadline = %v", d)
	}
}

// A section submitted early is followed by a short break that ends by itself.
func TestBreakEndsByItself(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	e.next(token, 1)
	left := e.app.Clock.Now()

	e.app.Clock.Advance(time.Hour)
	_, err := e.svc.State(ctx, e.user, token)
	s := e.row(token)
	from := left.Add(services.BreakSeconds * time.Second)
	if s.Status == "section_break" || s.CurrentSection != 3 || !s.SectionStartedAt.Equal(from.Add(25*time.Minute)) {
		t.Errorf("an hour after leaving section 1: %s / %d since %v (%v)", s.Status, s.CurrentSection, s.SectionStartedAt, err)
	}
}

// The order and durations are fixed at the start, whatever an admin configures afterwards.
func TestAttemptKeepsItsSchedule(t *testing.T) {
	e := newEnv(t)
	e.app.DB.Exec(`UPDATE tryouts SET section_order = '["reading","listening","structure"]'`)
	token := e.start()
	e.app.DB.Exec(`UPDATE tryouts SET section_order = '["listening","structure","reading"]'`)

	st, err := e.svc.State(ctx, e.user, token)
	if err != nil || st.ActiveSection.Kind != "reading" || st.ActiveSection.AllocatedSeconds != 3300 || st.NextSection.Kind != "listening" {
		t.Fatalf("state = %+v, %v; want reading first, then listening", st, err)
	}
	e.app.DB.Exec(`UPDATE tryout_sections SET duration_seconds = 60`)
	e.app.Clock.Advance((3300 + 1) * time.Second)
	if st, err = e.svc.State(ctx, e.user, token); err != nil || st.ActiveSection.Kind != "listening" || st.ActiveSection.AllocatedSeconds != 2100 {
		t.Errorf("after the first section: %+v, %v", st.ActiveSection, err)
	}
}

func TestAttemptFromBeforeTheStoredScheduleKeepsRunning(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	e.app.DB.Exec(`UPDATE tryout_toefl_itp_sessions SET schedule = NULL, section_log = NULL`)

	e.app.Clock.Advance((2100 + 100) * time.Second)
	st, err := e.svc.State(ctx, e.user, token)
	if err != nil || st.Session.CurrentSection != 2 || st.ActiveSection.RemainingSeconds != 1500-100 {
		t.Fatalf("state = %+v, %v; want section 2 with 1400 s left", st, err)
	}
}

func TestAnswerRejections(t *testing.T) {
	e := newEnv(t)
	token := e.start()

	// A question of another section.
	_, err := e.svc.SaveAnswer(ctx, e.user, token, ans(e.question(2, 0), "A"), 0)
	conflict(t, err, "This question is not in the active section.")

	// A question of a different test, and one that does not exist.
	var other models.Tryout
	other.Code, other.Title = "OTHER-01", "Other"
	e.app.DB.Create(&other)
	var sec models.TryoutSection
	sec.TryoutID, sec.Kind, sec.Position, sec.Title, sec.DurationSeconds = other.ID, "structure", 2, "S", 60
	e.app.DB.Create(&sec)
	foreign := models.Question{SectionID: sec.ID, Position: 1, Prompt: "x", OptionA: "a", OptionB: "b", OptionC: "c", OptionD: "d", AnswerKey: "A"}
	e.app.DB.Create(&foreign)

	for _, id := range []uint{foreign.ID, 99999999} {
		_, err = e.svc.SaveAnswer(ctx, e.user, token, ans(id, "A"), 0)
		field(t, err, "question_id")
	}

	// Once section 2 runs, section 1 is closed for good (R7), even though its question is a valid one.
	q1 := e.question(1, 0)
	e.advanceTo(token, 2)
	_, err = e.svc.SaveAnswer(ctx, e.user, token, ans(q1, "A"), 0)
	conflict(t, err, "This question is not in the active section.")
}

func TestAnswerIsAFullStateUpsert(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	q := e.question(1, 3)

	e.app.Clock.Advance(90 * time.Second)
	in := services.Answer{QuestionID: q, Answer: ptr("C"), IsFlagged: true, TimeSpentSeconds: 12}

	for range 2 { // the same payload twice leaves one row and the same state
		if _, err := e.svc.SaveAnswer(ctx, e.user, token, in, 3); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_answers WHERE question_id = ?`, q); n != 1 {
		t.Fatalf("%d rows, want 1", n)
	}

	st, _ := e.svc.State(ctx, e.user, token)
	got := st.Questions[3]
	if got.SavedAnswer == nil || *got.SavedAnswer != "C" || !got.IsFlagged || got.TimeSpentSeconds != 12 || st.Session.CurrentQuestionIndex != 3 {
		t.Errorf("state after save = %+v / index %d", got, st.Session.CurrentQuestionIndex)
	}

	// Time spent is capped by how long the section has actually run.
	if _, err := e.svc.SaveAnswer(ctx, e.user, token, services.Answer{QuestionID: q, Answer: ptr("C"), TimeSpentSeconds: 99999}, 3); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT time_spent_seconds FROM tryout_toefl_itp_answers WHERE question_id = ?`, q); n != 90 {
		t.Errorf("time spent = %d, want capped at 90", n)
	}

	// answer null clears it, and the flag follows the body.
	if _, err := e.svc.SaveAnswer(ctx, e.user, token, services.Answer{QuestionID: q}, 4); err != nil {
		t.Fatal(err)
	}
	var row models.TryoutToeflItpAnswer
	e.app.DB.Where("question_id = ?", q).First(&row)
	if row.Selected != nil || row.AnsweredAt != nil || row.IsFlagged {
		t.Errorf("cleared answer = %+v", row)
	}
}

func ptr(s string) *string { return &s }

func TestNextSectionSteps(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	s1 := e.section(1)

	// 1: leave section 1 for the break. Answers sent along are saved.
	p, err := e.svc.NextSection(ctx, e.user, token, s1, []services.Answer{ans(e.question(1, 0), "A"), ans(e.question(2, 0), "A")})
	if err != nil || p.Status != "section_break" || p.CurrentSection != 1 || p.RemainingSeconds != nil {
		t.Fatalf("step 1 = %+v, %v", p, err)
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_answers`); n != 1 {
		t.Errorf("%d answers saved, want only the one from the section being left", n)
	}

	// 2: start section 2 with a fresh timer of its own length (25 minutes).
	e.app.Clock.Advance(7 * time.Second)
	now := e.app.Clock.Now()
	p, err = e.svc.NextSection(ctx, e.user, token, s1, nil)
	if err != nil || p.Status != "in_progress" || p.CurrentSection != 2 || p.RemainingSeconds == nil || *p.RemainingSeconds != 1500 {
		t.Fatalf("step 2 = %+v, %v", p, err)
	}
	if d := e.row(token).SectionDeadlineAt; !d.Equal(now.Add(25 * time.Minute)) {
		t.Errorf("deadline = %v, want %v", d, now.Add(25*time.Minute))
	}

	// 3: a repeated click with the old section id changes nothing.
	p, err = e.svc.NextSection(ctx, e.user, token, s1, nil)
	if err != nil || p.Status != "in_progress" || p.CurrentSection != 2 {
		t.Errorf("step 3 = %+v, %v; want unchanged", p, err)
	}
	if d := e.row(token).SectionDeadlineAt; !d.Equal(now.Add(25 * time.Minute)) {
		t.Error("a stale next-section moved the deadline")
	}

	// A section id from nowhere is also just reported back.
	if p, err = e.svc.NextSection(ctx, e.user, token, 99999999, nil); err != nil || p.CurrentSection != 2 {
		t.Errorf("unknown section = %+v, %v", p, err)
	}

	// The last section cannot be left, only finished.
	e.advanceTo(token, 3)
	_, err = e.svc.NextSection(ctx, e.user, token, e.section(3), nil)
	conflict(t, err, "This is the last section. Finish the test instead.")
}

func TestNextSectionParallelAdvancesOneStepEach(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	s1 := e.section(1)

	var wg sync.WaitGroup
	got := make([]*services.Progress, 2)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], _ = e.svc.NextSection(ctx, e.user, token, s1, nil)
		}()
	}
	wg.Wait()

	if got[0] == nil || got[1] == nil {
		t.Fatal("a call failed")
	}
	statuses := []string{got[0].Status, got[1].Status}
	if !(statuses[0] == "section_break" && statuses[1] == "in_progress") && !(statuses[0] == "in_progress" && statuses[1] == "section_break") {
		t.Errorf("replies = %v, want one section_break and one in_progress", statuses)
	}
	if s := e.row(token); s.CurrentSection != 2 || s.Status != "in_progress" {
		t.Errorf("final = section %d %s, no section may be skipped", s.CurrentSection, s.Status)
	}
}

func TestLastSectionExpiryFinishesAsTimeUp(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	e.advanceTo(token, 3)
	deadline := *e.row(token).SectionDeadlineAt

	e.app.Clock.Advance(3300*time.Second + 6*time.Second)
	_, err := e.svc.State(ctx, e.user, token)
	if c := conflict(t, err, "This test is already finished."); c.Redirect != "/tryout/result/"+token {
		t.Errorf("redirect = %q", c.Redirect)
	}

	s := e.row(token)
	if s.Status != "completed" || s.FinishReason == nil || *s.FinishReason != "time_up" || s.CompletedAt == nil || !s.CompletedAt.Equal(deadline) {
		t.Errorf("session = %s %v completed_at=%v, want completed / time_up / %v", s.Status, s.FinishReason, s.CompletedAt, deadline)
	}
}

func TestMiddleSectionExpiryMovesOn(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	e.advanceTo(token, 2)

	e.app.Clock.Advance(1500*time.Second + time.Second)
	if _, err := e.svc.SaveAnswer(ctx, e.user, token, ans(e.question(2, 0), "A"), 0); err == nil {
		t.Fatal("an answer after the deadline was accepted")
	}
	if s := e.row(token); s.Status != "in_progress" || s.CurrentSection != 3 {
		t.Errorf("session = %s / %d, want in_progress / 3", s.Status, s.CurrentSection)
	}
}

func TestFinish(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	q0, q1, outside := e.question(1, 0), e.question(1, 1), e.question(3, 0)

	wrong := "A"
	if e.key(q1) == "A" {
		wrong = "B"
	}
	batch := []services.Answer{ans(q0, e.key(q0)), ans(q1, wrong), ans(outside, "A"), ans(99999999, "A")}

	res, err := e.svc.Finish(ctx, e.user, token, batch)
	// One listening answer right (the other wrong), nothing else: scored by the seeded estimate tables.
	want := toefl.Total(toefl.EstimateTable(toefl.Listening)[1], toefl.EstimateTable(toefl.Structure)[0], toefl.EstimateTable(toefl.Reading)[0])
	if err != nil || res.Redirect != "/tryout/result/"+token || res.TotalScore == nil || *res.TotalScore != want {
		t.Fatalf("finish = %+v, %v; want total %d", res, err, want)
	}

	var rows []models.TryoutToeflItpAnswer
	e.app.DB.Order("question_id").Find(&rows)
	if len(rows) != 2 {
		t.Fatalf("%d answers saved, want the 2 from the active section (invalid ones are ignored)", len(rows))
	}
	for _, r := range rows {
		want := r.QuestionID == q0
		if r.IsCorrect == nil || *r.IsCorrect != want {
			t.Errorf("question %d is_correct = %v, want %v", r.QuestionID, r.IsCorrect, want)
		}
	}

	s := e.row(token)
	if s.Status != "completed" || *s.FinishReason != "submitted" || s.CompletedAt == nil {
		t.Errorf("session = %+v", s)
	}
	done := *s.CompletedAt

	// Idempotent: the second finish replies the same and changes nothing.
	again, err := e.svc.Finish(ctx, e.user, token, batch)
	if err != nil || again.Redirect != res.Redirect || again.TotalScore == nil || *again.TotalScore != *res.TotalScore {
		t.Errorf("second finish = %+v, %v", again, err)
	}
	if !e.row(token).CompletedAt.Equal(done) {
		t.Error("the second finish moved completed_at")
	}

	// A finished session takes nothing more.
	_, err = e.svc.SaveAnswer(ctx, e.user, token, ans(q0, "A"), 0)
	if c := conflict(t, err, "This test is already finished."); c.Redirect != "/tryout/result/"+token {
		t.Errorf("redirect = %q", c.Redirect)
	}
	_, err = e.svc.NextSection(ctx, e.user, token, e.section(1), nil)
	conflict(t, err, "This test is already finished.")
	_, err = e.svc.RecordEvent(ctx, e.user, token, services.EventInput{Type: "window_blur"})
	conflict(t, err, "This test is already finished.")
}

func TestFinishFromBreakDropsTheBatch(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	e.next(token, 1)

	if _, err := e.svc.Finish(ctx, e.user, token, []services.Answer{ans(e.question(1, 0), "A")}); err != nil {
		t.Fatal(err)
	}
	if s := e.row(token); s.Status != "completed" || *s.FinishReason != "submitted" {
		t.Errorf("session = %+v", s)
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_answers`); n != 0 {
		t.Errorf("%d answers saved from a locked section", n)
	}
}

func TestFinishInParallel(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	e.app.DB.Exec(`SELECT 1`)
	if _, err := e.svc.SaveAnswer(ctx, e.user, token, ans(e.question(1, 0), "A"), 0); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 4)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = e.svc.Finish(ctx, e.user, token, nil)
		}()
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Errorf("finish %d: %v", i, err)
		}
	}
	// One completion means one activity point for the start and one for the finish.
	if n := e.count(`SELECT COALESCE(sum(count), 0) FROM activity_days WHERE user_id = ?`, e.user); n != 2 {
		t.Errorf("%d activity points, want 2 (start + one finish)", n)
	}
}

func TestEvents(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	hidden := services.EventInput{Type: "visibility_hidden"}

	res, err := e.svc.RecordEvent(ctx, e.user, token, hidden)
	if err != nil || res.Strikes != 1 || res.Finished || res.MaxStrikes != 2 {
		t.Fatalf("first strike = %+v, %v", res, err)
	}
	// Other kinds are logged but never count.
	if res, _ = e.svc.RecordEvent(ctx, e.user, token, services.EventInput{Type: "window_blur", Meta: json.RawMessage(`{"a":1}`)}); res.Strikes != 1 {
		t.Errorf("window_blur changed the strikes: %+v", res)
	}

	res, err = e.svc.RecordEvent(ctx, e.user, token, hidden)
	if err != nil || !res.Finished || res.Strikes != 2 || res.Redirect != "/tryout/result/"+token {
		t.Fatalf("second strike = %+v, %v", res, err)
	}
	if s := e.row(token); s.Status != "completed" || *s.FinishReason != "anti_cheat" {
		t.Errorf("session = %s %v, want completed / anti_cheat", s.Status, s.FinishReason)
	}
}

func TestHiddenTabDuringTheBreakIsNotAStrike(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	e.next(token, 1)

	for range 3 {
		res, err := e.svc.RecordEvent(ctx, e.user, token, services.EventInput{Type: "visibility_hidden"})
		if err != nil || res.Strikes != 0 || res.Finished {
			t.Fatalf("hidden during the break = %+v, %v", res, err)
		}
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_events WHERE session_id = ?`, e.row(token).ID); n != 3 {
		t.Errorf("%d events logged, want 3", n)
	}
}

func TestAudioPlaysOnce(t *testing.T) {
	e := newEnv(t)
	token := e.start()

	var stim, second uint
	e.app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? ORDER BY position LIMIT 1`, e.section(1)).Scan(&stim)
	e.app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? ORDER BY position LIMIT 1 OFFSET 1`, e.section(1)).Scan(&second)
	play := func(id *uint) error {
		_, err := e.svc.RecordEvent(ctx, e.user, token, services.EventInput{Type: "audio_play", StimulusID: id})
		return err
	}

	if err := play(&stim); err != nil {
		t.Fatal(err)
	}
	conflict(t, play(&stim), "This audio has already been played.")

	// The refused duplicate must not poison the session: the next request still works (savepoint).
	if err := play(&second); err != nil {
		t.Errorf("play after a refused duplicate = %v", err)
	}
	if st, _ := e.svc.State(ctx, e.user, token); !st.Stimuli[0].Played || !st.Stimuli[1].Played || st.Stimuli[2].Played {
		t.Errorf("played flags = %v %v %v", st.Stimuli[0].Played, st.Stimuli[1].Played, st.Stimuli[2].Played)
	}

	field(t, play(nil), "stimulus_id")
	var passage uint
	e.app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? LIMIT 1`, e.section(3)).Scan(&passage)
	field(t, play(&passage), "stimulus_id") // a stimulus of another section
	missing := uint(99999999)
	field(t, play(&missing), "stimulus_id")
}

func TestEventLimit(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	id := e.row(token).ID
	e.app.DB.Exec(`INSERT INTO tryout_toefl_itp_events (session_id, type, section) SELECT ?, 'window_blur', 1 FROM generate_series(1, ?)`, id, services.MaxEvents)

	_, err := e.svc.RecordEvent(ctx, e.user, token, services.EventInput{Type: "window_blur"})
	if !errors.Is(err, services.ErrTooManyEvents) {
		t.Errorf("event 501 = %v, want ErrTooManyEvents", err)
	}
}

func TestAudioAccess(t *testing.T) {
	e := newEnv(t)
	token := e.start()

	var first, passage uint
	e.app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? ORDER BY position LIMIT 1`, e.section(1)).Scan(&first)
	e.app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? LIMIT 1`, e.section(3)).Scan(&passage)

	if key, err := e.svc.AudioStimulus(ctx, e.user, token, first); err != nil || key != "audio/placeholder.wav" {
		t.Errorf("active section audio = %q, %v", key, err)
	}
	if _, err := e.svc.AudioStimulus(ctx, e.user, token, passage); !errors.Is(err, services.ErrStimulusNotFound) {
		t.Errorf("a passage has no audio: %v", err)
	}
	if _, err := e.svc.AudioStimulus(ctx, e.user, token, 99999999); !errors.Is(err, services.ErrStimulusNotFound) {
		t.Errorf("unknown stimulus: %v", err)
	}

	// Case 19: once section 1 is no longer active, its audio is off limits...
	e.next(token, 1)
	_, err := e.svc.AudioStimulus(ctx, e.user, token, first)
	conflict(t, err, "The section has ended. Start the next section to continue.")
	e.next(token, 1)
	_, err = e.svc.AudioStimulus(ctx, e.user, token, first)
	conflict(t, err, "This audio is not in the active section.")

	// ...and open again for review once the test is finished.
	if _, err := e.svc.Finish(ctx, e.user, token, nil); err != nil {
		t.Fatal(err)
	}
	if key, err := e.svc.AudioStimulus(ctx, e.user, token, first); err != nil || key == "" {
		t.Errorf("audio after finishing = %q, %v", key, err)
	}
}

func TestSessionsBelongToTheirOwner(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	stranger := e.userID(otherEmail)
	admin := e.userID("admin@l2-academy.test")
	var stim uint
	e.app.DB.Raw(`SELECT id FROM stimuli WHERE section_id = ? LIMIT 1`, e.section(1)).Scan(&stim)

	for _, who := range []uint{stranger, admin} {
		calls := map[string]func() error{
			"state":  func() error { _, err := e.svc.State(ctx, who, token); return err },
			"answer": func() error { _, err := e.svc.SaveAnswer(ctx, who, token, ans(e.question(1, 0), "A"), 0); return err },
			"next":   func() error { _, err := e.svc.NextSection(ctx, who, token, e.section(1), nil); return err },
			"finish": func() error { _, err := e.svc.Finish(ctx, who, token, nil); return err },
			"event": func() error {
				_, err := e.svc.RecordEvent(ctx, who, token, services.EventInput{Type: "window_blur"})
				return err
			},
			"audio": func() error { _, err := e.svc.AudioStimulus(ctx, who, token, stim); return err },
		}
		for name, call := range calls {
			if err := call(); !errors.Is(err, services.ErrSessionNotFound) {
				t.Errorf("user %d %s = %v, want ErrNotFound", who, name, err)
			}
		}
	}
	if s := e.row(token); s.Status != "in_progress" {
		t.Errorf("a stranger changed the session: %s", s.Status)
	}

	// A token that is not even a uuid is a 404, not a database error.
	for _, bad := range []string{"", "nope", "00000000-0000-0000-0000-00000000000", "' OR 1=1 --"} {
		if _, err := e.svc.State(ctx, e.user, bad); !errors.Is(err, services.ErrSessionNotFound) {
			t.Errorf("token %q = %v, want ErrNotFound", bad, err)
		}
	}
}

// An admin editing a section's length must not move the clock of a sitting attempt (case 20).
func TestRunningAttemptKeepsItsDeadline(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	before := *e.row(token).SectionDeadlineAt

	e.app.DB.Exec(`UPDATE tryout_sections SET duration_seconds = 60 WHERE id = ?`, e.section(1))

	st, err := e.svc.State(ctx, e.user, token)
	if err != nil || !e.row(token).SectionDeadlineAt.Equal(before) || st.ActiveSection.AllocatedSeconds != 2100 || st.ActiveSection.RemainingSeconds != 2100 {
		t.Errorf("deadline moved: %+v, %v", st.ActiveSection, err)
	}
}

func TestAWholeSittingEndToEnd(t *testing.T) {
	e := newEnv(t)
	token := e.start()

	for section := 1; section <= 3; section++ {
		e.advanceTo(token, section)
		st, err := e.svc.State(ctx, e.user, token)
		if err != nil {
			t.Fatal(err)
		}
		for i, q := range st.Questions {
			if i%2 == 0 {
				if _, err := e.svc.SaveAnswer(ctx, e.user, token, ans(q.ID, e.key(q.ID)), i); err != nil {
					t.Fatalf("section %d answer %d: %v", section, i, err)
				}
			}
		}
	}

	if _, err := e.svc.Finish(ctx, e.user, token, nil); err != nil {
		t.Fatal(err)
	}
	var correct, answered int64
	e.app.DB.Raw(`SELECT count(*) FILTER (WHERE is_correct), count(*) FROM tryout_toefl_itp_answers`).Row().Scan(&correct, &answered)
	if correct != 70 || answered != 70 {
		t.Errorf("correct=%d answered=%d, want 70/70 (every other question of 140)", correct, answered)
	}
}

// A next-section that arrives after the deadline finds the next one already running since that deadline, and
// the answers it carries are too late to count.
func TestNextSectionAfterTheDeadlineLandsInTheNextSection(t *testing.T) {
	e := newEnv(t)
	token := e.start()

	e.app.Clock.Advance(2100*time.Second + 6*time.Second)
	p, err := e.svc.NextSection(ctx, e.user, token, e.section(1), []services.Answer{ans(e.question(1, 0), "A")})
	if err != nil || p.Status != "in_progress" || p.CurrentSection != 2 || p.RemainingSeconds == nil || *p.RemainingSeconds != 1494 {
		t.Fatalf("next-section after the deadline = %+v, %v", p, err)
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_answers`); n != 0 {
		t.Errorf("%d answers saved after the deadline", n)
	}
}
