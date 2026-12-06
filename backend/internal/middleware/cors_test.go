package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/config"
)

func TestCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS(config.Config{AllowedOrigin: "http://localhost:3000"}))
	r.POST("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	do := func(method, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		return w
	}

	if w := do(http.MethodOptions, "http://localhost:3000"); w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" || w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Errorf("preflight from the app = %d %v", w.Code, w.Header())
	}
	if w := do(http.MethodPost, "http://localhost:3000"); w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Errorf("request from the app = %d %v", w.Code, w.Header())
	}
	if w := do(http.MethodOptions, "https://evil.test"); w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("another origin got CORS headers: %v", w.Header())
	}
	if w := do(http.MethodPost, ""); w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("no origin got CORS headers: %v", w.Header())
	}
}
