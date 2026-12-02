package handlers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
	"gorm.io/gorm"
)

// ShowSecurity: GET /api/settings/security. The camelCase key is deliberate (A-31): the page spreads it into props as is.
func (h *Handler) ShowSecurity(c *gin.Context) {
	jsend.Success(c, http.StatusOK, gin.H{"passwordRules": passwordRules})
}

type passwordRequest struct {
	CurrentPassword      string `json:"current_password" binding:"required"`
	Password             string `json:"password" binding:"required,min=8,max=72"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required,eqfield=Password"`
}

// UpdatePassword: PUT /api/settings/password signs every other device out and gives this browser a fresh session.
func (h *Handler) UpdatePassword(c *gin.Context) {
	var req passwordRequest
	if !bindJSON(c, &req) || rejectLongPassword(c, "password", req.Password) {
		return
	}

	ctx, user := c.Request.Context(), middleware.CurrentUser(c)

	if !auth.CheckPassword(user.Password, req.CurrentPassword) {
		jsend.Fail(c, http.StatusUnprocessableEntity, gin.H{"current_password": "The password is incorrect."})
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		serverError(c, "update password: hash", err)
		return
	}

	// Read before revoking so the new session keeps the "remember me" choice of the old one.
	remember := false
	if raw, err := c.Cookie(middleware.RefreshCookie); err == nil {
		remember = h.Auth.RememberOf(ctx, h.DB, raw)
	}

	err = h.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(user).Update("password", hash).Error; err != nil {
			return fmt.Errorf("save password: %w", err)
		}

		return h.Auth.RevokeAllForUser(ctx, tx, user.ID)
	})
	if err != nil {
		serverError(c, "update password: save", err)
		return
	}

	if _, _, err := h.startSession(c, user, remember); err != nil {
		serverError(c, "update password: new session", err)
		return
	}

	jsend.Success(c, http.StatusOK, gin.H{"message": "Password updated."})
}
