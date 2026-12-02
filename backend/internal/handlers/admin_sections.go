package handlers

import (
	"math"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
)

// AdminSectionIndex: GET /api/admin/tryouts/:tryout/sections.
func (h *Handler) AdminSectionIndex(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	var sections []models.TryoutSection
	if err := h.DB.WithContext(ctx).Where("tryout_id = ?", tryout.ID).Order("position").Find(&sections).Error; err != nil {
		serverError(c, "admin sections: list", err)
		return
	}

	rows, err := h.questionCounts(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin sections: counts", err)
		return
	}
	has, err := h.hasSessions(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin sections: sessions", err)
		return
	}

	views := make([]gin.H, len(sections))
	for i, s := range sections {
		views[i] = sectionView(s, rows)
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutHeader(tryout, has), "sections": views})
}

type sectionRequest struct {
	Title           *string  `json:"title" binding:"omitempty,max=255"`
	DurationMinutes *float64 `json:"duration_minutes" binding:"required"`
}

// AdminSectionUpdate: PUT /api/admin/tryouts/:tryout/sections/:section changes the title and the duration.
// Kind and position are fixed. Sessions already running keep their snapshotted deadline (A-16).
func (h *Handler) AdminSectionUpdate(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}

	var req sectionRequest
	if !bindJSON(c, &req) {
		return
	}

	seconds := math.Round(*req.DurationMinutes * 60)
	if seconds < 60 || seconds > 10800 {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"duration_minutes": "The duration minutes must be between 1 and 180."})
		return
	}

	updates := map[string]any{"duration_seconds": int(seconds)}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"title": "The title field is required."})
			return
		}
		updates["title"] = title
	}

	if err := h.DB.WithContext(c.Request.Context()).Model(section).Updates(updates).Error; err != nil {
		serverError(c, "admin section update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Section updated."})
}
