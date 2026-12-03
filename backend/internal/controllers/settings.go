package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
)

// ShowSecurity: GET /api/settings/security. The camelCase key is deliberate (A-31): the page spreads it into props as is.
func (ct *Controller) ShowSecurity(c *gin.Context) {
	jsend.Success(c, http.StatusOK, gin.H{"passwordRules": passwordRules})
}

type passwordRequest struct {
	CurrentPassword      string `json:"current_password" binding:"required"`
	Password             string `json:"password" binding:"required,min=8,max=72"`
	PasswordConfirmation string `json:"password_confirmation" binding:"required,eqfield=Password"`
}

// UpdatePassword: PUT /api/settings/password signs every other device out and gives this browser a fresh session.
func (ct *Controller) UpdatePassword(c *gin.Context) {
	var req passwordRequest
	if !bindJSON(c, &req) || rejectLongPassword(c, "password", req.Password) {
		return
	}

	refresh, err := c.Cookie(middleware.RefreshCookie)
	if err != nil {
		refresh = ""
	}

	session, err := ct.Services.Auth.ChangePassword(c.Request.Context(), middleware.CurrentUser(c), req.CurrentPassword, req.Password, refresh)
	if err != nil {
		fail(c, "update password", err)
		return
	}

	ct.setAuthCookies(c, session)
	jsend.Success(c, http.StatusOK, gin.H{"message": "Password updated."})
}
