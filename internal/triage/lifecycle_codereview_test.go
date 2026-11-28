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
	"time"
)

// TestFlipNeverBumpsTheOtherTypesDismissal (the typed-world carry of
// the old TestRecomputeFoldKeepsDismissal — the fold pass retired with
// add-fingerprint-types): a row a human dismissed under one type is
// never bumped, folded or re-keyed by a flip — the live index keys on
// (project, fp_type, fingerprint), so the same shape under another
// type is a NEW question, and flipping BACK still finds the human's
// word sticky on the original row.
func TestFlipNeverBumpsTheOtherTypesDismissal(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()

	msg := "boom typed dismissal"
	trace := "at Fold.Code.first (f.ts:1)"

	// The row mints under the default (legacy) top type; the human
	// dismisses it indefinitely.
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("no suggestion minted under the top type")
	}
	if sg.FpType != FPTypeTop {
		t.Fatalf("legacy default selector must mint under %s, got %s", FPTypeTop, sg.FpType)
	}
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "not a defect", DismissOptions{}); err != nil {
		t.Fatal(err)
	}

	// THE FLIP: the project selects bottom. The same shape's next
	// failure is a DIFFERENT typed question — a fresh open row mints
	// under bottom, and the dismissed top row is untouched (no bump, no
	// fold, no re-key: nothing re-keys in the typed world).
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES ('p1', ?, ?, ?, 'test')`),
		ProjectFingerprintKey, `{"match_type":"bottom"}`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "all", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("the flip must leave the dismissed top row and mint one bottom row, got %d (%v)", len(items), err)
	}
	var open, dismissed *Suggestion
	for i := range items {
		if items[i].State == SuggOpen {
			open = &items[i]
		} else if items[i].ID == sg.ID {
			dismissed = &items[i]
		}
	}
	if open == nil || open.FpType != FPTypeBottom {
		t.Fatalf("the post-flip failure must mint under %s, got %+v", FPTypeBottom, open)
	}
	if dismissed == nil || dismissed.State != SuggDismissed || dismissed.Occurrences != 1 || dismissed.DismissedSeen != 0 {
		t.Fatalf("the dismissed top row must be untouched by the flip: %+v", dismissed)
	}

	// Flipping BACK: the top row's sticky dismiss still holds — the
	// next top-typed failure bumps it silently (occurrences++, quiet
	// ledger), never a fresh mint.
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`DELETE FROM project_settings WHERE project_id = 'p1' AND key = ?`), ProjectFingerprintKey); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r3", "c3", "failed", msg, trace)
	e.poll(t)
	after, err := e.svc.GetSuggestion(ctx, "p1", sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.State != SuggDismissed || after.Occurrences != 2 || after.DismissedSeen != 1 {
		t.Fatalf("flip-back must silently bump the sticky dismissal: state=%s occurrences=%d seen=%d",
			after.State, after.Occurrences, after.DismissedSeen)
	}
	var openRows int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM triage_suggestions WHERE kind='fingerprint' AND state='open' AND fp_type='top'`).
		Scan(&openRows); err != nil {
		t.Fatal(err)
	}
	if openRows != 0 {
		t.Fatalf("no fresh top row may mint while the dismissal is sticky, got %d", openRows)
	}
}

// TestNoHashEverGoesDead (the typed-world carry of the old
// TestRecomputeRekeysDismissedRow): in the typed world no knob flip
// can strand a live row on a dead hash — every row's hash is a fact of
// its type, all types stay stored, and a flip back re-finds the row
// without any recompute pass.
func TestNoHashEverGoesDead(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()

	msg := "boom stranded dismissal"
	trace := "at Strand.Code.first (s.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "", DismissOptions{}); err != nil {
		t.Fatal(err)
	}

	// Flip to bottom and BACK — the dismissed top row must still answer
	// the next top-typed failure (the silent bump), no recompute run.
	for _, sel := range []string{"bottom", "top"} {
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES ('p1', ?, ?, ?, 'test')
			 ON CONFLICT(project_id, key) DO UPDATE SET value = excluded.value`),
			ProjectFingerprintKey, `{"match_type":"`+sel+`"}`, time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	after, err := e.svc.GetSuggestion(ctx, "p1", sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.State != SuggDismissed || after.DismissedSeen != 1 {
		t.Fatalf("the flip-back must find the row alive and sticky: state=%s seen=%d",
			after.State, after.DismissedSeen)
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
	awaitRetriage(t, e.svc, d.ID)
	pat := "boom resave base"
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, pat, "", ""); err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, d.ID)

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
	// the typed world: the re-save must keep the asserted shape's claims
	// in EVERY type (and the base shape's, and the own row) — the exact
	// count is the types × shapes product; the LAW is nothing released.
	survives := false
	for _, c := range claims {
		if !c.Own && c.Source == ClaimConfirmInto {
			survives = true
		}
	}
	if !survives {
		t.Fatalf("the confirm-into claim must survive the re-save: %+v", claims)
	}
	// both shapes' every-type claims survive — every ACTIVE primary
	// window of each shape (the active-set ruling shrank the stored
	// floor to [top, bottom]; the suggest claims ride their own release
	// law and never count here)
	wantTypes := map[string]bool{}
	for _, ty := range activeFloorOf(t, e.svc, "p1") {
		if ty != FPTypeMessage {
			wantTypes[ty] = true
		}
	}
	for _, sh := range []struct{ msg, trace, sk string }{{msgA, traceA, "sk-c1"}, {msgB, traceB, "sk-c2"}} {
		for ty := range wantTypes {
			h := FingerprintOfType(DefaultSettings().Fingerprint, nil, ty, sh.sk, "failed", sh.msg, sh.trace)
			found := false
			for _, c := range claims {
				if !c.Own && c.FpType == ty && c.Fingerprint == h {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("both shapes' every-type claims must survive (%s of %q missing): %+v", ty, sh.msg, claims)
			}
		}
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
	awaitRetriage(t, e.svc, d.ID)
	// trace wildcard: both shapes covered by the OLD pattern
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, msg, "", ""); err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, d.ID)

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
	awaitRetriage(t, e.svc, tgt.ID)
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", tgt.ID, "boom pinned target", "", ""); err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, tgt.ID)

	// Source: trace-only override (message wildcard) - the union with
	// the target is match-everything: opposite-wildcards, no broaden.
	e.seedResultFull(t, "r2", "cs1", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgB.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	src := e.defectByTitle(t, msgB)
	awaitRetriage(t, e.svc, src.ID)
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", src.ID, "", `pin\.code\.b`, ""); err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, src.ID)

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
	// the typed world: EVERY pinned shape is claimed in EVERY stored
	// type (the X7 enrichment rides the pinned seeds' facts)
	wantShapes := []struct{ msg, trace, stableKey string }{
		{msgB, traceB, "sk-cs1"}, // the source's own shape (seed r2)
		{msgC, traceC, "sk-cc1"}, // the asserted shape (seed r3 below)
	}
	have := map[fpShape]bool{}
	for _, c := range claims {
		if !c.Own {
			have[fpShape{fpType: c.FpType, hash: c.Fingerprint}] = true
		}
	}
	for _, sh := range wantShapes {
		for _, ty := range BuiltinFingerprintTypes {
			if ty != FPTypeTop && ty != FPTypeBottom {
				continue // the ACTIVE windows only (the active-set ruling: the case windows are opt-in and carry no stored facts here)
			}
			h := FingerprintOfType(DefaultSettings().Fingerprint, nil, ty, sh.stableKey, "failed", sh.msg, sh.trace)
			if !have[fpShape{fpType: ty, hash: h}] {
				t.Fatalf("the merge must claim pinned shape %q in every type (%s missing): %+v", sh.msg, ty, claims)
			}
		}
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
	s.kickReTriageLane("human", "p1", d1.ID, "confirm", runA, map[fpShape]string{{fpType: FPTypeTop, hash: "fpA"}: d1.ID})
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
	s.kickReTriageLane("human", "p1", d2.ID, "confirm", runB, map[fpShape]string{{fpType: FPTypeTop, hash: "fpB"}: d2.ID})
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
	if members == nil || len(members.fps) != 2 || members.fps[fpShape{fpType: FPTypeTop, hash: "fpA"}] == "" || members.fps[fpShape{fpType: FPTypeTop, hash: "fpB"}] == "" {
		t.Fatalf("the merged pass must carry both shapes: %+v", members)
	}
	if len(members.absorbed) != 1 || members.absorbed[0] != runB {
		t.Fatal("the merged kick absorbs the second confirm's run")
	}
}
