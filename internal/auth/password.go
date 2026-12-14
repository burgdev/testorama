package auth

import (
	"crypto/rand"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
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

// passwordCost is the bcrypt cost IN FORCE for the hasher and the timing
// dummy (fix-server-battery-bound R-B1): PasswordBcryptCost in every
// binary, lowered only inside a test binary by SetPasswordCostForTest.
// Atomic: the login path reads it on every unknown-account attempt.
var passwordCost atomic.Int32

func init() { passwordCost.Store(PasswordBcryptCost) }

// SetPasswordCostForTest lowers the bcrypt cost in force (the hasher AND
// the timing dummy move together) to a value in [bcrypt.MinCost,
// PasswordBcryptCost] and answers the restore, which puts the default
// back. TEST-ONLY: it panics outside a test binary (testing.Testing()),
// and for a value outside the range (a raise above PasswordBcryptCost is
// never its business). No non-test file may call it (the source-scan pin
// in password_cost_test.go). Call it from TestMain or a non-parallel
// test; the restore is never refused.
func SetPasswordCostForTest(cost int) (restore func()) {
	if !testing.Testing() {
		panic("auth.SetPasswordCostForTest: refused outside a test binary")
	}
	if cost < bcrypt.MinCost || cost > PasswordBcryptCost {
		panic(fmt.Sprintf("auth.SetPasswordCostForTest: cost %d outside [%d, %d]",
			cost, bcrypt.MinCost, PasswordBcryptCost))
	}
	passwordCost.Store(int32(cost))
	return func() { passwordCost.Store(PasswordBcryptCost) }
}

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
	h, err := bcrypt.GenerateFromPassword([]byte(password), int(passwordCost.Load()))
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

// --- the login plane's bcrypt concurrency gate (fix-b4-musts B4-01) ----------
//
// Every login attempt costs one bcrypt (real or timing-equalizing dummy)
// on a mount-public route: unbounded concurrency turns the login plane
// into a CPU-exhaustion lane (N parallel junk logins pin N cores for as
// long as the attacker cares). The gate bounds concurrent bcrypt
// verifications process-wide at GOMAXPROCS: the CPUs the operator sized
// the box with, doing nothing else while a verification runs. When the
// gate is full the login answers 503 + Retry-After — honest backpressure,
// never a silent queue (a queue would hand the attacker the DoS anyway).

// bcryptGate is the process-wide semaphore (never resized at runtime).
var bcryptGate = make(chan struct{}, bcryptGateWidth())

// bcryptGateWidth is the gate width: GOMAXPROCS, at least 1.
func bcryptGateWidth() int {
	if n := runtime.GOMAXPROCS(0); n > 0 {
		return n
	}
	return 1
}

// BcryptGateWidth reports the bcrypt concurrency bound (the adversarial
// test's expected width; production code never needs it).
func BcryptGateWidth() int { return cap(bcryptGate) }

// ErrBcryptBusy reports a full bcrypt gate; the login handler maps it to
// 503 + Retry-After (the credential was never checked — no oracle).
var ErrBcryptBusy = errors.New("auth: bcrypt verification capacity is full, retry shortly")

// acquireBcryptSlot takes one gate slot without waiting (a WAITING queue
// is the CPU-DoS with extra steps; refuse instead).
func acquireBcryptSlot() error {
	select {
	case bcryptGate <- struct{}{}:
		return nil
	default:
		return ErrBcryptBusy
	}
}

// releaseBcryptSlot returns one gate slot.
func releaseBcryptSlot() { <-bcryptGate }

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
// derived at the cost in force and RE-DERIVED when that cost moves (in
// production it never moves: once per process) — never a credential,
// only a constant-work comparison target. Callers equalize timing between
// the "unknown principal" and "wrong password" paths (a literal dummy
// hash in source would pin the cost parameter and trip secret scanners;
// deriving it keeps both honest). The equal-cost law holds by
// construction: the dummy always carries the cost the hasher uses.
type dummyEntry struct {
	cost int32
	hash []byte
}

var (
	timingDummyMu  sync.Mutex
	timingDummyCur atomic.Pointer[dummyEntry]
)

func timingDummy() []byte {
	cost := passwordCost.Load()
	if e := timingDummyCur.Load(); e != nil && e.cost == cost {
		return e.hash
	}
	timingDummyMu.Lock()
	defer timingDummyMu.Unlock()
	cost = passwordCost.Load()
	if e := timingDummyCur.Load(); e != nil && e.cost == cost {
		return e.hash
	}
	e := &dummyEntry{cost: cost}
	buf := make([]byte, 32)
	// rand failure: the equalizer degrades to a no-op (nil hash) at this cost.
	if _, err := rand.Read(buf); err == nil {
		if h, err := bcrypt.GenerateFromPassword(buf, int(cost)); err == nil {
			e.hash = h
		}
	}
	timingDummyCur.Store(e)
	return e.hash
}

// CheckPasswordTimingDummy runs one bcrypt comparison of password
// against the dummy hash (no credential involved) — the login path uses
// it so an unknown login costs the same as a wrong password.
func CheckPasswordTimingDummy(password string) {
	if h := timingDummy(); len(h) > 0 {
		_ = bcrypt.CompareHashAndPassword(h, []byte(password))
	}
}
