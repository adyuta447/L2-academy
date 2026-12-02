// Package handlers holds the HTTP handlers of the JSON API.
package handlers

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/mail"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/storage"
	"gorm.io/gorm"
)

// Handler carries the dependencies every handler needs.
type Handler struct {
	DB      *gorm.DB
	Config  config.Config
	Auth    *auth.Tokens
	Mail    mail.Sender
	Limits  *middleware.Limits
	Storage storage.Storage
}

// serverError logs err with its operation and replies the generic 500. It is the single place an
// unexpected error is handled, so callers return right after it without logging again.
func serverError(c *gin.Context, op string, err error) {
	slog.Error(op, "error", err, "method", c.Request.Method, "path", c.Request.URL.Path)
	jsend.Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
}

// Health: GET /api/health reports whether the API and its database are reachable.
func (h *Handler) Health(c *gin.Context) {
	db, err := h.DB.DB()
	if err == nil {
		err = db.PingContext(c.Request.Context())
	}

	if err != nil {
		slog.Error("health check: database unreachable", "error", err)
		jsend.Error(c, http.StatusServiceUnavailable, "Database unavailable.", "database_unavailable")

		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"database": "ok"})
}
