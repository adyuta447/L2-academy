package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/storage"
	"github.com/l2-academy/backend/internal/toefl"
)

const msgHasAttempts = "This test already has attempts, so its content is fixed. Duplicate it to make changes."

type (
	// AdminTryoutSummary is a package as the admin list shows it.
	AdminTryoutSummary = repositories.AdminTryoutSummary
	// QuestionCount is the number of questions for one (section kind, part, question type).
	QuestionCount = repositories.QuestionCount
	// Participant is one attempt with the person who made it.
	Participant = repositories.Participant
	// ParticipantSummary aggregates every attempt at a package.
	ParticipantSummary = repositories.ParticipantSummary
)

// AdminService manages test packages, their content, the score tables and who sat them.
type AdminService struct {
	Store    *repositories.Store
	Storage  storage.Storage
	Location *time.Location // the zone a datetime-local input is read in
	Now      func() time.Time
}

// notFound turns a missing row into the message the admin sees.
func notFound(err error, message string) error {
	if errors.Is(err, repositories.ErrNotFound) {
		return &NotFoundError{Message: message}
	}

	return err
}

// ── looking things up ──────────────────────────────────────────────────────

// Tryout returns a package. An id of 0 means the request named none.
func (s *AdminService) Tryout(ctx context.Context, id uint) (*models.Tryout, error) {
	const msg = "Test not found."
	if id == 0 {
		return nil, &NotFoundError{Message: msg}
	}
	t, err := s.Store.Tryouts.Find(ctx, id)

	return t, notFound(err, msg)
}

// Section finds a section that belongs to the package; a section of another package is not found.
func (s *AdminService) Section(ctx context.Context, tryoutID, id uint) (*models.TryoutSection, error) {
	const msg = "Section not found."
	if id == 0 {
		return nil, &NotFoundError{Message: msg}
	}
	sec, err := s.Store.Tryouts.Section(ctx, id, tryoutID)

	return sec, notFound(err, msg)
}

// Stimulus finds a stimulus that belongs to the section.
func (s *AdminService) Stimulus(ctx context.Context, sectionID, id uint) (*models.Stimulus, error) {
	if id == 0 {
		return nil, ErrStimulusNotFound
	}
	st, err := s.Store.Content.Stimulus(ctx, id, sectionID)

	return st, notFound(err, "Stimulus not found.")
}

// Question finds a question that belongs to the section.
func (s *AdminService) Question(ctx context.Context, sectionID, id uint) (*models.Question, error) {
	const msg = "Question not found."
	if id == 0 {
		return nil, &NotFoundError{Message: msg}
	}
	q, err := s.Store.Content.Question(ctx, id, sectionID)

	return q, notFound(err, msg)
}

// HasSessions reports whether anyone has started the package, which freezes its content (A-13).
func (s *AdminService) HasSessions(ctx context.Context, tryoutID uint) (bool, error) {
	return s.Store.TryoutToeflItp.HasAny(ctx, tryoutID)
}

// frozen refuses a content change once anyone has sat the package, so results and PDFs stay true to it.
func (s *AdminService) frozen(ctx context.Context, tryoutID uint) error {
	has, err := s.HasSessions(ctx, tryoutID)
	if err != nil {
		return fmt.Errorf("sessions: %w", err)
	}
	if has {
		return &ConflictError{Message: msgHasAttempts}
	}

	return nil
}

// SetSectionOrder configures the sitting order for attempts started from now on.
func (s *AdminService) SetSectionOrder(ctx context.Context, tryout *models.Tryout, order []string) error {
	kinds := make([]string, len(toefl.Level1))
	for i, spec := range toefl.Level1 {
		kinds[i] = string(spec.Kind)
	}
	if got := slices.Sorted(slices.Values(order)); !slices.Equal(got, slices.Sorted(slices.Values(kinds))) {
		return invalid("order", "The order must list listening, structure and reading once each.")
	}

	raw, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("encode order: %w", err)
	}

	return s.Store.Tryouts.Update(ctx, tryout, map[string]any{"section_order": raw})
}

// DuplicateTryout copies a package with its content into a new inactive one: the way to update a test that has
// attempts. Audio files are shared.
func (s *AdminService) DuplicateTryout(ctx context.Context, source *models.Tryout, code string) (*models.Tryout, error) {
	copied, err := s.tryoutFrom(ctx, TryoutInput{Code: code, Title: source.Title, Description: source.Description}, 0)
	if err != nil {
		return nil, err
	}
	copied.SectionOrder = source.SectionOrder

	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Tryouts.Create(ctx, &copied); err != nil {
			return err
		}
		sections, err := tx.Tryouts.Sections(ctx, source.ID)
		if err != nil {
			return fmt.Errorf("sections: %w", err)
		}
		for _, section := range sections {
			from := section.ID
			section.ID, section.TryoutID = 0, copied.ID
			if err := tx.Tryouts.CreateSection(ctx, &section); err != nil {
				return err
			}

			stimuli, err := tx.Content.Stimuli(ctx, from)
			if err != nil {
				return fmt.Errorf("stimuli: %w", err)
			}
			newID := make(map[uint]uint, len(stimuli))
			for _, st := range stimuli {
				old := st.ID
				st.ID, st.SectionID = 0, section.ID
				if err := tx.Content.CreateStimulus(ctx, &st); err != nil {
					return err
				}
				newID[old] = st.ID
			}

			questions, err := tx.Content.Questions(ctx, from)
			if err != nil {
				return fmt.Errorf("questions: %w", err)
			}
			for _, q := range questions {
				q.ID, q.SectionID = 0, section.ID
				if q.StimulusID != nil {
					id := newID[*q.StimulusID]
					q.StimulusID = &id
				}
				if err := tx.Content.CreateQuestion(ctx, &q); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if errors.Is(err, repositories.ErrDuplicate) {
		return nil, invalid("code", "The code has already been taken.")
	}
	if err != nil {
		return nil, err
	}

	return &copied, nil
}

// AttemptEvents lists what was observed during one attempt at the package.
func (s *AdminService) AttemptEvents(ctx context.Context, tryoutID uint, token string) ([]models.TryoutToeflItpEvent, error) {
	events, err := s.Store.TryoutToeflItp.Events(ctx, tryoutID, strings.ToLower(token))

	return events, notFound(err, "Attempt not found.")
}

// ── packages ───────────────────────────────────────────────────────────────

// ListTryouts returns one page of every package and how many there are in all.
func (s *AdminService) ListTryouts(ctx context.Context, page, perPage int) ([]AdminTryoutSummary, int64, error) {
	total, err := s.Store.Tryouts.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count: %w", err)
	}

	rows, err := s.Store.Tryouts.AdminSummaries(ctx, perPage, (page-1)*perPage)
	if err != nil {
		return nil, 0, fmt.Errorf("list: %w", err)
	}

	return rows, total, nil
}

var tryoutCode = regexp.MustCompile(`^[A-Z0-9-]{4,16}$`)

// TryoutInput is a package as an admin submits it.
type TryoutInput struct {
	Code        string
	Title       string
	Description *string
	StartAt     *string
	EndAt       *string
	IsActive    bool
}

// parseLocalTime accepts RFC3339 or the "YYYY-MM-DDTHH:mm" an HTML datetime-local input sends, which is read
// in APP_TIMEZONE (A-33). An empty value means "not set". A bad value is recorded in problems.
func parseLocalTime(field string, v *string, loc *time.Location, problems ValidationError) *time.Time {
	v = blankToNil(v)
	if v == nil {
		return nil
	}

	if t, err := time.Parse(time.RFC3339, *v); err == nil {
		t = t.UTC()
		return &t
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04", *v, loc); err == nil {
		t = t.UTC()
		return &t
	}

	problems[field] = "The " + strings.ReplaceAll(field, "_", " ") + " is not a valid date."

	return nil
}

// tryoutFrom validates a package shared by create and update. selfID is 0 on create, so a package may keep its
// own code.
func (s *AdminService) tryoutFrom(ctx context.Context, in TryoutInput, selfID uint) (models.Tryout, error) {
	problems := ValidationError{}

	code := strings.ToUpper(strings.TrimSpace(in.Code))
	if !tryoutCode.MatchString(code) {
		problems["code"] = "The code may only contain letters, numbers and dashes, 4 to 16 characters."
	}

	title := strings.TrimSpace(in.Title)
	if title == "" {
		problems["title"] = "The title field is required."
	}

	start := parseLocalTime("start_at", in.StartAt, s.Location, problems)
	end := parseLocalTime("end_at", in.EndAt, s.Location, problems)
	if start != nil && end != nil && !end.After(*start) {
		problems["end_at"] = "The end at must be after the start at."
	}

	if _, bad := problems["code"]; !bad {
		taken, err := s.Store.Tryouts.CodeTaken(ctx, code, selfID)
		if err != nil {
			return models.Tryout{}, fmt.Errorf("code lookup: %w", err)
		}
		if taken {
			problems["code"] = "The code has already been taken."
		}
	}

	if len(problems) > 0 {
		return models.Tryout{}, problems
	}

	return models.Tryout{Code: code, Title: title, Description: blankToNil(in.Description), StartAt: start, EndAt: end, IsActive: in.IsActive}, nil
}

// CreateTryout creates a package and its three sections from the blueprint.
func (s *AdminService) CreateTryout(ctx context.Context, in TryoutInput) (*models.Tryout, error) {
	tryout, err := s.tryoutFrom(ctx, in, 0)
	if err != nil {
		return nil, err
	}
	if tryout.IsActive {
		// A new package has no questions yet, so it cannot be live (A-12).
		return nil, invalid("is_active", toefl.Shortfall(nil, 0))
	}

	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		if err := tx.Tryouts.Create(ctx, &tryout); err != nil {
			return err
		}

		for _, spec := range toefl.Level1 {
			section := models.TryoutSection{TryoutID: tryout.ID, Kind: string(spec.Kind), Position: spec.Position, Title: spec.Title, DurationSeconds: spec.DurationSeconds}
			if err := tx.Tryouts.CreateSection(ctx, &section); err != nil {
				return err
			}
		}

		return nil
	})
	if errors.Is(err, repositories.ErrDuplicate) { // lost a race with another admin creating the same code
		return nil, invalid("code", "The code has already been taken.")
	}
	if err != nil {
		return nil, err
	}

	return &tryout, nil
}

// shortfall returns why a package cannot be activated (A-12), or "" when it can.
func (s *AdminService) shortfall(ctx context.Context, tryoutID uint) (string, error) {
	rows, err := s.Store.Content.QuestionCounts(ctx, tryoutID)
	if err != nil {
		return "", err
	}

	counts, withoutStimulus := map[string]int{}, 0
	for _, r := range rows {
		counts[r.Kind+"/"+r.Part] += r.N
		withoutStimulus += r.NoStimulus
	}

	return toefl.Shortfall(counts, withoutStimulus), nil
}

// UpdateTryout saves the package. Activating checks it is complete (A-12).
func (s *AdminService) UpdateTryout(ctx context.Context, tryout *models.Tryout, in TryoutInput) error {
	next, err := s.tryoutFrom(ctx, in, tryout.ID)
	if err != nil {
		return err
	}

	if next.IsActive {
		missing, err := s.shortfall(ctx, tryout.ID)
		if err != nil {
			return fmt.Errorf("completeness: %w", err)
		}
		if missing != "" {
			return invalid("is_active", missing)
		}
	}

	err = s.Store.Tryouts.Update(ctx, tryout, map[string]any{
		"code": next.Code, "title": next.Title, "description": next.Description,
		"start_at": next.StartAt, "end_at": next.EndAt, "is_active": next.IsActive,
	})
	if errors.Is(err, repositories.ErrDuplicate) {
		return invalid("code", "The code has already been taken.")
	}

	return err
}

// DeleteTryout removes a package nobody has attempted; one with attempts is kept (409, A-13).
func (s *AdminService) DeleteTryout(ctx context.Context, tryout *models.Tryout) error {
	kept := &ConflictError{Message: "This test already has attempts. Deactivate it instead."}

	has, err := s.HasSessions(ctx, tryout.ID)
	if err != nil {
		return fmt.Errorf("sessions: %w", err)
	}
	if has {
		return kept
	}

	var keys []string
	err = s.Store.Transaction(ctx, func(tx *repositories.Store) error {
		var err error
		if keys, err = tx.Content.AudioPaths(ctx, tryout.ID); err != nil {
			return err
		}

		return tx.Tryouts.Delete(ctx, tryout)
	})
	// An attempt that started after the check above is stopped by the foreign key, and means the same 409.
	if errors.Is(err, repositories.ErrForeignKey) {
		return kept
	}
	if err != nil {
		return err
	}

	s.releaseAudio(ctx, keys...)

	return nil
}

// releaseAudio deletes stored audio files that no stimulus points at any more. The seeded stimuli all share one
// placeholder file (A-36), so a file may only go once the last row that uses it is gone (A-48).
// It runs after the database change committed and only logs failures: a leftover file is harmless.
func (s *AdminService) releaseAudio(ctx context.Context, keys ...string) {
	done := map[string]bool{}

	for _, key := range keys {
		if key == "" || done[key] {
			continue
		}
		done[key] = true

		used, err := s.Store.Content.AudioInUse(ctx, key)
		if err != nil {
			slog.Error("release audio: check references", "key", key, "error", err)
			continue
		}
		if used {
			continue
		}
		if err := s.Storage.Delete(key); err != nil {
			slog.Error("release audio: delete", "key", key, "error", err)
		}
	}
}

// ── sections ───────────────────────────────────────────────────────────────

// SectionsOverview is what every content screen of a package needs besides its own list.
type SectionsOverview struct {
	Counts      []QuestionCount
	HasSessions bool
}

// Overview returns the question counts of a package and whether it has attempts.
func (s *AdminService) Overview(ctx context.Context, tryoutID uint) (SectionsOverview, error) {
	counts, err := s.Store.Content.QuestionCounts(ctx, tryoutID)
	if err != nil {
		return SectionsOverview{}, fmt.Errorf("question counts: %w", err)
	}
	has, err := s.HasSessions(ctx, tryoutID)
	if err != nil {
		return SectionsOverview{}, fmt.Errorf("sessions: %w", err)
	}

	return SectionsOverview{Counts: counts, HasSessions: has}, nil
}

// Sections returns the package's sections in sitting order.
func (s *AdminService) Sections(ctx context.Context, tryoutID uint) ([]models.TryoutSection, error) {
	return s.Store.Tryouts.Sections(ctx, tryoutID)
}

// UpdateSection changes the title and the duration. Kind and position are fixed. Sessions already running keep
// their snapshotted deadline (A-16).
func (s *AdminService) UpdateSection(ctx context.Context, section *models.TryoutSection, title *string, durationMinutes float64) error {
	durationSeconds := math.Round(durationMinutes * 60)
	if durationSeconds < 60 || durationSeconds > 10800 {
		return invalid("duration_minutes", "The duration minutes must be between 1 and 180.")
	}

	updates := map[string]any{"duration_seconds": int(durationSeconds)}
	if title != nil {
		trimmed := strings.TrimSpace(*title)
		if trimmed == "" {
			return invalid("title", "The title field is required.")
		}
		updates["title"] = trimmed
	}

	return s.Store.Tryouts.UpdateSection(ctx, section, updates)
}

// ── participants ───────────────────────────────────────────────────────────

// ParticipantReport is one page of attempts with the figures over all of them.
type ParticipantReport struct {
	Summary          ParticipantSummary
	CefrDistribution map[string]int
	Rows             []Participant
}

// Participants lists every attempt at a package with a summary of the finished ones.
func (s *AdminService) Participants(ctx context.Context, tryoutID uint, page, perPage int) (*ParticipantReport, error) {
	summary, err := s.Store.TryoutToeflItp.Summary(ctx, tryoutID)
	if err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}

	distribution := map[string]int{"A1": 0, "A2": 0, "B1": 0, "B2": 0, "C1": 0}
	levels, err := s.Store.TryoutToeflItp.CefrCounts(ctx, tryoutID)
	if err != nil {
		return nil, fmt.Errorf("levels: %w", err)
	}
	for level, n := range levels {
		distribution[level] = n
	}

	rows, err := s.Store.TryoutToeflItp.Participants(ctx, tryoutID, perPage, (page-1)*perPage)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}

	return &ParticipantReport{Summary: summary, CefrDistribution: distribution, Rows: rows}, nil
}
