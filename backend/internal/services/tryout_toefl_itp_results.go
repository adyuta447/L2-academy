package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

// notFinished sends a student who asks for a result mid-test back to the test.
func notFinished(token string) error {
	return &ConflictError{Message: "Finish the test to see your result.", Redirect: sittingURL(token)}
}

type ResultSession struct {
	Token            string `json:"token"`
	Status           string `json:"status"`
	FinishReason     string `json:"finish_reason"`
	StartedAt        string `json:"started_at"`
	CompletedAt      string `json:"completed_at"`
	TotalTimeSeconds int    `json:"total_time_seconds"`
}

// Result is the score page: the stored snapshot plus who and what it belongs to.
type Result struct {
	Tryout  TryoutInfo    `json:"tryout"`
	Session ResultSession `json:"session"`
	// An attempt can have ended without qualifying for export.
	ExportEligible  bool                    `json:"export_eligible"`
	SectionOutcomes []models.SectionOutcome `json:"section_outcomes"`
	Report
}

// Result returns the finished session's score. Like every attempt request it first applies a pending expiry, so a
// student whose last section ran out sees the result straight away.
func (s *TryoutToeflItpService) Result(ctx context.Context, userID uint, token string) (*Result, error) {
	var out *Result

	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		if sess.Status != StatusCompleted {
			return notFinished(sess.Token)
		}

		out = &Result{}
		if err := json.Unmarshal(sess.ScoreReport, &out.Report); err != nil || out.Report.Sections == nil {
			return fmt.Errorf("session %d has no readable score report: %w", sess.ID, err)
		}

		unanswered := 0
		for _, sec := range out.Report.Sections {
			unanswered += sec.Unanswered
		}
		out.ExportEligible = exportEligible(sess.SectionLog, unanswered)
		out.SectionOutcomes = append([]models.SectionOutcome{}, sess.SectionLog...)

		var err error
		if out.Tryout, err = tryoutInfo(ctx, tx, sess.TryoutID); err != nil {
			return err
		}

		out.Session = ResultSession{
			Token: sess.Token, Status: sess.Status, FinishReason: derefOr(sess.FinishReason, ""),
			StartedAt: formatTime(sess.StartedAt), CompletedAt: formatTime(*sess.CompletedAt),
			TotalTimeSeconds: int(sess.CompletedAt.Sub(sess.StartedAt) / time.Second),
		}

		return nil
	})

	return out, err
}

func derefOr(s *string, def string) string {
	if s == nil {
		return def
	}

	return *s
}

type EvaluationOption struct {
	Label          string `json:"label"`
	Text           string `json:"text"`
	IsCorrect      bool   `json:"is_correct"`
	PickCount      int    `json:"pick_count"`
	PickPercentage int    `json:"pick_percentage"`
}

type EvaluationItem struct {
	QuestionID       uint               `json:"question_id"`
	SectionID        uint               `json:"section_id"`
	Number           int                `json:"number"`
	Part             *string            `json:"part"`
	QuestionType     *string            `json:"question_type"`
	StimulusID       *uint              `json:"stimulus_id"`
	Prompt           string             `json:"prompt"`
	Options          []EvaluationOption `json:"options"`
	YourAnswer       *string            `json:"your_answer"`
	CorrectAnswer    string             `json:"correct_answer"`
	IsAnswered       bool               `json:"is_answered"`
	IsCorrect        bool               `json:"is_correct"`
	IsFlagged        bool               `json:"is_flagged"`
	Explanation      *string            `json:"explanation"`
	TimeSpentSeconds int                `json:"time_spent_seconds"`
	PValue           *float64           `json:"p_value"`
}

type EvaluationStimulus struct {
	ID         uint    `json:"id"`
	SectionID  uint    `json:"section_id"`
	Kind       string  `json:"kind"`
	Title      *string `json:"title"`
	Passage    *string `json:"passage"`
	AudioURL   *string `json:"audio_url"`
	Transcript *string `json:"transcript"`
}

// Evaluation is the review page. Unlike during the test it carries keys, explanations and transcripts.
type Evaluation struct {
	Tryout struct {
		ID    uint   `json:"id"`
		Code  string `json:"code"`
		Title string `json:"title"`
	} `json:"tryout"`
	Session struct {
		Token           string `json:"token"`
		TotalScore      *int   `json:"total_score"`
		CorrectCount    int    `json:"correct_count"`
		WrongCount      int    `json:"wrong_count"`
		UnansweredCount int    `json:"unanswered_count"`
		TotalQuestions  int    `json:"total_questions"`
	} `json:"session"`
	Sections []struct {
		ID    uint   `json:"id"`
		Kind  string `json:"kind"`
		Title string `json:"title"`
	} `json:"sections"`
	Stimuli []EvaluationStimulus `json:"stimuli"`
	Items   []EvaluationItem     `json:"items"`
}

// Evaluation returns the review of a finished session with cohort statistics (every completed session of the test).
func (s *TryoutToeflItpService) Evaluation(ctx context.Context, userID uint, token string) (*Evaluation, error) {
	var out *Evaluation

	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		if sess.Status != StatusCompleted {
			return notFinished(sess.Token)
		}

		var err error
		out, err = buildEvaluation(ctx, tx, sess)

		return err
	})

	return out, err
}

func buildEvaluation(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession) (*Evaluation, error) {
	ev := &Evaluation{Stimuli: []EvaluationStimulus{}, Items: []EvaluationItem{}}
	ev.Session.Token, ev.Session.TotalScore = sess.Token, sess.TotalScore

	tryout, err := tryoutInfo(ctx, tx, sess.TryoutID)
	if err != nil {
		return nil, err
	}
	ev.Tryout.ID, ev.Tryout.Code, ev.Tryout.Title = tryout.ID, tryout.Code, tryout.Title

	secs, err := sessionSections(ctx, tx, sess)
	if err != nil {
		return nil, err
	}
	for _, sec := range secs {
		ev.Sections = append(ev.Sections, struct {
			ID    uint   `json:"id"`
			Kind  string `json:"kind"`
			Title string `json:"title"`
		}{sec.ID, sec.Kind, sec.Title})
	}

	stimuli, err := tx.Content.ReviewStimuli(ctx, sess.TryoutID)
	if err != nil {
		return nil, fmt.Errorf("load stimuli: %w", err)
	}
	for _, st := range stimuli {
		v := EvaluationStimulus{ID: st.ID, SectionID: st.SectionID, Kind: st.Kind, Title: st.Title, Passage: st.Passage, Transcript: st.Transcript}
		if st.Kind == "audio" && st.HasAudio {
			u := audioURL(sess.Token, st.ID)
			v.AudioURL = &u
		}

		ev.Stimuli = append(ev.Stimuli, v)
	}

	rows, err := tx.TryoutToeflItp.ReviewRows(ctx, sess.ID, sess.TryoutID)
	if err != nil {
		return nil, fmt.Errorf("load questions: %w", err)
	}

	completed, stats, err := itemStats(ctx, tx, sess.TryoutID)
	if err != nil {
		return nil, err
	}
	statOf := make(map[uint]ItemStat, len(stats))
	for _, st := range stats {
		statOf[st.QuestionID] = st
	}

	for _, r := range rows {
		st := statOf[r.QuestionID]
		picks := map[string]int{"A": st.Picks.A, "B": st.Picks.B, "C": st.Picks.C, "D": st.Picks.D}
		texts := map[string]string{"A": r.OptionA, "B": r.OptionB, "C": r.OptionC, "D": r.OptionD}

		item := EvaluationItem{
			QuestionID: r.QuestionID, SectionID: r.SectionID, Number: st.Number, Part: r.Part, QuestionType: r.QuestionType,
			StimulusID: r.StimulusID, Prompt: r.Prompt, YourAnswer: r.Selected, CorrectAnswer: r.AnswerKey,
			IsAnswered: r.Selected != nil, IsCorrect: r.Selected != nil && *r.Selected == r.AnswerKey, IsFlagged: r.IsFlagged,
			Explanation: r.Explanation, TimeSpentSeconds: r.TimeSpentSeconds, PValue: st.PValue,
		}
		for _, label := range []string{"A", "B", "C", "D"} {
			opt := EvaluationOption{Label: label, Text: texts[label], IsCorrect: label == r.AnswerKey, PickCount: picks[label]}
			if completed > 0 {
				opt.PickPercentage = int(math.Round(float64(picks[label]) * 100 / float64(completed)))
			}

			item.Options = append(item.Options, opt)
		}

		switch {
		case item.IsCorrect:
			ev.Session.CorrectCount++
		case item.IsAnswered:
			ev.Session.WrongCount++
		default:
			ev.Session.UnansweredCount++
		}

		ev.Items = append(ev.Items, item)
	}
	ev.Session.TotalQuestions = len(rows)

	return ev, nil
}

// HistorySection is one section's score in the history list.
type HistorySection struct {
	Kind        string `json:"kind"`
	Title       string `json:"title"`
	ScaledScore int    `json:"scaled_score"`
	Correct     int    `json:"correct"`
	Total       int    `json:"total"`
}

// HistoryItem is one finished attempt in the history list.
type HistoryItem struct {
	ID     uint   `json:"id"`
	Token  string `json:"token"`
	Tryout struct {
		ID    uint   `json:"id"`
		Code  string `json:"code"`
		Title string `json:"title"`
	} `json:"tryout"`
	TotalScore      int              `json:"total_score"`
	CefrLevel       string           `json:"cefr_level"`
	Sections        []HistorySection `json:"sections"`
	CorrectCount    int              `json:"correct_count"`
	WrongCount      int              `json:"wrong_count"`
	UnansweredCount int              `json:"unanswered_count"`
	TotalQuestions  int              `json:"total_questions"`
	Accuracy        float64          `json:"accuracy"`
	FinishReason    string           `json:"finish_reason"`
	CompletedAt     string           `json:"completed_at"`
}

// History returns one page of the user's finished attempts, newest first, and how many there are in all.
func (s *TryoutToeflItpService) History(ctx context.Context, userID uint, page, perPage int) ([]HistoryItem, int64, error) {
	total, err := s.Store.TryoutToeflItp.CountHistory(ctx, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("count: %w", err)
	}

	rows, err := s.Store.TryoutToeflItp.History(ctx, userID, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("list: %w", err)
	}

	items := make([]HistoryItem, 0, len(rows))
	for _, r := range rows {
		var report Report
		if err := json.Unmarshal(r.ScoreReport, &report); err != nil {
			return nil, 0, fmt.Errorf("decode score report: %w", err)
		}

		item := HistoryItem{
			ID: r.ID, Token: r.Token, TotalScore: r.TotalScore, CefrLevel: r.CefrLevel,
			Sections: make([]HistorySection, len(report.Sections)), FinishReason: r.FinishReason, CompletedAt: formatTime(r.CompletedAt),
		}
		item.Tryout.ID, item.Tryout.Code, item.Tryout.Title = r.TryoutID, r.Code, r.Title
		for i, sec := range report.Sections {
			item.Sections[i] = HistorySection{Kind: sec.Kind, Title: sec.Title, ScaledScore: sec.ScaledScore, Correct: sec.Correct, Total: sec.TotalQuestions}
			item.CorrectCount += sec.Correct
			item.WrongCount += sec.Wrong
			item.UnansweredCount += sec.Unanswered
			item.TotalQuestions += sec.TotalQuestions
		}
		item.Accuracy = Percent(item.CorrectCount, item.TotalQuestions)

		items = append(items, item)
	}

	return items, total, nil
}
