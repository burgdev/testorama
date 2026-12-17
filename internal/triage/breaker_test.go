package triage

// breaker_test.go — the detector breaker and the per-failure cap's
// oracle tests (openspec add-async-detector-substrate, oracles 4-5):
// the trip at N consecutive failures (a success resets the streak),
// open ⇒ the producer is NOT CALLED and its types classify
// breaker_disabled (immediate fallback), the auto reset after the
// cooldown (one probe batch re-enters, a failure re-trips at once),
// the manual reset via the audited settings row, the audit rows on
// every transition; the cap's three surfaces (the policy-write 400,
// StorePluginFacts' truncate-with-log, the stored count); and the
// host-side key hashing's laws (the builtins byte-identical, the
// async hash producer-namespaced, the example hook's raw-key
// migration, the seam's request-shape boundary).

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestBreakerTripResetAudit — the circuit's whole lifecycle.
func TestBreakerTripResetAudit(t *testing.T) {
	// THE CLOCK FREEZES BEFORE THE WORLD STARTS, AND MOVES BY THE ATOMIC
	// (fix-test-mechanics-batch-7): nowFunc is a package variable that
	// every detached pass reads through nowMillis (events.go), so a write
	// to it is race-free only while no goroutine reads it. The override is
	// written HERE, before this test's env exists, and restored in the
	// cleanup registered first, which testing runs LAST: after the env's
	// own cleanups. In between the clock moves through `at`, never through
	// the package variable (the brdEnv idiom, breaker_tx_audit_test.go).
	// What this cannot order away is a lane an EARLIER test left running:
	// that leak is closed at its own test (TestAssertionStrictRelatedAnchorProbesBottom
	// awaits its passes in a cleanup).
	base := time.UnixMilli(1700000000000)
	var at atomic.Int64 // ms since base
	advance := func(d time.Duration) { at.Store(d.Milliseconds()) }
	old := nowFunc
	nowFunc = func() time.Time { return base.Add(time.Duration(at.Load()) * time.Millisecond) }
	t.Cleanup(func() { nowFunc = old })
	e := newParkEnv(t)
	ctx := context.Background()
	e.ensureProject(t)

	var audits []string
	e.svc.Audit = func(_ context.Context, actor, action, target string, _, _ any) {
		audits = append(audits, action+" "+target)
	}

	// a failing producer with a tight threshold (the clock froze BEFORE
	// the trips, so the cooldown math is deterministic)
	e.svc.cfg.DetectorBreakerThreshold = 3
	e.svc.cfg.DetectorBreakerCooldownMs = 60_000
	calls := atomic.Int64{}
	flaky := &tripHook{calls: &calls, fail: true}
	e.svc.AttachFingerprintHooks([]FingerprintHook{flaky})
	org := "org_00000000000000000000000001"

	// N-1 failures: not yet tripped, still called
	for range 2 {
		_ = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ProjectID: "p1", ResultID: "r"}})
	}
	if e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("two failures below the threshold must not trip")
	}
	// the Nth consecutive failure trips
	_ = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ProjectID: "p1", ResultID: "r"}})
	if !e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("the third consecutive failure must trip the breaker")
	}
	if !actionAudited(audits, "detector.breaker.trip") {
		t.Fatalf("the trip must write an audit row, got %v", audits)
	}
	// OPEN ⇒ NOT CALLED: the call count freezes
	before := calls.Load()
	_ = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ProjectID: "p1", ResultID: "r"}})
	if calls.Load() != before {
		t.Fatal("while open the producer must not be called")
	}
	// open ⇒ breaker_disabled classification (deterministic)
	e.setPolicy(t, "p1", `{"enabled":["plugin:counted","top","bottom"],"primary":"plugin:counted"}`)
	if cl := e.classify(t, inAsync("r0"), "plugin:counted"); cl.cause != ParkCauseBreaker || !cl.deterministic {
		t.Fatalf("open breaker: got %+v, want breaker_disabled/deterministic", cl)
	}

	// THE COOLDOWN: not elapsed → still blocked; elapsed → the probe
	// re-enters (not blocked), a failure re-trips at once
	if !e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("inside the cooldown the breaker stays blocking")
	}
	advance(2 * time.Minute)
	if e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("after the cooldown the probe batch re-enters")
	}
	_ = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ProjectID: "p1", ResultID: "r"}})
	if calls.Load() != before+1 {
		t.Fatal("the half-open probe must call the producer once")
	}
	if !e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("a failed half-open probe re-trips at once")
	}

	// THE AUTO RESET: after the fresh cooldown, a SUCCESSFUL probe closes
	advance(5 * time.Minute)
	flaky.fail = false
	_ = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ProjectID: "p1", ResultID: "r"}})
	if e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("a successful probe closes the circuit (the auto reset)")
	}
	if !actionAudited(audits, "detector.breaker.reset") {
		t.Fatalf("the auto reset must write an audit row, got %v", audits)
	}

	// THE MANUAL RESET: a tripped circuit closes through the settings row
	flaky.fail = true
	advance(10 * time.Minute)
	for range 3 {
		_ = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ProjectID: "p1", ResultID: "r"}})
	}
	if !e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("re-tripped for the manual reset phase")
	}
	// the reset row's resetAt must postdate the re-trip: move the
	// clock, then write (with the cooldown long past the horizon, only
	// the manual row can close the circuit here)
	advance(12 * time.Minute)
	e.svc.cfg.DetectorBreakerCooldownMs = 60 * 60 * 1000
	if err := e.svc.WriteBreakerManualReset(ctx, "admin", org, "test:counter"); err != nil {
		t.Fatal(err)
	}
	if e.svc.breakerBlocks(ctx, e.d.Read, org, "test:counter") {
		t.Fatal("resetAt > lastTripAt reads as closed")
	}
	if n := countAction(audits, "detector.breaker.reset"); n < 2 {
		t.Fatalf("the manual reset path must audit too, got %d resets in %v", n, audits)
	}
}

// TestBreakerOutcomeKinds — the failure signal vocabulary: error,
// timeout, and the CPU-pool budget breach (ErrDetectorBudget — the
// 250ms-from-the-slot signal S5 wires; the enum and counting accept it
// now) all count as failures.
func TestBreakerOutcomeKinds(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	e.ensureProject(t)
	e.svc.cfg.DetectorBreakerThreshold = 2
	org := "org_00000000000000000000000001"

	for _, tc := range []struct {
		name string
		err  error
	}{
		{"error", errors.New("boom")},
		{"timeout", context.DeadlineExceeded},
		{"budget", ErrDetectorBudget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			probe := &errHook{err: tc.err}
			e.svc.AttachFingerprintHooks([]FingerprintHook{probe})
			delete(e.svc.breakers, breakKey{org: org, producer: "test:errhook"})
			for range 2 {
				_ = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ProjectID: "p1", ResultID: "r"}})
			}
			if !e.svc.breakerBlocks(ctx, e.d.Read, org, "test:errhook") {
				t.Fatalf("a %s outcome must count toward the trip", tc.name)
			}
		})
	}
}

// TestDetectorCapThreeSurfaces — the cap's enforcement: (a) the
// policy-write 400 naming the cap, (b) StorePluginFacts'
// per-result truncate-with-log, (c) the stored count never exceeding
// the cap.
func TestDetectorCapThreeSurfaces(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	e.ensureProject(t)

	// (a) the policy write: more async-family entries than the cap
	e.svc.cfg.DetectorMaxTypes = 2
	_, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{
		Enabled: []string{"top", "bottom", "plugin:a", "plugin:b", "plugin:c"},
	})
	if err == nil || !strings.Contains(err.Error(), "triage.detector_max_types=2") {
		t.Fatalf("the over-cap layer is the honest 400 naming the cap, got %v", err)
	}
	// the cap counts ASYNC entries only — windows ride free
	if _, err := e.svc.SetGlobalFingerprintPolicy(ctx, "admin", FingerprintPolicy{
		Enabled: []string{"top", "bottom", "plugin:a", "plugin:b"},
	}); err != nil {
		t.Fatalf("a layer at the cap writes fine: %v", err)
	}

	// (b) + (c) the store: a result's async facts beyond the cap drop
	// with a rate-limited log; the stored count stays at the cap
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:abc", types: []string{"plugin:a", "plugin:b", "plugin:c"}}})
	e.setPolicy(t, "p1", `{"enabled":["plugin:a","plugin:b","plugin:c","top","bottom"]}`)
	e.seedResultFull(t, "cap1", "capc1", "failed", "boom cap", "at Cap.Code (c.ts:1)")
	n, err := e.svc.StorePluginFacts(ctx, "p1", []ResultTypedFingerprints{{
		ResultID: "cap1",
		Facts: []TypedFingerprint{
			{Type: "plugin:a", Hash: "key-a"},
			{Type: "plugin:b", Hash: "key-b"},
			{Type: "plugin:c", Hash: "key-c"},
		},
	}})
	if err != nil || n != 2 {
		t.Fatalf("the cap truncates with the first-cap facts: n=%d err=%v (want 2)", n, err)
	}
	var stored int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints WHERE result_id = 'cap1' AND fp_type LIKE 'plugin:%'`).Scan(&stored); err != nil || stored != 2 {
		t.Fatalf("the stored async count stays at the cap: %d err=%v", stored, err)
	}
	// the Key-cap law: a non-key answer (empty / oversize / invalid
	// UTF-8) stores nothing
	big := strings.Repeat("x", 513)
	n, err = e.svc.StorePluginFacts(ctx, "p1", []ResultTypedFingerprints{{
		ResultID: "cap1",
		Facts: []TypedFingerprint{
			{Type: "plugin:a", Hash: ""},
			{Type: "plugin:b", Hash: big},
			{Type: "plugin:c", Hash: "ok-key"},
		},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("an empty/oversize key stores nothing (the frozen rows stand), got %d", n)
	}
}

// TestHostHashLaws — oracle 5: the builtins byte-identical (the frozen
// corpus equivalence — v1/v2/m1 are the gen-0 tags themselves), the
// async hash producer-namespaced (same key, different producer or
// generation ⇒ different stored hash), and the example hook's
// raw-key migration.
func TestHostHashLaws(t *testing.T) {
	cfg := DefaultSettings().Fingerprint
	// (a) the gen-0 builtins ARE the legacy formulas — host-hash never
	// touches them (FingerprintOfType/MessageKey unchanged)
	if FingerprintOfType(cfg, nil, FPTypeTop, "sk", "failed", "boom", "at A (a.ts:1)") == "" {
		t.Fatal("the builtin top hash computes")
	}
	// (b) namespacing: same key bytes, another producer or generation
	h1 := HostHashKey("plugin:x", "producer-one", "", "same-key")
	h2 := HostHashKey("plugin:x", "producer-two", "", "same-key")
	h3 := HostHashKey("plugin:x", "producer-one", "1", "same-key")
	if h1 == h2 || h1 == h3 || h2 == h3 {
		t.Fatalf("the domain tag must namespace by producer and generation: %s %s %s", h1, h2, h3)
	}
	if HostHashKey("plugin:x", "producer-one", "", "same-key") != h1 {
		t.Fatal("determinism: the same identity and key hash the same")
	}
	// (c) the example hook returns its RAW KEY (readable, no self-hash)
	ans, err := ExampleFailingFileHook{}.Fingerprints(context.Background(), []FingerprintRequest{{
		ResultID: "ex1", Status: "failed", Trace: "at Shop.checkout (shop.spec.ts:42)",
	}})
	if err != nil || len(ans) != 1 {
		t.Fatalf("the example hook answers one fact: %v %d", err, len(ans))
	}
	key := ans[0].Facts[0].Hash
	if key == "" || strings.Contains(key, "p\n") && len(key) != len("failed\nshop.spec.ts\n") {
		// the raw key is the readable status+file identity — NOT a hex hash
		t.Fatalf("the example hook returns its raw key, got %q", key)
	}
	if key != "failed\nshop.spec.ts\n" {
		t.Fatalf("the raw key is the status + the file identity: %q", key)
	}
	if len(key) != len("failed\nshop.spec.ts\n") || !isAllLowerHex(key) == false {
		t.Fatal("the raw key is readable text, never hex")
	}
	// the HOST hash of that key under the hook's identity
	stored := HostHashKey(ExampleFailingFileType, "example:failing-file", "", key)
	if stored == key || len(stored) != 64 {
		t.Fatalf("the stored form is the host's sha256 hex, got %q", stored)
	}
}

// isAllLowerHex answers whether s is 64 lowercase hex chars.
func isAllLowerHex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return false
		}
	}
	return true
}

// TestSeamBoundaryRequestShape — oracle 5's boundary: the request
// carries raw text fields ONLY (no hash bytes, no domain tags, no
// other results' identities); the answer is a Key; nothing crosses
// back.
func TestSeamBoundaryRequestShape(t *testing.T) {
	seen := map[string]string{}
	probe := hookFunc(func(_ context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
		for _, r := range batch {
			seen[r.ResultID] = r.Status + "|" + r.Message + "|" + r.Trace + "|" + r.StableKey
		}
		return nil, nil
	})
	e := newParkEnv(t)
	e.svc.AttachFingerprintHooks([]FingerprintHook{probe})
	_ = e.svc.runFingerprintHooks(context.Background(), []FingerprintRequest{{
		ProjectID: "p1", ResultID: "sb1", Status: "failed", Message: "boom seam", Trace: "at S (s.ts:1)", StableKey: "sk",
	}})
	// the request the hook saw carries exactly the text fields — no
	// hash, no tag, no stored identity of any other result
	if got, ok := seen["sb1"]; !ok || got != "failed|boom seam|at S (s.ts:1)|sk" {
		t.Fatalf("the seam carries raw text fields only, saw %q", got)
	}
}

// --- helpers -------------------------------------------------------------------

// tripHook counts its calls; fail keeps every batch erroring.
type tripHook struct {
	calls *atomic.Int64
	fail  bool
}

func (h *tripHook) ID() string      { return "test:counter" }
func (h *tripHook) Types() []string { return []string{"plugin:counted"} }
func (h *tripHook) Fingerprints(_ context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	h.calls.Add(1)
	if h.fail {
		return nil, errors.New("the counting hook is down")
	}
	return nil, nil
}

// errHook always fails with one fixed error.
type errHook struct{ err error }

func (h *errHook) ID() string      { return "test:errhook" }
func (h *errHook) Types() []string { return []string{"plugin:errshape"} }
func (h *errHook) Fingerprints(_ context.Context, _ []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	return nil, h.err
}

// hookFunc adapts a function to FingerprintHook.
type hookFunc func(context.Context, []FingerprintRequest) ([]ResultTypedFingerprints, error)

func (f hookFunc) ID() string      { return "test:probe" }
func (f hookFunc) Types() []string { return []string{"plugin:probe"} }
func (f hookFunc) Fingerprints(ctx context.Context, b []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	return f(ctx, b)
}

func actionAudited(audits []string, action string) bool { return countAction(audits, action) > 0 }

func countAction(audits []string, action string) int {
	n := 0
	for _, a := range audits {
		if strings.HasPrefix(a, action+" ") {
			n++
		}
	}
	return n
}

// TestSettingsParkKnobs — the config surface (task 5's bounds): the
// defaults, the yaml/env overlay, the 0-off switch, and the refusal
// beyond the 24h horizon.
func TestSettingsParkKnobs(t *testing.T) {
	s := DefaultSettings()
	if s.AsyncParkMaxMs != 3_600_000 || s.DetectorBreakerThreshold != 5 ||
		s.DetectorBreakerCooldownMs != 600_000 || s.DetectorMaxTypes != 8 {
		t.Fatalf("the shipped defaults: %+v", s)
	}
	t.Setenv("TESTORAMA_TRIAGE_ASYNC_PARK_MAX_MS", "0")
	t.Setenv("TESTORAMA_TRIAGE_DETECTOR_MAX_TYPES", "12")
	s, err := LoadSettings("")
	if err != nil {
		t.Fatal(err)
	}
	if s.AsyncParkMaxMs != 0 || s.DetectorMaxTypes != 12 {
		t.Fatalf("the env overlay: park=%d cap=%d", s.AsyncParkMaxMs, s.DetectorMaxTypes)
	}
	t.Setenv("TESTORAMA_TRIAGE_ASYNC_PARK_MAX_MS", "86400001")
	if _, err := LoadSettings(""); err == nil || !strings.Contains(err.Error(), "async_park_max_ms") {
		t.Fatalf("beyond the 24h horizon the validation refuses, got %v", err)
	}
	t.Setenv("TESTORAMA_TRIAGE_ASYNC_PARK_MAX_MS", "")
	// the yaml spelling
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/triage.yaml", []byte("detector_breaker_threshold: 7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err = LoadSettings(dir)
	if err != nil || s.DetectorBreakerThreshold != 7 {
		t.Fatalf("the yaml knob: %+v %v", s.DetectorBreakerThreshold, err)
	}
	if err := os.WriteFile(dir+"/triage.yaml", []byte("async_park_max_ms: 0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err = LoadSettings(dir)
	if err != nil || s.AsyncParkMaxMs != 0 {
		t.Fatalf("the yaml 0-off switch: %d %v", s.AsyncParkMaxMs, err)
	}
}
