//go:build integration

package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/seed"
	"github.com/l2-academy/backend/internal/services"
	"github.com/l2-academy/backend/internal/testutil"
)

// The role in the token is only a hint: the database decides.
func TestRoleComesFromTheDatabaseNotTheToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := testutil.Reset(t)
	if err := seed.Run(t.Context(), db, seed.Options{}); err != nil {
		t.Fatal(err)
	}

	tokens, err := auth.NewTokens("integration-test-secret-0123456789")
	if err != nil {
		t.Fatal(err)
	}

	var student models.User
	if err := db.Where("email = ?", "siswa1@l2-academy.test").Take(&student).Error; err != nil {
		t.Fatal(err)
	}
	sid := auth.NewSessionID()
	if err := db.Model(&student).UpdateColumn("session_id", sid).Error; err != nil {
		t.Fatal(err)
	}

	r := gin.New()
	r.GET("/admin", middleware.Authenticate(&services.AuthService{Store: repositories.New(db), Tokens: tokens}), middleware.RequireAuth(), middleware.RequireRole(models.RoleAdmin),
		func(c *gin.Context) { c.String(http.StatusOK, "admin area") })

	get := func(token string) int {
		req := httptest.NewRequest(http.MethodGet, "/admin", http.NoBody)
		req.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		return w.Code
	}

	forged := student
	forged.Role = models.RoleAdmin // a token that claims admin for a user who is a student in the database
	forgedToken, _, err := tokens.IssueAccess(&forged, sid)
	if err != nil {
		t.Fatal(err)
	}
	if code := get(forgedToken); code != http.StatusForbidden {
		t.Errorf("claim=admin, db=user: %d, want 403", code)
	}

	honest, _, err := tokens.IssueAccess(&student, sid)
	if err != nil {
		t.Fatal(err)
	}
	if code := get(honest); code != http.StatusForbidden {
		t.Errorf("student token on admin route: %d, want 403", code)
	}

	if err := db.Model(&student).Update("role", models.RoleAdmin).Error; err != nil {
		t.Fatal(err)
	}
	if code := get(honest); code != http.StatusOK {
		t.Errorf("after promotion in the database the same token: %d, want 200 (role is read live)", code)
	}

	if err := db.Delete(&student).Error; err != nil {
		t.Fatal(err)
	}
	if code := get(honest); code != http.StatusUnauthorized {
		t.Errorf("token of a deleted user: %d, want 401", code)
	}
}
