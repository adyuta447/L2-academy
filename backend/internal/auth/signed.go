package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"time"
)

const (
	// ResetTTL and VerificationTTL are how long password-reset and email-verification links work.
	ResetTTL        = 60 * time.Minute
	VerificationTTL = 60 * time.Minute
)

// verificationMAC signs id, email and expiry with a key derived from the JWT secret, so a leaked
// verification signature can never be used as (or to forge) an access token.
func (t *Tokens) verificationMAC(userID uint, email string, expiresUnix int64) []byte {
	kdf := hmac.New(sha256.New, t.secret)
	kdf.Write([]byte("email-verification"))

	mac := hmac.New(sha256.New, kdf.Sum(nil))
	fmt.Fprintf(mac, "%d\n%s\n%d", userID, email, expiresUnix)

	return mac.Sum(nil)
}

// SignVerification returns the hex signature for an email-verification link.
func (t *Tokens) SignVerification(userID uint, email string, expires time.Time) string {
	return hex.EncodeToString(t.verificationMAC(userID, email, expires.Unix()))
}

// CheckVerification reports whether the signature is genuine for the user's current email and not expired.
// Using the current email means a link dies when the address changes.
func (t *Tokens) CheckVerification(userID uint, email string, expiresUnix int64, signature string) bool {
	if !time.Unix(expiresUnix, 0).After(t.now()) {
		return false
	}

	got, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	return hmac.Equal(got, t.verificationMAC(userID, email, expiresUnix))
}

// HashToken is the sha256 of a refresh or reset token: the only form of it that is stored.
func HashToken(raw string) []byte {
	h := sha256.Sum256([]byte(raw))

	return h[:]
}

// NewResetToken returns a random token for the email link and its sha256, the only thing stored.
func NewResetToken() (raw string, hash []byte) {
	raw = rand.Text()

	return raw, HashToken(raw)
}

// ResetTokenMatches compares a presented token with the stored hash in constant time.
func ResetTokenMatches(storedHash []byte, raw string) bool {
	return subtle.ConstantTimeCompare(storedHash, HashToken(raw)) == 1
}
