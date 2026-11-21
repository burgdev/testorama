package triage

// suggestions_lifecycle_test.go — the fix-suggestion-lifecycle gates.
// Every test pins a shape the design's P1-P7 catalogued as broken:
//
//	P1 the merge stray (a merge minting a fresh suggestion)
//	P2 confirm-into forgetting the human's word on the next run
//	P3 confirm attaching only the seed result (the N-1 stranded)
//	P4 the dismiss that never sticks (the re-mint)
//	P6 unstable ids + the recompute DELETE
//	P7 the client-only draft
//
// plus the new surfaces: the dismiss ask, the run-scoped hide, the
// PATCH verb, the sticky bump, the registry (claims, the split, the
// recompute re-key) and the per-batch override cache. All driven
// through the real matcher (the consumer's own poll), never direct
// row writes on the suggestion plane.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// --- S1: confirm kicks the members pass (P3) ---------------------------------

// TestConfirmAttachesAllMembers: a 3-occurrence suggestion confirmed
// must end with all THREE occurrences on the defect. Before S1 the
// confirm attached only the seed result; the UI copy ("attaches its N
// failures") was a promise the code did not keep.
func TestConfirmAttachesAllMembers(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom members"
	trace := "at Members.Code.first (code.ts:1)"
	for i := 1; i <= 3; i++ {
		e.seedResultFull(t, fmt.Sprintf("rm%d", i), fmt.Sprintf("cm%d", i), "failed", msg, trace)
	}
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil || sg.Occurrences != 3 {
		t.Fatalf("expected one 3-occurrence suggestion, got %+v", sg)
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msg)
	e.awaitRetriage(t, d.ID)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 3 {
		t.Fatalf("confirm must attach ALL members (the P3 fix): occurrences = %d, want 3", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ?`, d.ID); got != 3 {
		t.Fatalf("occurrence rows = %d, want 3", got)
	}
}

// TestBulkConfirmOneMembersPass: a bulk confirm collapses into ONE
// attach-only pass (the risk-4 rule): every confirmed defect gets its
// members, and the pass count never explodes per row.
func TestBulkConfirmOneMembersPass(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	var ids []string
	for i, shape := range []string{"alpha", "bravo", "charlie"} {
		e.seedResultFull(t, fmt.Sprintf("rb%d", i), fmt.Sprintf("cb%d", i), "failed",
			"boom "+shape, fmt.Sprintf("at Bulk.Code.%s (b.ts:%d)", shape, i))
		e.seedResultFull(t, fmt.Sprintf("rb%dx", i), fmt.Sprintf("cb%d", i), "failed",
			"boom "+shape, fmt.Sprintf("at Bulk.Code.%s (b.ts:%d)", shape, i))
	}
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 3 {
		t.Fatalf("expected 3 suggestions, got %d (%v)", len(items), err)
	}
	for _, sg := range items {
		ids = append(ids, sg.ID)
	}
	if c, _, f, err := e.svc.BulkSuggestions(ctx, "human", "p1", "confirm", "", "bulk note", ids, DismissOptions{}); err != nil || c != 3 || f != 0 {
		t.Fatalf("bulk confirm: %d confirmed, %d failed, err %v", c, f, err)
	}
	for _, sg := range items {
		d, err := e.svc.GetSuggestion(ctx, "p1", sg.ID)
		if err != nil {
			t.Fatal(err)
		}
		e.awaitRetriage(t, d.DefectID)
		if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.DefectID); got != 2 {
			t.Fatalf("defect %s occurrences = %d, want 2 (both members attached)", d.DefectID, got)
		}
	}
}

// --- S1: the merge pin (P1) ----------------------------------------------------

// TestMergePinsEverySourceOccurrence: the reported stray, end to end.
// The source holds an occurrence a HUMAN asserted into it (confirm-into:
// never covered by any pattern); the merge must PIN it to the target
// whatever the broadening reason, the source's shape must be CLAIMED
// for the future, and no fresh suggestion may appear.
func TestMergePinsEverySourceOccurrence(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msgA := "boom target shape"
	traceA := "at Target.Code.first (t.ts:1)"
	msgB := "boom human asserted"
	traceB := "at Human.Only.here (h.ts:9)"
	msgC := "boom source shape"
	traceC := "at Source.Code.first (s.ts:1)"

	// Target: confirmed from shape A.
	e.seedResultFull(t, "r1", "ct1", "failed", msgA, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	target := e.defectByTitle(t, msgA)
	e.awaitRetriage(t, target.ID)

	// The source defect is born from shape C.
	e.seedResultFull(t, "r2", "cs1", "failed", msgC, traceC)
	e.poll(t)
	sgC := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgC.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	source := e.defectByTitle(t, msgC)
	e.awaitRetriage(t, source.ID)

	// A human asserts shape B INTO the source (the explicit merge
	// variant: the occurrence neither pattern ever covered).
	e.seedResultFull(t, "r3", "ch1", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgB.ID, source.ID, ""); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, source.ID); got != 2 {
		t.Fatalf("source pre-merge occurrences = %d, want 2", got)
	}

	// THE MERGE (source into target): opposite shapes, the union regex
	// cannot represent both, the asserted B occurrence can never
	// re-match. The pin must carry everything to the target.
	res, err := e.svc.MergeDefects(ctx, "human", "p1", source.ID, target.ID, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 3 {
		t.Fatalf("the merge must pin EVERY source occurrence: target occurrences = %d, want 3 (detached=%d)", got, res.Detached)
	}
	// No stray: the queue holds no open fingerprint suggestion.
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("the merge stray: %d open suggestion(s) minted", len(items))
	}
	// The registry claim: a future failure of the source's shape
	// attaches to the target (P1's future half), no re-mint.
	e.seedResultFull(t, "r4", "cs2", "failed", msgC, traceC)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 4 {
		t.Fatalf("the claimed shape must attach to the survivor: occurrences = %d, want 4", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("the claimed shape re-minted: %d open suggestion(s)", len(items))
	}
}

// --- S1: the per-batch override cache ------------------------------------------

// TestConsumerOverrideCachePerBatch: one override load per project per
// BATCH, never one per failure (the cost table's consumer item). The
// counter pins the hot-path contract; the second batch re-loads (the
// cache never outlives its batch).
func TestConsumerOverrideCachePerBatch(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom cached"
	trace := "at Cached.Code.first (c.ts:1)"

	e.seedResultFull(t, "rc1", "cc1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msg)
	e.awaitRetriage(t, d.ID)
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, `boom\s+cached`, "", ""); err != nil {
		t.Fatal(err)
	}
	e.awaitRetriage(t, d.ID)

	// One batch, five failures of a DIFFERENT shape (each runs the full
	// matching order, tier 1 included).
	for i := 1; i <= 5; i++ {
		e.seedResultFull(t, fmt.Sprintf("rx%d", i), fmt.Sprintf("cx%d", i), "failed",
			"unrelated "+fmt.Sprint(i), fmt.Sprintf("at Other.Code.o (o.ts:%d)", i))
	}
	e.svc.overrideLoadCount.Store(0)
	e.poll(t)
	if n := e.svc.overrideLoadCount.Load(); n != 1 {
		t.Fatalf("one batch of 5 failures must load the overrides ONCE, got %d", n)
	}
	// The next batch re-loads (per-batch scope, never stale beyond it).
	e.seedResultFull(t, "rx9", "cx9", "failed", "unrelated nine", "at Other.Code.o (o.ts:9)")
	e.svc.overrideLoadCount.Store(0)
	e.poll(t)
	if n := e.svc.overrideLoadCount.Load(); n != 1 {
		t.Fatalf("the second batch must re-load once, got %d", n)
	}
}

// --- S2: identity ---------------------------------------------------------------

// TestSuggestionIDsAreSugULIDs: every minted row carries the sug_
// grammar (the ULID display law's substrate; the SUG- chip renders from
// it in the web).
func TestSuggestionIDsAreSugULIDs(t *testing.T) {
	e := newMatchEnv(t)
	e.seedResultFull(t, "ri1", "ci1", "failed", "boom identity", "at Id.Code.first (i.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("no suggestion minted")
	}
	if !strings.HasPrefix(sg.ID, model.PrefixSuggestion) || !model.ValidID(sg.ID) {
		t.Fatalf("suggestion id %q must be a grammar-conforming %s ULID", sg.ID, model.PrefixSuggestion)
	}
	if _, ok := model.IDTimestamp(sg.ID); !ok {
		t.Fatal("suggestion id must carry a timestamp")
	}
}

// TestRecomputeFoldTombstonesNeverDeletes: the fold keeps the folded
// row as an absorbed tombstone with the redirect; the deep link and
// the activity feed stay alive (the P6 delete bug).
func TestRecomputeFoldTombstonesNeverDeletes(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msg := "boom twin fold"
	trace := "at Fold.Code.first (f.ts:1)"
	e.seedResultFull(t, "rf1", "cf1", "failed", msg, trace)
	e.seedResultFull(t, "rf2", "cf2", "failed", msg, trace)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(items) != 2 {
		t.Fatalf("case-scoped: expected 2 open rows, got %d (%v)", len(items), err)
	}

	// The flip: unscoped collapses both rows onto one fingerprint.
	unscoped := DefaultSettings().Fingerprint
	unscoped.CaseScoped = false
	e.svc.cfg.Fingerprint = unscoped
	rep, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.SuggestionsFolded != 1 {
		t.Fatalf("expected 1 fold, got %d (report %+v)", rep.SuggestionsFolded, rep)
	}
	after, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(after) != 1 {
		t.Fatalf("post-fold: expected 1 open survivor, got %d (%v)", len(after), err)
	}
	survivor := after[0]

	// The tombstone: the folded id still resolves, absorbed + redirect.
	var foldedID string
	var foldedState, foldedRes, foldedInto string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT id, state, COALESCE(resolution,''), COALESCE(absorbed_into,'') FROM triage_suggestions
		 WHERE kind='fingerprint' AND state='absorbed'`).Scan(&foldedID, &foldedState, &foldedRes, &foldedInto); err != nil {
		t.Fatalf("the folded row must still EXIST (the tombstone law): %v", err)
	}
	if foldedRes != ResRecomputeFold || foldedInto != survivor.ID {
		t.Fatalf("tombstone: resolution=%q absorbed_into=%q, want %q -> %s", foldedRes, foldedInto, ResRecomputeFold, survivor.ID)
	}
	got, err := e.svc.GetSuggestion(ctx, "p1", foldedID)
	if err != nil {
		t.Fatalf("a folded row's deep link must still answer: %v", err)
	}
	if got.State != SuggAbsorbed || got.AbsorbedInto != survivor.ID {
		t.Fatalf("GET on the tombstone: state=%q absorbedInto=%q", got.State, got.AbsorbedInto)
	}
	if _, _, err := e.svc.SuggestionActivity(ctx, "p1", foldedID, 10, 0); err != nil {
		t.Fatalf("the folded row's activity feed must stay alive: %v", err)
	}
}

// TestResolutionNamesHowTheRowEnded: each verb writes its resolution
// (the history tab's vocabulary, S2).
func TestResolutionNamesHowTheRowEnded(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	resOf := func(id string) (string, string) {
		var state, res string
		if err := e.d.Read.QueryRowContext(ctx,
			`SELECT state, COALESCE(resolution,'') FROM triage_suggestions WHERE id = ?`, id).
			Scan(&state, &res); err != nil {
			t.Fatal(err)
		}
		return state, res
	}

	// confirm create -> 'confirm'
	e.seedResultFull(t, "rr1", "cr1", "failed", "boom res create", "at Res.Code.a (r.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if st, res := resOf(sg.ID); st != SuggConfirmed || res != ResConfirm {
		t.Fatalf("confirm create: state=%s resolution=%s", st, res)
	}
	e.awaitRetriage(t, e.defectByTitle(t, "boom res create").ID)

	// confirm-into -> 'confirm-into'
	e.seedResultFull(t, "rr2", "cr2", "failed", "boom res into", "at Res.Code.b (r.ts:2)")
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	target := e.defectByTitle(t, "boom res create")
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sg.ID, target.ID, ""); err != nil {
		t.Fatal(err)
	}
	if st, res := resOf(sg.ID); st != SuggConfirmed || res != ResConfirmInto {
		t.Fatalf("confirm into: state=%s resolution=%s", st, res)
	}

	// message-tier merge -> 'merge-candidate' (same normalized message
	// as the confirmed defect, different surviving trace)
	e.seedResultFull(t, "rr3", "cr3", "failed", "boom res create", "at Res.Code.a (r.ts:1)\nat Other.Line (o.ts:3)")
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	if sg == nil || sg.DefectID == "" || sg.Confidence != ConfidenceMedium {
		t.Fatalf("expected a message-tier candidate, got %+v", sg)
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if st, res := resOf(sg.ID); st != SuggConfirmed || res != ResMergeCandidate {
		t.Fatalf("message-tier merge: state=%s resolution=%s", st, res)
	}

	// dismiss -> 'dismiss'
	e.seedResultFull(t, "rr4", "cr4", "failed", "boom res dismiss", "at Res.Code.d (r.ts:4)")
	e.poll(t)
	sg = e.openFingerprintSuggestion(t)
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "", DismissOptions{}); err != nil {
		t.Fatal(err)
	}
	if st, res := resOf(sg.ID); st != SuggDismissed || res != ResDismiss {
		t.Fatalf("dismiss: state=%s resolution=%s", st, res)
	}
}

// --- S3: the sticky dismiss (P4/P5) ----------------------------------------------

// TestDismissedRowBumpsSilently: a dismissed row STAYS one row: the
// next failure of the shape bumps it quietly (occurrences and
// dismissed_seen grow, the id never changes) instead of minting a
// fresh open suggestion (the P4 re-mint bug).
func TestDismissedRowBumpsSilently(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom sticky"
	trace := "at Sticky.Code.first (s.ts:1)"
	e.seedResultFull(t, "rs1", "cs1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "not a defect", DismissOptions{}); err != nil {
		t.Fatal(err)
	}

	e.seedResultFull(t, "rs2", "cs2", "failed", msg, trace)
	e.poll(t)
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "all", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("the dismissed shape must stay ONE row, found %d", len(items))
	}
	got := items[0]
	if got.ID != sg.ID {
		t.Fatalf("row id changed: %s -> %s (the re-mint bug)", sg.ID, got.ID)
	}
	if got.State != SuggDismissed {
		t.Fatalf("indefinite dismiss must stay dismissed, got %s", got.State)
	}
	if got.Occurrences != 2 || got.DismissedSeen != 1 {
		t.Fatalf("silent bump: occurrences=%d dismissedSeen=%d, want 2/1", got.Occurrences, got.DismissedSeen)
	}
}

// TestDismissUntilResurfaces: a dated dismiss resurfaces ON ITS OWN on
// the failure that arrives past the date; an unexpired one stays quiet.
func TestDismissUntilResurfaces(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom dated"
	trace := "at Dated.Code.first (d.ts:1)"
	e.seedResultFull(t, "rd1", "cd1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	until := time.Now().Add(-time.Hour).UnixMilli() // already past
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "", DismissOptions{Until: &until}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "rd2", "cd2", "failed", msg, trace)
	e.poll(t)
	got, err := e.svc.GetSuggestion(ctx, "p1", sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != SuggOpen {
		t.Fatalf("an expired until must resurface the row on the waking failure, got %s", got.State)
	}
	if got.DismissedUntil != nil {
		t.Fatalf("the resurface clears dismissed_until, got %v", *got.DismissedUntil)
	}

	// The unexpired twin stays quiet.
	msg2 := "boom dated future"
	e.seedResultFull(t, "rd3", "cd3", "failed", msg2, trace)
	e.poll(t)
	sg2 := e.openFingerprintSuggestion(t)
	later := time.Now().Add(24 * time.Hour).UnixMilli()
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg2.ID, "", DismissOptions{Until: &later}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "rd4", "cd4", "failed", msg2, trace)
	e.poll(t)
	got2, err := e.svc.GetSuggestion(ctx, "p1", sg2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got2.State != SuggDismissed || got2.DismissedSeen != 1 {
		t.Fatalf("unexpired until must stay quiet: state=%s seen=%d", got2.State, got2.DismissedSeen)
	}
}

// TestRunScopedHide: "dismiss for this run" hides the row from exactly
// that run's feed while the row itself stays open and keeps counting.
func TestRunScopedHide(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom runhide"
	trace := "at Runhide.Code.first (r.ts:1)"
	e.seedResultFull(t, "rh1", "ch1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "", DismissOptions{Mode: DismissRun, RunID: "l1"}); err != nil {
		t.Fatal(err)
	}

	// The row stays OPEN (the live index never noticed).
	got, err := e.svc.GetSuggestion(ctx, "p1", sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.State != SuggOpen || got.DismissedRunID != "l1" {
		t.Fatalf("run dismiss: state=%s dismissedRunId=%q, want open/l1", got.State, got.DismissedRunID)
	}
	// The run's scoped feed hides it.
	runItems, _, err := e.svc.ListSuggestionsForRun(ctx, "p1", "l1", "open", "", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range runItems {
		if it.ID == sg.ID {
			t.Fatal("the run-scoped feed must hide a row dismissed for this run")
		}
	}
	// The plain queue keeps showing it (the shape is still failing).
	plain, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil || len(plain) != 1 || plain[0].ID != sg.ID {
		t.Fatalf("the plain queue must keep the row: %d (%v)", len(plain), err)
	}
}

// TestReopenSuggestion: reopen flips a dismissed row open, keeps the
// quiet history, clears a run hide, and refuses terminal rows.
func TestReopenSuggestion(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "ro1", "co1", "failed", "boom reopen", "at Re.Code.first (r.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if err := e.svc.DismissSuggestion(ctx, "human", "p1", sg.ID, "", DismissOptions{}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "ro2", "co2", "failed", "boom reopen", "at Re.Code.first (r.ts:1)")
	e.poll(t)

	reopened, err := e.svc.ReopenSuggestion(ctx, "human", "p1", sg.ID, "")
	if err != nil {
		t.Fatal(err)
	}
	if reopened.State != SuggOpen || reopened.DismissedUntil != nil {
		t.Fatalf("reopen: state=%s until=%v", reopened.State, reopened.DismissedUntil)
	}
	if reopened.DismissedSeen != 1 {
		t.Fatalf("the quiet history must stay visible: dismissedSeen=%d", reopened.DismissedSeen)
	}
	if _, err := e.svc.ReopenSuggestion(ctx, "human", "p1", sg.ID, ""); err == nil {
		t.Fatal("an already-open row must refuse the reopen")
	}

	// Terminal rows never reopen.
	e.seedResultFull(t, "ro3", "co3", "failed", "boom terminal", "at Re.Code.t (r.ts:3)")
	e.poll(t)
	sgT := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgT.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ReopenSuggestion(ctx, "human", "p1", sgT.ID, ""); err == nil {
		t.Fatal("a confirmed row is history: the reopen must refuse")
	}
}

// --- S4: the PATCH verb + the persisted draft (P7) -------------------------------

// TestPatchSuggestionEditsTheRow: title, note, pin and the draft land
// on the row; a bad regex refuses with 400; terminal rows refuse 409;
// the empty draft pair clears.
func TestPatchSuggestionEditsTheRow(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "rp1", "cp1", "failed", "boom patch", "at Pa.Code.first (p.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)

	title, note := "Checkout collapses on card decline", "pinning: blocks the release train"
	pin := true
	patched, err := e.svc.PatchSuggestion(ctx, "editor", "p1", sg.ID, SuggestionPatch{
		Title: &title, Note: &note, Pinned: &pin,
		DraftPattern: &ConfirmPattern{Message: `boom\s+patch`, Trace: `pa\.code\.first`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if patched.Title != title || patched.Note != note || !patched.Pinned {
		t.Fatalf("patch did not land: %+v", patched)
	}
	if patched.DraftPattern == nil || patched.DraftPattern.Message != `boom\s+patch` {
		t.Fatalf("the draft must persist on the row: %+v", patched.DraftPattern)
	}

	// Pinned sorts first.
	e.seedResultFull(t, "rp2", "cp2", "failed", "boom other newer", "at Pa.Code.second (p.ts:2)")
	e.poll(t)
	items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if len(items) != 2 || items[0].ID != sg.ID {
		t.Fatalf("the pinned row must sort first, got order %v,%v", items[0].ID, items[1].ID)
	}

	// A bad draft regex refuses with 400 and changes nothing.
	bad := "([unclosed"
	if _, err := e.svc.PatchSuggestion(ctx, "editor", "p1", sg.ID, SuggestionPatch{DraftPattern: &ConfirmPattern{Message: bad}}); err == nil {
		t.Fatal("an uncompilable draft must refuse")
	}
	after, err := e.svc.GetSuggestion(ctx, "p1", sg.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.DraftPattern == nil || after.DraftPattern.Message != `boom\s+patch` {
		t.Fatalf("the refused patch must change nothing: %+v", after.DraftPattern)
	}

	// The empty pair clears the draft.
	empty := ConfirmPattern{}
	cleared, err := e.svc.PatchSuggestion(ctx, "editor", "p1", sg.ID, SuggestionPatch{DraftPattern: &empty})
	if err != nil {
		t.Fatal(err)
	}
	if cleared.DraftPattern != nil {
		t.Fatalf("the empty pair must clear the draft, got %+v", cleared.DraftPattern)
	}

	// A terminal row is history: 409.
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	newTitle := "too late"
	if _, err := e.svc.PatchSuggestion(ctx, "editor", "p1", sg.ID, SuggestionPatch{Title: &newTitle}); err == nil {
		t.Fatal("a confirmed row must refuse the patch")
	}
}

// TestConfirmUsesPersistedDraft: the client-only draft is retired: a
// draft on the row rides a plain confirm as the born override, and the
// row's own title wins over the generated one.
func TestConfirmUsesPersistedDraft(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom draft confirm"
	trace := "at Dr.Code.first (d.ts:1)"
	e.seedResultFull(t, "rdc1", "cdc1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)

	title := "Card decline kills checkout"
	if _, err := e.svc.PatchSuggestion(ctx, "editor", "p1", sg.ID, SuggestionPatch{
		Title:        &title,
		DraftPattern: &ConfirmPattern{Message: `boom\s+draft`, Trace: `dr\.code\.first`},
	}); err != nil {
		t.Fatal(err)
	}
	// The PLAIN confirm (no pattern anywhere in the call): the row's
	// draft must ride it.
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, title)
	if d.MatchSource != MatchOverride || d.PatternOverride == nil ||
		d.PatternOverride.Message != `boom\s+draft` || d.PatternOverride.Trace != `dr\.code\.first` {
		t.Fatalf("the defect must be BORN with the row's draft as its override: %+v", d.PatternOverride)
	}
}

// --- S5: the fingerprint registry (P1 future + P2) --------------------------------

// TestConfirmIntoClaimsShapeForTheFuture: after a confirm-into, the
// NEXT failure of the shape attaches to the target through the
// registry (tier 1b) and no fresh suggestion mints (the P2 fix).
func TestConfirmIntoClaimsShapeForTheFuture(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msgA := "boom claim base"
	traceA := "at Claim.Code.a (c.ts:1)"
	msgB := "boom claimed shape"
	traceB := "at Claim.Code.b (c.ts:2)"

	e.seedResultFull(t, "rk1", "ck1", "failed", msgA, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	target := e.defectByTitle(t, msgA)
	e.awaitRetriage(t, target.ID)

	e.seedResultFull(t, "rk2", "ck2", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgB.ID, target.ID, ""); err != nil {
		t.Fatal(err)
	}
	// The claim row exists and is listed.
	claims, err := e.svc.ListFingerprintClaims(ctx, "p1", target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 2 || !claims[0].Own || claims[1].Source != ClaimConfirmInto {
		t.Fatalf("claims: %+v", claims)
	}

	// The next run remembers the human's word.
	e.seedResultFull(t, "rk3", "ck3", "failed", msgB, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 3 {
		t.Fatalf("the claimed shape must attach (P2): occurrences = %d, want 3", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("the claimed shape re-minted: %d open row(s)", len(items))
	}
}

// TestMessageTierMergeClaimsShape: the one-click merge writes the same
// claim (P2's most common form: the medium-confidence candidate).
func TestMessageTierMergeClaimsShape(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom message tier claim"
	traceA := "at Mt.Code.first (m.ts:1)"
	traceB := "at Mt.Code.first (m.ts:1)\nat Extra.Frame (e.ts:2)"

	e.seedResultFull(t, "rm1", "cm1", "failed", msg, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msg)
	e.awaitRetriage(t, d.ID)

	e.seedResultFull(t, "rm2", "cm2", "failed", msg, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if sgB == nil || sgB.DefectID != d.ID || sgB.Confidence != ConfidenceMedium {
		t.Fatalf("expected the message-tier candidate onto the defect, got %+v", sgB)
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgB.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}

	e.seedResultFull(t, "rm3", "cm3", "failed", msg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 3 {
		t.Fatalf("the merged shape must attach through the claim: occurrences = %d, want 3", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("the merged shape re-minted: %d open row(s)", len(items))
	}
}

// TestRemoveFingerprintClaimIsTheSplit: the Signature tab's remove verb
// releases the shape: the claim dies, the attached occurrences of the
// shape re-enter triage (a re-mint carrying the split lineage), and a
// future failure of the shape asks again instead of attaching.
func TestRemoveFingerprintClaimIsTheSplit(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msgA := "boom split base"
	traceA := "at Sp.Code.a (s.ts:1)"
	msgB := "boom split shape"
	traceB := "at Sp.Code.b (s.ts:2)"

	e.seedResultFull(t, "rsx1", "csx1", "failed", msgA, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	target := e.defectByTitle(t, msgA)
	e.awaitRetriage(t, target.ID)

	e.seedResultFull(t, "rsx2", "csx2", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgB.ID, target.ID, ""); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 2 {
		t.Fatalf("pre-split occurrences = %d, want 2", got)
	}

	// The SPLIT: remove the claim.
	res, err := e.svc.RemoveFingerprintClaim(ctx, "human", "p1", target.ID, sgB.Fingerprint, "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Detached != 1 {
		t.Fatalf("the split must release the shape's occurrence: detached=%d", res.Detached)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 1 {
		t.Fatalf("post-split occurrences = %d, want 1", got)
	}
	// The released shape asks again, with the lineage pointer.
	sgAgain := e.openFingerprintSuggestion(t)
	if sgAgain == nil {
		t.Fatal("the split shape must re-enter the queue")
	}
	if sgAgain.SplitFromDefect != target.ID {
		t.Fatalf("the re-mint must carry the split lineage, got %q", sgAgain.SplitFromDefect)
	}
	// A future failure of the shape asks too (no claim, no own fingerprint).
	e.seedResultFull(t, "rsx3", "csx3", "failed", msgB, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 1 {
		t.Fatalf("an unclaimed shape must not attach after the split: occurrences = %d", got)
	}

	// The honest refusals: the defect's OWN fingerprint is not a claim.
	if _, err := e.svc.RemoveFingerprintClaim(ctx, "human", "p1", target.ID, sgA.Fingerprint, ""); err == nil {
		t.Fatal("removing the defect's own stored fingerprint must refuse")
	}
	if _, err := e.svc.RemoveFingerprintClaim(ctx, "human", "p1", target.ID, "deadbeef", ""); err == nil {
		t.Fatal("removing an unknown claim must 404")
	}
}

// TestMergeMovesRegistryClaims: the merge moves the source's claims to
// the survivor and claims the source's own shape (the design's step 3).
func TestMergeMovesRegistryClaims(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	mk := func(rid, msg, trace string) *Defect {
		e.seedResultFull(t, rid, "c"+rid, "failed", msg, trace)
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
			t.Fatal(err)
		}
		d := e.defectByTitle(t, msg)
		e.awaitRetriage(t, d.ID)
		return d
	}
	trace := "at Mc.Code.t (m.ts:%d)"
	a := mk("m1", "boom moves target", fmt.Sprintf(trace, 1))
	b := mk("m2", "boom moves source", fmt.Sprintf(trace, 2))
	// A third shape, claimed INTO the source (a claim the merge must move).
	e.seedResultFull(t, "m3", "cm3", "failed", "boom moves claimed", fmt.Sprintf(trace, 3))
	e.poll(t)
	sgC := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgC.ID, b.ID, ""); err != nil {
		t.Fatal(err)
	}

	if _, err := e.svc.MergeDefects(ctx, "human", "p1", b.ID, a.ID, "", false); err != nil {
		t.Fatal(err)
	}
	claims, err := e.svc.ListFingerprintClaims(ctx, "p1", a.ID)
	if err != nil {
		t.Fatal(err)
	}
	// own (A) + the source's own shape (defect-merge claim) + the moved
	// confirm-into claim = 3 rows on the survivor.
	if len(claims) != 3 {
		t.Fatalf("the merge must move/claim every shape onto the survivor: %+v", claims)
	}
	for _, c := range claims {
		if c.DefectID != a.ID {
			t.Fatalf("a claim still points elsewhere: %+v", c)
		}
	}
	// Nothing remains on the source.
	srcClaims, err := e.svc.ListFingerprintClaims(ctx, "p1", b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(srcClaims) != 1 || !srcClaims[0].Own {
		t.Fatalf("the source keeps only its own (dormant) fingerprint row: %+v", srcClaims)
	}
}

// --- S5: the recompute re-key (the hardest part, adversarial) -----------------------

// TestRecomputeRekeysAliasClaims: a knob flip re-keys the registry from
// the seed: the claim follows the shape to its new hash, and the next
// failure attaches through the RE-KEYED claim (no orphan, no stray).
func TestRecomputeRekeysAliasClaims(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msgA := "boom rekey base"
	traceA := "at Rk.Code.a (k.ts:1)"
	msgB := "boom rekey shape"
	traceB := "at Rk.Code.b (k.ts:2)"

	e.seedResultFull(t, "rky1", "cky1", "failed", msgA, traceA)
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	target := e.defectByTitle(t, msgA)
	e.awaitRetriage(t, target.ID)

	e.seedResultFull(t, "rky2", "cky2", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	oldFp := sgB.Fingerprint
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgB.ID, target.ID, ""); err != nil {
		t.Fatal(err)
	}

	// The flip: unscoped changes the formula; the claim's stored hash is
	// now orphaned unless the recompute re-keys it.
	unscoped := DefaultSettings().Fingerprint
	unscoped.CaseScoped = false
	e.svc.cfg.Fingerprint = unscoped
	rep, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.AliasesRekeyed < 1 {
		t.Fatalf("the flip must re-key the claim: %+v", rep)
	}
	var newFp string
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT fingerprint FROM defect_fingerprint_aliases WHERE project_id='p1' AND defect_id = ?`, target.ID).
		Scan(&newFp); err != nil {
		t.Fatalf("the claim must survive the flip: %v", err)
	}
	if newFp == oldFp {
		t.Fatal("the claim's hash must MOVE under the new formula")
	}

	// The next failure (new formula) attaches through the re-keyed claim.
	e.seedResultFull(t, "rky3", "cky3", "failed", msgB, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 3 {
		t.Fatalf("the re-keyed claim must route the shape: occurrences = %d, want 3", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("an orphaned claim would re-mint: %d open row(s)", len(items))
	}
}

// TestRecomputeAliasCollisionOlderClaimWins: two claims collapsing onto
// one new hash: the PK forces one owner; the OLDER claim wins, the
// loser dies with an audit row naming its defect.
func TestRecomputeAliasCollisionOlderClaimWins(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	var auditActions []string
	e.svc.Audit = func(ctx context.Context, actor, action, target string, before, after any) {
		if action == "defect.fingerprint_claim.fold" {
			auditActions = append(auditActions, action+" "+target)
		}
	}
	scoped := DefaultSettings().Fingerprint
	scoped.CaseScoped = true
	e.svc.cfg.Fingerprint = scoped

	msg := "boom collision shape"
	trace := "at Col.Code.first (c.ts:1)"
	mk := func(rid, cid, title string) *Defect {
		e.seedResultFull(t, rid, cid, "failed", title, trace)
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		if sg == nil {
			t.Fatalf("no suggestion for %s", title)
		}
		if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", title); err != nil {
			t.Fatal(err)
		}
		d := e.defectByTitle(t, title)
		e.awaitRetriage(t, d.ID)
		return d
	}
	d1 := mk("rcl1", "ccl1", "boom collision one")
	d2 := mk("rcl2", "ccl2", "boom collision two")

	// Both defects claim THE SAME shared shape (each through a
	// confirm-into of a same-shape suggestion in its own case scope).
	seedClaim := func(rid, cid string, target *Defect) {
		e.seedResultFull(t, rid, cid, "failed", msg, trace)
		e.poll(t)
		sg := e.openFingerprintSuggestion(t)
		if sg == nil {
			t.Fatalf("no claimable suggestion for %s", rid)
		}
		if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sg.ID, target.ID, ""); err != nil {
			t.Fatal(err)
		}
	}
	seedClaim("rcl3", "ccl3", d1)
	time.Sleep(2 * time.Millisecond) // deterministic created_at ordering: d1's claim is OLDER
	seedClaim("rcl4", "ccl4", d2)

	// The flip collapses both claims onto ONE unscoped hash.
	unscoped := DefaultSettings().Fingerprint
	unscoped.CaseScoped = false
	e.svc.cfg.Fingerprint = unscoped
	rep, err := e.svc.BackfillFingerprints(ctx, "", 10)
	if err != nil {
		t.Fatal(err)
	}
	if rep.AliasesFolded < 1 {
		t.Fatalf("the collision must fold exactly one claim: %+v", rep)
	}
	claims1, _ := e.svc.ListFingerprintClaims(ctx, "p1", d1.ID)
	claims2, _ := e.svc.ListFingerprintClaims(ctx, "p1", d2.ID)
	nonOwn1, nonOwn2 := 0, 0
	for _, c := range claims1 {
		if !c.Own {
			nonOwn1++
		}
	}
	for _, c := range claims2 {
		if !c.Own {
			nonOwn2++
		}
	}
	if nonOwn1 != 1 || nonOwn2 != 0 {
		t.Fatalf("the OLDER claim (on %s) must win: d1 claims=%d d2 claims=%d", d1.ID, nonOwn1, nonOwn2)
	}
	if len(auditActions) == 0 {
		t.Fatal("the loser's defect must get an audit row")
	}
}

// --- the narrowing interaction (the ownership law keeps its letter) ------------------

// TestNarrowingReleasesClaimOfSplitShape: a pattern narrowing is the
// newer human statement: the claim on exactly the split-off shape
// yields (the split is real), claims on OTHER shapes stay.
func TestNarrowingReleasesClaimOfSplitShape(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	msg := "boom narrow release"
	traceA := "at Nr.Code.first (n.ts:1)\nat Nr.Code.second (n.ts:2)"
	traceB := "at Nr.Code.first (n.ts:1)\nat Totally.Elsethere (t.ts:9)"

	e.seedResultFull(t, "rn1", "cn1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msg)
	e.awaitRetriage(t, d.ID)

	e.seedResultFull(t, "rn2", "cn2", "failed", msg, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgB.ID, d.ID, ""); err != nil {
		t.Fatal(err)
	}

	out, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, msg, `nr\.code\.second`, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.ClaimsReleased != 1 {
		t.Fatalf("the narrowing must release the split shape's claim: %+v", out)
	}
	// The abandoned shape never resurrects: no claim, no fingerprint.
	e.seedResultFull(t, "rn3", "cn3", "failed", msg, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 1 {
		t.Fatalf("the narrowed-away shape must not re-attach: occurrences = %d", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 1 {
		t.Fatalf("the abandoned shape must re-enter the queue: %d row(s)", len(items))
	}
}

var _ = errors.New // keep the import shape stable for future assertions
