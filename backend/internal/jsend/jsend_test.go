package jsend_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
)

func TestEnvelopes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name       string
		write      func(c *gin.Context)
		wantStatus int
		wantBody   string
	}{
		{"success", func(c *gin.Context) { jsend.Success(c, http.StatusOK, gin.H{"a": 1}) }, 200, `{"status":"success","data":{"a":1}}`},
		{"success created", func(c *gin.Context) { jsend.Success(c, http.StatusCreated, gin.H{}) }, 201, `{"status":"success","data":{}}`},
		{"delete is null data", func(c *gin.Context) { jsend.Success(c, http.StatusOK, nil) }, 200, `{"status":"success","data":null}`},
		{"validation fail", func(c *gin.Context) {
			jsend.Fail(c, http.StatusUnprocessableEntity, map[string]string{"email": "The email field is required."})
		}, 422, `{"status":"fail","data":{"email":"The email field is required."}}`},
		{"message fail", func(c *gin.Context) { jsend.FailMessage(c, http.StatusNotFound, "Not found.") }, 404, `{"status":"fail","data":{"message":"Not found."}}`},
		{"redirect fail", func(c *gin.Context) {
			jsend.FailRedirect(c, http.StatusUnauthorized, "Please log in first.", "/login")
		}, 401, `{"status":"fail","data":{"message":"Please log in first.","redirect":"/login"}}`},
		{"error", func(c *gin.Context) {
			jsend.Error(c, http.StatusInternalServerError, "Internal server error.", "internal_error")
		}, 500, `{"status":"error","message":"Internal server error.","code":"internal_error"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodGet, "/", http.NoBody)

			tt.write(c)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if got := w.Body.String(); got != tt.wantBody {
				t.Errorf("body = %s, want %s", got, tt.wantBody)
			}
		})
	}
}

func TestWriteAbortsTheChain(t *testing.T) {
	gin.SetMode(gin.TestMode)

	reached := false
	r := gin.New()
	r.GET("/", func(c *gin.Context) { jsend.FailMessage(c, http.StatusForbidden, "no") }, func(c *gin.Context) { reached = true })

	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", http.NoBody))

	if reached {
		t.Error("a handler after a jsend reply still ran")
	}
}
