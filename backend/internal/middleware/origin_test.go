package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/config"
)

func TestSameOrigin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SameOrigin(config.Config{AllowedOrigin: "http://localhost:3000"}))
	r.Any("/", func(c *gin.Context) { c.String(http.StatusOK, "ok") })

	const origin = "http://localhost:3000"
	json := map[string]string{"Content-Type": "application/json"}

	tests := []struct {
		name    string
		method  string
		body    io.Reader
		chunked bool
		headers map[string]string
		cookie  string
		want    int
	}{
		{"GET needs no origin", http.MethodGet, nil, false, nil, "", 200},
		{"HEAD needs no origin", http.MethodHead, nil, false, nil, "", 200},
		{"POST without origin", http.MethodPost, strings.NewReader("{}"), false, json, "", 403},
		{"POST from another site", http.MethodPost, strings.NewReader("{}"), false, merge(json, "Origin", "https://evil.test"), "", 403},
		{"POST with null origin", http.MethodPost, strings.NewReader("{}"), false, merge(json, "Origin", "null"), "", 403},
		{"POST same origin json", http.MethodPost, strings.NewReader("{}"), false, merge(json, "Origin", origin), "", 200},
		{"POST same origin json with charset", http.MethodPost, strings.NewReader("{}"), false,
			merge(map[string]string{"Content-Type": "application/json; charset=utf-8"}, "Origin", origin), "", 200},
		{"POST same origin multipart", http.MethodPost, strings.NewReader("x"), false,
			map[string]string{"Origin": origin, "Content-Type": "multipart/form-data; boundary=x"}, "", 200},
		{"POST same origin form post is blocked", http.MethodPost, strings.NewReader("a=1"), false,
			map[string]string{"Origin": origin, "Content-Type": "application/x-www-form-urlencoded"}, "", 415},
		{"POST same origin text/plain is blocked", http.MethodPost, strings.NewReader("a"), false,
			map[string]string{"Origin": origin, "Content-Type": "text/plain"}, "", 415},
		{"chunked text/plain is blocked", http.MethodPost, strings.NewReader("a"), true,
			map[string]string{"Origin": origin, "Content-Type": "text/plain"}, "", 415},
		{"POST same origin without a body", http.MethodPost, nil, false, map[string]string{"Origin": origin}, "", 200},
		{"DELETE from another site", http.MethodDelete, nil, false, map[string]string{"Origin": "https://evil.test"}, "", 403},
		{"Bearer client without cookies is exempt", http.MethodPost, strings.NewReader("{}"), false,
			merge(json, "Authorization", "Bearer abc"), "", 200},
		{"Bearer plus auth cookie is not exempt", http.MethodPost, strings.NewReader("{}"), false,
			merge(json, "Authorization", "Bearer abc"), AccessCookie, 403},
		{"Basic auth is not exempt", http.MethodPost, strings.NewReader("{}"), false, merge(json, "Authorization", "Basic abc"), "", 403},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/", tt.body)
			if tt.body == nil {
				req.Body = http.NoBody
			}
			if tt.chunked {
				req.ContentLength = -1
			}
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: tt.cookie, Value: "x"})
			}

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.want {
				t.Errorf("status = %d, want %d (body %s)", w.Code, tt.want, w.Body)
			}
		})
	}
}

func merge(m map[string]string, kv ...string) map[string]string {
	out := make(map[string]string, len(m)+len(kv)/2)
	for k, v := range m {
		out[k] = v
	}
	for i := 0; i+1 < len(kv); i += 2 {
		out[kv[i]] = kv[i+1]
	}

	return out
}
