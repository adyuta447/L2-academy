package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/toefl"
)

type tryoutRequest struct {
	Code        string  `json:"code" binding:"required"`
	Title       string  `json:"title" binding:"required,max=255"`
	Description *string `json:"description" binding:"omitempty,max=5000"`
	StartAt     *string `json:"start_at"`
	EndAt       *string `json:"end_at"`
	IsActive    bool    `json:"is_active"`
}

func (r tryoutRequest) input() services.TryoutInput {
	return services.TryoutInput{Code: r.Code, Title: r.Title, Description: r.Description, StartAt: r.StartAt, EndAt: r.EndAt, IsActive: r.IsActive}
}

// AdminDefaults: GET /api/admin/defaults is the blueprint a new package starts from.
func (ct *Controller) AdminDefaults(c *gin.Context) {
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

// AdminTryoutIndex: GET /api/admin/tryouts?page&per_page.
func (ct *Controller) AdminTryoutIndex(c *gin.Context) {
	page, perPage, ok := pageParams(c)
	if !ok {
		return
	}

	rows, total, err := ct.Services.Admin.ListTryouts(c.Request.Context(), page, perPage)
	if err != nil {
		serverError(c, "admin tryouts", err)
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
func (ct *Controller) AdminTryoutStore(c *gin.Context) {
	var req tryoutRequest
	if !bindJSON(c, &req) {
		return
	}

	tryout, err := ct.Services.Admin.CreateTryout(c.Request.Context(), req.input())
	if err != nil {
		fail(c, "admin tryout store", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"tryout": tryoutPayload(tryout), "message": "Test created.", "redirect": "/admin/tryouts"})
}

// AdminTryoutShow: GET /api/admin/tryouts/:tryout.
func (ct *Controller) AdminTryoutShow(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutPayload(tryout)})
}

// AdminTryoutUpdate: PUT /api/admin/tryouts/:tryout. Activating checks the package is complete (A-12).
func (ct *Controller) AdminTryoutUpdate(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}

	var req tryoutRequest
	if !bindJSON(c, &req) {
		return
	}

	if err := ct.Services.Admin.UpdateTryout(c.Request.Context(), tryout, req.input()); err != nil {
		fail(c, "admin tryout update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Test updated.", "redirect": "/admin/tryouts"})
}

// AdminTryoutDestroy: DELETE /api/admin/tryouts/:tryout. A package with attempts is kept (409, A-13).
func (ct *Controller) AdminTryoutDestroy(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}

	if err := ct.Services.Admin.DeleteTryout(c.Request.Context(), tryout); err != nil {
		fail(c, "admin tryout destroy", err)
		return
	}

	jsend.Success(c, http.StatusOK, nil)
}
