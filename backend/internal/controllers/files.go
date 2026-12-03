package controllers

import (
	"errors"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/storage"
)

// Only avatars are public. Audio and everything else is served through its own authorised endpoint.
var publicFile = regexp.MustCompile(`^avatars/[A-Za-z0-9-]+\.(png|jpg|webp)$`)

var imageTypes = map[string]string{".png": "image/png", ".jpg": "image/jpeg", ".webp": "image/webp"}

// ServeFile: GET /api/files/*path serves public avatar images.
func (ct *Controller) ServeFile(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("path"), "/")
	notFound := func() { jsend.FailMessage(c, http.StatusNotFound, "Not found.") }

	if !publicFile.MatchString(key) {
		notFound()
		return
	}

	f, err := ct.Storage.Open(key)
	if errors.Is(err, storage.ErrNotFound) {
		notFound()
		return
	}
	if err != nil {
		serverError(c, "serve file: open", err)
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		serverError(c, "serve file: stat", err)
		return
	}

	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", imageTypes[key[strings.LastIndex(key, "."):]])
	// File names carry a random suffix and are never reused, so they can be cached for good.
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(c.Writer, c.Request, "", info.ModTime(), f)
}
