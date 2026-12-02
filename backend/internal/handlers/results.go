package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/exam"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
)

// Result: GET /api/results/:token is the score page of a finished attempt.
func (h *Handler) Result(c *gin.Context) {
	res, err := h.exams().Result(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"))
	if err != nil {
		writeExamError(c, "result", err)
		return
	}

	jsend.Success(c, http.StatusOK, res)
}

// Evaluation: GET /api/evaluations/:token is the answer review with explanations and cohort statistics.
func (h *Handler) Evaluation(c *gin.Context) {
	res, err := h.exams().Evaluation(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"))
	if err != nil {
		writeExamError(c, "evaluation", err)
		return
	}

	jsend.Success(c, http.StatusOK, res)
}

// TryoutHistory: GET /api/tryouts/history lists the student's finished attempts, newest first.
func (h *Handler) TryoutHistory(c *gin.Context) {
	page, perPage, ok := pageParams(c)
	if !ok {
		return
	}

	user, db := middleware.CurrentUser(c), h.DB.WithContext(c.Request.Context())
	const filter = `e.user_id = ? AND e.status = 'completed' AND e.score_report IS NOT NULL`

	var total int64
	if err := db.Raw(`SELECT count(*) FROM exam_sessions e WHERE `+filter, user.ID).Scan(&total).Error; err != nil {
		serverError(c, "history: count", err)
		return
	}

	var rows []struct {
		ID           uint
		Token        string
		TryoutID     uint
		Code         string
		Title        string
		TotalScore   int
		CefrLevel    string
		FinishReason string
		CompletedAt  time.Time
		ScoreReport  []byte
	}
	err := db.Raw(`
		SELECT e.id, e.token, e.tryout_id, t.code, t.title, e.total_score, e.cefr_level, e.finish_reason, e.completed_at, e.score_report
		FROM exam_sessions e JOIN tryouts t ON t.id = e.tryout_id
		WHERE `+filter+` ORDER BY e.completed_at DESC, e.id DESC LIMIT ? OFFSET ?`, user.ID, perPage, (page-1)*perPage).Scan(&rows).Error
	if err != nil {
		serverError(c, "history: list", err)
		return
	}

	items := make([]gin.H, 0, len(rows))
	for _, r := range rows {
		var report exam.Report
		if err := json.Unmarshal(r.ScoreReport, &report); err != nil {
			serverError(c, "history: decode score report", err)
			return
		}

		sections := make([]gin.H, len(report.Sections))
		var correct, wrong, unanswered, questions int
		for i, s := range report.Sections {
			sections[i] = gin.H{"kind": s.Kind, "title": s.Title, "scaled_score": s.ScaledScore, "correct": s.Correct, "total": s.TotalQuestions}
			correct, wrong, unanswered, questions = correct+s.Correct, wrong+s.Wrong, unanswered+s.Unanswered, questions+s.TotalQuestions
		}

		items = append(items, gin.H{
			"id": r.ID, "token": r.Token, "tryout": gin.H{"id": r.TryoutID, "code": r.Code, "title": r.Title},
			"total_score": r.TotalScore, "cefr_level": r.CefrLevel, "sections": sections,
			"correct_count": correct, "wrong_count": wrong, "unanswered_count": unanswered, "total_questions": questions,
			"accuracy": exam.Percent(correct, questions), "finish_reason": r.FinishReason, "completed_at": timeString(r.CompletedAt),
		})
	}

	jsend.Success(c, http.StatusOK, gin.H{"items": items, "meta": pageMeta(page, perPage, total)})
}
