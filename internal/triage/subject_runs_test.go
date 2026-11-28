package triage

// subject_runs_test.go — the ONE runs surface's wire (openspec
// fix-defect-runs-parity): the suggestion's runs scope must serve the
// SAME universe walk the confirmed defect's Test runs tab reads
// (matched/ran/passed derivations, the retry law, the run-properties
// fold, keyset paging), and the re-triage pass must converge the
// occurrence links with the updated matcher — moves with audit,
// unaffected results untouched, idempotent re-runs, the frozen-snapshot
// law intact.

import (
	"context"
	"testing"
)

// runsRowOf finds one row by result id (fail: missing).
func runsRowOf(t *testing.T, page *OccurrencePage, resultID string) *OccurrenceView {
	t.Helper()
	for i := range page.Items {
		if page.Items[i].ResultID == resultID {
			return &page.Items[i]
		}
	}
	t.Fatalf("result %s not on the page (rows: %d)", resultID, len(page.Items))
	return nil
}

// TestSubjectSuggestionRunsFingerprint: the fingerprint suggestion's
// runs universe — the case set is the cases its shape lives in (the
// near-miss case never joins), rows carry the honest match states
// (matched / ran across runs, passed), the run properties fold rides
// every row of a run, the retry law lists attempts with their own
// match flags, and keyset paging walks the same order.
func TestSubjectSuggestionRunsFingerprint(t *testing.T) {
	e := newSVEnv(t)
	ctx := context.Background()
	msg := "SYNC_ERROR: replication lag"
	traceA := "at Sync.Pull (sync.py:11)\nat Core.Boot (core.py:2)"
	traceB := "at Sync.Pull (sync.py:11)\nat Other.Place (misc.py:9)"

	// l1: the shape on c1 (+ a retried first attempt), a passed run of
	// c1, and the near-miss shape on c2 (same message_key, different
	// fingerprint — its case never joins the universe).
	e.seed(t, "p1", "l1", "r1a", "c1", "failed", msg, traceA)
	e.seed(t, "p1", "l1", "r1", "c1", "failed", msg, traceA)
	e.seed(t, "p1", "l1", "r2", "c1", "passed", "", "")
	e.seed(t, "p1", "l1", "r3", "c2", "failed", msg, traceB)
	// l2: the shape again on c1.
	e.seed(t, "p1", "l2", "r4", "c1", "failed", msg, traceA)
	// l3: c1 fails with an UNRELATED message (ran without a match).
	e.seed(t, "p1", "l3", "r6", "c1", "failed", "OTHER: nope", "at X.Y (x.py:1)")
	e.poll(t)

	// r1 is the latest attempt of (c1, l1): r1a and r2 retire below —
	// r2 (a passed attempt of the SAME pair) rides the attempt list.
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE test_results SET is_latest = 0, seq = 1 WHERE id = 'r1a'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE test_results SET is_latest = 0, seq = 0 WHERE id = 'r2'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE test_results SET seq = 2 WHERE id = 'r1'`); err != nil {
		t.Fatal(err)
	}
	// l2 carries public properties (the header fold's source).
	for k, v := range map[string]string{"env": "prod", "branch": "main"} {
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('l2', ?, ?, 'file')`,
			k, v); err != nil {
			t.Fatal(err)
		}
	}

	sg := e.openSuggestion(t, "p1", "SYNC_ERROR", "Sync.Pull")
	page, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	// The universe: c1's latest attempt in every run that executed it —
	// matched (l1, l2), ran (l3). c2 never joins (no exact match ever).
	if page.Total != 3 || len(page.Items) != 3 {
		t.Fatalf("universe = %d rows (total %d), want 3/3: %+v", len(page.Items), page.Total, page.Items)
	}
	states := map[string]string{}
	for _, v := range page.Items {
		states[v.ResultID] = v.MatchState
	}
	if states["r1"] != MatchStateMatched || states["r4"] != MatchStateMatched || states["r6"] != MatchStateRan {
		t.Fatalf("match states = %v, want r1/r4 matched and r6 ran", states)
	}
	if states["r2"] != "" || states["r3"] != "" {
		t.Fatalf("r2 (superseded attempt) and r3 (near-miss case) must be absent: %v", states)
	}
	// The retry law: r1's row carries the attempt set, latest last — the
	// earlier failed attempt flagged matched, the passed one not.
	r1 := runsRowOf(t, page, "r1")
	if r1.Retries != 2 || len(r1.Attempts) != 3 {
		t.Fatalf("r1 retries = %d attempts = %d, want 2/3", r1.Retries, len(r1.Attempts))
	}
	if r1.Attempts[0].ResultID != "r2" || r1.Attempts[0].Matched {
		t.Fatalf("the earliest attempt is the passed one, unflagged: %+v", r1.Attempts[0])
	}
	if !r1.Attempts[1].Matched || !r1.Attempts[2].Matched || r1.Attempts[2].ResultID != "r1" {
		t.Fatalf("the failed attempts must be matched, latest last: %+v", r1.Attempts)
	}
	// The properties fold: every row of l2 carries l2's public props.
	r4 := runsRowOf(t, page, "r4")
	if r4.RunProperties == nil || r4.RunProperties["env"] != "prod" || r4.RunProperties["branch"] != "main" {
		t.Fatalf("l2 rows must carry the run's public properties, got %+v", r4.RunProperties)
	}
	if r4.Branch != "main" {
		t.Fatalf("the branch column must ride the branch property, got %q", r4.Branch)
	}
	// The differs mark stays off (a suggestion has no first-occurrence
	// anchor — the flat feed's own law, kept on the runs scope).
	if r1.BodyDiffers || r4.BodyDiffers {
		t.Fatal("bodyDiffers must stay false on the suggestion's runs feed")
	}

	// Keyset paging: one row per page walks the same order, the final
	// page advertises no next.
	p1, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", "", 1)
	if err != nil || len(p1.Items) != 1 || p1.Cursor == "" {
		t.Fatalf("page 1: err=%v rows=%d cursor=%q", err, len(p1.Items), p1.Cursor)
	}
	p2, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", p1.Cursor, 1)
	if err != nil || len(p2.Items) != 1 || p2.Cursor == "" {
		t.Fatalf("page 2: err=%v rows=%d cursor=%q", err, len(p2.Items), p2.Cursor)
	}
	p3, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", p2.Cursor, 1)
	if err != nil || len(p3.Items) != 1 || p3.Cursor != "" {
		t.Fatalf("page 3 must be final: err=%v rows=%d cursor=%q", err, len(p3.Items), p3.Cursor)
	}
	// A cursor from another walk refuses (the fingerprint law).
	if _, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", p2.Cursor+"x", 1); err == nil {
		t.Fatal("a mangled cursor must refuse")
	}
}

// TestSubjectSuggestionRunsScopeAndVerify: the scope-kind suggestion's
// universe is the scoped case's runs — every failure is a match (its
// feed IS the case's failures), passes derive honestly; a verify-kind
// row serves the honest empty feed.
func TestSubjectSuggestionRunsScopeAndVerify(t *testing.T) {
	e := newSVEnv(t)
	ctx := context.Background()
	msg := "SCOPE_CASE: flaky checkout"
	trace := "at Shop.Checkout (shop.py:4)"

	e.seed(t, "p1", "l1", "r1", "c1", "failed", msg, trace)
	e.seed(t, "p1", "l1", "r2", "c2", "failed", "UNRELATED", "at X (x.py:1)")
	e.seed(t, "p1", "l2", "r3", "c1", "passed", "", "")
	e.poll(t)

	// A scope-kind suggestion row, minted through the matcher's own
	// path (seed → poll → plain suggestion) with its kind flipped to
	// scope — the sibling flat-feed test's own trick: the runs wire only
	// reads kind + case, and the mint path is the knobs suite's subject.
	sg := e.openSuggestion(t, "p1", "SCOPE_CASE", "Shop.Checkout")
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE triage_suggestions SET kind = 'scope' WHERE id = ?`, sg.ID); err != nil {
		t.Fatal(err)
	}
	page, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	// c1's latest attempts: r1 failed (matched — a scope suggestion's
	// feed IS the case's failures), r3 passed. c2 never joins.
	if page.Total != 2 || len(page.Items) != 2 {
		t.Fatalf("scope universe = %d rows (total %d), want 2/2", len(page.Items), page.Total)
	}
	states := map[string]string{}
	for _, v := range page.Items {
		states[v.ResultID] = v.MatchState
	}
	if states["r1"] != MatchStateMatched || states["r3"] != MatchStatePassed {
		t.Fatalf("scope states = %v, want r1 matched r3 passed", states)
	}

	// verify-kind: no result set is its subject — the honest empty feed
	// (the same flip; sibling flat-feed test's trick).
	if _, err := e.d.Write.ExecContext(ctx,
		`UPDATE triage_suggestions SET kind = 'verify' WHERE id = ?`, sg.ID); err != nil {
		t.Fatal(err)
	}
	vpage, err := e.svc.ListSuggestionOccurrences(ctx, "p1", sg.ID, "runs", "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(vpage.Items) != 0 || vpage.Total != 0 {
		t.Fatalf("verify-kind runs feed must be empty, got %d rows", len(vpage.Items))
	}
}

// TestRetriagePassConvergesAndIsIdempotent: the re-triage spec
// (tasks.md task 4) — a pattern edit replays the project's failures
// through the updated matcher: every occurrence the override now
// claims first MOVES (with the frozen first-match stamp kept), the
// failure no defect holds but the pattern covers ATTACHES (with its
// suggestion resolved), the failure nothing claims stays untouched,
// and a manual re-run is a no-op (idempotent through the wrote-gates).
func TestRetriagePassConvergesAndIsIdempotent(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msgShared := "PAYMENT_GATEWAY_TIMEOUT after 30s"
	msgOther := "UI_RENDER_GLITCH on dashboard"
	msgNone := "COSMIC_RAY bit flip"
	traceShared := "at Pay.Gateway (pay.py:3)\nat Pay.Retry (pay.py:9)"
	traceOther := "at Ui.Render (ui.py:8)"
	// the stray shape: the SAME message line, a different surviving trace
	// — its own fingerprint, the message tier's exact pair
	traceStray := "at Pay.Gateway (pay.py:3)\nat Stray.Path (stray.py:7)"
	traceNone := "at Nowhere.Deep (void.py:1)"

	// D1 (computed) holds the shared shape — r1 attached at ingest and
	// r3 (the same shape again) re-attached as a recurrence; D3 holds
	// the unrelated shape (r2).
	e.seedResultFull(t, "r1", "c1", "failed", msgShared, traceShared)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, "PAYMENT_GATEWAY_TIMEOUT")
	e.seedResultFull(t, "r2", "c2", "failed", msgOther, traceOther)
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d3 := e.defectByTitle(t, "UI_RENDER_GLITCH")
	e.seedResultFull(t, "r3", "c3", "failed", msgShared, traceShared)
	e.poll(t) // same shape: a recurrence of D1, already attached
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d1.ID); got != 2 {
		t.Fatalf("setup: D1 must hold r1+r3, got %d", got)
	}
	// r4: the stray shape — the same message line as D1's shape, a
	// different surviving trace. No defect holds its fingerprint; the
	// message tier suggests a merge onto D1 (aimed elsewhere, so the
	// save's absorb must leave it for the pass — the ownership law).
	e.seedResultFull(t, "r4", "c4", "failed", msgShared, traceStray)
	e.poll(t)
	if sg := e.openFingerprintSuggestion(t); sg == nil || sg.DefectID != d1.ID || sg.Confidence != ConfidenceMedium {
		t.Fatalf("setup: r4 must sit as a message-tier suggestion onto D1: %+v", sg)
	}
	// r5: nothing claims it — the unaffected failure.
	e.seedResultFull(t, "r5", "c5", "failed", msgNone, traceNone)
	e.poll(t)

	// D2: the defect whose human pattern edit triggers the pass — its
	// message-only override claims the whole PAYMENT_GATEWAY +
	// UI_RENDER family, D1's and D3's shapes included.
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "gateway + glitch (manual)", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	out, err := e.svc.SavePatternOverride(ctx, "human", "p1", d2.ID, `(?i)(payment_gateway|ui_render)`, "", "")
	if err != nil {
		t.Fatal(err)
	}
	// THE NO-BACKFILL DEFAULT (add-custom-patterns): the save kicks
	// nothing — the convergence pass starts explicitly (the verb the
	// editor's re-run button is).
	if out.RetriageStarted {
		t.Fatal("the save must NOT kick the project-wide pass (the no-backfill law)")
	}
	if _, err := e.svc.StartReTriage(ctx, "human", "p1", d2.ID, "rerun"); err != nil {
		t.Fatal(err)
	}
	st := awaitRetriage(t, e.svc, d2.ID)
	// r1, r2, r3 MOVE (every occurrence the override claims first), r4
	// ATTACHES (the failure no defect held, now covered — its aimed-at-
	// another-defect suggestion resolves with it), r5 is skipped.
	if st.Moved != 3 || st.Attached != 1 {
		t.Fatalf("pass must move r1-r3 and attach r4: %+v", st)
	}
	if st.Total != 5 || st.Scanned != 5 {
		t.Fatalf("pass scope = %d/%d, want 5/5", st.Scanned, st.Total)
	}
	for _, rid := range []string{"r1", "r2", "r3", "r4"} {
		if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = ?`, d2.ID, rid); got != 1 {
			t.Fatalf("%s must now be an occurrence of D2, got %d rows", rid, got)
		}
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d1.ID); got != 0 {
		t.Fatalf("D1's counter must recount to 0, got %d", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d3.ID); got != 0 {
		t.Fatalf("D3's counter must recount to 0, got %d", got)
	}
	// r5 stays untouched: no occurrence row, its plain suggestion open.
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r5'`); got != 0 {
		t.Fatalf("the unaffected failure must stay unattached, got %d rows", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE result_id = 'r5' AND state = 'open'`); got != 1 {
		t.Fatalf("the unaffected failure's suggestion must stay open, got %d", got)
	}
	// The frozen-snapshot law: first-match stamps never rewrite.
	if got := e.count(t, `SELECT COUNT(*) FROM test_results WHERE id = 'r1' AND defect_id = ?`, d1.ID); got != 1 {
		t.Fatalf("r1's first-match stamp must stay frozen on D1, got %d", got)
	}
	// r4's message-tier suggestion resolved (the failure now has a
	// defect); the only open suggestion left is r5's.
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE project_id = 'p1' AND kind = 'fingerprint' AND state = 'open'`); got != 1 {
		t.Fatalf("the pass must resolve the covered suggestion, %d open", got)
	}

	// Idempotent re-run (the manual verb): nothing moves, nothing
	// attaches, every counter stays put.
	st2, err := e.svc.StartReTriage(ctx, "human", "p1", d2.ID, "rerun")
	if err != nil {
		t.Fatal(err)
	}
	if st2.State != ReTriageRunning && st2.State != ReTriageDone {
		t.Fatalf("re-run must start, got %s", st2.State)
	}
	st2 = awaitRetriage(t, e.svc, d2.ID)
	if st2.Moved != 0 || st2.Attached != 0 {
		t.Fatalf("re-run must be a no-op through the wrote-gates: %+v", st2)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 4 {
		t.Fatalf("D2 must hold r1-r4 exactly once each, got %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences`); got != 4 {
		t.Fatalf("the project must hold exactly 4 occurrence rows (r1-r4), got %d", got)
	}
}

// TestRetriageKeepsFixedStatesFrozen: the snapshot law on state — an
// occurrence that PREDATES the target's fix moves as history and never
// regresses the state machine (the backfill's time-aware recurrence,
// reused verbatim).
func TestRetriageKeepsFixedStatesFrozen(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "OLD_SHAPE: legacy bug"
	trace := "at Old.Code (old.py:1)"

	// D_fixed holds the shape, then closes as fixed.
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	dOld := e.defectByTitle(t, "OLD_SHAPE")
	if _, err := e.svc.Transition(ctx, "human", "p1", dOld.ID, "fixed", ""); err != nil {
		t.Fatal(err)
	}

	// D_new (already FIXED) broadens onto the shape: r1 predates the fix
	// (seeded before D_new was fixed) — the move must not reopen D_new.
	dNew, err := e.svc.CreateDefect(ctx, "human", "p1", "new holder (manual)", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Transition(ctx, "human", "p1", dNew.ID, "known", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Transition(ctx, "human", "p1", dNew.ID, "fixed", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", dNew.ID, `old_shape`, "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.StartReTriage(ctx, "human", "p1", dNew.ID, "rerun"); err != nil {
		t.Fatal(err)
	}
	st := awaitRetriage(t, e.svc, dNew.ID)
	if st.Moved != 1 {
		t.Fatalf("the old occurrence must move to the fixed defect: %+v", st)
	}
	dd, _, _, _, _, err := e.svc.GetDefect(ctx, "p1", dNew.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dd.State != StateFixed {
		t.Fatalf("an occurrence predating the fix must not reopen it, state = %s", dd.State)
	}
}
