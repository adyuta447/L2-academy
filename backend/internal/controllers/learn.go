package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
)

// LearnIndex: GET /api/learn?level=B1 lists the levels and the lessons of one level.
func (ct *Controller) LearnIndex(c *gin.Context) {
	out, err := ct.Services.Learn.Index(c.Request.Context(), middleware.CurrentUser(c).ID, c.Query("level"))
	if err != nil {
		serverError(c, "learn index", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

// LearnShow: GET /api/learn/:lesson returns the lesson (without quiz answers) and records the visit.
func (ct *Controller) LearnShow(c *gin.Context) {
	out, err := ct.Services.Learn.Show(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "lesson"))
	if err != nil {
		fail(c, "learn show", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}

type quizRequest struct {
	Answers map[string]int `json:"answers" binding:"required"`
}

// LearnQuiz: POST /api/learn/:lesson/quiz grades the quiz, records progress and the day's activity.
func (ct *Controller) LearnQuiz(c *gin.Context) {
	var req quizRequest
	if !bindJSON(c, &req) {
		return
	}

	out, err := ct.Services.Learn.Submit(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "lesson"), req.Answers)
	if err != nil {
		fail(c, "learn quiz", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}
