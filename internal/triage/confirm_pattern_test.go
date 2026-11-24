package triage

// The confirm-with-pattern seam (openspec add-confirm-with-pattern):
// a suggestion's confirm may carry an EDITED signature pattern — the
// draft editor's edit — and the server creates the defect AND its
// pattern in ONE transaction. Written red-first: every behavior here
// failed before the seam existed.
//
// The laws under test:
//   - the pattern APPLIES ON CREATE: the defect is born match_source
//     'override' with the edited pair, and future failures match the
//     OVERRIDE (not the abandoned fingerprint — the ownership rule);
//   - a bad regex rejects clean: 400 and NOTHING created — the
//     suggestion stays open, no defect row exists (transactional);
//   - both sides empty is not an override: 400, same clean world;
//   - a pattern rides ONLY a create: the message-tier merge refuses
//     it honestly (the defect's pattern is an explicit later edit).

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
)

func isStatus400(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("want a 400 rejection, got nil")
	}
	var apiErr *ingest.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("want an *ingest.APIError, got %T: %v", err, err)
	}
	if apiErr.Status != 400 {
		t.Fatalf("want status 400, got %d (%s)", apiErr.Status, apiErr.Message)
	}
}

// TestConfirmWithPatternAppliesOnCreate: the red-first "applies" side —
// the created defect carries the edited pair as its override, the
// triggering occurrence attaches, and the NEXT failure of the same
// shape attaches through the OVERRIDE (engine-level proof the pattern
// owns matching from the first moment).
func TestConfirmWithPatternAppliesOnCreate(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom alpha"
	traceA := "at Own.Code.first (code.ts:1)\nat Own.Code.second (code.ts:2)"
	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("the seeded failure must open a suggestion")
	}

	// The edit: a message-side regex broader than the generated pair
	// (word "alpha" anywhere in the message).
	out, err := e.svc.ConfirmSuggestionWithPattern(ctx, "human", "p1", sg.ID, "", "", "", `(?i)boom\s+alpha`, "")
	if err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom alpha")
	if out.DefectID != d.ID {
		t.Fatalf("confirm created %s, registry knows %s", out.DefectID, d.ID)
	}
	// born overridden: match_source on the defect + the pair on its
	// tier-0 custom row (the override columns retired with 00057).
	if got := e.count(t, `SELECT COUNT(*) FROM defects WHERE id = ? AND match_source = 'override'`, d.ID); got != 1 {
		t.Fatalf("defect not born match_source override (rows: %d)", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM custom_patterns
		 WHERE target_defect_id = ? AND mode = 'replace' AND auto_merge = 1 AND active = 1
		   AND message_re = ? AND trace_re = '' AND created_by = 'human'`, d.ID, `(?i)boom\s+alpha`); got != 1 {
		t.Fatalf("defect not born with the edited pattern (custom rows: %d)", got)
	}
	// the in-memory answer carries the override view (the API answer
	// must not wait for a reload)
	if out.Defect == nil || out.Defect.MatchSource != MatchOverride ||
		out.Defect.PatternOverride == nil || out.Defect.PatternOverride.Message != `(?i)boom\s+alpha` {
		t.Fatalf("ConfirmOutcome.Defect must carry matchSource override + the edited pair, got %+v", out.Defect)
	}
	// the triggering occurrence attached
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = 'r1'`, d.ID); got != 1 {
		t.Fatalf("triggering occurrence not attached (rows: %d)", got)
	}
	// the suggestion resolved confirmed
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE id = ? AND state = 'confirmed' AND defect_id = ?`, sg.ID, d.ID); got != 1 {
		t.Fatalf("suggestion not resolved confirmed onto the defect (rows: %d)", got)
	}

	// The engine proof: a SAME-SHAPE failure (same fingerprint) attaches
	// through the override — and a message the override no longer claims
	// (the narrowed shape) must NOT attach: the abandoned fingerprint is
	// unclaimed (the ownership rule; no resurrection).
	e.seedResultFull(t, "r2", "c2", "failed", msg, traceA)
	e.poll(t)
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = 'r2'`, d.ID); got != 1 {
		t.Fatalf("a same-shape failure must attach through the override (rows: %d)", got)
	}
	e.seedResultFull(t, "r3", "c3", "failed", "boom beta", traceA)
	e.poll(t)
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = 'r3'`, d.ID); got != 0 {
		t.Fatalf("a failure the override does not match must NOT attach: the abandoned fingerprint stays unclaimed (rows: %d)", got)
	}
	if e.openFingerprintSuggestion(t) == nil {
		t.Fatal("the non-matching failure must re-enter triage as a fresh suggestion")
	}
}

// TestConfirmWithPatternBadRegexRejectsClean: the red-first
// transactional side — an invalid pattern rejects with 400 and leaves
// NOTHING behind: no defect, no occurrence, the suggestion still open.
func TestConfirmWithPatternBadRegexRejectsClean(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	e.seedResultFull(t, "r1", "c1", "failed", "boom alpha", "at Own.Code.first (code.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if sg == nil {
		t.Fatal("the seeded failure must open a suggestion")
	}
	before := tableCounts(t, e)

	_, err := e.svc.ConfirmSuggestionWithPattern(ctx, "human", "p1", sg.ID, "", "", "", `(?i)boom (`, "")
	isStatus400(t, err)
	if !strings.Contains(err.Error(), "does not compile") {
		t.Fatalf("the rejection must name the compile failure, got: %v", err)
	}
	// NOTHING created: the whole world is byte-identical (the triage
	// log and audit planes included — a half-executed confirm would
	// leave rows even with the defect rolled back).
	after := tableCounts(t, e)
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("a rejected confirm wrote: %s %s -> %s", k, v, after[k])
		}
	}
	// the suggestion survives OPEN (retryable once the regex is fixed)
	if sg2 := e.openFingerprintSuggestion(t); sg2 == nil || sg2.ID != sg.ID {
		t.Fatal("the suggestion must stay open after a rejected confirm")
	}

	// BOTH sides empty is not an override: same clean 400 (the same law
	// SavePatternOverride pins).
	_, err = e.svc.ConfirmSuggestionWithPattern(ctx, "human", "p1", sg.ID, "", "", "", "", "")
	isStatus400(t, err)
	after2 := tableCounts(t, e)
	for k, v := range before {
		if after2[k] != v {
			t.Fatalf("an empty-pattern confirm wrote: %s %s -> %s", k, v, after2[k])
		}
	}

	// ...and with the pattern fixed, the SAME call succeeds (the 400
	// poisoned nothing).
	if _, err := e.svc.ConfirmSuggestionWithPattern(ctx, "human", "p1", sg.ID, "", "", "", `(?i)boom\s+alpha`, ""); err != nil {
		t.Fatalf("confirm must succeed once the pattern compiles: %v", err)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM custom_patterns WHERE active = 1 AND message_re = ?`, `(?i)boom\s+alpha`); got != 1 {
		t.Fatalf("the retried confirm must create the overridden defect (rows: %d)", got)
	}
}

// TestConfirmWithPatternRefusesNonCreatePaths: a pattern rides ONLY a
// confirm that creates a defect. The message-tier merge (a suggestion
// with a candidate defectId) refuses it honestly — the merge never
// rewrites another defect's matching.
func TestConfirmWithPatternRefusesNonCreatePaths(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	// The candidate defect: confirm the first shape computed.
	e.seedResultFull(t, "r1", "c1", "failed", "boom alpha", "at Own.Code.first (code.ts:1)")
	e.poll(t)
	sgA := e.openFingerprintSuggestion(t)
	if sgA == nil {
		t.Fatal("the first failure must open a suggestion")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgA.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}

	// The message-tier suggestion: same normalized message, different
	// surviving trace — confidence medium, defectId pinned to the
	// candidate.
	e.seedResultFull(t, "r2", "c2", "failed", "boom alpha", "at Totally.Different (other.ts:9)")
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if sgB == nil {
		t.Fatal("the second shape must open a suggestion")
	}
	if sgB.Confidence != ConfidenceMedium || sgB.DefectID == "" {
		t.Fatalf("want a message-tier suggestion (medium + defectId), got confidence %q defectId %q", sgB.Confidence, sgB.DefectID)
	}
	before := tableCounts(t, e)
	_, err := e.svc.ConfirmSuggestionWithPattern(ctx, "human", "p1", sgB.ID, "", "", "", `(?i)boom\s+alpha`, "")
	isStatus400(t, err)
	after := tableCounts(t, e)
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("a refused pattern-confirm wrote: %s %s -> %s", k, v, after[k])
		}
	}
	// the suggestion stays open for the plain merge
	if sgB2 := e.openFingerprintSuggestion(t); sgB2 == nil || sgB2.ID != sgB.ID {
		t.Fatal("the message-tier suggestion must stay open after the refusal")
	}
}
