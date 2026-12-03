//go:build integration

package seed_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/seed"
	"github.com/l2-academy/backend/internal/storage"
	"github.com/l2-academy/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestRunIsIdempotent(t *testing.T) {
	db := testutil.Reset(t)

	for range 2 {
		if err := seed.Run(context.Background(), db, seed.Options{}); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}
	}

	var users []models.User
	if err := db.Order("id").Find(&users).Error; err != nil {
		t.Fatal(err)
	}
	if len(users) != 3 {
		t.Fatalf("users after two runs = %d, want 3", len(users))
	}

	admin := users[0]
	if admin.Email != "admin@l2-academy.test" || !admin.IsAdmin() || admin.EmailVerifiedAt == nil {
		t.Errorf("first user = %+v, want a verified admin@l2-academy.test", admin)
	}
	if !auth.CheckPassword(admin.Password, seed.DevPassword) {
		t.Error("seeded password does not verify")
	}
}

func TestRunSkipsDemoAccountsInProduction(t *testing.T) {
	db := testutil.Reset(t)

	if err := seed.Run(context.Background(), db, seed.Options{Production: true}); err != nil {
		t.Fatal(err)
	}

	var n int64
	if err := db.Model(&models.User{}).Count(&n).Error; err != nil || n != 0 {
		t.Fatalf("users = %d, err = %v, want 0", n, err)
	}
}

func count(t *testing.T, db *gorm.DB, table string) (n int64) {
	t.Helper()

	if err := db.Table(table).Count(&n).Error; err != nil {
		t.Fatal(err)
	}

	return n
}

func TestLearnContentIsSeededOnceAndStaysEditable(t *testing.T) {
	db := testutil.Reset(t)

	for range 2 {
		if err := seed.Run(context.Background(), db, seed.Options{}); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}
	}

	for table, want := range map[string]int64{"lessons": 25, "lesson_quiz_questions": 75, "posts": 2, "access_grants": 1} {
		if got := count(t, db, table); got != want {
			t.Errorf("%s = %d after two runs, want %d", table, got, want)
		}
	}

	var title string
	db.Raw(`SELECT title FROM lessons WHERE id = 304`).Scan(&title)
	if title != "Main idea in short conversations" {
		t.Errorf("lesson 304 = %q", title)
	}

	// Explicit ids must not leave the sequence behind, or the next lesson created by an admin would collide.
	var next int64
	if err := db.Raw(`INSERT INTO lessons (level, position, skill, title, minutes, intro) VALUES ('C1', 9, 'reading', 'New', 5, 'x') RETURNING id`).Scan(&next).Error; err != nil {
		t.Fatalf("insert with the default id: %v", err)
	}
	if next <= 504 {
		t.Errorf("next lesson id = %d, want above the seeded maximum 504", next)
	}

	// Re-seeding restores content but must not wipe a learner's progress or an admin's publishing choice.
	db.Exec(`UPDATE lesson_progress SET watched = '[[0,2]]' WHERE lesson_id = 301`)
	db.Exec(`UPDATE lessons SET published = false WHERE id = 304`)
	if err := seed.Run(context.Background(), db, seed.Options{}); err != nil {
		t.Fatal(err)
	}
	var watched string
	db.Raw(`SELECT watched::text FROM lesson_progress WHERE lesson_id = 301`).Scan(&watched)
	if watched != "[[0, 2]]" {
		t.Errorf("re-seeding overwrote learner progress: watched = %s", watched)
	}
	var published bool
	db.Raw(`SELECT published FROM lessons WHERE id = 304`).Scan(&published)
	if published {
		t.Error("re-seeding republished a material the admin took down")
	}
}

func TestProductionSeedKeepsContentButSkipsTheDemoLearner(t *testing.T) {
	db := testutil.Reset(t)

	if err := seed.Run(context.Background(), db, seed.Options{Production: true}); err != nil {
		t.Fatal(err)
	}

	if got := count(t, db, "lessons"); got != 25 {
		t.Errorf("lessons = %d, want 25 (content is seeded in production)", got)
	}
	if got := count(t, db, "questions"); got != 140 {
		t.Errorf("questions = %d, want 140 (the practice test is content, not a demo account)", got)
	}
	for _, table := range []string{"users", "lesson_progress", "access_grants", "activity_days", "tryout_toefl_itp_sessions", "tryout_toefl_itp_answers"} {
		if got := count(t, db, table); got != 0 {
			t.Errorf("%s = %d in production, want 0", table, got)
		}
	}
}

func newStorage(t *testing.T) *storage.Local {
	t.Helper()

	files, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { files.Close() })

	return files
}

func TestTryoutPackIsSeededOnceWithTheBlueprintCounts(t *testing.T) {
	db := testutil.Reset(t)
	files := newStorage(t)

	for range 2 {
		if err := seed.Run(context.Background(), db, seed.Options{Storage: files}); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}
	}

	for table, want := range map[string]int64{
		"tryouts": 1, "tryout_sections": 3, "stimuli": 40, "questions": 140,
		"score_conversions": 51 + 41 + 51, "cefr_cut_scores": 4,
	} {
		if got := count(t, db, table); got != want {
			t.Errorf("%s = %d after two runs, want %d", table, got, want)
		}
	}

	type row struct {
		Kind, Part string
		N          int
	}
	var rows []row
	db.Raw(`SELECT s.kind, COALESCE(q.part, q.question_type) AS part, count(*) AS n
	        FROM questions q JOIN tryout_sections s ON s.id = q.section_id GROUP BY 1, 2 ORDER BY 1, 2`).Scan(&rows)

	got := map[string]int{}
	for _, r := range rows {
		got[r.Kind+"/"+r.Part] = r.N
	}
	want := map[string]int{
		"listening/A": 30, "listening/B": 8, "listening/C": 12, "structure/structure": 15, "structure/written_expression": 25,
		"reading/main_idea": 5, "reading/detail": 15, "reading/vocabulary": 10, "reading/reference": 10, "reading/inference": 10,
	}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%s = %d, want %d", k, got[k], n)
		}
	}

	var tryout models.Tryout
	db.Take(&tryout)
	if tryout.Code != "ITP-SIM-01" || !tryout.IsActive || tryout.StartAt != nil || tryout.EndAt != nil {
		t.Errorf("tryout = %+v, want active ITP-SIM-01 without a time window", tryout)
	}

	var sections []models.TryoutSection
	db.Order("position").Find(&sections)
	for i, want := range []struct {
		kind string
		secs int
	}{{"listening", 2100}, {"structure", 1500}, {"reading", 3300}} {
		if sections[i].Kind != want.kind || sections[i].DurationSeconds != want.secs || sections[i].Position != i+1 {
			t.Errorf("section %d = %+v, want %s %ds", i+1, sections[i], want.kind, want.secs)
		}
	}
}

func TestSeededQuestionsAreReadyToServe(t *testing.T) {
	db := testutil.Reset(t)
	files := newStorage(t)
	if err := seed.Run(context.Background(), db, seed.Options{Storage: files}); err != nil {
		t.Fatal(err)
	}

	// Positions run 1..n inside each section with no gaps, because the sitting screen navigates by them.
	var broken int64
	db.Raw(`SELECT count(*) FROM (
	          SELECT section_id FROM questions GROUP BY section_id
	          HAVING min(position) <> 1 OR max(position) <> count(*) OR count(DISTINCT position) <> count(*)) t`).Scan(&broken)
	if broken != 0 {
		t.Errorf("%d sections have gaps or duplicates in question positions", broken)
	}

	// Written Expression options are the underlined segments, in order.
	var we models.Question
	db.Where("part = 'written_expression'").Order("position").Take(&we)
	if we.OptionA != "discovery" || we.OptionB != "suggest" || we.AnswerKey != "B" || !strings.Contains(we.Prompt, "[B]suggest[/B]") {
		t.Errorf("first written expression = %+v", we)
	}

	// Every listening stimulus points at the placeholder clip and has a transcript; passages carry text instead.
	var audio, passages, bad int64
	db.Model(&models.Stimulus{}).Where("kind = 'audio' AND audio_path = 'audio/placeholder.wav' AND audio_duration_seconds = 3 AND transcript <> ''").Count(&audio)
	db.Model(&models.Stimulus{}).Where("kind = 'passage' AND passage <> '' AND audio_path IS NULL AND transcript IS NULL").Count(&passages)
	db.Model(&models.Question{}).Where("explanation IS NULL OR explanation = ''").Count(&bad)
	if audio != 35 || passages != 5 || bad != 0 {
		t.Errorf("audio=%d passages=%d questions without explanation=%d, want 35, 5, 0", audio, passages, bad)
	}

	f, err := files.Open("audio/placeholder.wav")
	if err != nil {
		t.Fatalf("placeholder audio was not written: %v", err)
	}
	defer f.Close()
	if info, _ := f.Stat(); info.Size() != 44+3*8000 {
		t.Errorf("placeholder.wav is %d bytes, want %d", info.Size(), 44+3*8000)
	}
}

func TestReseedingKeepsAdminEdits(t *testing.T) {
	db := testutil.Reset(t)
	files := newStorage(t)
	run := func() {
		t.Helper()
		if err := seed.Run(context.Background(), db, seed.Options{Storage: files}); err != nil {
			t.Fatal(err)
		}
	}
	run()

	db.Exec(`UPDATE tryouts SET title = 'Edited by an admin', is_active = false`)
	db.Exec(`UPDATE questions SET prompt = 'Edited prompt' WHERE id = 1`)
	db.Exec(`UPDATE score_conversions SET scaled_score = 60, is_estimate = false WHERE section_kind = 'listening' AND correct_count = 25`)
	db.Exec(`UPDATE cefr_cut_scores SET total_min = 600 WHERE level = 'C1'`)
	if err := files.Delete("audio/placeholder.wav"); err != nil {
		t.Fatal(err)
	}
	run()

	var title, prompt string
	var active bool
	db.Raw(`SELECT title, is_active FROM tryouts`).Row().Scan(&title, &active)
	db.Raw(`SELECT prompt FROM questions WHERE id = 1`).Scan(&prompt)
	var conv models.ScoreConversion
	db.Where("section_kind = 'listening' AND correct_count = 25").Take(&conv)
	var c1 int
	db.Raw(`SELECT total_min FROM cefr_cut_scores WHERE level = 'C1'`).Scan(&c1)

	if title != "Edited by an admin" || active || prompt != "Edited prompt" || conv.ScaledScore != 60 || conv.IsEstimate || c1 != 600 {
		t.Errorf("re-seeding overwrote an admin edit: title=%q active=%v prompt=%q conversion=%+v c1=%d", title, active, prompt, conv, c1)
	}
	if count(t, db, "questions") != 140 {
		t.Errorf("questions = %d after re-seeding, want 140", count(t, db, "questions"))
	}
	if _, err := files.Open("audio/placeholder.wav"); err != nil {
		t.Errorf("a missing placeholder should be rewritten on the next run: %v", err)
	}
}

func TestEstimatedConversionIsSeededFromTheBlueprint(t *testing.T) {
	db := testutil.Reset(t)
	if err := seed.Run(context.Background(), db, seed.Options{}); err != nil {
		t.Fatal(err)
	}

	type agg struct {
		SectionKind string
		N           int
		Lo, Hi      int
		Estimates   int
	}
	var rows []agg
	db.Raw(`SELECT section_kind, count(*) n, min(scaled_score) lo, max(scaled_score) hi, count(*) FILTER (WHERE is_estimate) estimates
	        FROM score_conversions GROUP BY 1 ORDER BY 1`).Scan(&rows)

	want := []agg{{"listening", 51, 31, 68, 51}, {"reading", 51, 31, 67, 51}, {"structure", 41, 31, 68, 41}}
	for i, w := range want {
		if rows[i] != w {
			t.Errorf("%s = %+v, want %+v", w.SectionKind, rows[i], w)
		}
	}
}

// The demo learner arrives with one finished attempt that scores what PLAN F7 says: 53/54/53, 533, B1.
func TestDemoAttemptIsSeededOnceAndScoredByTheRealService(t *testing.T) {
	db := testutil.Reset(t)

	for range 2 {
		if err := seed.Run(context.Background(), db, seed.Options{}); err != nil {
			t.Fatalf("seed.Run: %v", err)
		}
	}

	if got := count(t, db, "tryout_toefl_itp_sessions"); got != 1 {
		t.Fatalf("sessions after two runs = %d, want 1", got)
	}
	if got := count(t, db, "tryout_toefl_itp_answers"); got != 85 {
		t.Errorf("answers = %d, want 30 + 25 + 30", got)
	}

	var s models.TryoutToeflItpSession
	if err := db.Joins("JOIN users u ON u.id = tryout_toefl_itp_sessions.user_id").Where("u.email = ?", "siswa1@l2-academy.test").First(&s).Error; err != nil {
		t.Fatal(err)
	}
	if s.Status != "completed" || *s.FinishReason != "submitted" || *s.TotalScore != 533 || *s.CefrLevel != "B1" ||
		*s.ListeningScore != 53 || *s.StructureScore != 54 || *s.ReadingScore != 53 || s.ScoreReport == nil {
		t.Errorf("demo session = %+v", s)
	}
	if age := time.Since(*s.CompletedAt); age < 47*time.Hour || age > 49*time.Hour {
		t.Errorf("the demo attempt finished %v ago, want about two days", age)
	}

	// An attempt the learner already has is left alone: no second demo session on a re-seed after real use.
	var wrong int64
	db.Raw(`SELECT count(*) FROM tryout_toefl_itp_answers WHERE is_correct IS NOT TRUE`).Scan(&wrong)
	if wrong != 0 {
		t.Errorf("%d demo answers are not correct", wrong)
	}
}
