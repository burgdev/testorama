package auth

import (
	"crypto/rand"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// Password handling (add-user-management slice 2): login passwords are
// bcrypt-hashed at rest. The api_keys/session TOKEN lane stays
// sha256(pepper||token) — tokens are 256-bit minted secrets where lookup
// speed matters per request; passwords are human-chosen, so they get the
// slow adaptive hash. Two lanes, two functions, no mixing.

// MinPasswordLength is the smallest accepted password (login UX floor;
// brute force is bcrypt's + the login rate limiter's job).
const MinPasswordLength = 8

// PasswordBcryptCost is the bcrypt work factor for login passwords
// (openspec add-security-gates task 6.3: >= 12 — the auth checklist law).
// 12 at ~100ms-class hardware cost keeps offline brute force expensive
// while staying inside the login path's budget; raising it further is an
// operator decision (existing digests keep working at their embedded
// cost — bcrypt carries the cost in the hash, so verification is
// cost-agnostic and no migration is needed when this moves).
const PasswordBcryptCost = 12

// MaxPasswordLength bounds bcrypt input (bcrypt reads only 72 BYTES; a
// longer input is truncated silently or refused confusingly by the
// library depending on version — refuse here, up front, so nobody
// relies on bytes that do not exist). The bound is BYTES, not runes:
// a 30-character multi-byte passphrase can already exceed it.
const MaxPasswordLength = 72

// HashPassword derives the bcrypt digest for at-rest storage.
func HashPassword(password string) (string, error) {
	if err := ValidatePassword(password); err != nil {
		return "", err
	}
	h, err := bcrypt.GenerateFromPassword([]byte(password), PasswordBcryptCost)
	if err != nil {
		return "", fmt.Errorf("auth: bcrypt: %w", err)
	}
	return string(h), nil
}

// CheckPassword verifies password against a stored bcrypt hash. Empty or
// malformed stored hashes answer false (a user without a password simply
// cannot log in — proxy/OIDC-fronted deployments may never set one).
func CheckPassword(storedHash, password string) bool {
	if storedHash == "" || !strings.HasPrefix(storedHash, "$2") {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)) == nil
}

// ValidatePassword checks the shape before hashing (length only — the
// policy floor; composition rules age badly and bcrypt carries the rest).
// The ceiling is BYTES (bcrypt's input limit); the floor is runes (a
// multi-byte passphrase's human length).
func ValidatePassword(password string) error {
	n := utf8.RuneCountInString(password)
	if n < MinPasswordLength {
		return fmt.Errorf("auth: password must be at least %d characters", MinPasswordLength)
	}
	if len(password) > MaxPasswordLength {
		return fmt.Errorf("auth: password must be at most %d bytes (bcrypt reads 72 bytes — %d characters here exceed it)",
			MaxPasswordLength, utf8.RuneCountInString(password))
	}
	if n > MaxPasswordLength {
		return fmt.Errorf("auth: password must be at most %d characters (bcrypt reads 72 bytes)", MaxPasswordLength)
	}
	return nil
}

// timingDummy carries a bcrypt hash of an unguessable random value,
// derived once at first use — never a credential, only a constant-work
// comparison target. Callers equalize timing between the
// "unknown principal" and "wrong password" paths (a literal dummy hash
// in source would pin the cost parameter and trip secret scanners;
// deriving it keeps both honest).
var (
	timingDummyOnce sync.Once
	timingDummyHash []byte
)

func timingDummy() []byte {
	timingDummyOnce.Do(func() {
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return // rand failure: the equalizer degrades to a no-op
		}
		if h, err := bcrypt.GenerateFromPassword(buf, PasswordBcryptCost); err == nil {
			timingDummyHash = h
		}
	})
	return timingDummyHash
}

// CheckPasswordTimingDummy runs one bcrypt comparison of password
// against the dummy hash (no credential involved) — the login path uses
// it so an unknown login costs the same as a wrong password.
func CheckPasswordTimingDummy(password string) {
	if h := timingDummy(); len(h) > 0 {
		_ = bcrypt.CompareHashAndPassword(h, []byte(password))
	}
}
