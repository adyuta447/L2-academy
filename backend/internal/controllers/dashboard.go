package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
)

// Dashboard: GET /api/dashboard.
func (ct *Controller) Dashboard(c *gin.Context) {
	out, err := ct.Services.Dashboard.Show(c.Request.Context(), middleware.CurrentUser(c))
	if err != nil {
		serverError(c, "dashboard", err)
		return
	}

	jsend.Success(c, http.StatusOK, out)
}
