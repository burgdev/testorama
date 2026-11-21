package triage

// lifecycle_codereview_test.go — the code-review fix round's gates
// (openspec fix-suggestion-lifecycle): each test is one of the
// reviewer's REPRODUCED shapes, written red-first against the broken
// behavior it catalogued:
//
//	must-fix 1: the recompute ignored dismissed rows (a re-key onto a
//	            dismissed row's hash wedged the unique index forever;
//	            every retry failed; silently, dismissed rows stranded
//	            on dead hashes and the next failure minted fresh)
//	must-fix 2: every pattern save released every claim and detached
//	            every asserted occurrence (the detach set was "anything
//	            the new regex misses", which is ALWAYS the claimed set)
//	must-fix 3: a non-broadened merge claimed only the source's OWN
//	            fingerprint, so the source's other pinned shapes minted
//	            strays on their next failure
//	must-fix 5: twenty single confirms queued twenty whole-project
//	            scans; the lane now merges attach-only kicks into one

import (
	"context"
	"fmt"
	"testing"
)

// TestRecomputeFoldKeepsDismissal: the reviewer's exact repro. The
// fold must SUCCEED (no unique-constraint wedge), the merged row must
// STAY dismissed (the human's word outlives the recompute) with the
// folded count in the quiet ledger, and the sticky dismiss must hold
// on the next failure.
func TestRecomputeFoldKeepsDismissal(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msg := "boom fold dismissal"
	trace := "at Fold.Code.first (f.ts:1)"

	// B opens under the case-scoped formula (case c1).
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if sgB == nil {
		t.Fatal("case-scoped: no suggestion minted")
	}

	// The flip: unscoped. A NEW failure in c2 mints A on the unscoped
	// hash (different from B's scoped hash).
	unscoped := DefaultSettings().Fingerprint
	unscoped.CaseScoped = false
	e.svc.cfg.Fingerprint = unscoped
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("expected A + B open, got %d (%v)", len(items), err)
	}
	var sgA *Suggestion
	for i := range items {
		if items[i].ID != sgB.ID {
			sgA = &items[i]
		}
	}
	if sgA == nil {
		t.Fatal("row A not found")
	}

	// The human dismisses A (indefinite).
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sgA.ID, "not a defect", DismissOptions{}); err != nil {
		t.Fatal(err)
	}

	// The recompute: B re-keys onto A's unscoped hash. Before the fix
	// this hit the unique index (dismissed rows were invisible to the
	// pass) and every retry failed.
	rep, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatalf("the recompute must not wedge on a dismissed row: %v", err)
	}
	if rep.SuggestionsFolded != 1 {
		t.Fatalf("expected the open/dismissed collision to fold, report %+v", rep)
	}

	// One LIVE row on the unscoped hash, DISMISSED (the dismissal wins),
	// carrying both counts and the folded quiet ledger. The tombstone
	// stays behind in 'all'; live = open | dismissed.
	var liveRows int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM triage_suggestions WHERE kind='fingerprint' AND state IN ('open','dismissed')`).
		Scan(&liveRows); err != nil {
		t.Fatal(err)
	}
	if liveRows != 1 {
		t.Fatalf("expected ONE live row post-fold, got %d", liveRows)
	}
	live, _, err := e.svc.ListSuggestions(ctx, "p1", "all", "fingerprint", "", 10, 0)
	if err != nil || len(live) != 2 {
		t.Fatalf("the 'all' feed must hold exactly the survivor + the tombstone, got %d (%v)", len(live), err)
	}
	var got *Suggestion
	for i := range live {
		if live[i].State != SuggAbsorbed {
			got = &live[i]
		}
	}
	if got == nil {
		t.Fatal("no live row found")
	}
	if got.State != SuggDismissed {
		t.Fatalf("the human's dismissal must survive the fold, state=%s", got.State)
	}
	if got.Occurrences != 2 {
		t.Fatalf("the fold sums occurrences: %d, want 2", got.Occurrences)
	}
	if got.DismissedSeen != 1 {
		t.Fatalf("the folded count lands in the quiet ledger: dismissedSeen=%d, want 1", got.DismissedSeen)
	}
	// The tombstone (whichever row folded) keeps its redirect.
	var tomb string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT absorbed_into FROM triage_suggestions WHERE state='absorbed' AND absorbed_into = ?`, got.ID).
		Scan(&tomb); err != nil {
		t.Fatalf("the folded row must tombstone onto the survivor: %v", err)
	}

	// The sticky dismiss holds: the next failure bumps the dismissed
	// row silently instead of minting a fresh open one.
	e.seedResultFull(t, "r3", "c3", "failed", msg, trace)
	e.poll(t)
	var openRows int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM triage_suggestions WHERE kind='fingerprint' AND state = 'open'`).
		Scan(&openRows); err != nil {
		t.Fatal(err)
	}
	if openRows != 0 {
		t.Fatalf("the sticky dismiss must hold post-recompute: %d fresh open row(s)", openRows)
	}
	after, err := e.svc.GetSuggestion(ctx, "p1", got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.State != SuggDismissed || after.Occurrences != 3 || after.DismissedSeen != 2 {
		t.Fatalf("the silent bump: state=%s occurrences=%d seen=%d", after.State, after.Occurrences, after.DismissedSeen)
	}
}

// TestRecomputeRekeysDismissedRow: the silent-loss half of must-fix 1:
// a dismissed row with NO collision must re-key like any open row (it
// sits in the live index; stranding it on a dead hash loses the sticky
// dismiss on the next failure).
func TestRecomputeRekeysDismissedRow(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msg := "boom stranded dismissal"
	trace := "at Strand.Code.first (s.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "", DismissOptions{}); err != nil {
		t.Fatal(err)
	}

	unscoped := DefaultSettings().Fingerprint
	unscoped.CaseScoped = false
	e.svc.cfg.Fingerprint = unscoped
	rep, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.SuggestionsRekeyed < 1 {
		t.Fatalf("a dismissed row must re-key under the new formula: %+v", rep)
	}
	got, err := e.svc.GetSuggestion(ctx, "p1", sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != SuggDismissed {
		t.Fatalf("state=%s, want the row to stay dismissed through the re-key", got.State)
	}
	// The sticky dismiss holds on the next failure (same row, silent).
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	after, _, err := e.svc.ListSuggestions(ctx, "p1", "all", "fingerprint", "", 10, 0)
	if err != nil || len(after) != 1 || after[0].ID != sg.ID {
		t.Fatalf("the re-keyed dismissed row must absorb the next failure: %d row(s) (%v)", len(after), err)
	}
	if after[0].State != SuggDismissed || after[0].DismissedSeen != 1 {
		t.Fatalf("silent bump: state=%s seen=%d", after[0].State, after[0].DismissedSeen)
	}
}

// TestReSaveIdenticalPatternKeepsClaims: the reviewer's must-fix 2
// repro. Re-saving the IDENTICAL pattern must be a no-op: no claim
// released, no asserted occurrence detached, the confirm-into intact.
func TestReSaveIdenticalPatternKeepsClaims(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msgA := "boom resave base"
	traceA := "at Resave.Code.a (r.ts:1)"
	msgB := "boom resave asserted"
	traceB := "at Resave.Code.b (r.ts:2)"

	e.seedResultFull(t, "r1", "c1", "failed", msgA, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msgA)
	e.awaitRetriage(t, d.ID)
	pat := "boom resave base"
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, pat, "", ""); err != nil {
		t.Fatal(err)
	}
	e.awaitRetriage(t, d.ID)

	// A human asserts shape B into the defect (occurrence + claim).
	e.seedResultFull(t, "r2", "c2", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgB.ID, d.ID, ""); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("pre-resave occurrences = %d, want 2", got)
	}

	// THE RE-SAVE of the identical pattern.
	out, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, pat, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Detached != 0 || out.ClaimsReleased != 0 {
		t.Fatalf("an identical re-save must change nothing: detached=%d claimsReleased=%d", out.Detached, out.ClaimsReleased)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("the asserted occurrence must stay attached: occurrences=%d, want 2", got)
	}
	claims, err := e.svc.ListFingerprintClaims(ctx, "p1", d.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 2 {
		t.Fatalf("the claim must survive the re-save: %+v", claims)
	}
	// The confirm-into still routes the future.
	e.seedResultFull(t, "r3", "c3", "failed", msgB, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 3 {
		t.Fatalf("the claimed shape must keep attaching: occurrences=%d, want 3", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("the re-save undid the confirm-into: %d stray(s)", len(items))
	}
}

// TestNarrowingStillSplitsTheOldShape: fix 2 must not weaken the
// narrowing it exists beside: a shape the OLD pattern covered and the
// new one does not still detaches, re-mints with lineage, and releases
// exactly that claim.
func TestNarrowingStillSplitsTheOldShape(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom narrowing fixed"
	traceA := "at Narrow.Code.first (n.ts:1)\nat Narrow.Code.second (n.ts:2)"
	traceB := "at Narrow.Code.first (n.ts:1)\nat Totally.Else (t.ts:9)"

	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msg)
	e.awaitRetriage(t, d.ID)
	// trace wildcard: both shapes covered by the OLD pattern
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, msg, "", ""); err != nil {
		t.Fatal(err)
	}
	e.awaitRetriage(t, d.ID)

	// shape B rides the wildcard...
	e.seedResultFull(t, "r2", "c2", "failed", msg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("the wildcard must cover both shapes: occurrences=%d, want 2", got)
	}

	// ...then the narrowing drops the wildcard: B (old-covered, not
	// new-covered) splits, its claim (none here) law intact.
	out, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, msg, `narrow\.code\.second`, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Detached != 1 {
		t.Fatalf("the genuinely narrowed-away shape must split: detached=%d", out.Detached)
	}
	sgAgain := e.openFingerprintSuggestion(t)
	if sgAgain == nil || sgAgain.SplitFromDefect != d.ID {
		t.Fatalf("the split must re-mint with lineage: %+v", sgAgain)
	}
}

// TestMergeClaimsEveryPinnedShape: must-fix 3. An opposite-wildcards
// merge (nothing broadens): the source's OWN shape AND its asserted
// shape both pin to the target, and BOTH must be claimed - the next
// failure of either shape attaches to the survivor with no strays.
func TestMergeClaimsEveryPinnedShape(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msgA := "boom pinned target"
	traceA := "at Pin.Code.a (p.ts:1)"
	msgB := "boom pinned source"
	traceB := "at Pin.Code.b (p.ts:2)"
	msgC := "boom pinned asserted"
	traceC := "at Pin.Code.c (p.ts:3)"

	// Target: message-only override (trace wildcard).
	e.seedResultFull(t, "r1", "ct1", "failed", msgA, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	tgt := e.defectByTitle(t, msgA)
	e.awaitRetriage(t, tgt.ID)
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", tgt.ID, "boom pinned target", "", ""); err != nil {
		t.Fatal(err)
	}
	e.awaitRetriage(t, tgt.ID)

	// Source: trace-only override (message wildcard) - the union with
	// the target is match-everything: opposite-wildcards, no broaden.
	e.seedResultFull(t, "r2", "cs1", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgB.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	src := e.defectByTitle(t, msgB)
	e.awaitRetriage(t, src.ID)
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", src.ID, "", `pin\.code\.b`, ""); err != nil {
		t.Fatal(err)
	}
	e.awaitRetriage(t, src.ID)

	// An asserted shape C rides the source (confirm-into).
	e.seedResultFull(t, "r3", "cc1", "failed", msgC, traceC)
	e.poll(t)
	sgC := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgC.ID, src.ID, ""); err != nil {
		t.Fatal(err)
	}

	res, err := e.svc.MergeDefects(ctx, "human", "p1", src.ID, tgt.ID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if res.Reason != "opposite-wildcards" {
		t.Fatalf("the scenario needs a non-broadened merge, reason=%q", res.Reason)
	}
	// The pins carried everything.
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, tgt.ID); got != 3 {
		t.Fatalf("every source occurrence must pin: occurrences=%d, want 3", got)
	}
	// BOTH pinned shapes are claimed on the survivor.
	claims, err := e.svc.ListFingerprintClaims(ctx, "p1", tgt.ID)
	if err != nil {
		t.Fatal(err)
	}
	nonOwn := 0
	for _, c := range claims {
		if !c.Own {
			nonOwn++
		}
	}
	if nonOwn != 2 {
		t.Fatalf("the merge must claim EVERY pinned shape: %d claim(s) (%+v)", nonOwn, claims)
	}
	// The spec's Merge-then-rerun: future failures of the source's own
	// shape AND the asserted shape attach to the survivor, no strays.
	for i, shape := range []struct{ msg, trace string }{{msgB, traceB}, {msgC, traceC}} {
		e.seedResultFull(t, fmt.Sprintf("r9%d", i+1), fmt.Sprintf("cz%d", i+1), "failed", shape.msg, shape.trace)
		e.poll(t)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, tgt.ID); got != 5 {
		t.Fatalf("both pinned shapes must route to the survivor: occurrences=%d, want 5", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("strays after the merge: %d open row(s)", len(items))
	}
}

// TestLaneMergesAttachOnlyKicks: must-fix 5. While a pass runs, two
// attach-only kicks queue as ONE pending members pass (the maps union;
// the absorbed run shares the outcome), never two whole-project scans.
func TestLaneMergesAttachOnlyKicks(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	// the project row must exist for CreateDefect's gate; seeding one
	// result (NO confirm) creates it without kicking any pass, so no
	// live lane goroutine can race this white-box probe
	e.seedResultFull(t, "r1", "c1", "failed", "boom lane seed", "at Lane.Code.s (l.ts:1)")
	e.poll(t)
	// a defect with NO matching history: CreateDefect never kicks a
	// pass, so no live lane goroutine can race this white-box probe
	d1, err := e.svc.CreateDefect(ctx, "human", "p1", "lane probe one", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "lane probe two", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	s := e.svc
	s.retriMu.Lock()
	if s.retriLanes == nil {
		s.retriLanes = map[string]*retriageLane{}
	}
	s.retriLanes["p1"] = &retriageLane{running: true}
	s.retriMu.Unlock()
	defer func() {
		s.retriMu.Lock()
		s.retriLanes["p1"] = &retriageLane{}
		s.retriMu.Unlock()
	}()

	// a queued FULL pass (a pattern save's)...
	runFull := &reTriageRun{status: ReTriageStatus{State: ReTriageRunning}}
	s.kickReTriageLane("human", "p1", d1.ID, "save", runFull, nil)
	// ...a queued attach-only kick (a confirm's members pass)...
	runA := &reTriageRun{status: ReTriageStatus{State: ReTriageRunning}}
	s.kickReTriageLane("human", "p1", d1.ID, "confirm", runA, map[string]string{"fpA": d1.ID})
	s.retriMu.Lock()
	q := len(s.retriLanes["p1"].queue)
	s.retriMu.Unlock()
	if q != 2 {
		t.Fatalf("expected the full pass + ONE members kick queued, got %d", q)
	}

	// ...and a SECOND members kick on the busy lane: it must MERGE into
	// the pending members pass (one whole-project scan total), never
	// queue a second one.
	runB := &reTriageRun{status: ReTriageStatus{State: ReTriageRunning}}
	s.kickReTriageLane("human", "p1", d2.ID, "confirm", runB, map[string]string{"fpB": d2.ID})
	s.retriMu.Lock()
	lane := s.retriLanes["p1"]
	q = len(lane.queue)
	var members *retriageKick
	for i := range lane.queue {
		if lane.queue[i].fps != nil {
			members = &lane.queue[i]
		}
	}
	s.retriMu.Unlock()
	if q != 2 {
		t.Fatalf("the second members kick must MERGE, queue length = %d", q)
	}
	if members == nil || len(members.fps) != 2 || members.fps["fpA"] == "" || members.fps["fpB"] == "" {
		t.Fatalf("the merged pass must carry both shapes: %+v", members)
	}
	if len(members.absorbed) != 1 || members.absorbed[0] != runB {
		t.Fatal("the merged kick absorbs the second confirm's run")
	}
}
