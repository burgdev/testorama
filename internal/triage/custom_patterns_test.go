package triage

// custom_patterns_test.go — the oracle (openspec add-custom-patterns,
// fix 12): the nine scenarios the change is measured by, plus the
// adversarial rounds the dispatch names (the claim release, the
// no-resurrection gate, the link-kind uniqueness). Written against
// the matchEnv harness (the consumer-driven world, never direct row
// surgery except where the adversarial round demands it).

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ids"
)

// patternRow reads one custom_patterns cell for assertions.
func (e *matchEnv) patternCount(t *testing.T, q string, args ...any) int64 {
	t.Helper()
	return e.count(t, q, args...)
}

// awaitBackfill waits for the pattern's backfill job to leave running.
func (e *matchEnv) awaitBackfill(t *testing.T, patternID string) *PatternBackfillStatus {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		st, err := e.svc.PatternBackfillStatusOf(context.Background(), "p1", patternID)
		if err != nil {
			t.Fatal(err)
		}
		if st.State != BackfillRunning {
			if st.State == BackfillFailed {
				t.Fatalf("backfill failed: %s", st.Error)
			}
			return st
		}
		if time.Now().After(deadline) {
			t.Fatal("backfill did not finish in 5s")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// boolPtr / strPtr / intPtr — input pointer helpers.
func boolPtr(b bool) *bool    { return &b }
func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }

// ORACLE 1: a standalone custom + its pattern-born defect in ONE tx.
func TestOracleStandaloneCustomOneTx(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	// The world before: nothing (one seeded result primes the project
	// and gives the matcher a prior world to differ from).
	e.seedResultFull(t, "r0", "c0", "failed", "unrelated baseline", "at Base (b.ts:1)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns`); got != 0 {
		t.Fatalf("harness: custom_patterns not empty (%d)", got)
	}
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`(?i)deadline\s+exceeded`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if p.TargetDefectID != "" || !p.Standalone || !p.AutoMerge {
		t.Fatalf("standalone shape: %+v", p)
	}
	// The pattern-born defect exists NOW (same tx — the create answered
	// with both rows committed): fingerprint = the pattern hash, fp_type
	// message, signature lines = the regex lines, message_key '' (the
	// message-only tier excluded by construction), state new.
	var defectID string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT id FROM defects WHERE project_id = 'p1' AND fingerprint = ? AND fp_type = 'message'`),
		patternFingerprintOf(`(?i)deadline\s+exceeded`, "")).Scan(&defectID); err != nil {
		t.Fatalf("the pattern-born defect must exist in the same tx: %v", err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND message_key = ''
		AND match_source = 'computed' AND state = 'new' AND signature LIKE '%deadline%'`, defectID); got != 1 {
		t.Fatalf("pattern-born defect columns: %d", got)
	}
	// A matching incoming failure attaches to it; a non-matching one does not.
	e.seedResultFull(t, "r1", "c1", "failed", "Deadline exceeded after 30s", "at A (a.ts:1)")
	e.seedResultFull(t, "r2", "c2", "failed", "unrelated boom", "at B (b.ts:1)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, defectID); got != 1 {
		t.Fatalf("matching failure must attach to the pattern-born defect: %d", got)
	}
	var mc int64
	var lma bool
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT match_count, last_matched_at > 0 FROM custom_patterns WHERE id = ?`), p.ID).Scan(&mc, &lma); err != nil || mc != 1 || !lma {
		t.Fatalf("match_count observability must record the routed link: mc=%d lma=%v err=%v", mc, lma, err)
	}
}

// ORACLE 2: customs outrank signatures (tier-0 before the ladder) —
// the replace-mode suppression.
func TestOracleCustomOutranksSignature(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom shared shape"
	trace := "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)

	// A replace custom on D2 claiming the same shape: r2 must land on D2
	// and D1's computed match must be suppressed.
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "the custom holder", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe:      strPtr(`boom\s+shared`),
		TargetDefectID: strPtr(d2.ID),
	}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("the custom's target must claim the failure: %d", got)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d1.ID); got != 1 {
		t.Fatalf("the computed defect keeps its history but gains nothing: %d", got)
	}
	// the no-resurrection gate: the custom's TARGET's own computed shape
	// is abandoned (set on the original target at create time; D1 keeps
	// computing — the custom only suppresses the shapes it MATCHES).
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, d2.ID); got != 1 {
		t.Fatalf("the replace custom must set the gate on its target: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, d1.ID); got != 1 {
		t.Fatalf("a defect the custom does not target keeps computing: %d", got)
	}
}

// ORACLE 3: the claim release on clear (occurrences + aliases
// re-resolve through the ladder).
func TestOracleClaimReleaseOnClear(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom release me"
	traceA := "at Own.Code.first (code.ts:1)\nat Own.Code.second (code.ts:2)"
	traceB := "at Own.Code.first (code.ts:1)\nat Totally.Different (other.ts:9)"

	// D1 owns the traceA shape by computation…
	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)

	// …a replace custom on D2 steals the traceB shape.
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "the thief", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		TraceRe:        strPtr(`totally\.different`),
		TargetDefectID: strPtr(d2.ID),
	}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", msg, traceB)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("the custom must have routed r2 to D2: %d", got)
	}
	// the attach claimed r2's shapes for D2 (the X7 law) — the claims
	// the clear must release.
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_fingerprint_aliases WHERE defect_id = ?`, d2.ID); got == 0 {
		t.Fatal("harness: D2 must hold claims to release")
	}

	// CLEAR: r2 detaches from D2 and finds its natural home — the
	// message tier suggests D1 (the same message, different trace); the
	// aliases release.
	items, err := e.svc.ListCustomPatterns(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("harness: one custom expected, %d", len(items))
	}
	if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", items[0].ID); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 0 {
		t.Fatalf("the cleared custom's occurrences must release: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_fingerprint_aliases WHERE defect_id = ?`, d2.ID); got != 0 {
		t.Fatalf("the cleared custom's claims must release: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2'`); got != 0 {
		t.Fatalf("r2 must be unowned until a human merges: %d", got)
	}
	// the released shape re-entered the queue as a message-tier
	// suggestion onto D1 (the natural home).
	sg2 := e.openFingerprintSuggestion(t)
	if sg2 == nil || sg2.DefectID != d1.ID {
		t.Fatalf("the released occurrence must find its natural home as a suggestion: %+v", sg2)
	}
	// the gate cleared with the custom (no other replace custom routes D2).
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, d2.ID); got != 1 {
		t.Fatalf("the gate must clear on the clear: %d", got)
	}
}

// ORACLE 4: the manual secondary SURVIVES re-triage.
func TestOracleManualSecondarySurvivesRetriage(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msgA := "boom manual witness a"
	msgB := "boom manual witness b"
	traceA := "at Own.Code.first (code.ts:1)\nat Own.Code.second (code.ts:2)"
	traceB := "at Own.Code.first (code.ts:1)\nat Elsewhere.Entirely (other.ts:9)"

	e.seedResultFull(t, "r1", "c1", "failed", msgA, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msgA)

	// D2 exists; r2 lands on it by computation (its own shape — a
	// DIFFERENT message, so the plain confirm creates its own defect
	// rather than riding the message-tier merge).
	e.seedResultFull(t, "r2", "c2", "failed", msgB, traceB)
	e.poll(t)
	sg2 := e.openFingerprintSuggestion(t)
	if sg2 == nil {
		t.Fatal("harness: the second shape must open a suggestion")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg2.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	var d2id string
	if err := e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT defect_id FROM defect_occurrences WHERE result_id = 'r2' AND link_kind = 'match'`)).Scan(&d2id); err != nil {
		t.Fatalf("harness: the traceB shape must be its own defect: %v", err)
	}
	if d2id == d1.ID {
		t.Fatal("harness: the traceB shape must be its own defect")
	}
	d2 := &Defect{ID: d2id}

	// The manual secondary: a human asserts r1 also belongs to a THIRD
	// defect (a pair the move below never touches — the flip law's
	// honest shape: a manual link on the defect that BECOMES the
	// primary is subsumed by the pair's single row, exactly like the
	// custom link).
	d3, err := e.svc.CreateDefect(ctx, "human", "p1", "the manual witness", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AttachResultDefect(ctx, "human", "p1", "r1", d3.ID, ""); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'manual'`, d3.ID); got != 1 {
		t.Fatalf("the manual link must exist: %d", got)
	}
	// the case link rode it (the evidence surface).
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_links WHERE defect_id = ? AND case_id = 'c1'`, d3.ID); got != 1 {
		t.Fatalf("the manual link must link the case: %d", got)
	}

	// A replace custom on D2 now claims r1's shape too — the explicit
	// re-triage pass MOVES the primary; the manual link SURVIVES.
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		TraceRe:        strPtr(`own\.code\.second`),
		TargetDefectID: strPtr(d2.ID),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.StartReTriage(ctx, "human", "p1", d2.ID, "rerun"); err != nil {
		t.Fatal(err)
	}
	awaitRetriage(t, e.svc, d2.ID)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'manual'`, d3.ID); got != 1 {
		t.Fatalf("the manual link must survive the move: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'match'`, d2.ID); got != 1 {
		t.Fatalf("the primary must have moved onto D2: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ?`, d1.ID); got != 0 {
		t.Fatalf("D1 must have lost the primary: %d", got)
	}
	// the recount keyed to the primary: D2 occurrences counts MATCH rows
	// only — r1's moved match link is the one occurrence (r2 was split
	// off by the custom's own narrowing BEFORE the pass; the manual row
	// on D3 is evidence, never an occurrence).
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("the recount counts match rows only: %d", got)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d3.ID); got != 0 {
		t.Fatalf("the manual witness counts no occurrences: %d", got)
	}
	// the manual verb refuses to delete the match row (the primary is
	// automation's)…
	if err := e.svc.DetachResultDefect(ctx, "human", "p1", "r1", d2.ID, ""); err == nil {
		t.Fatal("deleting the MATCH link by hand must refuse")
	}
	// …and the manual link on the third defect detaches cleanly.
	if err := e.svc.DetachResultDefect(ctx, "human", "p1", "r1", d3.ID, ""); err != nil {
		t.Fatalf("the manual link must detach cleanly: %v", err)
	}
}

// ORACLE 5: the no-backfill default (a new pattern attaches only NEW
// results).
func TestOracleNoBackfillDefault(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom preexisting"
	trace := "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msg)

	// A standalone custom matching r1's text: existing results untouched.
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`boom\s+preexisting`),
	})
	if err != nil {
		t.Fatal(err)
	}
	var defectID string
	_ = e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT id FROM defects WHERE fingerprint = ? AND fp_type = 'message'`),
		patternFingerprintOf(`boom\s+preexisting`, "")).Scan(&defectID)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, defectID); got != 0 {
		t.Fatalf("the no-backfill default: existing results must stay untouched, got %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ?`, d.ID); got != 1 {
		t.Fatalf("r1 must keep its computed home: %d", got)
	}
	// NEW incoming matches attach.
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, defectID); got != 1 {
		t.Fatalf("new incoming must attach to the pattern-born defect: %d", got)
	}
	// …and the optional job covers the historical one.
	if _, err := e.svc.StartPatternBackfill(ctx, "human", "p1", p.ID); err != nil {
		t.Fatal(err)
	}
	st := e.awaitBackfill(t, p.ID)
	if st.State != BackfillDone {
		t.Fatalf("backfill state: %+v", st)
	}
	_ = d
}

// ORACLE 6: priority and ties (priority, then created_at).
func TestOraclePriorityAndTies(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "r0", "cz", "passed", "baseline", "at Base (b.ts:1)")
	e.poll(t) // a passed result primes the project without minting queue rows

	d1, err := e.svc.CreateDefect(ctx, "human", "p1", "low prio", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "high prio", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	d3, err := e.svc.CreateDefect(ctx, "human", "p1", "tie older", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	d4, err := e.svc.CreateDefect(ctx, "human", "p1", "tie newer", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	// priority 0 first (older), then priority 10, then two priority 5
	// customs (older wins the tie).
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`tiebreak`), TargetDefectID: strPtr(d3.ID), Priority: intPtr(5)}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`prio\s+winner`), TargetDefectID: strPtr(d1.ID), Priority: intPtr(0)}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`prio\s+winner`), TraceRe: strPtr(`own`), TargetDefectID: strPtr(d2.ID), Priority: intPtr(10)}); err != nil {
		t.Fatal(err)
	}
	// the tie pair: same priority 5, the older (d3's, created first) wins.
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`tiebreak`), TraceRe: strPtr(`own`), TargetDefectID: strPtr(d4.ID), Priority: intPtr(5)}); err != nil {
		t.Fatal(err)
	}

	e.seedResultFull(t, "r1", "c1", "failed", "prio winner at own", "at Own (o.ts:1)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("the higher priority custom must win: %d", got)
	}
	e.seedResultFull(t, "r2", "c2", "failed", "tiebreak at own", "at Own (o.ts:1)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d3.ID); got != 1 {
		t.Fatalf("the tie must break on created_at (older wins): %d", got)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d4.ID); got != 0 {
		t.Fatalf("the newer tie twin must not claim: %d", got)
	}
}

// ORACLE 7: an inactive target skipped; a merged target re-pointed.
func TestOracleTargetStateRules(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "r0", "cz", "passed", "baseline", "at Base (b.ts:1)")
	e.poll(t) // a passed result primes the project without minting queue rows

	msg := "boom target states"
	trace := "at Own.Code.first (code.ts:1)"

	// D1 computed owns the shape (the ladder's fallback).
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)

	// (a) an INVALID target is skipped: the custom routes nothing, the
	// ladder claims.
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "voided holder", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`boom\s+target`), TargetDefectID: strPtr(d2.ID)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Transition(ctx, "human", "p1", d2.ID, StateInvalid, ""); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 0 {
		t.Fatalf("an inactive target must be skipped: %d", got)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d1.ID); got != 2 {
		t.Fatalf("the ladder must claim through the skip: %d", got)
	}

	// (b) a MERGED target re-points: d2 back to known, gains r2's shape
	// via merge... simpler: create d3, merge d2 into d3 — the custom
	// re-points to d3 and routes there.
	if _, err := e.svc.Transition(ctx, "human", "p1", d2.ID, StateNew, ""); err != nil {
		t.Fatal(err)
	}
	d3, err := e.svc.CreateDefect(ctx, "human", "p1", "the survivor", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.MergeDefects(ctx, "human", "p1", d2.ID, d3.ID, "", true); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE id = ? AND target_defect_id = ?`, p.ID, d3.ID); got != 1 {
		t.Fatalf("the custom must re-point to the survivor: %d", got)
	}
	// the survivor's gate NEVER flips (the r3-spot law).
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, d3.ID); got != 1 {
		t.Fatalf("a merge re-point must not flip the survivor: %d", got)
	}
	e.seedResultFull(t, "r3", "c3", "failed", msg, trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d3.ID); got != 1 {
		t.Fatalf("the re-pointed custom must route to the survivor: %d", got)
	}
}

// ORACLE 8: a migrated override defect is NOT matched by its old
// fingerprint shape (the match_source='override' gate survives the
// migration). The migration's copy is SQL; the LAW is the gate —
// pinned here at the engine level (the delegated save is the same
// write the migration performs per row).
func TestOracleMigratedOverrideNoResurrection(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom abandoned shape"
	trace := "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, msg)

	// The override lands as a tier-0 custom (the migration's shape).
	if _, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, `boom\s+abandoned\s+nonsense`, "", ""); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns WHERE target_defect_id = ? AND mode = 'replace' AND active = 1`, d.ID); got != 1 {
		t.Fatalf("the override must live as a custom row: %d", got)
	}
	// The override's narrowing detached r1 (the non-matching pair) — the
	// ABANDONED shape then recurs: no attach, a fresh suggestion — the
	// gate holds (the migration's law: the old fingerprint never
	// re-claims).
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 0 {
		t.Fatalf("the abandoned fingerprint must not resurrect (occurrences = %d)", got)
	}
	if sg2 := e.openFingerprintSuggestion(t); sg2 == nil {
		t.Fatal("the abandoned shape must produce a fresh suggestion")
	}
}

// ORACLE 9: the zero-behavior-change — with ZERO custom_patterns rows
// the attachment world is byte-identical to the pre-change engine (the
// corpus suites pin the shapes; this pins the precondition: no custom,
// no custom behavior — stamps, occurrences, suggestions exactly as the
// historical engine wrote them).
func TestOracleZeroCustomsWorldUnchanged(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msgA := "boom shape a"
	traceA := "at Own.Code.first (code.ts:1)\nat Own.Code.second (code.ts:2)"
	msgB := "boom shape b"

	// The historical corpus flow: two shapes confirmed, a third
	// aggregating a suggestion, a fourth staying a plain miss.
	e.seedResultFull(t, "r1", "c1", "failed", msgA, traceA)
	e.seedResultFull(t, "r2", "c2", "failed", msgA, traceA)
	e.seedResultFull(t, "r3", "c3", "failed", msgB, traceA)
	e.seedResultFull(t, "r4", "c4", "failed", "unique miss", "at Elsewhere (e.ts:1)")
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM custom_patterns`); got != 0 {
		t.Fatalf("precondition: zero customs, got %d", got)
	}
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 3 {
		t.Fatalf("the historical engine opens 3 suggestions (2 shapes + miss), got %d", len(items))
	}
	for _, sg := range items {
		out, cerr := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", "")
		if cerr != nil {
			t.Fatal(cerr)
		}
		// the confirm's members pass converges before the next (r2
		// joins r1's defect — the serialized lane keeps the world
		// deterministic).
		awaitRetriage(t, e.svc, out.DefectID)
	}
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE link_kind = 'match'`); got != 4 {
		t.Fatalf("every failure must hold exactly one match link: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE link_kind <> 'match'`); got != 0 {
		t.Fatalf("no evidence rows in the zero-custom world: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM test_results WHERE defect_id = ''`); got != 0 {
		t.Fatalf("every result must carry the frozen first-match stamp: %d", got)
	}
}

// --- the 2×2, the dedup, the breadth guard, supplement ----------------------

func TestCustomPatternTwoByTwo(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "r0", "cz", "passed", "baseline", "at Base (b.ts:1)")
	e.poll(t) // a passed result primes the project without minting queue rows

	msg := "boom twobytwo"
	trace := "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "the ref target", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	// (row 1) ref + auto_merge on: attaches directly.
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`twobytwo-direct`), TargetDefectID: strPtr(d2.ID), AutoMerge: boolPtr(true)}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", "twobytwo-direct hit", trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("ref+on must attach directly: %d", got)
	}

	// (row 2) ref + auto_merge off: a SUGGESTION on the target.
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`twobytwo-suggest`), TargetDefectID: strPtr(d2.ID), AutoMerge: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r3", "c3", "failed", "twobytwo-suggest hit", trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("ref+off must NOT attach: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open' AND defect_id = ? AND confidence = 'medium' AND proposed_by = 'custom'`, d2.ID); got != 1 {
		t.Fatalf("ref+off must mint a medium suggestion on the target: %d", got)
	}

	// (row 3) standalone + explicit autoMerge: 400 (the ref is needed).
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`twobytwo-standalone`), AutoMerge: boolPtr(true)}); err == nil {
		t.Fatal("standalone + autoMerge must refuse 400")
	} else if !strings.Contains(err.Error(), "reference") {
		t.Fatalf("the refusal must name the missing reference: %v", err)
	}
	// standalone without asking: attaches directly to the pattern-born defect.
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`twobytwo-standalone`)})
	if err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r4", "c4", "failed", "twobytwo-standalone hit", trace)
	e.poll(t)
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences o JOIN defects d ON d.id = o.defect_id
		WHERE o.link_kind = 'match' AND d.fingerprint = ?`, patternFingerprintOf(`twobytwo-standalone`, "")); got != 1 {
		t.Fatalf("standalone must attach to its pattern-born defect: %d", got)
	}
	_ = p
	_ = d1
}

func TestCustomPatternDedup409(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "r0", "cz", "passed", "baseline", "at Base (b.ts:1)")
	e.poll(t) // a passed result primes the project without minting queue rows
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`dedup\s+me`)}); err != nil {
		t.Fatal(err)
	}
	_, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`dedup\s+me`)})
	if err == nil {
		t.Fatal("an identical active pair must refuse 409")
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("the 409 must point at the existing pattern: %v", err)
	}
	// deactivated twins free the pair.
	items, _ := e.svc.ListCustomPatterns(ctx, "p1")
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", items[0].ID, CustomPatternInput{Active: boolPtr(false)}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`dedup\s+me`)}); err != nil {
		t.Fatalf("the freed pair must create: %v", err)
	}
}

func TestCustomPatternBreadthConfirm(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	// 10 failures; a pattern matching ALL of them is 100% > 10%.
	for i := 0; i < 10; i++ {
		e.seedResultFull(t, "r"+strings.Repeat("a", i+1), "c1", "failed", "shared breadth boom", "at Own (o.ts:1)")
	}
	e.poll(t)
	_, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`shared\s+breadth`)})
	if err == nil {
		t.Fatal("a >10% pattern must refuse the breadth confirm")
	}
	var be *BreadthError
	if !asErr(err, &be) {
		t.Fatalf("the refusal must be the breadth error: %v", err)
	}
	if be.Preview().Percent <= 10 {
		t.Fatalf("the preview must carry the numbers: %+v", be.Preview())
	}
	// the confirm answers it.
	if _, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`shared\s+breadth`), ConfirmBreadth: true}); err != nil {
		t.Fatalf("the confirmed breadth must save: %v", err)
	}
}

// asErr is errors.As for the test file's import hygiene.
func asErr[T any](err error, target *T) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(T); ok {
		*target = e
		return true
	}
	return false
}

// THE SUPPLEMENT SCENARIO (the spec's delta): the computed match link
// lands on the computed defect, a custom-kind link on the target;
// clearing the custom releases only the custom link.
func TestSupplementCustomKeepsBoth(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom supplement"
	trace := "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "the supplement witness", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`boom\s+supplement`), TargetDefectID: strPtr(d2.ID), Mode: strPtr(ModeSupplement)})
	if err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", msg, trace)
	e.poll(t)
	// BOTH: the match link on the computed defect…
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'match'`, d1.ID); got != 1 {
		t.Fatalf("the computed match link must stay on the computed defect: %d", got)
	}
	// …and the custom-kind link on the target.
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'custom'`, d2.ID); got != 1 {
		t.Fatalf("the custom-kind link must land on the target: %d", got)
	}
	// the evidence link never counts as an occurrence.
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 0 {
		t.Fatalf("custom links are evidence, not occurrences: %d", got)
	}
	// clearing the custom releases ONLY the custom link.
	if err := e.svc.DeleteCustomPattern(ctx, "human", "p1", p.ID); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defect_occurrences WHERE result_id = 'r2' AND defect_id = ? AND link_kind = 'match'`, d1.ID); got != 1 {
		t.Fatalf("the computed match link must survive the clear: %d", got)
	}
}

// ADVERSARIAL: the link-kind uniqueness — a second match row for one
// result must be impossible (the partial unique), and the flip path
// (custom/manual → match) counts exactly once.
func TestAdversarialLinkKindUniqueness(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom uniqueness"
	trace := "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "second holder", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	// A raw second match row violates the partial unique.
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		 VALUES (?, 'r1', 'p1', 'c1', 'l1', 1, 'match')`), d2.ID); err == nil {
		t.Fatal("a second match row per result must violate the partial unique index")
	}
	// A manual row for the pair is fine…
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		 VALUES (?, 'r1', 'p1', 'c1', 'l1', 1, 'manual')`), d2.ID); err != nil {
		t.Fatalf("a manual evidence row must coexist: %v", err)
	}
	// …and the attach flip upgrades it to match exactly once (the
	// guarded upsert: the replay of an already-match row writes
	// nothing). The flip's PRECONDITION is the move's own order: the
	// foreign match row (d1's) clears first — the partial unique keeps
	// one match per result, so a flip beside a foreign match is exactly
	// the violation the index exists to refuse.
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`DELETE FROM defect_occurrences WHERE result_id = 'r1' AND defect_id = ? AND link_kind = 'match'`), d1.ID); err != nil {
		t.Fatal(err)
	}
	wrote, err := func() (bool, error) {
		tx, err := e.d.Write.BeginTx(ctx, nil)
		if err != nil {
			return false, err
		}
		defer func() { _ = tx.Rollback() }()
		d, derr := e.svc.defectTx(ctx, tx, "p1", d2.ID)
		if derr != nil {
			return false, derr
		}
		w, aerr := e.svc.attachTx(ctx, tx, idsNewSeq(), d, "r1", "c1", "p1", "l1", 1, false, "human")
		if aerr != nil {
			return false, aerr
		}
		if w2 := e.svc.occurrencePairIsMatchTx(ctx, tx, d2.ID, "r1"); !w2 {
			t.Fatal("the flip must land the match kind")
		}
		// the replay: the same attach again writes nothing.
		w2, _ := e.svc.attachTx(ctx, tx, idsNewSeq(), d, "r1", "c1", "p1", "l1", 1, false, "human")
		if w2 {
			t.Fatal("the replay of an already-match row must not write")
		}
		return w, tx.Commit()
	}()
	if err != nil || !wrote {
		t.Fatalf("the custom/manual→match flip must count as a write: wrote=%v err=%v", wrote, err)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, d2.ID); got != 1 {
		t.Fatalf("the flip must bump the counter exactly once: %d", got)
	}
	_ = d1
}

// ADVERSARIAL: the no-resurrection gate's edit transitions —
// supplement→replace sets, replace→supplement clears, the retarget
// maintains both sides, and the standalone rehash keeps occurrences.
func TestAdversarialNoResurrectionEdits(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "r0", "cz", "passed", "baseline", "at Base (b.ts:1)")
	e.poll(t) // a passed result primes the project without minting queue rows

	msg := "boom gate edits"
	trace := "at Own.Code.first (code.ts:1)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, trace)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d1 := e.defectByTitle(t, msg)
	d2, err := e.svc.CreateDefect(ctx, "human", "p1", "the other side", "product", "", nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}

	// supplement first: the target stays computed.
	p, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{
		MessageRe: strPtr(`gate\s+edits`), TargetDefectID: strPtr(d2.ID), Mode: strPtr(ModeSupplement)})
	if err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, d2.ID); got != 1 {
		t.Fatalf("supplement targets stay computed: %d", got)
	}
	// supplement→replace: the gate SETS.
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", p.ID, CustomPatternInput{Mode: strPtr(ModeReplace)}); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, d2.ID); got != 1 {
		t.Fatalf("the supplement→replace edit must set the gate: %d", got)
	}
	// replace→supplement: the gate CLEARS.
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", p.ID, CustomPatternInput{Mode: strPtr(ModeSupplement)}); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, d2.ID); got != 1 {
		t.Fatalf("the replace→supplement edit must clear the gate: %d", got)
	}
	// the retarget: replace onto d1 sets d1, clears when it leaves.
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", p.ID, CustomPatternInput{
		Mode: strPtr(ModeReplace), TargetDefectID: strPtr(d1.ID)}); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, d1.ID); got != 1 {
		t.Fatalf("the retarget onto d1 must set d1's gate: %d", got)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'computed'`, d2.ID); got != 1 {
		t.Fatalf("leaving d2 must clear d2's gate: %d", got)
	}
	// the standalone rehash: edit the regex, the defect's key rewrites
	// and its occurrences keep their links.
	ps, err := e.svc.CreateCustomPattern(ctx, "human", "p1", CustomPatternInput{MessageRe: strPtr(`rehash-1`)})
	if err != nil {
		t.Fatal(err)
	}
	e.seedResultFull(t, "r2", "c2", "failed", "rehash-1 hit", trace)
	e.poll(t)
	var born string
	_ = e.d.Read.QueryRowContext(ctx, e.d.Rebind(
		`SELECT id FROM defects WHERE fingerprint = ? AND fp_type = 'message'`),
		patternFingerprintOf(`rehash-1`, "")).Scan(&born)
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, born); got != 1 {
		t.Fatalf("harness: the pattern-born defect must hold its occurrence: %d", got)
	}
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", ps.ID, CustomPatternInput{MessageRe: strPtr(`rehash-2`)}); err != nil {
		t.Fatal(err)
	}
	if got := e.patternCount(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND fingerprint = ?`,
		born, patternFingerprintOf(`rehash-2`, "")); got != 1 {
		t.Fatalf("the standalone edit must rehash the defect's key: %d", got)
	}
	if got := e.patternCount(t, `SELECT occurrences FROM defects WHERE id = ?`, born); got != 1 {
		t.Fatalf("the rehash must keep the occurrences: %d", got)
	}
}

// idsNewSeq keeps the adversarial round's tx helper tidy.
func idsNewSeq() *ids.EventSequencer { return ids.NewEventSequencer() }
