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

// sectionClock is where an attempt stands in time.
type sectionClock struct {
	Status   string
	Section  int // 1-based position in the attempt's schedule
	Started  time.Time
	Deadline time.Time // of the running section, or of the break after the one just left
}

// ranOut is a section closed by its deadline.
type ranOut struct {
	Section int
	At      time.Time
}

// advance applies every deadline that has passed. Whatever follows starts at the instant its predecessor closed,
// not at now, so requests that arrive late never move the schedule.
func advance(c sectionClock, durations []int, now time.Time) (sectionClock, []ranOut) {
	var closed []ranOut
	for c.Status != StatusCompleted && now.After(c.Deadline) {
		if c.Status == StatusInProgress {
			closed = append(closed, ranOut{c.Section, c.Deadline})
			if c.Section == len(durations) {
				c.Status = StatusCompleted
				break
			}
		}
		c.Status, c.Section, c.Started = StatusInProgress, c.Section+1, c.Deadline
		c.Deadline = c.Started.Add(time.Duration(durations[c.Section-1]) * time.Second)
	}

	return c, closed
}

// orderedSections returns the sections as an attempt started now would take them: in the package's configured
// order, with Position renumbered to match.
func orderedSections(ctx context.Context, store *repositories.Store, tryoutID uint) ([]models.TryoutSection, error) {
	secs, err := sectionsOf(ctx, store, tryoutID)
	if err != nil {
		return nil, err
	}
	tryout, err := store.Tryouts.Find(ctx, tryoutID)
	if err != nil {
		return nil, fmt.Errorf("load tryout: %w", err)
	}
	if len(tryout.SectionOrder) == totalSections {
		slices.SortStableFunc(secs, func(a, b models.TryoutSection) int {
			return slices.Index(tryout.SectionOrder, a.Kind) - slices.Index(tryout.SectionOrder, b.Kind)
		})
		for i := range secs {
			secs[i].Position = i + 1
		}
	}

	return secs, nil
}

// sessionSections returns the sections in the order and with the durations fixed when the attempt started.
func sessionSections(ctx context.Context, store *repositories.Store, sess *models.TryoutToeflItpSession) ([]models.TryoutSection, error) {
	secs, err := sectionsOf(ctx, store, sess.TryoutID)
	if err != nil || len(sess.Schedule) != totalSections { // attempts from before the schedule was stored
		return secs, err
	}

	out := make([]models.TryoutSection, totalSections)
	for i, planned := range sess.Schedule {
		at := slices.IndexFunc(secs, func(s models.TryoutSection) bool { return s.ID == planned.SectionID })
		if at < 0 {
			return nil, fmt.Errorf("session %d: scheduled section %d is gone", sess.ID, planned.SectionID)
		}
		out[i] = secs[at]
		out[i].Position, out[i].DurationSeconds = i+1, planned.DurationSeconds
	}

	return out, nil
}

// logged appends how a section ended to the session's log, encoded for an update.
func logged(sess *models.TryoutToeflItpSession, ended ...models.SectionOutcome) (json.RawMessage, error) {
	raw, err := json.Marshal(append(slices.Clone(sess.SectionLog), ended...))
	if err != nil {
		return nil, fmt.Errorf("encode section log: %w", err)
	}

	return raw, nil
}

func ended(sec models.TryoutSection, outcome string, at time.Time) models.SectionOutcome {
	return models.SectionOutcome{SectionID: sec.ID, Kind: sec.Kind, Outcome: outcome, EndedAt: at.UTC()}
}

// flagLate records, for an admin to review, answers that tried to change a section that is not open. The
// answers themselves are never saved.
func (s *TryoutToeflItpService) flagLate(ctx context.Context, tx *repositories.Store, sess *models.TryoutToeflItpSession, secs []models.TryoutSection, answers []Answer) error {
	if len(answers) == 0 {
		return nil
	}

	ids := make([]uint, len(answers))
	for i, a := range answers {
		ids[i] = a.QuestionID
	}
	saved, err := tx.TryoutToeflItp.Selected(ctx, sess.ID, ids)
	if err != nil {
		return fmt.Errorf("saved answers: %w", err)
	}

	for i, sec := range secs {
		if sess.Status == StatusInProgress && i+1 == sess.CurrentSection {
			continue
		}
		inSection, err := tx.Content.IDsInSection(ctx, sec.ID, ids)
		if err != nil {
			return fmt.Errorf("closed section answers: %w", err)
		}

		var tried []uint
		for _, a := range answers { // resending what is already saved is not an attempt to change anything
			if slices.Contains(inSection, a.QuestionID) && derefOr(a.Answer, "") != saved[a.QuestionID] {
				tried = append(tried, a.QuestionID)
			}
		}
		if len(tried) == 0 {
			continue
		}

		kind := eventClosedSection
		if slices.ContainsFunc(sess.SectionLog, func(o models.SectionOutcome) bool { return o.SectionID == sec.ID && o.Outcome == ReasonTimeUp }) {
			kind = eventAfterDeadline
		}
		n, err := tx.TryoutToeflItp.CountEvents(ctx, sess.ID, true)
		if err != nil {
			return fmt.Errorf("count signals: %w", err)
		}
		if n >= maxServerEvents { // shortcut: the signal list is capped, enough to show a pattern
			return nil
		}
		meta, err := json.Marshal(map[string]any{"question_ids": tried})
		if err != nil {
			return fmt.Errorf("encode signal: %w", err)
		}
		if _, err := tx.TryoutToeflItp.CreateEvent(ctx, &models.TryoutToeflItpEvent{SessionID: sess.ID, Type: kind, Section: i + 1, Meta: meta, CreatedAt: s.Now()}); err != nil {
			return fmt.Errorf("record signal: %w", err)
		}
	}

	return nil
}
