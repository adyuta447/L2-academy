package auth

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/l2-academy/backend/internal/models"
)

const testSecret = "0123456789abcdef0123456789abcdef"

func newTestTokens(t *testing.T, now time.Time) *Tokens {
	t.Helper()

	tok, err := NewTokens(testSecret)
	if err != nil {
		t.Fatal(err)
	}

	return tok.WithClock(func() time.Time { return now })
}

func TestNewTokensRejectsShortSecret(t *testing.T) {
	if _, err := NewTokens("too short"); err == nil {
		t.Error("NewTokens accepted a secret under 32 bytes")
	}
}

func TestAccessTokenRoundTrip(t *testing.T) {
	now := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	tok := newTestTokens(t, now)

	raw, exp, err := tok.IssueAccess(&models.User{ID: 42, Role: models.RoleAdmin}, "session-1")
	if err != nil {
		t.Fatal(err)
	}
	if want := now.Add(AccessTTL); !exp.Equal(want) {
		t.Errorf("expiresAt = %s, want %s", exp, want)
	}

	claims, err := tok.ParseAccess(raw)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}
	if id, err := claims.UserID(); err != nil || id != 42 {
		t.Errorf("UserID = %d, %v; want 42", id, err)
	}
	if claims.Role != models.RoleAdmin || claims.ID == "" {
		t.Errorf("claims = %+v", claims)
	}
}

func TestParseAccessRejects(t *testing.T) {
	now := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	tok := newTestTokens(t, now)
	good, _, err := tok.IssueAccess(&models.User{ID: 1, Role: models.RoleUser}, "session-1")
	if err != nil {
		t.Fatal(err)
	}

	sign := func(method jwt.SigningMethod, secret string, claims jwt.Claims) string {
		raw, err := jwt.NewWithClaims(method, claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}

		return raw
	}
	valid := jwt.RegisteredClaims{Subject: "1", IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}

	segment := func(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
	parts := strings.Split(good, ".")
	flipped := []byte(parts[2])
	flipped[0] = map[bool]byte{true: 'B', false: 'A'}[flipped[0] == 'A'] // first char carries 6 real bits, unlike the last

	tests := []struct{ name, token string }{
		{"empty", ""},
		{"garbage", "not.a.jwt"},
		{"signature changed", parts[0] + "." + parts[1] + "." + string(flipped)},
		{"alg none", segment(`{"alg":"none","typ":"JWT"}`) + "." + parts[1] + "."},
		{"HS384 with the same secret", sign(jwt.SigningMethodHS384, testSecret, valid)},
		{"another secret", sign(jwt.SigningMethodHS256, "another-secret-another-secret-0000", valid)},
		{"no exp", sign(jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{Subject: "1", IssuedAt: jwt.NewNumericDate(now)})},
		{"issued in the future", sign(jwt.SigningMethodHS256, testSecret, jwt.RegisteredClaims{
			Subject: "1", IssuedAt: jwt.NewNumericDate(now.Add(time.Hour)), ExpiresAt: jwt.NewNumericDate(now.Add(2 * time.Hour))})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tok.ParseAccess(tt.token); err == nil {
				t.Error("ParseAccess accepted the token")
			}
		})
	}

	t.Run("expired after 16 minutes", func(t *testing.T) {
		if _, err := newTestTokens(t, now.Add(16*time.Minute)).ParseAccess(good); err == nil {
			t.Error("ParseAccess accepted an expired token")
		}
	})
	t.Run("still valid after 14 minutes", func(t *testing.T) {
		if _, err := newTestTokens(t, now.Add(14*time.Minute)).ParseAccess(good); err != nil {
			t.Errorf("ParseAccess rejected a live token: %v", err)
		}
	})
}

func TestClaimsUserIDRejectsBadSubject(t *testing.T) {
	for _, sub := range []string{"", "0", "abc", "-1"} {
		if _, err := (&Claims{RegisteredClaims: jwt.RegisteredClaims{Subject: sub}}).UserID(); err == nil {
			t.Errorf("UserID accepted subject %q", sub)
		}
	}
}
