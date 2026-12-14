package triage

// custom_patterns_fix_test.go — the opus code review's fix-round pins
// (add-custom-patterns FIX LANE): every finding gets the test that
// reproduces the defect and pins the fix. Written against the same
// matchEnv harness as the oracle (the consumer-driven world).

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

// FIX 1 (THE CONSUMER POISON PILL) + FIX 8's bump law: the stamp
// answered first (A holds r1's match), a replace custom then routes
// r1's shape to B, and the consumer REPLAYS the event — the bare
// insert would hit uq_occurrences_match and retry forever (all triage
// stops). The gate keeps A's primary, records B's routing as a
// custom-kind evidence link, and bumps match_count ONLY for the link
// that actually landed; a NEW failure of the shape attaches to B.
func TestFixStampThenPatternThenConsumer(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom poison pill"
	trace := "at Gate.Code.first (gate.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	dA := e.defectByTitle(t, msg)

	dB, err := e.svc.CreateDefect(ctx, "human", "p1", "the later custom holder", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`boom\s+poison`),
		TargetDefectID: strPtr(dB.ID),
	})
	if err != nil {
		t.Fatal(err)
	}

	// THE REPLAY: a fresh event for the ALREADY-OWNED result (the id
	// sorts AFTER the cursor — the consumer must see it). Pre-fix this
	// poll died on the partial unique (the poison pill).
	e.seedEvent(t, "er1x", "r1", "c1",
		`{"resultId":"r1","caseId":"c1","status":"failed"}`)
	e.poll(t) // must not error — the whole point

	// A keeps the primary; B's routing is visible as a custom-kind
	// evidence row (never a second match, never a steal).
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'match'`, dA.ID); got != 1 {
		t.Fatalf("the live path must KEEP the existing primary on A: %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'custom'`, dB.ID); got != 1 {
		t.Fatalf("the tier-0 routing must land as a custom-kind evidence link on B: %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND link_kind = 'match'`); got != 1 {
		t.Fatalf("exactly one match link per result (the partial unique's law): %d", got)
	}
	// FIX 8: match_count bumped ONLY for the link that landed (the
	// custom evidence row counts once; the skipped attach never did).
	if got := e.count(t, `SELECT match_count FROM custom_patterns WHERE id = ?`, p.ID); got != 1 {
		t.Fatalf("match_count must count exactly the written link: %d", got)
	}

	// A NEW failure of the shape attaches to B (tier-0 outranks the
	// suppressed computed shape) — and bumps again.
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dB.ID); got != 1 {
		t.Fatalf("the new failure must attach to the custom's target: %d", got)
	}
	if got := e.count(t, `SELECT match_count FROM custom_patterns WHERE id = ?`, p.ID); got != 2 {
		t.Fatalf("match_count after the real attach: %d", got)
	}

	// FIX 2: the generic backfill over the same owned world must not
	// hard-fail either (the over-split posture, minus the crash).
	if _, err := e.svc.BackfillOccurrences(ctx, "p1", 0); err != nil {
		t.Fatalf("the generic backfill must survive a custom rerouting an owned result: %v", err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'match'`, dA.ID); got != 1 {
		t.Fatalf("the generic backfill must not move the primary: %d", got)
	}
}

// FIX 3 (the missing 2×2 cell): supplement + auto_merge OFF sends
// BOTH — the computed match stays on the computed defect AND the
// target's confirm-gate suggestion mints (even though the ladder
// attached). Confirming that suggestion writes a custom-kind link,
// never a match steal.
func TestFixSupplementOffMintsTargetSuggestion(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom supplement off"
	trace := "at Sup.Code.first (sup.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	dA := e.defectByTitle(t, msg)

	dB, err := e.svc.CreateDefect(ctx, "human", "p1", "the supplement target", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`boom\s+supplement`),
		TargetDefectID: strPtr(dB.ID),
		Mode:           strPtr(ModeSupplement),
		AutoMerge:      boolPtr(false),
	}); err != nil {
		t.Fatal(err)
	}

	// A NEW failure of the shape: the computed defect keeps the match
	// (supplement), B gets NO custom link yet (auto_merge off), and the
	// target's suggestion EXISTS (pre-fix: nothing reached B at all —
	// the attach swallowed the mint).
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dA.ID); got != 2 {
		t.Fatalf("the computed defect keeps receiving (supplement): %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ?`, dB.ID); got != 0 {
		t.Fatalf("auto_merge off must not write B's link before the confirm: %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE defect_id = ? AND state = 'open' AND proposed_by = 'custom'`, dB.ID); got != 1 {
		t.Fatalf("the target's confirm-gate suggestion must mint beside the computed attach: %d", got)
	}

	// The confirm: B's evidence lands as a CUSTOM-kind link — never a
	// match steal (fix 1's law).
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	var sgID string
	for _, it := range items {
		if it.DefectID == dB.ID && it.ProposedBy == "custom" {
			sgID = it.ID
		}
	}
	if sgID == "" {
		t.Fatal("harness: the custom-proposed suggestion must be listable")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'custom'`, dB.ID); got != 1 {
		t.Fatalf("the confirm must write B's custom-kind link: %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'match'`, dB.ID); got != 0 {
		t.Fatalf("the confirm must never steal the match from the computed defect: %d", got)
	}

	// FIX 4: clearing the supplement custom releases ITS custom links
	// and never touches the computed matches (pre-fix: the match walk
	// churned A's primaries while B's evidence lingered).
	pats, err := e.svc.ListCustomPatterns(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pats {
		if p.TargetDefectID == dB.ID && p.Mode == ModeSupplement {
			if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'custom'`, dB.ID); got != 0 {
		t.Fatalf("the cleared supplement's custom link must be GONE: %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'match'`, dA.ID); got != 1 {
		t.Fatalf("the computed match must survive the supplement's clear untouched: %d", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dA.ID); got != 2 {
		t.Fatalf("the computed defect's history must not churn: %d", got)
	}
}

// FIX 5: creating a supplement custom runs NO replace-style narrowing
// — a FIXED target with its own occurrence stays fixed (pre-fix: the
// narrowing detached and re-resolved it, reopening the defect).
func TestFixSupplementCreateNeverReopensFixedTarget(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	// The baseline result primes the project (the harness's world).
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)

	msg := "boom fixed stays fixed"
	trace := "at Fix.Code.first (fix.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)

	// The target owns the shape outright (confirm-into), then goes
	// FIXED with its occurrence in place.
	dT, err := e.svc.CreateDefect(ctx, "human", "p1", "the fixed target", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ConfirmSuggestionInto(ctx, "human", "p1", sg.ID, dT.ID, ""); err != nil {
		t.Fatal(err)
	}
	// The machine's order: new → known → fixed.
	if _, err := e.svc.Transition(ctx, "human", "p1", dT.ID, "known", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Transition(ctx, "human", "p1", dT.ID, "fixed", ""); err != nil {
		t.Fatal(err)
	}

	// A supplement custom with a regex that does NOT match the target's
	// occurrence: pre-fix the narrowing detached r1, re-resolved it
	// through the ladder (the target's own shape), re-attached it, and
	// the recurrence rule REOPENED the fixed defect.
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`zzz-never-matches-anything`),
		TargetDefectID: strPtr(dT.ID),
		Mode:           strPtr(ModeSupplement),
	}); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT state FROM defects WHERE id = ?`), dT.ID).Scan(&state); err != nil || state != "fixed" {
		t.Fatalf("the supplement create must not reopen the fixed target: state=%q err=%v", state, err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'match'`, dT.ID); got != 1 {
		t.Fatalf("the fixed target keeps its occurrence: %d", got)
	}

	// The replace twin still narrows (the law did not move): a replace
	// custom with a MATCHING regex keeps the occurrence under the
	// pattern (the narrowing only splits what the pair no longer
	// claims).
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		TraceRe:        strPtr(`fix\.code\.first`),
		TargetDefectID: strPtr(dT.ID),
	}); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'match'`, dT.ID); got != 1 {
		t.Fatalf("harness: the matching replace custom keeps the occurrence: %d", got)
	}
}

// FIX 7: delete + re-create a standalone pattern with the same regex
// reuses (or reactivates) the existing pattern-born defect — never a
// second defect on the same pattern hash.
func TestFixStandaloneRecreateReusesPatternBornDefect(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)

	re := `(?i)recreate\s+me`
	p1, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(re)})
	if err != nil {
		t.Fatal(err)
	}
	fp := patternFingerprintOf(re, "")
	if got := e.count(t, `SELECT COUNT(*) FROM defects WHERE project_id = 'p1' AND fingerprint = ? AND fp_type = 'message'`, fp); got != 1 {
		t.Fatalf("harness: the pattern-born defect must exist: %d", got)
	}
	if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", p1.ID); err != nil {
		t.Fatal(err)
	}

	// Re-create the SAME regex: the hash's defect is reused (alive by
	// the standalone-clear ruling), never forked.
	p2, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(re)})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defects WHERE project_id = 'p1' AND fingerprint = ? AND fp_type = 'message'`, fp); got != 1 {
		t.Fatalf("re-create must REUSE the pattern-born defect (one hash, one defect): %d", got)
	}
	e.seedResultFull(t, "r1", "c1", "failed", "Recreate me now", "at R (r.ts:1)")
	e.poll(t)
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences o JOIN defects d ON d.id = o.defect_id
		WHERE d.fingerprint = ? AND o.link_kind = 'match'`, fp); got != 1 {
		t.Fatalf("the reused pattern-born defect must receive the failure: %d", got)
	}

	// The voided twin: an invalid pattern-born defect REACTIVATES on
	// re-create (it must be able to match again).
	var dID string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT id FROM defects WHERE project_id = 'p1' AND fingerprint = ?`), fp).Scan(&dID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Transition(ctx, "human", "p1", dID, "invalid", ""); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", p2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(re)}); err != nil {
		t.Fatal(err)
	}
	var state string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT state FROM defects WHERE id = ?`), dID).Scan(&state); err != nil || state != "new" {
		t.Fatalf("the voided pattern-born defect must reactivate on re-create: state=%q err=%v", state, err)
	}
}

// FIX 8: the pattern backfill MOVES an owned result onto the pattern's
// target (the re-triage delete-then-attach + recount — the spec's
// scenario), bumps match_count only for links actually written, and
// stays idempotent under a re-run.
func TestFixPatternBackfillMovesOwnedResult(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom backfill move"
	trace := "at Bf.Code.first (bf.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	dA := e.defectByTitle(t, msg)

	dB, err := e.svc.CreateDefect(ctx, "human", "p1", "the backfill target", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`boom\s+backfill`),
		TargetDefectID: strPtr(dB.ID),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT match_count FROM custom_patterns WHERE id = ?`, p.ID); got != 0 {
		t.Fatalf("the create must not bump match_count (nothing routed yet): %d", got)
	}

	if _, err := e.svc.StartPatternBackfill(ctx, "human", "p1", p.ID); err != nil {
		t.Fatal(err)
	}
	st := e.awaitBackfill(t, p.ID)
	// THE MOVE: r1's primary is B's now, A released, both recounted.
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'match'`, dB.ID); got != 1 {
		t.Fatalf("the backfill must MOVE the owned result onto the pattern's target: %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ?`, dA.ID); got != 0 {
		t.Fatalf("the moved-from defect must lose the link: %d", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dA.ID); got != 0 {
		t.Fatalf("the loser's counter must recount: %d", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dB.ID); got != 1 {
		t.Fatalf("the winner's counter must recount: %d", got)
	}
	if got := e.count(t, `SELECT match_count FROM custom_patterns WHERE id = ?`, p.ID); got != 1 {
		t.Fatalf("match_count must count the moved link exactly once: %d", got)
	}
	if st.Attached != 1 {
		t.Fatalf("the backfill status must report the move as an attach: %d", st.Attached)
	}

	// Idempotent: a re-run attaches nothing and never double-counts.
	if _, err := e.svc.StartPatternBackfill(ctx, "human", "p1", p.ID); err != nil {
		t.Fatal(err)
	}
	e.awaitBackfill(t, p.ID)
	if got := e.count(t, `SELECT match_count FROM custom_patterns WHERE id = ?`, p.ID); got != 1 {
		t.Fatalf("the re-run must not inflate match_count: %d", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dB.ID); got != 1 {
		t.Fatalf("the re-run must not double-count occurrences: %d", got)
	}
}

// FIX 9: PUT /defects/{id}/pattern on a defect whose only custom is a
// supplement sets mode='replace' (the verb IS replace by law) — never
// the wrong gate on a supplement-only defect.
func TestFixDefectPatternVerbForcesReplaceMode(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)

	dB, err := e.svc.CreateDefect(ctx, "human", "p1", "supplement only target", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`verb\s+supplement`),
		TargetDefectID: strPtr(dB.ID),
		Mode:           strPtr(ModeSupplement),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", dB.ID, `verb\s+replace`, "", ""); err != nil {
		t.Fatal(err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM custom_patterns WHERE target_defect_id = ? AND mode = 'replace' AND active = 1`, dB.ID); got != 1 {
		t.Fatalf("the delegated PUT must flip the custom to replace mode: %d", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, dB.ID); got != 1 {
		t.Fatalf("the replace gate must sit on the verb's target now: %d", got)
	}
}

// FIX 10: retargeting a ref'd custom to standalone is a 400 (the
// pattern-born defect for the hash would not exist — a dead pattern).
func TestFixRetargetToStandaloneRefused(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)

	dB, err := e.svc.CreateDefect(ctx, "human", "p1", "retarget source target", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`retarget\s+me`),
		TargetDefectID: strPtr(dB.ID),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.UpdateCustomPattern(ctx, "human", "p1", p.ID, CustomPatternInput{TargetDefectID: strPtr("")})
	var apiErr *ingest.APIError
	if err == nil || !errors.As(err, &apiErr) || apiErr.Status != 400 {
		t.Fatalf("retarget to standalone must be a 400, got %v", err)
	}
}

// FIX 11: a reactivation that collides with another active pattern on
// the same pair answers the honest 409 (pre-fix: the dedup probe only
// ran on regex changes — the reactivation hit the raw unique index and
// 500'd).
func TestFixReactivationDedupIs409(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)

	p1, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`dedup\s+race`)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", p1.ID, CustomPatternInput{Active: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}
	p2, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`dedup\s+race`)})
	if err != nil {
		t.Fatal(err)
	}
	if p2.ID == p1.ID {
		t.Fatal("harness: the re-created pattern must be a second row")
	}
	_, err = e.svc.UpdateCustomPattern(ctx, "human", "p1", p1.ID, CustomPatternInput{Active: boolPtr(true)})
	var apiErr *ingest.APIError
	if err == nil || !errors.As(err, &apiErr) || apiErr.Status != 409 {
		t.Fatalf("the colliding reactivation must be a 409 naming the pair, got %v", err)
	}
	if apiErr != nil && !strings.Contains(apiErr.Message, p2.ID) {
		t.Fatalf("the 409 must point at the existing pattern %s: %s", p2.ID, apiErr.Message)
	}
}

// FIX 12: manual/custom evidence links are NOT occurrences on the read
// planes — the counter, the evidence list and the timeline count match
// links only; the result's defect-links list remains the evidence
// surface.
func TestFixReadPathsCountMatchLinksOnly(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom evidence not occurrence"
	trace := "at Ev.Code.first (ev.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	dA := e.defectByTitle(t, msg)

	// The manual secondary: a second defect linked to the SAME result.
	dC, err := e.svc.CreateDefect(ctx, "human", "p1", "the manual witness", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AttachResultDefect(ctx, "human", "p1", "r1", dC.ID, ""); err != nil {
		t.Fatal(err)
	}

	// The counter and the evidence list: match links only.
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dC.ID); got != 0 {
		t.Fatalf("a manual link is evidence, not an occurrence: %d", got)
	}
	page, err := e.svc.ListDefectOccurrences(ctx, "p1", dC.ID, "", "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 {
		t.Fatalf("the occurrence evidence list must not count the manual link: %d", page.Total)
	}
	// The timeline: no occurrence ticks for the witness (its linked
	// case may surface the RUN, but the occurrence counts stay 0).
	ticks, err := e.svc.DefectTimeline(ctx, "p1", dC.ID, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range ticks {
		if tk.Occurrences != 0 || tk.LatestOccurrences != 0 {
			t.Fatalf("the timeline must count match links only: %+v", tk)
		}
	}
	// The evidence surface: the result's defect-links list shows BOTH
	// (the primary first, the manual row visible).
	links, err := e.svc.ListResultDefects(ctx, "p1", "r1")
	if err != nil {
		t.Fatal(err)
	}
	var sawMatch, sawManual bool
	for _, l := range links {
		if l.DefectID == dA.ID && l.Kind == LinkMatch {
			sawMatch = true
		}
		if l.DefectID == dC.ID && l.Kind == LinkManual {
			sawManual = true
		}
	}
	if !sawMatch || !sawManual {
		t.Fatalf("the result's defect-links list must show the primary and the evidence: %+v", links)
	}
	// The owner's shape stays honest: the primary defect's counts are
	// unchanged by the evidence row.
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dA.ID); got != 1 {
		t.Fatalf("the primary's occurrence count must not double: %d", got)
	}
}

// TestFixSupplementOffNoChurn pins the re-review's spot 1a: a later
// failure of the shape must NEVER let the suppress step resolve B's
// custom-proposed suggestion as "confirmed onto A by system" — the
// gate stays open for a human, and each failure's suggestion is its
// own row (pre-fix: r2's gate was falsely confirmed onto A, then a
// fresh one minted — history claimed something nobody did).
func TestFixSupplementOffNoChurn(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "churn supplement off"
	trace := "at Churn.Code.first (churn.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	dA := e.defectByTitle(t, msg)

	dB, err := e.svc.CreateDefect(ctx, "human", "p1", "the churn target", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`churn\s+supplement`),
		TargetDefectID: strPtr(dB.ID),
		Mode:           strPtr(ModeSupplement),
		AutoMerge:      boolPtr(false),
	}); err != nil {
		t.Fatal(err)
	}

	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	e.seedResultFull(t, "r3", "c3", "failed", msg, trace)
	e.poll(t)

	// The suppress step must never have touched the custom-proposed rows.
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE proposed_by = 'custom' AND resolved_by = 'system'`); got != 0 {
		t.Fatalf("the system must never resolve a custom-proposed suggestion: %d", got)
	}
	// B's gate stays open for a human (one live row — the latest
	// failure's; the fingerprint suggestion model keeps the newest).
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE defect_id = ? AND state = 'open' AND proposed_by = 'custom'`, dB.ID); got != 1 {
		t.Fatalf("B's confirm gate must hold exactly one open row: %d", got)
	}
	// And the computed defect kept every match.
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dA.ID); got != 3 {
		t.Fatalf("the computed defect keeps all three: %d", got)
	}
}

// TestFixSupplementOffNoSelfMint pins the re-review's spot 1b: when
// the computed attach lands on the TARGET ITSELF, no suggestion mints
// (a confirm gate for a result already matched to B is noise).
func TestFixSupplementOffNoSelfMint(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "self mint supplement"
	trace := "at SelfMint.Code.first (self.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	dB := e.defectByTitle(t, msg) // the computed defect IS the target

	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`self\s+mint`),
		TargetDefectID: strPtr(dB.ID),
		Mode:           strPtr(ModeSupplement),
		AutoMerge:      boolPtr(false),
	}); err != nil {
		t.Fatal(err)
	}

	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)

	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE defect_id = ? AND state = 'open' AND proposed_by = 'custom'`, dB.ID); got != 0 {
		t.Fatalf("no gate may mint when the attach already landed on the target: %d", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, dB.ID); got != 2 {
		t.Fatalf("the target keeps receiving as the computed defect: %d", got)
	}
}
