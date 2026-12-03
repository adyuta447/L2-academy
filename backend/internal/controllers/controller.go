// Package controllers handles HTTP: it reads requests, calls a service and writes the JSend response.
package controllers

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/mail"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/storage"
)

const (
	defaultPerPage = 20
	maxPerPage     = 100
)

// Controller carries what the HTTP layer needs; anything about data goes through Services.
type Controller struct {
	Services *services.Services
	Config   config.Config
	Limits   *middleware.Limits
	Storage  storage.Storage // only to stream files; writing them is a service's job
}

// New wires the controller and the services behind it.
func New(store *repositories.Store, cfg config.Config, tokens *auth.Tokens, mailer mail.Sender, limits *middleware.Limits, files storage.Storage) *Controller {
	return &Controller{
		Services: services.New(store, cfg, tokens, mailer, files),
		Config:   cfg, Limits: limits, Storage: files,
	}
}

// serverError logs err with its operation and replies the generic 500. It is the single place an
// unexpected error is handled, so callers return right after it without logging again.
func serverError(c *gin.Context, op string, err error) {
	slog.Error(op, "error", err, "method", c.Request.Method, "path", c.Request.URL.Path)
	jsend.Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
}

// fail turns a service error into its response; anything it does not recognise is a 500.
func fail(c *gin.Context, op string, err error) {
	var notFound *services.NotFoundError
	var forbidden *services.ForbiddenError
	var conflict *services.ConflictError
	var invalid services.ValidationError

	switch {
	case errors.As(err, &notFound):
		jsend.FailMessage(c, http.StatusNotFound, notFound.Message)
	case errors.As(err, &forbidden):
		jsend.FailRedirect(c, http.StatusForbidden, forbidden.Message, forbidden.Redirect)
	case errors.As(err, &conflict) && conflict.Redirect != "":
		jsend.FailRedirect(c, http.StatusConflict, conflict.Message, conflict.Redirect)
	case errors.As(err, &conflict):
		jsend.FailMessage(c, http.StatusConflict, conflict.Message)
	case errors.As(err, &invalid):
		jsend.Fail(c, http.StatusUnprocessableEntity, invalid)
	case errors.Is(err, services.ErrTooManyEvents):
		jsend.FailMessage(c, http.StatusTooManyRequests, "Too many events.")
	default:
		serverError(c, op, err)
	}
}

// pathID reads a numeric path parameter. Anything else is 0, which no service finds.
func pathID(c *gin.Context, name string) uint {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		return 0
	}

	return uint(id)
}

// pageParams reads ?page and ?per_page (A-32). A bad value is a 422 rather than a silent default,
// so a client bug shows up instead of quietly paging wrong.
func pageParams(c *gin.Context) (page, perPage int, ok bool) {
	page, perPage = 1, defaultPerPage
	problems := gin.H{}

	if v := c.Query("page"); v != "" {
		if n, err := strconv.Atoi(v); err != nil || n < 1 {
			problems["page"] = "The page must be at least 1."
		} else {
			page = n
		}
	}
	if v := c.Query("per_page"); v != "" {
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > maxPerPage {
			problems["per_page"] = "The per page must be between 1 and 100."
		} else {
			perPage = n
		}
	}

	if len(problems) > 0 {
		jsend.Fail(c, http.StatusUnprocessableEntity, problems)
		return 0, 0, false
	}

	return page, perPage, true
}

func pageMeta(page, perPage int, total int64) gin.H {
	return gin.H{"page": page, "per_page": perPage, "total": total}
}

// timeString formats a time the way every payload does: RFC3339 in UTC, ending in Z (A-33).
func timeString(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func timeStringPtr(t *time.Time) *string {
	if t == nil {
		return nil
	}

	s := timeString(*t)

	return &s
}

// Health: GET /api/health reports whether the API and its database are reachable.
func (ct *Controller) Health(c *gin.Context) {
	if err := ct.Services.Ping(c.Request.Context()); err != nil {
		slog.Error("health check: database unreachable", "error", err)
		jsend.Error(c, http.StatusServiceUnavailable, "Database unavailable.", "database_unavailable")

		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"database": "ok"})
}
