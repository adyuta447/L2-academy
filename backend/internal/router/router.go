// Package router wires the HTTP routes.
package router

import (
	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/handlers"
)

// New builds the Gin engine with every route under /api.
func New(h *handlers.Handler) *gin.Engine {
	if h.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	_ = r.SetTrustedProxies(nil)

	api := r.Group("/api")
	api.GET("/health", h.Health)

	return r
}
