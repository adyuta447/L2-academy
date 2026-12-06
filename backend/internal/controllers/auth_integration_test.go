//go:build integration

package controllers_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/seed"
	"github.com/l2-academy/backend/internal/testutil"
)

const (
	admin    = "admin@l2-academy.test"
	student  = "siswa1@l2-academy.test"
	jsonPost = http.MethodPost
)

func cookieNamed(cs []*http.Cookie, name string) *http.Cookie {
	for _, c := range cs {
		if c.Name == name {
			return c
		}
	}

	return nil
}

func TestRegister(t *testing.T) {
	app := testutil.NewApp(t)

	r := app.Do(jsonPost, "/api/auth/register", map[string]any{
		"name": "New Student", "email": "New@Student.test", "password": "password123", "password_confirmation": "password123",
	})

	if r.Code != http.StatusCreated {
		t.Fatalf("status = %d: %s", r.Code, r.Body)
	}
	if strings.Contains(r.Body.String(), "password") {
		t.Errorf("response leaks a password field: %s", r.Body)
	}

	data := r.Data()
	user := data["user"].(map[string]any)
	if user["email"] != "new@student.test" || user["role"] != "user" || data["redirect"] != "/dashboard" || data["access_token"] == "" {
		t.Errorf("unexpected data: %v", data)
	}

	access, refresh := r.Cookie("l2_access"), r.Cookie("l2_refresh")
	if access == nil || refresh == nil {
		t.Fatal("auth cookies missing")
	}
	for _, c := range []*http.Cookie{access, refresh} {
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" {
			t.Errorf("cookie %s: HttpOnly=%v SameSite=%v Path=%q", c.Name, c.HttpOnly, c.SameSite, c.Path)
		}
	}
	if access.MaxAge != 900 || refresh.MaxAge != 0 {
		t.Errorf("Max-Age: access=%d (want 900), refresh=%d (want 0, a session cookie)", access.MaxAge, refresh.MaxAge)
	}

	mails := app.Outbox.To("new@student.test")
	if len(mails) != 1 || !strings.Contains(mails[0].Body, "/api/auth/email/verify?") {
		t.Errorf("verification email = %+v", mails)
	}
}

func TestRegisterValidation(t *testing.T) {
	app := testutil.NewApp(t)
	good := func(m map[string]any) map[string]any {
		base := map[string]any{"name": "N", "email": "n@x.test", "password": "password123", "password_confirmation": "password123"}
		for k, v := range m {
			base[k] = v
		}

		return base
	}

	tests := []struct {
		name  string
		body  any
		field string
		want  string
	}{
		{"empty body", `{}`, "name", "The name field is required."},
		{"email taken, case-insensitive", good(map[string]any{"email": "ADMIN@l2-academy.test"}), "email", "The email has already been taken."},
		{"invalid email", good(map[string]any{"email": "nope"}), "email", "The email must be a valid email address."},
		{"short password", good(map[string]any{"password": "short", "password_confirmation": "short"}), "password", "The password must be at least 8 characters."},
		{"mismatched confirmation", good(map[string]any{"password_confirmation": "password124"}), "password_confirmation", "The password confirmation does not match."},
		{"blank name", good(map[string]any{"name": "   "}), "name", "The name field is required."},
		{"over 72 bytes but under 72 characters", good(map[string]any{
			"password": strings.Repeat("é", 40), "password_confirmation": strings.Repeat("é", 40)}), "password", "The password may not be greater than 72 bytes."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := app.Do(jsonPost, "/api/auth/register", tt.body)

			if r.Code != http.StatusUnprocessableEntity {
				t.Fatalf("status = %d: %s", r.Code, r.Body)
			}
			if got := r.Data()[tt.field]; got != tt.want {
				t.Errorf("%s = %v, want %q", tt.field, got, tt.want)
			}
		})
	}
}

func TestLogin(t *testing.T) {
	app := testutil.NewApp(t)

	t.Run("success sets cookies and last_active_at", func(t *testing.T) {
		r := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": "SIswa1@L2-academy.test", "password": "password123"})

		if r.Code != http.StatusOK || r.Cookie("l2_access") == nil || r.Cookie("l2_refresh") == nil {
			t.Fatalf("login: %d %s", r.Code, r.Body)
		}
		if r.Cookie("l2_refresh").MaxAge != 0 {
			t.Error("refresh cookie should be a session cookie without remember")
		}

		var u models.User
		if err := app.DB.Where("email = ?", student).Take(&u).Error; err != nil || u.LastActiveAt == nil {
			t.Errorf("last_active_at not set: %v", err)
		}
	})

	t.Run("remember gives a 30 day refresh cookie", func(t *testing.T) {
		r := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": student, "password": "password123", "remember": true})

		if c := r.Cookie("l2_refresh"); c == nil || c.MaxAge != 30*24*3600 {
			t.Errorf("refresh cookie = %+v", c)
		}
	})

	t.Run("wrong password and unknown email are indistinguishable", func(t *testing.T) {
		wrong := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": student, "password": "wrong-password"})
		unknown := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": "ghost@l2-academy.test", "password": "wrong-password"})

		const want = `{"status":"fail","data":{"email":"These credentials do not match our records."}}`
		if wrong.Code != 422 || unknown.Code != 422 || wrong.Body.String() != want || unknown.Body.String() != want {
			t.Errorf("wrong=%d %s unknown=%d %s", wrong.Code, wrong.Body, unknown.Code, unknown.Body)
		}
	})
}

func TestLoginRateLimit(t *testing.T) {
	app := testutil.NewApp(t)
	body := map[string]any{"email": "x@y.test", "password": "wrongpass"}

	for i := 1; i <= 5; i++ {
		if r := app.Do(jsonPost, "/api/auth/login", body); r.Code != http.StatusUnprocessableEntity {
			t.Fatalf("attempt %d = %d, want 422", i, r.Code)
		}
	}

	r := app.Do(jsonPost, "/api/auth/login", body)
	if r.Code != http.StatusTooManyRequests || r.Header().Get("Retry-After") == "" {
		t.Errorf("6th attempt = %d, Retry-After=%q; want 429 with a Retry-After", r.Code, r.Header().Get("Retry-After"))
	}

	if r := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": "other@y.test", "password": "wrongpass"}); r.Code != http.StatusUnprocessableEntity {
		t.Errorf("a different email from the same IP = %d, want 422 (per-email bucket)", r.Code)
	}
}

func TestMe(t *testing.T) {
	app := testutil.NewApp(t)

	anon := app.Do(http.MethodGet, "/api/auth/me", nil)
	if anon.Code != 200 || anon.Data()["user"] != nil || anon.Data()["password_rules"] != "minlength: 8; maxlength: 72;" {
		t.Errorf("anonymous me = %d %s", anon.Code, anon.Body)
	}

	cookies := app.Login(admin)
	if u := app.Do(http.MethodGet, "/api/auth/me", nil, testutil.WithCookies(cookies...)).Data()["user"].(map[string]any); u["role"] != "admin" {
		t.Errorf("cookie me user = %v", u)
	}

	bearer := app.Do(http.MethodGet, "/api/auth/me", nil, testutil.WithHeader("Authorization", "Bearer "+cookieNamed(cookies, "l2_access").Value))
	if bearer.Data()["user"] == nil {
		t.Error("a Bearer access token was not accepted")
	}

	garbage := app.Do(http.MethodGet, "/api/auth/me", nil, testutil.WithHeader("Authorization", "Bearer garbage"))
	if garbage.Code != 200 || garbage.Data()["user"] != nil {
		t.Errorf("garbage token me = %d %s", garbage.Code, garbage.Body)
	}

	app.Clock.Advance(16 * time.Minute)
	if expired := app.Do(http.MethodGet, "/api/auth/me", nil, testutil.WithCookies(cookies...)); expired.Data()["user"] != nil {
		t.Error("an expired access token still authenticates")
	}
}

func TestCSRFOrigin(t *testing.T) {
	app := testutil.NewApp(t)
	body := map[string]any{"email": student, "password": "password123"}

	if r := app.Do(jsonPost, "/api/auth/login", body, testutil.WithoutOrigin()); r.Code != 403 || r.Data()["message"] != "Cross-site request blocked." {
		t.Errorf("no Origin = %d %s", r.Code, r.Body)
	}
	if r := app.Do(jsonPost, "/api/auth/login", body, testutil.WithHeader("Origin", "https://evil.test")); r.Code != 403 {
		t.Errorf("foreign Origin = %d", r.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithoutOrigin()); r.Code != 403 {
		t.Errorf("refresh without Origin = %d, want 403", r.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/login", "email=a", testutil.WithHeader("Content-Type", "application/x-www-form-urlencoded")); r.Code != 415 {
		t.Errorf("form post = %d, want 415", r.Code)
	}
}

func TestRefreshRotationAndReuseDetection(t *testing.T) {
	app := testutil.NewApp(t)
	first := cookieNamed(app.Login(student), "l2_refresh")

	r := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(first))
	if r.Code != 200 || r.Data()["access_token"] == "" {
		t.Fatalf("refresh = %d %s", r.Code, r.Body)
	}
	second := r.Cookie("l2_refresh")
	access := r.Cookie("l2_access")
	if access == nil {
		t.Fatal("refresh did not issue an access cookie")
	}
	if second == nil || second.Value == first.Value {
		t.Fatal("refresh token was not rotated")
	}

	t.Run("reuse within 30s only yields an access token", func(t *testing.T) {
		again := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(first))

		if again.Code != 200 || again.Cookie("l2_refresh") != nil || again.Cookie("l2_access") == nil {
			t.Errorf("grace reuse = %d, refresh cookie=%v", again.Code, again.Cookie("l2_refresh"))
		}
	})

	t.Run("reuse after 30s revokes the whole family", func(t *testing.T) {
		app.Clock.Advance(31 * time.Second)

		stale := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(first))
		if stale.Code != 401 || stale.Data()["redirect"] != "/login" {
			t.Fatalf("stale reuse = %d %s", stale.Code, stale.Body)
		}
		if c := stale.Cookie("l2_refresh"); c == nil || c.MaxAge >= 0 {
			t.Error("cookies were not cleared")
		}

		if legit := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(second)); legit.Code != 401 {
			t.Errorf("the rotated token of a compromised family = %d, want 401", legit.Code)
		}
		if protected := app.Do("GET", "/api/profile", "", testutil.WithCookies(access)); protected.Code != 401 {
			t.Errorf("access token from a compromised family = %d, want 401", protected.Code)
		}
	})
}

func TestRefreshRejects(t *testing.T) {
	app := testutil.NewApp(t)

	if r := app.Do(jsonPost, "/api/auth/refresh", `{}`); r.Code != 401 {
		t.Errorf("no cookie = %d", r.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/refresh", ``, testutil.WithCookies(&http.Cookie{Name: "l2_refresh", Value: "bogus"})); r.Code != 401 {
		t.Errorf("unknown token = %d", r.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/refresh", `{nope`, testutil.WithCookies(&http.Cookie{Name: "l2_refresh", Value: "x"})); r.Code != 400 {
		t.Errorf("broken JSON = %d, want 400", r.Code)
	}

	token := cookieNamed(app.Login(student), "l2_refresh")
	app.Clock.Advance(8 * 24 * time.Hour)
	if r := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(token)); r.Code != 401 {
		t.Errorf("a 7-day token after 8 days = %d, want 401", r.Code)
	}

	remembered := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": student, "password": "password123", "remember": true}).Cookie("l2_refresh")
	app.Clock.Advance(29 * 24 * time.Hour)
	if r := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(remembered)); r.Code != 200 {
		t.Errorf("a remembered token after 29 days = %d, want 200", r.Code)
	}
}

func TestLogoutRevokesTheFamily(t *testing.T) {
	app := testutil.NewApp(t)
	cookies := app.Login(student)

	r := app.Do(jsonPost, "/api/auth/logout", nil, testutil.WithCookies(cookies...))
	if r.Code != 200 || r.Data()["redirect"] != "/" {
		t.Fatalf("logout = %d %s", r.Code, r.Body)
	}
	if c := r.Cookie("l2_access"); c == nil || c.MaxAge >= 0 {
		t.Error("access cookie not cleared")
	}

	if again := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(cookieNamed(cookies, "l2_refresh"))); again.Code != 401 {
		t.Errorf("refresh after logout = %d, want 401", again.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/logout", nil); r.Code != 200 {
		t.Errorf("logout without cookies = %d, want 200", r.Code)
	}
}

var resetLink = regexp.MustCompile(`http://localhost:3000/reset-password/([A-Z2-7]+)\?email=(\S+)`)

func TestForgotAndResetPassword(t *testing.T) {
	app := testutil.NewApp(t)
	const msg = "If that email address is registered, a reset link is on its way."

	if r := app.Do(jsonPost, "/api/auth/forgot-password", map[string]any{"email": "ghost@l2-academy.test"}); r.Code != 200 || r.Data()["message"] != msg {
		t.Fatalf("unknown email = %d %s", r.Code, r.Body)
	}
	if n := len(app.Outbox.All()); n != 0 {
		t.Fatalf("an email was sent for an unknown address (%d)", n)
	}

	loggedIn := app.Login(student)
	if r := app.Do(jsonPost, "/api/auth/forgot-password", map[string]any{"email": student}); r.Code != 200 || r.Data()["message"] != msg {
		t.Fatalf("known email = %d %s", r.Code, r.Body)
	}
	m := resetLink.FindStringSubmatch(app.Outbox.To(student)[0].Body)
	if m == nil {
		t.Fatalf("no reset link in %q", app.Outbox.To(student)[0].Body)
	}
	token := m[1]
	if email, _ := url.QueryUnescape(m[2]); email != student {
		t.Errorf("link email = %q", email)
	}

	reset := func(token, pw, confirm string) *testutil.Resp {
		return app.Do(jsonPost, "/api/auth/reset-password", map[string]any{"token": token, "email": student, "password": pw, "password_confirmation": confirm})
	}

	if r := reset("WRONGTOKEN", "newpassword1", "newpassword1"); r.Code != 422 || r.Data()["email"] != "This password reset link is invalid or has expired." {
		t.Errorf("wrong token = %d %s", r.Code, r.Body)
	}
	if r := reset(token, "newpassword1", "different1"); r.Code != 422 || r.Data()["password_confirmation"] == nil {
		t.Errorf("mismatch = %d %s", r.Code, r.Body)
	}

	if r := reset(token, "newpassword1", "newpassword1"); r.Code != 200 || r.Data()["redirect"] != "/login" {
		t.Fatalf("reset = %d %s", r.Code, r.Body)
	}
	if r := reset(token, "another-pass1", "another-pass1"); r.Code != 422 {
		t.Errorf("a reset token was usable twice: %d", r.Code)
	}

	if r := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": student, "password": "newpassword1"}); r.Code != 200 {
		t.Errorf("login with the new password = %d", r.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/login", map[string]any{"email": student, "password": seed.DevPassword}); r.Code != 422 {
		t.Errorf("login with the old password = %d, want 422", r.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/refresh", `{}`, testutil.WithCookies(cookieNamed(loggedIn, "l2_refresh"))); r.Code != 401 {
		t.Errorf("an older session survived the reset: refresh = %d", r.Code)
	}
}

func TestResetTokenExpiresAfter60Minutes(t *testing.T) {
	app := testutil.NewApp(t)
	app.Do(jsonPost, "/api/auth/forgot-password", map[string]any{"email": student})
	token := resetLink.FindStringSubmatch(app.Outbox.To(student)[0].Body)[1]

	app.Clock.Advance(61 * time.Minute)

	r := app.Do(jsonPost, "/api/auth/reset-password", map[string]any{"token": token, "email": student, "password": "newpassword1", "password_confirmation": "newpassword1"})
	if r.Code != 422 {
		t.Errorf("expired token = %d, want 422", r.Code)
	}
}

func TestForgotPasswordRateLimit(t *testing.T) {
	app := testutil.NewApp(t)

	for i := 1; i <= 3; i++ {
		if r := app.Do(jsonPost, "/api/auth/forgot-password", map[string]any{"email": student}); r.Code != 200 {
			t.Fatalf("request %d = %d", i, r.Code)
		}
	}
	if r := app.Do(jsonPost, "/api/auth/forgot-password", map[string]any{"email": student}); r.Code != 429 || r.Header().Get("Retry-After") == "" {
		t.Errorf("4th request = %d, want 429 with Retry-After", r.Code)
	}
}

func TestConfirmPassword(t *testing.T) {
	app := testutil.NewApp(t)
	cookies := testutil.WithCookies(app.Login(student)...)

	if r := app.Do(jsonPost, "/api/auth/confirm-password", map[string]any{"password": "password123"}); r.Code != 401 {
		t.Errorf("anonymous = %d, want 401", r.Code)
	}
	if r := app.Do(jsonPost, "/api/auth/confirm-password", map[string]any{"password": "nope"}, cookies); r.Code != 422 || r.Data()["password"] != "The password is incorrect." {
		t.Errorf("wrong password = %d %s", r.Code, r.Body)
	}
	if r := app.Do(jsonPost, "/api/auth/confirm-password", map[string]any{"password": "password123"}, cookies); r.Code != 200 || r.Data()["redirect"] != "/dashboard" {
		t.Errorf("right password = %d %s", r.Code, r.Body)
	}
}

func TestEmailVerification(t *testing.T) {
	app := testutil.NewApp(t)
	reg := app.Do(jsonPost, "/api/auth/register", map[string]any{
		"name": "Fresh", "email": "fresh@student.test", "password": "password123", "password_confirmation": "password123"})
	cookies := testutil.WithCookies(reg.Result().Cookies()...)

	linkOf := func(e testutil.Email) string {
		raw := strings.TrimSpace(e.Body[strings.Index(e.Body, "http"):])
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatal(err)
		}

		return u.RequestURI()
	}
	link := linkOf(app.Outbox.To("fresh@student.test")[0])

	verified := func() bool {
		var u models.User
		if err := app.DB.Where("email = ?", "fresh@student.test").Take(&u).Error; err != nil {
			t.Fatal(err)
		}

		return u.EmailVerifiedAt != nil
	}

	tampered := strings.Replace(link, "signature=", "signature=00", 1)
	if r := app.Do(http.MethodGet, tampered, nil); r.Code != 302 || r.Header().Get("Location") != "http://localhost:3000/verify-email" || verified() {
		t.Errorf("tampered link = %d %s verified=%v", r.Code, r.Header().Get("Location"), verified())
	}
	if r := app.Do(http.MethodGet, "/api/auth/email/verify?id=abc&expires=x&signature=y", nil); r.Code != 302 || r.Header().Get("Location") != "http://localhost:3000/verify-email" {
		t.Errorf("garbage link = %d %s", r.Code, r.Header().Get("Location"))
	}

	if r := app.Do(http.MethodGet, link, nil); r.Code != 302 || r.Header().Get("Location") != "http://localhost:3000/dashboard?verified=1" || !verified() {
		t.Fatalf("genuine link = %d %s verified=%v", r.Code, r.Header().Get("Location"), verified())
	}

	if r := app.Do(jsonPost, "/api/auth/email/verification-notification", nil, cookies); r.Code != 200 || r.Data()["message"] != "Your email address is already verified." {
		t.Errorf("notification when verified = %d %s", r.Code, r.Body)
	}

	// An unverified user gets a fresh link; expired links stop working.
	if err := app.DB.Model(&models.User{}).Where("email = ?", "fresh@student.test").Update("email_verified_at", nil).Error; err != nil {
		t.Fatal(err)
	}
	before := len(app.Outbox.To("fresh@student.test"))
	if r := app.Do(jsonPost, "/api/auth/email/verification-notification", nil, cookies); r.Code != 200 || len(app.Outbox.To("fresh@student.test")) != before+1 {
		t.Errorf("notification when unverified = %d %s", r.Code, r.Body)
	}

	app.Clock.Advance(61 * time.Minute)
	if r := app.Do(http.MethodGet, linkOf(app.Outbox.To("fresh@student.test")[before]), nil); r.Header().Get("Location") != "http://localhost:3000/verify-email" || verified() {
		t.Errorf("expired link = %d %s verified=%v", r.Code, r.Header().Get("Location"), verified())
	}
}

func TestProtectedRoutesRequireLogin(t *testing.T) {
	app := testutil.NewApp(t)

	for _, path := range []string{"/api/auth/confirm-password", "/api/auth/email/verification-notification"} {
		r := app.Do(jsonPost, path, nil)
		if r.Code != 401 || r.Data()["redirect"] != "/login" {
			t.Errorf("%s anonymous = %d %s", path, r.Code, r.Body)
		}
	}
}
