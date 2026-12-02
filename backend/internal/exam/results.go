package exam

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
)

// notFinished sends a student who asks for a result mid-test back to the exam.
func notFinished(token string) error {
	return &ConflictError{Message: "Finish the test to see your result.", Redirect: examURL(token)}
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
	Report
}

// Result returns the finished session's score. Like every exam request it first applies a pending expiry, so a
// student whose last section ran out sees the result straight away.
func (s *Service) Result(ctx context.Context, userID uint, token string) (*Result, error) {
	var out *Result

	err := s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		if sess.Status != StatusCompleted {
			return notFinished(sess.Token)
		}

		out = &Result{}
		if err := json.Unmarshal(sess.ScoreReport, &out.Report); err != nil || out.Report.Sections == nil {
			return fmt.Errorf("session %d has no readable score report: %w", sess.ID, err)
		}

		if err := tx.Model(&models.Tryout{}).Select("id", "code", "title", "description").Where("id = ?", sess.TryoutID).Scan(&out.Tryout).Error; err != nil {
			return fmt.Errorf("load tryout: %w", err)
		}

		out.Session = ResultSession{
			Token: sess.Token, Status: sess.Status, FinishReason: derefOr(sess.FinishReason, ""),
			StartedAt: sess.StartedAt.UTC().Format(time.RFC3339), CompletedAt: sess.CompletedAt.UTC().Format(time.RFC3339),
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
func (s *Service) Evaluation(ctx context.Context, userID uint, token string) (*Evaluation, error) {
	var out *Evaluation

	err := s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		if sess.Status != StatusCompleted {
			return notFinished(sess.Token)
		}

		var err error
		out, err = s.buildEvaluation(tx, sess)

		return err
	})

	return out, err
}

func (s *Service) buildEvaluation(tx *gorm.DB, sess *models.ExamSession) (*Evaluation, error) {
	ev := &Evaluation{Stimuli: []EvaluationStimulus{}, Items: []EvaluationItem{}}
	ev.Session.Token, ev.Session.TotalScore = sess.Token, sess.TotalScore

	if err := tx.Model(&models.Tryout{}).Select("id", "code", "title").Where("id = ?", sess.TryoutID).Scan(&ev.Tryout).Error; err != nil {
		return nil, fmt.Errorf("load tryout: %w", err)
	}

	secs, err := s.sections(tx, sess.TryoutID)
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

	var stimuli []struct {
		ID         uint
		SectionID  uint
		Kind       string
		Title      *string
		Passage    *string
		HasAudio   bool
		Transcript *string
	}
	err = tx.Raw(`
		SELECT st.id, st.section_id, st.kind, st.title, st.passage, st.audio_path IS NOT NULL AS has_audio, st.transcript
		FROM stimuli st JOIN tryout_sections s ON s.id = st.section_id
		WHERE s.tryout_id = ? ORDER BY s.position, st.position, st.id`, sess.TryoutID).Scan(&stimuli).Error
	if err != nil {
		return nil, fmt.Errorf("load stimuli: %w", err)
	}
	for _, st := range stimuli {
		v := EvaluationStimulus{ID: st.ID, SectionID: st.SectionID, Kind: st.Kind, Title: st.Title, Passage: st.Passage, Transcript: st.Transcript}
		if st.Kind == "audio" && st.HasAudio {
			u := fmt.Sprintf("/api/exams/%s/stimuli/%d/audio", sess.Token, st.ID)
			v.AudioURL = &u
		}

		ev.Stimuli = append(ev.Stimuli, v)
	}

	var rows []struct {
		QuestionID       uint
		SectionID        uint
		StimulusID       *uint
		Part             *string
		QuestionType     *string
		Prompt           string
		OptionA          string
		OptionB          string
		OptionC          string
		OptionD          string
		AnswerKey        string
		Explanation      *string
		Selected         *string
		IsFlagged        bool
		TimeSpentSeconds int
	}
	err = tx.Raw(`
		SELECT q.id AS question_id, q.section_id, q.stimulus_id, q.part, q.question_type, q.prompt,
		       q.option_a, q.option_b, q.option_c, q.option_d, q.answer_key, q.explanation,
		       a.selected, COALESCE(a.is_flagged, false) AS is_flagged, COALESCE(a.time_spent_seconds, 0) AS time_spent_seconds
		FROM questions q JOIN tryout_sections s ON s.id = q.section_id
		LEFT JOIN exam_answers a ON a.question_id = q.id AND a.session_id = ?
		WHERE s.tryout_id = ? ORDER BY s.position, q.position, q.id`, sess.ID, sess.TryoutID).Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("load questions: %w", err)
	}

	completed, stats, err := itemStats(tx, sess.TryoutID)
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
