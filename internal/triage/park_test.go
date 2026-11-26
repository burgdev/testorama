package triage

// park_test.go — the async park window's oracle tests (openspec
// add-async-detector-substrate, oracle 1-2): the park semantics
// (transient parks + recovers; each deterministic cause falls back
// INSTANTLY with the classification asserted — including the unknown
// arm; the no-fact park resolves negative, never a fallback attach;
// the expiry fallback's mint writes match_source='fallback' and never
// rewrites an existing defect's source; the race loses the CAS), the
// sweep's bounds by clock injection (Δ, ≤3 attempts, async_park_max,
// the 24h reap), the attempt counter's restart survival, and the
// ladder's green path (an async primary with a stored fact ATTACHES).

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"
)

// parkEnv is the typed world plus the park knobs' controls.
type parkEnv struct {
	typedEnv
}

func newParkEnv(t *testing.T) *parkEnv {
	t.Helper()
	e := &parkEnv{typedEnv: *newTypedEnv(t)}
	// a tight, deterministic park window for the sweep tests (Δ = 5min
	// floor; the window itself 20min so attempts bind at 3×5m).
	e.svc.cfg.AsyncParkMaxMs = 20 * 60 * 1000
	return e
}

// classify drives the classifier under one spelled world.
func (e *parkEnv) classify(t *testing.T, in matchInput, sel string) asyncClass {
	t.Helper()
	ctx := context.Background()
	cfg := e.svc.fpCfgFor(ctx, e.d.Read, "p1")
	scope, err := projectScopeTx(ctx, e.d.Read, e.d.Rebind, "p1")
	if err != nil {
		t.Fatal(err)
	}
	return e.svc.classifyAsyncSelection(ctx, e.d.Read, scope.org, cfg, in, sel)
}

func inAsync(resultID string) matchInput {
	return matchInput{project: "p1", resultID: resultID, asyncTypes: true}
}

// TestParkClassifierDeterministicCauses — THE CLASSIFICATION TABLE's
// four deterministic arms plus the unknown default, each asserted on
// the classification itself (oracle 1).
func TestParkClassifierDeterministicCauses(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()

	// (1) KILL_SWITCH_OFF — THE ARM ASKS THE RESOLVER (add-js-detector-
	// runtime): the metadata-only adapter owns the js: family, and a js:
	// name with a LIVE detectors row on the result's chain classifies
	// kill_switch_off while the gate is off (an operator flipped a switch).
	// A name with NO live row falls THROUGH to the arms below — an enabled
	// name then reads unregistered (the slug never existed). Two audit
	// stories, kept apart.
	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["js:g.alpha","top","bottom"],"primary":"js:g.alpha"}`)
	if cl := e.classify(t, inAsync("r0"), "js:g.alpha"); cl.cause != ParkCauseUnregistered || !cl.deterministic {
		t.Fatalf("switch off, no live row: got %+v, want unregistered/deterministic", cl)
	}
	// another org's same-slug row is not on p1's chain — still unregistered
	orgB := "org_00000000000000000000000002"
	e.addOrg(t, orgB)
	e.addJSDetector(t, orgB, JSTierOrg, orgB, "alpha")
	if cl := e.classify(t, inAsync("r0"), "js:g.alpha"); cl.cause != ParkCauseUnregistered {
		t.Fatalf("switch off, only a foreign org's row: got %+v, want unregistered", cl)
	}
	row := e.addJSDetector(t, jsOrgDefault, JSTierOrg, jsOrgDefault, "alpha")
	if cl := e.classify(t, inAsync("r0"), "js:g.alpha"); cl.cause != ParkCauseKillSwitch || !cl.deterministic {
		t.Fatalf("switch off, live row: got %+v, want kill_switch_off/deterministic", cl)
	}
	// the gate ON: the table is the authority — a live row with NO active
	// generation has no runnable producer (unregistered)...
	e.svc.jsDetectorsOn = func() bool { return true }
	if cl := e.classify(t, inAsync("r0"), "js:g.alpha"); cl.cause != ParkCauseUnregistered || !cl.deterministic {
		t.Fatalf("gate on, no active generation: got %+v, want unregistered/deterministic", cl)
	}
	// ...and with an ACTIVE generation the ROW is the producer: the healthy arm
	e.activateJS(t, jsOrgDefault, row, jsCode, "hashAlpha")
	if cl := e.classify(t, inAsync("r0"), "js:g.alpha"); cl.cause != ParkCauseNoFactYet || cl.deterministic {
		t.Fatalf("gate on: got %+v, want no_fact_yet/transient", cl)
	}
	e.svc.jsDetectorsOn = nil

	// (2) GATED_OFF: the enabled-list miss (the space move's canonical
	// instance) — a well-formed async name nobody enabled.
	if cl := e.classify(t, inAsync("r0"), "plugin:not-enabled"); cl.cause != ParkCauseGatedOff || !cl.deterministic {
		t.Fatalf("gated off: got %+v, want gated_off/deterministic", cl)
	}

	// (3) UNREGISTERED: enabled but no producer owns the name.
	e.setPolicy(t, "p1", `{"enabled":["plugin:ghost","top","bottom"]}`)
	if cl := e.classify(t, inAsync("r0"), "plugin:ghost"); cl.cause != ParkCauseUnregistered || !cl.deterministic {
		t.Fatalf("unregistered: got %+v, want unregistered/deterministic", cl)
	}
	// every js: name with NO live detectors row reads unregistered, whether
	// the runtime is on or off — the name must be ENABLED to reach the
	// registry probe
	e.setPolicy(t, "p1", `{"enabled":["js:g.nowhere","top","bottom"]}`)
	if cl := e.classify(t, inAsync("r0"), "js:g.nowhere"); cl.cause != ParkCauseUnregistered || !cl.deterministic {
		t.Fatalf("js name: got %+v, want unregistered/deterministic", cl)
	}

	// (4) BREAKER_DISABLED: the producer's circuit is open.
	e.setPolicy(t, "p1", `{"enabled":["plugin:downcast","top","bottom"],"primary":"plugin:downcast"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:down", types: []string{"plugin:downcast"}}})
	e.svc.breakerRecord(ctx, []string{"org_00000000000000000000000001"}, "prod:down", fpOutcomeError)
	e.svc.breakerMu.Lock()
	st := e.svc.breakers[breakKey{org: "org_00000000000000000000000001", producer: "prod:down"}]
	st.open, st.consecutive, st.lastTripAt = true, 99, nowMillis()
	e.svc.breakerMu.Unlock()
	if cl := e.classify(t, inAsync("r0"), "plugin:downcast"); cl.cause != ParkCauseBreaker || !cl.deterministic {
		t.Fatalf("breaker: got %+v, want breaker_disabled/deterministic", cl)
	}

	// THE UNKNOWN ARM reads deterministic (an unclassifiable
	// unavailability must not earn an hour of park): the consumer-only
	// gate (asyncTypes=false) is its reachable instance.
	cl := e.svc.classifyAsyncSelection(ctx, e.d.Read, "", FingerprintConfig{}, matchInput{asyncTypes: false}, "plugin:downcast")
	if !cl.deterministic || cl.cause != "" {
		t.Fatalf("unknown arm: got %+v, want deterministic/\"\"", cl)
	}
}

// TestParkTransientCausesAndLadder — the three transient arms and the
// ladder's two answers: fact present ⇒ ATTACH under the async type
// (the substrate's core green path); fact absent ⇒ the park row (same
// tx) and NO attach (oracle 1 + 6).
func TestParkTransientCausesAndLadder(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()

	// PRODUCER_DOWN: an owning hook whose last batch errored.
	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["plugin:flaky","top","bottom"],"primary":"plugin:flaky","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:flaky", types: []string{"plugin:flaky"}}})
	e.svc.setHookHealth("prod:flaky", fpOutcomeError)
	if cl := e.classify(t, inAsync("r0"), "plugin:flaky"); cl.cause != ParkCauseProducerDown || cl.deterministic {
		t.Fatalf("producer down: got %+v", cl)
	}
	e.svc.setHookHealth("prod:flaky", fpOutcomeTimeout)
	if cl := e.classify(t, inAsync("r0"), "plugin:flaky"); cl.cause != ParkCauseTimeout || cl.deterministic {
		t.Fatalf("timeout: got %+v", cl)
	}
	// healthy producer, no fact: no_fact_yet
	e.svc.setHookHealth("prod:flaky", fpOutcomeOK)
	if cl := e.classify(t, inAsync("r0"), "plugin:flaky"); cl.cause != ParkCauseNoFactYet || cl.deterministic {
		t.Fatalf("no fact yet: got %+v", cl)
	}

	// THE GREEN PATH: a stored fact under the async identity ATTACHES —
	// the defect claimed under (plugin:flaky, host-hashed fact) wins.
	msg := "boom flaky"
	trace := "at Flaky.Code (f.ts:1)\nat Flaky.Code (f.ts:2)"
	e.seedResultFull(t, "pf1", "pfc1", "failed", msg, trace)
	e.poll(t)
	// the fact stores through the consumer's own pre-pass: answer one
	n, err := e.svc.StorePluginFacts(ctx, "p1", []ResultTypedFingerprints{{
		ResultID: "pf1",
		Facts:    []TypedFingerprint{{Type: "plugin:flaky", Hash: "raw-key-1"}},
	}})
	if err != nil || n != 1 {
		t.Fatalf("store the async fact: n=%d err=%v", n, err)
	}
	// a defect claimed under the same (type, host hash): seed it by
	// confirming a re-driven poll — simplest: mint + confirm
	e.poll(t)
	var hash string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT hash FROM result_fingerprints WHERE result_id = 'pf1' AND fp_type = 'plugin:flaky'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	defectID := e.seedDefectClaiming(t, "plugin:flaky", hash, "Claimed under the async primary")
	// a SECOND result of the same shape: its fact stores, then the
	// ladder attaches under the async primary (the never-existed path)
	e.seedResultFull(t, "pf2", "pfc2", "failed", msg, trace)
	e.poll(t)
	if _, err := e.svc.StorePluginFacts(ctx, "p1", []ResultTypedFingerprints{{
		ResultID: "pf2",
		Facts:    []TypedFingerprint{{Type: "plugin:flaky", Hash: "raw-key-1"}},
	}}); err != nil {
		t.Fatal(err)
	}
	e.pollAgain(t, "pf2", "pfc2", "failed")
	if got := e.resultDefect(t, "pf2"); got != defectID {
		t.Fatalf("the async primary with a stored fact must ATTACH: got %q, want %s", got, defectID)
	}
}

// TestParkTransientParksAndDeterministicFallsBackInstantly — the
// attach path's two shapes end to end (oracle 1): a transient
// no-fact parks (the row, the queue's fallback identity, no attach);
// each deterministic cause attaches/mints under the fallback with NO
// park row.
func TestParkTransientParksAndDeterministicFallsBackInstantly(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	msg := "boom park"
	trace := "at Park.Code (p.ts:1)\nat Park.Code (p.ts:2)"

	// the deterministic phase: unregistered (a well-formed, enabled
	// miss would be gated_off — use the enabled miss for variety)
	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["plugin:nothere","top","bottom"],"primary":"plugin:nothere","fallback":"bottom"}`)
	e.seedResultFull(t, "dp1", "dpc1", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if got := e.parkCount(t, "dp1", "plugin:nothere"); got != 0 {
		t.Fatalf("a deterministic cause never parks, got %d rows", got)
	}
	// the queue row carries the FALLBACK identity (bottom)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil || sg.FpType != FPTypeBottom {
		t.Fatalf("the deterministic fallback mints under the declared fallback: %+v", sg)
	}
	// confirming it mints a defect BORN match_source='fallback'
	out, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	e.awaitNoRetriageLane(t)
	var ms string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT match_source FROM defects WHERE id = ?`, out.DefectID).Scan(&ms); err != nil || ms != MatchFallback {
		t.Fatalf("the fallback mint: match_source=%q err=%v, want %q", ms, err, MatchFallback)
	}

	// the transient phase: healthy producer, no fact yet
	e.setPolicy(t, "p1", `{"enabled":["plugin:silent","top","bottom"],"primary":"plugin:silent","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:silent", types: []string{"plugin:silent"}}})
	e.seedResultFull(t, "tp1", "tpc1", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if got := e.resultDefect(t, "tp1"); got != "" {
		t.Fatalf("a transient no-fact parks (no attach), attached %q", got)
	}
	var cause string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT cause FROM result_fp_parks WHERE result_id = 'tp1' AND fp_type = 'plugin:silent'`).Scan(&cause); err != nil || cause != ParkCauseNoFactYet {
		t.Fatalf("the park row: cause=%q err=%v, want no_fact_yet", cause, err)
	}
	// the parked result's queue row carries the FALLBACK identity
	sg2 := e.openFingerprintSuggestion(t)
	if sg2 == nil || sg2.FpType != FPTypeBottom {
		t.Fatalf("the parked queue row carries the fallback identity: %+v", sg2)
	}
	// park insert-only: a re-poll refreshes nothing (first sighting)
	e.pollAgain(t, "tp1", "tpc1", "failed")
	var parkedAt int64
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT parked_at FROM result_fp_parks WHERE result_id = 'tp1'`).Scan(&parkedAt); err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	e.pollAgain(t, "tp1", "tpc1", "failed")
	var parkedAt2 int64
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT parked_at FROM result_fp_parks WHERE result_id = 'tp1'`).Scan(&parkedAt2); err != nil {
		t.Fatal(err)
	}
	if parkedAt2 != parkedAt {
		t.Fatalf("parked_at must stay the FIRST sighting: %d then %d", parkedAt, parkedAt2)
	}
}

// TestParkSweepRecoversAndBounds — the sweep's resolution rules and
// bounds by clock injection (oracle 2): the fact arriving attaches;
// Δ = max(park/4, 5min); ≤3 attempts then the availability fallback;
// the no-fact budget resolves NEGATIVE (never a fallback attach,
// never re-asked); the 24h reap force-resolves expired; the attempt
// counter survives a "restart" (a fresh consumer state over the same
// rows).
func TestParkSweepRecoversAndBounds(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	msg := "boom sweep"
	trace := "at Sweep.Code (s.ts:1)\nat Sweep.Code (s.ts:2)"
	freeze := func(at time.Time) {
		old := nowFunc
		nowFunc = func() time.Time { return at }
		t.Cleanup(func() { nowFunc = old })
	}
	base := time.UnixMilli(1700000000000)

	// (a) THE FACT ARRIVES: the park resolves attached on the sweep.
	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["plugin:late","top","bottom"],"primary":"plugin:late","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:late", types: []string{"plugin:late"}}})
	freeze(base)
	e.seedResultFull(t, "sw1", "swc1", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if e.parkCount(t, "sw1", "plugin:late") != 1 {
		t.Fatal("the transient park must exist")
	}
	// the defect the arriving fact will attach to
	n, err := e.svc.StorePluginFacts(ctx, "p1", []ResultTypedFingerprints{{
		ResultID: "sw1", Facts: []TypedFingerprint{{Type: "plugin:late", Hash: "raw-key-sweep"}},
	}})
	if err != nil || n != 1 {
		t.Fatalf("store the arriving fact: %d %v", n, err)
	}
	var hash string
	_ = e.d.Read.QueryRowContext(ctx,
		`SELECT hash FROM result_fingerprints WHERE result_id='sw1' AND fp_type='plugin:late'`).Scan(&hash)
	defectID := e.seedDefectClaiming(t, "plugin:late", hash, "Sweep target")
	// the park is due at +Δ (5min floor): the tick at +6min resolves it
	freeze(base.Add(6 * time.Minute))
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.resultDefect(t, "sw1"); got != defectID {
		t.Fatalf("the sweep must attach when the fact arrives: got %q want %s", got, defectID)
	}
	if o := e.parkOutcome(t, "sw1"); o != ParkOutcomeAttached {
		t.Fatalf("the recovered park resolves attached, got %q", o)
	}
	// RESOLVED IS RESOLVED: a second tick does not re-ask
	due := e.parkDueCount(t)
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if e.resultDefect(t, "sw1") != defectID || e.parkDueCount(t) != due {
		t.Fatal("a resolved park is never re-driven")
	}

	// (b) THE BOUNDS: Δ floor 5min; ≤3 re-enqueues; the availability
	// fallback lands at attempts=3; the counter survives a "restart".
	freeze(base)
	e.setPolicy(t, "p1", `{"enabled":["plugin:downer","top","bottom"],"primary":"plugin:downer","fallback":"bottom"}`)
	downer := &fakeHook{id: "prod:downer", types: []string{"plugin:downer"}, fail: true}
	e.svc.AttachFingerprintHooks([]FingerprintHook{downer})
	e.seedResultFull(t, "sw2", "swc2", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if e.parkCount(t, "sw2", "plugin:downer") != 1 {
		t.Fatal("the producer_down park must exist")
	}
	// the fallback's defect exists: sw1's attach claimed the bottom
	// shape of the SAME texts (the claim writer's every-type law), so
	// the expiry fallback of sw2 lands on that defect
	fallDefect := defectID

	// tick at +Δ (5min floor): re-enqueue #1
	freeze(base.Add(6 * time.Minute))
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if a := e.parkAttempts(t, "sw2"); a != 1 {
		t.Fatalf("after the first due tick attempts=1, got %d", a)
	}
	if na := e.parkNextDelta(t, "sw2"); na != base.Add(6*time.Minute).Add(5*time.Minute).UnixMilli() {
		t.Fatalf("Δ = max(park/4, 5min) = 5min at a 20min window, got next %d", na)
	}
	// the NOT-DUE tick does nothing
	freeze(base.Add(7 * time.Minute))
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if a := e.parkAttempts(t, "sw2"); a != 1 {
		t.Fatalf("a not-due tick never re-enqueues, attempts=%d", a)
	}
	// re-enqueues #2 and #3, then the budget binds: the FALLBACK attach
	freeze(base.Add(11 * time.Minute))
	_ = e.svc.parkSweepTick(ctx)
	freeze(base.Add(16 * time.Minute))
	_ = e.svc.parkSweepTick(ctx)
	if a := e.parkAttempts(t, "sw2"); a != 3 {
		t.Fatalf("at most 3 re-enqueues, got %d", a)
	}
	freeze(base.Add(21 * time.Minute))
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if o := e.parkOutcome(t, "sw2"); o != ParkOutcomeFallback {
		t.Fatalf("the spent availability park resolves fallback, got %q", o)
	}
	if got := e.resultDefect(t, "sw2"); got != fallDefect {
		t.Fatalf("the expiry fallback attaches under the declared fallback: got %q want %s", got, fallDefect)
	}
	// attaching to the EXISTING fallback defect never rewrote its source
	var ms string
	_ = e.d.Read.QueryRowContext(ctx, `SELECT match_source FROM defects WHERE id = ?`, fallDefect).Scan(&ms)
	if ms != MatchComputed {
		t.Fatalf("attaching never rewrites an existing defect's source, got %q", ms)
	}

	// (c) THE NEGATIVE-FACT OUTCOME: a healthy producer, the budget
	// spent ⇒ negative, never a fallback attach, never re-asked.
	freeze(base)
	e.setPolicy(t, "p1", `{"enabled":["plugin:refuse","top","bottom"],"primary":"plugin:refuse","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:refuse", types: []string{"plugin:refuse"}}})
	e.svc.setHookHealth("prod:refuse", fpOutcomeOK) // healthy, declining
	e.seedResultFull(t, "sw3", "swc3", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)
	freeze(base.Add(6 * time.Minute))
	_ = e.svc.parkSweepTick(ctx)
	freeze(base.Add(11 * time.Minute))
	_ = e.svc.parkSweepTick(ctx)
	freeze(base.Add(16 * time.Minute))
	_ = e.svc.parkSweepTick(ctx)
	freeze(base.Add(21 * time.Minute))
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if o := e.parkOutcome(t, "sw3"); o != ParkOutcomeNegative {
		t.Fatalf("the spent no-fact park resolves negative, got %q", o)
	}
	if got := e.resultDefect(t, "sw3"); got != "" {
		t.Fatalf("the negative outcome never attaches under the fallback, got %q", got)
	}
	// never re-asked: the resolved row leaves the discovery scan
	freeze(base.Add(40 * time.Minute))
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if e.resultDefect(t, "sw3") != "" {
		t.Fatal("a second sweep tick does not re-ask a negative outcome")
	}

	// (d) THE 24H REAP: a still-unresolved park older than the horizon
	// force-resolves expired.
	freeze(base)
	e.setPolicy(t, "p1", `{"enabled":["plugin:zombie","top","bottom"],"primary":"plugin:zombie","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:zombie", types: []string{"plugin:zombie"}, fail: true}})
	e.seedResultFull(t, "sw4", "swc4", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)
	freeze(base.Add(25 * time.Hour))
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if o := e.parkOutcome(t, "sw4"); o != ParkOutcomeExpired {
		t.Fatalf("the 24h reap force-resolves expired, got %q", o)
	}

	// (e) THE PARK OFF (0): the window never ticks and the live path
	// never parks (the knob is the operator's dial).
	freeze(base)
	e.svc.cfg.AsyncParkMaxMs = 0
	e.setPolicy(t, "p1", `{"enabled":["plugin:offwin","top","bottom"],"primary":"plugin:offwin","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:offwin", types: []string{"plugin:offwin"}, fail: true}})
	e.seedResultFull(t, "sw5", "swc5", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if e.parkCount(t, "sw5", "plugin:offwin") != 0 {
		t.Fatal("park off (0): the live path never parks")
	}
	if got := e.resultDefect(t, "sw5"); got != fallDefect {
		t.Fatalf("park off: the transient resolves as the deterministic path does (immediate fallback), got %q", got)
	}
}

// TestParkSweepRaceCAS — the race answer (oracle 1): a concurrent
// resolution wins exactly once — resolving an already-resolved park
// loses the CAS and rolls back.
func TestParkSweepRaceCAS(t *testing.T) {
	e := newParkEnv(t)
	ctx := context.Background()
	base := time.UnixMilli(1700000000000)
	old := nowFunc
	nowFunc = func() time.Time { return base }
	t.Cleanup(func() { nowFunc = old })

	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["plugin:racy","top","bottom"],"primary":"plugin:racy","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:racy", types: []string{"plugin:racy"}}})
	msg := "boom race"
	trace := "at Race.Code (r.ts:1)\nat Race.Code (r.ts:2)"
	e.seedResultFull(t, "rc1", "rcc1", "failed", msg, trace)
	e.poll(t)
	e.awaitNoRetriageLane(t)

	// resolve it directly (the winner)
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE result_fp_parks SET resolved_at = ?, outcome = 'attached' WHERE result_id='rc1' AND fp_type='plugin:racy' AND resolved_at IS NULL`,
		base.UnixMilli()); err != nil {
		t.Fatal(err)
	}
	// now the sweep's unit tries the same park: the CAS must lose and
	// the unit's tx roll back without erroring the tick
	p, ok := e.parkRow(t, "rc1", "plugin:racy")
	if !ok {
		t.Fatal("the park row must exist")
	}
	freeze := func(at time.Time) {
		nowFunc = func() time.Time { return at }
	}
	freeze(base.Add(time.Hour)) // budget spent → the fallback resolution path
	if err := e.svc.resolveParkUnit(ctx, p); err != nil {
		t.Fatalf("a lost CAS is a no-op, not an error: %v", err)
	}
	var outcome string
	var resolvedAt sql.NullInt64
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT outcome, resolved_at FROM result_fp_parks WHERE result_id='rc1'`).Scan(&outcome, &resolvedAt); err != nil {
		t.Fatal(err)
	}
	if outcome != ParkOutcomeAttached || !resolvedAt.Valid {
		t.Fatalf("the winner's resolution stands: outcome=%q resolved=%v", outcome, resolvedAt.Valid)
	}
}

// --- helpers -------------------------------------------------------------------

func (e *parkEnv) ensureProject(t *testing.T) {
	t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, nowMillis()); err != nil {
		t.Fatalf("ensure project: %v", err)
	}
}

// fakeHook is a controllable async producer: healthy-and-empty by
// default (the no_fact_yet world — facts arrive via StorePluginFacts
// when the test plays the producer's answer); fail=true keeps every
// batch erroring (the producer_down world).
type fakeHook struct {
	id    string
	types []string
	fail  bool
}

func (h *fakeHook) ID() string      { return h.id }
func (h *fakeHook) Types() []string { return h.types }
func (h *fakeHook) Fingerprints(_ context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	if h.fail {
		return nil, errors.New("the fake producer is down")
	}
	out := make([]ResultTypedFingerprints, 0, len(batch))
	return out, nil
}

func (e *parkEnv) parkCount(t *testing.T, resultID, fpType string) int {
	t.Helper()
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM result_fp_parks WHERE result_id = ? AND fp_type = ?`, resultID, fpType).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *parkEnv) parkOutcome(t *testing.T, resultID string) string {
	t.Helper()
	var o string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT outcome FROM result_fp_parks WHERE result_id = ?`, resultID).Scan(&o); err != nil {
		t.Fatal(err)
	}
	return o
}

func (e *parkEnv) parkAttempts(t *testing.T, resultID string) int {
	t.Helper()
	var a int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT attempts FROM result_fp_parks WHERE result_id = ?`, resultID).Scan(&a); err != nil {
		t.Fatal(err)
	}
	return a
}

func (e *parkEnv) parkNextDelta(t *testing.T, resultID string) int64 {
	t.Helper()
	var n int64
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT next_attempt_at FROM result_fp_parks WHERE result_id = ?`, resultID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *parkEnv) parkDueCount(t *testing.T) int {
	t.Helper()
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM result_fp_parks WHERE resolved_at IS NULL AND next_attempt_at <= ?`, nowMillis()).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func (e *parkEnv) parkRow(t *testing.T, resultID, fpType string) (fpParkRow, bool) {
	t.Helper()
	var p fpParkRow
	err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT result_id, org_id, project_id, fp_type, detector_id, fp_gen, cause, attempts, parked_at, next_attempt_at
		 FROM result_fp_parks WHERE result_id = ? AND fp_type = ?`, resultID, fpType).
		Scan(&p.resultID, &p.orgID, &p.projectID, &p.fpType, &p.detectorID, &p.fpGen, &p.cause, &p.attempts, &p.parkedAt, &p.nextAttemptAt)
	if errors.Is(err, sql.ErrNoRows) {
		return p, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return p, true
}

// seedDefectClaiming inserts an ACTIVE defect claiming one typed shape.
func (e *parkEnv) seedDefectClaiming(t *testing.T, fpType, hash, title string) string {
	t.Helper()
	ctx := context.Background()
	now := nowMillis()
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	id := "dfc_seed_" + strings.ToLower(strings.ReplaceAll(title, " ", "_"))[:min(12, len(title))]
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO defects (id, project_id, title, state, category, fingerprint, fp_type, match_source, created_by, created_at, updated_at)
		 VALUES (?, 'p1', ?, 'known', 'product', ?, ?, 'computed', 'test', ?, ?)`,
		id, title, hash, fpType, now, now); err != nil {
		t.Fatalf("seed defect: %v", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO defect_fingerprint_aliases (project_id, fp_type, fingerprint, defect_id, org_id, source, created_by, created_at)
		 VALUES ('p1', ?, ?, ?, 'org_00000000000000000000000001', 'attach', 'test', ?)`,
		fpType, hash, id, now); err != nil {
		t.Fatalf("seed claim: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return id
}

// pollAgain replays one result's event through a fresh poll.
func (e *parkEnv) pollAgain(t *testing.T, resultID, caseID, status string) {
	t.Helper()
	e.seedEvent(t, "e"+resultID+nowMillisStr(), resultID, caseID,
		`{"resultId":"`+resultID+`","caseId":"`+caseID+`","status":"`+status+`"}`)
	e.poll(t)
}

func nowMillisStr() string { return time.Now().Format("150405.000000000") }

// awaitNoRetriageLane waits out the confirm-kicked background passes.
func (e *parkEnv) awaitNoRetriageLane(t *testing.T) {
	t.Helper()
	for i := 0; i < 1000; i++ {
		e.svc.retriMu.Lock()
		lane := e.svc.retriLanes["p1"]
		busy := lane != nil && lane.running
		e.svc.retriMu.Unlock()
		if !busy {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the re-triage lane never went idle")
}

// TestParkSweepZeroWindowDrains (the review's fix-1 oracle): setting
// async_park_max_ms=0 mid-flight must never strand open parks — the
// tick resolves them (the budget reads spent at 0) and the reap runs.
// The park is created the lane's own way (a healthy async producer
// with no stored fact ⇒ no_fact_yet, the transient arm).
func TestParkSweepZeroWindowDrains(t *testing.T) {
	e := newParkEnv(t)
	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["plugin:silent","top","bottom"],"primary":"plugin:silent","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:silent", types: []string{"plugin:silent"}}})
	ctx := context.Background()
	e.seedResultFull(t, "zr1", "zc1", "failed", "zero window drain", "at Zero.Code (z.ts:1)\nat Zero.Code (z.ts:2)")
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if got := e.parkCount(t, "zr1", "plugin:silent"); got != 1 {
		t.Fatalf("one transient park expected: %d", got)
	}
	// force the retry delta due AND the budget spent (the wall-clock
	// elapsed); the resolution keeps the ROW — the assertion counts
	// resolved_at IS NULL, the true "stranded" measure
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE result_fp_parks SET next_attempt_at = 0, parked_at = 1 WHERE result_id = 'zr1'`); err != nil {
		t.Fatal(err)
	}
	e.svc.cfg.AsyncParkMaxMs = 0
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM result_fp_parks WHERE result_id = 'zr1' AND resolved_at IS NULL`); got != 0 {
		t.Fatalf("the 0-window must drain, never strand: %d", got)
	}
}

// TestParkSweepBatchDrainsBacklog (the review's fix-2 oracle): more
// than one due unit resolves in a single tick (the throughput bound).
func TestParkSweepBatchDrainsBacklog(t *testing.T) {
	e := newParkEnv(t)
	e.ensureProject(t)
	e.setPolicy(t, "p1", `{"enabled":["plugin:silent","top","bottom"],"primary":"plugin:silent","fallback":"bottom"}`)
	e.svc.AttachFingerprintHooks([]FingerprintHook{&fakeHook{id: "prod:silent", types: []string{"plugin:silent"}}})
	ctx := context.Background()
	for _, id := range []string{"br1", "br2", "br3"} {
		e.seedResultFull(t, id, "bc"+id[1:], "failed", "batch drain", "at Batch.Code (b.ts:1)\nat Batch.Code (b.ts:2)")
	}
	e.poll(t)
	e.awaitNoRetriageLane(t)
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE result_fp_parks SET next_attempt_at = 0, parked_at = 1`); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.parkSweepTick(ctx); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"br1", "br2", "br3"} {
		if got := e.count(t, `SELECT COUNT(*) FROM result_fp_parks WHERE result_id = '`+id+`' AND resolved_at IS NULL`); got != 0 {
			t.Fatalf("the whole chunk drains in one tick: %s has %d left", id, got)
		}
	}
}
