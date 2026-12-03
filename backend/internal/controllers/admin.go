package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/toefl"
)

// The load helpers resolve the ids in the path, innermost last, and answer 404 themselves.

func (ct *Controller) loadTryout(c *gin.Context) (*models.Tryout, bool) {
	t, err := ct.Services.Admin.Tryout(c.Request.Context(), pathID(c, "tryout"))
	if err != nil {
		fail(c, "load tryout", err)
		return nil, false
	}

	return t, true
}

func (ct *Controller) loadSection(c *gin.Context) (*models.Tryout, *models.TryoutSection, bool) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return nil, nil, false
	}

	section, err := ct.Services.Admin.Section(c.Request.Context(), tryout.ID, pathID(c, "section"))
	if err != nil {
		fail(c, "load section", err)
		return nil, nil, false
	}

	return tryout, section, true
}

func (ct *Controller) loadStimulus(c *gin.Context) (*models.Tryout, *models.TryoutSection, *models.Stimulus, bool) {
	tryout, section, ok := ct.loadSection(c)
	if !ok {
		return nil, nil, nil, false
	}

	stimulus, err := ct.Services.Admin.Stimulus(c.Request.Context(), section.ID, pathID(c, "stimulus"))
	if err != nil {
		fail(c, "load stimulus", err)
		return nil, nil, nil, false
	}

	return tryout, section, stimulus, true
}

func (ct *Controller) loadQuestion(c *gin.Context) (*models.Tryout, *models.TryoutSection, *models.Question, bool) {
	tryout, section, ok := ct.loadSection(c)
	if !ok {
		return nil, nil, nil, false
	}

	question, err := ct.Services.Admin.Question(c.Request.Context(), section.ID, pathID(c, "question"))
	if err != nil {
		fail(c, "load question", err)
		return nil, nil, nil, false
	}

	return tryout, section, question, true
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

// sectionView is the admin's picture of a section: the blueprint target next to what actually exists.
func sectionView(s models.TryoutSection, rows []services.QuestionCount) gin.H {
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

// AdminParticipants: GET /api/admin/tryouts/:tryout/participants lists every attempt with a summary of the finished ones.
func (ct *Controller) AdminParticipants(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}
	page, perPage, ok := pageParams(c)
	if !ok {
		return
	}

	report, err := ct.Services.Admin.Participants(c.Request.Context(), tryout.ID, page, perPage)
	if err != nil {
		serverError(c, "participants", err)
		return
	}

	items := make([]gin.H, len(report.Rows))
	for i, r := range report.Rows {
		items[i] = gin.H{
			"session_id": r.SessionID, "token": r.Token, "user": gin.H{"id": r.UserID, "name": r.Name, "email": r.Email},
			"status": r.Status, "started_at": timeString(r.StartedAt), "completed_at": timeStringPtr(r.CompletedAt),
			"finish_reason": r.FinishReason, "total_score": r.TotalScore, "cefr_level": r.CefrLevel,
			"listening_score": r.ListeningScore, "structure_score": r.StructureScore, "reading_score": r.ReadingScore, "strikes": r.Strikes,
		}
	}

	summary := report.Summary
	jsend.Success(c, http.StatusOK, gin.H{
		"items": items, "meta": pageMeta(page, perPage, int64(summary.Attempts)),
		"summary": gin.H{
			"attempts": summary.Attempts, "completed": summary.Completed, "average_total": summary.AverageTotal,
			"average_by_section": gin.H{"listening": summary.AverageListening, "structure": summary.AverageStructure, "reading": summary.AverageReading},
			"cefr_distribution":  report.CefrDistribution,
		},
	})
}

// AdminItemStats: GET /api/admin/tryouts/:tryout/item-stats.
func (ct *Controller) AdminItemStats(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}

	completed, items, err := ct.Services.TryoutToeflItp.ItemStats(c.Request.Context(), tryout.ID)
	if err != nil {
		serverError(c, "item stats", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"completed_sessions": completed, "items": items})
}

// AdminSectionOrder: PUT /api/admin/tryouts/:tryout/section-order configures the sitting order.
func (ct *Controller) AdminSectionOrder(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}
	var req struct {
		Order []string `json:"order" binding:"required,len=3"`
	}
	if !bindJSON(c, &req) {
		return
	}

	if err := ct.Services.Admin.SetSectionOrder(c.Request.Context(), tryout, req.Order); err != nil {
		fail(c, "admin section order", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"order": req.Order})
}

// AdminTryoutDuplicate: POST /api/admin/tryouts/:tryout/duplicate copies a package into a new inactive one.
func (ct *Controller) AdminTryoutDuplicate(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}
	var req struct {
		Code string `json:"code" binding:"required,max=16"`
	}
	if !bindJSON(c, &req) {
		return
	}

	copied, err := ct.Services.Admin.DuplicateTryout(c.Request.Context(), tryout, req.Code)
	if err != nil {
		fail(c, "admin tryout duplicate", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"tryout": gin.H{"id": copied.ID, "code": copied.Code, "title": copied.Title}})
}

// AdminAttemptEvents: GET /api/admin/tryouts/:tryout/participants/:token/events lists the signals for review.
func (ct *Controller) AdminAttemptEvents(c *gin.Context) {
	tryout, ok := ct.loadTryout(c)
	if !ok {
		return
	}

	events, err := ct.Services.Admin.AttemptEvents(c.Request.Context(), tryout.ID, c.Param("token"))
	if err != nil {
		fail(c, "admin attempt events", err)
		return
	}

	views := make([]gin.H, len(events))
	for i, e := range events {
		views[i] = gin.H{
			"type": e.Type, "section": e.Section, "stimulus_id": e.StimulusID, "is_strike": e.IsStrike,
			"meta": e.Meta, "created_at": timeStringPtr(&e.CreatedAt),
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{"events": views})
}
