package repositories

import (
	"context"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// TryoutToeflItpRepository reads and writes attempts: sessions, answers, events and the statistics over them.
type TryoutToeflItpRepository struct{ db *gorm.DB }

// ── sessions ───────────────────────────────────────────────────────────────

// Lock returns the user's session and holds the row until the transaction ends, or ErrNotFound.
func (r TryoutToeflItpRepository) Lock(ctx context.Context, token string, userID uint) (*models.TryoutToeflItpSession, error) {
	var sess models.TryoutToeflItpSession
	err := r.db.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("token = ? AND user_id = ?", token, userID).Take(&sess).Error
	if err != nil {
		return nil, err
	}

	return &sess, nil
}

// Unfinished returns the user's running attempt at a package, or ErrNotFound.
func (r TryoutToeflItpRepository) Unfinished(ctx context.Context, userID, tryoutID uint) (*models.TryoutToeflItpSession, error) {
	var sess models.TryoutToeflItpSession
	if err := r.db.WithContext(ctx).Where("user_id = ? AND tryout_id = ? AND status <> 'completed'", userID, tryoutID).Take(&sess).Error; err != nil {
		return nil, err
	}

	return &sess, nil
}

// Create inserts a session; the database generates its token. A second unfinished one is ErrDuplicate.
func (r TryoutToeflItpRepository) Create(ctx context.Context, sess *models.TryoutToeflItpSession) error {
	return r.db.WithContext(ctx).Create(sess).Error
}

// Update writes changes to the session.
func (r TryoutToeflItpRepository) Update(ctx context.Context, sess *models.TryoutToeflItpSession, changes map[string]any) error {
	return r.db.WithContext(ctx).Model(sess).Updates(changes).Error
}

// Reload reads the row again into sess.
func (r TryoutToeflItpRepository) Reload(ctx context.Context, sess *models.TryoutToeflItpSession) error {
	return r.db.WithContext(ctx).First(sess, sess.ID).Error
}

// HasAny reports whether anyone has ever started the package.
func (r TryoutToeflItpRepository) HasAny(ctx context.Context, tryoutID uint) (bool, error) {
	var has bool
	err := r.db.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM tryout_toefl_itp_sessions WHERE tryout_id = ?)`, tryoutID).Scan(&has).Error

	return has, err
}

// ExistingSession is what the catalogue shows about a user's attempt at a package.
type ExistingSession struct {
	TryoutID       uint
	Token          string
	Status         string
	CurrentSection int
	TotalScore     *int
	CefrLevel      *string
}

// Existing maps each package to the user's unfinished session, or failing that the latest finished one.
func (r TryoutToeflItpRepository) Existing(ctx context.Context, userID uint, tryoutIDs []uint) (map[uint]ExistingSession, error) {
	out := map[uint]ExistingSession{}
	if len(tryoutIDs) == 0 {
		return out, nil
	}

	var rows []ExistingSession
	err := r.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (tryout_id) tryout_id, token, status, current_section, total_score, cefr_level
		FROM tryout_toefl_itp_sessions WHERE user_id = ? AND tryout_id IN ?
		ORDER BY tryout_id, (status = 'completed'), completed_at DESC NULLS LAST, id DESC`, userID, tryoutIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		out[row.TryoutID] = row
	}

	return out, nil
}

// CountCompleted counts the finished attempts at a package: its cohort.
func (r TryoutToeflItpRepository) CountCompleted(ctx context.Context, tryoutID uint) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Raw(`SELECT count(*) FROM tryout_toefl_itp_sessions WHERE tryout_id = ? AND status = 'completed'`, tryoutID).Scan(&n).Error

	return n, err
}

// CountCompletedByUser counts the attempts a user has finished.
func (r TryoutToeflItpRepository) CountCompletedByUser(ctx context.Context, userID uint) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.TryoutToeflItpSession{}).Where("user_id = ? AND status = 'completed'", userID).Count(&n).Error

	return n, err
}

// ── history ────────────────────────────────────────────────────────────────

const finishedByUser = `e.user_id = ? AND e.status = 'completed' AND e.score_report IS NOT NULL`

// HistoryRow is one finished attempt with the package it belongs to.
type HistoryRow struct {
	ID           uint
	Token        string
	TryoutID     uint
	Code         string
	Title        string
	TotalScore   int
	CefrLevel    string
	FinishReason string
	CompletedAt  time.Time
	ScoreReport  []byte
}

// CountHistory counts the user's finished attempts.
func (r TryoutToeflItpRepository) CountHistory(ctx context.Context, userID uint) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Raw(`SELECT count(*) FROM tryout_toefl_itp_sessions e WHERE `+finishedByUser, userID).Scan(&n).Error

	return n, err
}

// History returns one page of the user's finished attempts, newest first.
func (r TryoutToeflItpRepository) History(ctx context.Context, userID uint, limit, offset int) ([]HistoryRow, error) {
	var rows []HistoryRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT e.id, e.token, e.tryout_id, t.code, t.title, e.total_score, e.cefr_level, e.finish_reason, e.completed_at, e.score_report
		FROM tryout_toefl_itp_sessions e JOIN tryouts t ON t.id = e.tryout_id
		WHERE `+finishedByUser+` ORDER BY e.completed_at DESC, e.id DESC LIMIT ? OFFSET ?`, userID, limit, offset).Scan(&rows).Error

	return rows, err
}

// ── answers ────────────────────────────────────────────────────────────────

// SaveAnswer inserts or replaces the saved state of one question.
func (r TryoutToeflItpRepository) SaveAnswer(ctx context.Context, row *models.TryoutToeflItpAnswer) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "session_id"}, {Name: "question_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"selected", "is_flagged", "time_spent_seconds", "answered_at", "updated_at"}),
	}).Create(row).Error
}

// MarkAnswers compares every saved answer of the session with its key.
func (r TryoutToeflItpRepository) MarkAnswers(ctx context.Context, sessionID uint) error {
	return r.db.WithContext(ctx).Exec(`
		UPDATE tryout_toefl_itp_answers ea SET is_correct = (ea.selected = q.answer_key)
		FROM questions q WHERE q.id = ea.question_id AND ea.session_id = ?`, sessionID).Error
}

// ── events ─────────────────────────────────────────────────────────────────

// Strikes counts the session's anti-cheat strikes.
func (r TryoutToeflItpRepository) Strikes(ctx context.Context, sessionID uint) (int, error) {
	var n int
	err := r.db.WithContext(ctx).Raw(`SELECT count(*) FROM tryout_toefl_itp_events WHERE session_id = ? AND is_strike`, sessionID).Scan(&n).Error

	return n, err
}

// CountEvents counts the session's events of one origin: observed by the server, or reported by the client.
func (r TryoutToeflItpRepository) CountEvents(ctx context.Context, sessionID uint, server bool) (int64, error) {
	var n int64
	err := r.db.WithContext(ctx).Model(&models.TryoutToeflItpEvent{}).
		Where("session_id = ? AND (type IN ('answer_after_deadline','answer_closed_section')) = ?", sessionID, server).Count(&n).Error

	return n, err
}

// Events lists everything recorded for an attempt at the package, oldest first. ErrNotFound for another's token.
func (r TryoutToeflItpRepository) Events(ctx context.Context, tryoutID uint, token string) ([]models.TryoutToeflItpEvent, error) {
	var sess models.TryoutToeflItpSession
	if err := r.db.WithContext(ctx).Where("token::text = ? AND tryout_id = ?", token, tryoutID).Take(&sess).Error; err != nil {
		return nil, err
	}
	var events []models.TryoutToeflItpEvent
	err := r.db.WithContext(ctx).Where("session_id = ?", sess.ID).Order("created_at, id").Find(&events).Error

	return events, err
}

// Selected maps those of the questions that have a saved answer to it.
func (r TryoutToeflItpRepository) Selected(ctx context.Context, sessionID uint, questionIDs []uint) (map[uint]string, error) {
	var rows []models.TryoutToeflItpAnswer
	if err := r.db.WithContext(ctx).Where("session_id = ? AND question_id IN ? AND selected IS NOT NULL", sessionID, questionIDs).Find(&rows).Error; err != nil {
		return nil, err
	}

	out := make(map[uint]string, len(rows))
	for _, row := range rows {
		out[row.QuestionID] = *row.Selected
	}

	return out, nil
}

// CreateEvent inserts an event and reports false when a unique index refused it. The only one on this table
// is the audio-once index, so false means the audio was already played.
func (r TryoutToeflItpRepository) CreateEvent(ctx context.Context, ev *models.TryoutToeflItpEvent) (bool, error) {
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(ev)

	return res.RowsAffected > 0, res.Error
}

// ── what the student sees while sitting ────────────────────────────────────

// SittingStimulus is a stimulus without its transcript.
type SittingStimulus struct {
	ID                   uint
	Kind                 string
	Title                *string
	Passage              *string
	HasAudio             bool
	AudioDurationSeconds *int
	Played               bool
}

// SittingStimuli lists the stimuli the section's questions use.
func (r TryoutToeflItpRepository) SittingStimuli(ctx context.Context, sessionID, sectionID uint) ([]SittingStimulus, error) {
	var rows []SittingStimulus
	err := r.db.WithContext(ctx).Raw(`
		SELECT s.id, s.kind, s.title, s.passage, s.audio_path IS NOT NULL AS has_audio, s.audio_duration_seconds,
		       EXISTS (SELECT 1 FROM tryout_toefl_itp_events e WHERE e.session_id = ? AND e.stimulus_id = s.id AND e.type = 'audio_play') AS played
		FROM stimuli s
		WHERE s.section_id = ? AND s.id IN (SELECT stimulus_id FROM questions WHERE section_id = ? AND stimulus_id IS NOT NULL)
		ORDER BY s.position, s.id`, sessionID, sectionID, sectionID).Scan(&rows).Error

	return rows, err
}

// SittingQuestion is a question as the student sees it. It deliberately has no answer key or explanation.
type SittingQuestion struct {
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

// SittingQuestions lists the section's questions with the session's saved answers.
func (r TryoutToeflItpRepository) SittingQuestions(ctx context.Context, sessionID, sectionID uint) ([]SittingQuestion, error) {
	var rows []SittingQuestion
	err := r.db.WithContext(ctx).Raw(`
		SELECT q.id, q.stimulus_id, q.part, q.question_type, q.prompt, q.option_a, q.option_b, q.option_c, q.option_d,
		       a.selected, COALESCE(a.is_flagged, false) AS is_flagged, COALESCE(a.time_spent_seconds, 0) AS time_spent_seconds
		FROM questions q LEFT JOIN tryout_toefl_itp_answers a ON a.question_id = q.id AND a.session_id = ?
		WHERE q.section_id = ? ORDER BY q.position, q.id`, sessionID, sectionID).Scan(&rows).Error

	return rows, err
}

// ── scoring, review and statistics ─────────────────────────────────────────

// ScoreRow aggregates a session's answers for one (section, part, question type).
type ScoreRow struct {
	SectionID    uint
	Kind         string
	Position     int
	Title        string
	Part         string
	QuestionType string
	Total        int
	Answered     int
	Correct      int
	TimeSpent    int
}

// ScoreRows is the input of scoring; call it after MarkAnswers.
func (r TryoutToeflItpRepository) ScoreRows(ctx context.Context, sessionID, tryoutID uint) ([]ScoreRow, error) {
	var rows []ScoreRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT s.id AS section_id, s.kind, s.position, s.title, COALESCE(q.part, '') AS part, COALESCE(q.question_type, '') AS question_type,
		       count(*) AS total,
		       count(*) FILTER (WHERE a.selected IS NOT NULL) AS answered,
		       count(*) FILTER (WHERE a.is_correct) AS correct,
		       COALESCE(sum(a.time_spent_seconds), 0) AS time_spent
		FROM questions q
		JOIN tryout_sections s ON s.id = q.section_id
		LEFT JOIN tryout_toefl_itp_answers a ON a.question_id = q.id AND a.session_id = ?
		WHERE s.tryout_id = ?
		GROUP BY s.id, s.kind, s.position, s.title, q.part, q.question_type`, sessionID, tryoutID).Scan(&rows).Error

	return rows, err
}

// ReviewRow is a question with its key and what the session answered.
type ReviewRow struct {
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

// ReviewRows lists every question of the package in test order.
func (r TryoutToeflItpRepository) ReviewRows(ctx context.Context, sessionID, tryoutID uint) ([]ReviewRow, error) {
	var rows []ReviewRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT q.id AS question_id, q.section_id, q.stimulus_id, q.part, q.question_type, q.prompt,
		       q.option_a, q.option_b, q.option_c, q.option_d, q.answer_key, q.explanation,
		       a.selected, COALESCE(a.is_flagged, false) AS is_flagged, COALESCE(a.time_spent_seconds, 0) AS time_spent_seconds
		FROM questions q JOIN tryout_sections s ON s.id = q.section_id
		LEFT JOIN tryout_toefl_itp_answers a ON a.question_id = q.id AND a.session_id = ?
		WHERE s.tryout_id = ? ORDER BY s.position, q.position, q.id`, sessionID, tryoutID).Scan(&rows).Error

	return rows, err
}

// ItemRow counts how the cohort answered one question.
type ItemRow struct {
	QuestionID   uint
	SectionID    uint
	SectionKind  string
	Part         *string
	QuestionType *string
	AnswerKey    string
	A, B, C, D   int
	Correct      int
}

// ItemRows returns every question of the package in display order with the completed sessions' picks.
func (r TryoutToeflItpRepository) ItemRows(ctx context.Context, tryoutID uint) ([]ItemRow, error) {
	var rows []ItemRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT q.id AS question_id, s.id AS section_id, s.kind AS section_kind, q.part, q.question_type, q.answer_key,
		       count(*) FILTER (WHERE a.selected = 'A') AS a, count(*) FILTER (WHERE a.selected = 'B') AS b,
		       count(*) FILTER (WHERE a.selected = 'C') AS c, count(*) FILTER (WHERE a.selected = 'D') AS d,
		       count(*) FILTER (WHERE a.is_correct) AS correct
		FROM questions q
		JOIN tryout_sections s ON s.id = q.section_id
		LEFT JOIN tryout_toefl_itp_answers a ON a.question_id = q.id
		     AND a.session_id IN (SELECT id FROM tryout_toefl_itp_sessions WHERE tryout_id = ? AND status = 'completed')
		WHERE s.tryout_id = ?
		GROUP BY q.id, s.id, s.position, s.kind
		ORDER BY s.position, q.position, q.id`, tryoutID, tryoutID).Scan(&rows).Error

	return rows, err
}

// ── participants ───────────────────────────────────────────────────────────

// ParticipantSummary aggregates every attempt at a package. Averages are nil until someone finishes.
type ParticipantSummary struct {
	Attempts, Completed              int
	AverageTotal, AverageListening   *float64
	AverageStructure, AverageReading *float64
}

// Summary returns the package's attempt counts and average scores.
func (r TryoutToeflItpRepository) Summary(ctx context.Context, tryoutID uint) (ParticipantSummary, error) {
	var s ParticipantSummary
	err := r.db.WithContext(ctx).Raw(`
		SELECT count(*) AS attempts, count(*) FILTER (WHERE status = 'completed') AS completed,
		       round(avg(total_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_total,
		       round(avg(listening_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_listening,
		       round(avg(structure_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_structure,
		       round(avg(reading_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_reading
		FROM tryout_toefl_itp_sessions WHERE tryout_id = ?`, tryoutID).Scan(&s).Error

	return s, err
}

// CefrCounts maps a CEFR level to the number of finished attempts that reached it.
func (r TryoutToeflItpRepository) CefrCounts(ctx context.Context, tryoutID uint) (map[string]int, error) {
	var rows []struct {
		CefrLevel string
		N         int
	}
	err := r.db.WithContext(ctx).Raw(`SELECT cefr_level, count(*) AS n FROM tryout_toefl_itp_sessions WHERE tryout_id = ? AND status = 'completed' AND cefr_level IS NOT NULL GROUP BY 1`, tryoutID).Scan(&rows).Error

	out := make(map[string]int, len(rows))
	for _, row := range rows {
		out[row.CefrLevel] = row.N
	}

	return out, err
}

// Participant is one attempt with the person who made it.
type Participant struct {
	SessionID      uint
	Token          string
	UserID         uint
	Name           string
	Email          string
	Status         string
	StartedAt      time.Time
	CompletedAt    *time.Time
	FinishReason   *string
	TotalScore     *int
	CefrLevel      *string
	ListeningScore *int
	StructureScore *int
	ReadingScore   *int
	Strikes        int
}

// Participants returns one page of attempts, newest first.
func (r TryoutToeflItpRepository) Participants(ctx context.Context, tryoutID uint, limit, offset int) ([]Participant, error) {
	var rows []Participant
	err := r.db.WithContext(ctx).Raw(`
		SELECT e.id AS session_id, e.token, u.id AS user_id, u.name, u.email, e.status, e.started_at, e.completed_at, e.finish_reason,
		       e.total_score, e.cefr_level, e.listening_score, e.structure_score, e.reading_score,
		       (SELECT count(*) FROM tryout_toefl_itp_events v WHERE v.session_id = e.id AND v.is_strike) AS strikes
		FROM tryout_toefl_itp_sessions e JOIN users u ON u.id = e.user_id
		WHERE e.tryout_id = ? ORDER BY e.started_at DESC, e.id DESC LIMIT ? OFFSET ?`, tryoutID, limit, offset).Scan(&rows).Error

	return rows, err
}
