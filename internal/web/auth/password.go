package auth

import (
	"crypto/subtle"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// Password hashing parameters & error values. Centralized here so we can tune cost.
const (
	// BcryptCost defines the hashing work factor. 12 is a reasonable default for servers
	// with moderate load; can be made configurable later if needed.
	BcryptCost = 12
)

var (
	ErrInvalidPassword  = errors.New("invalid password")
	ErrPasswordTooShort = errors.New("password too short")
	ErrPasswordTooLong  = errors.New("password too long")
)

// Policy constraints (basic; can be externalized later or expanded with complexity checks).
const (
	MinPasswordLength = 8
	MaxPasswordLength = 128
)

// HashPassword validates policy and returns a bcrypt hash for storage.
// Caller stores resulting string verbatim. Hash includes cost and salt.
func HashPassword(plain string) (string, error) {
	if l := len(plain); l < MinPasswordLength {
		return "", ErrPasswordTooShort
	} else if l > MaxPasswordLength {
		return "", ErrPasswordTooLong
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), BcryptCost)
	if err != nil {
		return "", fmt.Errorf("bcrypt generate: %w", err)
	}
	return string(hash), nil
}

// VerifyPassword compares a candidate plaintext password with a stored bcrypt hash.
// Returns nil if they match, ErrInvalidPassword if not, or other error for malformed hash.
func VerifyPassword(storedHash, candidate string) error {
	// Basic sanity length check to short‑circuit obviously invalid attempts (timing safe not required here).
	if len(storedHash) == 0 || len(candidate) == 0 {
		return ErrInvalidPassword
	}
	err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(candidate))
	if err == nil {
		return nil
	}
	if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
		return ErrInvalidPassword
	}
	// Distinguish hash format errors.
	return fmt.Errorf("bcrypt compare: %w", err)
}

// ConstantTimeEquals provides a timing-safe comparison helper for future token/csrf/session uses.
func ConstantTimeEquals(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
