//go:build integration

package services_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
)

// play sits and finishes a whole attempt as user, answering the first correct[i] questions of section i+1 correctly.
func (e *env) play(user uint, correct [3]int) string {
	e.t.Helper()

	token, _, err := e.svc.Start(ctx, user, code)
	if err != nil {
		e.t.Fatalf("start: %v", err)
	}

	for position := 1; position <= 3; position++ {
		var qs []struct {
			ID        uint
			AnswerKey string
		}
		e.app.DB.Raw(`SELECT id, answer_key FROM questions WHERE section_id = ? ORDER BY position, id LIMIT ?`, e.section(position), correct[position-1]).Scan(&qs)

		e.app.Clock.Advance(time.Minute)
		for i, q := range qs {
			key := q.AnswerKey
			if _, err := e.svc.SaveAnswer(ctx, user, token, services.Answer{QuestionID: q.ID, Answer: &key, TimeSpentSeconds: 20}, i); err != nil {
				e.t.Fatalf("answer: %v", err)
			}
		}

		if position < 3 {
			for range 2 {
				if _, err := e.svc.NextSection(ctx, user, token, e.section(position), nil); err != nil {
					e.t.Fatal(err)
				}
			}
		}
	}

	if _, err := e.svc.Finish(ctx, user, token, nil); err != nil {
		e.t.Fatal(err)
	}

	return token
}

func TestScoringThePlansDemoAttempt(t *testing.T) {
	e := newEnv(t)
	token := e.play(e.user, [3]int{30, 25, 30})

	s := e.row(token)
	if s.TotalScore == nil || *s.TotalScore != 533 || *s.CefrLevel != "B1" || *s.ListeningScore != 53 || *s.StructureScore != 54 || *s.ReadingScore != 53 {
		t.Fatalf("session = total %v cefr %v scaled %v/%v/%v, want 533 B1 53/54/53", s.TotalScore, s.CefrLevel, s.ListeningScore, s.StructureScore, s.ReadingScore)
	}

	res, err := e.svc.Result(ctx, e.user, token)
	if err != nil {
		t.Fatal(err)
	}

	if res.Score.Total != 533 || res.Score.Cefr != "B1" || res.Score.Min != 310 || res.Score.Max != 677 || !res.Score.IsEstimate {
		t.Errorf("score = %+v", res.Score)
	}
	if !strings.HasSuffix(res.Disclaimer, "Not an ETS score. Score conversion is an estimate.") {
		t.Errorf("disclaimer = %q", res.Disclaimer)
	}

	want := []struct {
		kind                                           string
		correct, wrong, unanswered, total, scaled, max int
		cefr                                           string
	}{
		{"listening", 30, 0, 20, 50, 53, 68, "B1"},
		{"structure", 25, 0, 15, 40, 54, 68, "B2"},
		{"reading", 30, 0, 20, 50, 53, 67, "B1"}, // 53 is below Reading's B2 cut of 55
	}
	for i, w := range want {
		got := res.Sections[i]
		if got.Kind != w.kind || got.Correct != w.correct || got.Wrong != w.wrong || got.Unanswered != w.unanswered || got.TotalQuestions != w.total ||
			got.ScaledScore != w.scaled || got.Min != 31 || got.Max != w.max || got.Cefr != w.cefr || got.TimeSpentSeconds != w.correct*20 {
			t.Errorf("section %d = %+v, want %+v", i, got, w)
		}
	}

	// 30 questions: all of Part A (30), none of B or C. Structure: the first 15 are "structure", then 10 written expression.
	byKey := map[string]services.BreakdownRow{}
	for _, b := range res.Breakdown {
		byKey[b.Section+"/"+b.Key] = b
	}
	for key, w := range map[string][2]int{"listening/A": {30, 30}, "listening/B": {0, 8}, "listening/C": {0, 12}, "structure/structure": {15, 15}, "structure/written_expression": {10, 25}} {
		if b := byKey[key]; b.Correct != w[0] || b.Total != w[1] || b.Group != "part" {
			t.Errorf("breakdown %s = %+v, want %d of %d", key, b, w[0], w[1])
		}
	}
	if b := byKey["reading/main_idea"]; b.Group != "question_type" || b.Total != 5 {
		t.Errorf("reading breakdown = %+v", b)
	}
	if b := byKey["structure/written_expression"]; b.Accuracy != 40 {
		t.Errorf("accuracy = %v, want 40", b.Accuracy)
	}
	if len(res.Breakdown) != 3+2+5 {
		t.Errorf("%d breakdown rows, want 10", len(res.Breakdown))
	}

	if res.Session.Status != "completed" || res.Session.FinishReason != "submitted" || res.Session.TotalTimeSeconds < 180 || res.Tryout.Code != code {
		t.Errorf("session/tryout = %+v / %+v", res.Session, res.Tryout)
	}
}

// A finished attempt keeps the score it was given when an admin later edits the table (A-11).
func TestScoreIsASnapshot(t *testing.T) {
	e := newEnv(t)
	first := e.play(e.user, [3]int{30, 25, 30})

	e.app.DB.Exec(`UPDATE score_conversions SET scaled_score = 68, is_estimate = false WHERE section_kind = 'listening' AND correct_count = 30`)

	res, err := e.svc.Result(ctx, e.user, first)
	if err != nil || res.Score.Total != 533 || res.Sections[0].ScaledScore != 53 || !res.Score.IsEstimate {
		t.Errorf("result after the table changed = %+v, %v", res.Score, err)
	}

	// An attempt finished afterwards uses the new table.
	second := e.play(e.userID(otherEmail), [3]int{30, 25, 30})
	if got := e.row(second); *got.ListeningScore != 68 {
		t.Errorf("a later attempt scored listening %d, want the edited 68", *got.ListeningScore)
	}
}

func TestFinishFailsAndRollsBackWhenTheTableIsIncomplete(t *testing.T) {
	e := newEnv(t)
	token := e.start()
	q := e.question(1, 0)
	if _, err := e.svc.SaveAnswer(ctx, e.user, token, ans(q, e.key(q)), 0); err != nil {
		t.Fatal(err)
	}

	e.app.DB.Exec(`DELETE FROM score_conversions WHERE section_kind = 'structure' AND correct_count = 0`)
	_, err := e.svc.Finish(ctx, e.user, token, []services.Answer{ans(e.question(1, 1), "A")})
	if err == nil || !strings.Contains(err.Error(), "score conversion table incomplete") {
		t.Fatalf("finish with a hole in the table = %v", err)
	}
	var c *services.ConflictError
	if errors.As(err, &c) {
		t.Fatal("an incomplete table is a server problem, not a conflict")
	}

	s := e.row(token)
	if s.Status != "in_progress" || s.TotalScore != nil || s.CompletedAt != nil {
		t.Errorf("a failed finish left the session at %s / %v", s.Status, s.TotalScore)
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_answers`); n != 1 {
		t.Errorf("%d answers, want only the earlier autosave (the batch rolled back)", n)
	}
	if n := e.count(`SELECT count(*) FROM tryout_toefl_itp_answers WHERE is_correct IS NOT NULL`); n != 0 {
		t.Error("a rolled back finish left graded answers")
	}

	// Once the table is repaired the same student can finish.
	e.app.DB.Create(&models.ScoreConversion{SectionKind: "structure", CorrectCount: 0, ScaledScore: 31, IsEstimate: true})
	if res, err := e.svc.Finish(ctx, e.user, token, nil); err != nil || res.TotalScore == nil {
		t.Errorf("finish after the repair = %+v, %v", res, err)
	}
}

func TestEveryWayOfFinishingScores(t *testing.T) {
	e := newEnv(t)
	hasScore := func(token, reason string) {
		t.Helper()
		s := e.row(token)
		if s.Status != "completed" || s.FinishReason == nil || *s.FinishReason != reason || s.TotalScore == nil || *s.TotalScore != 310 || *s.CefrLevel != "A1" {
			t.Errorf("%s: %s %v total %v cefr %v, want a scored 310 / A1", reason, s.Status, s.FinishReason, s.TotalScore, s.CefrLevel)
		}
	}

	timeUp := e.start()
	e.advanceTo(timeUp, 3)
	e.app.Clock.Advance(3300*time.Second + 6*time.Second)
	_, _ = e.svc.State(ctx, e.user, timeUp)
	hasScore(timeUp, "time_up")

	cheat := e.start()
	for range 2 {
		if _, err := e.svc.RecordEvent(ctx, e.user, cheat, services.EventInput{Type: "visibility_hidden"}); err != nil {
			t.Fatal(err)
		}
	}
	hasScore(cheat, "anti_cheat")

	// A blank test scores the floor, and a result is available without anyone calling finish.
	res, err := e.svc.Result(ctx, e.user, timeUp)
	if err != nil || res.Score.Total != 310 || res.Session.FinishReason != "time_up" {
		t.Errorf("result = %+v, %v", res, err)
	}
}

func TestResultAndEvaluationWaitForTheFinish(t *testing.T) {
	e := newEnv(t)
	token := e.start()

	for name, call := range map[string]func() error{
		"result":     func() error { _, err := e.svc.Result(ctx, e.user, token); return err },
		"evaluation": func() error { _, err := e.svc.Evaluation(ctx, e.user, token); return err },
	} {
		c := conflict(t, call(), "Finish the test to see your result.")
		if c.Redirect != "/tryout/exam/"+token {
			t.Errorf("%s redirect = %q", name, c.Redirect)
		}
	}

	if _, err := e.svc.Finish(ctx, e.user, token, nil); err != nil {
		t.Fatal(err)
	}
	for name, call := range map[string]func(uint) error{
		"result":     func(u uint) error { _, err := e.svc.Result(ctx, u, token); return err },
		"evaluation": func(u uint) error { _, err := e.svc.Evaluation(ctx, u, token); return err },
	} {
		for _, stranger := range []uint{e.userID(otherEmail), e.userID("admin@l2-academy.test")} {
			if err := call(stranger); !errors.Is(err, services.ErrSessionNotFound) {
				t.Errorf("%s as user %d = %v, want ErrNotFound", name, stranger, err)
			}
		}
	}
}

// Three attempts on the first listening question: A, A and blank (the plan's worked example).
func TestCohortStatistics(t *testing.T) {
	e := newEnv(t)
	q := e.question(1, 0)
	key := e.key(q)

	users := []uint{e.user, e.userID(otherEmail), e.userID("admin@l2-academy.test")}
	var tokens []string
	for i, u := range users {
		token, _, err := e.svc.Start(ctx, u, code)
		if err != nil {
			t.Fatal(err)
		}
		if i < 2 {
			if _, err := e.svc.SaveAnswer(ctx, u, token, ans(q, "A"), 0); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := e.svc.Finish(ctx, u, token, nil); err != nil {
			t.Fatal(err)
		}

		tokens = append(tokens, token)
	}

	completed, items, err := e.svc.ItemStats(ctx, e.tid)
	if err != nil || completed != 3 || len(items) != 140 {
		t.Fatalf("completed=%d items=%d err=%v", completed, len(items), err)
	}

	first := items[0]
	if first.QuestionID != q || first.Number != 1 || first.SectionKind != "listening" || first.AnswerKey != key || first.Picks != (services.Picks{A: 2, Blank: 1}) {
		t.Errorf("first item = %+v", first)
	}
	wantP := 0.0
	if key == "A" {
		wantP = math.Round(2.0/3.0*1000) / 1000
	}
	if first.PValue == nil || *first.PValue != wantP {
		t.Errorf("p_value = %v, want %v", first.PValue, wantP)
	}
	if items[50].Number != 1 || items[50].SectionKind != "structure" || items[139].Number != 50 {
		t.Errorf("numbering restarts per section: %d %s %d", items[50].Number, items[50].SectionKind, items[139].Number)
	}
	if blank := items[1].Picks; blank != (services.Picks{Blank: 3}) {
		t.Errorf("an unanswered question = %+v, want blank 3", blank)
	}

	ev, err := e.svc.Evaluation(ctx, e.user, tokens[0])
	if err != nil {
		t.Fatal(err)
	}
	it := ev.Items[0]
	if len(ev.Items) != 140 || len(ev.Sections) != 3 || ev.Session.TotalQuestions != 140 || ev.Session.CorrectCount+ev.Session.WrongCount+ev.Session.UnansweredCount != 140 {
		t.Fatalf("evaluation counts: %d items, %+v", len(ev.Items), ev.Session)
	}
	if it.YourAnswer == nil || *it.YourAnswer != "A" || it.CorrectAnswer != key || !it.IsAnswered || it.IsCorrect != (key == "A") || it.Explanation == nil {
		t.Errorf("item = %+v", it)
	}
	for _, o := range it.Options {
		wantCount := map[string]int{"A": 2}[o.Label]
		if o.PickCount != wantCount || o.IsCorrect != (o.Label == key) || o.PickPercentage != map[string]int{"A": 67}[o.Label] {
			t.Errorf("option %+v", o)
		}
	}
	if ev.Stimuli[0].Transcript == nil || ev.Stimuli[0].AudioURL == nil {
		t.Errorf("a finished attempt's review carries transcripts and audio: %+v", ev.Stimuli[0])
	}

	// A student who left the first question blank sees it as unanswered.
	other, err := e.svc.Evaluation(ctx, users[2], tokens[2])
	if err != nil || other.Items[0].YourAnswer != nil || other.Items[0].IsAnswered || other.Items[0].IsCorrect || other.Session.UnansweredCount != 140 {
		t.Errorf("blank review = %+v, %v", other.Items[0], err)
	}
}
