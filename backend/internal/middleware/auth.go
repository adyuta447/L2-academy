package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
)

// Cookie names shared by the middleware and the auth handlers.
const (
	AccessCookie  = "l2_access"
	RefreshCookie = "l2_refresh"
)

const userKey = "currentUser"

// Authenticate loads the user behind a valid access token (Bearer header first, then cookie).
// It never aborts: protected routes add RequireAuth. The role always comes from the database,
// never from the token claim, so demoting an admin takes effect immediately.
func Authenticate(accounts *services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if raw := accessToken(c); raw != "" {
			user, err := accounts.UserFromAccessToken(c.Request.Context(), raw)
			if err != nil { // a deleted user is simply anonymous; a database fault is worth a log line
				slog.Error("authenticate: load user", "error", err)
			}
			if user != nil {
				c.Set(userKey, user)
			}
		}

		c.Next()
	}
}

func accessToken(c *gin.Context) string {
	if h := c.GetHeader("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}

	raw, err := c.Cookie(AccessCookie)
	if err != nil {
		return ""
	}

	return raw
}

// CurrentUser returns the authenticated user, or nil for an anonymous request.
func CurrentUser(c *gin.Context) *models.User {
	if v, ok := c.Get(userKey); ok {
		if u, ok := v.(*models.User); ok {
			return u
		}
	}

	return nil
}

// RequireAuth answers 401 unless a user is authenticated.
func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if CurrentUser(c) == nil {
			jsend.FailRedirect(c, http.StatusUnauthorized, "Please log in first.", "/login")
			return
		}

		c.Next()
	}
}

// RequireRole answers 403 unless the authenticated user has role. Use it after RequireAuth.
func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if u := CurrentUser(c); u == nil || u.Role != role {
			jsend.FailRedirect(c, http.StatusForbidden, "You do not have access to this page.", "/dashboard")
			return
		}

		c.Next()
	}
}
