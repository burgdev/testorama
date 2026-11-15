// it_login_bound_internal_test.go — the B4-01 adversarial battery
// (openspec fix-b4-musts; fable Block 4 finding B4-01: "the login
// limiter bounds nothing"). The pre-fix handler ran the bcrypt check
// FIRST and consulted the three limiters only afterwards — a correct
// guess always 200'd, so password guessing was unbounded and every
// request bought unthrottled bcrypt CPU on a mount-public route.
//
// THE RULING (FABLE-DECIDED): a real bound beats "the correct password
// is never refused". The limiter counts EVERY attempt (correct or not)
// against the per-IP bucket; a pre-credential non-consuming block
// check on the IP and ACCOUNT buckets answers 429 BEFORE any bcrypt;
// failures alone spend the account/org buckets; success resets the
// ACCOUNT bucket only and records a known-good (account, ip-prefix)
// pair that survives targeted account lockout.
//
// Written FIRST and red against the pre-fix handler.
package server

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
)

// loginAttempt posts one credential attempt and answers status + error code.
func loginAttempt(e *sweepEnv, login, password string) (int, string) {
	e.t.Helper()
	status, body := e.call("POST", "/api/v1/auth/login", "",
		map[string]any{"login": login, "password": password, "session_name": "b4"})
	if status != http.StatusOK && status != http.StatusUnauthorized {
		code, _ := body["error"].(string)
		return status, code
	}
	return status, ""
}

// loginAttemptFrom posts one attempt from a chosen client IP (the
// trusted-proxy lane: XFF keys the buckets when the peer is trusted).
func loginAttemptFrom(e *sweepEnv, xffIP, login, password string) (int, string) {
	e.t.Helper()
	body := fmt.Sprintf(`{"login":%q,"password":%q,"session_name":"b4"}`, login, password)
	status, raw := e.raw(http.MethodPost, "/api/v1/auth/login", "", body,
		map[string]string{"X-Forwarded-For": xffIP})
	if status != http.StatusOK && status != http.StatusUnauthorized {
		return status, raw
	}
	return status, ""
}

// TestLoginBlockedGuessNeverReachesVerifier — THE headline: after ten
// failures from one IP, the CORRECT password from that IP is refused
// (429) and never reaches the credential check. Pre-fix: 200 — the
// bound did not exist (fable: "fails today").
func TestLoginBlockedGuessNeverReachesVerifier(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	e.createUser(t, "b4.victim", false)
	for i := 0; i < 10; i++ {
		if st, _ := loginAttempt(e, "b4.victim", "wrong-password"); st != http.StatusUnauthorized {
			t.Fatalf("wrong guess %d = %d, want 401", i, st)
		}
	}
	st, code := loginAttempt(e, "b4.victim", "password-one")
	if st != http.StatusTooManyRequests || code != "rate-limited" {
		t.Fatalf("correct password after 10 guesses = %d (%s), want 429 rate-limited — the bound must count every attempt, correct or not",
			st, code)
	}
}

// TestLoginOwnAccountSuccessDoesNotRefillIPBudget — the interleaver: an
// attacker holding a valid account alternates nine victim guesses with
// one OWN successful login. Success no longer resets (or refuses to
// count against) the per-IP bucket, so guess 11 hits the bound (the
// pre-fix success path reset all three buckets and the run never dried).
func TestLoginOwnAccountSuccessDoesNotRefillIPBudget(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	e.createUser(t, "b4.victim", false)
	e.createUser(t, "b4.attacker", false)
	for round := 0; round < 1; round++ {
		for i := 0; i < 9; i++ {
			if st, _ := loginAttempt(e, "b4.victim", "wrong-password"); st != http.StatusUnauthorized {
				t.Fatalf("victim guess %d.%d = %d, want 401", round, i, st)
			}
		}
		if st, _ := loginAttempt(e, "b4.attacker", "password-one"); st != http.StatusOK {
			t.Fatalf("attacker own login %d = %d, want 200 (a valid login still works)", round, st)
		}
	}
	// Guess 11: the per-IP bucket spent 10 tokens (nine failures + the
	// attacker's counted success) — the bound holds.
	if st, code := loginAttempt(e, "b4.victim", "wrong-password"); st != http.StatusTooManyRequests {
		t.Fatalf("guess 11 after interleave = %d (%s), want 429 — success must not refill the per-IP budget", st, code)
	}
}

// TestLoginBlockedGuessNeverRunsBcrypt — the seam half of the headline
// test: with a counting verifier installed, ten wrong passwords cost
// ten verifications, and the 429'd eleventh (CORRECT) attempt costs
// ZERO — the block check refuses before any bcrypt.
func TestLoginBlockedGuessNeverRunsBcrypt(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	e.createUser(t, "b4.count", false)
	var calls atomic.Int64
	e.srv.sessions.SetPasswordVerifier(func(hash, password string) bool {
		calls.Add(1)
		return password == "password-one" && hash != ""
	})
	for i := 0; i < 10; i++ {
		if st, _ := loginAttempt(e, "b4.count", "wrong-password"); st != http.StatusUnauthorized {
			t.Fatalf("wrong guess %d = %d, want 401", i, st)
		}
	}
	if n := calls.Load(); n != 10 {
		t.Fatalf("verifier calls after 10 failures = %d, want 10", n)
	}
	if st, _ := loginAttempt(e, "b4.count", "password-one"); st != http.StatusTooManyRequests {
		t.Fatalf("blocked correct guess = %d, want 429", st)
	}
	if n := calls.Load(); n != 10 {
		t.Fatalf("verifier calls after the 429 = %d, want 10 — the block must refuse BEFORE bcrypt", n)
	}
}

// TestLoginKnownGoodPairSurvivesTargetedLockout — fable's sketch: the
// victim's ACCOUNT bucket drained from IP B; the victim logs in fine
// from IP A where the (account, ip-prefix) pair proved itself — and the
// exemption never lifts the IP block (a drained IP-A bucket still
// refuses that pair).
func TestLoginKnownGoodPairSurvivesTargetedLockout(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.TrustedProxies = []string{"127.0.0.1"} })
	e.createUser(t, "b4.pair", false)
	// IP A proves the pair once (records known-good, resets account).
	if st, raw := loginAttemptFrom(e, "10.1.1.1", "b4.pair", "password-one"); st != http.StatusOK {
		t.Fatalf("seed login from IP-A = %d (%s), want 200", st, raw)
	}
	// IP B drains the account bucket (and its own IP bucket).
	for i := 0; i < 10; i++ {
		if st, _ := loginAttemptFrom(e, "10.2.2.2", "b4.pair", "wrong-password"); st != http.StatusUnauthorized {
			t.Fatalf("attacker guess %d from IP-B = %d, want 401", i, st)
		}
	}
	// The attacker's own correct password from IP B: 429 — no known-good
	// there, and both buckets are drained.
	if st, _ := loginAttemptFrom(e, "10.2.2.2", "b4.pair", "password-one"); st != http.StatusTooManyRequests {
		t.Fatalf("attacker correct guess from drained IP-B = %d, want 429", st)
	}
	// The victim from IP A: the account block is lifted by the known-good
	// pair, IP-A's bucket is untouched → 200.
	if st, raw := loginAttemptFrom(e, "10.1.1.1", "b4.pair", "password-one"); st != http.StatusOK {
		t.Fatalf("victim login from known-good IP-A = %d (%s), want 200 — the pair survives the targeted drain", st, raw)
	}
	// The exemption NEVER lifts the IP block: IP-A's bucket has 8 tokens
	// left (10 − the seed success − the survivor success), so eight more
	// failures drain it and the same pair then refuses.
	for i := 0; i < 8; i++ {
		if st, _ := loginAttemptFrom(e, "10.1.1.1", "b4.pair", "wrong-password"); st != http.StatusUnauthorized {
			t.Fatalf("victim-IP drain guess %d = %d, want 401 (success reset the account bucket)", i, st)
		}
	}
	if st, _ := loginAttemptFrom(e, "10.1.1.1", "b4.pair", "password-one"); st != http.StatusTooManyRequests {
		t.Fatalf("correct guess from a drained IP-A = %d, want 429 — the known-good exemption never lifts the IP block", st)
	}
}

// TestLoginAccountOverflowDoesNotLockFreshAccounts — fable's map-
// overflow ruling: the account limiter's keyspace fails OPEN at its
// cardinality cap. 64K junk logins pin the map; a NEVER-SEEN login
// with the right password still succeeds (the overflow bucket that
// pools address floods must never pool accounts).
func TestLoginAccountOverflowDoesNotLockFreshAccounts(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	// Pin the account limiter's map at its cap with junk keys (direct
	// limiter seam — the wire-level spend is pinned above; each key's
	// own bucket stays full, nothing here touches a real account).
	const keyspaceCap = 1 << 16
	for i := 0; i < keyspaceCap+10; i++ {
		if ok, _ := e.srv.accountLimiter.Allow(fmt.Sprintf("junk-%d", i), auth.Now()); !ok {
			t.Fatalf("junk key %d unexpectedly blocked — each fresh key gets its own bucket", i)
		}
	}
	// A never-seen account with the RIGHT password: 200 — the fail-open
	// keyspace answers "not blocked" for unseen keys at the cap.
	e.createUser(t, "b4.fresh", false)
	if st, _ := loginAttempt(e, "b4.fresh", "password-one"); st != http.StatusOK {
		t.Fatalf("fresh account login over a pinned account map = %d, want 200 — overflow must never lock untracked accounts", st)
	}
}

// TestLoginBcryptConcurrencyIsBounded — the process-wide bcrypt gate:
// N parallel bad logins (distinct accounts, distinct IPs — no bucket
// refuses them) never exceed the gate's width inside the verifier.
func TestLoginBcryptConcurrencyIsBounded(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.TrustedProxies = []string{"127.0.0.1"} })
	const n = 24
	for i := 0; i < n; i++ {
		e.createUser(t, fmt.Sprintf("b4.concurrent.%d", i), false)
	}
	var inflight, maxInflight atomic.Int64
	e.srv.sessions.SetPasswordVerifier(func(hash, password string) bool {
		cur := inflight.Add(1)
		for {
			old := maxInflight.Load()
			if cur <= old || maxInflight.CompareAndSwap(old, cur) {
				break
			}
		}
		time.Sleep(15 * time.Millisecond) // widen the overlap window
		inflight.Add(-1)
		return false
	})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			login := fmt.Sprintf("b4.concurrent.%d", i)
			if st, _ := loginAttemptFrom(e, fmt.Sprintf("10.9.%d.9", i), login, "wrong-password"); st != http.StatusUnauthorized {
				t.Errorf("parallel guess %d = %d, want 401 (distinct accounts, distinct IPs — nothing blocks)", i, st)
			}
		}(i)
	}
	wg.Wait()
	if max := maxInflight.Load(); max > int64(auth.BcryptGateWidth()) {
		t.Fatalf("max in-flight verifications = %d, gate width = %d — the bcrypt gate must bound concurrent verifications", max, auth.BcryptGateWidth())
	}
}
