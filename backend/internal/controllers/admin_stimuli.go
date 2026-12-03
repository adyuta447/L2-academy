package controllers

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
)

const maxAudioBytes = 20 << 20

// audioTypes maps the sniffed content type of an upload to the file extension it is stored under.
var audioTypes = map[string]string{"audio/mpeg": "mp3", "audio/wave": "wav", "application/ogg": "ogg"}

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

	file, ext, ok := readAudio(c)
	if !ok {
		return
	}
	defer file.Close()

	var duration *int
	if v := strings.TrimSpace(c.PostForm("duration_seconds")); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1800 {
			jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"duration_seconds": "The duration seconds must be between 1 and 1800."})
			return
		}
		duration = &n
	}

	count, err := ct.Services.Admin.ReplaceAudio(c.Request.Context(), tryout.ID, row, ext, duration, io.LimitReader(file, maxAudioBytes))
	if err != nil {
		fail(c, "admin audio upload", err)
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

	ct.serveMedia(c, *row.AudioPath)
}

// readAudio returns the uploaded "audio" file and the extension its bytes call for. On failure it writes the
// reply and returns false; the caller closes the file.
func readAudio(c *gin.Context) (multipart.File, string, bool) {
	invalid := func(msg string) (multipart.File, string, bool) {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"audio": msg})
		return nil, "", false
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxAudioBytes+multipartSlack)
	header, err := c.FormFile("audio")
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return invalid("The audio may not be greater than 20 MB.")
	case errors.Is(err, http.ErrMissingFile), errors.Is(err, http.ErrNotMultipart):
		return invalid("The audio field is required.")
	case err != nil:
		jsend.FailMessage(c, http.StatusBadRequest, "The upload could not be read.")
		return nil, "", false
	}
	if header.Size > maxAudioBytes {
		return invalid("The audio may not be greater than 20 MB.")
	}

	file, err := header.Open()
	if err != nil {
		serverError(c, "read audio: open", err)
		return nil, "", false
	}

	// Trust the bytes, never the client's file name or declared type.
	head := make([]byte, 512)
	n, err := io.ReadFull(file, head)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		_ = file.Close()
		serverError(c, "read audio", err)

		return nil, "", false
	}
	ext, ok := audioTypes[http.DetectContentType(head[:n])]
	if !ok {
		_ = file.Close()
		return invalid("The audio must be an MP3, WAV or OGG file.")
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		_ = file.Close()
		serverError(c, "read audio: rewind", err)

		return nil, "", false
	}

	return file, ext, true
}
