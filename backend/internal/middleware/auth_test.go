package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/models"
)

func TestRequireAuthAndRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	serve := func(user *models.User, mw ...gin.HandlerFunc) *httptest.ResponseRecorder {
		r := gin.New()
		r.Use(func(c *gin.Context) {
			if user != nil {
				c.Set(userKey, user)
			}
		})
		r.GET("/", append(mw, func(c *gin.Context) { c.String(http.StatusOK, "ok") })...)

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", http.NoBody))

		return w
	}

	student := &models.User{ID: 1, Role: models.RoleUser}
	admin := &models.User{ID: 2, Role: models.RoleAdmin}

	tests := []struct {
		name     string
		user     *models.User
		mw       []gin.HandlerFunc
		want     int
		wantBody string
	}{
		{"anonymous is 401", nil, []gin.HandlerFunc{RequireAuth()}, 401,
			`{"status":"fail","data":{"message":"Please log in first.","redirect":"/login"}}`},
		{"user passes RequireAuth", student, []gin.HandlerFunc{RequireAuth()}, 200, "ok"},
		{"student on admin route is 403", student, []gin.HandlerFunc{RequireAuth(), RequireRole(models.RoleAdmin)}, 403,
			`{"status":"fail","data":{"message":"You do not have access to this page.","redirect":"/dashboard"}}`},
		{"admin on admin route", admin, []gin.HandlerFunc{RequireAuth(), RequireRole(models.RoleAdmin)}, 200, "ok"},
		{"RequireRole alone never lets anonymous in", nil, []gin.HandlerFunc{RequireRole(models.RoleAdmin)}, 403,
			`{"status":"fail","data":{"message":"You do not have access to this page.","redirect":"/dashboard"}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := serve(tt.user, tt.mw...)

			if w.Code != tt.want || w.Body.String() != tt.wantBody {
				t.Errorf("got %d %s\nwant %d %s", w.Code, w.Body, tt.want, tt.wantBody)
			}
		})
	}
}
