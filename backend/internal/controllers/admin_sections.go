package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
)

// AdminSectionIndex: GET /api/admin/tryouts/:tryout/sections.
func (ct *Controller) AdminSectionIndex(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	sections, err := ct.Services.Admin.Sections(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin sections: list", err)
		return
	}
	overview, err := ct.Services.Admin.Overview(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin sections", err)
		return
	}

	views := make([]gin.H, len(sections))
	for i, s := range sections {
		views[i] = sectionView(s, overview.Counts)
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutHeader(tryout, overview.HasSessions), "sections": views})
}

type sectionRequest struct {
	Title           *string  `json:"title" binding:"omitempty,max=255"`
	DurationMinutes *float64 `json:"duration_minutes" binding:"required"`
}

// AdminSectionUpdate: PUT /api/admin/tryouts/:tryout/sections/:section changes the title and the duration.
func (ct *Controller) AdminSectionUpdate(c *gin.Context) {
	_, section, ok := ct.loadSection(c)
	if !ok {
		return
	}

	var req sectionRequest
	if !bindJSON(c, &req) {
		return
	}

	if err := ct.Services.Admin.UpdateSection(c.Request.Context(), section, req.Title, *req.DurationMinutes); err != nil {
		fail(c, "admin section update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Section updated."})
}
