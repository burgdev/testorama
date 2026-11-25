package triage

// fingerprint_hook_test.go — the plugin fingerprint hook's law tests
// (openspec add-fingerprint-types, task 3): the worked example's
// formula, the settings-gated storage, plugin-typed matching through
// the claims, THE HUNG-PLUGIN adversarial (timeout → builtin-only
// storage + builtin matching, bounded, logged), the gate-off posture,
// and the ingest stamp's never-call-hooks law.

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// --- the worked example's formula ----------------------------------------------

func TestExampleFailingFileHookFormula(t *testing.T) {
	h := ExampleFailingFileHook{}
	if got := h.ID(); got != "example:failing-file" {
		t.Fatalf("id = %s", got)
	}
	if types := h.Types(); len(types) != 1 || types[0] != ExampleFailingFileType {
		t.Fatalf("types = %v", types)
	}
	ans, err := h.Fingerprints(context.Background(), []FingerprintRequest{{
		ResultID: "r1", Status: "failed",
		Message: "assert failed",
		Trace:   "at Shop.checkout (shop.spec.ts:42)\nat Net.dial (net.ts:1)",
	}, {
		ResultID: "r2", Status: "failed",
		// a DIFFERENT assertion line in the SAME file: one shape (the
		// file, not the line)
		Message: "assert also failed",
		Trace:   "at Shop.cart (shop.spec.ts:99)\nat Net.dial (net.ts:1)",
	}, {
		ResultID: "r3", Status: "failed",
		// a different FILE: another shape
		Message: "assert failed",
		Trace:   "at Other.checkout (other.spec.ts:7)",
	}, {
		ResultID: "r4", Status: "failed",
		// trace-less: NO fact (an empty hash must never enter)
		Message: "assert failed",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(ans) != 3 {
		t.Fatalf("trace-less requests answer no fact, got %d answers", len(ans))
	}
	if ans[0].Facts[0].Hash != ans[1].Facts[0].Hash {
		t.Fatal("same-file failures are ONE shape under the example formula")
	}
	if ans[0].Facts[0].Hash == ans[2].Facts[0].Hash {
		t.Fatal("different files are different shapes")
	}
	if ans[0].Facts[0].Type != ExampleFailingFileType {
		t.Fatalf("type = %s", ans[0].Facts[0].Type)
	}
}

// --- the settings-gated storage + plugin-typed matching -------------------------

func TestPluginFactsStoredAndMatched(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	e.svc.AttachFingerprintHooks([]FingerprintHook{ExampleFailingFileHook{}})
	// the gate ON + the selector on the plugin type
	e.setPolicy(t, "p1", `{"plugin_types":["`+ExampleFailingFileType+`"],"match_type":"`+ExampleFailingFileType+`"}`)

	// two DIFFERENT builtin shapes sharing one failing file: under the
	// plugin formula they are one defect's story.
	traceA := "at Shop.checkout (shop.spec.ts:42)\nat Net.dial (net.ts:1)"
	traceB := "at Shop.cart (shop.spec.ts:99)\nat Net.dial (net.ts:1)"
	e.seedResultFull(t, "p1r1", "pc1", "failed", "assert failed", traceA)
	e.poll(t)
	var pluginRows int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints WHERE result_id='p1r1' AND fp_type = ?`, ExampleFailingFileType).
		Scan(&pluginRows); err != nil {
		t.Fatal(err)
	}
	if pluginRows != 1 {
		t.Fatalf("the gated plugin fact must store, got %d rows", pluginRows)
	}
	// the sync facts stored alongside (the ACTIVE floor: the default
	// [top, bottom] + the message identity, the owner's active-set
	// ruling — plus the gated plugin type)
	facts := e.factsOf(t, "p1r1")
	if want := len(activeFloorOf(t, e.svc, "p1")) + 1; len(facts) != want {
		t.Fatalf("facts = %d types, want %d sync types + the plugin type", len(facts), want)
	}
	// the suggestion minted under the PLUGIN type
	sg := e.openFingerprintSuggestion(t)
	if sg == nil || sg.FpType != ExampleFailingFileType {
		t.Fatalf("the plugin-selected project must mint under %s, got %+v", ExampleFailingFileType, sg)
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Defect.FpType != ExampleFailingFileType {
		t.Fatalf("the minted defect must speak the plugin type, got %s", out.Defect.FpType)
	}
	// the SAME FILE's other shape attaches through the plugin-typed claim
	e.seedResultFull(t, "p1r2", "pc2", "failed", "assert also failed", traceB)
	e.poll(t)
	if got := e.resultDefect(t, "p1r2"); got != out.DefectID {
		t.Fatalf("plugin-typed matching must attach the same file's failure: got %s, want %s", got, out.DefectID)
	}
	// the every-type claims cover the plugin type too
	claims := e.claimsOf(t, "p1", out.DefectID)
	if claims[ExampleFailingFileType] == "" {
		t.Fatal("the confirm must claim the plugin type of its member")
	}
}

func TestPluginGateOffStoresNothing(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	e.svc.AttachFingerprintHooks([]FingerprintHook{ExampleFailingFileHook{}})
	// NO plugin_types gate: the hook answers, nothing stores.
	e.seedResultFull(t, "g1", "gc1", "failed", "boom gate", "at Shop.checkout (shop.spec.ts:42)")
	e.poll(t)
	var n int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = ?`, ExampleFailingFileType).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("an ungated plugin type must never store, got %d rows", n)
	}
	if facts := e.factsOf(t, "g1"); len(facts) != len(activeFloorOf(t, e.svc, "p1")) {
		t.Fatalf("the sync floor must always store, got %d", len(facts))
	}
}

// --- the hung-plugin adversarial -----------------------------------------------

// hungHook blocks past the budget then answers — the adversarial shape
// (a wedged plugin subprocess).
type hungHook struct {
	calls   atomic.Int64
	release sync.Mutex
}

func (h *hungHook) ID() string      { return "test:hung" }
func (h *hungHook) Types() []string { return []string{FPTypePluginPrefix + "hung-shape"} }
func (h *hungHook) Fingerprints(ctx context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	h.calls.Add(1)
	<-ctx.Done() // hang until the caller's timeout cancels
	return nil, ctx.Err()
}

func TestHungPluginFallsBackToBuiltin(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	hung := &hungHook{}
	e.svc.AttachFingerprintHooks([]FingerprintHook{hung})
	e.setPolicy(t, "p1", `{"plugin_types":["plugin:hung-shape"],"match_type":"plugin:hung-shape"}`)

	// a defect minted under the BUILTIN world first (so the fallback has
	// something to attach to): default selector for this phase
	e.setPolicy(t, "p1", `{"plugin_types":["plugin:hung-shape"]}`)
	msg := "boom hung"
	trace := "at Hung.Code.first (h.ts:1)\nat Hung.Code.second (h.ts:2)"
	e.seedResultFull(t, "h1", "hc1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	out, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// the confirm kicks a BACKGROUND re-triage members pass (the X7
	// enrichment) that races the very next ingest if left running —
	// wait it out before the park phase so the parked result's fate is
	// the live matcher's alone.
	for i := 0; i < 1000; i++ {
		e.svc.retriMu.Lock()
		lane := e.svc.retriLanes["p1"]
		busy := lane != nil && lane.running
		e.svc.retriMu.Unlock()
		if !busy {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	// NOW select the hung plugin's type and ingest the same shape: the
	// hook hangs; the batch completes within the budget (the timeout
	// bounds it), nothing plugin-typed stores, and — THE PARK LAW
	// (add-async-detector-substrate): a TIMEOUT is TRANSIENT, so with
	// the default park window the result PARKS (no attach; the queue's
	// row stands under the fallback identity; the sweep re-drives the
	// match when the cause clears or resolves the fallback at the
	// bound).
	e.setPolicy(t, "p1", `{"plugin_types":["plugin:hung-shape"],"match_type":"plugin:hung-shape"}`)
	start := time.Now()
	e.seedResultFull(t, "h2", "hc2", "failed", msg, trace)
	e.poll(t)
	if d := time.Since(start); d > 30*time.Second {
		t.Fatalf("a hung hook must bound one batch by its timeout, took %s", d)
	}
	if got := e.resultDefect(t, "h2"); got != "" {
		t.Fatalf("a transient timeout must park (suggestions only), attached to %q", got)
	}
	var cause string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT cause FROM result_fp_parks WHERE result_id = 'h2' AND fp_type = 'plugin:hung-shape'`).Scan(&cause); err != nil || cause != ParkCauseTimeout {
		t.Fatalf("the hung plugin's park: cause=%q err=%v, want %q", cause, err, ParkCauseTimeout)
	}
	if sg2 := e.openFingerprintSuggestion(t); sg2 == nil {
		t.Fatal("the parked result's queue row must stand under the fallback identity")
	}
	var n int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints WHERE fp_type = 'plugin:hung-shape'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("a hung hook stores nothing, got %d rows", n)
	}
	if hung.calls.Load() == 0 {
		t.Fatal("the hook must have been called (and bounded)")
	}
	// health is down: the availability read answers false
	if e.svc.asyncTypeAvailable("plugin:hung-shape") {
		t.Fatal("the hung hook's type must read unavailable")
	}

	// THE PARK OFF (triage.async_park_max_ms = 0): every transient
	// unavailability resolves as the deterministic path does — the
	// IMMEDIATE builtin fallback (the pre-park law, preserved under the
	// knob): the next same-shape failure attaches to the defect while
	// the plugin still hangs.
	e.svc.cfg.AsyncParkMaxMs = 0
	e.seedResultFull(t, "h3", "hc3", "failed", msg, trace)
	e.poll(t)
	if got := e.resultDefect(t, "h3"); got != out.DefectID {
		t.Fatalf("builtin matching must hold while the plugin hangs (park off): attached to %q, want %s", got, out.DefectID)
	}
}

// --- the ingest stamp never calls hooks ----------------------------------------

func TestIngestStampNeverCallsPluginHooks(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	var calls atomic.Int64
	e.svc.AttachFingerprintHooks([]FingerprintHook{countingHook{&calls}})
	// a plugin-selected project with a defect claimed in the BUILTIN
	// world (the claims-for-every-type cover the flip)
	e.setPolicy(t, "p1", `{"plugin_types":["`+ExampleFailingFileType+`"],"match_type":"`+ExampleFailingFileType+`"}`)
	msg := "boom stamp"
	trace := "at Stamp.Code.first (st.ts:1)\nat Stamp.Code.second (st.ts:2)"
	e.seedResultFull(t, "s1", "sc1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("the plugin-selected project mints under the plugin type (the consumer path)")
	}
	out, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	// the defect ALSO carries the top-type claim (every-type claims) —
	// the ingest stamp's builtin fallback finds it.
	claims := e.claimsOf(t, "p1", out.DefectID)
	if claims[FPTypeTop] == "" {
		t.Fatalf("the confirm must have claimed the builtin types too: %v", claims)
	}

	// THE INGEST STAMP: MatchFailureTx on a new failure of the shape.
	calls.Store(0)
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	stmts := []struct {
		q  string
		as []any
	}{
		{`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES ('sc2', 'p1', 'sk-sc2', 'history-id', 'Case.sc2', 'sc2', ?)`, []any{now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (777, 's2', 'l1', 'p1', 'sc2', 'r.json', 5, 'failed', 'sk-sc2', ?, ?, ?)`,
			[]any{msg, trace, now}},
	}
	for _, st := range stmts {
		if _, err := tx.ExecContext(ctx, e.d.Rebind(st.q), st.as...); err != nil {
			t.Fatal(err)
		}
	}
	if err := e.svc.MatchFailureTx(ctx, tx, ingest.DefectMatchInput{
		ProjectID: "p1", TestRunID: "l1", ResultID: "s2", CaseID: "sc2",
		Status: "failed", Message: msg, Trace: trace, StableKey: "sk-sc2", CreatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 0 {
		t.Fatal("the ingest stamp must NEVER call a plugin hook (the placement law)")
	}
	// ASYNC PRIMARIES STAMP NOTHING (the advisor's split-brain ruling):
	// the plugin-selected project's ingest seeds the facts and attaches
	// nowhere — the result carries no defect yet, no occurrence row.
	if got := e.resultDefect(t, "s2"); got != "" {
		t.Fatalf("an async-primary stamp must not attach (the consumer owns it): stamped to %q", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 's2'`); got != 0 {
		t.Fatalf("an async-primary stamp must record no occurrence, got %d", got)
	}
	// the facts DID seed inside the ingest tx (the ACTIVE sync set —
	// the default [top, bottom] + the message identity, the active-set
	// ruling)
	if facts := e.factsOf(t, "s2"); len(facts) != len(activeFloorOf(t, e.svc, "p1")) {
		t.Fatalf("MatchFailureTx must seed the sync facts in the ingest tx, got %d", len(facts))
	}
	// the consumer owns the attach: ONE poll, ONE attach, under the
	// plugin type — never the builtin fallback's defect.
	e.seedEvent(t, "es2", "s2", "sc2", `{"resultId":"s2","caseId":"sc2","status":"failed"}`)
	e.poll(t)
	if got := e.resultDefect(t, "s2"); got != out.DefectID {
		t.Fatalf("the consumer must attach the async primary's failure: got %q, want %s", got, out.DefectID)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 's2'`); got != 1 {
		t.Fatalf("exactly ONE attach after stamp+poll (the split-brain law), got %d", got)
	}
}

type countingHook struct{ calls *atomic.Int64 }

func (c countingHook) ID() string      { return "test:counting" }
func (c countingHook) Types() []string { return []string{ExampleFailingFileType} }
func (c countingHook) Fingerprints(ctx context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	c.calls.Add(1)
	return ExampleFailingFileHook{}.Fingerprints(ctx, batch)
}

// --- availability recovery ------------------------------------------------------

func TestHookHealthRecovers(t *testing.T) {
	e := newTypedEnv(t)
	ctx := context.Background()
	flaky := &flakyHook{}
	e.svc.AttachFingerprintHooks([]FingerprintHook{flaky})
	e.setPolicy(t, "p1", `{"plugin_types":["plugin:flaky"]}`)
	if !e.svc.asyncTypeAvailable("plugin:flaky") {
		t.Fatal("a fresh attach is healthy")
	}
	answers := e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ResultID: "x", Status: "failed"}})
	if len(answers) != 0 || e.svc.asyncTypeAvailable("plugin:flaky") {
		t.Fatal("the failing call must flip health down and answer nothing")
	}
	flaky.ok.Store(true)
	answers = e.svc.runFingerprintHooks(ctx, []FingerprintRequest{{ResultID: "x", Status: "failed", Trace: "at A (a.ts:1)"}})
	if len(answers) != 1 || !e.svc.asyncTypeAvailable("plugin:flaky") {
		t.Fatal("a good call must flip health back up")
	}
	// the fallback warn fires rate-limited (the fpPlaneWarn discipline);
	// health is the observable contract asserted above.
}

type flakyHook struct{ ok atomic.Bool }

func (f *flakyHook) ID() string      { return "test:flaky" }
func (f *flakyHook) Types() []string { return []string{FPTypePluginPrefix + "flaky"} }
func (f *flakyHook) Fingerprints(ctx context.Context, batch []FingerprintRequest) ([]ResultTypedFingerprints, error) {
	if !f.ok.Load() {
		return nil, context.DeadlineExceeded
	}
	return ExampleFailingFileHook{}.Fingerprints(ctx, batch)
}
