package controllers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/services"
)

const maxEventMeta = 1024

type answerRequest struct {
	QuestionID       uint    `json:"question_id" binding:"required"`
	Answer           *string `json:"answer" binding:"omitempty,oneof=A B C D"`
	IsFlagged        bool    `json:"is_flagged"`
	TimeSpentSeconds int     `json:"time_spent_seconds" binding:"gte=0,lte=86400"`
	CurrentIndex     int     `json:"current_index" binding:"gte=0"`
}

func (r answerRequest) answer() services.Answer {
	return services.Answer{QuestionID: r.QuestionID, Answer: r.Answer, IsFlagged: r.IsFlagged, TimeSpentSeconds: r.TimeSpentSeconds}
}

type batchAnswer struct {
	QuestionID       uint    `json:"question_id" binding:"required"`
	Answer           *string `json:"answer" binding:"omitempty,oneof=A B C D"`
	IsFlagged        bool    `json:"is_flagged"`
	TimeSpentSeconds int     `json:"time_spent_seconds" binding:"gte=0,lte=86400"`
}

func answersOf(in []batchAnswer) []services.Answer {
	out := make([]services.Answer, len(in))
	for i, a := range in {
		out[i] = services.Answer{QuestionID: a.QuestionID, Answer: a.Answer, IsFlagged: a.IsFlagged, TimeSpentSeconds: a.TimeSpentSeconds}
	}

	return out
}

// TryoutToeflItpShow: GET /api/tryout_toefl_itp/:token.
func (ct *Controller) TryoutToeflItpShow(c *gin.Context) {
	st, err := ct.Services.TryoutToeflItp.State(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"))
	if err != nil {
		fail(c, "tryout_toefl_itp show", err)
		return
	}

	jsend.Success(c, http.StatusOK, st)
}

// TryoutToeflItpAnswer: POST /api/tryout_toefl_itp/:token/answer autosaves one question.
func (ct *Controller) TryoutToeflItpAnswer(c *gin.Context) {
	var req answerRequest
	if !bindJSON(c, &req) {
		return
	}

	remaining, err := ct.Services.TryoutToeflItp.SaveAnswer(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), req.answer(), req.CurrentIndex)
	if err != nil {
		fail(c, "tryout_toefl_itp answer", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"saved": true, "remaining_seconds": remaining})
}

type nextSectionRequest struct {
	SectionID uint          `json:"section_id" binding:"required"`
	Answers   []batchAnswer `json:"answers" binding:"omitempty,max=60,dive"`
}

// TryoutToeflItpNextSection: POST /api/tryout_toefl_itp/:token/next-section.
func (ct *Controller) TryoutToeflItpNextSection(c *gin.Context) {
	var req nextSectionRequest
	if !bindJSON(c, &req) {
		return
	}

	out, err := ct.Services.TryoutToeflItp.NextSection(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), req.SectionID, answersOf(req.Answers))
	if err != nil {
		fail(c, "tryout_toefl_itp next section", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

type finishRequest struct {
	Answers []batchAnswer `json:"answers" binding:"omitempty,max=60,dive"`
}

// TryoutToeflItpFinish: POST /api/tryout_toefl_itp/:token/finish.
func (ct *Controller) TryoutToeflItpFinish(c *gin.Context) {
	var req finishRequest
	if !bindOptionalJSON(c, &req) {
		return
	}

	out, err := ct.Services.TryoutToeflItp.Finish(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), answersOf(req.Answers))
	if err != nil {
		fail(c, "tryout_toefl_itp finish", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

type eventRequest struct {
	Type       string          `json:"type" binding:"required,oneof=visibility_hidden window_blur fullscreen_exit copy_attempt paste_attempt context_menu audio_play audio_ended"`
	StimulusID *uint           `json:"stimulus_id"`
	Meta       json.RawMessage `json:"meta"`
}

// TryoutToeflItpEvent: POST /api/tryout_toefl_itp/:token/events.
func (ct *Controller) TryoutToeflItpEvent(c *gin.Context) {
	user := middleware.CurrentUser(c)
	if ct.limited(c, "events:"+strconv.FormatUint(uint64(user.ID), 10)+":"+c.Param("token"), 60, time.Minute) {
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

	in := services.EventInput{Type: req.Type, StimulusID: req.StimulusID, Meta: req.Meta}
	out, err := ct.Services.TryoutToeflItp.RecordEvent(c.Request.Context(), user.ID, c.Param("token"), in)
	if err != nil {
		fail(c, "tryout_toefl_itp event", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

// TryoutToeflItpAudio: GET /api/tryout_toefl_itp/:token/stimuli/:stimulus/audio streams the listening audio (not JSend).
func (ct *Controller) TryoutToeflItpAudio(c *gin.Context) {
	id := pathID(c, "stimulus")
	if id == 0 {
		fail(c, "tryout_toefl_itp audio", services.ErrStimulusNotFound)
		return
	}

	key, err := ct.Services.TryoutToeflItp.AudioStimulus(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), id)
	if err != nil {
		fail(c, "tryout_toefl_itp audio", err)
		return
	}

	ct.serveMedia(c, key)
}

// TryoutToeflItpExport: GET /api/tryout_toefl_itp/:token/export?mode= (PDF).
func (ct *Controller) TryoutToeflItpExport(c *gin.Context) {
	mode := c.Query("mode")
	body, err := ct.Services.TryoutToeflItp.Export(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"), mode)
	if err != nil {
		fail(c, "tryout_toefl_itp export", err)
		return
	}

	sendPDF(c, "tryout-"+mode+".pdf", body)
}

// Result: GET /api/results/:token is the score page of a finished attempt.
func (ct *Controller) Result(c *gin.Context) {
	res, err := ct.Services.TryoutToeflItp.Result(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"))
	if err != nil {
		fail(c, "result", err)
		return
	}

	jsend.Success(c, http.StatusOK, res)
}

// Evaluation: GET /api/evaluations/:token is the answer review with explanations and cohort statistics.
func (ct *Controller) Evaluation(c *gin.Context) {
	res, err := ct.Services.TryoutToeflItp.Evaluation(c.Request.Context(), middleware.CurrentUser(c).ID, c.Param("token"))
	if err != nil {
		fail(c, "evaluation", err)
		return
	}

	jsend.Success(c, http.StatusOK, res)
}

// TryoutHistory: GET /api/tryouts/history lists the student's finished attempts, newest first.
func (ct *Controller) TryoutHistory(c *gin.Context) {
	page, perPage, ok := pageParams(c)
	if !ok {
		return
	}

	items, total, err := ct.Services.TryoutToeflItp.History(c.Request.Context(), middleware.CurrentUser(c).ID, page, perPage)
	if err != nil {
		serverError(c, "history", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"items": items, "meta": pageMeta(page, perPage, total)})
}
