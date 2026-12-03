package auth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/l2-academy/backend/internal/models"
)

const (
	// AccessTTL is how long an access token lives; the refresh token renews it.
	AccessTTL = 15 * time.Minute

	minSecretBytes = 32
	clockLeeway    = 5 * time.Second

	refreshTTL         = 7 * 24 * time.Hour
	refreshRememberTTL = 30 * 24 * time.Hour
)

// RefreshMaxAge is the lifetime of a refresh token (and of its cookie when remember is set).
func RefreshMaxAge(remember bool) time.Duration {
	if remember {
		return refreshRememberTTL
	}

	return refreshTTL
}

// Tokens issues and checks every token the API hands out. Build it once with NewTokens.
type Tokens struct {
	secret []byte
	now    func() time.Time
}

// NewTokens returns Tokens signing with secret, which must be at least 32 bytes.
func NewTokens(secret string) (*Tokens, error) {
	if len(secret) < minSecretBytes {
		return nil, fmt.Errorf("token secret must be at least %d bytes", minSecretBytes)
	}

	return &Tokens{secret: []byte(secret), now: time.Now}, nil
}

// WithClock returns a copy that reads time from now. Tests use it to move the clock without sleeping.
func (t *Tokens) WithClock(now func() time.Time) *Tokens {
	c := *t
	c.now = now

	return &c
}

// Now is the clock every token decision uses.
func (t *Tokens) Now() time.Time { return t.now() }

// Claims are the access token claims. The role is informational only: authorization reads the role from the database.
type Claims struct {
	Role      string `json:"role"`
	SessionID string `json:"sid"` // only valid while it is the account's current sign-in
	jwt.RegisteredClaims
}

// UserID returns the user id in the subject claim.
func (c *Claims) UserID() (uint, error) {
	id, err := strconv.ParseUint(c.Subject, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid subject claim")
	}

	return uint(id), nil
}

// NewSessionID returns a random UUIDv4, which names one sign-in.
func NewSessionID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand never fails
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// IssueAccess signs an HS256 access token for user's sign-in sessionID.
func (t *Tokens) IssueAccess(user *models.User, sessionID string) (raw string, expiresAt time.Time, err error) {
	now := t.now().UTC().Truncate(time.Second)
	expiresAt = now.Add(AccessTTL)

	claims := Claims{
		Role:      user.Role,
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(user.ID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        rand.Text(),
		},
	}

	raw, err = jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}

	return raw, expiresAt, nil
}

// ParseAccess verifies signature, algorithm (HS256 only), expiry and issue time.
func (t *Tokens) ParseAccess(raw string) (*Claims, error) {
	claims := &Claims{}

	_, err := jwt.ParseWithClaims(raw, claims,
		func(*jwt.Token) (any, error) { return t.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(clockLeeway),
		jwt.WithTimeFunc(t.now),
	)
	if err != nil {
		return nil, fmt.Errorf("parse access token: %w", err)
	}

	return claims, nil
}
