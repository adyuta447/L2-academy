package middleware

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/services"
)

// RequireFeature answers 403 unless one of the user's running grants includes feature. Use it after RequireAuth.
func RequireFeature(access *services.AccessService, feature string) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := access.Require(c.Request.Context(), CurrentUser(c), feature)

		var denied *services.ForbiddenError
		switch {
		case errors.As(err, &denied):
			jsend.FailRedirect(c, http.StatusForbidden, denied.Message, denied.Redirect)
		case err != nil:
			slog.Error("check access", "error", err, "path", c.Request.URL.Path)
			jsend.Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
		default:
			c.Next()
		}
	}
}
