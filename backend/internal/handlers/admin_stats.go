package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
)

// AdminParticipants: GET /api/admin/tryouts/:tryout/participants lists every attempt with a summary of the finished ones.
func (h *Handler) AdminParticipants(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	page, perPage, ok := pageParams(c)
	if !ok {
		return
	}
	db := h.DB.WithContext(c.Request.Context())

	var summary struct {
		Attempts, Completed              int
		AverageTotal, AverageListening   *float64
		AverageStructure, AverageReading *float64
	}
	err := db.Raw(`
		SELECT count(*) AS attempts, count(*) FILTER (WHERE status = 'completed') AS completed,
		       round(avg(total_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_total,
		       round(avg(listening_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_listening,
		       round(avg(structure_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_structure,
		       round(avg(reading_score) FILTER (WHERE status = 'completed'), 1)::float8 AS average_reading
		FROM exam_sessions WHERE tryout_id = ?`, tryout.ID).Scan(&summary).Error
	if err != nil {
		serverError(c, "participants: summary", err)
		return
	}

	distribution := gin.H{"A1": 0, "A2": 0, "B1": 0, "B2": 0, "C1": 0}
	var levels []struct {
		CefrLevel string
		N         int
	}
	if err := db.Raw(`SELECT cefr_level, count(*) AS n FROM exam_sessions WHERE tryout_id = ? AND status = 'completed' AND cefr_level IS NOT NULL GROUP BY 1`, tryout.ID).Scan(&levels).Error; err != nil {
		serverError(c, "participants: levels", err)
		return
	}
	for _, l := range levels {
		distribution[l.CefrLevel] = l.N
	}

	var rows []struct {
		SessionID      uint
		Token          string
		UserID         uint
		Name           string
		Email          string
		Status         string
		StartedAt      time.Time
		CompletedAt    *time.Time
		FinishReason   *string
		TotalScore     *int
		CefrLevel      *string
		ListeningScore *int
		StructureScore *int
		ReadingScore   *int
		Strikes        int
	}
	err = db.Raw(`
		SELECT e.id AS session_id, e.token, u.id AS user_id, u.name, u.email, e.status, e.started_at, e.completed_at, e.finish_reason,
		       e.total_score, e.cefr_level, e.listening_score, e.structure_score, e.reading_score,
		       (SELECT count(*) FROM exam_events v WHERE v.session_id = e.id AND v.is_strike) AS strikes
		FROM exam_sessions e JOIN users u ON u.id = e.user_id
		WHERE e.tryout_id = ? ORDER BY e.started_at DESC, e.id DESC LIMIT ? OFFSET ?`, tryout.ID, perPage, (page-1)*perPage).Scan(&rows).Error
	if err != nil {
		serverError(c, "participants: list", err)
		return
	}

	items := make([]gin.H, len(rows))
	for i, r := range rows {
		items[i] = gin.H{
			"session_id": r.SessionID, "token": r.Token, "user": gin.H{"id": r.UserID, "name": r.Name, "email": r.Email},
			"status": r.Status, "started_at": timeString(r.StartedAt), "completed_at": timeStringPtr(r.CompletedAt),
			"finish_reason": r.FinishReason, "total_score": r.TotalScore, "cefr_level": r.CefrLevel,
			"listening_score": r.ListeningScore, "structure_score": r.StructureScore, "reading_score": r.ReadingScore, "strikes": r.Strikes,
		}
	}

	jsend.Success(c, http.StatusOK, gin.H{
		"items": items, "meta": pageMeta(page, perPage, int64(summary.Attempts)),
		"summary": gin.H{
			"attempts": summary.Attempts, "completed": summary.Completed, "average_total": summary.AverageTotal,
			"average_by_section": gin.H{"listening": summary.AverageListening, "structure": summary.AverageStructure, "reading": summary.AverageReading},
			"cefr_distribution":  distribution,
		},
	})
}

// AdminItemStats: GET /api/admin/tryouts/:tryout/item-stats.
func (h *Handler) AdminItemStats(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}

	completed, items, err := h.exams().ItemStats(c.Request.Context(), tryout.ID)
	if err != nil {
		serverError(c, "item stats", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"completed_sessions": completed, "items": items})
}
