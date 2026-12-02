package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/exam"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
)

const maxEventMeta = 1024

type answerRequest struct {
	QuestionID       uint    `json:"question_id" binding:"required"`
	Answer           *string `json:"answer" binding:"omitempty,oneof=A B C D"`
	IsFlagged        bool    `json:"is_flagged"`
	TimeSpentSeconds int     `json:"time_spent_seconds" binding:"gte=0,lte=86400"`
	CurrentIndex     int     `json:"current_index" binding:"gte=0"`
}

func (r answerRequest) answer() exam.Answer {
	return exam.Answer{QuestionID: r.QuestionID, Answer: r.Answer, IsFlagged: r.IsFlagged, TimeSpentSeconds: r.TimeSpentSeconds}
}

type batchAnswer struct {
	QuestionID       uint    `json:"question_id" binding:"required"`
	Answer           *string `json:"answer" binding:"omitempty,oneof=A B C D"`
	IsFlagged        bool    `json:"is_flagged"`
	TimeSpentSeconds int     `json:"time_spent_seconds" binding:"gte=0,lte=86400"`
}

func answersOf(in []batchAnswer) []exam.Answer {
	out := make([]exam.Answer, len(in))
	for i, a := range in {
		out[i] = exam.Answer{QuestionID: a.QuestionID, Answer: a.Answer, IsFlagged: a.IsFlagged, TimeSpentSeconds: a.TimeSpentSeconds}
	}

	return out
}

// ExamShow: GET /api/exams/:token.
func (h *Handler) ExamShow(c *gin.Context) {
	st, err := h.exams().State(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"))
	if err != nil {
		writeExamError(c, "exam show", err)
		return
	}

	jsend.Success(c, http.StatusOK, st)
}

// ExamAnswer: POST /api/exams/:token/answer autosaves one question.
func (h *Handler) ExamAnswer(c *gin.Context) {
	var req answerRequest
	if !bindJSON(c, &req) {
		return
	}

	remaining, err := h.exams().SaveAnswer(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), req.answer(), req.CurrentIndex)
	if err != nil {
		writeExamError(c, "exam answer", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"saved": true, "remaining_seconds": remaining})
}

type nextSectionRequest struct {
	SectionID uint          `json:"section_id" binding:"required"`
	Answers   []batchAnswer `json:"answers" binding:"omitempty,max=60,dive"`
}

// ExamNextSection: POST /api/exams/:token/next-section.
func (h *Handler) ExamNextSection(c *gin.Context) {
	var req nextSectionRequest
	if !bindJSON(c, &req) {
		return
	}

	out, err := h.exams().NextSection(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), req.SectionID, answersOf(req.Answers))
	if err != nil {
		writeExamError(c, "exam next section", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

type finishRequest struct {
	Answers []batchAnswer `json:"answers" binding:"omitempty,max=60,dive"`
}

// ExamFinish: POST /api/exams/:token/finish.
func (h *Handler) ExamFinish(c *gin.Context) {
	var req finishRequest
	if !bindOptionalJSON(c, &req) {
		return
	}

	out, err := h.exams().Finish(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), answersOf(req.Answers))
	if err != nil {
		writeExamError(c, "exam finish", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

type eventRequest struct {
	Type       string          `json:"type" binding:"required,oneof=visibility_hidden window_blur fullscreen_exit copy_attempt paste_attempt context_menu audio_play audio_ended"`
	StimulusID *uint           `json:"stimulus_id"`
	Meta       json.RawMessage `json:"meta"`
}

// ExamEvent: POST /api/exams/:token/events.
func (h *Handler) ExamEvent(c *gin.Context) {
	user := middleware.CurrentUser(c)
	if h.limited(c, "events:"+strconv.FormatUint(uint64(user.ID), 10)+":"+c.Param("token"), 60, time.Minute) {
		return
	}

	var req eventRequest
	if !bindJSON(c, &req) {
		return
	}

	if len(req.Meta) > maxEventMeta || (len(req.Meta) > 0 && string(req.Meta) != "null" && req.Meta[0] != '{') {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"meta": "The meta must be an object of at most 1024 bytes."})
		return
	}
	if string(req.Meta) == "null" {
		req.Meta = nil
	}

	out, err := h.exams().RecordEvent(c.Request.Context(), user.ID, c.Param("token"), exam.EventInput{Type: req.Type, StimulusID: req.StimulusID, Meta: req.Meta})
	if err != nil {
		writeExamError(c, "exam event", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

// ExamAudio: GET /api/exams/:token/stimuli/:stimulus/audio streams the listening audio (not JSend).
func (h *Handler) ExamAudio(c *gin.Context) {
	id, ok := paramID(c, "stimulus", "Stimulus not found.")
	if !ok {
		return
	}

	key, err := h.exams().AudioStimulus(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), id)
	if err != nil {
		writeExamError(c, "exam audio", err)
		return
	}

	h.serveAudio(c, key)
}
