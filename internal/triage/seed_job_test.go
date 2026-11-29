package triage

// seed_job_test.go — the bounded seed-facts job's gates (openspec
// add-detection-policy task 4 + the owner's active-set ruling (d)):
// the bounds (last 30d OR 10k failures, whichever smaller), the
// trigger (enabling a type / activating a generation), idempotence +
// resumability, the below-consumer-priority discipline (the sweep
// drives it, never the poll), and the opt-in window seeding without
// touching the active ones.

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

// seedEnv is a typed env with the consumer's sweep available.
type seedEnv struct {
	*typedEnv
}

func newSeedEnv(t *testing.T) *seedEnv {
	t.Helper()
	return &seedEnv{typedEnv: newTypedEnv(t)}
}

// seedTick runs one sweep seeding step (discovery + one unit).
func (e *seedEnv) seedTick(t *testing.T) {
	t.Helper()
	if err := e.svc.seedSweepTick(context.Background()); err != nil {
		t.Fatalf("seedSweepTick: %v", err)
	}
}

// seedDrain ticks until the pending queue is empty (bounded: the
// discovery is idempotent; each tick drains one unit).
func (e *seedEnv) seedDrain(t *testing.T) {
	t.Helper()
	for i := 0; i < 64; i++ {
		e.seedDiscoverOnly(t)
		if !e.svc.seedHasPending() {
			return
		}
		e.seedTick(t)
	}
}

func (e *seedEnv) seedDiscoverOnly(t *testing.T) {
	t.Helper()
	if err := e.svc.seedDiscover(context.Background()); err != nil {
		t.Fatalf("seedDiscover: %v", err)
	}
}

func (s *Service) seedHasPending() bool {
	s.seedState.mu.Lock()
	defer s.seedState.mu.Unlock()
	return len(s.seedState.pending) > 0
}

// countFacts answers how many failing results of p1 carry a fact row
// of the type.
func (e *seedEnv) countFacts(t *testing.T, fpType string) int {
	t.Helper()
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM result_fingerprints f JOIN test_results r ON r.id = f.result_id
		 WHERE r.project_id = 'p1' AND f.fp_type = ?`, fpType).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// seedFew inserts a few failing results THROUGH the full event path
// (the consumer-dependent fixtures: the poll heals their active
// facts). Small counts only — the heavyweight helper is per-result.
func (e *seedEnv) seedFew(t *testing.T, n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		e.seedResultFull(t, fmt.Sprintf("sr%d", i), fmt.Sprintf("sc%d", i), "failed",
			"boom seed window", fmt.Sprintf("at Seed.Code (s.ts:%d)", i))
	}
}

// seedMany inserts n failing results BULK (one transaction, lean
// rows: the seed job reads test_results directly — the outbox events
// and the per-case fixtures the consumer paths need are dead weight
// here, and the 10k-bound fixture cannot pay 60k single statements
// under -race). The results share one case/run (the shape is one).
func (e *seedEnv) seedMany(t *testing.T, n int) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	for _, q := range []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES ('sc0', 'p1', 'sk-bulk', 'history-id', 'Case.Bulk', 'Bulk', ?)`, []any{now}},
	} {
		if _, err := tx.ExecContext(ctx, e.d.Rebind(q.q), q.as...); err != nil {
			t.Fatalf("seed %q: %v", q.q, err)
		}
	}
	stmt, err := tx.PrepareContext(ctx, e.d.Rebind(
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (abs(random()), ?, 'l1', 'p1', 'sc0', 'r.json', ?, 'failed', 'sk-bulk', ?, ?, ?)`))
	if err != nil {
		t.Fatal(err)
	}
	defer stmt.Close()
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("sr%d", i)
		trace := fmt.Sprintf("at Seed.Code (s.ts:%d)", i)
		if _, err := stmt.ExecContext(ctx, id, i, "boom seed window", trace, now+int64(i)); err != nil {
			t.Fatalf("seed result %d: %v", i, err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestSeedJobTriggersOnEnableAndIsIdempotent(t *testing.T) {
	e := newSeedEnv(t)
	registerFakes(e.svc, &fakeAsyncDetector{id: "beta", typeName: "js:g.beta", role: RoleSuggest, schema: fakeSchema})

	// history BEFORE the enable: 3 failures (their js:g.beta facts do
	// not exist — the type was not enabled at ingest)
	e.seedMany(t, 3)

	// THE ENABLE: the detection dialect, config inline (the seeding
	// computes under it — the config-carrying proof)
	e.setPolicy(t, "p1", `{"enabled":["js:g.beta"],"detectors":{"beta":{"salt":"s1","limit":5}}}`)
	e.seedDrain(t)

	if got := e.countFacts(t, "js:g.beta"); got != 3 {
		t.Fatalf("the enabled type's history must seed (3 failures), got %d facts", got)
	}
	// the facts speak the INLINE config: the fake's salt rides the hash
	// (recompute one by hand and compare)
	var stored string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT f.hash FROM result_fingerprints f JOIN test_results r ON r.id = f.result_id
		 WHERE r.project_id = 'p1' AND f.fp_type = 'js:g.beta' ORDER BY r.id LIMIT 1`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	f := &fakeAsyncDetector{id: "beta", typeName: "js:g.beta"}
	ans, err := f.Detect(context.Background(), []FingerprintRequest{{
		ResultID: "x", Status: "failed", Message: "boom seed window", Trace: "at Seed.Code (s.ts:0)",
	}}, json.RawMessage(`{"salt":"s1","limit":5}`))
	if err != nil {
		t.Fatal(err)
	}
	// THE SEAM FLIP (add-async-detector-substrate): the producer's
	// answer is a KEY — the salt still rides it (the config-carrying
	// proof) — and the stored fact is the HOST hash under the
	// producer-namespaced tag ("beta", gen "" — no bump in this test).
	if want := HostHashKey("js:g.beta", "beta", "", ans[0].Facts[0].Hash); want != stored {
		t.Fatal("the seeded facts must be computed under the inline detector config (the key salted, the host hash namespaced)")
	}

	// IDEMPOTENT: a RE-discovery finds nothing pending (the marker
	// carries the config hash), a re-run seeds nothing new. The rescan
	// is FORCED (seedRescan: the sweep's first tick after a restart, or
	// any planes move), because an idle discovery with an unmoved hash
	// does not rescan at all (seedDiscover's unchangedIdle): through
	// seedDiscoverOnly this check read an empty queue without the scan
	// ever running, and a job that re-triggers a completed unit (the
	// named mutant: the marker's currency ignored in seedScanProjects)
	// stayed green. Through the forced rescan it is red.
	e.seedRescan(t)
	if e.svc.seedHasPending() {
		t.Fatal("a completed marker must leave nothing pending at a re-discovery")
	}

	// THE GENERATION ACTIVATION: an identity knob change re-triggers
	// the bounded seeding and bumps the generation marker
	e.setPolicy(t, "p1", `{"enabled":["js:g.beta"],"detectors":{"beta":{"salt":"s2","limit":5}}}`)
	e.seedDiscoverOnly(t)
	if !e.svc.seedHasPending() {
		t.Fatal("an identity knob change must re-trigger the seeding")
	}
	e.seedDrain(t)
	gens, err := e.svc.GenerationSnapshot(context.Background(), "p1")
	if err != nil || gens["beta"] != 1 {
		t.Fatalf("the generation must have bumped once, got %v err=%v", gens, err)
	}
	// a NON-identity change does NOT bump (it tunes, never re-keys)
	e.setPolicy(t, "p1", `{"enabled":["js:g.beta"],"detectors":{"beta":{"salt":"s2","limit":9}}}`)
	e.seedDrain(t)
	if gens, _ := e.svc.GenerationSnapshot(context.Background(), "p1"); gens["beta"] != 1 {
		t.Fatalf("a limit change must not bump the generation, got %v", gens)
	}
}

func TestSeedJobBounds(t *testing.T) {
	t.Run("the 10k cap: at most 10k failures seed per type", func(t *testing.T) {
		e := newSeedEnv(t)
		e.setPolicy(t, "p1", `{"enabled":["case_top","case_bottom"]}`)
		e.seedMany(t, SeedMaxResults+50) // 10050 in-window failures
		e.seedDrain(t)
		for _, ty := range []string{"case_top", "case_bottom"} {
			if got := e.countFacts(t, ty); got != SeedMaxResults {
				t.Fatalf("%s seeded %d, want the %d bound", ty, got, SeedMaxResults)
			}
		}
	})
	t.Run("the 30d window: older failures never seed", func(t *testing.T) {
		e := newSeedEnv(t)
		e.setPolicy(t, "p1", `{"enabled":["case_top"]}`)
		now := time.Now().UnixMilli()
		// one failure 40 days old, one fresh — both missing facts
		e.seedResultFull(t, "old1", "oc1", "failed", "boom old", "at Old.Code (o.ts:1)")
		if _, err := e.d.Write.ExecContext(context.Background(),
			`UPDATE test_results SET created_at = ? WHERE id = 'old1'`, now-40*24*3600*1000); err != nil {
			t.Fatal(err)
		}
		e.seedResultFull(t, "new1", "nc1", "failed", "boom new", "at New.Code (n.ts:1)")
		e.seedDrain(t)
		var oldHas int
		if err := e.d.Read.QueryRowContext(context.Background(),
			`SELECT COUNT(*) FROM result_fingerprints WHERE result_id = 'old1' AND fp_type = 'case_top'`).Scan(&oldHas); err != nil {
			t.Fatal(err)
		}
		if oldHas != 0 {
			t.Fatal("a failure outside the 30d window must never seed")
		}
		if got := e.countFacts(t, "case_top"); got != 1 {
			t.Fatalf("the fresh failure must seed, got %d", got)
		}
	})
	t.Run("the window opt-in seeds WITHOUT touching the active ones (ruling (d))", func(t *testing.T) {
		e := newSeedEnv(t)
		e.seedFew(t, 2)
		e.poll(t) // the default active set at ingest+heal: top+bottom+message
		beforeTop := e.countFacts(t, FPTypeTop)
		beforeMsg := e.countFacts(t, FPTypeMessage)
		if beforeTop != 2 || beforeMsg != 2 {
			t.Fatalf("harness: the active floor must exist before the opt-in (top=%d msg=%d)", beforeTop, beforeMsg)
		}
		e.setPolicy(t, "p1", `{"enabled":["top","bottom","case_top"]}`)
		e.seedDrain(t)
		if got := e.countFacts(t, "case_top"); got != 2 {
			t.Fatalf("the opted-in case_top history must seed, got %d", got)
		}
		if after := e.countFacts(t, FPTypeTop); after != beforeTop {
			t.Fatalf("the case_top seeding must not touch the active types' facts (%d -> %d)", beforeTop, after)
		}
		if after := e.countFacts(t, FPTypeMessage); after != beforeMsg {
			t.Fatalf("the message backbone must stay untouched (%d -> %d)", beforeMsg, after)
		}
	})
}

func TestSeedJobBelowConsumerPriority(t *testing.T) {
	e := newSeedEnv(t)
	e.seedFew(t, 2)
	e.poll(t) // the events process under the DEFAULT active set: no case facts
	if got := e.countFacts(t, "case_top"); got != 0 {
		t.Fatalf("harness: case_top must be absent before the enable, got %d", got)
	}

	// THE ENABLE (no new events arrive — the history is the job's): a
	// poll has NOTHING to do, and the poll path never runs the job —
	// the bounded history seeding lives on the SWEEP cadence only.
	e.setPolicy(t, "p1", `{"enabled":["top","bottom","case_top"]}`)
	e.poll(t)
	if got := e.countFacts(t, "case_top"); got != 0 {
		t.Fatalf("pollOnce must not run the history job, got %d case_top facts", got)
	}
	if e.svc.seedHasPending() {
		t.Fatal("discovery must not have run on the poll path")
	}
	// the sweep drives it
	e.seedTick(t)
	e.seedDrain(t)
	if got := e.countFacts(t, "case_top"); got != 2 {
		t.Fatalf("the sweep's seed tick must seed the history, got %d", got)
	}
}

func TestSeedJobResumable(t *testing.T) {
	e := newSeedEnv(t)
	e.setPolicy(t, "p1", `{"enabled":["case_top"]}`)
	e.seedMany(t, 5)
	// one tick = one unit; interrupts (a restart) lose nothing — the
	// scan filters already-seeded rows, so the next run continues
	e.seedTick(t)
	e.seedTick(t) // idempotent completion on the second tick
	if got := e.countFacts(t, "case_top"); got != 5 {
		t.Fatalf("the resumable pass must complete to 5, got %d", got)
	}
	// a fresh discovery after completion: nothing pending. The rescan is
	// FORCED (seedRescan), for the reason the idempotence test names: an
	// idle discovery with an unmoved hash does not rescan at all.
	e.seedRescan(t)
	if e.svc.seedHasPending() {
		t.Fatal("the completion marker must answer idle at a re-discovery")
	}
}

// seedMarkerOf reads one completion row (the gate's inspection helper).
func (e *seedEnv) seedMarkerOf(t *testing.T, project, fpType string) seedMarker {
	t.Helper()
	return e.svc.readSeedMarker(context.Background(), project, fpType)
}

// TestDetectionMarkerGC — SHOULD-FIX 5: a deleted project's gen +
// seed marker rows must not leak forever — the hourly GC pass deletes
// orphans by PREFIX BOUNDS (the underscore law: LIKE's '_' wildcard
// never runs), keeps every LIVE project's markers (underscore ids
// included), and never touches rows outside the two marker prefixes.
func TestDetectionMarkerGC(t *testing.T) {
	e := newSeedEnv(t)
	ctx := context.Background()
	now := time.Now().UnixMilli()
	for _, p := range []string{"pg_one", "pg_gone", "pg_two"} {
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES (?, ?, ?)`, p, p, now); err != nil {
			t.Fatal(err)
		}
	}
	mark := func(name string) {
		t.Helper()
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES (?, '{}', 0, ?, 't')`,
			name, now); err != nil {
			t.Fatal(err)
		}
	}
	// underscore ids on both marker families + a type name that
	// itself carries ':' (the freeform cut-point ambiguity)
	keep := []string{
		detectionGenPrefix + "pg_one:beta",
		seedMarkerKey("pg_one", "js:g.beta"),
		seedMarkerKey("pg_two", "plugin:x"),
	}
	gone := []string{
		detectionGenPrefix + "pg_gone:beta",
		seedMarkerKey("pg_gone", "js:g.beta"),
	}
	for _, n := range append(append([]string{}, keep...), gone...) {
		mark(n)
	}
	// a settings row OUTSIDE the marker prefixes must never be touched
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO settings (name, value, secret, updated_at, updated_by) VALUES ('gcprobe.keep', '{}', 0, ?, 't')`, now); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx, `DELETE FROM projects WHERE id = 'pg_gone'`); err != nil {
		t.Fatal(err)
	}
	e.svc.detectionMarkerGC(ctx)
	for _, n := range keep {
		var v string
		if err := e.d.Read.QueryRowContext(ctx, `SELECT value FROM settings WHERE name = ?`, n).Scan(&v); err != nil {
			t.Fatalf("live marker %s must survive the GC: %v", n, err)
		}
	}
	for _, n := range gone {
		var v string
		if err := e.d.Read.QueryRowContext(ctx, `SELECT value FROM settings WHERE name = ?`, n).Scan(&v); err == nil {
			t.Fatalf("orphan marker %s must be gone, got %q", n, v)
		}
	}
	var probe string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT value FROM settings WHERE name = 'gcprobe.keep'`).Scan(&probe); err != nil {
		t.Fatalf("a non-marker settings row must never be touched: %v", err)
	}
	// the hourly cadence gate: an immediate second pass is a no-op —
	// a re-inserted orphan SURVIVES until the gate reopens
	mark(detectionGenPrefix + "pg_gone:beta")
	e.svc.detectionMarkerGC(ctx)
	var v string
	if err := e.d.Read.QueryRowContext(ctx, `SELECT value FROM settings WHERE name = ?`,
		detectionGenPrefix+"pg_gone:beta").Scan(&v); err != nil {
		t.Fatalf("the hourly gate must hold the second pass: %v", err)
	}
}

// nullProducer is a registered async detector whose Detect answers
// NOTHING (a producer that gates off or errors — the adversarial
// shape for the bound: no facts ever land, so a SEEDED-counted bound
// would walk the whole window).
type nullProducer struct{ calls *int }

func (n *nullProducer) ID() string                   { return "nuller" }
func (n *nullProducer) Placement() DetectorPlacement { return PlacementAsync }
func (n *nullProducer) Types() []DetectorType {
	return []DetectorType{{Name: "js:g.null", Role: RolePrimary, Confidence: ConfidenceHigh, Strictness: StrictnessWindow}}
}
func (n *nullProducer) Needs() []DetectorNeed         { return []DetectorNeed{NeedStatus} }
func (n *nullProducer) ConfigSchema() json.RawMessage { return nil }
func (n *nullProducer) Detect(_ context.Context, batch []FingerprintRequest, _ json.RawMessage) ([]ResultTypedFingerprints, error) {
	*n.calls++ // one call per chunk — the bound's producer-call budget
	return nil, nil
}

// TestSeedJobBoundCountsScannedNotSeeded — MUST-FIX 2: a producer
// answering nothing over MORE than SeedMaxResults in-window failures
// must still burn exactly the bounded budget: at most SeedMaxResults
// rows scanned (SeedMaxResults/SeedChunk producer calls), the unit
// COMPLETES (the marker records the budget spent), and a re-run
// spends the same bounded budget — never the window's whole length.
func TestSeedJobBoundCountsScannedNotSeeded(t *testing.T) {
	e := newSeedEnv(t)
	calls := 0
	registerFakes(e.svc, &nullProducer{calls: &calls})
	// ONE window is spelled beside the null type, not the default pair
	// the windows-less spelling inherits (the empty-means-the-default
	// law, dpolicy_test.go's): the queue carries that window's
	// first-time marker ahead of the null unit either way, and the
	// window's pass is this test's incident, not its subject. Under
	// -race one window's pass over these rows (20 chunk scans, 10,000
	// single-row fact inserts) read 31 s on a quiet box (2026-11-29,
	// a one-minute load of 2 to 7; task 3.7's record), and the second
	// default window's pass answered no assertion of this test's.
	e.setPolicy(t, "p1", `{"enabled":["case_top","js:g.null"]}`)
	e.seedMany(t, SeedMaxResults+300) // 10300 in-window failures, none seedable

	// drain: the window's unit seeds first, then the null unit runs its
	// whole bounded pass (nothing seeds) and completes
	e.seedDrain(t)

	if calls > SeedMaxResults/SeedChunk {
		t.Fatalf("the null producer paid %d calls, want at most the %d-chunk budget",
			calls, SeedMaxResults/SeedChunk)
	}
	m := e.seedMarkerOf(t, "p1", "js:g.null")
	if m.CompletedAt == 0 {
		t.Fatal("the bounded unit must COMPLETE even when nothing seeds")
	}
	if m.Scanned != SeedMaxResults {
		t.Fatalf("scanned = %d, want exactly the %d bound", m.Scanned, SeedMaxResults)
	}
	if m.Seeded != 0 {
		t.Fatalf("the null producer must seed nothing, got %d", m.Seeded)
	}
	// the re-run (a policy movement elsewhere re-triggers discovery
	// with a fresh marker hash) spends the same bounded budget
	e.svc.seedState.mu.Lock()
	e.svc.seedState.planesHash = "" // force re-discovery
	e.svc.seedState.mu.Unlock()
	if _, err := e.d.Write.ExecContext(context.Background(),
		`DELETE FROM settings WHERE name = ?`, seedMarkerKey("p1", "js:g.null")); err != nil {
		t.Fatal(err)
	}
	calls = 0
	e.seedTick(t)
	if calls > SeedMaxResults/SeedChunk {
		t.Fatalf("the re-run paid %d calls, want the same bounded budget", calls)
	}
}
