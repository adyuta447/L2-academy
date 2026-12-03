package controllers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/storage"
)

const maxAudioBytes = 20 << 20

// audioTypes maps the sniffed content type of an upload to the file extension it is stored under.
var audioTypes = map[string]string{"audio/mpeg": "mp3", "audio/wave": "wav", "application/ogg": "ogg"}

var audioContentTypes = map[string]string{".mp3": "audio/mpeg", ".wav": "audio/wav", ".ogg": "audio/ogg"}

func stimulusView(tryoutID uint, s *models.Stimulus, questions int64) gin.H {
	var audioURL *string
	if s.AudioPath != nil {
		u := fmt.Sprintf("/api/admin/tryouts/%d/sections/%d/stimuli/%d/audio", tryoutID, s.SectionID, s.ID)
		audioURL = &u
	}

	return gin.H{
		"id": s.ID, "kind": s.Kind, "position": s.Position, "title": s.Title, "passage": s.Passage,
		"transcript": s.Transcript, "audio_url": audioURL, "audio_duration_seconds": s.AudioDurationSeconds,
		"questions_count": questions,
	}
}

// AdminStimulusIndex: GET …/sections/:section/stimuli.
func (ct *Controller) AdminStimulusIndex(c *gin.Context) {
	tryout, section, ok := ct.loadSection(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	stimuli, err := ct.Services.Admin.Stimuli(ctx, section.ID)
	if err != nil {
		serverError(c, "admin stimuli", err)
		return
	}
	overview, err := ct.Services.Admin.Overview(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin stimuli", err)
		return
	}

	views := make([]gin.H, len(stimuli))
	for i := range stimuli {
		views[i] = stimulusView(tryout.ID, &stimuli[i].Stimulus, stimuli[i].Questions)
	}

	jsend.Success(c, http.StatusOK, gin.H{
		"tryout": tryoutHeader(tryout, overview.HasSessions), "section": sectionView(*section, overview.Counts), "stimuli": views,
	})
}

type stimulusRequest struct {
	Kind                 string  `json:"kind" binding:"required,oneof=audio passage"`
	Title                *string `json:"title" binding:"omitempty,max=255"`
	Passage              *string `json:"passage" binding:"omitempty,max=20000"`
	Transcript           *string `json:"transcript" binding:"omitempty,max=20000"`
	AudioDurationSeconds *int    `json:"audio_duration_seconds" binding:"omitempty,gte=1,lte=1800"`
	Position             *int    `json:"position" binding:"omitempty,gte=1"`
}

func (r stimulusRequest) input() services.StimulusInput {
	return services.StimulusInput{
		Kind: r.Kind, Title: r.Title, Passage: r.Passage, Transcript: r.Transcript,
		AudioDurationSeconds: r.AudioDurationSeconds, Position: r.Position,
	}
}

// AdminStimulusStore: POST …/sections/:section/stimuli.
func (ct *Controller) AdminStimulusStore(c *gin.Context) {
	tryout, section, ok := ct.loadSection(c)
	if !ok {
		return
	}

	var req stimulusRequest
	if !bindJSON(c, &req) {
		return
	}

	row, err := ct.Services.Admin.CreateStimulus(c.Request.Context(), section, req.input())
	if err != nil {
		fail(c, "admin stimulus store", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"stimulus": stimulusView(tryout.ID, row, 0)})
}

// AdminStimulusUpdate: PUT …/stimuli/:stimulus. The kind is fixed by the section, so it cannot change.
func (ct *Controller) AdminStimulusUpdate(c *gin.Context) {
	tryout, section, row, ok := ct.loadStimulus(c)
	if !ok {
		return
	}

	var req stimulusRequest
	if !bindJSON(c, &req) {
		return
	}

	n, err := ct.Services.Admin.UpdateStimulus(c.Request.Context(), section, row, req.input())
	if err != nil {
		fail(c, "admin stimulus update", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"stimulus": stimulusView(tryout.ID, row, n)})
}

// AdminStimulusDestroy: DELETE …/stimuli/:stimulus is refused while it still has questions or the test has attempts.
func (ct *Controller) AdminStimulusDestroy(c *gin.Context) {
	tryout, _, row, ok := ct.loadStimulus(c)
	if !ok {
		return
	}

	if err := ct.Services.Admin.DeleteStimulus(c.Request.Context(), tryout.ID, row); err != nil {
		fail(c, "admin stimulus destroy", err)
		return
	}

	jsend.Success(c, http.StatusOK, nil)
}

// AdminStimulusAudioUpload: POST …/stimuli/:stimulus/audio takes an mp3, wav or ogg up to 20 MiB.
func (ct *Controller) AdminStimulusAudioUpload(c *gin.Context) {
	tryout, _, row, ok := ct.loadStimulus(c)
	if !ok {
		return
	}
	if err := ct.Services.Admin.TakesAudio(row); err != nil {
		fail(c, "admin audio upload", err)
		return
	}

	invalid := func(field, msg string) { jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{field: msg}) }

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAudioBytes+multipartSlack)
	header, err := c.FormFile("audio")
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		invalid("audio", "The audio may not be greater than 20 MB.")
		return
	case errors.Is(err, http.ErrMissingFile), errors.Is(err, http.ErrNotMultipart):
		invalid("audio", "The audio field is required.")
		return
	case err != nil:
		jsend.FailMessage(c, http.StatusBadRequest, "The upload could not be read.")
		return
	}
	if header.Size > maxAudioBytes {
		invalid("audio", "The audio may not be greater than 20 MB.")
		return
	}

	var duration *int
	if v := strings.TrimSpace(c.PostForm("duration_seconds")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1800 {
			invalid("duration_seconds", "The duration seconds must be between 1 and 1800.")
			return
		}
		duration = &n
	}

	file, err := header.Open()
	if err != nil {
		serverError(c, "admin audio upload: open", err)
		return
	}
	defer file.Close()

	// Trust the bytes, never the client's file name or declared type.
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		serverError(c, "admin audio upload: read", err)
		return
	}
	ext, ok := audioTypes[http.DetectContentType(head[:n])]
	if !ok {
		invalid("audio", "The audio must be an MP3, WAV or OGG file.")
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		serverError(c, "admin audio upload: rewind", err)
		return
	}

	count, err := ct.Services.Admin.ReplaceAudio(c.Request.Context(), row, ext, duration, io.LimitReader(file, maxAudioBytes))
	if err != nil {
		serverError(c, "admin audio upload", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"stimulus": stimulusView(tryout.ID, row, count)})
}

// AdminStimulusAudio: GET …/stimuli/:stimulus/audio plays the stored file for the admin (not JSend).
func (ct *Controller) AdminStimulusAudio(c *gin.Context) {
	_, _, row, ok := ct.loadStimulus(c)
	if !ok {
		return
	}
	if row.AudioPath == nil {
		jsend.FailMessage(c, http.StatusNotFound, "This stimulus has no audio.")
		return
	}

	ct.serveAudio(c, *row.AudioPath)
}

// serveAudio streams a stored audio file with Range support, which browsers need to play and seek.
func (ct *Controller) serveAudio(c *gin.Context, key string) {
	f, err := ct.Storage.Open(key)
	if errors.Is(err, storage.ErrNotFound) {
		jsend.FailMessage(c, http.StatusNotFound, "The audio file was not found.")
		return
	}
	if err != nil {
		serverError(c, "serve audio: open", err)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		serverError(c, "serve audio: stat", err)
		return
	}

	c.Header("Content-Type", audioContentTypes[path.Ext(key)])
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Writer, c.Request, key, info.ModTime(), f)
}
