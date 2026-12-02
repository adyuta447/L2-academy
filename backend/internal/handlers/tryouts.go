package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/exam"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/toefl"
)

// exams builds the exam service on the app clock, so tests that move the clock move the exam with it.
func (h *Handler) exams() *exam.Service {
	return &exam.Service{DB: h.DB, Now: h.Auth.Now, Location: h.Config.Location}
}

type tryoutRow struct {
	ID              uint
	Code            string
	Title           string
	Description     *string
	StartAt         *time.Time
	EndAt           *time.Time
	QuestionsCount  int
	SectionsCount   int
	DurationSeconds int
	SessionsCount   int
}

const tryoutSelect = `
	SELECT t.id, t.code, t.title, t.description, t.start_at, t.end_at,
	       (SELECT count(*) FROM questions q JOIN tryout_sections s ON s.id = q.section_id WHERE s.tryout_id = t.id) AS questions_count,
	       (SELECT count(*) FROM tryout_sections s WHERE s.tryout_id = t.id) AS sections_count,
	       (SELECT COALESCE(sum(s.duration_seconds), 0) FROM tryout_sections s WHERE s.tryout_id = t.id) AS duration_seconds,
	       (SELECT count(*) FROM exam_sessions e WHERE e.tryout_id = t.id AND e.status = 'completed') AS sessions_count
	FROM tryouts t WHERE t.is_active`

func tryoutItem(now time.Time, r tryoutRow) gin.H {
	return gin.H{
		"id": r.ID, "code": r.Code, "title": r.Title, "description": r.Description,
		"start_at": timeStringPtr(r.StartAt), "end_at": timeStringPtr(r.EndAt),
		"is_upcoming": r.StartAt != nil && now.Before(*r.StartAt), "is_closed": r.EndAt != nil && now.After(*r.EndAt),
		"questions_count": r.QuestionsCount, "sections_count": r.SectionsCount,
		"duration_minutes": float64(r.DurationSeconds) / 60, "sessions_count": r.SessionsCount,
	}
}

type existingRow struct {
	TryoutID       uint
	Token          string
	Status         string
	CurrentSection int
	TotalScore     *int
	CefrLevel      *string
}

func (r existingRow) view() gin.H {
	return gin.H{"token": r.Token, "status": r.Status, "current_section": r.CurrentSection, "total_score": r.TotalScore, "cefr_level": r.CefrLevel}
}

// existingSessions maps each tryout to the user's unfinished session, or failing that the latest finished one.
func (h *Handler) existingSessions(c *gin.Context, userID uint, tryoutIDs []uint) (map[uint]existingRow, bool) {
	out := map[uint]existingRow{}
	if len(tryoutIDs) == 0 {
		return out, true
	}

	var rows []existingRow
	err := h.DB.WithContext(c.Request.Context()).Raw(`
		SELECT DISTINCT ON (tryout_id) tryout_id, token, status, current_section, total_score, cefr_level
		FROM exam_sessions WHERE user_id = ? AND tryout_id IN ?
		ORDER BY tryout_id, (status = 'completed'), completed_at DESC NULLS LAST, id DESC`, userID, tryoutIDs).Scan(&rows).Error
	if err != nil {
		serverError(c, "existing sessions", err)
		return nil, false
	}

	for _, r := range rows {
		out[r.TryoutID] = r
	}

	return out, true
}

// TryoutIndex: GET /api/tryouts lists the active tests with the student's own progress.
func (h *Handler) TryoutIndex(c *gin.Context) {
	user := middleware.CurrentUser(c)

	var rows []tryoutRow
	if err := h.DB.WithContext(c.Request.Context()).Raw(tryoutSelect + ` ORDER BY t.id DESC`).Scan(&rows).Error; err != nil {
		serverError(c, "tryout index", err)
		return
	}

	ids := make([]uint, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	existing, ok := h.existingSessions(c, user.ID, ids)
	if !ok {
		return
	}

	now, items := h.Auth.Now(), make([]gin.H, len(rows))
	for i, r := range rows {
		items[i] = tryoutItem(now, r)
		items[i]["existing_session"] = nil
		if e, found := existing[r.ID]; found {
			items[i]["existing_session"] = e.view()
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryouts": items})
}

// TryoutShow: GET /api/tryouts/:code is the blueprint a student sees before starting.
func (h *Handler) TryoutShow(c *gin.Context) {
	user, ctx := middleware.CurrentUser(c), c.Request.Context()

	var rows []tryoutRow
	err := h.DB.WithContext(ctx).Raw(tryoutSelect+` AND t.code = ?`, strings.ToUpper(c.Param("code"))).Scan(&rows).Error
	if err != nil {
		serverError(c, "tryout show", err)
		return
	}
	if len(rows) == 0 {
		jsend.FailMessage(c, http.StatusNotFound, "Test not found.")
		return
	}
	row := rows[0]

	var sections []models.TryoutSection
	if err := h.DB.WithContext(ctx).Where("tryout_id = ?", row.ID).Order("position").Find(&sections).Error; err != nil {
		serverError(c, "tryout show: sections", err)
		return
	}

	blueprint := make([]gin.H, len(sections))
	for i, s := range sections {
		spec, _ := toefl.SectionFor(toefl.SectionKind(s.Kind))

		parts := make([]gin.H, len(spec.Parts))
		for j, p := range spec.Parts {
			parts[j] = gin.H{"key": p.Key, "label": p.Label, "question_count": p.Count}
		}

		blueprint[i] = gin.H{
			"id": s.ID, "kind": s.Kind, "title": s.Title, "position": s.Position,
			"duration_minutes": float64(s.DurationSeconds) / 60, "question_count": spec.QuestionCount, "parts": parts,
		}
	}

	existing, ok := h.existingSessions(c, user.ID, []uint{row.ID})
	if !ok {
		return
	}

	var session any
	if e, found := existing[row.ID]; found {
		session = e.view()
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutItem(h.Auth.Now(), row), "sections": blueprint, "existing_session": session})
}

// TryoutStart: POST /api/tryouts/:code/start begins an attempt (201) or resumes the running one (200).
func (h *Handler) TryoutStart(c *gin.Context) {
	token, created, err := h.exams().Start(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("code"))
	if err != nil {
		writeExamError(c, "tryout start", err)
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}

	jsend.Success(c, status, gin.H{"token": token, "redirect": "/tryout/exam/" + token})
}

// writeExamError maps the exam package's domain errors onto the API's statuses; anything else is a 500.
func writeExamError(c *gin.Context, op string, err error) {
	var conflict *exam.ConflictError
	var field *exam.FieldError

	switch {
	case errors.Is(err, exam.ErrNotFound):
		jsend.FailMessage(c, http.StatusNotFound, "Exam session not found.")
	case errors.Is(err, exam.ErrStimulusNotFound):
		jsend.FailMessage(c, http.StatusNotFound, "Stimulus not found.")
	case errors.Is(err, exam.ErrTooManyEvents):
		jsend.FailMessage(c, http.StatusTooManyRequests, "Too many events.")
	case errors.As(err, &conflict) && conflict.Redirect != "":
		jsend.FailRedirect(c, http.StatusConflict, conflict.Message, conflict.Redirect)
	case errors.As(err, &conflict):
		jsend.FailMessage(c, http.StatusConflict, conflict.Message)
	case errors.As(err, &field):
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{field.Field: field.Message})
	default:
		serverError(c, op, err)
	}
}
