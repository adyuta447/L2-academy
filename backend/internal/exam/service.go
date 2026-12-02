// Package exam runs a student's attempt at a test: the section state machine, autosave, anti-cheat events
// and, when an attempt finishes, scoring. Every mutation happens in one transaction that holds a row lock on
// the session, and time always comes from Service.Now so deadlines are testable without sleeping.
package exam

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/activity"
	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Timing and limits (PLAN §5.3).
const (
	// Grace is how long after a section's deadline answers are still accepted, to absorb network delay.
	Grace = 5 * time.Second
	// BreakSeconds is the pause the client shows between sections; the server does not enforce it (A-05).
	BreakSeconds = 10
	MaxStrikes   = 2
	MaxEvents    = 500
	MaxBatch     = 60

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
)

// ErrNotFound is returned for a session that does not exist or belongs to someone else (R1).
var ErrNotFound = errors.New("exam session not found")

// ErrStimulusNotFound is returned for a stimulus that is not part of the session's test.
var ErrStimulusNotFound = errors.New("stimulus not found")

// ErrTooManyEvents is returned when a session has already logged MaxEvents events (R8).
var ErrTooManyEvents = errors.New("too many events")

// ConflictError is a request that is valid but not allowed in the session's current state (409).
type ConflictError struct{ Message, Redirect string }

func (e *ConflictError) Error() string { return e.Message }

// FieldError is a request that names something that does not exist (422).
type FieldError struct{ Field, Message string }

func (e *FieldError) Error() string { return e.Field + ": " + e.Message }

// Service holds the dependencies of every exam operation.
type Service struct {
	DB       *gorm.DB
	Now      func() time.Time
	Location *time.Location // the zone that decides which calendar day an activity point belongs to
}

var tokenPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func examURL(token string) string   { return "/tryout/exam/" + token }
func resultURL(token string) string { return "/tryout/result/" + token }

func finished(token string) error {
	return &ConflictError{Message: "This test is already finished.", Redirect: resultURL(token)}
}

func isDomain(err error) bool {
	var c *ConflictError
	var f *FieldError

	return errors.As(err, &c) || errors.As(err, &f) || errors.Is(err, ErrTooManyEvents) || errors.Is(err, ErrStimulusNotFound)
}

// withSession runs fn inside a transaction that holds the session row (R1, R2).
//
// The lazy expiry runs first and is committed even when fn then answers 409, which is why fn runs behind a
// savepoint: a refused request rolls back only what fn wrote.
func (s *Service) withSession(ctx context.Context, userID uint, token string, fn func(tx *gorm.DB, sess *models.ExamSession) error) error {
	token = strings.ToLower(token)
	if !tokenPattern.MatchString(token) { // Postgres would reject a malformed uuid with an error, not "no rows"
		return ErrNotFound
	}

	var refused error

	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sess models.ExamSession

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("token = ? AND user_id = ?", token, userID).Take(&sess).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("lock session: %w", err)
		}

		if err := s.expire(tx, &sess); err != nil {
			return err
		}

		if err := tx.SavePoint("request").Error; err != nil {
			return err
		}
		if err := fn(tx, &sess); err != nil {
			if isDomain(err) {
				refused = err
				return tx.RollbackTo("request").Error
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

// expire locks a section whose deadline plus the grace period has passed (R2). A section that is not the last
// becomes a break; the last one finishes the test with the deadline as its completion time.
func (s *Service) expire(tx *gorm.DB, sess *models.ExamSession) error {
	if sess.Status != StatusInProgress || sess.SectionDeadlineAt == nil || !s.Now().After(sess.SectionDeadlineAt.Add(Grace)) {
		return nil
	}

	if sess.CurrentSection < totalSections {
		return s.set(tx, sess, map[string]any{"status": StatusSectionBreak})
	}

	return s.finalize(tx, sess, ReasonTimeUp, *sess.SectionDeadlineAt)
}

// set updates the session row and keeps the in-memory copy in step.
func (s *Service) set(tx *gorm.DB, sess *models.ExamSession, changes map[string]any) error {
	if err := tx.Model(sess).Updates(changes).Error; err != nil {
		return fmt.Errorf("update session: %w", err)
	}

	return tx.First(sess, sess.ID).Error
}

// finalize marks the answers, completes the session and scores it, all inside the caller's transaction.
func (s *Service) finalize(tx *gorm.DB, sess *models.ExamSession, reason string, at time.Time) error {
	err := tx.Exec(`
		UPDATE exam_answers ea SET is_correct = (ea.selected = q.answer_key)
		FROM questions q WHERE q.id = ea.question_id AND ea.session_id = ?`, sess.ID).Error
	if err != nil {
		return fmt.Errorf("mark answers: %w", err)
	}

	if err := s.set(tx, sess, map[string]any{"status": StatusCompleted, "completed_at": at, "finish_reason": reason}); err != nil {
		return err
	}

	if err := s.score(tx, sess); err != nil {
		return err
	}

	return activity.Record(tx, sess.UserID, s.Now(), s.Location)
}

type sectionRow struct {
	ID              uint
	Kind            string
	Position        int
	Title           string
	DurationSeconds int
}

func (s *Service) sections(tx *gorm.DB, tryoutID uint) ([]sectionRow, error) {
	var rows []sectionRow
	err := tx.Model(&models.TryoutSection{}).Where("tryout_id = ?", tryoutID).Order("position").Scan(&rows).Error
	if err == nil && len(rows) != totalSections {
		err = fmt.Errorf("tryout %d has %d sections, want %d", tryoutID, len(rows), totalSections)
	}

	return rows, err
}

// remaining is the whole seconds left in the active section, never negative.
func (s *Service) remaining(sess *models.ExamSession) int {
	if sess.Status != StatusInProgress || sess.SectionDeadlineAt == nil {
		return 0
	}

	d := sess.SectionDeadlineAt.Sub(s.Now())
	if d <= 0 {
		return 0
	}

	return int((d + time.Second - 1) / time.Second)
}

// activeSession finds the user's unfinished session for a tryout.
func activeSession(tx *gorm.DB, userID, tryoutID uint) (*models.ExamSession, error) {
	var sess models.ExamSession

	err := tx.Where("user_id = ? AND tryout_id = ? AND status <> ?", userID, tryoutID, StatusCompleted).Take(&sess).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}

	return &sess, err
}

// Start begins an attempt, or resumes the unfinished one (R10). created reports which.
func (s *Service) Start(ctx context.Context, userID uint, code string) (token string, created bool, err error) {
	db := s.DB.WithContext(ctx)

	var tryout models.Tryout
	err = db.Where("code = ? AND is_active", strings.ToUpper(strings.TrimSpace(code))).Take(&tryout).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, ErrNotFound
	}
	if err != nil {
		return "", false, fmt.Errorf("load tryout: %w", err)
	}

	if active, err := activeSession(db, userID, tryout.ID); err != nil || active != nil {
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

	sections, err := s.sections(db, tryout.ID)
	if err != nil {
		return "", false, err
	}

	deadline := now.Add(time.Duration(sections[0].DurationSeconds) * time.Second)
	sess := models.ExamSession{
		UserID: userID, TryoutID: tryout.ID, Status: StatusInProgress, CurrentSection: 1,
		SectionStartedAt: &now, SectionDeadlineAt: &deadline, StartedAt: now,
	}

	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&sess).Error; err != nil {
			return err
		}

		return activity.Record(tx, userID, now, s.Location)
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) { // two starts raced: the partial unique index let one through
		active, rerr := activeSession(db, userID, tryout.ID)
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
