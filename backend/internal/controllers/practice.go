package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/services"
)

// sendPDF delivers a generated document as a download.
func sendPDF(c *gin.Context, name string, body []byte) {
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "application/pdf", body)
}

// PracticeIndex: GET /api/practice?skill=.
func (ct *Controller) PracticeIndex(c *gin.Context) {
	sets, err := ct.Services.Practice.List(c.Request.Context(), middleware.CurrentUser(c).ID, c.Query("skill"))
	if err != nil {
		fail(c, "practice index", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"sets": sets})
}

// PracticeShow: GET /api/practice/:set.
func (ct *Controller) PracticeShow(c *gin.Context) {
	set, err := ct.Services.Practice.Show(c.Request.Context(), pathID(c, "set"))
	if err != nil {
		fail(c, "practice show", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"set": set})
}

// PracticeAudio: GET /api/practice/:set/audio (not JSend).
func (ct *Controller) PracticeAudio(c *gin.Context) {
	key, err := ct.Services.Practice.Audio(c.Request.Context(), pathID(c, "set"))
	if err != nil {
		fail(c, "practice audio", err)
		return
	}

	ct.serveMedia(c, key)
}

type submissionRequest struct {
	AttemptID string `json:"attempt_id" binding:"required"`
	SetID     uint   `json:"set_id"` // placement test only
	Answers   []struct {
		QuestionID uint    `json:"question_id" binding:"required"`
		Selected   *int    `json:"selected"`
		Text       *string `json:"text"`
	} `json:"answers" binding:"max=100,dive"`
}

func (r submissionRequest) submission() services.Submission {
	out := services.Submission{Key: r.AttemptID, Answers: make([]services.SubmittedAnswer, len(r.Answers))}
	for i, a := range r.Answers {
		out.Answers[i] = services.SubmittedAnswer{QuestionID: a.QuestionID, Selected: a.Selected, Text: a.Text}
	}

	return out
}

func createdStatus(created bool) int {
	if created {
		return http.StatusCreated
	}

	return http.StatusOK
}

// PracticeSubmit: POST /api/practice/:set/attempts stores the final answers: 201 for a new sitting, 200 with
// the stored result when the attempt id was already submitted.
func (ct *Controller) PracticeSubmit(c *gin.Context) {
	var req submissionRequest
	if !bindJSON(c, &req) {
		return
	}

	result, created, err := ct.Services.Practice.Submit(c.Request.Context(), middleware.CurrentUser(c).ID, pathID(c, "set"), req.submission())
	if err != nil {
		fail(c, "practice submit", err)
		return
	}

	jsend.Success(c, createdStatus(created), gin.H{"result": result})
}

// PracticeResult: GET /api/practice-attempts/:attempt, for its owner or an admin.
func (ct *Controller) PracticeResult(c *gin.Context) {
	result, err := ct.Services.Practice.Result(c.Request.Context(), middleware.CurrentUser(c), pathID(c, "attempt"))
	if err != nil {
		fail(c, "practice result", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"result": result})
}

// PracticeExport: GET /api/practice/:set/export (PDF).
func (ct *Controller) PracticeExport(c *gin.Context) {
	id := pathID(c, "set")
	body, err := ct.Services.Practice.Export(c.Request.Context(), middleware.CurrentUser(c).ID, id)
	if err != nil {
		fail(c, "practice export", err)
		return
	}

	sendPDF(c, fmt.Sprintf("practice-%d.pdf", id), body)
}

// PretestShow: GET /api/pretest.
func (ct *Controller) PretestShow(c *gin.Context) {
	state, err := ct.Services.Practice.Pretest(c.Request.Context(), middleware.CurrentUser(c).ID)
	if err != nil {
		serverError(c, "pretest", err)
		return
	}

	jsend.Success(c, http.StatusOK, state)
}

// PretestAudio: GET /api/pretest/audio (not JSend).
func (ct *Controller) PretestAudio(c *gin.Context) {
	key, err := ct.Services.Practice.PretestAudio(c.Request.Context())
	if err != nil {
		fail(c, "pretest audio", err)
		return
	}

	ct.serveMedia(c, key)
}

// PretestSubmit: POST /api/pretest/attempts scores the placement test on the server.
func (ct *Controller) PretestSubmit(c *gin.Context) {
	var req submissionRequest
	if !bindJSON(c, &req) {
		return
	}

	result, created, err := ct.Services.Practice.SubmitPretest(c.Request.Context(), middleware.CurrentUser(c).ID, req.SetID, req.submission())
	if err != nil {
		fail(c, "pretest submit", err)
		return
	}

	jsend.Success(c, createdStatus(created), result)
}
