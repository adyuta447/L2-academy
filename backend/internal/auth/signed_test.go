package auth

import (
	"testing"
	"time"
)

func TestVerificationSignature(t *testing.T) {
	now := time.Date(2026, 12, 2, 8, 0, 0, 0, time.UTC)
	tok := newTestTokens(t, now)
	expires := now.Add(VerificationTTL)
	sig := tok.SignVerification(7, "a@b.co", expires)

	tests := []struct {
		name  string
		tok   *Tokens
		id    uint
		email string
		exp   int64
		sig   string
		want  bool
	}{
		{"genuine", tok, 7, "a@b.co", expires.Unix(), sig, true},
		{"other user", tok, 8, "a@b.co", expires.Unix(), sig, false},
		{"email changed since", tok, 7, "new@b.co", expires.Unix(), sig, false},
		{"expiry extended", tok, 7, "a@b.co", expires.Unix() + 3600, sig, false},
		{"expired", newTestTokens(t, expires.Add(time.Second)), 7, "a@b.co", expires.Unix(), sig, false},
		{"not hex", tok, 7, "a@b.co", expires.Unix(), "zz", false},
		{"empty", tok, 7, "a@b.co", expires.Unix(), "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.tok.CheckVerification(tt.id, tt.email, tt.exp, tt.sig); got != tt.want {
				t.Errorf("CheckVerification = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVerificationSignatureDependsOnSecret(t *testing.T) {
	now := time.Now()
	a := newTestTokens(t, now)
	b, err := NewTokens("ffffffffffffffffffffffffffffffff")
	if err != nil {
		t.Fatal(err)
	}

	exp := now.Add(time.Hour)
	if a.SignVerification(1, "a@b.co", exp) == b.WithClock(func() time.Time { return now }).SignVerification(1, "a@b.co", exp) {
		t.Error("two secrets produced the same signature")
	}
}

func TestResetToken(t *testing.T) {
	raw, hash := NewResetToken()
	other, _ := NewResetToken()

	if !ResetTokenMatches(hash, raw) {
		t.Error("the token does not match its own hash")
	}
	if ResetTokenMatches(hash, other) || ResetTokenMatches(hash, "") {
		t.Error("a different token matched")
	}
	if raw == other {
		t.Error("two reset tokens collided")
	}
}
