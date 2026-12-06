package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/config"
)

// CORS lets the browser app (APP_URL) call the API directly with its cookies. Only that one origin is
// answered; a preflight from anywhere else gets no CORS headers, so the browser blocks it.
func CORS(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" || origin != cfg.AllowedOrigin {
			c.Next()
			return
		}

		h := c.Writer.Header()
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Credentials", "true")
		h.Add("Vary", "Origin")

		if c.Request.Method == http.MethodOptions {
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			h.Set("Access-Control-Max-Age", "600")
			c.AbortWithStatus(http.StatusNoContent)

			return
		}

		c.Next()
	}
}
