package exam

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The exam payloads below are what a student sees while sitting the test. They are built from explicit column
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

func (s *Service) strikes(tx *gorm.DB, sessionID uint) (int, error) {
	var n int
	err := tx.Raw(`SELECT count(*) FROM exam_events WHERE session_id = ? AND is_strike`, sessionID).Scan(&n).Error

	return n, err
}

// State returns the screen for the session; a finished session answers 409 with the result link.
func (s *Service) State(ctx context.Context, userID uint, token string) (*State, error) {
	var out *State

	err := s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		if sess.Status == StatusCompleted {
			return finished(sess.Token)
		}

		var err error
		out, err = s.buildState(tx, sess)

		return err
	})

	return out, err
}

func (s *Service) buildState(tx *gorm.DB, sess *models.ExamSession) (*State, error) {
	var tryout TryoutInfo
	if err := tx.Model(&models.Tryout{}).Select("id", "code", "title", "description").Where("id = ?", sess.TryoutID).Scan(&tryout).Error; err != nil {
		return nil, fmt.Errorf("load tryout: %w", err)
	}

	secs, err := s.sections(tx, sess.TryoutID)
	if err != nil {
		return nil, err
	}

	strikes, err := s.strikes(tx, sess.ID)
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

		var n int
		if err := tx.Raw(`SELECT count(*) FROM questions WHERE section_id = ?`, next.ID).Scan(&n).Error; err != nil {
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
		AllocatedSeconds: allocated, RemainingSeconds: s.remaining(sess), DeadlineAt: sess.SectionDeadlineAt.UTC().Format(time.RFC3339),
	}

	if err := s.loadStimuli(tx, sess, active, st); err != nil {
		return nil, err
	}

	return st, s.loadQuestions(tx, sess, active, st)
}

func (s *Service) loadStimuli(tx *gorm.DB, sess *models.ExamSession, active sectionRow, st *State) error {
	var rows []struct {
		ID                   uint
		Kind                 string
		Title                *string
		Passage              *string
		HasAudio             bool
		AudioDurationSeconds *int
		Played               bool
	}

	err := tx.Raw(`
		SELECT s.id, s.kind, s.title, s.passage, s.audio_path IS NOT NULL AS has_audio, s.audio_duration_seconds,
		       EXISTS (SELECT 1 FROM exam_events e WHERE e.session_id = ? AND e.stimulus_id = s.id AND e.type = 'audio_play') AS played
		FROM stimuli s
		WHERE s.section_id = ? AND s.id IN (SELECT stimulus_id FROM questions WHERE section_id = ? AND stimulus_id IS NOT NULL)
		ORDER BY s.position, s.id`, sess.ID, active.ID, active.ID).Scan(&rows).Error
	if err != nil {
		return fmt.Errorf("load stimuli: %w", err)
	}

	for _, r := range rows {
		v := StimulusView{ID: r.ID, Kind: r.Kind, Title: r.Title, Passage: r.Passage, AudioDurationSeconds: r.AudioDurationSeconds, Played: r.Played}
		if r.Kind == "audio" && r.HasAudio {
			u := fmt.Sprintf("/api/exams/%s/stimuli/%d/audio", sess.Token, r.ID)
			v.AudioURL = &u
		}

		st.Stimuli = append(st.Stimuli, v)
	}

	return nil
}

func (s *Service) loadQuestions(tx *gorm.DB, sess *models.ExamSession, active sectionRow, st *State) error {
	var rows []struct {
		ID               uint
		StimulusID       *uint
		Part             *string
		QuestionType     *string
		Prompt           string
		OptionA          string
		OptionB          string
		OptionC          string
		OptionD          string
		Selected         *string
		IsFlagged        bool
		TimeSpentSeconds int
	}

	err := tx.Raw(`
		SELECT q.id, q.stimulus_id, q.part, q.question_type, q.prompt, q.option_a, q.option_b, q.option_c, q.option_d,
		       a.selected, COALESCE(a.is_flagged, false) AS is_flagged, COALESCE(a.time_spent_seconds, 0) AS time_spent_seconds
		FROM questions q LEFT JOIN exam_answers a ON a.question_id = q.id AND a.session_id = ?
		WHERE q.section_id = ? ORDER BY q.position, q.id`, sess.ID, active.ID).Scan(&rows).Error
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
func (s *Service) upsert(tx *gorm.DB, sess *models.ExamSession, a Answer) error {
	now := s.Now()

	spent := a.TimeSpentSeconds
	if sess.SectionStartedAt != nil { // a client cannot claim more time than the section has run
		spent = min(spent, int(now.Sub(*sess.SectionStartedAt)/time.Second))
	}

	row := models.ExamAnswer{SessionID: sess.ID, QuestionID: a.QuestionID, Selected: a.Answer, IsFlagged: a.IsFlagged, TimeSpentSeconds: max(spent, 0)}
	if a.Answer != nil {
		row.AnsweredAt = &now
	}

	err := tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "session_id"}, {Name: "question_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"selected", "is_flagged", "time_spent_seconds", "answered_at", "updated_at"}),
	}).Create(&row).Error
	if err != nil {
		return fmt.Errorf("save answer: %w", err)
	}

	return nil
}

// notAcceptingAnswers explains why a session in this state cannot take an answer, or returns nil.
func notAcceptingAnswers(sess *models.ExamSession) error {
	switch sess.Status {
	case StatusCompleted:
		return finished(sess.Token)
	case StatusSectionBreak:
		return &ConflictError{Message: "The section has ended. Start the next section to continue.", Redirect: examURL(sess.Token)}
	}

	return nil
}

// SaveAnswer autosaves one question and returns the seconds left in the section (R3, R4).
func (s *Service) SaveAnswer(ctx context.Context, userID uint, token string, a Answer, currentIndex int) (remaining int, err error) {
	err = s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		if err := notAcceptingAnswers(sess); err != nil {
			return err
		}

		secs, err := s.sections(tx, sess.TryoutID)
		if err != nil {
			return err
		}

		var sectionID uint
		err = tx.Raw(`SELECT q.section_id FROM questions q JOIN tryout_sections ts ON ts.id = q.section_id WHERE q.id = ? AND ts.tryout_id = ?`, a.QuestionID, sess.TryoutID).Scan(&sectionID).Error
		if err != nil {
			return fmt.Errorf("find question: %w", err)
		}

		switch {
		case sectionID == 0:
			return &FieldError{Field: "question_id", Message: "The selected question id is invalid."}
		case sectionID != secs[sess.CurrentSection-1].ID:
			return &ConflictError{Message: "This question is not in the active section."}
		}

		if err := s.upsert(tx, sess, a); err != nil {
			return err
		}
		if err := tx.Model(sess).Update("current_question_index", currentIndex).Error; err != nil {
			return fmt.Errorf("save position: %w", err)
		}

		remaining = s.remaining(sess)

		return nil
	})

	return remaining, err
}

// applyBatch saves the answers that belong to the active section and drops the rest (R5, R6).
func (s *Service) applyBatch(tx *gorm.DB, sess *models.ExamSession, secs []sectionRow, answers []Answer) error {
	if sess.Status != StatusInProgress || len(answers) == 0 {
		return nil
	}

	ids := make([]uint, len(answers))
	for i, a := range answers {
		ids[i] = a.QuestionID
	}

	var found []uint
	if err := tx.Raw(`SELECT id FROM questions WHERE section_id = ? AND id IN ?`, secs[sess.CurrentSection-1].ID, ids).Scan(&found).Error; err != nil {
		return fmt.Errorf("check batch answers: %w", err)
	}

	valid := make(map[uint]bool, len(found))
	for _, id := range found {
		valid[id] = true
	}

	for _, a := range answers {
		if valid[a.QuestionID] {
			if err := s.upsert(tx, sess, a); err != nil {
				return err
			}
		}
	}

	return nil
}

// NextSection moves one step (R5): in_progress -> section_break -> the next section. Which step is decided by
// the section the client says it is leaving, so a repeated or stale call changes nothing.
func (s *Service) NextSection(ctx context.Context, userID uint, token string, sectionID uint, answers []Answer) (*Progress, error) {
	var out *Progress

	err := s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		if sess.Status == StatusCompleted {
			return finished(sess.Token)
		}

		secs, err := s.sections(tx, sess.TryoutID)
		if err != nil {
			return err
		}

		current := secs[sess.CurrentSection-1]
		switch {
		case sectionID != current.ID: // stale or repeated click: report where the session is
		case sess.Status == StatusInProgress && sess.CurrentSection == totalSections:
			return &ConflictError{Message: "This is the last section. Finish the test instead."}
		case sess.Status == StatusInProgress:
			if err := s.applyBatch(tx, sess, secs, answers); err != nil {
				return err
			}
			if err := s.set(tx, sess, map[string]any{"status": StatusSectionBreak}); err != nil {
				return err
			}
		default: // section_break: start the next section with a fresh timer
			next, now := secs[sess.CurrentSection], s.Now()
			deadline := now.Add(time.Duration(next.DurationSeconds) * time.Second)

			err := s.set(tx, sess, map[string]any{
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

// Finish submits the test (R6). A finished session answers the same way again.
func (s *Service) Finish(ctx context.Context, userID uint, token string, answers []Answer) (*FinishResult, error) {
	var out *FinishResult

	err := s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		if sess.Status != StatusCompleted {
			secs, err := s.sections(tx, sess.TryoutID)
			if err != nil {
				return err
			}
			if err := s.applyBatch(tx, sess, secs, answers); err != nil {
				return err
			}
			if err := s.finalize(tx, sess, ReasonSubmitted, s.Now()); err != nil {
				return err
			}
		}

		out = &FinishResult{TotalScore: sess.TotalScore, Redirect: resultURL(sess.Token)}

		return nil
	})

	return out, err
}

// RecordEvent logs a client event and applies the anti-cheat and audio rules (R8).
func (s *Service) RecordEvent(ctx context.Context, userID uint, token string, in EventInput) (*EventResult, error) {
	var out *EventResult

	err := s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		if sess.Status == StatusCompleted {
			return finished(sess.Token)
		}

		var total int64
		if err := tx.Model(&models.ExamEvent{}).Where("session_id = ?", sess.ID).Count(&total).Error; err != nil {
			return fmt.Errorf("count events: %w", err)
		}
		if total >= MaxEvents {
			return ErrTooManyEvents
		}

		audio := in.Type == eventAudioPlayed || in.Type == eventAudioEnded
		strike := in.Type == eventVisibility && sess.Status == StatusInProgress

		ev := models.ExamEvent{SessionID: sess.ID, Type: in.Type, Section: sess.CurrentSection, IsStrike: strike, Meta: in.Meta}
		if audio {
			if err := notAcceptingAnswers(sess); err != nil {
				return err
			}
			if in.StimulusID == nil {
				return &FieldError{Field: "stimulus_id", Message: "The stimulus id field is required."}
			}

			secs, err := s.sections(tx, sess.TryoutID)
			if err != nil {
				return err
			}

			var n int64
			err = tx.Model(&models.Stimulus{}).Where("id = ? AND section_id = ? AND kind = 'audio'", *in.StimulusID, secs[sess.CurrentSection-1].ID).Count(&n).Error
			if err != nil {
				return fmt.Errorf("check stimulus: %w", err)
			}
			if n == 0 {
				return &FieldError{Field: "stimulus_id", Message: "The selected stimulus id is invalid."}
			}

			ev.StimulusID = in.StimulusID
		}

		// The only unique index on events is exam_events_audio_once_idx, so "nothing inserted" means a replayed audio.
		res := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&ev)
		if res.Error != nil {
			return fmt.Errorf("record event: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return &ConflictError{Message: "This audio has already been played."}
		}

		strikes, err := s.strikes(tx, sess.ID)
		if err != nil {
			return fmt.Errorf("count strikes: %w", err)
		}

		out = &EventResult{Strikes: strikes, MaxStrikes: MaxStrikes}
		if strike && strikes >= MaxStrikes {
			if err := s.finalize(tx, sess, ReasonAntiCheat, s.Now()); err != nil {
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
func (s *Service) AudioStimulus(ctx context.Context, userID uint, token string, stimulusID uint) (string, error) {
	var key string

	err := s.withSession(ctx, userID, token, func(tx *gorm.DB, sess *models.ExamSession) error {
		var row struct {
			SectionID uint
			AudioPath *string
		}

		err := tx.Raw(`
			SELECT s.section_id, s.audio_path FROM stimuli s JOIN tryout_sections ts ON ts.id = s.section_id
			WHERE s.id = ? AND ts.tryout_id = ? AND s.kind = 'audio'`, stimulusID, sess.TryoutID).Scan(&row).Error
		if err != nil {
			return fmt.Errorf("find stimulus: %w", err)
		}
		if row.SectionID == 0 || row.AudioPath == nil {
			return ErrStimulusNotFound
		}

		if sess.Status != StatusCompleted {
			if err := notAcceptingAnswers(sess); err != nil {
				return err
			}

			secs, err := s.sections(tx, sess.TryoutID)
			if err != nil {
				return err
			}
			if row.SectionID != secs[sess.CurrentSection-1].ID {
				return &ConflictError{Message: "This audio is not in the active section."}
			}
		}

		key = *row.AudioPath

		return nil
	})

	return key, err
}
