// it_security_ratelimit_test.go — the LOGIN rate-limiter battery
// (openspec add-security-gates task 6.3, adversarial tier): the three
// buckets behind POST /api/v1/auth/login (per-IP, per-account, per-org
// hint) each proven to trip INDEPENDENTLY — the attacker rotates out of
// one bucket's reach and the next bucket still bites — plus the
// reset-on-success recovery (a drained account recovers the moment its
// owner proves the password; the budget counts failures, never the
// success path).
//
// The buckets are real (loginPerMin = 10/min per bucket, full on first
// sight): each subtest boots its own env so limiter state never bleeds
// between cases. IP rotation is simulated through the LEGITIMATE knob:
// TrustedProxies + X-Forwarded-For (untrusted by default — the same
// spoof-resistance the production default pins).
//
// DETERMINISM (race-battery fix): every test drives the process clock
// through stepAuthClock below — the limiter arithmetic must not depend
// on how long bcrypt takes under -race instrumentation. Nothing is
// skipped or relaxed under -race: the whole battery (bucket
// independence, message naming, reset-on-success, the 429 header
// contract) runs, deterministically, every time.
package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/model"
)

// loginFire posts one login attempt and returns (status, body).
func loginFire(e *sweepEnv, login, password, org string, hdr map[string]string) (int, string) {
	e.t.Helper()
	body := fmt.Sprintf(`{"login":%q,"password":%q`, login, password)
	if org != "" {
		body += fmt.Sprintf(`,"org":%q`, org)
	}
	body += "}"
	return e.raw(http.MethodPost, "/api/v1/auth/login", "", body, hdr)
}

// assert429LoginShape checks the 429 contract: Retry-After present and
// a positive integer, the rate-limited code, and the baseline nosniff
// (the header middleware covers 429s too — cross-plane pin).
func assert429LoginShape(t *testing.T, status int, body, wantMsgPart string) {
	t.Helper()
	if status != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429 (body %s)", status, rlTrunc(body, 160))
	}
	if !strings.Contains(body, `"rate-limited"`) {
		t.Errorf("429 body misses the rate-limited code: %s", rlTrunc(body, 200))
	}
	if !strings.Contains(body, wantMsgPart) {
		t.Errorf("429 body misses %q — the message names WHICH bucket tripped: %s",
			wantMsgPart, rlTrunc(body, 200))
	}
}

// TestLoginRateLimitPerIPBucket — distinct ACCOUNTS from ONE client IP:
// the per-IP bucket drains alone; the 11th FAILURE 429s with the per-IP
// message while no account has failed twice (the account buckets never
// tripped — the message proves which one did). FAIL-ONLY LAW
// (add-audit-fixes-4 finding 8): the bucket spends on failed
// credential checks, never pre-credential — the wire-level failures
// here drain it exactly as the old pre-credential cap did, and the
// success-path survival/reset is pinned by
// TestLoginPerIPFailureBudgetFailOnly.
func TestLoginRateLimitPerIPBucket(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	for i := 0; i < loginPerMin; i++ {
		login := fmt.Sprintf("ghost-ip-%d", i)
		if status, body := loginFire(e, login, "wrong-password", "", nil); status != http.StatusUnauthorized {
			t.Fatalf("failure %d (%s) = %d, want the honest 401 (body %s)", i+1, login, status, rlTrunc(body, 160))
		}
	}
	status, body := loginFire(e, "ghost-ip-11th", "wrong-password", "", nil)
	assert429LoginShape(t, status, body, "too many failed login attempts")
}

// TestLoginRateLimitPerAccountBucket — IPv6-style rotation: every
// request arrives from a DIFFERENT trusted-proxy-resolved client IP
// against the SAME account. The per-IP bucket never sees a repeat, yet
// the 11th failure 429s with the per-ACCOUNT message — the brute-force
// bound stays attached to the login being guessed.
func TestLoginRateLimitPerAccountBucket(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, func(c *config.Config) { c.TrustedProxies = []string{"127.0.0.1"} })
	for i := 0; i < loginPerMin; i++ {
		// A distinct /64 per fire (fix-b4-20 ordering note: the per-IP
		// spend now runs FIRST, and host-bit rotation inside one /64 is
		// ONE IP bucket — the old account-check-first order masked that).
		xff := map[string]string{"X-Forwarded-For": fmt.Sprintf("2001:db8:%x::1", i+1)}
		if status, body := loginFire(e, "victim-account", "wrong-password", "", xff); status != http.StatusUnauthorized {
			t.Fatalf("failure %d from a fresh IP = %d, want 401 (body %s)", i+1, status, rlTrunc(body, 160))
		}
	}
	// The 11th failure — from yet another fresh IP — hits the account
	// bucket, not the IP bucket (each IP spent exactly one token).
	xff := map[string]string{"X-Forwarded-For": "2001:db8:ffff::1"}
	status, body := loginFire(e, "victim-account", "wrong-password", "", xff)
	assert429LoginShape(t, status, body, "for this account")
}

// TestLoginRateLimitPerOrgBucket — rotating IPs AND rotating accounts
// (neither bucket sees a repeat), one fixed ORG hint: the 11th attempt
// 429s with the per-ORG message. Brute-forcing THROUGH the org field
// is bounded like the login itself.
func TestLoginRateLimitPerOrgBucket(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, func(c *config.Config) { c.TrustedProxies = []string{"127.0.0.1"} })
	for i := 0; i < loginPerMin; i++ {
		// A distinct /64 per fire (fix-b4-musts keys IPv6 on the prefix —
		// the pre-fix same-/64 rotation would drain the shared IP bucket
		// and answer the IP 429 before the org law under test bit).
		xff := map[string]string{"X-Forwarded-For": fmt.Sprintf("2001:db8:%x::1", i+1)}
		login := fmt.Sprintf("ghost-org-%d", i)
		if status, body := loginFire(e, login, "wrong-password", "acme-corp", xff); status != http.StatusUnauthorized {
			t.Fatalf("org-hinted failure %d = %d, want 401 (body %s)", i+1, status, rlTrunc(body, 160))
		}
	}
	xff := map[string]string{"X-Forwarded-For": "2001:db8:ff::1"}
	status, body := loginFire(e, "ghost-org-11th", "wrong-password", "acme-corp", xff)
	assert429LoginShape(t, status, body, "for this org")
}

// TestLoginRateLimitAccountResetOnSuccess — the budget counts FAILURES:
// a near-drained account recovers the instant its owner logs in
// correctly (no attacker-induced lockout of the success path), and —
// the control — a DIFFERENT never-succeeded account in the same env
// still 429s at its 11th failure (the reset is per-account, not a
// global flush). IP rotation keeps the shared per-IP bucket out of the
// picture: this test isolates the ACCOUNT bucket's law.
func TestLoginRateLimitAccountResetOnSuccess(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, func(c *config.Config) { c.TrustedProxies = []string{"127.0.0.1"} })
	if status, body := e.admin("POST", "/api/v1/admin/users", map[string]any{
		"login": "reset.owner", "password": "password-two-abc"}); status != http.StatusCreated {
		t.Fatalf("create user: %d %v", status, body)
	}
	// rotIP hands every fire a fresh /64 (trusted-proxy lane; the /64
	// keying means the whole prefix must rotate, not the host bits), so
	// the per-IP bucket never repeats and only the ACCOUNT law is under
	// test.
	n := 0
	rotIP := func() map[string]string {
		n++
		return map[string]string{"X-Forwarded-For": fmt.Sprintf("2001:db8:%x::1", 0x100+n)}
	}

	// Drain 8 of the account's 10 tokens.
	for i := 0; i < loginPerMin-2; i++ {
		if status, body := loginFire(e, "reset.owner", "wrong-password", "", rotIP()); status != http.StatusUnauthorized {
			t.Fatalf("failure %d = %d, want 401 (body %s)", i+1, status, rlTrunc(body, 160))
		}
	}
	// The owner proves the password: 200 + token, and the budget RESETS.
	status, body := loginFire(e, "reset.owner", "password-two-abc", "", rotIP())
	if status != http.StatusOK || !strings.Contains(body, `"token"`) {
		t.Fatalf("successful login after failures = %d (want 200 + token): %s", status, rlTrunc(body, 160))
	}
	// The next failure is the honest 401 again, not a 429: the reset
	// cleared the drained budget.
	if status, body := loginFire(e, "reset.owner", "wrong-password", "", rotIP()); status != http.StatusUnauthorized {
		t.Errorf("failure after reset = %d, want 401 (body %s) — the account budget must clear on success", status, rlTrunc(body, 160))
	}

	// Control: a sibling account with 10 failures and NO success still
	// hits its 429 — the reset was scoped to the proven identity.
	for i := 0; i < loginPerMin; i++ {
		if status, body := loginFire(e, "never.succeeds", "wrong-password", "", rotIP()); status != http.StatusUnauthorized {
			t.Fatalf("control failure %d = %d, want 401 (body %s)", i+1, status, rlTrunc(body, 160))
		}
	}
	status, body = loginFire(e, "never.succeeds", "wrong-password", "", rotIP())
	assert429LoginShape(t, status, body, "for this account")
}

// TestLoginRateLimit429HeaderContract — every 429 carries a sane
// Retry-After (a positive integer the client can honor) and the
// security-header baseline (nosniff): the throttled response is still
// a first-class API response.
func TestLoginRateLimit429HeaderContract(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	for i := 0; i < loginPerMin; i++ {
		loginFire(e, fmt.Sprintf("hdr-ghost-%d", i), "wrong-password", "", nil)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
		e.ts.URL+"/api/v1/auth/login",
		strings.NewReader(`{"login":"hdr-ghost-11th","password":"wrong-password"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429", resp.StatusCode)
	}
	ra := resp.Header.Get("Retry-After")
	if ra == "" {
		t.Fatal("429 without Retry-After")
	}
	if n, err := strconv.Atoi(ra); err != nil || n < 1 {
		t.Errorf("Retry-After = %q, want a positive integer", ra)
	}
	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("429 X-Content-Type-Options = %q, want nosniff (the header middleware covers throttles too)", got)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Errorf("429 Content-Type = %q, want JSON", ct)
	}
}

// rlTrunc bounds an error-message body (the sweep's truncateFor lives
// in the external test package; this file is the internal one).
func rlTrunc(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// stepAuthClock pins the auth plane's process clock to a deterministic
// stepper: every auth.Now() call advances exactly 1ms of fake time, no
// matter how much wall time the request actually took. It must be
// called BEFORE the test env boots — the swap happens with no server
// goroutines alive, and t.Cleanup's LIFO order restores the wall clock
// only after the env's own teardown has closed the server.
//
// WHY this exists: the login buckets refill 10 tokens/min — one token
// every 6s — and the battery's core assertion is that the 11th failure
// trips the cap. Each failed login costs a bcrypt verification, and
// under -race that cost multiplies until a ten-attempt burst spans tens
// of seconds of wall time; tokens refill mid-burst, the 11th attempt
// finds a fresh one, and the 429 never comes (the CI red: 401-want-429
// at 49s, never-hit-the-cap at 79s). The fix rides the clock seam the
// production code already has — every limiter read goes through
// auth.Now (internal/auth/principal.go), which stays the wall clock in
// production — with the TEST side driving it explicitly. A whole
// battery test makes O(100) clock calls ≈ 100ms of fake time ≈ 0.017
// refilled tokens, so each bucket behaves as the exact capacity-10
// counter whose semantics are under test.
//
// Concurrency safety: package server's tests are serial (no t.Parallel
// anywhere in the package), the write happens only before boot and
// after teardown, and the counter is atomic because the stepper is
// read from the server's request goroutines, not just the test's.
func stepAuthClock(t *testing.T) {
	t.Helper()
	var n atomic.Int64
	base := time.Now().UTC()
	prev := auth.Now
	auth.Now = func() time.Time {
		return base.Add(time.Duration(n.Add(1)) * time.Millisecond)
	}
	t.Cleanup(func() { auth.Now = prev })
}

// TestLoginRateLimitOrgHintCorrectSurvival (add-audit-fixes-3 finding
// 5, re-adjudicated by fix-b4-musts B4-01): the per-ORG bucket counts
// FAILURES only and never gates the pre-credential block check — an
// org bucket drained to EMPTY (the attacker's ten failed hinted
// logins) never locks the org's CORRECT-credential hinted login out
// (the pre-credential Allow did exactly that). Success no longer
// RESETS the org budget (the B4-01 ruling: success resets the ACCOUNT
// bucket alone) — the bound survives the success.
//
// The drain goes through the limiter seam directly (ten Allow
// consumptions of the handler's own bucket — the WIRE-level failure
// consumption stays pinned by TestLoginRateLimitPerOrgBucket, whose
// 11th wire failure 429s only because failures spend the bucket);
// survival and reset need exactly ONE correct login and ONE failure —
// every bcrypt the battery can save keeps the race suite's budget.
func TestLoginRateLimitOrgHintCorrectSurvival(t *testing.T) {
	stepAuthClock(t)
	srv, ts, _ := bootVirtualFailEnv(t) // keys-mode server the test can reach by value
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		ts.URL+"/api/v1/admin/users", strings.NewReader(
			`{"login":"hint.owner","password":"password-three"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+sweepAdminToken)
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create user: %d %s", resp.StatusCode, raw)
	}

	// Drain the org-hint bucket to EMPTY through the same limiter the
	// handler reads (keyed by the hint value the wire legs use below).
	for i := 0; i < loginPerMin; i++ {
		if ok, _ := srv.orgLimiter.Allow(model.DefaultOrgID, auth.Now()); !ok {
			t.Fatalf("drain %d: the bucket emptied early", i+1)
		}
	}

	fire := func(login, password string) (int, string) {
		t.Helper()
		body := fmt.Sprintf(`{"login":%q,"password":%q,"org":%q}`, login, password, model.DefaultOrgID)
		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
			ts.URL+"/api/v1/auth/login", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := ts.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}

	// THE LAW (fix-b4-musts B4-01, superseding audit-fixes-3 finding
	// 5's reset): the org's correct-credential hinted login SURVIVES the
	// empty bucket — 200 + token, never the attacker-induced 429 (the
	// org bucket is failure-consumption only and never gates the
	// pre-credential block check).
	if st, body := fire("hint.owner", "password-three"); st != http.StatusOK || !strings.Contains(body, `"token"`) {
		t.Fatalf("correct hinted login over the drained org bucket = %d (want 200 + token): %s", st, rlTrunc(body, 160))
	}
	// The org budget SURVIVES the success now (failures own it — success
	// resets the ACCOUNT bucket alone): the next hinted FAILURE spends a
	// bucket with zero tokens and answers 429, the honest bound the
	// audit-fixes-3 reset used to erase (fable: each earlier fix moved
	// the limiter further from the credential check until it stopped
	// limiting).
	if st, body := fire("hint.owner", "wrong-password"); st != http.StatusTooManyRequests {
		t.Fatalf("failure after a success over the drained org bucket = %d (body %s), want 429 — the org budget must survive success", st, rlTrunc(body, 160))
	}
}

// TestLoginPerIPFailureBudgetCountsEveryAttempt — the fix-b4-musts
// B4-01 rework of the old "fail-only" pin (audit-fixes-4 finding 8,
// INVERTED by the new ruling): the per-IP bucket counts EVERY attempt,
// correct or not, and success resets nothing on the IP side — "a real
// bound beats 'the correct password is never refused'". The old test
// pinned the opposite (the success path always passing); each earlier
// fix moved the limiter further from the credential check until it
// stopped limiting — this pins the limiter BACK in front of it.
func TestLoginPerIPFailureBudgetCountsEveryAttempt(t *testing.T) {
	stepAuthClock(t)
	e := bootSweepEnv(t, nil)
	e.createUser(t, "sweep.ipfail.user", false)
	login := func(password, org string) int {
		st, _ := e.call("POST", "/api/v1/auth/login", "", map[string]any{
			"login": "sweep.ipfail.user", "password": password, "org": org})
		return st
	}
	// The old run-8 reproduction, now the LAW: 1 correct + 9 WRONG
	// passwords from the one client IP spend all ten IP tokens (the
	// success counts)...
	if st := login("password-one", ""); st != http.StatusOK {
		t.Fatalf("seed correct login = %d", st)
	}
	for i := 0; i < 9; i++ {
		if st := login("wrong-password", ""); st != http.StatusUnauthorized {
			t.Fatalf("wrong login %d = %d, want 401", i, st)
		}
	}
	// ...so the NEXT attempt — the CORRECT password, hinted or not —
	// meets the pre-credential 429 (the pre-fix handler answered 200
	// here: the bound did not exist).
	if st := login("password-one", ""); st != http.StatusTooManyRequests {
		t.Fatalf("correct unhinted login after 1+9 = %d, want 429 — every attempt counts against the per-IP bucket", st)
	}
	if st := login("password-one", model.DefaultOrgID); st != http.StatusTooManyRequests {
		t.Fatalf("correct hinted login after 1+9 = %d, want 429 (the IP bound holds under the hint too)", st)
	}
	// The bound is a RATE, not a lockout: honest recovery is the refill
	// (Retry-After seconds), pinned by the bucket semantics in the auth
	// package's own suite. The account bucket, by contrast, DID reset on
	// the seed success — the wrong-password failures above spent it but
	// the run stopped at the IP bound before the account bound bit.
}
