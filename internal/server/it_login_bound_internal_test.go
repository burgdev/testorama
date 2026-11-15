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
	"strings"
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

// TestLoginKnownGoodPairOutlivesIdleSession — B4-22 (fable round 2,
// the named test): the known-good memory lived 30 minutes while
// sessions live 30 days — someone who needs to log in has, almost by
// definition, no fresh pair, so the targeted-lockout defence protected
// the people who did not need it (one address at 10 guesses a minute
// kept a named account locked). The pair proven from IP A, an 8-hour
// idle gap (past the old 30-minute TTL, deep inside a session's
// 30-day life), the account drained from IP B: the login from A
// still succeeds — the pair keeps its exemption for the SESSION
// lifetime (FABLE-DECIDED: TTL = 30 days; the exemption lifts only
// the account block, the IP /64 bound keeps its rate; a restart
// still empties the memory — the signed device cookie is the
// recorded follow-up, out of scope).
func TestLoginKnownGoodPairOutlivesIdleSession(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.TrustedProxies = []string{"127.0.0.1"} })
	e.createUser(t, "b4.idle", false)
	// IP A proves the pair once (records known-good, resets the account).
	if st, raw := loginAttemptFrom(e, "10.1.1.1", "b4.idle", "password-one"); st != http.StatusOK {
		t.Fatalf("seed login from IP-A = %d (%s), want 200", st, raw)
	}
	// THE IDLE GAP: +8 h past the old 30-minute TTL. Applied at the
	// pair-memory state seam because the PRE-FIX memory read the wall
	// clock (a fake-clock jump alone cannot redden it); the fix routes
	// the age through auth.Now, which the same 8 h gap crosses the same
	// way — either clock measures the pair 8 h old, still deep inside a
	// session's 30-day life.
	e.srv.knownGoodMu.Lock()
	k := "b4.idle\x0010.1.1.1"
	at, ok := e.srv.knownGood[k]
	if !ok {
		e.srv.knownGoodMu.Unlock()
		t.Fatalf("no known-good pair recorded for %q — the seed success must write it", k)
	}
	e.srv.knownGood[k] = at.Add(-8 * time.Hour)
	e.srv.knownGoodMu.Unlock()
	// IP B drains the account bucket (10 wrong guesses — B's own IP
	// bucket exactly empties too).
	for i := 0; i < 10; i++ {
		if st, _ := loginAttemptFrom(e, "10.2.2.2", "b4.idle", "wrong-password"); st != http.StatusUnauthorized {
			t.Fatalf("attacker guess %d from IP-B = %d, want 401", i, st)
		}
	}
	// The return from A, 8 h later: 200 — the pair outlives the idle
	// session. The exemption lifts ONLY the account block: A's own IP
	// bucket kept its budget (9 tokens) and takes its one token here.
	if st, raw := loginAttemptFrom(e, "10.1.1.1", "b4.idle", "password-one"); st != http.StatusOK {
		t.Fatalf("idle-session return from IP-A = %d (%s), want 200 — a known-good pair keeps its exemption for the session lifetime (30 days), not 30 minutes", st, rlTrunc(raw, 200))
	}
}

// TestLoginKnownGoodMapEvictsOldestFirstNeverWipes — B4-22's second
// half: the pair memory's bound used to answer pressure by wiping the
// WHOLE map — 8,192 stale-free pairs meant every live exemption gone
// at once (a fleet-wide thundering herd of lockouts, and the junk
// flood that pins the map takes every proven pair down with it).
// FABLE-DECIDED: evict oldest, never wipe. State-seam unit shape (the
// map mechanics are the object under test — 8,193 wire-level logins
// would each cost bcrypt); the B4-20 eviction seam (evictFullLocked)
// is the ratelimit side and stays lossless, untouched.
func TestLoginKnownGoodMapEvictsOldestFirstNeverWipes(t *testing.T) {
	s := &Server{}
	// The old-timer: the FIRST pair recorded (the eviction's target).
	s.recordLoginKnownGood("b4.old-timer", "10.0.0.1")
	// Fill to the bound with fresh pairs — nothing is stale, so the
	// stale-drop pass cannot make room: pure oldest-first pressure.
	for i := 0; i < loginKnownGoodBound-1; i++ {
		s.recordLoginKnownGood(fmt.Sprintf("b4.filler-%d", i), "10.1.0.1")
	}
	if len(s.knownGood) != loginKnownGoodBound {
		t.Fatalf("map holds %d pairs before the capped insert, want %d", len(s.knownGood), loginKnownGoodBound)
	}
	// One more pair, past the bound, nothing stale to drop.
	s.recordLoginKnownGood("b4.newest", "10.2.0.1")
	// NEVER A WIPE: the map keeps its bound of live exemptions (the
	// pre-fix wipe leaves exactly ONE pair — the just-inserted one).
	if len(s.knownGood) != loginKnownGoodBound {
		t.Fatalf("map holds %d pairs after a capped insert, want %d — the whole-map wipe is gone (B4-22)", len(s.knownGood), loginKnownGoodBound)
	}
	// OLDEST-FIRST: the old-timer is the eviction; the newest arrival
	// and the mid-age filler keep their exemptions.
	if s.loginKnownGood("b4.old-timer", "10.0.0.1") {
		t.Fatal("the OLDEST pair kept its exemption — eviction must be oldest-first")
	}
	if !s.loginKnownGood("b4.newest", "10.2.0.1") {
		t.Fatal("the newest pair lost its exemption")
	}
	if !s.loginKnownGood("b4.filler-0", "10.1.0.1") {
		t.Fatal("a mid-age pair lost its exemption — eviction takes the OLDEST pair, never a wipe or a random sample")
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

// TestLoginAccountMapCannotBePinnedByBlockedSource — B4-20 (fable
// round 2, THE must): the account check's Blocked() call ALLOCATED a
// bucket for every unseen login name, and it ran BEFORE the IP check —
// so one unauthenticated address flooding 65,586 junk logins (each
// 429'd by its own drained IP bucket only AFTER the account check had
// already allocated) pinned the account map to its cap. The fail-open
// limiter then stopped tracking new accounts entirely: fable's probe
// measured 40 evaluated guesses (40 verifier calls) against a fresh
// victim where the bound allows 10. The bound must survive the pin:
// 10 evaluated, then the pre-credential account 429 — and a /48-shaped
// brute force (5 rotating /64s) meets exactly that.
func TestLoginAccountMapCannotBePinnedByBlockedSource(t *testing.T) {
	// REVIEW NOTE (fix-b4-20 review, should-fix): with the IP-first
	// order this single-address flood is 429'd at the IP bucket, so it
	// allocates only a handful of account buckets — this test pins the
	// "no account-map allocation before the IP gate" ordering (real
	// regression coverage). The at-cap behaviour itself (allocation-
	// free Blocked + eviction) is covered at the auth level by
	// TestBlockedCheckAllocatesNothing and TestFullBucketsAreEvicted*.
	stepAuthClock(t)
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.TrustedProxies = []string{"127.0.0.1"} })
	e.createUser(t, "b4.pin.victim", false)
	var calls atomic.Int64
	e.srv.sessions.SetPasswordVerifier(func(hash, password string) bool {
		calls.Add(1)
		return false
	})
	// THE PIN: one address floods 65,586 junk logins (unseen names). Its
	// own IP bucket 429s all but the first ~10+refills, but every
	// request ran the ACCOUNT check on the way in — the allocation
	// vector. Junk names are unknown logins, so the evaluated tail costs
	// the timing dummy (bcrypt) — the honest price the fix restores.
	const flood = 65586
	for i := 0; i < flood; i++ {
		e.raw(http.MethodPost, "/api/v1/auth/login", "",
			fmt.Sprintf(`{"login":"pin-junk-%d","password":"wrong-password"}`, i),
			map[string]string{"X-Forwarded-For": "10.66.6.6"})
	}
	// The victim, brute-forced across 5 addresses (a /48-shaped run —
	// the IP bound keys the /64 and rotates with the attacker, so the
	// ACCOUNT bucket is the only bound left): 10 evaluated guesses, then
	// 30 pre-credential 429s "for this account" — 8 attempts per
	// address, every IP bucket stays under its own cap.
	for g := 0; g < 40; g++ {
		status, rawBody := e.raw(http.MethodPost, "/api/v1/auth/login", "",
			`{"login":"b4.pin.victim","password":"wrong-password"}`,
			map[string]string{"X-Forwarded-For": fmt.Sprintf("2001:db8:%x::1", g%5)})
		if g < 10 {
			if status != http.StatusUnauthorized {
				t.Fatalf("victim guess %d = %d, want the honest 401 (body %s)", g+1, status, rlTrunc(rawBody, 160))
			}
			continue
		}
		if status != http.StatusTooManyRequests || !strings.Contains(rawBody, "for this account") {
			t.Fatalf("victim guess %d = %d (%s), want 429 \"for this account\" — the junk pin must not switch the account bound off", g+1, status, rlTrunc(rawBody, 200))
		}
	}
	if n := calls.Load(); n != 10 {
		t.Fatalf("verifier calls after the junk pin = %d, want exactly 10 — guesses past the account cap must never reach the verifier", n)
	}
}

// TestLoginParallelGuessesCannotOvershootBudget — B4-21 (rides the
// B4-20 lane): check and spend were two lock acquisitions with bcrypt
// between them, so 20 parallel guesses on a 10-guess budget were ALL
// evaluated (fable measured 20 × 401, 20 verifier calls — sustained,
// each refill tick admits up to a gate-width of guesses instead of
// one). The spend now precedes the credential check and is atomic:
// past a bucket, at most its capacity of guesses can be in flight.
// 503 is accepted too (the bcrypt gate may refuse and REFUND — a
// refunded attempt is never evaluated); 200 is not (wrong password).
func TestLoginParallelGuessesCannotOvershootBudget(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	e.createUser(t, "b4.race", false)
	var calls atomic.Int64
	e.srv.sessions.SetPasswordVerifier(func(hash, password string) bool {
		calls.Add(1)
		time.Sleep(25 * time.Millisecond) // hold the old check→spend window open
		return false
	})
	const n = 20
	start := make(chan struct{})
	results := make(chan int, n) // one buffered slot per goroutine — collected after wg.Wait
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			st, _ := loginAttempt(e, "b4.race", "wrong-password")
			results <- st
		}()
	}
	close(start)
	wg.Wait()
	close(results)
	guess := 0
	for st := range results {
		guess++
		switch st {
		case http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusServiceUnavailable:
			// 401: evaluated and refused; 429: refused at a bucket
			// BEFORE any credential work; 503: the bcrypt gate was full
			// and the spend was refunded (never evaluated).
		default:
			t.Fatalf("parallel guess %d = %d, want 401/429/503", guess, st)
		}
	}
	if n := calls.Load(); n > loginPerMin {
		t.Fatalf("%d parallel guesses evaluated the verifier %d times on a %d-guess budget — spend must be one atomic call BEFORE the credential check", 20, n, loginPerMin)
	}
	if calls.Load() == 0 {
		t.Fatal("zero guesses were evaluated — the bound must not refuse everything (the 401 lane has to work)")
	}
}

// TestLoginBcryptConcurrencyIsBounded — the process-wide bcrypt gate:
// N parallel bad logins (distinct accounts, distinct IPs — no bucket
// refuses them) never exceed the gate's width inside the verifier.
//
// B4-24 rework (fable round 2): the old test asserted all 24 guesses
// answered 401 — true only with GOMAXPROCS ≥ 24; at GOMAXPROCS=4 the
// gate correctly answers 503 to the overflow and the test was red on
// any small runner (and timing-dependent even on a 20-core box, where
// 24 already exceeds the width). The bound is the gate's OWN width
// (auth.BcryptGateWidth() = GOMAXPROCS at init), not a constant:
// accept 401 or 503, assert peak in-flight ≤ width, and a 503 may
// appear only when the gate was genuinely saturated — the verifier
// HOLDS until every request has fired, so the width requests inside
// the gate sit in the verifier together before anyone releases, and a
// 503 can only mean a full gate (peak == width), never a spurious one.
// Green at GOMAXPROCS=1..N by construction.
func TestLoginBcryptConcurrencyIsBounded(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, func(cfg *config.Config) { cfg.TrustedProxies = []string{"127.0.0.1"} })
	width := auth.BcryptGateWidth()
	const n = 24
	for i := 0; i < n; i++ {
		e.createUser(t, fmt.Sprintf("b4.concurrent.%d", i), false)
	}
	var sent, inflight, maxInflight atomic.Int64
	e.srv.sessions.SetPasswordVerifier(func(hash, password string) bool {
		cur := inflight.Add(1)
		for {
			old := maxInflight.Load()
			if cur <= old || maxInflight.CompareAndSwap(old, cur) {
				break
			}
		}
		// Hold until every request has FIRED: all width gate slots are
		// taken by verifications sitting inside this function while the
		// rest hit the full gate — a 503 can then only be the honest
		// backpressure of a saturated gate.
		for sent.Load() < n {
			time.Sleep(200 * time.Microsecond)
		}
		time.Sleep(5 * time.Millisecond)
		inflight.Add(-1)
		return false
	})
	results := make(chan int, n) // one buffered slot per goroutine — collected after wg.Wait
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sent.Add(1)
			login := fmt.Sprintf("b4.concurrent.%d", i)
			st, _ := loginAttemptFrom(e, fmt.Sprintf("10.9.%d.9", i), login, "wrong-password")
			results <- st
		}()
	}
	wg.Wait()
	close(results)
	saw503 := false
	guess := 0
	for st := range results {
		guess++
		switch st {
		case http.StatusUnauthorized: // evaluated
		case http.StatusServiceUnavailable: // full gate, spend refunded
			saw503 = true
		default:
			t.Errorf("parallel guess %d = %d, want 401 (evaluated) or 503 (full gate) — distinct accounts, distinct IPs, nothing else blocks", guess, st)
		}
	}
	if max := maxInflight.Load(); max > int64(width) {
		t.Fatalf("max in-flight verifications = %d, gate width = %d — the bcrypt gate must bound concurrent verifications", max, width)
	}
	if saw503 && maxInflight.Load() < int64(width) {
		t.Fatalf("a 503 fired with peak in-flight = %d < width %d — 503 is honest only from a genuinely full gate (the barrier hold puts width verifications inside the verifier first)", maxInflight.Load(), width)
	}
}
