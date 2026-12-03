package services

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

// The payloads below are what a student sees while sitting the test. They are built from explicit column
// lists and never carry answer_key, explanation, transcript or is_correct (PLAN §5.4).

type TryoutInfo struct {
	ID          uint    `json:"id"`
	Code        string  `json:"code"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
}

type SessionInfo struct {
	Token                string `json:"token"`
	Status               string `json:"status"`
	CurrentSection       int    `json:"current_section"`
	TotalSections        int    `json:"total_sections"`
	CurrentQuestionIndex int    `json:"current_question_index"`
	Strikes              int    `json:"strikes"`
	MaxStrikes           int    `json:"max_strikes"`
}

type ActiveSection struct {
	ID               uint    `json:"id"`
	Kind             string  `json:"kind"`
	Title            string  `json:"title"`
	Position         int     `json:"position"`
	DurationMinutes  float64 `json:"duration_minutes"`
	AllocatedSeconds int     `json:"allocated_seconds"`
	RemainingSeconds int     `json:"remaining_seconds"`
	DeadlineAt       string  `json:"deadline_at"`
}

type NextSection struct {
	ID              uint    `json:"id"`
	Kind            string  `json:"kind"`
	Title           string  `json:"title"`
	Position        int     `json:"position"`
	DurationMinutes float64 `json:"duration_minutes"`
	QuestionCount   int     `json:"question_count"`
}

type SectionStep struct {
	ID       uint   `json:"id"`
	Kind     string `json:"kind"`
	Title    string `json:"title"`
	Position int    `json:"position"`
	Status   string `json:"status"` // locked | active | upcoming
}

type StimulusView struct {
	ID                   uint    `json:"id"`
	Kind                 string  `json:"kind"`
	Title                *string `json:"title"`
	Passage              *string `json:"passage"`
	AudioURL             *string `json:"audio_url"`
	AudioDurationSeconds *int    `json:"audio_duration_seconds"`
	Played               bool    `json:"played"`
}

type Option struct {
	Label string `json:"label"`
	Text  string `json:"text"`
}

type QuestionView struct {
	ID               uint     `json:"id"`
	Number           int      `json:"number"`
	Part             *string  `json:"part"`
	QuestionType     *string  `json:"question_type"`
	StimulusID       *uint    `json:"stimulus_id"`
	Prompt           string   `json:"prompt"`
	Options          []Option `json:"options"`
	SavedAnswer      *string  `json:"saved_answer"`
	IsFlagged        bool     `json:"is_flagged"`
	TimeSpentSeconds int      `json:"time_spent_seconds"`
}

// State is the whole screen the client needs: it is rebuilt from the database on every GET, so a reload resumes exactly.
type State struct {
	Tryout        TryoutInfo     `json:"tryout"`
	Session       SessionInfo    `json:"session"`
	ActiveSection *ActiveSection `json:"active_section"`
	NextSection   *NextSection   `json:"next_section"`
	BreakSeconds  int            `json:"break_seconds"`
	Sections      []SectionStep  `json:"sections"`
	Stimuli       []StimulusView `json:"stimuli"`
	Questions     []QuestionView `json:"questions"`
}

// Answer is one question's saved state; a nil Answer clears it.
type Answer struct {
	QuestionID       uint
	Answer           *string
	IsFlagged        bool
	TimeSpentSeconds int
}

// Progress is the reply to next-section.
type Progress struct {
	Status           string `json:"status"`
	CurrentSection   int    `json:"current_section"`
	RemainingSeconds *int   `json:"remaining_seconds"`
}

// FinishResult is the reply to finish. TotalScore is null until scoring lands (F7).
type FinishResult struct {
	TotalScore *int   `json:"total_score"`
	Redirect   string `json:"redirect"`
}

// EventInput is a client-reported event.
type EventInput struct {
	Type       string
	StimulusID *uint
	Meta       json.RawMessage
}

// EventResult is the reply to events.
type EventResult struct {
	Strikes    int    `json:"strikes"`
	MaxStrikes int    `json:"max_strikes"`
	Finished   bool   `json:"finished"`
	Redirect   string `json:"redirect,omitempty"`
}

func minutes(seconds int) float64 { return float64(seconds) / 60 }

// State returns the screen for the session; a finished session answers 409 with the result link.
func (s *TryoutToeflItpService) State(ctx context.Context, userID uint, token string) (*State, error) {
	var out *State

	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		if sess.Status == StatusCompleted {
			return finished(sess.Token)
		}

		var err error
		out, err = s.buildState(ctx, tx, sess)

		return err
	})

	return out, err
}

func tryoutInfo(ctx context.Context, store *repositories.Store, id uint) (TryoutInfo, error) {
	t, err := store.Tryouts.Find(ctx, id)
	if err != nil {
		return TryoutInfo{}, fmt.Errorf("load tryout: %w", err)
	}

	return TryoutInfo{ID: t.ID, Code: t.Code, Title: t.Title, Description: t.Description}, nil
}

func (s *TryoutToeflItpService) buildState(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession) (*State, error) {
	tryout, err := tryoutInfo(ctx, tx, sess.TryoutID)
	if err != nil {
		return nil, err
	}

	secs, err := sessionSections(ctx, tx, sess)
	if err != nil {
		return nil, err
	}

	strikes, err := tx.TryoutToeflItp.Strikes(ctx, sess.ID)
	if err != nil {
		return nil, fmt.Errorf("count strikes: %w", err)
	}

	st := &State{
		Tryout: tryout, BreakSeconds: BreakSeconds, Stimuli: []StimulusView{}, Questions: []QuestionView{},
		Session: SessionInfo{
			Token: sess.Token, Status: sess.Status, CurrentSection: sess.CurrentSection, TotalSections: totalSections,
			CurrentQuestionIndex: sess.CurrentQuestionIndex, Strikes: strikes, MaxStrikes: MaxStrikes,
		},
	}

	inProgress := sess.Status == StatusInProgress
	for _, sec := range secs {
		status := "upcoming"
		switch {
		case sec.Position < sess.CurrentSection, sec.Position == sess.CurrentSection && !inProgress:
			status = "locked"
		case sec.Position == sess.CurrentSection:
			status = "active"
		}

		st.Sections = append(st.Sections, SectionStep{ID: sec.ID, Kind: sec.Kind, Title: sec.Title, Position: sec.Position, Status: status})
	}

	if sess.CurrentSection < totalSections {
		next := secs[sess.CurrentSection]

		n, err := tx.Content.CountSectionQuestions(ctx, next.ID)
		if err != nil {
			return nil, fmt.Errorf("count next section questions: %w", err)
		}

		st.NextSection = &NextSection{ID: next.ID, Kind: next.Kind, Title: next.Title, Position: next.Position, DurationMinutes: minutes(next.DurationSeconds), QuestionCount: n}
	}

	if !inProgress {
		return st, nil
	}

	active := secs[sess.CurrentSection-1]
	allocated := active.DurationSeconds
	if sess.SectionStartedAt != nil && sess.SectionDeadlineAt != nil { // the deadline was fixed at section start, whatever an admin edits later
		allocated = int(sess.SectionDeadlineAt.Sub(*sess.SectionStartedAt) / time.Second)
	}

	st.ActiveSection = &ActiveSection{
		ID: active.ID, Kind: active.Kind, Title: active.Title, Position: active.Position, DurationMinutes: minutes(active.DurationSeconds),
		AllocatedSeconds: allocated, RemainingSeconds: s.remaining(sess), DeadlineAt: formatTime(*sess.SectionDeadlineAt),
	}

	if err := loadStimuli(ctx, tx, sess, active.ID, st); err != nil {
		return nil, err
	}

	return st, loadQuestions(ctx, tx, sess, active.ID, st)
}

func loadStimuli(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, sectionID uint, st *State) error {
	rows, err := tx.TryoutToeflItp.SittingStimuli(ctx, sess.ID, sectionID)
	if err != nil {
		return fmt.Errorf("load stimuli: %w", err)
	}

	for _, r := range rows {
		v := StimulusView{ID: r.ID, Kind: r.Kind, Title: r.Title, Passage: r.Passage, AudioDurationSeconds: r.AudioDurationSeconds, Played: r.Played}
		if r.Kind == "audio" && r.HasAudio {
			u := audioURL(sess.Token, r.ID)
			v.AudioURL = &u
		}

		st.Stimuli = append(st.Stimuli, v)
	}

	return nil
}

func loadQuestions(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, sectionID uint, st *State) error {
	rows, err := tx.TryoutToeflItp.SittingQuestions(ctx, sess.ID, sectionID)
	if err != nil {
		return fmt.Errorf("load questions: %w", err)
	}

	for i, r := range rows {
		st.Questions = append(st.Questions, QuestionView{
			ID: r.ID, Number: i + 1, Part: r.Part, QuestionType: r.QuestionType, StimulusID: r.StimulusID, Prompt: r.Prompt,
			Options:     []Option{{"A", r.OptionA}, {"B", r.OptionB}, {"C", r.OptionC}, {"D", r.OptionD}},
			SavedAnswer: r.Selected, IsFlagged: r.IsFlagged, TimeSpentSeconds: r.TimeSpentSeconds,
		})
	}

	return nil
}

// upsert saves the full state of one question (R4): the same payload twice leaves the same row.
func (s *TryoutToeflItpService) upsert(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, a Answer) error {
	now := s.Now()

	spent := a.TimeSpentSeconds
	if sess.SectionStartedAt != nil { // a client cannot claim more time than the section has run
		spent = min(spent, int(now.Sub(*sess.SectionStartedAt)/time.Second))
	}

	row := models.TryoutToeflItpAnswer{SessionID: sess.ID, QuestionID: a.QuestionID, Selected: a.Answer, IsFlagged: a.IsFlagged, TimeSpentSeconds: max(spent, 0)}
	if a.Answer != nil {
		row.AnsweredAt = &now
	}

	if err := tx.TryoutToeflItp.SaveAnswer(ctx, &row); err != nil {
		return fmt.Errorf("save answer: %w", err)
	}

	return nil
}

// notAcceptingAnswers explains why a session in this state cannot take an answer, or returns nil.
func notAcceptingAnswers(sess *models.TryoutToeflItpSession) error {
	switch sess.Status {
	case StatusCompleted:
		return finished(sess.Token)
	case StatusSectionBreak:
		return &ConflictError{Message: "The section has ended. Start the next section to continue.", Redirect: sittingURL(sess.Token)}
	}

	return nil
}

// SaveAnswer autosaves one question and returns the seconds left in the section (R3, R4).
func (s *TryoutToeflItpService) SaveAnswer(ctx context.Context, userID uint, token string, a Answer, currentIndex int) (remaining int, err error) {
	var refused error // returned after the commit, so the signal about a late answer is not rolled back with it

	err = s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		secs, err := sessionSections(ctx, tx, sess)
		if err != nil {
			return err
		}

		sectionID, err := tx.Content.QuestionSection(ctx, a.QuestionID, sess.TryoutID)
		if err != nil {
			return fmt.Errorf("find question: %w", err)
		}

		if sess.Status != StatusInProgress || sectionID != secs[sess.CurrentSection-1].ID {
			switch refused = notAcceptingAnswers(sess); {
			case refused != nil:
			case sectionID == 0:
				refused = invalid("question_id", "The selected question id is invalid.")
			case slices.ContainsFunc(sess.SectionLog, func(o models.SectionOutcome) bool { return o.SectionID == sectionID && o.Outcome == ReasonTimeUp }):
				refused = &ConflictError{Message: "The time for that section is over.", Redirect: sittingURL(sess.Token)}
			default:
				refused = &ConflictError{Message: "This question is not in the active section."}
			}

			return s.flagLate(ctx, tx, sess, secs, []Answer{a})
		}

		if err := s.upsert(ctx, tx, sess, a); err != nil {
			return err
		}
		if err := tx.TryoutToeflItp.Update(ctx, sess, map[string]any{"current_question_index": currentIndex}); err != nil {
			return fmt.Errorf("save position: %w", err)
		}

		remaining = s.remaining(sess)

		return nil
	})
	if err == nil {
		err = refused
	}

	return remaining, err
}

// applyBatch saves the answers that belong to the active section and drops the rest (R5, R6).
func (s *TryoutToeflItpService) applyBatch(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, secs []models.TryoutSection, answers []Answer) error {
	if sess.Status != StatusInProgress || len(answers) == 0 {
		return nil
	}

	ids := make([]uint, len(answers))
	for i, a := range answers {
		ids[i] = a.QuestionID
	}

	found, err := tx.Content.IDsInSection(ctx, secs[sess.CurrentSection-1].ID, ids)
	if err != nil {
		return fmt.Errorf("check batch answers: %w", err)
	}

	valid := make(map[uint]bool, len(found))
	for _, id := range found {
		valid[id] = true
	}

	for _, a := range answers {
		if valid[a.QuestionID] {
			if err := s.upsert(ctx, tx, sess, a); err != nil {
				return err
			}
		}
	}

	return nil
}

// NextSection moves one step (R5): in_progress -> section_break -> the next section. Which step is decided by
// the section the client says it is leaving, so a repeated or stale call changes nothing.
func (s *TryoutToeflItpService) NextSection(ctx context.Context, userID uint, token string, sectionID uint, answers []Answer) (*Progress, error) {
	var out *Progress

	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		if sess.Status == StatusCompleted {
			return finished(sess.Token)
		}

		secs, err := sessionSections(ctx, tx, sess)
		if err != nil {
			return err
		}

		current := secs[sess.CurrentSection-1]
		switch {
		case sectionID != current.ID: // stale or repeated click: report where the session is
			if err := s.flagLate(ctx, tx, sess, secs, answers); err != nil {
				return err
			}
		case sess.Status == StatusInProgress && sess.CurrentSection == totalSections:
			return &ConflictError{Message: "This is the last section. Finish the test instead."}
		case sess.Status == StatusInProgress:
			if err := s.applyBatch(ctx, tx, sess, secs, answers); err != nil {
				return err
			}
			now := s.Now()
			log, err := logged(sess, ended(current, ReasonSubmitted, now))
			if err != nil {
				return err
			}
			err = s.set(ctx, tx, sess, map[string]any{
				"status": StatusSectionBreak, "section_deadline_at": now.Add(BreakSeconds * time.Second), "section_log": log,
			})
			if err != nil {
				return err
			}
		default: // section_break: start the next section with a fresh timer
			next, now := secs[sess.CurrentSection], s.Now()
			deadline := now.Add(time.Duration(next.DurationSeconds) * time.Second)

			err := s.set(ctx, tx, sess, map[string]any{
				"status": StatusInProgress, "current_section": sess.CurrentSection + 1, "current_question_index": 0,
				"section_started_at": now, "section_deadline_at": deadline,
			})
			if err != nil {
				return err
			}
		}

		out = &Progress{Status: sess.Status, CurrentSection: sess.CurrentSection}
		if sess.Status == StatusInProgress {
			r := s.remaining(sess)
			out.RemainingSeconds = &r
		}

		return nil
	})

	return out, err
}

// closeSection logs how the running section ends; during a break it was already logged.
func (s *TryoutToeflItpService) closeSection(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, secs []models.TryoutSection, outcome string) error {
	if sess.Status != StatusInProgress {
		return nil
	}
	log, err := logged(sess, ended(secs[sess.CurrentSection-1], outcome, s.Now()))
	if err != nil {
		return err
	}

	return s.set(ctx, tx, sess, map[string]any{"section_log": log})
}

// Finish submits the test (R6). A finished session answers the same way again.
func (s *TryoutToeflItpService) Finish(ctx context.Context, userID uint, token string, answers []Answer) (*FinishResult, error) {
	var out *FinishResult

	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		secs, err := sessionSections(ctx, tx, sess)
		if err != nil {
			return err
		}
		if err := s.flagLate(ctx, tx, sess, secs, answers); err != nil {
			return err
		}

		if sess.Status != StatusCompleted {
			if err := s.applyBatch(ctx, tx, sess, secs, answers); err != nil {
				return err
			}
			if err := s.closeSection(ctx, tx, sess, secs, ReasonSubmitted); err != nil {
				return err
			}
			if err := s.finalize(ctx, tx, sess, ReasonSubmitted, s.Now()); err != nil {
				return err
			}
		}

		out = &FinishResult{TotalScore: sess.TotalScore, Redirect: resultURL(sess.Token)}

		return nil
	})

	return out, err
}

// RecordEvent logs a client event and applies the anti-cheat and audio rules (R8).
func (s *TryoutToeflItpService) RecordEvent(ctx context.Context, userID uint, token string, in EventInput) (*EventResult, error) {
	var out *EventResult

	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		if sess.Status == StatusCompleted {
			return finished(sess.Token)
		}

		total, err := tx.TryoutToeflItp.CountEvents(ctx, sess.ID, false)
		if err != nil {
			return fmt.Errorf("count events: %w", err)
		}
		if total >= MaxEvents {
			return ErrTooManyEvents
		}

		audio := in.Type == eventAudioPlayed || in.Type == eventAudioEnded
		strike := in.Type == eventVisibility && sess.Status == StatusInProgress

		ev := models.TryoutToeflItpEvent{SessionID: sess.ID, Type: in.Type, Section: sess.CurrentSection, IsStrike: strike, Meta: in.Meta}
		if audio {
			if err := notAcceptingAnswers(sess); err != nil {
				return err
			}
			if in.StimulusID == nil {
				return invalid("stimulus_id", "The stimulus id field is required.")
			}

			secs, err := sessionSections(ctx, tx, sess)
			if err != nil {
				return err
			}

			ok, err := tx.Content.HasStimulus(ctx, *in.StimulusID, secs[sess.CurrentSection-1].ID, "audio")
			if err != nil {
				return fmt.Errorf("check stimulus: %w", err)
			}
			if !ok {
				return invalid("stimulus_id", "The selected stimulus id is invalid.")
			}

			ev.StimulusID = in.StimulusID
		}

		created, err := tx.TryoutToeflItp.CreateEvent(ctx, &ev)
		if err != nil {
			return fmt.Errorf("record event: %w", err)
		}
		if !created {
			return &ConflictError{Message: "This audio has already been played."}
		}

		strikes, err := tx.TryoutToeflItp.Strikes(ctx, sess.ID)
		if err != nil {
			return fmt.Errorf("count strikes: %w", err)
		}

		out = &EventResult{Strikes: strikes, MaxStrikes: MaxStrikes}
		if strike && strikes >= MaxStrikes {
			secs, err := sessionSections(ctx, tx, sess)
			if err != nil {
				return err
			}
			if err := s.closeSection(ctx, tx, sess, secs, ReasonAntiCheat); err != nil {
				return err
			}
			if err := s.finalize(ctx, tx, sess, ReasonAntiCheat, s.Now()); err != nil {
				return err
			}

			out.Finished, out.Redirect = true, resultURL(sess.Token)
		}

		return nil
	})

	return out, err
}

// AudioStimulus returns the storage key of a stimulus the session may play now (R9): the active section's
// while sitting, any of the test's once it is finished.
func (s *TryoutToeflItpService) AudioStimulus(ctx context.Context, userID uint, token string, stimulusID uint) (string, error) {
	var key string

	err := s.withSession(ctx, userID, token, func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
		sectionID, path, err := tx.Content.AudioStimulus(ctx, stimulusID, sess.TryoutID)
		if err != nil {
			return fmt.Errorf("find stimulus: %w", err)
		}
		if sectionID == 0 || path == nil {
			return ErrStimulusNotFound
		}

		if sess.Status != StatusCompleted {
			if err := notAcceptingAnswers(sess); err != nil {
				return err
			}

			secs, err := sessionSections(ctx, tx, sess)
			if err != nil {
				return err
			}
			if sectionID != secs[sess.CurrentSection-1].ID {
				return &ConflictError{Message: "This audio is not in the active section."}
			}
		}

		key = *path

		return nil
	})

	return key, err
}
