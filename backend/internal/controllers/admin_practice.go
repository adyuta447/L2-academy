package controllers

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
)

func setView(s *models.PracticeSet) gin.H {
	var audio *string
	if s.AudioPath != nil {
		u := "/api/admin/practice-sets/" + strconv.FormatUint(uint64(s.ID), 10) + "/audio"
		audio = &u
	}

	return gin.H{
		"id": s.ID, "skill": s.Skill, "title": s.Title, "passage": s.Passage, "transcript": s.Transcript, "audio_url": audio,
		"level_rules": s.LevelRules, "active": s.Active, "published_at": timeStringPtr(s.PublishedAt),
	}
}

func draftQuestionViews(questions []models.PracticeQuestion) []gin.H {
	out := make([]gin.H, len(questions))
	for i, q := range questions {
		out[i] = gin.H{
			"id": q.ID, "position": q.Position, "type": q.Type, "prompt": q.Prompt, "options": q.Options,
			"correct_index": q.CorrectIndex, "accepted": q.Accepted, "explanation": q.Explanation,
		}
	}

	return out
}

// replySet answers with a set and its questions, keys included.
func (ct *Controller) replySet(c *gin.Context, status int, id uint) {
	set, questions, err := ct.Services.Admin.PracticeSet(c.Request.Context(), id)
	if err != nil {
		fail(c, "admin practice set", err)
		return
	}

	jsend.Success(c, status, gin.H{"set": setView(set), "questions": draftQuestionViews(questions)})
}

// AdminPracticeIndex: GET /api/admin/practice-sets?skill=.
func (ct *Controller) AdminPracticeIndex(c *gin.Context) {
	sets, err := ct.Services.Admin.PracticeSets(c.Request.Context(), c.Query("skill"))
	if err != nil {
		serverError(c, "admin practice sets", err)
		return
	}

	views := make([]gin.H, len(sets))
	for i := range sets {
		views[i] = setView(&sets[i])
	}

	jsend.Success(c, http.StatusOK, gin.H{"sets": views})
}

// AdminPracticeShow: GET /api/admin/practice-sets/:set.
func (ct *Controller) AdminPracticeShow(c *gin.Context) {
	ct.replySet(c, http.StatusOK, pathID(c, "set"))
}

type setRequest struct {
	Skill      string             `json:"skill" binding:"required"`
	Title      string             `json:"title" binding:"required,max=255"`
	Passage    *string            `json:"passage" binding:"omitempty,max=20000"`
	Transcript *string            `json:"transcript" binding:"omitempty,max=20000"`
	LevelRules []models.LevelRule `json:"level_rules" binding:"max=4"`
	Active     bool               `json:"active"`
}

func (ct *Controller) saveSet(c *gin.Context, id uint, status int) {
	var req setRequest
	if !bindJSON(c, &req) {
		return
	}

	set, err := ct.Services.Admin.SavePracticeSet(c.Request.Context(), id, services.SetInput{
		Skill: req.Skill, Title: req.Title, Passage: req.Passage, Transcript: req.Transcript, LevelRules: req.LevelRules, Active: req.Active,
	})
	if err != nil {
		fail(c, "admin practice save", err)
		return
	}

	ct.replySet(c, status, set.ID)
}

// AdminPracticeStore: POST /api/admin/practice-sets creates a draft.
func (ct *Controller) AdminPracticeStore(c *gin.Context) { ct.saveSet(c, 0, http.StatusCreated) }

// AdminPracticeUpdate: PUT /api/admin/practice-sets/:set edits a draft, publishes it or takes it down.
func (ct *Controller) AdminPracticeUpdate(c *gin.Context) {
	id := pathID(c, "set")
	if id == 0 {
		jsend.FailMessage(c, http.StatusNotFound, "Exercise not found.")
		return
	}

	ct.saveSet(c, id, http.StatusOK)
}

type setQuestionsRequest struct {
	Questions []struct {
		Type         string   `json:"type" binding:"required"`
		Prompt       string   `json:"prompt" binding:"max=2000"`
		Options      []string `json:"options" binding:"max=6,dive,max=500"`
		CorrectIndex *int     `json:"correct_index"`
		Accepted     []string `json:"accepted" binding:"max=20,dive,max=500"`
		Explanation  string   `json:"explanation" binding:"max=5000"`
	} `json:"questions" binding:"required,max=100,dive"`
}

// AdminPracticeQuestions: PUT /api/admin/practice-sets/:set/questions replaces a draft's questions.
func (ct *Controller) AdminPracticeQuestions(c *gin.Context) {
	var req setQuestionsRequest
	if !bindJSON(c, &req) {
		return
	}

	in := make([]services.QuestionDraft, len(req.Questions))
	for i, q := range req.Questions {
		in[i] = services.QuestionDraft{
			Type: q.Type, Prompt: q.Prompt, Options: q.Options, CorrectIndex: q.CorrectIndex, Accepted: q.Accepted, Explanation: q.Explanation,
		}
	}
	id := pathID(c, "set")
	if err := ct.Services.Admin.ReplacePracticeQuestions(c.Request.Context(), id, in); err != nil {
		fail(c, "admin practice questions", err)
		return
	}

	ct.replySet(c, http.StatusOK, id)
}

// AdminPracticeAudioUpload: POST /api/admin/practice-sets/:set/audio takes an mp3, wav or ogg up to 20 MiB.
func (ct *Controller) AdminPracticeAudioUpload(c *gin.Context) {
	file, ext, ok := readAudio(c)
	if !ok {
		return
	}
	defer file.Close()

	id := pathID(c, "set")
	if err := ct.Services.Admin.ReplacePracticeAudio(c.Request.Context(), id, ext, io.LimitReader(file, maxAudioBytes)); err != nil {
		fail(c, "admin practice audio", err)
		return
	}

	ct.replySet(c, http.StatusOK, id)
}

// AdminPracticeAudio: GET /api/admin/practice-sets/:set/audio (not JSend).
func (ct *Controller) AdminPracticeAudio(c *gin.Context) {
	set, _, err := ct.Services.Admin.PracticeSet(c.Request.Context(), pathID(c, "set"))
	if err != nil {
		fail(c, "admin practice audio", err)
		return
	}
	if set.AudioPath == nil {
		jsend.FailMessage(c, http.StatusNotFound, "This exercise has no audio.")
		return
	}

	ct.serveMedia(c, *set.AudioPath)
}

// AdminPracticeDuplicate: POST /api/admin/practice-sets/:set/duplicate copies a set into a new draft.
func (ct *Controller) AdminPracticeDuplicate(c *gin.Context) {
	set, err := ct.Services.Admin.DuplicatePracticeSet(c.Request.Context(), pathID(c, "set"))
	if err != nil {
		fail(c, "admin practice duplicate", err)
		return
	}

	ct.replySet(c, http.StatusCreated, set.ID)
}

// AdminPracticeDestroy: DELETE /api/admin/practice-sets/:set removes a draft.
func (ct *Controller) AdminPracticeDestroy(c *gin.Context) {
	if err := ct.Services.Admin.DeletePracticeSet(c.Request.Context(), pathID(c, "set")); err != nil {
		fail(c, "admin practice destroy", err)
		return
	}

	jsend.Success(c, http.StatusOK, nil)
}
