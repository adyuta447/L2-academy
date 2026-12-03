package controllers

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"path"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/storage"
)

// mediaDeadline replaces the server's short read/write timeouts for large files.
const mediaDeadline = 30 * time.Minute

var mediaContentTypes = map[string]string{
	".mp3": "audio/mpeg", ".wav": "audio/wav", ".ogg": "audio/ogg", ".mp4": "video/mp4", ".webm": "video/webm",
}

// serveMedia streams a stored audio or video file with Range support, which browsers need to play and seek.
// Callers have already checked that the user may have it.
func (ct *Controller) serveMedia(c *gin.Context, key string) {
	f, err := ct.Storage.Open(key)
	if errors.Is(err, storage.ErrNotFound) {
		jsend.FailMessage(c, http.StatusNotFound, "The media file was not found.")
		return
	}
	if err != nil {
		serverError(c, "serve media: open", err)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		serverError(c, "serve media: stat", err)
		return
	}

	// Unsupported by test recorders, so the error is not interesting.
	_ = http.NewResponseController(c.Writer).SetWriteDeadline(time.Now().Add(mediaDeadline))
	c.Header("Content-Type", mediaContentTypes[path.Ext(key)])
	c.Header("Cache-Control", "private, no-store")
	c.Header("X-Content-Type-Options", "nosniff")
	http.ServeContent(c.Writer, c.Request, key, info.ModTime(), f)
}

// filePart returns the named file of a multipart request as a stream, so a large upload is never buffered to
// memory or /tmp. The body is capped at limit bytes.
func filePart(c *gin.Context, field string, limit int64) (*multipart.Part, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	_ = http.NewResponseController(c.Writer).SetReadDeadline(time.Now().Add(mediaDeadline))

	reader, err := c.Request.MultipartReader()
	if err != nil {
		return nil, err
	}
	for {
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			return nil, http.ErrMissingFile
		}
		if err != nil {
			return nil, err
		}
		if part.FormName() == field {
			return part, nil
		}
	}
}
