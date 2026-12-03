package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/services"
)

func grantView(g models.AccessGrant) gin.H {
	return gin.H{
		"id": g.ID, "kind": g.Kind, "plan": g.Plan, "class_name": g.ClassName, "features": g.Scope(),
		"starts_at": timeString(g.StartsAt), "ends_at": timeString(g.EndsAt),
	}
}

// AdminGrantIndex: GET /api/admin/users/:user/access-grants.
func (ct *Controller) AdminGrantIndex(c *gin.Context) {
	grants, err := ct.Services.Access.Grants(c.Request.Context(), pathID(c, "user"))
	if err != nil {
		fail(c, "admin grants", err)
		return
	}

	views := make([]gin.H, len(grants))
	for i, g := range grants {
		views[i] = grantView(g)
	}

	jsend.Success(c, http.StatusOK, gin.H{"grants": views})
}

type grantRequest struct {
	Kind      string   `json:"kind" binding:"required"`
	Plan      *string  `json:"plan" binding:"omitempty,max=100"`
	ClassName *string  `json:"class_name" binding:"omitempty,max=255"`
	Features  []string `json:"features"`
	StartsAt  *string  `json:"starts_at"`
	EndsAt    *string  `json:"ends_at"`
}

// AdminGrantStore: POST /api/admin/users/:user/access-grants.
func (ct *Controller) AdminGrantStore(c *gin.Context) {
	var req grantRequest
	if !bindJSON(c, &req) {
		return
	}

	grant, err := ct.Services.Access.Create(c.Request.Context(), pathID(c, "user"), services.GrantInput{
		Kind: req.Kind, Plan: req.Plan, ClassName: req.ClassName, Features: req.Features, StartsAt: req.StartsAt, EndsAt: req.EndsAt,
	})
	if err != nil {
		fail(c, "admin grant store", err)
		return
	}

	jsend.Success(c, http.StatusCreated, gin.H{"grant": grantView(*grant)})
}

// AdminGrantDestroy: DELETE /api/admin/users/:user/access-grants/:grant ends the grant now.
func (ct *Controller) AdminGrantDestroy(c *gin.Context) {
	if err := ct.Services.Access.Revoke(c.Request.Context(), pathID(c, "user"), pathID(c, "grant")); err != nil {
		fail(c, "admin grant revoke", err)
		return
	}

	jsend.Success(c, http.StatusOK, nil)
}
