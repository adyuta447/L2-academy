// Package auth is the pure cryptography: password hashing, access tokens and signed or random link tokens.
package auth

import "golang.org/x/crypto/bcrypt"

// MaxPasswordBytes is bcrypt's hard input limit; longer passwords are rejected by validation.
const MaxPasswordBytes = 72

// BcryptCost is a variable only so tests can lower it to bcrypt.MinCost.
var BcryptCost = 12

// HashPassword returns the bcrypt hash of password.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), BcryptCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// CheckPassword reports whether password matches hash. Any failure, including a malformed hash, is a mismatch.
func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
