//go:build integration

package testutil

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/l2-academy/backend/internal/auth"
	"github.com/l2-academy/backend/internal/config"
	"github.com/l2-academy/backend/internal/controllers"
	"github.com/l2-academy/backend/internal/middleware"
	"github.com/l2-academy/backend/internal/repositories"
	"github.com/l2-academy/backend/internal/router"
	"github.com/l2-academy/backend/internal/seed"
	"github.com/l2-academy/backend/internal/storage"
	"gorm.io/gorm"
)

const (
	// TestOrigin is the frontend origin the test app accepts.
	TestOrigin = "http://localhost:3000"
	testSecret = "integration-test-secret-0123456789"
)

// Clock is a manually advanced time source, so tests never sleep.
type Clock struct {
	mu sync.Mutex
	t  time.Time
}

// NewClock starts at the current time.
func NewClock() *Clock { return &Clock{t: time.Now()} }

// Now implements the func() time.Time the services take.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.t
}

// Advance moves the clock forward.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.t = c.t.Add(d)
}

// Email is one captured message.
type Email struct{ To, Subject, Body string }

// Outbox is a mail.Sender that keeps messages for assertions.
type Outbox struct {
	mu   sync.Mutex
	sent []Email
}

// Send implements mail.Sender.
func (o *Outbox) Send(_ context.Context, to, subject, body string) error {
	o.mu.Lock()
	defer o.mu.Unlock()

	o.sent = append(o.sent, Email{to, subject, body})

	return nil
}

// All returns every message sent so far.
func (o *Outbox) All() []Email {
	o.mu.Lock()
	defer o.mu.Unlock()

	return append([]Email(nil), o.sent...)
}

// To returns the messages sent to an address.
func (o *Outbox) To(addr string) []Email {
	var out []Email
	for _, e := range o.All() {
		if e.To == addr {
			out = append(out, e)
		}
	}

	return out
}

// App is the real router on the real test database, with seeded users, a controllable clock and captured mail.
type App struct {
	T          *testing.T
	DB         *gorm.DB
	Router     *gin.Engine
	Controller *controllers.Controller
	Clock      *Clock
	Outbox     *Outbox
}

// NewApp resets the database, seeds the three development users and builds the router.
func NewApp(t *testing.T) *App {
	t.Helper()
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard                                                                         // the access log would bury real failures
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))) // one line per request would too

	clock := NewClock()
	tokens, err := auth.NewTokens(testSecret)
	if err != nil {
		t.Fatal(err)
	}

	files, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = files.Close() })

	db := Reset(t)
	if err := seed.Run(context.Background(), db, seed.Options{Storage: files}); err != nil {
		t.Fatalf("seed: %v", err)
	}

	outbox := &Outbox{}
	cfg := config.Config{
		AppEnv: "test", AppURL: TestOrigin, AllowedOrigin: TestOrigin, JWTSecret: testSecret,
		TrustedProxies: []string{"127.0.0.1"}, UploadDir: t.TempDir(), Location: time.UTC,
	}
	ct := controllers.New(repositories.New(db), cfg, tokens.WithClock(clock.Now), outbox, middleware.NewLimits(), files)

	app := &App{T: t, DB: db, Router: router.New(ct), Controller: ct, Clock: clock, Outbox: outbox}
	app.Grant("siswa2@l2-academy.test") // seeded without a plan; tests about access remove it with Revoke

	return app
}

// Opt adjusts a request before it is served.
type Opt func(*http.Request)

// WithCookies attaches cookies.
func WithCookies(cs ...*http.Cookie) Opt {
	return func(r *http.Request) {
		for _, c := range cs {
			r.AddCookie(c)
		}
	}
}

// WithHeader sets a header.
func WithHeader(k, v string) Opt { return func(r *http.Request) { r.Header.Set(k, v) } }

// WithoutOrigin drops the Origin header that Do adds by default.
func WithoutOrigin() Opt { return func(r *http.Request) { r.Header.Del("Origin") } }

// Resp wraps the recorder with JSend decoding.
type Resp struct {
	*httptest.ResponseRecorder
	t *testing.T
}

// Do serves a request. body may be nil, a string (sent verbatim) or anything json.Marshal accepts.
// Origin and a JSON content type are added by default, like the browser does through the Next rewrite.
func (a *App) Do(method, path string, body any, opts ...Opt) *Resp {
	a.T.Helper()

	var reader *bytes.Reader
	switch b := body.(type) {
	case nil:
		reader = bytes.NewReader(nil)
	case string:
		reader = bytes.NewReader([]byte(b))
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			a.T.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	if reader.Len() == 0 {
		req.Body = http.NoBody
	} else {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != http.MethodGet && method != http.MethodHead {
		req.Header.Set("Origin", TestOrigin)
	}
	for _, o := range opts {
		if o != nil {
			o(req)
		}
	}

	w := httptest.NewRecorder()
	a.Router.ServeHTTP(w, req)

	return &Resp{ResponseRecorder: w, t: a.T}
}

// Envelope decodes the JSend body.
func (r *Resp) Envelope() (status string, data map[string]any) {
	r.t.Helper()

	var env struct {
		Status string         `json:"status"`
		Data   map[string]any `json:"data"`
	}
	if err := json.Unmarshal(r.Body.Bytes(), &env); err != nil {
		r.t.Fatalf("response is not JSON (%d): %s", r.Code, r.Body)
	}

	return env.Status, env.Data
}

// Data returns the decoded "data" object.
func (r *Resp) Data() map[string]any {
	r.t.Helper()
	_, d := r.Envelope()

	return d
}

// Cookie returns the Set-Cookie of that name, or nil.
func (r *Resp) Cookie(name string) *http.Cookie {
	for _, c := range r.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}

	return nil
}

// Login logs in as email (password "password123") and returns the cookies to send on later requests.
func (a *App) Login(email string) []*http.Cookie {
	a.T.Helper()

	r := a.Do(http.MethodPost, "/api/auth/login", map[string]any{"email": email, "password": seed.DevPassword})
	if r.Code != http.StatusOK {
		a.T.Fatalf("login as %s: %d %s", email, r.Code, r.Body)
	}

	return r.Result().Cookies()
}

// Grant gives the account a subscription to everything, long enough to outlast any clock a test moves.
func (a *App) Grant(email string) {
	a.T.Helper()

	err := a.DB.Exec(`INSERT INTO access_grants (user_id, kind, plan, starts_at, ends_at)
		SELECT id, 'subscription', 'Test', ?, ? FROM users WHERE email = ?`,
		a.Clock.Now().Add(-time.Hour), a.Clock.Now().AddDate(10, 0, 0), email).Error
	if err != nil {
		a.T.Fatalf("grant %s: %v", email, err)
	}
}

// Revoke removes every grant of the account.
func (a *App) Revoke(email string) {
	a.T.Helper()

	if err := a.DB.Exec(`DELETE FROM access_grants WHERE user_id = (SELECT id FROM users WHERE email = ?)`, email).Error; err != nil {
		a.T.Fatalf("revoke %s: %v", email, err)
	}
}
