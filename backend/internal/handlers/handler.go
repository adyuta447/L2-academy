// Package handlers holds the HTTP handlers of the JSON API.
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/config"
	"gorm.io/gorm"
)

// Handler carries the dependencies every handler needs.
type Handler struct {
	DB     *gorm.DB
	Config config.Config
}

// Health: GET /api/health reports whether the API and its database are reachable.
func (h *Handler) Health(c *gin.Context) {
	db, err := h.DB.DB()
	if err == nil {
		err = db.PingContext(c.Request.Context())
	}

	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "database": "unreachable"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok", "database": "ok"})
}
