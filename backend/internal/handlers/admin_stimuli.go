package handlers

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/storage"
	"github.com/l2-academy/backend/internal/toefl"
)

const maxAudioBytes = 20 << 20

// audioTypes maps the sniffed content type of an upload to the file extension it is stored under.
var audioTypes = map[string]string{"audio/mpeg": "mp3", "audio/wave": "wav", "application/ogg": "ogg"}

var audioContentTypes = map[string]string{".mp3": "audio/mpeg", ".wav": "audio/wav", ".ogg": "audio/ogg"}

func (h *Handler) stimulusView(tryoutID uint, s *models.Stimulus, questions int64) gin.H {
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

func (h *Handler) stimulusQuestions(c *gin.Context, id uint) (int64, bool) {
	var n int64
	if err := h.DB.WithContext(c.Request.Context()).Model(&models.Question{}).Where("stimulus_id = ?", id).Count(&n).Error; err != nil {
		serverError(c, "count stimulus questions", err)
		return 0, false
	}

	return n, true
}

// AdminStimulusIndex: GET …/sections/:section/stimuli.
func (h *Handler) AdminStimulusIndex(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	ctx := c.Request.Context()

	var stimuli []models.Stimulus
	if err := h.DB.WithContext(ctx).Where("section_id = ?", section.ID).Order("position, id").Find(&stimuli).Error; err != nil {
		serverError(c, "admin stimuli: list", err)
		return
	}

	var counts []struct {
		StimulusID uint
		N          int64
	}
	if err := h.DB.WithContext(ctx).Raw(`SELECT stimulus_id, count(*) AS n FROM questions WHERE section_id = ? AND stimulus_id IS NOT NULL GROUP BY 1`, section.ID).Scan(&counts).Error; err != nil {
		serverError(c, "admin stimuli: counts", err)
		return
	}
	perStimulus := map[uint]int64{}
	for _, r := range counts {
		perStimulus[r.StimulusID] = r.N
	}

	has, err := h.hasSessions(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin stimuli: sessions", err)
		return
	}
	rows, err := h.questionCounts(ctx, tryout.ID)
	if err != nil {
		serverError(c, "admin stimuli: question counts", err)
		return
	}

	views := make([]gin.H, len(stimuli))
	for i := range stimuli {
		views[i] = h.stimulusView(tryout.ID, &stimuli[i], perStimulus[stimuli[i].ID])
	}

	jsend.Success(c, http.StatusOK, gin.H{"tryout": tryoutHeader(tryout, has), "section": sectionView(*section, rows), "stimuli": views})
}

type stimulusRequest struct {
	Kind                 string  `json:"kind" binding:"required,oneof=audio passage"`
	Title                *string `json:"title" binding:"omitempty,max=255"`
	Passage              *string `json:"passage" binding:"omitempty,max=20000"`
	Transcript           *string `json:"transcript" binding:"omitempty,max=20000"`
	AudioDurationSeconds *int    `json:"audio_duration_seconds" binding:"omitempty,gte=1,lte=1800"`
	Position             *int    `json:"position" binding:"omitempty,gte=1"`
}

// stimulusProblems applies the per-section rules: listening takes audio, reading takes passages, structure takes none.
func stimulusProblems(kind string, req *stimulusRequest) gin.H {
	switch toefl.SectionKind(kind) {
	case toefl.Structure:
		return gin.H{"kind": "Structure questions do not use stimuli."}
	case toefl.Listening:
		if req.Kind != "audio" {
			return gin.H{"kind": "Listening stimuli must be audio."}
		}
	case toefl.Reading:
		if req.Kind != "passage" {
			return gin.H{"kind": "Reading stimuli must be passages."}
		}
		if blankToNil(req.Passage) == nil {
			return gin.H{"passage": "The passage field is required."}
		}
	}

	return nil
}

// AdminStimulusStore: POST …/sections/:section/stimuli.
func (h *Handler) AdminStimulusStore(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}

	var req stimulusRequest
	if !bindJSON(c, &req) {
		return
	}
	if problems := stimulusProblems(section.Kind, &req); problems != nil {
		jsend.Fail(c, http.StatusUnprocessableEntity, problems)
		return
	}

	row := models.Stimulus{SectionID: section.ID, Kind: req.Kind, Title: blankToNil(req.Title)}
	if req.Kind == "audio" {
		row.Transcript, row.AudioDurationSeconds = blankToNil(req.Transcript), req.AudioDurationSeconds
	} else {
		row.Passage = blankToNil(req.Passage)
	}

	ctx := c.Request.Context()
	if req.Position != nil {
		row.Position = *req.Position
	} else if err := h.DB.WithContext(ctx).Raw(`SELECT COALESCE(max(position), 0) + 1 FROM stimuli WHERE section_id = ?`, section.ID).Scan(&row.Position).Error; err != nil {
		serverError(c, "admin stimulus store: position", err)
		return
	}

	if err := h.DB.WithContext(ctx).Create(&row).Error; err != nil {
		serverError(c, "admin stimulus store", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"stimulus": h.stimulusView(tryout.ID, &row, 0)})
}

// AdminStimulusUpdate: PUT …/stimuli/:stimulus. The kind is fixed by the section, so it cannot change.
func (h *Handler) AdminStimulusUpdate(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	row, ok := h.loadStimulus(c, section.ID)
	if !ok {
		return
	}

	var req stimulusRequest
	if !bindJSON(c, &req) {
		return
	}
	if problems := stimulusProblems(section.Kind, &req); problems != nil {
		jsend.Fail(c, http.StatusUnprocessableEntity, problems)
		return
	}

	updates := map[string]any{"title": blankToNil(req.Title)}
	if row.Kind == "audio" {
		updates["transcript"] = blankToNil(req.Transcript)
		if req.AudioDurationSeconds != nil {
			updates["audio_duration_seconds"] = *req.AudioDurationSeconds
		}
	} else {
		updates["passage"] = blankToNil(req.Passage)
	}
	if req.Position != nil {
		updates["position"] = *req.Position
	}

	if err := h.DB.WithContext(c.Request.Context()).Model(row).Updates(updates).Error; err != nil {
		serverError(c, "admin stimulus update", err)
		return
	}
	if err := h.DB.WithContext(c.Request.Context()).First(row, row.ID).Error; err != nil {
		serverError(c, "admin stimulus update: reload", err)
		return
	}

	n, ok := h.stimulusQuestions(c, row.ID)
	if !ok {
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"stimulus": h.stimulusView(tryout.ID, row, n)})
}

// AdminStimulusDestroy: DELETE …/stimuli/:stimulus is refused while it still has questions or the test has attempts.
func (h *Handler) AdminStimulusDestroy(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	row, ok := h.loadStimulus(c, section.ID)
	if !ok {
		return
	}

	ctx := c.Request.Context()
	if has, err := h.hasSessions(ctx, tryout.ID); err != nil {
		serverError(c, "admin stimulus destroy: sessions", err)
		return
	} else if has {
		jsend.FailMessage(c, http.StatusConflict, attemptsMessage)
		return
	}

	n, ok := h.stimulusQuestions(c, row.ID)
	if !ok {
		return
	}
	if n > 0 {
		jsend.FailMessage(c, http.StatusConflict, "This stimulus still has questions. Delete or move them first.")
		return
	}

	if err := h.DB.WithContext(ctx).Delete(row).Error; err != nil {
		serverError(c, "admin stimulus destroy", err)
		return
	}

	if row.AudioPath != nil {
		h.releaseAudio(ctx, *row.AudioPath)
	}
	jsend.Success(c, http.StatusOK, nil)
}

// AdminStimulusAudioUpload: POST …/stimuli/:stimulus/audio takes an mp3, wav or ogg up to 20 MiB.
func (h *Handler) AdminStimulusAudioUpload(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	row, ok := h.loadStimulus(c, section.ID)
	if !ok {
		return
	}

	invalid := func(field, msg string) { jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{field: msg}) }
	if row.Kind != "audio" {
		invalid("audio", "Only audio stimuli take an audio file.")
		return
	}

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

	key := fmt.Sprintf("audio/%d-%s.%s", row.ID, strings.ToLower(rand.Text()), ext)
	if err := h.Storage.Put(key, io.LimitReader(file, maxAudioBytes)); err != nil {
		serverError(c, "admin audio upload: store", err)
		return
	}

	ctx := c.Request.Context()
	oldKey := ""
	if row.AudioPath != nil {
		oldKey = *row.AudioPath
	}

	// A new file's length is unknown unless the admin says so; keeping the old length would mislabel it.
	if err := h.DB.WithContext(ctx).Model(row).Updates(map[string]any{"audio_path": key, "audio_duration_seconds": duration}).Error; err != nil {
		if derr := h.Storage.Delete(key); derr != nil {
			slog.Error("admin audio upload: clean up after failed save", "key", key, "error", derr)
		}
		serverError(c, "admin audio upload: save", err)
		return
	}

	h.releaseAudio(ctx, oldKey)
	if err := h.DB.WithContext(ctx).First(row, row.ID).Error; err != nil {
		serverError(c, "admin audio upload: reload", err)
		return
	}

	count, ok := h.stimulusQuestions(c, row.ID)
	if !ok {
		return
	}
	jsend.Success(c, http.StatusOK, gin.H{"stimulus": h.stimulusView(tryout.ID, row, count)})
}

// AdminStimulusAudio: GET …/stimuli/:stimulus/audio plays the stored file for the admin (not JSend).
func (h *Handler) AdminStimulusAudio(c *gin.Context) {
	tryout, ok := h.loadTryout(c)
	if !ok {
		return
	}
	section, ok := h.loadSection(c, tryout.ID)
	if !ok {
		return
	}
	row, ok := h.loadStimulus(c, section.ID)
	if !ok {
		return
	}
	if row.AudioPath == nil {
		jsend.FailMessage(c, http.StatusNotFound, "This stimulus has no audio.")
		return
	}

	h.serveAudio(c, *row.AudioPath)
}

// serveAudio streams a stored audio file with Range support, which browsers need to play and seek.
func (h *Handler) serveAudio(c *gin.Context, key string) {
	f, err := h.Storage.Open(key)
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
