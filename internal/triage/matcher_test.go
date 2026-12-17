package triage

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/testutil/wait"
)

// Match-confidence tiers + the ownership rule, driven through the
// consumer's own poll (same harness as consumer_test.go): failures are
// seeded on the data plane, outbox events appended, pollOnce run — the
// full matching order executes for real.

// matchEnv is a consumerEnv with trace/status control per result.
type matchEnv struct {
	consumerEnv
	consumer *Consumer
}

func newMatchEnv(t *testing.T) *matchEnv {
	t.Helper()
	e := newConsumerEnv(t)
	return &matchEnv{consumerEnv: *e, consumer: NewConsumer(e.d, e.svc, e.settings)}
}

// seedResultFull inserts one failed/broken result with full control.
func (e *matchEnv) seedResultFull(t *testing.T, resultID, caseID, status, message, trace string) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	stmts := []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES (?, 'p1', ?, 'history-id', ?, ?, ?)`, []any{caseID, "sk-" + caseID, "Case." + caseID, caseID, now}},
		{`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  stable_key, message, trace, created_at) VALUES (abs(random()), ?, 'l1', 'p1', ?, 'r.json', 1, ?, ?, ?, ?, ?)`,
			[]any{resultID, caseID, status, "sk-" + caseID, message, trace, now}},
	}
	for _, s := range stmts {
		if _, err := e.d.Write.ExecContext(ctx, s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
	// the payload carries the row's TRUE status (a broken row must
	// process as broken — the auto rule resolves by it)
	e.seedEvent(t, "e"+resultID, resultID, caseID,
		`{"resultId":"`+resultID+`","caseId":"`+caseID+`","status":"`+status+`"}`)
}

func (e *matchEnv) poll(t *testing.T) {
	t.Helper()
	e.consumer.initCursor(context.Background())
	if err := e.consumer.pollOnce(context.Background()); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}
}

// suggestion is the single open fingerprint suggestion (nil if none).
func (e *matchEnv) openFingerprintSuggestion(t *testing.T) *Suggestion {
	t.Helper()
	items, _, err := e.svc.ListSuggestions(context.Background(), "p1", "open", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		return nil
	}
	return &items[0]
}

func (e *matchEnv) defectByTitle(t *testing.T, needle string) *Defect {
	t.Helper()
	items, _, err := e.svc.ListDefects(context.Background(), "p1", "", "", needle, "", "", 10, 0, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		t.Fatalf("no defect titled ~ %q", needle)
	}
	return &items[0]
}

// retriageWaitBound bounds awaitRetriage (law L3, through the helper of
// add-test-strategy task 3.0; design 17.1's example is this wait). What
// it proves: the defect's pass, kicked before the call, has left
// running, so every OCCURRENCE row it writes is in the database when
// the caller reads next. The pass's summary rows are not promised (a
// failed summary write is swallowed and the pass still sets done): see
// awaitRetriage's THE FACT.
//
// quiet box: 2026-11-28, the shared box at a one-minute load of 2.8 to
// 8, WITHOUT -race (just _fast; the Tier 1 sweep's mode, the one the
// rig's oracle runs in). TestDefectCaseRuns' members pass left running
// 1 to 35 ms after its confirm over three -count=200 runs (medians 11,
// 13 and 17 ms; 5 to 10 ms over a -count=40), and the package's slowest
// pass over its 38 awaits in one whole-package run took 22 ms. Declared
// at 40 ms, above the worst reading, times 125: 5 s, the bound the two
// copies carried as a literal with no measurement, so no caller's wait
// is tighter than before. The record's smallest margin on that box was
// 109x (the -count=200 runs) and 184x (the whole package). Under -race
// (just testf) the same pass took 111 to 616 ms at a load of 7 (40
// repetitions): an 8x margin at the worst reading, one margin<10x
// record. The multiple is the knob if the rig's run finds the bound
// tight (design 17.1: the record is evidence, never a verdict).
var retriageWaitBound = wait.Bound{
	What:     "the pass leaves running",
	Quiet:    40 * time.Millisecond,
	Multiple: 125,
}

// awaitRetriage waits for the defect's detached re-triage pass to leave
// running (fix-defect-runs-parity; add-test-strategy 6.3): a confirm
// kicks the members pass and a pattern save may kick the convergence
// pass, and the world's assertions must read the CONVERGED state, never
// the goroutine's mid-flight writes. THE PACKAGE'S ONE DEFINITION, over
// the service: stampEnv and matchEnv are separate types with no shared
// env, so the wait cannot be a method of both (it was a copy in each).
// "p1" is the one project every caller's world seeds.
//
// THE FACT (law L1, a stable one): the pass publishes its state under
// the service's re-triage lock, and it sets done only after its last
// chunk's transaction committed (retriage.go, retriageChunkTx), so once
// the state is read off running, every OCCURRENCE the pass writes is in
// the database. What the wait does NOT promise: the summary rows. The
// triage log entry and the audit entry are written after the last chunk
// (retriage.go, runReTriage, :468 to :482), and only when the pass
// moved or attached something (`moved > 0 || attached > 0`); a failed
// summary write is swallowed: a failed statement is rolled back, a
// failed begin simply returns its error, the error is discarded either
// way, and the pass still sets done. No caller is harmed: the wait's
// callers read occurrences, never the triage log. The kick registers
// the pass as running before the confirm returns
// (StartFingerprintReTriage, under the same lock), so the wait never
// reads a stale pre-pass state. A failed pass fails the test with the
// pass's own error.
//
// Every caller of the package runs this one wait, as the package
// function: the matchEnv method that stood in for the callers outside
// this file is deleted (add-test-strategy task 4.3b), and
// retriage_wait_pin_test.go pins this anchor and the method's absence.
func awaitRetriage(t *testing.T, s *Service, defectID string) *ReTriageStatus {
	t.Helper()
	var st *ReTriageStatus
	var err error
	wait.For(t, retriageWaitBound, func() bool {
		st, err = s.ReTriageStatusOf(context.Background(), "p1", defectID)
		return err != nil || st.State != ReTriageRunning
	})
	if err != nil {
		t.Fatal(err)
	}
	if st.State == ReTriageFailed {
		t.Fatalf("re-triage pass failed: %s", st.Error)
	}
	// The record the next declaration reads: the pass's own clock (the
	// status's timestamps, so from the kick, in ms) and its counters.
	t.Logf("re-triage: the pass %s: %d ms from its kick, %d results scanned, %d attached, %d moved",
		st.State, st.FinishedAt-st.StartedAt, st.Scanned, st.Attached, st.Moved)
	return st
}

// retriageDrainBound bounds drainRetriageLanes (law L3, the same helper
// as awaitRetriage's). What it proves: every lane of the service is idle —
// no pass runs and no kick waits — so every write the lanes made, the
// clock reads in runReTriage's done and fail closures included, is
// ordered before the environment's database closes and before the next
// test's first write.
//
// quiet box: 2026-12-17, this box at a one-minute load of 1.2 to 3.5,
// UNDER -race (the package's focused runner's only mode; a quieter box
// reads less, so the reading is the conservative one). The drain's own
// record lines over the package's whole -race run (the `What` below
// greps them; `60-item1-whole-package-race-once-v.log`): 108 waits —
// 82 found the lane already idle (under 0.1 ms), 26 waited, every one
// between 10 and 100 ms (the pass still running at its test's end: the
// leak this drain closes, 26 times in one run), the longest 91.2 ms
// (10 checks; read under the provisional 5 s bound, before this
// declaration), none at 100 ms or above, no margin<10x marker. Declared
// at 100 ms, above the worst reading, times the package's multiple for
// this fact (retriageWaitBound's 125): 12.5 s. The record is evidence,
// never a verdict.
var retriageDrainBound = wait.Bound{
	What:     "every re-triage lane is idle",
	Quiet:    100 * time.Millisecond,
	Multiple: 125,
}

// drainRetriageLanes waits for every re-triage lane of the service to go
// idle (fix-test-mechanics-batch-8, item 1: the class behind batch 7's
// clock race). THE ENVIRONMENT'S DRAIN, the package's one definition of
// the lane-idle fact: a confirm's pass — the members pass a fingerprint
// confirm starts, or the full pass a category confirm starts — runs on
// a goroutine detached from the request
// (kickReTriageLane's `go`, on a context nothing cancels; Service.Close
// closes the JS runtime alone — the lane's directive names the shutdown
// gap), so a test that kicks one and ends leaks it past its own end into
// the next test's writes (CI's race: nowMillis read by a leaked pass
// against TestBreakerTripResetAudit's clock override). The environment
// constructors register this drain in a cleanup AFTER their database
// close, so it runs BEFORE it (cleanups run last-registered first), on a
// green or a red (testing runs the remaining cleanups after a FailNow):
// the pass finishes against an open database, and its last read is
// ordered before the close.
//
// THE FACT (law L1, a stable one): a lane publishes `running` under the
// re-triage lock — kickReTriageLane raises it before the goroutine
// starts, runReTriageLane lowers it under the lock when its queue is
// empty, as its last act — and every pass's status write, the done and
// fail closures' clock reads included, is made under that lock before the
// lowering. A lane read idle under the lock has made every write it will
// make. A test whose own action still kicks (a goroutine it did not
// join) is that test's own defect: no kick can arrive once the body has
// returned. The queue is read with `running`: a kick merged into a
// pending pass waits there until the lane takes it.
//
// A service that never kicked has no lane to drain: the map is read once
// under the lock, and the wait (and its record line) is skipped — the
// package's tests that never touch the lane log nothing. The two waits
// differ in scope, not in kind: awaitRetriage waits for ONE defect's pass
// (a test's own mid-body fact); the drain waits for the WHOLE service
// (the environment's end). The mid-test callers that once polled the
// lane by hand (parkEnv.awaitNoRetriageLane and the fingerprint hook
// cell's inline loop) call this one definition.
//
// THE ORACLE for a removed or misplaced drain is a hold, not repetition
// (test-strategy, "The wait is removed, or anchored too early"): a pass
// held open (runReTriage sleeping in a scratch copy) with the drain
// gone reds the next test's clock override under -race — 7 of 10
// processes on this box, CI's race whole; the change's record names the
// detector's own edges in the other three — and the same hold with the
// drain aboard is green on every run.
func drainRetriageLanes(t *testing.T, s *Service) {
	t.Helper()
	s.retriMu.Lock()
	kicked := len(s.retriLanes) > 0
	s.retriMu.Unlock()
	if !kicked {
		return
	}
	wait.For(t, retriageDrainBound, func() bool {
		s.retriMu.Lock()
		defer s.retriMu.Unlock()
		for _, lane := range s.retriLanes {
			if lane.running || len(lane.queue) > 0 {
				return false
			}
		}
		return true
	})
}

// TestMatchTiers: full tier attaches; message-only tier (same normalized
// message, different surviving trace) suggests medium-confidence with
// the candidate defect linked — NEVER attaches; empty-trace results land
// in the message tier.
func TestMatchTiers(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "expected ok got card_declined"
	traceA := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)"
	traceB := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.regression (other.spec.ts:9)"

	// Seed failure → poll → plain suggestion → confirm → defect D.
	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("first failure must open a suggestion")
	}
	if sg.Confidence != "" || sg.DefectID != "" {
		t.Fatalf("plain miss must be unmarked, got confidence=%q defectId=%q", sg.Confidence, sg.DefectID)
	}
	if sg.Signature == nil || len(sg.Signature.Message) != 1 || !strings.Contains(sg.Signature.Message[0], "card_declined") {
		t.Fatalf("suggestion must store its signature, got %+v", sg.Signature)
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "CARD_DECLINED")
	if d.Occurrences != 1 || d.MatchSource != MatchComputed || d.Signature == nil {
		t.Fatalf("confirmed defect must carry signature + computed source: %+v", d)
	}
	if d.GeneratedPattern == nil || d.GeneratedPattern.Message == "" || d.GeneratedPattern.Trace == "" {
		t.Fatalf("defect must expose generated patterns: %+v", d.GeneratedPattern)
	}

	// FULL tier: same message + trace under noise → attach, no suggestion.
	e.seedResultFull(t, "r2", "c1", "failed", msg+"\nretry 3 of 5 after 1200ms",
		strings.Replace(traceA, ":42", ":99", 1))
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("full-tier attach: occurrences = %d, want 2", got)
	}
	if sg := e.openFingerprintSuggestion(t); sg != nil {
		t.Fatalf("full tier must not re-open triage, got %+v", sg)
	}

	// MESSAGE-ONLY tier: same message, different surviving trace →
	// medium-confidence suggestion linked to D, never an attach.
	e.seedResultFull(t, "r3", "c2", "failed", msg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("message tier must NEVER auto-attach: occurrences = %d, want 2", got)
	}
	sg = e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("message-tier failure must open a suggestion")
	}
	if sg.Confidence != ConfidenceMedium {
		t.Fatalf("message-tier suggestion confidence = %q, want %q", sg.Confidence, ConfidenceMedium)
	}
	if sg.DefectID != d.ID {
		t.Fatalf("message-tier suggestion must carry the candidate defect %s, got %q", d.ID, sg.DefectID)
	}
	if sg.Signature == nil {
		t.Fatal("message-tier suggestion must carry the failing signature (both contexts)")
	}

	// One-click merge: confirm attaches the occurrence to D.
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 3 {
		t.Fatalf("one-click merge: occurrences = %d, want 3", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); got != 0 {
		t.Fatalf("queue must drain, %d open", got)
	}

	// EMPTY-TRACE result: same message, no frames → its fingerprint is
	// the message alone → still the message tier (medium suggestion).
	e.seedResultFull(t, "r4", "c3", "failed", msg, "")
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("empty-trace failure must open a suggestion")
	}
	if sg.Confidence != ConfidenceMedium || sg.DefectID != d.ID {
		t.Fatalf("empty-trace must ride the message tier: confidence=%q defectId=%q", sg.Confidence, sg.DefectID)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 3 {
		t.Fatalf("empty-trace must not attach: occurrences = %d, want 3", got)
	}
}

// TestOwnershipRuleOverrideSplitNoResurrection: the full ownership
// story — override replaces the fingerprint, occurrences re-match
// (split), the abandoned shape never resurrects the defect, a broadened
// override absorbs would-be suggestions, clearing restores the computed
// claim.
func TestOwnershipRuleOverrideSplitNoResurrection(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom alpha"
	traceA := "at Own.Code.first (code.ts:1)\nat Own.Code.second (code.ts:2)"
	traceB := "at Own.Code.first (code.ts:1)\nat Totally.Different (other.ts:9)"

	// D exists with the traceA shape…
	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom alpha")

	// …and a second shape merged in by hand (message tier).
	e.seedResultFull(t, "r3", "c2", "failed", msg, traceB)
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	if sg == nil || sg.DefectID != d.ID {
		t.Fatal("expected message-tier suggestion onto D")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("merged defect: occurrences = %d, want 2", got)
	}

	// SAVE a narrowed override: message matches both, trace matches only
	// traceA — the traceB occurrence splits off.
	out, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, `boom\s+alpha`, `own\.code\.second`, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Detached != 1 {
		t.Fatalf("narrowed override must split exactly 1 occurrence, got %d", out.Detached)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 1 {
		t.Fatalf("post-split occurrences = %d, want 1", got)
	}
	if out.Defect.MatchSource != MatchOverride || out.Defect.PatternOverride == nil {
		t.Fatalf("defect must record the override: %+v", out.Defect)
	}
	// The split occurrence re-entered triage: a fresh open suggestion for
	// the abandoned shape (no defect target — the override owns D).
	sg = e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("split occurrence must re-enter triage as a fresh suggestion")
	}
	if sg.DefectID != "" || sg.Confidence != "" {
		t.Fatalf("fresh suggestion must be plain (overridden defect untouched by default matcher): %+v", sg)
	}

	// NO RESURRECTION: a new failure of the abandoned shape must NOT
	// attach to D — neither its old fingerprint (unclaimed) nor its
	// override (non-matching) — it aggregates the fresh suggestion.
	e.seedResultFull(t, "r5", "c3", "failed", msg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 1 {
		t.Fatalf("resurrection: abandoned shape re-attached (occurrences = %d, want 1)", got)
	}
	if got := e.count(t, `SELECT occurrences FROM triage_suggestions WHERE state = 'open'`); got != 2 {
		t.Fatalf("abandoned-shape failure must aggregate the fresh suggestion: occurrences = %d, want 2", got)
	}

	// OVERRIDE still claims its shape: a new traceA failure attaches.
	e.seedResultFull(t, "r6", "c4", "failed", msg, traceA)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("override must attach its shape: occurrences = %d, want 2", got)
	}

	// BROADEN: message-only override (trace wildcard) absorbs the open
	// suggestion and future failures without duplicates — and the save
	// REPORTS the absorption (the humans never saw those resolves).
	// THE ABSORB-ATTACH FIX (design A9): the absorbed suggestion's result
	// becomes an occurrence NOW (attachTx + linkCaseTx, the confirm-merge
	// path) — broadening must surface the current runs' failures on the
	// defect, not just drain the Queue.
	// AND THE RE-TRIAGE PASS (fix-defect-runs-parity, the owner's ask):
	// the save kicks the async replay over the project's failures, so
	// r5 — the abandoned-shape failure that only sat in the Queue before —
	// ATTACHES through the broadened pattern too. The world converges to
	// what the matcher would say if every result arrived again today.
	out, err = e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, `boom\s+alpha`, "", "")
	if err != nil {
		t.Fatal(err)
	}
	// THE NO-BACKFILL DEFAULT (add-custom-patterns, the owner's ruling:
	// "usually no backfill on pattern change"): the save no longer kicks
	// the project-wide pass — r5 is the optional convergence's, started
	// EXPLICITLY here (the verb the editor's "re-run re-triage" button
	// still is; the r5 claim below is its work, not the save's).
	if out.RetriageStarted {
		t.Fatalf("the save must not kick the project-wide pass (the no-backfill law): %+v", out.RetriageStarted)
	}
	if _, err := e.svc.StartReTriage(ctx, "human", "p1", d.ID, "rerun"); err != nil {
		t.Fatal(err)
	}
	st := awaitRetriage(t, e.svc, d.ID)
	// THE WORLD, NOT THE COUNTER (fix-suggestion-lifecycle regression
	// round): which pass ATTACHES r5 is a fair race — the confirm's
	// members pass may still be draining when the broaden lands, and
	// its dirty rescan reads the FRESH broadened pattern (r5 unowned,
	// its shape in the widened set) and claims it before the save's own
	// pass runs. Every interleaving converges the same world (r5 on D);
	// only the per-pass counter attribution varies. Assert the world.
	if st.Moved != 0 {
		t.Fatalf("nothing may move (the defect owns its shapes): moved=%d", st.Moved)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 4 {
		t.Fatalf("the broadened world must hold r5 too (r1 seed + r6 override + r3 absorb + r5 pass): occurrences = %d, want 4", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences o JOIN test_results r ON r.id = o.result_id WHERE o.defect_id = ? AND r.id = 'r5'`, d.ID); got != 1 {
		t.Fatalf("r5 must be attached to D through the pass machinery, got %d", got)
	}
	if out.Detached != 0 {
		t.Fatalf("broadened override must detach nothing, got %d", out.Detached)
	}
	if out.Absorbed != 1 {
		t.Fatalf("broadened override must report 1 absorbed suggestion, got %d", out.Absorbed)
	}
	if out.Attached != 1 {
		t.Fatalf("absorbed suggestion must ATTACH its result (the fix), attached %d", out.Attached)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = 'r3'`, d.ID); got != 1 {
		t.Fatalf("absorb-attach: the suggestion's result must be an occurrence, got %d rows", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_links WHERE defect_id = ? AND case_id = 'c2'`, d.ID); got != 1 {
		t.Fatalf("absorb-attach: the suggestion's case must be linked, got %d rows", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); got != 0 {
		t.Fatalf("broadened override must absorb the open suggestion, %d open", got)
	}
	// the pass attached r5 (the Queue-only failure the broadened pattern
	// covers): the defect's universe now holds r1, r3, r5 and r6
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 4 {
		t.Fatalf("re-triage must claim the Queue-only failure: occurrences = %d, want 4", got)
	}
	e.seedResultFull(t, "r7", "c5", "failed", msg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 5 {
		t.Fatalf("broadened override must absorb future failures: occurrences = %d, want 5", got)
	}
	if sg := e.openFingerprintSuggestion(t); sg != nil {
		t.Fatalf("no duplicate suggestion may open for an absorbed shape: %+v", sg)
	}

	// CLEAR: computed fingerprint claims again — and (add-custom-patterns
	// fix 6, the claim release on clear) the pattern's routed occurrences
	// RELEASE and re-resolve through the ladder: the traceA shapes (the
	// defect's own computed fingerprint) re-attach to it at tier 2, the
	// traceB shapes re-enter the queue as message-tier suggestions.
	if _, err := e.svc.ClearPatternOverride(ctx, "human", "p1", d.ID, ""); err != nil {
		t.Fatal(err)
	}
	dd, _, _, _, _, gerr := e.svc.GetDefect(ctx, "p1", d.ID)
	if gerr != nil {
		t.Fatal(gerr)
	}
	if dd.MatchSource != MatchComputed || dd.PatternOverride != nil {
		t.Fatalf("cleared defect must be computed again: %+v", dd)
	}
	// the release kept the defect's OWN shapes (r1, r6 — its computed
	// fingerprint re-claimed them during the re-resolve) and released
	// the pattern-stolen ones (r3, r5, r7 — the traceB shapes, back to
	// suggestions).
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("cleared defect must hold its own computed shapes (r1+r6): occurrences = %d, want 2", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); got != 1 {
		t.Fatalf("the released traceB shapes must re-enter the queue as one aggregated suggestion: %d open", got)
	}
	e.seedResultFull(t, "r8", "c6", "failed", msg, traceA)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 3 {
		t.Fatalf("cleared defect must claim its fingerprint again: occurrences = %d, want 3", got)
	}
	// Clearing is idempotent-rejecting: no override → conflict.
	if _, err := e.svc.ClearPatternOverride(ctx, "human", "p1", d.ID, ""); err == nil {
		t.Fatal("clearing without an override must conflict")
	}
}

// TestMessageTierConfirmRejectsInvalidCandidate: a message-tier
// suggestion can sit in the queue while its candidate defect is voided
// — the human confirm must then 409 instead of attaching to a defect
// that never matches again and muting the case for it (service.go
// candidate state re-check). Fixed/verified candidates stay legal
// (attachTx reopens them); see TestMatchTiers for the happy path.
func TestMessageTierConfirmRejectsInvalidCandidate(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom stale"
	traceA := "at Own.Code.first (code.ts:1)"
	traceB := "at Other.Code.second (other.ts:2)"

	// Defect D from shape A…
	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom stale")

	// …and a message-tier suggestion onto it (same message, different
	// surviving trace).
	e.seedResultFull(t, "r2", "c2", "failed", msg, traceB)
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	if sg == nil || sg.DefectID != d.ID || sg.Confidence != ConfidenceMedium {
		t.Fatalf("expected message-tier suggestion onto D, got %+v", sg)
	}

	// The candidate is voided while the suggestion sits in the queue.
	if _, err := e.svc.Transition(ctx, "human", "p1", d.ID, StateInvalid, ""); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
	if err == nil {
		t.Fatal("confirming onto an invalid candidate must fail")
	}
	var aerr *ingest.APIError
	if !errors.As(err, &aerr) || aerr.Status != 409 {
		t.Fatalf("want 409 conflict, got %v", err)
	}
	// No attach (occurrences unchanged), no mute for the merged case
	// (auto-mute is on in DefaultSettings — a mute row would prove the
	// confirm ran), and the suggestion stays open for a human to re-route.
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 1 {
		t.Fatalf("invalid candidate must not attach: occurrences = %d, want 1", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM mutes WHERE case_id = 'c2'`); got != 0 {
		t.Fatalf("invalid candidate must not mute the case: %d mute rows", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE id = ? AND state = 'open'`, sg.ID); got != 1 {
		t.Fatalf("suggestion must stay open after the rejected confirm")
	}

	// The guard is invalid-only: a FIXED candidate still confirms —
	// attachTx reopens it to known (recurrence semantics), so the merge
	// is not silently blocked by the state re-check.
	msg2 := "boom fixed-candidate"
	traceC := "at Own.Code.third (code.ts:3)"
	traceD := "at Other.Code.fourth (other.ts:4)"
	e.seedResultFull(t, "r3", "c3", "failed", msg2, traceC)
	e.poll(t)
	sg2 := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg2.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d2 := e.defectByTitle(t, "boom fixed-candidate")
	e.seedResultFull(t, "r4", "c4", "failed", msg2, traceD)
	e.poll(t)
	sg2 = e.openFingerprintSuggestion(t)
	if sg2 == nil || sg2.DefectID != d2.ID || sg2.Confidence != ConfidenceMedium {
		t.Fatalf("expected message-tier suggestion onto D2, got %+v", sg2)
	}
	if _, err := e.svc.Transition(ctx, "human", "p1", d2.ID, StateFixed, ""); err != nil {
		t.Fatal(err)
	}
	out, cerr := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg2.ID, "", "", "")
	if cerr != nil {
		t.Fatalf("confirm onto a fixed candidate must succeed (reopen), got %v", cerr)
	}
	if out.DefectID != d2.ID || out.Defect.State != StateKnown {
		t.Fatalf("fixed candidate must reopen to known on confirm: %+v", out.Defect)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 2 {
		t.Fatalf("fixed-candidate merge: occurrences = %d, want 2", got)
	}
}

// override and another computed fingerprint, the override wins — the
// human edit is authoritative.
func TestOverridePrecedenceOnOverlap(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom shared"
	trace := "at Own.Code.first (code.ts:1)"

	// D1 holds the computed fingerprint; D2 overrides onto the same shape.
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, "boom shared")

	// A manual defect with an override claiming the same shape. The
	// save's re-triage pass MOVES the historical occurrence: the override
	// is ordered first, so under the updated matcher r1 belongs to D2 —
	// the replay converges the occurrence links with the matcher's own
	// answer (fix-defect-runs-parity: full-confidence attachments move
	// with audit; the first-match stamp stays frozen by the snapshot
	// law).
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "boom shared (manual)", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d2.ID, `boom\s+shared`, `own\.code\.first`, ""); err != nil {
		t.Fatal(err)
	}
	// the no-backfill law: the SAVE does not kick the convergence pass —
	// the editor's explicit re-run verb does (the machinery is unchanged).
	if _, err := e.svc.StartReTriage(ctx, "human", "p1", d2.ID, "rerun"); err != nil {
		t.Fatal(err)
	}
	st := awaitRetriage(t, e.svc, d2.ID)
	if st.Moved != 1 {
		t.Fatalf("the pass must move the overlapping occurrence (moved=%d): %+v", st.Moved, st)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d1.ID); got != 0 {
		t.Fatalf("the moved occurrence must leave D1: occurrences = %d, want 0", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("the moved occurrence must land on D2: occurrences = %d, want 1", got)
	}
	// the frozen-snapshot law: the stamp keeps its FIRST match (D1)
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE id = 'r1' AND defect_id = ?`, d1.ID); got != 1 {
		t.Fatalf("the first-match stamp must stay frozen on D1, got %d", got)
	}

	// A fresh failure of that shape: override first → D2, not D1.
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 2 {
		t.Fatalf("override must win on overlap: D2 occurrences = %d, want 2", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d1.ID); got != 0 {
		t.Fatalf("computed defect must not also claim: D1 occurrences = %d, want 0", got)
	}
}

// TestSavePatternOverrideValidation pins the input contract.
func TestSavePatternOverrideValidation(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	d, err := e.svc.CreateDefect(ctx, "human", "p1", "any", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, "", "", ""); err == nil {
		t.Fatal("both-empty override must be rejected")
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, "boom(", "", ""); err == nil {
		t.Fatal("invalid regex must be rejected")
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", "nope", "a", "", ""); err == nil {
		t.Fatal("unknown defect must 404")
	}
	// Message-only and trace-only overrides are both legal (wildcards).
	// Each legal save kicks an ASYNC re-triage pass; awaiting it keeps
	// the goroutine inside THIS test's lifetime — the landed battery
	// flaked with SQLITE_BUSY once later envs shared the run (the pass
	// outliving its env is the same race pattern_preview_test.go's
	// awaitRetriage pins: read the CONVERGED world, never race it).
	for _, c := range [][2]string{{`boom`, ""}, {"", `at\s+own`}} {
		if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, c[0], c[1], ""); err != nil {
			t.Fatalf("override %v must be legal: %v", c, err)
		}
		awaitRetriage(t, e.svc, d.ID)
	}
}

// TestB1A04IdenticalFailuresAlwaysAttach — the adversarial mirror of
// the Block 1a defect-count contradiction (fix-b1a-musts B1A-04): the
// demo showed a defect claiming "2 with this defect" while the report
// History carried the byte-identical failure in all 12 runs, with a
// 10x same-title merge candidate sitting in triage. The engine is
// innocent of that shape: a defect created from an occurrence must
// attach EVERY later byte-identical failure (across runs, across
// batches), the occurrence count must reach N+1, and no message-tier
// merge candidate may ever open for the shape it already owns. The
// payload mirrors the demo's real pytest shape (numbers and paths the
// normalizer must tokenize identically every time).
func TestB1A04IdenticalFailuresAlwaysAttach(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	// The demo's firefox x bob shape, verbatim in structure: a short
	// deterministic message over a pytest traceback whose frames carry
	// numbers and source excerpts the normalizer reduces to the same
	// lines on every occurrence.
	msg := "Failed: firefox x bob: session cookie missing for bob on firefox"
	trace := "browser = 'firefox', user = 'bob'\n" +
		"@pytest.mark.parametrize(\n" +
		"    \"user\",\n" +
		"    [\"alice\", \"bob\", \"carol\"],\n" +
		")\n" +
		"test_demo.py:338: Failed\n" +
		"E   Failed: firefox x bob: session cookie missing for bob on firefox"

	// 1. First occurrence → suggestion → confirm → the defect exists.
	e.seedResultFull(t, "r-a1", "c-fxbob", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("the first failure must open a fingerprint suggestion")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "session cookie missing")
	if d.Occurrences != 1 {
		t.Fatalf("defect must start at 1 occurrence, got %d", d.Occurrences)
	}

	// 2. THE ADVERSARIAL PART: eleven more runs of the byte-identical
	// failure (different runs would differ only in ids; the harness
	// shares one testrun, which only makes attaching easier to miss via
	// per-run guards — the shape is what matters). Every single one
	// must attach, the count must climb one by one, and no merge
	// candidate may open at ANY step.
	for i := 0; i < 11; i++ {
		rid := fmt.Sprintf("r-b%02d", i)
		e.seedResultFull(t, rid, "c-fxbob", "failed", msg, trace)
		e.poll(t)
		want := int64(2 + i)
		if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != want {
			t.Fatalf("after identical failure %d: occurrences = %d, want %d (the failure stopped attaching)", i+1, got, want)
		}
		if sg := e.openFingerprintSuggestion(t); sg != nil {
			t.Fatalf("identical failure %d must never open triage, got %+v (defectId=%q confidence=%q)",
				i+1, sg, sg.DefectID, sg.Confidence)
		}
		// identity convergence: the stored fingerprint is exactly what
		// the engine computes for the fresh failure — the invariant the
		// demo drift violated (stored relic vs live formula)
		if got := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND fingerprint = ?`, d.ID,
			Fingerprint(FingerprintConfig{}, "sk-c-fxbob", "failed", msg, trace)); got != 1 {
			t.Fatalf("stored fingerprint diverged from the live formula after failure %d", i+1)
		}
	}

	// 3. The queue holds nothing for the shape and the occurrence rows
	// back the count (12 results, 12 rows — the defect page's per-run
	// strip and the report History must agree).
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); got != 0 {
		t.Fatalf("open suggestions after the walk: %d, want 0", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, d.ID); got != 12 {
		t.Fatalf("occurrence rows = %d, want 12 (the report History and the defect must agree)", got)
	}
}
