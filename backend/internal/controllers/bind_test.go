package controllers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/jsend"
	"github.com/l2-academy/backend/internal/middleware"
)

type bindAnswer struct {
	QuestionID uint   `json:"question_id" binding:"required"`
	Answer     string `json:"answer" binding:"omitempty,oneof=A B C D"`
}

type bindBody struct {
	Email                string       `json:"email" binding:"required,email"`
	Password             string       `json:"password" binding:"required,min=8,max=72"`
	PasswordConfirmation string       `json:"password_confirmation" binding:"required,eqfield=Password"`
	Age                  int          `json:"age" binding:"omitempty,gte=1"`
	Year                 flexUint     `json:"year"`
	Answers              []bindAnswer `json:"answers" binding:"dive"`
}

func bindRouter(optional bool) *gin.Engine {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(middleware.BodyLimit(256))
	r.POST("/", func(c *gin.Context) {
		var body bindBody
		ok := bindJSON(c, &body)
		if optional {
			ok = bindOptionalJSON(c, &body)
		}
		if ok {
			jsend.Success(c, http.StatusOK, gin.H{"email": body.Email})
		}
	})

	return r
}

func TestBindJSON(t *testing.T) {
	const valid = `{"email":"a@b.co","password":"password123","password_confirmation":"password123"}`

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"valid", valid, 200, `{"status":"success","data":{"email":"a@b.co"}}`},
		{"empty body reports required fields", ``, 422,
			`{"status":"fail","data":{"email":"The email field is required.","password":"The password field is required.","password_confirmation":"The password confirmation field is required."}}`},
		{"bad email and short password", `{"email":"nope","password":"short","password_confirmation":"short"}`, 422,
			`{"status":"fail","data":{"email":"The email must be a valid email address.","password":"The password must be at least 8 characters."}}`},
		{"confirmation mismatch", `{"email":"a@b.co","password":"password123","password_confirmation":"password124"}`, 422,
			`{"status":"fail","data":{"password_confirmation":"The password confirmation does not match."}}`},
		{"nested slice field", `{"email":"a@b.co","password":"password123","password_confirmation":"password123","answers":[{"question_id":1},{"answer":"A"}]}`, 422,
			`{"status":"fail","data":{"answers.1.question_id":"The question id field is required."}}`},
		{"oneof", `{"email":"a@b.co","password":"password123","password_confirmation":"password123","answers":[{"question_id":1,"answer":"Z"}]}`, 422,
			`{"status":"fail","data":{"answers.0.answer":"The selected answer is invalid."}}`},
		{"number sent as string", `{"email":"a@b.co","password":"password123","password_confirmation":"password123","age":"x"}`, 422,
			`{"status":"fail","data":{"age":"The age field must be a number."}}`},
		{"string sent as number", `{"email":5,"password":"password123","password_confirmation":"password123"}`, 422,
			`{"status":"fail","data":{"email":"The email field must be a string."}}`},
		{"flex number accepts numeric string", `{"email":"a@b.co","password":"password123","password_confirmation":"password123","year":"2026"}`, 200,
			`{"status":"success","data":{"email":"a@b.co"}}`},
		{"broken json", `{"email":`, 400, `{"status":"fail","data":{"message":"The request body is not valid JSON."}}`},
		{"not json", `hello`, 400, `{"status":"fail","data":{"message":"The request body is not valid JSON."}}`},
		{"body over the limit", `{"email":"` + strings.Repeat("a", 300) + `"}`, 413,
			`{"status":"fail","data":{"message":"The request body is too large."}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")

			bindRouter(false).ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d (body %s)", w.Code, tt.wantStatus, w.Body)
			}
			if got := w.Body.String(); got != tt.wantBody {
				t.Errorf("body = %s\nwant   %s", got, tt.wantBody)
			}
		})
	}
}

// The field key for a failing custom unmarshaler depends on the toolchain's encoding/json
// (v1 names the field, the jsonv2-backed one in Go 1.27 does not), so only the outcome is asserted.
func TestBindJSONRejectsGarbageInFlexNumber(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(
		`{"email":"a@b.co","password":"password123","password_confirmation":"password123","year":"abc"}`))
	req.Header.Set("Content-Type", "application/json")

	bindRouter(false).ServeHTTP(w, req)

	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), "must be a number.") {
		t.Errorf("got %d %s, want 422 mentioning 'must be a number.'", w.Code, w.Body)
	}
}

func TestBindOptionalJSONAllowsEmptyBody(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", http.NoBody)
	req.Header.Set("Content-Type", "application/json")

	// The handler in bindRouter(false) runs bindJSON first, so exercise the optional path directly.
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/", func(c *gin.Context) {
		var body bindBody
		if bindOptionalJSON(c, &body) {
			jsend.Success(c, http.StatusOK, nil)
		}
	})
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200 (body %s)", w.Code, w.Body)
	}
}
