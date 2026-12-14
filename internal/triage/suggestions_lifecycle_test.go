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
	awaitRetriage(t, e.svc, d.ID)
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
		awaitRetriage(t, e.svc, d.DefectID)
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
	awaitRetriage(t, e.svc, target.ID)

	// The source defect is born from shape C.
	e.seedResultFull(t, "r2", "cs1", "failed", msgC, traceC)
	e.poll(t)
	sgC := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgC.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	source := e.defectByTitle(t, msgC)
	awaitRetriage(t, e.svc, source.ID)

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
	awaitRetriage(t, e.svc, d.ID)
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, `boom\s+cached`, "", ""); err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, d.ID)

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

// --- S5 typed (add-fingerprint-types: claims cover every type; no re-key exists) ----

// TestClaimsSurviveFlipsWithoutRekey: the typed-world carry of the old
// TestRecomputeRekeysAliasClaims — a confirm-into claims EVERY stored
// type of the shape, so a match_type flip routes the next failure
// through the ALREADY-WRITTEN other-type claim: no recompute pass, no
// re-key, no orphan. The stored claim rows keep their hashes verbatim
// (storage never changes after the write).
func TestClaimsSurviveFlipsWithoutRekey(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()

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
	awaitRetriage(t, e.svc, target.ID)

	e.seedResultFull(t, "rky2", "cky2", "failed", msgB, traceB)
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sgB.ID, target.ID, ""); err != nil {
		t.Fatal(err)
	}
	// the confirm-into claimed every stored type of the shape (the
	// ACTIVE set — [top, bottom] + the message backbone by default)
	hashes := map[string]string{}
	rows, err := e.d.Read.QueryContext(ctx,
		`SELECT fp_type, fingerprint FROM defect_fingerprint_aliases WHERE project_id='p1' AND defect_id = ? AND seed_result_id = 'rky2'`, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var ty, h string
		if err := rows.Scan(&ty, &h); err != nil {
			t.Fatal(err)
		}
		hashes[ty] = h
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(hashes) < len(activeFloorOf(t, e.svc, "p1")) {
		t.Fatalf("the confirm-into must claim every type, got %v", hashes)
	}

	// THE FLIP: bottom. No pass runs. The next failure attaches through
	// the bottom-type claim; the stored claim hashes are untouched.
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO project_settings (project_id, key, value, updated_at, updated_by) VALUES ('p1', ?, ?, ?, 'test')`),
		ProjectFingerprintKey, `{"match_type":"bottom"}`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "rky3", "cky3", "failed", msgB, traceB)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, target.ID); got != 3 {
		t.Fatalf("the every-type claim must route the shape post-flip: occurrences = %d, want 3", got)
	}
	if items, _, _ := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0); len(items) != 0 {
		t.Fatalf("a claimed shape must not re-mint post-flip: %d open row(s)", len(items))
	}
	after := map[string]string{}
	rows, err = e.d.Read.QueryContext(ctx,
		`SELECT fp_type, fingerprint FROM defect_fingerprint_aliases WHERE project_id='p1' AND defect_id = ? AND seed_result_id = 'rky2'`, target.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var ty, h string
		if err := rows.Scan(&ty, &h); err != nil {
			t.Fatal(err)
		}
		after[ty] = h
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(after) != len(hashes) {
		t.Fatalf("the flip must not add or drop claim rows: %d -> %d", len(hashes), len(after))
	}
	for ty, h := range hashes {
		if after[ty] != h {
			t.Fatalf("the %s claim hash was rewritten by the flip: %s -> %s", ty, h, after[ty])
		}
	}
}

// TestLatestHumanAssertionWinsTheTypedClaim: the typed-world carry of
// the old TestRecomputeAliasCollisionOlderClaimWins — the registry
// keeps ONE owner per (project, fp_type, hash) and the LATEST human
// assertion WINS (a takeover, never a fold; the review's X7 world has
// no re-key collision path at all). Every claim write asserts through
// the service's own writer (the same statement confirm-into and the
// merges use).
func TestLatestHumanAssertionWinsTheTypedClaim(t *testing.T) {
	e := newBfEnv(t)
	ctx := context.Background()
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}

	d1, err := e.svc.CreateDefect(ctx, "human one", "p1", "first word", "product", "fp-one", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := e.svc.CreateDefect(ctx, "human two", "p1", "later word", "product", "fp-two", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	shape := func(fpType string) string {
		return FingerprintOfType(DefaultSettings().Fingerprint, nil, fpType, "sk-x", "failed", "boom collision", "at Col.Code.first (c.ts:1)")
	}
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	// the OLDER assertion (human one, for d1) on every builtin type
	for _, ty := range BuiltinFingerprintTypes {
		if err := e.svc.claimFingerprintTx(ctx, tx, "p1", ty, shape(ty), d1.ID, ClaimConfirmInto, "human one", "rc1"); err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(2 * time.Millisecond)
	// the LATER assertion (human two, for d2) on the SAME typed shapes:
	// a takeover per row, the newest human word wins
	for _, ty := range BuiltinFingerprintTypes {
		if err := e.svc.claimFingerprintTx(ctx, tx, "p1", ty, shape(ty), d2.ID, ClaimConfirmInto, "human two", "rc2"); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	for _, ty := range BuiltinFingerprintTypes {
		var owner, by string
		if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
			`SELECT defect_id, created_by FROM defect_fingerprint_aliases WHERE project_id='p1' AND fp_type = ? AND fingerprint = ?`),
			ty, shape(ty)).Scan(&owner, &by); err != nil {
			t.Fatalf("the %s claim: %v", ty, err)
		}
		if owner != d2.ID || by != "human two" {
			t.Fatalf("the %s claim must follow the LATEST assertion: owner=%s by=%s", ty, owner, by)
		}
	}
	// exactly ONE row per typed shape (the PK law)
	var rows int
	if err := e.d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM defect_fingerprint_aliases WHERE project_id='p1'`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != len(BuiltinFingerprintTypes) {
		t.Fatalf("one row per typed shape, got %d", rows)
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
	awaitRetriage(t, e.svc, d.ID)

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
	// the typed world: the split-off shape's claims die in EVERY type
	// the member carries — the ACTIVE set's windows AND the message
	// identity (add-detector-interface: the suggest-role claim rides the
	// same release law; the tier's fallback column keeps answering until
	// a new member re-claims; the active-set ruling made the count
	// dynamic — [top, bottom] + message by default)
	if out.ClaimsReleased != len(activeFloorOf(t, e.svc, "p1")) {
		t.Fatalf("the narrowing must release the split shape's claims: %+v", out)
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
