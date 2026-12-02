package handlers

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/toefl"
	"gorm.io/gorm"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100

	attemptsMessage = "This test already has attempts. Only the wording and explanation can change."
)

// pageParams reads ?page and ?per_page (A-32). A bad value is a 422 rather than a silent default,
// so a client bug shows up instead of quietly paging wrong.
func pageParams(c *gin.Context) (page, perPage int, ok bool) {
	page, perPage = 1, defaultPerPage
	problems := gin.H{}

	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err != nil || n < 1 {
			problems["page"] = "The page must be at least 1."
		} else {
			page = n
		}
	}
	if v := c.Query("per_page"); v != "" {
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > maxPerPage {
			problems["per_page"] = "The per page must be between 1 and 100."
		} else {
			perPage = n
		}
	}

	if len(problems) > 0 {
		jsend.Fail(c, http.StatusUnprocessableEntity, problems)
		return 0, 0, false
	}

	return page, perPage, true
}

func pageMeta(page, perPage int, total int64) gin.H {
	return gin.H{"page": page, "per_page": perPage, "total": total}
}

// timeString formats a time the way every payload does: RFC3339 in UTC, ending in Z (A-33).
func timeString(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func timeStringPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}

	s := timeString(*t)

	return &s
}

// parseAdminTime accepts RFC3339 or the "YYYY-MM-DDTHH:mm" an HTML datetime-local input sends, which is read
// in APP_TIMEZONE (A-33). An empty value means "not set". A bad value is recorded in problems.
func (h *Handler) parseAdminTime(field string, v *string, problems gin.H) *time.Time {
	v = blankToNil(v)
	if v == nil {
		return nil
	}

	if t, err := time.Parse(time.RFC3339, *v); err == nil {
		t = t.UTC()
		return &t
	}
	if t, err := time.ParseInLocation("2006-01-02T15:04", *v, h.Config.Location); err == nil {
		t = t.UTC()
		return &t
	}

	problems[field] = "The " + humanName(field) + " is not a valid date."

	return nil
}

// notFoundOr answers 404 for a missing row and a 500 for any other database error.
func notFoundOr(c *gin.Context, op string, err error, notFound string) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		jsend.FailMessage(c, http.StatusNotFound, notFound)
		return
	}

	serverError(c, op, err)
}

func (h *Handler) loadTryout(c *gin.Context) (*models.Tryout, bool) {
	id, ok := paramID(c, "tryout", "Test not found.")
	if !ok {
		return nil, false
	}

	var t models.Tryout
	if err := h.DB.WithContext(c.Request.Context()).First(&t, id).Error; err != nil {
		notFoundOr(c, "load tryout", err, "Test not found.")
		return nil, false
	}

	return &t, true
}

// loadSection finds a section that belongs to the tryout; a section of another tryout is a 404.
func (h *Handler) loadSection(c *gin.Context, tryoutID uint) (*models.TryoutSection, bool) {
	id, ok := paramID(c, "section", "Section not found.")
	if !ok {
		return nil, false
	}

	var s models.TryoutSection
	if err := h.DB.WithContext(c.Request.Context()).Where("id = ? AND tryout_id = ?", id, tryoutID).First(&s).Error; err != nil {
		notFoundOr(c, "load section", err, "Section not found.")
		return nil, false
	}

	return &s, true
}

func (h *Handler) loadStimulus(c *gin.Context, sectionID uint) (*models.Stimulus, bool) {
	id, ok := paramID(c, "stimulus", "Stimulus not found.")
	if !ok {
		return nil, false
	}

	var s models.Stimulus
	if err := h.DB.WithContext(c.Request.Context()).Where("id = ? AND section_id = ?", id, sectionID).First(&s).Error; err != nil {
		notFoundOr(c, "load stimulus", err, "Stimulus not found.")
		return nil, false
	}

	return &s, true
}

func (h *Handler) loadQuestion(c *gin.Context, sectionID uint) (*models.Question, bool) {
	id, ok := paramID(c, "question", "Question not found.")
	if !ok {
		return nil, false
	}

	var q models.Question
	if err := h.DB.WithContext(c.Request.Context()).Where("id = ? AND section_id = ?", id, sectionID).First(&q).Error; err != nil {
		notFoundOr(c, "load question", err, "Question not found.")
		return nil, false
	}

	return &q, true
}

func (h *Handler) hasSessions(ctx context.Context, tryoutID uint) (bool, error) {
	var has bool
	err := h.DB.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM exam_sessions WHERE tryout_id = ?)`, tryoutID).Scan(&has).Error

	return has, err
}

// releaseAudio deletes stored audio files that no stimulus points at any more. The seeded stimuli all share one
// placeholder file (A-36), so a file may only go once the last row that uses it is gone (A-48).
// It runs after the database change committed and only logs failures: a leftover file is harmless.
func (h *Handler) releaseAudio(ctx context.Context, keys ...string) {
	done := map[string]bool{}

	for _, key := range keys {
		if key == "" || done[key] {
			continue
		}
		done[key] = true

		var used bool
		if err := h.DB.WithContext(ctx).Raw(`SELECT EXISTS (SELECT 1 FROM stimuli WHERE audio_path = ?)`, key).Scan(&used).Error; err != nil {
			slog.Error("release audio: check references", "key", key, "error", err)
			continue
		}
		if used {
			continue
		}
		if err := h.Storage.Delete(key); err != nil {
			slog.Error("release audio: delete", "key", key, "error", err)
		}
	}
}

func tryoutPayload(t *models.Tryout) gin.H {
	return gin.H{
		"id": t.ID, "code": t.Code, "title": t.Title, "description": t.Description,
		"start_at": timeStringPtr(t.StartAt), "end_at": timeStringPtr(t.EndAt), "is_active": t.IsActive,
	}
}

func tryoutHeader(t *models.Tryout, hasSessions bool) gin.H {
	return gin.H{"id": t.ID, "code": t.Code, "title": t.Title, "is_active": t.IsActive, "has_sessions": hasSessions}
}

// countRow is the number of questions for one (section, part, question type), the basis of every completeness view.
type countRow struct {
	Kind         string
	Part         string
	QuestionType string
	N            int
	NoStimulus   int
}

func (h *Handler) questionCounts(ctx context.Context, tryoutID uint) ([]countRow, error) {
	var rows []countRow
	err := h.DB.WithContext(ctx).Raw(`
		SELECT s.kind, COALESCE(q.part, '') AS part, COALESCE(q.question_type, '') AS question_type, count(*) AS n,
		       count(*) FILTER (WHERE s.kind <> 'structure' AND q.stimulus_id IS NULL) AS no_stimulus
		FROM questions q JOIN tryout_sections s ON s.id = q.section_id
		WHERE s.tryout_id = ? GROUP BY 1, 2, 3`, tryoutID).Scan(&rows).Error

	return rows, err
}

// shortfall returns why a package cannot be activated (A-12), or "" when it can.
func (h *Handler) shortfall(ctx context.Context, tryoutID uint) (string, error) {
	rows, err := h.questionCounts(ctx, tryoutID)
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

// sectionView is the admin's picture of a section: the blueprint target next to what actually exists.
func sectionView(s models.TryoutSection, rows []countRow) gin.H {
	spec, _ := toefl.SectionFor(toefl.SectionKind(s.Kind))

	actual, byKey := 0, map[string]int{}
	for _, r := range rows {
		if r.Kind != s.Kind {
			continue
		}

		actual += r.N
		key := r.Part
		if key == "" {
			key = r.QuestionType
		}
		byKey[key] += r.N
	}

	parts := make([]gin.H, len(spec.Parts))
	for i, p := range spec.Parts {
		parts[i] = gin.H{"key": p.Key, "label": p.Label, "question_count": p.Count, "actual": byKey[p.Key]}
	}

	return gin.H{
		"id": s.ID, "kind": s.Kind, "title": s.Title, "position": s.Position,
		"duration_minutes": float64(s.DurationSeconds) / 60, "question_count": spec.QuestionCount,
		"actual_questions_count": actual, "parts": parts,
	}
}
