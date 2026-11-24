package triage

// ingest_stamp_test.go — the DATA BUG battery (add-defect-view-refactoring
// B1-B3): the REAL ingest service wired to the REAL triage matcher, driven
// through actual batch uploads. Before the fix, a defect confirmed from the
// queue carried exactly one occurrence (its creation sighting) and ZERO
// results ever carried defect_id from live ingest — every later identical
// failure was invisible (demo: 1494 broken results, 1 occurrence).
//
// Laws pinned here (decided per the dispatch, following the codebase's
// existing behavior):
//   - MUTE: occurrences record for muted cases — mutes gate CI verdicts
//     and queue noise, never the defect's history (no mute check exists
//     anywhere on the attach path).
//   - CLOSED (time-aware, review round 2): a FRESH failure matching a
//     fixed/verified defect records its occurrence and REOPENS it (the
//     recurrence must postdate the fix); a REPLAY of an
//     already-recorded occurrence is a NO-OP — no reopen, no re-mute
//     (TestStampNoOpReplayNeverReopens); invalid/dismissed defects
//     never match — their failures fall to suggestions.

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// stampEnv wires the real ingest service to the real triage matcher,
// exactly like the server does (initTriage): AttachDefectMatcher(svc).
type stampEnv struct {
	d        *db.DB
	tri      *Service
	consumer *Consumer
	ing      *ingest.Service
}

func newStampEnv(t *testing.T) *stampEnv {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(t.TempDir(), "stamp.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	settings := DefaultSettings()
	tri := NewService(d, settings)
	ing := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	ing.AttachDefectMatcher(tri)
	return &stampEnv{d: d, tri: tri, consumer: NewConsumer(d, tri, settings), ing: ing}
}

// upload drives one real batch upload carrying one custom result.
func (e *stampEnv) upload(t *testing.T, ref, name, status, message, trace string) {
	t.Helper()
	res, aerr := e.ing.IngestBatch(context.Background(), model.DefaultOrgID, ingest.BatchRequest{
		Project: "p1", ExternalRef: ref, Live: true,
		Files: []ingest.FileInput{allureFile(name, status, message, trace)},
	})
	if aerr != nil {
		t.Fatalf("upload %s: %d %s (%s)", ref, aerr.Status, aerr.Message, aerr.Code)
	}
	_ = res
}

// allureFile builds one allure2 result file with a stable per-name
// historyId/testCaseId (same name → same case across runs — the
// persistent-failure shape) and a fresh uuid per call.
func allureFile(name, status, message, trace string) ingest.FileInput {
	uuid := ids.New()
	return ingest.FileInput{
		Name: name + "-result.json",
		Content: []byte(fmt.Sprintf(`{
  "uuid": %q,
  "historyId": "hist-%s",
  "testCaseId": "tc-%s",
  "name": %q,
  "fullName": "ShopTests.%s",
  "status": %q,
  "stage": "finished",
  "statusDetails": {"message": %q, "trace": %q},
  "start": 1767139202000,
  "stop": 1767139203400,
  "labels": [{"name": "suite", "value": "Shop tests"}],
  "parameters": [], "steps": [], "attachments": []
}`, uuid, name, name, name, name, status, message, trace)),
	}
}

func (e *stampEnv) poll(t *testing.T) {
	t.Helper()
	e.consumer.initCursor(context.Background())
	if err := e.consumer.pollOnce(context.Background()); err != nil {
		t.Fatalf("pollOnce: %v", err)
	}
}

func (e *stampEnv) confirmFirstSuggestion(t *testing.T) *Defect {
	t.Helper()
	sg := e.openSuggestion(t)
	if sg == nil {
		t.Fatal("expected an open fingerprint suggestion")
	}
	if _, err := e.tri.ConfirmSuggestion(context.Background(), "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	return e.defectOf(t, sg.ID)
}

func (e *stampEnv) openSuggestion(t *testing.T) *Suggestion {
	t.Helper()
	items, _, err := e.tri.ListSuggestions(context.Background(), "p1", "open", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) == 0 {
		return nil
	}
	return &items[0]
}

func (e *stampEnv) defectOf(t *testing.T, sgID string) *Defect {
	t.Helper()
	var id string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT COALESCE(defect_id,'') FROM triage_suggestions WHERE id = ?`, sgID).Scan(&id); err != nil || id == "" {
		t.Fatalf("suggestion %s has no defect: %v", sgID, err)
	}
	d, _, _, _, _, err := e.tri.GetDefect(context.Background(), "p1", id)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func (e *stampEnv) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

// TestStampPersistentFailureAcrossRuns — the core bug, verbatim: a
// persistent failure across N runs yields N occurrences and N stamped
// results, stamped IN THE BATCH TRANSACTION (no consumer poll needed).
func TestStampPersistentFailureAcrossRuns(t *testing.T) {
	e := newStampEnv(t)
	msg := "expected 'OK' got 'CARD_DECLINED'"
	trace := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.checkout (shop.spec.ts:42)"

	// Run 1 predates the defect: consumer mints the suggestion, human
	// confirms → defect born with its creation sighting (occurrence 1).
	e.upload(t, "ci#1", "guest can check out", "failed", msg, trace)
	e.poll(t)
	d := e.confirmFirstSuggestion(t)
	if d.Occurrences != 1 {
		t.Fatalf("creation sighting: occurrences = %d, want 1", d.Occurrences)
	}

	// Runs 2..N arrive AFTER the defect exists: every upload must stamp
	// + record its occurrence synchronously — the pre-fix behavior was
	// ZERO stamps, one lonely occurrence forever.
	const n = 6
	for i := 2; i <= n; i++ {
		e.upload(t, fmt.Sprintf("ci#%d", i), "guest can check out", "failed", msg, trace)
		// NO poll: the stamp is part of the insert transaction.
		if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != i {
			t.Fatalf("run %d: occurrences = %d, want %d (stamp must be synchronous)", i, got, i)
		}
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ?`, d.ID); got != n {
		t.Fatalf("stamped results = %d, want %d", got, n)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE status = 'failed'`); got != n {
		t.Fatalf("failed results = %d, want %d", got, n)
	}
	// Every stamped result carries THIS defect's id (not just any).
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ? AND id IN
		(SELECT result_id FROM defect_occurrences WHERE defect_id = ?)`, d.ID, d.ID); got != n {
		t.Fatalf("stamp/occurrence divergence: %d", got)
	}
}

// awaitRetriage waits for the defect's async re-triage pass (the
// broadening kicks one — fix-defect-runs-parity): the assertions read
// the CONVERGED world, never the goroutine's mid-flight state.
func (e *stampEnv) awaitRetriage(t *testing.T, defectID string) *ReTriageStatus {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		st, err := e.tri.ReTriageStatusOf(context.Background(), "p1", defectID)
		if err != nil {
			t.Fatal(err)
		}
		if st.State != ReTriageRunning {
			if st.State == ReTriageFailed {
				t.Fatalf("re-triage pass failed: %s", st.Error)
			}
			return st
		}
		if time.Now().After(deadline) {
			t.Fatal("re-triage pass did not finish in 5s")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestStampPatternBroadenedMidStream — a second shape (same message,
// different surviving trace) stays unstamped until the human broadens
// the defect's pattern; after SavePatternOverride the SAME shape stamps
// via the override tier on live ingest — and the save's re-triage pass
// claims the shape-B failure that had only sat in the Queue (the
// owner's ask #3: "It should add to the new defect").
func TestStampPatternBroadenedMidStream(t *testing.T) {
	e := newStampEnv(t)
	msg := "boom payment gateway timeout"
	traceA := "at Pay.Gateway.first (pay.ts:1)\n    at Shop.checkout (shop.spec.ts:42)"
	traceB := "at Pay.Gateway.second (other.ts:9)\n    at Shop.checkout (shop.spec.ts:42)"

	e.upload(t, "ci#1", "checkout pays", "failed", msg, traceA)
	e.poll(t)
	d := e.confirmFirstSuggestion(t)

	// Shape B before the broadening: message tier — no stamp, no attach
	// (the poll processes the event: the message-tier suggestion onto D
	// mints; the no-backfill world claims it through the ABSORB below).
	e.upload(t, "ci#2", "checkout pays", "failed", msg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id <> ''`); got != 1 {
		t.Fatalf("shape B must NOT stamp before broadening: %d stamped", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 1 {
		t.Fatalf("shape B must not attach pre-broadening: occurrences = %d, want 1", got)
	}

	// Broaden: message-only override (trace wildcard) absorbs the shape.
	// The save's re-triage pass claims the ci#2 failure too (the
	// Queue-only shape-B result the broadened pattern now covers) — the
	// stamp keeps its first-match law (ci#2 stays unstamped: its stamp
	// column was frozen empty... no: an empty stamp is FILLED by the
	// pass's attach — the stamp-once law fills empty columns).
	if _, err := e.tri.SavePatternOverride(context.Background(), "human", "p1", d.ID, `boom payment gateway`, "", ""); err != nil {
		t.Fatalf("broaden: %v", err)
	}
	// THE NO-BACKFILL DEFAULT (add-custom-patterns): the save no longer
	// kicks the project-wide pass. The shape-B failure the broadened
	// pattern covers was sitting in the Queue as an OPEN SUGGESTION —
	// the save's own bounded ABSORB claims it (resolve confirmed +
	// attach), exactly the spec's "a broadening save resolves the open
	// suggestions it covers (a bounded set, never a backfill)". No
	// explicit pass needed here; the world converges synchronously.
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("post-broadening occurrences (with the pass) = %d, want 2 (seed + the claimed shape-B)", got)
	}

	// The same shape now stamps on ingest — through the OVERRIDE tier
	// (the defect's computed fingerprint does not cover traceB).
	for i := 3; i <= 4; i++ {
		e.upload(t, fmt.Sprintf("ci#%d", i), "checkout pays", "failed", msg, traceB)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 4 {
		t.Fatalf("post-broadening attaches: occurrences = %d, want 4 (seed + claimed + 2)", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results r
		JOIN defect_occurrences o ON o.result_id = r.id
		WHERE r.trace LIKE '%Pay.Gateway.second%' AND o.defect_id = ?`, d.ID); got != 3 {
		t.Fatalf("traceB results attached: %d, want 3 (the claimed one + 2 fresh)", got)
	}
}

// TestStampMutedCaseStillRecords — the mute law, pinned: a muted case's
// failures still record occurrences + stamps. Mutes gate CI verdicts
// and queue noise, never the defect's history.
func TestStampMutedCaseStillRecords(t *testing.T) {
	e := newStampEnv(t)
	msg := "flaky spinner never settles"
	trace := "at UI.Spinner.wait (ui.ts:7)"

	e.upload(t, "ci#1", "spinner settles", "failed", msg, trace)
	e.poll(t)
	d := e.confirmFirstSuggestion(t)
	// DefaultSettings auto-mutes the confirmed defect's case (until
	// fixed); make the mute explicit + unexpiring to pin the law.
	if _, err := e.tri.CreateMute(context.Background(), "human", "p1", "known flake", "",
		nil, []string{e.caseOfDefect(t, d.ID)}, d.ID); err != nil {
		t.Fatalf("mute: %v", err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM mutes`); got == 0 {
		t.Fatal("harness: no mute row exists")
	}

	e.upload(t, "ci#2", "spinner settles", "failed", msg, trace)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("muted case must STILL record its occurrence: %d, want 2", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ?`, d.ID); got != 2 {
		t.Fatalf("muted case's result must still be stamped: %d, want 2", got)
	}
}

// caseOfDefect resolves one defect's linked case (harness helper).
func (e *stampEnv) caseOfDefect(t *testing.T, defectID string) string {
	t.Helper()
	var cid string
	if err := e.d.Read.QueryRowContext(context.Background(),
		`SELECT case_id FROM defect_links WHERE defect_id = ? LIMIT 1`, defectID).Scan(&cid); err != nil {
		t.Fatalf("defect %s has no linked case: %v", defectID, err)
	}
	return cid
}

// TestStampConcurrentIngestAndConfirm — the race battery: concurrent
// batch uploads while a suggestion confirm lands. The (defect_id,
// result_id) unique key + ON CONFLICT DO NOTHING must keep occurrences
// deduped; no upload may fail; every failed result ends stamped.
func TestStampConcurrentIngestAndConfirm(t *testing.T) {
	e := newStampEnv(t)
	msg := "concurrent cart overflow"
	trace := "at Cart.add (cart.ts:3)"

	// Seed suggestion open (defect not yet), then race uploads against
	// the confirm — uploads that land BEFORE the confirm must not error
	// (no defect yet → no stamp, the consumer aggregates), uploads after
	// stamp immediately.
	e.upload(t, "ci#seed", "cart add", "failed", msg, trace)
	e.poll(t)
	sg := e.openSuggestion(t)
	if sg == nil {
		t.Fatal("expected open suggestion")
	}

	const uploads = 8
	errs := make(chan error, uploads+1)
	var wg sync.WaitGroup
	wg.Add(uploads + 1)
	go func() {
		defer wg.Done()
		if _, err := e.tri.ConfirmSuggestion(context.Background(), "human", "p1", sg.ID, "", "", ""); err != nil {
			errs <- fmt.Errorf("confirm: %w", err)
		}
	}()
	for i := 0; i < uploads; i++ {
		go func(i int) {
			defer wg.Done()
			res, aerr := e.ing.IngestBatch(context.Background(), model.DefaultOrgID, ingest.BatchRequest{
				Project: "p1", ExternalRef: fmt.Sprintf("ci#race-%d", i), Live: true,
				Files: []ingest.FileInput{allureFile("cart add", "failed", msg, trace)},
			})
			if aerr != nil {
				errs <- fmt.Errorf("upload %d: %d %s", i, aerr.Status, aerr.Message)
				return
			}
			_ = res
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}

	// Let the consumer drain whatever raced the confirm (uploads that
	// landed pre-defect minted suggestions the consumer must aggregate).
	e.poll(t)
	d := e.defectOf(t, sg.ID)

	// No duplicate occurrences, ever.
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, d.ID); got != e.count(t,
		`SELECT COUNT(DISTINCT result_id) FROM defect_occurrences WHERE defect_id = ?`, d.ID) {
		t.Fatal("duplicate (defect_id, result_id) occurrence rows survived the race")
	}
	// Every failed result of the shape is stamped + an occurrence: 1
	// seed + 8 raced uploads.
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE status = 'failed'`); got != uploads+1 {
		t.Fatalf("failed results = %d, want %d", got, uploads+1)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ?`, d.ID); got != uploads+1 {
		t.Fatalf("stamped results = %d, want %d (consumer must catch every raced miss)", got, uploads+1)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != uploads+1 {
		t.Fatalf("defect counter = %d, want %d", got, uploads+1)
	}
}

// TestStampClosedDefects — the closed-defect law, pinned: fixed (and
// verified) defects match, record their occurrence, and REOPEN (the
// recurrence signal); invalid defects never match (the failure falls to
// a suggestion for a human).
func TestStampClosedDefects(t *testing.T) {
	e := newStampEnv(t)

	// Fixed defect: recurrence reopens.
	msgFix := "payment declined again"
	traceFix := "at Pay.Decline (pay.ts:11)"
	e.upload(t, "ci#1", "pay works", "failed", msgFix, traceFix)
	e.poll(t)
	dFix := e.confirmFirstSuggestion(t)
	if _, err := e.tri.Transition(context.Background(), "human", "p1", dFix.ID, StateFixed, ""); err != nil {
		t.Fatalf("fix: %v", err)
	}
	e.upload(t, "ci#2", "pay works", "failed", msgFix, traceFix)
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, dFix.ID); got != 2 {
		t.Fatalf("fixed defect must record the recurrence: %d, want 2", got)
	}
	if state := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'known'`, dFix.ID); state != 1 {
		t.Fatal("recurrence must reopen the fixed defect to known")
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ?`, dFix.ID); got != 2 {
		t.Fatalf("recurrence result must be stamped: %d, want 2", got)
	}

	// Invalid defect: never matches — no stamp, no occurrence; the
	// failure re-enters triage as a suggestion.
	msgInv := "voided shape failure"
	traceInv := "at Void.Shape (void.ts:1)"
	e.upload(t, "ci#3", "void shape", "failed", msgInv, traceInv)
	e.poll(t)
	dInv := e.confirmFirstSuggestion(t)
	if _, err := e.tri.Transition(context.Background(), "human", "p1", dInv.ID, StateInvalid, ""); err != nil {
		t.Fatalf("invalidate: %v", err)
	}
	e.upload(t, "ci#4", "void shape", "failed", msgInv, traceInv)
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, dInv.ID); got != 1 {
		t.Fatalf("invalid defect must not gain occurrences: %d, want 1", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ?`, dInv.ID); got != 1 {
		t.Fatalf("only the creation sighting may be stamped: %d, want 1", got)
	}
	e.poll(t)
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); got != 1 {
		t.Fatalf("invalid-defect failure must fall to a suggestion: %d open", got)
	}
}

// TestStampNoOpReplayNeverReopens — the reopen-on-no-op regression
// (review round 2, BLOCKING): the consumer re-runs a result the ingest
// stamp ALREADY recorded while the defect sits FIXED (the e2e's exact
// interleave: regression upload → re-fix → consumer catches up). The
// occurrence insert conflicts (wrote=false) — a replay is history, not
// a recurrence: no reopen, no policy re-mute, or a stale regression
// result re-opens the fixed defect forever and blocks auto-verify.
func TestStampNoOpReplayNeverReopens(t *testing.T) {
	e := newStampEnv(t)
	msg := "replay must not reopen"
	trace := "at Replay.Tx (replay.ts:1)"

	e.upload(t, "ci#1", "replay case", "failed", msg, trace)
	e.poll(t)
	d := e.confirmFirstSuggestion(t)

	// Live recurrence while known: stamped synchronously in the batch
	// transaction (occurrence 2) — its consumer event is still pending.
	e.upload(t, "ci#2", "replay case", "failed", msg, trace)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("live recurrence: occurrences = %d, want 2", got)
	}

	// Fix — mutes lift. Then the consumer replays ci#2's event against
	// the now-FIXED defect: the occurrence already exists, so the whole
	// recurrence block must stay silent.
	if _, err := e.tri.Transition(context.Background(), "human", "p1", d.ID, StateFixed, ""); err != nil {
		t.Fatalf("fix: %v", err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM mutes`); got != 0 {
		t.Fatalf("harness: fixed must lift the defect mutes, got %d", got)
	}
	e.poll(t)
	e.poll(t) // a second replay must stay a no-op too

	if state := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'fixed'`, d.ID); state != 1 {
		t.Fatal("a no-op replay must NOT reopen the fixed defect")
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("no-op replay must not change counters: %d, want 2", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM mutes`); got != 0 {
		t.Fatalf("no-op replay must not re-mute: %d mutes", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ?`, d.ID); got != 2 {
		t.Fatalf("stamps must survive the replay: %d, want 2", got)
	}

	// The gate must not over-fire: a FRESH failure postdating the fix is
	// a genuine recurrence — it still reopens synchronously on ingest.
	e.upload(t, "ci#3", "replay case", "failed", msg, trace)
	if state := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'known'`, d.ID); state != 1 {
		t.Fatal("a fresh post-fix occurrence must reopen the defect")
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 3 {
		t.Fatalf("fresh recurrence: occurrences = %d, want 3", got)
	}
}

// TestBackfillMaterializesHistoryAndIsIdempotent — the demo bug, replay:
// many historical failures and a defect born AFTER them (a manual
// triage decision — no suggestion confirm, hence NO async members pass
// racing the backfill); the bounded backfill materializes the full
// history; a re-run attaches nothing and changes no counters.
//
// THE DETERMINISM FIX (add-fingerprint-types post-delivery round): the
// old shape confirmed a SUGGESTION, kicking the async members pass —
// which owns exactly this job (attach the N-1 historical members) —
// and the test then raced it inside BackfillOccurrences: whoever
// attached first won, the report count was timing (flaky at HEAD, 2/5
// runs; the typed world's wider write windows surfaced it). The
// manual-create variant keeps the original demo story (a defect
// without its history) with zero async machinery; the lane's own
// members-pass coverage lives in the lifecycle suite's await-based
// tests.
func TestBackfillMaterializesHistoryAndIsIdempotent(t *testing.T) {
	e := newStampEnv(t)
	ctx := context.Background()
	msg := "historical gateway meltdown"
	trace := "at Hist.Gateway (hist.ts:5)"

	// Historical results seeded directly on the data plane (the demo's
	// pre-defect ingests — no defect existed, nothing stamped).
	const history = 7
	now := time.Now().UnixMilli()
	stmts := []struct {
		q  string
		as []any
	}{
		{`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l1', 'p1', ?)`, []any{now}},
		{`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		  VALUES ('c1', 'p1', 'sk-c1', 'history-id', 'ShopTests.hist', 'hist', ?)`, []any{now}},
	}
	for _, s := range stmts {
		if _, err := e.d.Write.ExecContext(ctx, s.q, s.as...); err != nil {
			t.Fatalf("seed %q: %v", s.q, err)
		}
	}
	for i := 0; i < history; i++ {
		rid := fmt.Sprintf("hist-%d", i)
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
			  message, trace, created_at) VALUES (abs(random()), ?, 'l1', 'p1', 'c1', ?, ?, 'failed', ?, ?, ?)`,
			rid, rid+".json", i+1, msg, trace, now-int64(history-i)); err != nil {
			t.Fatalf("seed result %s: %v", rid, err)
		}
	}

	// The defect is born by MANUAL triage AFTER the history (zero
	// sightings — everything historical unlinked): its stored
	// fingerprint is the shape's top-typed hash (the default matching
	// type), matching nothing until the backfill walks the history.
	cfg := e.tri.fpCfgFor(ctx, e.d.Read, "p1")
	stableKey := "" // the unscoped top hash never keys on it
	fp := FingerprintOfType(cfg, nil, FPTypeTop, stableKey, "failed", msg, trace)
	d, aerr := e.tri.CreateDefect(ctx, "user:t", "p1", msg, "product", fp, nil, nil, "")
	if aerr != nil {
		t.Fatalf("create defect: %v", aerr)
	}
	if d.Occurrences != 0 {
		t.Fatalf("harness: the manual defect must start at zero sightings, got %d", d.Occurrences)
	}

	// Backfill: the full history materializes.
	rep, err := e.tri.BackfillOccurrences(ctx, "p1", 3)
	if err != nil {
		t.Fatalf("backfill: %v", err)
	}
	if rep.Scanned != history || rep.Attached != history {
		t.Fatalf("backfill report: scanned %d attached %d, want %d/%d", rep.Scanned, rep.Attached, history, history)
	}
	if rep.Chunks != 3 {
		t.Fatalf("chunked scan must take 3 chunks of 3 (7 rows), got %d", rep.Chunks)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != history {
		t.Fatalf("post-backfill occurrences = %d, want %d", got, history)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ?`, d.ID); got != history {
		t.Fatalf("post-backfill stamps = %d, want %d", got, history)
	}

	// Idempotent re-run: nothing attaches, nothing changes.
	rep2, err := e.tri.BackfillOccurrences(ctx, "p1", 0)
	if err != nil {
		t.Fatalf("backfill re-run: %v", err)
	}
	if rep2.Attached != 0 {
		t.Fatalf("re-run must attach nothing, got %d", rep2.Attached)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != history {
		t.Fatalf("re-run must not change counters: %d, want %d", got, history)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences`); got != history {
		t.Fatalf("re-run must not duplicate occurrences: %d, want %d", got, history)
	}

	// Occurrence times are the RESULT's times, never the backfill's
	// clock (review round 2, timestamps): first/last-seen and timelines
	// must not bend to whenever the replay happened to run.
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences o
		JOIN test_results r ON r.id = o.result_id
		WHERE o.defect_id = ? AND o.created_at = r.created_at`, d.ID); got != history {
		t.Fatalf("occurrence times must equal their result times: %d/%d", got, history)
	}
	var lastOcc, maxOcc int64
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT MAX(created_at) FROM defect_occurrences WHERE defect_id = ?`, d.ID).Scan(&maxOcc); err != nil {
		t.Fatal(err)
	}
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(last_occurrence_at,0) FROM defects WHERE id = ?`, d.ID).Scan(&lastOcc); err != nil {
		t.Fatal(err)
	}
	if lastOcc != maxOcc {
		t.Fatalf("last_occurrence_at = %d, want the newest occurrence %d", lastOcc, maxOcc)
	}

	// The fixed-defect case (review round 2, the backfill law): a
	// pre-fix failure materializing on a FIXED defect is HISTORY. It
	// must never flip the state back to known (the state never
	// regresses from backfill), and the backfilled row must not drag
	// last_occurrence_at below the current last-seen.
	// the manual defect is born NEW; the fixed-defect edges need the
	// known stepping stone first (the machine: new -> known -> fixed).
	if _, err := e.tri.Transition(ctx, "human", "p1", d.ID, StateKnown, ""); err != nil {
		t.Fatalf("known: %v", err)
	}
	if _, err := e.tri.Transition(ctx, "human", "p1", d.ID, StateFixed, ""); err != nil {
		t.Fatalf("fix: %v", err)
	}
	var fixedAt int64
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(fixed_at,0) FROM defects WHERE id = ?`, d.ID).Scan(&fixedAt); err != nil || fixedAt == 0 {
		t.Fatalf("harness: fixed_at missing (%v)", err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  message, trace, stable_key, created_at) VALUES (abs(random()), 'hist-prefix', 'l1', 'p1', 'c1', ?, ?, 'failed', ?, ?, ?, ?)`,
		"hist-prefix.json", history+1, msg, trace, stableKey, fixedAt-3_600_000); err != nil {
		t.Fatalf("seed pre-fix result: %v", err)
	}
	rep3, err := e.tri.BackfillOccurrences(ctx, "p1", 0)
	if err != nil {
		t.Fatalf("backfill pre-fix: %v", err)
	}
	if rep3.Attached != 1 {
		t.Fatalf("pre-fix history must still materialize: attached %d, want 1", rep3.Attached)
	}
	if state := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'fixed'`, d.ID); state != 1 {
		t.Fatal("pre-fix history must NOT reopen the fixed defect (the state never regresses from backfill)")
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != history+1 {
		t.Fatalf("pre-fix history must still count: %d, want %d", got, history+1)
	}
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(last_occurrence_at,0) FROM defects WHERE id = ?`, d.ID).Scan(&lastOcc); err != nil {
		t.Fatal(err)
	}
	if lastOcc != maxOcc {
		t.Fatalf("backfill dragged last_occurrence_at back to the pre-fix row: %d, want %d", lastOcc, maxOcc)
	}

	// The other edge, pinned while here: a matching failure that
	// POSTDATES the fix is a genuine recurrence even when the backfill
	// discovers it late — it reopens, exactly what live ingest would
	// have done had the stamp been wired when the result arrived.
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
		  message, trace, stable_key, created_at) VALUES (abs(random()), 'hist-postfix', 'l1', 'p1', 'c1', ?, ?, 'failed', ?, ?, ?, ?)`,
		"hist-postfix.json", history+2, msg, trace, stableKey, fixedAt+3_600_000); err != nil {
		t.Fatalf("seed post-fix result: %v", err)
	}
	rep4, err := e.tri.BackfillOccurrences(ctx, "p1", 0)
	if err != nil {
		t.Fatalf("backfill post-fix: %v", err)
	}
	if rep4.Attached != 1 {
		t.Fatalf("post-fix failure must materialize: attached %d, want 1", rep4.Attached)
	}
	if state := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND state = 'known'`, d.ID); state != 1 {
		t.Fatal("a post-fix failure discovered by the backfill must reopen the defect")
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != history+2 {
		t.Fatalf("post-fix attach: occurrences = %d, want %d", got, history+2)
	}
}
