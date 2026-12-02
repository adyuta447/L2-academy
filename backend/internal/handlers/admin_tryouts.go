package handlers

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/toefl"
	"gorm.io/gorm"
)

var tryoutCode = regexp.MustCompile(`^[A-Z0-9-]{4,16}$`)

type tryoutRequest struct {
	Code        string  `json:"code" binding:"required"`
	Title       string  `json:"title" binding:"required,max=255"`
	Description *string `json:"description" binding:"omitempty,max=5000"`
	StartAt     *string `json:"start_at"`
	EndAt       *string `json:"end_at"`
	IsActive    bool    `json:"is_active"`
}

// tryoutFields is a validated tryoutRequest.
type tryoutFields struct {
	Code        string
	Title       string
	Description *string
	StartAt     *time.Time
	EndAt       *time.Time
	IsActive    bool
}

// tryoutInput validates a tryout body shared by create and update. selfID is 0 on create, so a package
// may keep its own code. It answers the 422 itself and reports false.
func (h *Handler) tryoutInput(c *gin.Context, req *tryoutRequest, selfID uint) (tryoutFields, bool) {
	problems := gin.H{}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if !tryoutCode.MatchString(code) {
		problems["code"] = "The code may only contain letters, numbers and dashes, 4 to 16 characters."
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		problems["title"] = "The title field is required."
	}

	start := h.parseAdminTime("start_at", req.StartAt, problems)
	end := h.parseAdminTime("end_at", req.EndAt, problems)
	if start != nil && end != nil && !end.After(*start) {
		problems["end_at"] = "The end at must be after the start at."
	}

	if _, bad := problems["code"]; !bad {
		var taken int64
		if err := h.DB.WithContext(c.Request.Context()).Model(&models.Tryout{}).Where("code = ? AND id <> ?", code, selfID).Count(&taken).Error; err != nil {
			serverError(c, "tryout input: code lookup", err)
			return tryoutFields{}, false
		}
		if taken > 0 {
			problems["code"] = "The code has already been taken."
		}
	}

	if len(problems) > 0 {
		jsend.Fail(c, http.StatusUnprocessableEntity, problems)
		return tryoutFields{}, false
	}

	return tryoutFields{Code: code, Title: title, Description: blankToNil(req.Description), StartAt: start, EndAt: end, IsActive: req.IsActive}, true
}

// AdminDefaults: GET /api/admin/defaults is the blueprint a new package starts from.
func (h *Handler) AdminDefaults(c *gin.Context) {
	sections := make([]gin.H, len(toefl.Level1))

	for i, s := range toefl.Level1 {
		parts := make([]gin.H, len(s.Parts))
		for j, p := range s.Parts {
			parts[j] = gin.H{"key": p.Key, "label": p.Label, "question_count": p.Count}
		}

		sections[i] = gin.H{
			"kind": s.Kind, "title": s.Title, "position": s.Position, "duration_minutes": float64(s.DurationSeconds) / 60,
			"question_count": s.QuestionCount, "parts": parts,
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{"default_sections": sections})
}

type adminTryoutRow struct {
	ID              uint
	Code            string
	Title           string
	Description     *string
	StartAt         *time.Time
	EndAt           *time.Time
	IsActive        bool
	CreatedAt       time.Time
	QuestionsCount  int
	DurationSeconds int
	SectionsCount   int
	SessionsCount   int
}

// AdminTryoutIndex: GET /api/admin/tryouts?page&per_page.
func (h *Handler) AdminTryoutIndex(c *gin.Context) {
	page, perPage, ok := pageParams(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	var total int64
	if err := h.DB.WithContext(ctx).Model(&models.Tryout{}).Count(&total).Error; err != nil {
		serverError(c, "admin tryouts: count", err)
		return
	}

	var rows []adminTryoutRow
	err := h.DB.WithContext(ctx).Raw(`
		SELECT t.id, t.code, t.title, t.description, t.start_at, t.end_at, t.is_active, t.created_at,
		  (SELECT count(*) FROM questions q JOIN tryout_sections s ON s.id = q.section_id WHERE s.tryout_id = t.id) AS questions_count,
		  (SELECT COALESCE(sum(s.duration_seconds), 0) FROM tryout_sections s WHERE s.tryout_id = t.id) AS duration_seconds,
		  (SELECT count(*) FROM tryout_sections s WHERE s.tryout_id = t.id) AS sections_count,
		  (SELECT count(*) FROM exam_sessions e WHERE e.tryout_id = t.id) AS sessions_count
		FROM tryouts t ORDER BY t.created_at DESC, t.id DESC LIMIT ? OFFSET ?`, perPage, (page-1)*perPage).Scan(&rows).Error
	if err != nil {
		serverError(c, "admin tryouts: list", err)
		return
	}

	items := make([]gin.H, len(rows))
	for i, r := range rows {
		items[i] = gin.H{
			"id": r.ID, "code": r.Code, "title": r.Title, "description": r.Description,
			"start_at": timeStringPtr(r.StartAt), "end_at": timeStringPtr(r.EndAt), "is_active": r.IsActive,
			"questions_count": r.QuestionsCount, "target_questions_count": toefl.TotalQuestions(),
			"duration_minutes": float64(r.DurationSeconds) / 60, "sections_count": r.SectionsCount,
			"sessions_count": r.SessionsCount, "created_at": timeString(r.CreatedAt),
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{"items": items, "meta": pageMeta(page, perPage, total)})
}

// AdminTryoutStore: POST /api/admin/tryouts creates a package and its three sections from the blueprint.
func (h *Handler) AdminTryoutStore(c *gin.Context) {
	var req tryoutRequest
	if !bindJSON(c, &req) {
		return
	}

	in, ok := h.tryoutInput(c, &req, 0)
	if !ok {
		return
	}
	if in.IsActive {
		// A new package has no questions yet, so it cannot be live (A-12).
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"is_active": toefl.Shortfall(nil, 0)})
		return
	}

	tryout := models.Tryout{Code: in.Code, Title: in.Title, Description: in.Description, StartAt: in.StartAt, EndAt: in.EndAt}

	err := h.DB.WithContext(c.Request.Context()).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&tryout).Error; err != nil {
			return err
		}

		for _, spec := range toefl.Level1 {
			section := models.TryoutSection{TryoutID: tryout.ID, Kind: string(spec.Kind), Position: spec.Position, Title: spec.Title, DurationSeconds: spec.DurationSeconds}
			if err := tx.Create(&section).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if errors.Is(err, gorm.ErrDuplicatedKey) { // lost a race with another admin creating the same code
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"code": "The code has already been taken."})
		return
	}
	if err != nil {
		serverError(c, "admin tryout store", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"tryout": tryoutPayload(&tryout), "message": "Test created.", "redirect": "/admin/tryouts"})
}

// AdminTryoutShow: GET /api/admin/tryouts/:tryout.
func (h *Handler) AdminTryoutShow(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutPayload(tryout)})
}

// AdminTryoutUpdate: PUT /api/admin/tryouts/:tryout. Activating checks the package is complete (A-12).
func (h *Handler) AdminTryoutUpdate(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}

	var req tryoutRequest
	if !bindJSON(c, &req) {
		return
	}

	in, ok := h.tryoutInput(c, &req, tryout.ID)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	if in.IsActive {
		missing, err := h.shortfall(ctx, tryout.ID)
		if err != nil {
			serverError(c, "admin tryout update: completeness", err)
			return
		}
		if missing != "" {
			jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"is_active": missing})
			return
		}
	}

	err := h.DB.WithContext(ctx).Model(tryout).Updates(map[string]any{
		"code": in.Code, "title": in.Title, "description": in.Description,
		"start_at": in.StartAt, "end_at": in.EndAt, "is_active": in.IsActive,
	}).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"code": "The code has already been taken."})
		return
	}
	if err != nil {
		serverError(c, "admin tryout update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Test updated.", "redirect": "/admin/tryouts"})
}

// AdminTryoutDestroy: DELETE /api/admin/tryouts/:tryout. A package with attempts is kept (409, A-13).
func (h *Handler) AdminTryoutDestroy(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	has, err := h.hasSessions(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin tryout destroy: sessions", err)
		return
	}
	if has {
		jsend.FailMessage(c, http.StatusConflict, "This test already has attempts. Deactivate it instead.")
		return
	}

	var keys []string
	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Raw(`SELECT st.audio_path FROM stimuli st JOIN tryout_sections s ON s.id = st.section_id
		                  WHERE s.tryout_id = ? AND st.audio_path IS NOT NULL`, tryout.ID).Scan(&keys).Error; err != nil {
			return err
		}

		return tx.Delete(tryout).Error
	})
	// An attempt that started after the check above is stopped by the foreign key, and means the same 409.
	if errors.Is(err, gorm.ErrForeignKeyViolated) {
		jsend.FailMessage(c, http.StatusConflict, "This test already has attempts. Deactivate it instead.")
		return
	}
	if err != nil {
		serverError(c, "admin tryout destroy", err)
		return
	}

	h.releaseAudio(ctx, keys...)
	jsend.Success(c, http.StatusOK, nil)
}
