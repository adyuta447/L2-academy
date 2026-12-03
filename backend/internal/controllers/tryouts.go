package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/toefl"
)

func tryoutItem(r services.CatalogueItem) gin.H {
	return gin.H{
		"id": r.ID, "code": r.Code, "title": r.Title, "description": r.Description,
		"start_at": timeStringPtr(r.StartAt), "end_at": timeStringPtr(r.EndAt),
		"is_upcoming": r.IsUpcoming, "is_closed": r.IsClosed,
		"questions_count": r.QuestionsCount, "sections_count": r.SectionsCount,
		"duration_minutes": float64(r.DurationSeconds) / 60, "sessions_count": r.SessionsCount,
	}
}

// existingView is the user's own attempt as the catalogue shows it, or null.
func existingView(e *services.ExistingSession) any {
	if e == nil {
		return nil
	}

	return gin.H{"token": e.Token, "status": e.Status, "current_section": e.CurrentSection, "total_score": e.TotalScore, "cefr_level": e.CefrLevel}
}

// TryoutIndex: GET /api/tryouts lists the active tests with the student's own progress.
func (ct *Controller) TryoutIndex(c *gin.Context) {
	rows, err := ct.Services.Tryouts.List(c.Request.Context(), middleware.CurrentUser(c).ID)
	if err != nil {
		serverError(c, "tryout index", err)
		return
	}

	items := make([]gin.H, len(rows))
	for i, r := range rows {
		items[i] = tryoutItem(r)
		items[i]["existing_session"] = existingView(r.Existing)
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryouts": items})
}

// TryoutShow: GET /api/tryouts/:code is the blueprint a student sees before starting.
func (ct *Controller) TryoutShow(c *gin.Context) {
	item, sections, err := ct.Services.Tryouts.Show(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("code"))
	if err != nil {
		fail(c, "tryout show", err)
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

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutItem(*item), "sections": blueprint, "existing_session": existingView(item.Existing)})
}

// TryoutStart: POST /api/tryouts/:code/start begins an attempt (201) or resumes the running one (200).
func (ct *Controller) TryoutStart(c *gin.Context) {
	token, created, err := ct.Services.TryoutToeflItp.Start(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("code"))
	if err != nil {
		fail(c, "tryout start", err)
		return
	}

	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}

	// The redirect is a frontend page path, not an API route.
	jsend.Success(c, status, gin.H{"token": token, "redirect": "/tryout/exam/" + token})
}
