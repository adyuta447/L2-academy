package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"gorm.io/gorm"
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
func Authenticate(db *gorm.DB, tokens *auth.Tokens) gin.HandlerFunc {
	return func(c *gin.Context) {
		if raw := accessToken(c); raw != "" {
			if user := loadUser(c, db, tokens, raw); user != nil {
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

func loadUser(c *gin.Context, db *gorm.DB, tokens *auth.Tokens, raw string) *models.User {
	claims, err := tokens.ParseAccess(raw)
	if err != nil {
		return nil
	}
	id, err := claims.UserID()
	if err != nil {
		return nil
	}

	var user models.User
	if err := db.WithContext(c.Request.Context()).Take(&user, id).Error; err != nil {
		// A deleted user is simply anonymous; a database fault is worth a log line.
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			slog.Error("authenticate: load user", "user_id", id, "error", err)
		}

		return nil
	}

	return &user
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
