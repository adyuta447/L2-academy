package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
)

// LearnIndex: GET /api/learn?level=B1 lists the levels and the materials of one level.
func (ct *Controller) LearnIndex(c *gin.Context) {
	out, err := ct.Services.Learn.Index(c.Request.Context(), middleware.CurrentUser(c).ID, c.Query("level"))
	if err != nil {
		serverError(c, "learn index", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

// LearnShow: GET /api/learn/:lesson returns the material and records it as the last one opened.
func (ct *Controller) LearnShow(c *gin.Context) {
	out, err := ct.Services.Learn.Show(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "lesson"))
	if err != nil {
		fail(c, "learn show", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

// LearnVideo: GET /api/learn/:lesson/video streams the video of an open material (not JSend).
func (ct *Controller) LearnVideo(c *gin.Context) {
	key, err := ct.Services.Learn.Video(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "lesson"))
	if err != nil {
		fail(c, "learn video", err)
		return
	}

	ct.serveMedia(c, key)
}

type progressRequest struct {
	From int `json:"from" binding:"gte=0"`
	To   int `json:"to" binding:"required,gte=1"`
}

// LearnProgress: POST /api/learn/:lesson/progress reports a watched stretch of the video, in seconds.
func (ct *Controller) LearnProgress(c *gin.Context) {
	var req progressRequest
	if !bindJSON(c, &req) {
		return
	}

	out, err := ct.Services.Learn.ReportProgress(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "lesson"), req.From, req.To)
	if err != nil {
		fail(c, "learn progress", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

// LearnQuiz: GET /api/learn/:lesson/quiz returns the questions once the video has been watched.
func (ct *Controller) LearnQuiz(c *gin.Context) {
	out, err := ct.Services.Learn.Quiz(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "lesson"))
	if err != nil {
		fail(c, "learn quiz", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"questions": out})
}

type quizAnswerRequest struct {
	Selected *int `json:"selected" binding:"required"`
}

// LearnAnswer: POST /api/learn/:lesson/quiz/:question grades one question.
func (ct *Controller) LearnAnswer(c *gin.Context) {
	var req quizAnswerRequest
	if !bindJSON(c, &req) {
		return
	}

	out, err := ct.Services.Learn.Answer(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "lesson"), pathID(c, "question"), *req.Selected)
	if err != nil {
		fail(c, "learn answer", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}
