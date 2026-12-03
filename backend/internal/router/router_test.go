package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/controllers"
	"github.com/l2-academy/backend/internal/services"
)

func TestNotFoundAndMethodNotAllowedAreJSend(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := New(&controllers.Controller{Config: config.Config{TrustedProxies: []string{"127.0.0.1"}}, Services: &services.Services{}})

	tests := []struct {
		name, method, path string
		wantStatus         int
		wantBody           string
	}{
		{"unknown route", http.MethodGet, "/api/nope", 404, `{"status":"fail","data":{"message":"Not found."}}`},
		{"wrong method", http.MethodDelete, "/api/health", 405, `{"status":"fail","data":{"message":"Method not allowed."}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, http.NoBody))

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if got := w.Body.String(); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestPanicIsJSendErrorWithoutInternals(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gin.CustomRecovery(recoverJSON))
	r.GET("/boom", func(*gin.Context) { panic("secret internal detail") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/boom", http.NoBody))

	const want = `{"status":"error","message":"Internal server error.","code":"internal_error"}`
	if w.Code != http.StatusInternalServerError || w.Body.String() != want {
		t.Errorf("got %d %s, want 500 %s", w.Code, w.Body, want)
	}
}
