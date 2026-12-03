package controllers

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
)

const maxVideoBytes = 200 << 20

// videoTypes maps the sniffed content type of an upload to the file extension it is stored under.
var videoTypes = map[string]string{"video/mp4": "mp4", "video/webm": "webm"}

func materialView(l *models.Lesson) gin.H {
	var video *string
	if l.VideoPath != nil {
		u := "/api/admin/materials/" + strconv.FormatUint(uint64(l.ID), 10) + "/video"
		video = &u
	}

	return gin.H{
		"id": l.ID, "skill": l.Skill, "level": l.Level, "position": l.Position, "title": l.Title, "intro": l.Intro,
		"minutes": l.Minutes, "published": l.Published, "video_url": video, "video_duration_seconds": l.VideoSeconds,
	}
}

func quizView(questions []models.LessonQuizQuestion) []gin.H {
	out := make([]gin.H, len(questions))
	for i, q := range questions {
		out[i] = gin.H{"id": q.ID, "prompt": q.Prompt, "options": q.Options, "correct_index": q.CorrectIndex, "explanation": q.Explanation}
	}

	return out
}

// AdminMaterialIndex: GET /api/admin/materials?skill=&level=.
func (ct *Controller) AdminMaterialIndex(c *gin.Context) {
	lessons, err := ct.Services.Admin.Materials(c.Request.Context(), c.Query("skill"), c.Query("level"))
	if err != nil {
		serverError(c, "admin materials", err)
		return
	}

	views := make([]gin.H, len(lessons))
	for i := range lessons {
		views[i] = materialView(&lessons[i])
	}

	jsend.Success(c, http.StatusOK, gin.H{"materials": views})
}

// AdminMaterialShow: GET /api/admin/materials/:lesson, with the quiz keys.
func (ct *Controller) AdminMaterialShow(c *gin.Context) {
	lesson, questions, err := ct.Services.Admin.Material(c.Request.Context(), pathID(c, "lesson"))
	if err != nil {
		fail(c, "admin material", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"material": materialView(lesson), "questions": quizView(questions)})
}

type materialRequest struct {
	Skill     string `json:"skill" binding:"required"`
	Level     string `json:"level" binding:"required"`
	Position  int    `json:"position" binding:"required"`
	Title     string `json:"title" binding:"required,max=255"`
	Intro     string `json:"intro" binding:"max=5000"`
	Minutes   int    `json:"minutes" binding:"gte=0,lte=600"`
	Published bool   `json:"published"`
}

func (ct *Controller) saveMaterial(c *gin.Context, id uint, status int) {
	var req materialRequest
	if !bindJSON(c, &req) {
		return
	}

	lesson, err := ct.Services.Admin.SaveMaterial(c.Request.Context(), id, services.MaterialInput{
		Skill: req.Skill, Level: req.Level, Position: req.Position, Title: req.Title, Intro: req.Intro,
		Minutes: req.Minutes, Published: req.Published,
	})
	if err != nil {
		fail(c, "admin material save", err)
		return
	}

	jsend.Success(c, status, gin.H{"material": materialView(lesson)})
}

// AdminMaterialStore: POST /api/admin/materials creates a draft.
func (ct *Controller) AdminMaterialStore(c *gin.Context) { ct.saveMaterial(c, 0, http.StatusCreated) }

// AdminMaterialUpdate: PUT /api/admin/materials/:lesson edits, publishes or unpublishes.
func (ct *Controller) AdminMaterialUpdate(c *gin.Context) {
	id := pathID(c, "lesson")
	if id == 0 {
		jsend.FailMessage(c, http.StatusNotFound, "Lesson not found.")
		return
	}

	ct.saveMaterial(c, id, http.StatusOK)
}

// AdminMaterialDestroy: DELETE /api/admin/materials/:lesson.
func (ct *Controller) AdminMaterialDestroy(c *gin.Context) {
	if err := ct.Services.Admin.DeleteMaterial(c.Request.Context(), pathID(c, "lesson")); err != nil {
		fail(c, "admin material destroy", err)
		return
	}

	jsend.Success(c, http.StatusOK, nil)
}

type materialQuizRequest struct {
	Questions []struct {
		Prompt       string   `json:"prompt" binding:"max=2000"`
		Options      []string `json:"options" binding:"max=6,dive,max=500"`
		CorrectIndex int      `json:"correct_index"`
		Explanation  string   `json:"explanation" binding:"max=5000"`
	} `json:"questions" binding:"required,max=3,dive"`
}

// AdminMaterialQuiz: PUT /api/admin/materials/:lesson/quiz sets the three questions.
func (ct *Controller) AdminMaterialQuiz(c *gin.Context) {
	var req materialQuizRequest
	if !bindJSON(c, &req) {
		return
	}

	in := make([]services.MaterialQuestion, len(req.Questions))
	for i, q := range req.Questions {
		in[i] = services.MaterialQuestion{Prompt: q.Prompt, Options: q.Options, CorrectIndex: q.CorrectIndex, Explanation: q.Explanation}
	}

	questions, err := ct.Services.Admin.ReplaceQuiz(c.Request.Context(), pathID(c, "lesson"), in)
	if err != nil {
		fail(c, "admin material quiz", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"questions": quizView(questions)})
}

// AdminMaterialVideoUpload: POST /api/admin/materials/:lesson/video?duration_seconds=N takes an MP4 or WebM
// of up to 200 MiB in the "video" field.
func (ct *Controller) AdminMaterialVideoUpload(c *gin.Context) {
	invalid := func(field, msg string) { jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{field: msg}) }

	seconds, err := strconv.Atoi(c.Query("duration_seconds"))
	if err != nil || seconds < 1 || seconds > 4*3600 {
		invalid("duration_seconds", "The duration seconds must be between 1 and 14400.")
		return
	}
	if _, _, err := ct.Services.Admin.Material(c.Request.Context(), pathID(c, "lesson")); err != nil {
		fail(c, "admin material video", err)
		return
	}

	part, err := filePart(c, "video", maxVideoBytes+multipartSlack)
	if err != nil {
		invalid("video", "The video field is required.")
		return
	}

	// Trust the bytes, never the client's file name or declared type.
	head := make([]byte, 512)
	n, err := io.ReadFull(part, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		jsend.FailMessage(c, http.StatusBadRequest, "The upload could not be read.")
		return
	}
	ext, ok := videoTypes[http.DetectContentType(head[:n])]
	if !ok {
		invalid("video", "The video must be an MP4 or WebM file.")
		return
	}

	lesson, err := ct.Services.Admin.ReplaceVideo(c.Request.Context(), pathID(c, "lesson"), ext, seconds,
		io.MultiReader(bytes.NewReader(head[:n]), part))
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		invalid("video", "The video may not be greater than 200 MB.")
		return
	}
	if err != nil {
		fail(c, "admin material video", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"material": materialView(lesson)})
}

// AdminMaterialVideo: GET /api/admin/materials/:lesson/video previews the stored file (not JSend).
func (ct *Controller) AdminMaterialVideo(c *gin.Context) {
	lesson, _, err := ct.Services.Admin.Material(c.Request.Context(), pathID(c, "lesson"))
	if err != nil {
		fail(c, "admin material video", err)
		return
	}
	if lesson.VideoPath == nil {
		jsend.FailMessage(c, http.StatusNotFound, "This material has no video.")
		return
	}

	ct.serveMedia(c, *lesson.VideoPath)
}
