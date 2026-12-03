package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
)

// Timing and limits (PLAN §5.3).
const (
	// BreakSeconds is the longest pause after a section is submitted; then the next one starts by itself. There is
	// no grace after a deadline: the next section's clock starts at that instant.
	BreakSeconds = 10
	MaxStrikes   = 2
	MaxEvents    = 500

	maxServerEvents = 100
	MaxBatch        = 60

	totalSections = 3
)

// Session statuses and finish reasons.
const (
	StatusInProgress   = "in_progress"
	StatusSectionBreak = "section_break"
	StatusCompleted    = "completed"

	ReasonSubmitted = "submitted"
	ReasonTimeUp    = "time_up"
	ReasonAntiCheat = "anti_cheat"

	eventVisibility  = "visibility_hidden"
	eventAudioPlayed = "audio_play"
	eventAudioEnded  = "audio_ended"

	eventAfterDeadline = "answer_after_deadline"
	eventClosedSection = "answer_closed_section"
)

// ErrSessionNotFound is returned for a session that does not exist or belongs to someone else (R1).
var ErrSessionNotFound error = &NotFoundError{Message: "Exam session not found."}

// ErrStimulusNotFound is returned for a stimulus that is not part of the session's test.
var ErrStimulusNotFound error = &NotFoundError{Message: "Stimulus not found."}

// ErrTooManyEvents is returned when a session has already logged MaxEvents events (R8).
var ErrTooManyEvents = errors.New("too many events")

// TryoutToeflItpService runs a student's attempt at a test: the section state machine, autosave, anti-cheat
// events and, when an attempt finishes, scoring. Every mutation happens in one transaction that holds a row lock
// on the session, and time always comes from Now so deadlines are testable without sleeping.
type TryoutToeflItpService struct {
	Store    *repositories.Store
	Now      func() time.Time
	Location *time.Location // the zone that decides which calendar day an activity point belongs to
}

var tokenPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// These are frontend page paths, not API routes.
func sittingURL(token string) string { return "/tryout/exam/" + token }
func resultURL(token string) string  { return "/tryout/result/" + token }

func audioURL(token string, stimulusID uint) string {
	return fmt.Sprintf("/api/tryout_toefl_itp/%s/stimuli/%d/audio", token, stimulusID)
}

func finished(token string) error {
	return &ConflictError{Message: "This test is already finished.", Redirect: resultURL(token)}
}

// isDomain reports an answer to the client, as opposed to something that broke.
func isDomain(err error) bool {
	var c *ConflictError
	var v ValidationError

	return errors.As(err, &c) || errors.As(err, &v) || errors.Is(err, ErrTooManyEvents) || errors.Is(err, ErrStimulusNotFound)
}

// withSession runs fn inside a transaction that holds the session row (R1, R2).
//
// The lazy expiry runs first and is committed even when fn then answers 409, which is why fn runs behind a
// savepoint: a refused request rolls back only what fn wrote.
func (s *TryoutToeflItpService) withSession(ctx context.Context, userID uint, token string, fn func(tx *repositories.Store, sess *models.TryoutToeflItpSession) error) error {
	token = strings.ToLower(token)
	if !tokenPattern.MatchString(token) { // Postgres would reject a malformed uuid with an error, not "no rows"
		return ErrSessionNotFound
	}

	var refused error

	err := s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		sess, err := tx.TryoutToeflItp.Lock(ctx, token, userID)
		if errors.Is(err, repositories.ErrNotFound) {
			return ErrSessionNotFound
		}
		if err != nil {
			return fmt.Errorf("lock session: %w", err)
		}

		if err := s.expire(ctx, tx, sess); err != nil {
			return err
		}

		if err := tx.SavePoint("request"); err != nil {
			return err
		}
		if err := fn(tx, sess); err != nil {
			if isDomain(err) {
				refused = err
				return tx.RollbackTo("request")
			}

			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	return refused
}

// expire closes every section and break whose time has passed, moving on by the attempt's own schedule; after
// the last section the test finishes with that deadline as its completion time.
func (s *TryoutToeflItpService) expire(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession) error {
	if sess.Status == StatusCompleted || sess.SectionDeadlineAt == nil || !s.Now().After(*sess.SectionDeadlineAt) {
		return nil
	}

	secs, err := sessionSections(ctx, tx, sess)
	if err != nil {
		return err
	}
	durations := make([]int, len(secs))
	for i, sec := range secs {
		durations[i] = sec.DurationSeconds
	}

	clock := sectionClock{Status: sess.Status, Section: sess.CurrentSection, Deadline: *sess.SectionDeadlineAt}
	if sess.SectionStartedAt != nil {
		clock.Started = *sess.SectionStartedAt
	}
	next, closed := advance(clock, durations, s.Now())

	outcomes := make([]models.SectionOutcome, len(closed))
	for i, c := range closed {
		outcomes[i] = ended(secs[c.Section-1], ReasonTimeUp, c.At)
	}
	log, err := logged(sess, outcomes...)
	if err != nil {
		return err
	}

	changes := map[string]any{"current_section": next.Section, "section_log": log}
	if next.Status != StatusCompleted {
		changes["status"], changes["section_started_at"], changes["section_deadline_at"] = next.Status, next.Started, next.Deadline
		if next.Section != sess.CurrentSection {
			changes["current_question_index"] = 0
		}
	}
	if err := s.set(ctx, tx, sess, changes); err != nil {
		return err
	}
	if next.Status == StatusCompleted {
		return s.finalize(ctx, tx, sess, ReasonTimeUp, next.Deadline)
	}

	return nil
}

// set updates the session row and keeps the in-memory copy in step.
func (s *TryoutToeflItpService) set(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, changes map[string]any) error {
	if err := tx.TryoutToeflItp.Update(ctx, sess, changes); err != nil {
		return fmt.Errorf("update session: %w", err)
	}

	return tx.TryoutToeflItp.Reload(ctx, sess)
}

// finalize marks the answers, completes the session and scores it, all inside the caller's transaction.
func (s *TryoutToeflItpService) finalize(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, reason string, at time.Time) error {
	if err := tx.TryoutToeflItp.MarkAnswers(ctx, sess.ID); err != nil {
		return fmt.Errorf("mark answers: %w", err)
	}

	if err := s.set(ctx, tx, sess, map[string]any{"status": StatusCompleted, "completed_at": at, "finish_reason": reason}); err != nil {
		return err
	}

	if err := s.score(ctx, tx, sess); err != nil {
		return err
	}

	return recordActivity(ctx, tx, sess.UserID, at, s.Location)
}

func sectionsOf(ctx context.Context, store *repositories.Store, tryoutID uint) ([]models.TryoutSection, error) {
	rows, err := store.Tryouts.Sections(ctx, tryoutID)
	if err == nil && len(rows) != totalSections {
		err = fmt.Errorf("tryout %d has %d sections, want %d", tryoutID, len(rows), totalSections)
	}

	return rows, err
}

// remaining is the whole seconds left in the active section, never negative.
func (s *TryoutToeflItpService) remaining(sess *models.TryoutToeflItpSession) int {
	if sess.Status != StatusInProgress || sess.SectionDeadlineAt == nil {
		return 0
	}

	d := sess.SectionDeadlineAt.Sub(s.Now())
	if d <= 0 {
		return 0
	}

	return int((d + time.Second - 1) / time.Second)
}

// activeSession finds the user's unfinished session for a tryout, or nil.
func activeSession(ctx context.Context, store *repositories.Store, userID, tryoutID uint) (*models.TryoutToeflItpSession, error) {
	sess, err := store.TryoutToeflItp.Unfinished(ctx, userID, tryoutID)
	if errors.Is(err, repositories.ErrNotFound) {
		return nil, nil
	}

	return sess, err
}

// Start begins an attempt, or resumes the unfinished one (R10). created reports which.
func (s *TryoutToeflItpService) Start(ctx context.Context, userID uint, code string) (token string, created bool, err error) {
	tryout, err := s.Store.Tryouts.FindActiveByCode(ctx, strings.ToUpper(strings.TrimSpace(code)))
	if errors.Is(err, repositories.ErrNotFound) {
		return "", false, ErrSessionNotFound
	}
	if err != nil {
		return "", false, fmt.Errorf("load tryout: %w", err)
	}

	if active, err := activeSession(ctx, s.Store, userID, tryout.ID); err != nil || active != nil {
		if err != nil {
			return "", false, err
		}

		return active.Token, false, nil // a running attempt may be finished after the window closed (A-15)
	}

	now := s.Now()
	if tryout.StartAt != nil && now.Before(*tryout.StartAt) {
		return "", false, &ConflictError{Message: "This test opens on " + tryout.StartAt.In(s.Location).Format("2 January 2006, 15:04 MST") + "."}
	}
	if tryout.EndAt != nil && now.After(*tryout.EndAt) {
		return "", false, &ConflictError{Message: "This test has closed."}
	}

	sections, err := orderedSections(ctx, s.Store, tryout.ID)
	if err != nil {
		return "", false, err
	}
	schedule := make([]models.ScheduledSection, len(sections))
	for i, sec := range sections {
		schedule[i] = models.ScheduledSection{SectionID: sec.ID, DurationSeconds: sec.DurationSeconds}
	}

	deadline := now.Add(time.Duration(sections[0].DurationSeconds) * time.Second)
	sess := models.TryoutToeflItpSession{
		UserID: userID, TryoutID: tryout.ID, Status: StatusInProgress, CurrentSection: 1,
		SectionStartedAt: &now, SectionDeadlineAt: &deadline, StartedAt: now, Schedule: schedule,
	}

	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.TryoutToeflItp.Create(ctx, &sess); err != nil {
			return err
		}

		return recordActivity(ctx, tx, userID, now, s.Location)
	})
	if errors.Is(err, repositories.ErrDuplicate) { // two starts raced: the partial unique index let one through
		active, rerr := activeSession(ctx, s.Store, userID, tryout.ID)
		if rerr != nil || active == nil {
			return "", false, fmt.Errorf("re-read session after a duplicate start: %w", errors.Join(err, rerr))
		}

		return active.Token, false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("create session: %w", err)
	}

	return sess.Token, true, nil
}
