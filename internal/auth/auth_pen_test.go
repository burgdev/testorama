// TEST-VERIFY pen-test round (change add-auth-config): adversarial SSE
// topic shapes against the enforcement middleware (comma-joined, repeated
// params, whitespace, %-escapes — nothing may smuggle a testRun topic or a
// foreign project past the check), admin-token bootstrap edges (env wins,
// stored digest reused, CORRUPT digest re-minted instead of locking out),
// and deterministic pins of the soft-revocation barrier (both critical
// sections hold revMu). Run with -race (CI does).
package auth

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"encoding/hex"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// --- SSE topic bypass shapes (unit; e2e variants in it_auth_pen_test.go) ---

// TestSSETopicBypassShapesDeniedToProjectKeys throws every encoding shape
// an attacker could use to smuggle a testRun.<id> topic (cross-project
// frame leak) or a foreign project.<id> past checkProject. All parts of
// every topics value — comma-joined AND repeated — are checked.
func TestSSETopicBypassShapesDeniedToProjectKeys(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	tok, _, err := storeOf(mw).Create(context.Background(),
		NewKey{Org: model.DefaultOrgID, Name: "scoped", Projects: []string{"own"}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	denials := []struct {
		label string
		query string
		want  int // 403 = testRun/global denial, 404 = foreign project no-leak
	}{
		{"testRun hidden after own project", "/api/v1/events?topics=project.own,testrun.victim-id", 403},
		{"testRun first, own project after", "/api/v1/events?topics=testrun.victim-id,project.own", 403},
		{"percent-encoded comma", "/api/v1/events?topics=project.own%2Ctestrun.victim-id", 403},
		{"leading space", "/api/v1/events?topics=%20testrun.victim-id", 403},
		{"trailing space", "/api/v1/events?topics=testrun.victim-id%20", 403},
		{"plus-encoded space", "/api/v1/events?topics=+testrun.victim-id", 403},
		{"space inside after prefix", "/api/v1/events?topics=testrun.%20victim-id", 403},
		{"repeated param smuggles testRun", "/api/v1/events?topics=project.own&topics=testrun.victim-id", 403},
		{"star mixed with testRun", "/api/v1/events?topics=*%2Ctestrun.victim-id", 403},
		{"star then own project", "/api/v1/events?topics=*%2Cproject.own", 403},
		{"own project then star", "/api/v1/events?topics=project.own,*", 403},
		{"repeated param smuggles star", "/api/v1/events?topics=project.own&topics=*", 403},
		{"empty entry beside own project", "/api/v1/events?topics=project.own,", 403},
		{"empty topics value = global stream", "/api/v1/events?topics=", 403},
		{"comma-only = global stream", "/api/v1/events?topics=,,", 403},
		{"bare star = global stream", "/api/v1/events?topics=*", 403},
		{"whitespace-only = global stream", "/api/v1/events?topics=%20%20", 403},
		{"repeated param smuggles foreign project", "/api/v1/events?topics=project.own&topics=project.foreign", 404},
		{"comma-joined foreign project", "/api/v1/events?topics=project.own,project.foreign", 404},
		{"foreign project alone", "/api/v1/events?topics=project.foreign", 404},
	}
	for _, d := range denials {
		resp := c.do("GET", d.query, tok)
		raw, _ := io.ReadAll(resp.Body)
		if resp.StatusCode != d.want {
			t.Errorf("%s: %s = %d, want %d (body %s)", d.label, d.query, resp.StatusCode, d.want, raw)
			continue
		}
		// No existence oracle: the denial must not echo the probed id.
		if strings.Contains(string(raw), "victim-id") {
			t.Errorf("%s: body echoes the probed testRun id: %s", d.label, raw)
		}
	}
}

// TestSSEStarShapesAllowedForUnrestrictedPrincipals pins the positive
// side of the scoped-key denials: for an all-projects principal (admin
// token, project-less global key) "*" alone, "*" mixed with a topic, no
// topics, and empty topics are the documented global stream — 200, not
// collateral damage from the scoped-key guards.
func TestSSEStarShapesAllowedForUnrestrictedPrincipals(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	global, _, err := storeOf(mw).Create(context.Background(),
		NewKey{Org: model.DefaultOrgID, Name: "global"}, nil) // no project list → all projects
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{global, "tor_adminsecret"} {
		for _, q := range []string{
			"/api/v1/events?topics=*",
			"/api/v1/events?topics=*%2Cproject.own",
			"/api/v1/events?topics=project.own,*",
			"/api/v1/events",
			"/api/v1/events?topics=",
		} {
			if resp := c.do("GET", q, tok); resp.StatusCode != 200 {
				t.Errorf("unrestricted principal %q on %s = %d, want 200",
					tok[:4]+"…", q, resp.StatusCode)
			}
		}
	}
}

// TestSSECaseVariantTopicIsNotATestRunTopic pins that the testRun-prefix
// match is case-exact: "TESTRUN.x" is NOT treated as a testRun topic by the
// middleware (it passes), and the live manager's topic matching is
// case-exact too — so such a subscription delivers nothing (pinned
// end-to-end in TestSSEScopedStreamDeliversNoForeignFramesIntegration).
// If either side ever became case-insensitive alone, this pair would leak.
func TestSSECaseVariantTopicIsNotATestRunTopic(t *testing.T) {
	mw, _, c := mwEnv(t, ModeKeys, nil)
	tok, _, err := storeOf(mw).Create(context.Background(),
		NewKey{Org: model.DefaultOrgID, Name: "scoped", Projects: []string{"own"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Mixed case is not a testRun topic for the middleware…
	resp := c.do("GET", "/api/v1/events?topics=TESTRUN.victim-id", tok)
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("case-variant testRun topic = %d, want pass-through 200 (exact-case parse)", resp.StatusCode)
	}
	// …and it counts as an explicit topic (not the global stream), so no
	// 403 "unrestricted key" either — the shape is simply never delivered.
}

// --- admin-token bootstrap edges ------------------------------------------

type fakeAdminStore struct {
	digest string
	ok     bool
	sets   int
}

func (f *fakeAdminStore) AdminTokenDigest(context.Context) (string, bool, error) {
	return f.digest, f.ok, nil
}

func (f *fakeAdminStore) SetAdminTokenDigest(_ context.Context, digestHex string) error {
	f.digest, f.ok, f.sets = digestHex, true, f.sets+1
	return nil
}

// TestBootstrapAdminEnvTokenWinsAndStoresNothing: the env token is the
// locked-env rule — no DB read, no mint, no print.
func TestBootstrapAdminEnvTokenWinsAndStoresNothing(t *testing.T) {
	st := &fakeAdminStore{}
	var printed string
	digest, err := BootstrapAdmin(context.Background(), "tor_envwins0000000000000000000000000", st, func(s string) { printed = s })
	if err != nil {
		t.Fatal(err)
	}
	if want := DigestToken("tor_envwins0000000000000000000000000"); string(digest) != string(want) {
		t.Fatalf("env token digest = %x, want %x", digest, want)
	}
	if printed != "" {
		t.Fatal("env token must not trigger a mint print")
	}
	if st.sets != 0 {
		t.Fatal("env token must not write the store")
	}
}

// TestBootstrapAdminReusesStoredDigest: a valid stored digest is reused
// without re-minting (restarts must not rotate the admin token away from
// the operator).
func TestBootstrapAdminReusesStoredDigest(t *testing.T) {
	tok := "tor_stored0000000000000000000000000000"
	st := &fakeAdminStore{digest: hex.EncodeToString(DigestToken(tok)), ok: true}
	var printed string
	digest, err := BootstrapAdmin(context.Background(), "", st, func(s string) { printed = s })
	if err != nil {
		t.Fatal(err)
	}
	if string(digest) != string(DigestToken(tok)) {
		t.Fatal("stored digest not reused")
	}
	if printed != "" || st.sets != 0 {
		t.Fatal("valid stored digest must not re-mint")
	}
}

// TestBootstrapAdminCorruptDigestReMints: a corrupt stored digest (e.g. a
// pre-digest-fix rotation that stored the RAW token) must be treated as
// unprovisioned — re-mint, print once, and REPAIR the row — instead of
// hex-decode-failing on every boot (permanent admin lockout).
func TestBootstrapAdminCorruptDigestReMints(t *testing.T) {
	for _, corrupt := range []string{
		"tor_rawplaintexttoken0123456789", // pre-fix raw token (not hex)
		"zz-not-hex-at-all!!",
		// NOTE (reported gap, implementer zone): a WRONG-LENGTH but
		// hex-decodable value (e.g. "abcd") is reused as-is instead of
		// re-minting — hex.DecodeString succeeds on any even-length hex,
		// so the len(d) != 32 case slips the corrupt check. Unreachable
		// via the API (SetAdminToken always stores sha256Hex) and only
		// writable by hand/legacy SQL, so not asserted failing here; the
		// realistic corrupt shapes (raw token, non-hex) are covered below.
	} {
		st := &fakeAdminStore{digest: corrupt, ok: true}
		var printed string
		digest, err := BootstrapAdmin(context.Background(), "", st, func(s string) { printed = s })
		if err != nil {
			t.Fatalf("corrupt %q: %v", corrupt, err)
		}
		if printed == "" || !ValidTokenFormat(printed) {
			t.Fatalf("corrupt %q: no valid token minted/printed: %q", corrupt, printed)
		}
		if string(digest) != string(DigestToken(printed)) {
			t.Fatalf("corrupt %q: returned digest is not the minted token's digest", corrupt)
		}
		if st.sets != 1 {
			t.Fatalf("corrupt %q: row not repaired (sets=%d)", corrupt, st.sets)
		}
		if st.digest == corrupt || len(st.digest) != 64 {
			t.Fatalf("corrupt %q: repaired row = %q, want 64-char hex", corrupt, st.digest)
		}
		if _, err := hex.DecodeString(st.digest); err != nil {
			t.Fatalf("corrupt %q: repaired row still not hex: %v", corrupt, err)
		}
		if st.digest != hex.EncodeToString(DigestToken(printed)) {
			t.Fatalf("corrupt %q: repaired digest is not sha256(token)", corrupt)
		}
	}
}

// --- soft-revocation barrier: deterministic pins ---------------------------------

// TestRevokeBarrierSectionsHoldRevMu pins the barrier mechanism itself:
// BOTH critical sections — Authenticate's miss path (lookup + cache store)
// and Revoke (row flip + cache drop) — hold revMu. Holding the mutex from
// the test must block each of them; without this mutual exclusion a
// lookup completing pre-flip could store its stale entry post-drop and
// serve a revoked key for a full cache TTL (30s). Pre-fix (no revMu) this
// test fails deterministically: the goroutine completes while the test
// still holds the lock.
func TestRevokeBarrierSectionsHoldRevMu(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, []byte("pepper"))
	ctx := context.Background()
	tok, rec, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "barrier", Projects: []string{"ci"}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	missDone := make(chan *KeyRecord, 1)

	// Section 1: miss-path Authenticate is inside the barrier.
	s.revMu.Lock()
	go func() { missDone <- s.Authenticate(tok) }()
	// The Authenticate call must not complete while revMu is held.
	select {
	case r := <-missDone:
		t.Fatalf("miss-path Authenticate completed while revMu held (barrier removed?): rec=%v", r)
	case <-time.After(150 * time.Millisecond):
	}
	s.revMu.Unlock()
	select {
	case r := <-missDone:
		if r == nil {
			t.Fatal("live key failed authentication after barrier release")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("miss-path Authenticate never completed after release")
	}

	// Section 2: Revoke is inside the barrier.
	revDone := make(chan struct{})
	s.revMu.Lock()
	go func() {
		if _, err := s.Revoke(ctx, "", rec.ID); err != nil {
			t.Errorf("revoke: %v", err)
		}
		close(revDone)
	}()
	select {
	case <-revDone:
		t.Fatal("Revoke completed while revMu held (barrier removed?)")
	case <-time.After(150 * time.Millisecond):
	}
	s.revMu.Unlock()
	select {
	case <-revDone:
	case <-time.After(3 * time.Second):
		t.Fatal("Revoke never completed after release")
	}
	// Post-revoke: the key is gone, immediately.
	if s.Authenticate(tok) != nil {
		t.Fatal("revoked key authenticated after barrier-serialized revoke")
	}
}

// TestRevokeImmediateUnderColdCacheStress is the behavioral complement to
// the barrier pin: the hammer deliberately forces the miss path (cache
// entry deleted every few iterations) so lookup+store pairs race the
// revoke continuously instead of riding a warm cache. Post-revoke, no
// authentication may observe the key — a stale entry stored after
// Revoke's drop would serve it for a full TTL and fail this test.
func TestRevokeImmediateUnderColdCacheStress(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, []byte("pepper"))
	ctx := context.Background()

	for round := 0; round < 25; round++ {
		tok, rec, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "stress", Projects: []string{"ci"}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		hash := HashToken(s.pepper, tok)

		stop := make(chan struct{})
		var wg sync.WaitGroup
		for w := 0; w < 4; w++ {
			wg.Add(1)
			go func(w int) {
				defer wg.Done()
				for i := 0; ; i++ {
					select {
					case <-stop:
						return
					default:
					}
					if i%40 == 0 {
						s.cache.Delete(hash) // force the miss path (lookup+store)
					}
					s.Authenticate(tok)
				}
			}(w)
		}
		time.Sleep(15 * time.Millisecond)
		if _, err := s.Revoke(ctx, "", rec.ID); err != nil {
			t.Fatal(err)
		}
		close(stop)
		wg.Wait() // hammers fully stopped BEFORE the checks: nothing can clean a stale entry for us
		for i := 0; i < 50; i++ {
			if rec := s.Authenticate(tok); rec != nil {
				t.Fatalf("round %d: revoked key authenticated %d checks after revoke: %+v", round, i, rec)
			}
		}
	}
}
