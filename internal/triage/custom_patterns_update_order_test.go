package triage

import (
	"context"
	"testing"
)

// openspec fix-pattern-update-order, pin U1.
//
// THE LAW. The editor's save writes the edited row BEFORE its narrowing
// re-matches any occurrence, so the re-match reads the edited pair: the
// split-off occurrence stays split, its claims stay released, the
// pattern's match_count is not bumped for it, and the save reports and
// audits only what stays released.

// TestPatternUpdateSplitStaysSplit is U1. D's ONLY active replace custom
// (a wildcard trace) matches the occurrences of shapes A (r1) and B
// (r2). The editor narrows the trace to match A only.
func TestPatternUpdateSplitStaysSplit(t *testing.T) {
	w := newPSDWorld(t, false)
	ctx := context.Background()
	e := w.e

	before := w.claimsOf(t, w.d.ID)
	matchBefore := e.count(t, `SELECT match_count FROM custom_patterns WHERE id = ?`, w.custom)
	w.rec.reset()
	if _, err := e.svc.UpdateCustomPattern(ctx, "human", "p1", w.custom, CustomPatternInput{
		TraceRe: strPtr(psdNarrow), ConfirmBreadth: true}); err != nil {
		t.Fatal(err)
	}
	after := w.claimsOf(t, w.d.ID)

	// (a) one occurrence left, and B's result holds no match link to D
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND link_kind = 'match'`, w.d.ID); got != 1 {
		t.Errorf("(a) the split stays split: D holds %d match occurrences, want 1", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = 'r2'`, w.d.ID); got != 0 {
		t.Errorf("(a) B's result r2 is linked to D again (%d links)", got)
	}

	// (b) B's pre-save claims on D are absent: the claims D held before
	// and no longer holds are B's (A's stay), and there is at least one.
	gone := map[string]bool{}
	for k := range before {
		if !after[k] {
			gone[k] = true
		}
	}
	for k := range after {
		if !before[k] {
			t.Errorf("(b) the save registered a claim D never held: %s", k)
		}
	}
	if len(gone) == 0 {
		t.Errorf("(b) B's claims are back in the registry: before=%v after=%v", before, after)
	}

	// (c) at least one release row; each names an absent claim; their
	// count equals the summary's released.
	rows := w.rec.of("defect.fingerprint_claim.release")
	if len(rows) == 0 {
		t.Errorf("(c) the save emitted no release row: %+v", w.rec.rows)
	}
	for _, r := range rows {
		fp, _ := r.before["fingerprint"].(string)
		ty, _ := r.before["fpType"].(string)
		if !gone[ty+"|"+fp] {
			t.Errorf("(c) a release row names a claim that is not absent: %s|%s (absent: %v)", ty, fp, gone)
		}
	}
	sum := w.rec.of("pattern.update")
	if len(sum) != 1 {
		t.Fatalf("(c) exactly one pattern.update row, got %d", len(sum))
	}
	released, _ := sum[0].after["released"].(float64)
	detached, _ := sum[0].after["detached"].(float64)
	if int(released) != len(rows) {
		t.Errorf("(c) the summary's released=%v differs from the %d release rows", sum[0].after["released"], len(rows))
	}
	if int(detached) != 1 {
		t.Errorf("(c) the summary's detached=%v, want 1", sum[0].after["detached"])
	}

	// (d) the pattern's match_count is not bumped for the split-off result
	if got := e.count(t, `SELECT match_count FROM custom_patterns WHERE id = ?`, w.custom); got != matchBefore {
		t.Errorf("(d) match_count %d -> %d: the re-link counted as a new write", matchBefore, got)
	}

	// (e) OBSERVED AND LOGGED, never gated (design 7): B's result holds
	// an open or dismissed fingerprint suggestion carrying D as its split
	// lineage. Every row read is logged, so the record names them whether
	// or not the row exists.
	srows, err := e.d.Read.QueryContext(ctx, e.d.Rebind(
		`SELECT id, state, kind, COALESCE(defect_id,''), last_result_id, COALESCE(split_from_defect,'')
		 FROM triage_suggestions WHERE project_id = 'p1' AND (result_id = 'r2' OR last_result_id = 'r2')`))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = srows.Close() }()
	found := false
	n := 0
	for srows.Next() {
		var id, state, kind, did, last, split string
		if err := srows.Scan(&id, &state, &kind, &did, &last, &split); err != nil {
			t.Fatal(err)
		}
		n++
		t.Logf("(e) OBSERVATION suggestion row: id=%s state=%s kind=%s defect_id=%q last_result_id=%s split_from_defect=%q", id, state, kind, did, last, split)
		if kind == "fingerprint" && (state == "open" || state == "dismissed") && last == "r2" && split == w.d.ID {
			found = true
		}
	}
	if err := srows.Err(); err != nil {
		t.Fatal(err)
	}
	t.Logf("(e) OBSERVATION: D=%s; %d suggestion rows for B's result; the open-or-dismissed split-lineage row exists: %v (not gated)", w.d.ID, n, found)
}
