package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()

	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	return &buf
}

func loggedRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestLogger(), SecureHeaders())
	r.GET("/ok", func(c *gin.Context) { c.String(200, RequestID(c)) })
	r.GET("/boom", func(c *gin.Context) { c.Status(500) })

	return r
}

func TestRequestLogger(t *testing.T) {
	tests := []struct {
		name       string
		header     string
		wantEcho   bool
		wantStatus string
	}{
		{"a safe caller id is kept", "trace-123.ab_C", true, "level=INFO"},
		{"an unsafe id is replaced", "bad id with spaces", false, "level=INFO"},
		{"an over-long id is replaced", strings.Repeat("a", 65), false, "level=INFO"},
		{"no id gets a fresh one", "", false, "level=INFO"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := captureLogs(t)
			req := httptest.NewRequest(http.MethodGet, "/ok?signature=SECRET&token=abc", nil)
			req.Header.Set("Cookie", "l2_access=JWT.SECRET")
			req.Header.Set("Authorization", "Bearer SECRETBEARER")
			if tt.header != "" {
				req.Header.Set(RequestIDHeader, tt.header)
			}

			w := httptest.NewRecorder()
			loggedRouter().ServeHTTP(w, req)

			id := w.Header().Get(RequestIDHeader)
			if id == "" || w.Body.String() != id {
				t.Fatalf("response id %q, handler saw %q", id, w.Body.String())
			}
			if tt.wantEcho != (id == tt.header) {
				t.Errorf("id = %q, header was %q", id, tt.header)
			}
			if !safeRequestID.MatchString(id) {
				t.Errorf("id %q is not safe to log", id)
			}

			out := logs.String()
			for _, want := range []string{"request_id=" + id, "method=GET", "path=/ok", "status=200", tt.wantStatus} {
				if !strings.Contains(out, want) {
					t.Errorf("log %q lacks %q", out, want)
				}
			}
			for _, secret := range []string{"SECRET", "signature", "token=abc", "Bearer", "l2_access"} {
				if strings.Contains(out, secret) {
					t.Errorf("log leaks %q: %s", secret, out)
				}
			}
		})
	}
}

func TestRequestLoggerLogsServerErrorsAsErrors(t *testing.T) {
	logs := captureLogs(t)
	w := httptest.NewRecorder()
	loggedRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if !strings.Contains(logs.String(), "level=ERROR") || !strings.Contains(logs.String(), "status=500") {
		t.Errorf("log = %q", logs.String())
	}
}

func TestSecureHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	loggedRouter().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ok", nil))

	for k, want := range map[string]string{"X-Content-Type-Options": "nosniff", "Referrer-Policy": "same-origin", "Cache-Control": "no-store"} {
		if got := w.Header().Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
}
