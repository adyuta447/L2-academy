package middleware

import (
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/jsend"
)

// SameOrigin is the CSRF defence for cookie sessions. Every state-changing request must carry an
// Origin equal to APP_URL's origin, and a body must be JSON or multipart (so a plain HTML form
// cannot forge it). Bearer clients that send no auth cookie are not CSRF targets and are exempt.
func SameOrigin(cfg config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			c.Next()
			return
		}

		if usesBearerOnly(c) {
			c.Next()
			return
		}

		if c.GetHeader("Origin") != cfg.AllowedOrigin {
			jsend.FailMessage(c, http.StatusForbidden, "Cross-site request blocked.")
			return
		}

		// ContentLength is -1 for chunked bodies, so "!= 0" covers both known and unknown lengths.
		if c.Request.ContentLength != 0 {
			mediaType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
			if mediaType != "application/json" && mediaType != "multipart/form-data" {
				jsend.FailMessage(c, http.StatusUnsupportedMediaType, "Unsupported content type.")
				return
			}
		}

		c.Next()
	}
}

func usesBearerOnly(c *gin.Context) bool {
	if !strings.HasPrefix(c.GetHeader("Authorization"), "Bearer ") {
		return false
	}

	_, accessErr := c.Cookie(AccessCookie)
	_, refreshErr := c.Cookie(RefreshCookie)

	return accessErr != nil && refreshErr != nil
}
