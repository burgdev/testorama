package triage

// D0 unit battery (openspec add-defect-view-refactoring R1): the
// read-only pattern preview's three buckets and its NO-WRITE posture,
// the case-runs grouped rail (match flags, body digests vs base, delta
// envelope, keyset paging, hidden-run exclusion), and the absorb-attach
// fix's adversarial shape at the service seam. The HTTP plane (scopes,
// foreign ids, byte-identical 404s) lives in
// internal/server/it_defectview_d0_test.go.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// tableCounts snapshots every table a rogue write could touch — row
// counts PLUS the event/outbox/audit planes and full-row checksums of
// defects/defect_occurrences, so an UPDATE that leaves counts intact
// (updated_at bumps, state flips, occurrence rewrites) cannot pass
// unnoticed either.
func tableCounts(t *testing.T, e *matchEnv) map[string]string {
	t.Helper()
	snap := map[string]string{
		"defects":            fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM defects`)),
		"defect_occurrences": fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM defect_occurrences`)),
		"defect_links":       fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM defect_links`)),
		"triage_suggestions": fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM triage_suggestions`)),
		"mutes":              fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM mutes`)),
		"triage":             fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM triage`)),
		"test_results":       fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM test_results`)),
		"event_outbox":       fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM event_outbox`)),
		"audit_log":          fmt.Sprint(e.count(t, `SELECT COUNT(*) FROM audit_log`)),
	}
	snap["checksum:defects"] = checksumTable(t, e,
		`SELECT * FROM defects ORDER BY id`)
	snap["checksum:defect_occurrences"] = checksumTable(t, e,
		`SELECT * FROM defect_occurrences ORDER BY defect_id, result_id`)
	return snap
}

// checksumTable folds every column of every row into one sha256 digest.
func checksumTable(t *testing.T, e *matchEnv, q string) string {
	t.Helper()
	rows, err := e.d.Read.QueryContext(context.Background(), q)
	if err != nil {
		t.Fatalf("checksum %q: %v", q, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("checksum columns %q: %v", q, err)
	}
	h := sha256.New()
	raw := make([]any, len(cols))
	for i := range raw {
		raw[i] = new([]byte)
	}
	for rows.Next() {
		if err := rows.Scan(raw...); err != nil {
			t.Fatalf("checksum scan %q: %v", q, err)
		}
		for i, c := range cols {
			fmt.Fprintf(h, "%s=%x;", c, *raw[i].(*[]byte))
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("checksum %q: %v", q, err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// TestPatternPreviewBuckets: the three buckets against a hand-built
// world — own occurrence that detaches, open suggestion that absorbs,
// other-defect failure that also matches (with the owning-defect count)
// — and the counts are exact while a save is the only thing that writes.
func TestPatternPreviewBuckets(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom alpha"
	traceA := "at Own.Code.first (code.ts:1)\nat Own.Code.second (code.ts:2)"
	traceB := "at Own.Code.first (code.ts:1)\nat Totally.Different (other.ts:9)"

	// D: the defect under edit (traceA shape).
	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom alpha")

	// An open suggestion of the traceB shape (would absorb on broaden).
	e.seedResultFull(t, "r2", "c2", "failed", msg, traceB)
	e.poll(t)
	if e.openFingerprintSuggestion(t) == nil {
		t.Fatal("traceB failure must open a suggestion")
	}

	// A DIFFERENT defect owning a failure the broadened pattern would
	// also match (the merge nudge bucket): the beta defect, confirmed
	// from its own suggestion before D broadens anywhere near it.
	e.seedResultFull(t, "r3", "c3", "failed", "boom beta", "at Other.Place (x.ts:1)")
	e.poll(t)
	sgB := e.openFingerprintSuggestion(t)
	if sgB == nil {
		t.Fatal("beta failure must open a suggestion")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgB.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}

	// NARROW preview (alpha-only message + traceA trace): r1 stays (no
	// detach), no absorb, and the beta failure does not match.
	out, err := e.svc.PatternPreview(ctx, "p1", d.ID, `boom\s+alpha`, `own\.code\.second`)
	if err != nil {
		t.Fatal(err)
	}
	if out.WouldDetach.Count != 0 || out.WouldAbsorb.Count != 0 || out.WouldAlsoMatch.Count != 0 {
		t.Fatalf("narrow preview must be all-zero: %+v", out)
	}

	// BROADEN preview (any boom message): no detach, the traceB
	// suggestion absorbs, and the beta failure (owned by the other
	// defect) also matches — owned by exactly 1 other defect.
	before := tableCounts(t, e)
	out, err = e.svc.PatternPreview(ctx, "p1", d.ID, `boom`, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.WouldDetach.Count != 0 {
		t.Fatalf("broaden preview: detach = %d, want 0", out.WouldDetach.Count)
	}
	if out.WouldAbsorb.Count != 1 || len(out.WouldAbsorb.SampleRids) != 1 {
		t.Fatalf("broaden preview: absorb = %d (%v), want 1", out.WouldAbsorb.Count, out.WouldAbsorb.SampleRids)
	}
	if out.WouldAlsoMatch.Count != 1 || out.WouldAlsoMatch.Defects != 1 {
		t.Fatalf("broaden preview: also-match = %+v, want 1 result owned by 1 defect", out.WouldAlsoMatch)
	}
	// READ-ONLY: no row count, checksum, event, outbox or audit row may
	// move.
	after := tableCounts(t, e)
	for tbl, n := range before {
		if after[tbl] != n {
			t.Fatalf("preview wrote %s: %s -> %s (read-only surface)", tbl, n, after[tbl])
		}
	}

	// NARROWER preview (message matches, trace excludes r1): r1 detaches.
	out, err = e.svc.PatternPreview(ctx, "p1", d.ID, `boom\s+alpha`, `never\.present`)
	if err != nil {
		t.Fatal(err)
	}
	if out.WouldDetach.Count != 1 || len(out.WouldDetach.SampleRids) != 1 || out.WouldDetach.SampleRids[0] != "r1" {
		t.Fatalf("narrowing preview must detach r1: %+v", out.WouldDetach)
	}
}

// TestPatternPreviewValidation: the same input contract as the save.
func TestPatternPreviewValidation(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()
	e.seedResultFull(t, "r1", "c1", "failed", "boom", "trace")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom")
	if _, err := e.svc.PatternPreview(ctx, "p1", d.ID, "", ""); err == nil {
		t.Fatal("both-empty pair must refuse")
	}
	if _, err := e.svc.PatternPreview(ctx, "p1", d.ID, "boom(", ""); err == nil {
		t.Fatal("uncompilable regex must refuse")
	}
	if _, err := e.svc.PatternPreview(ctx, "p1", "dfc_nope", "x", ""); err == nil {
		t.Fatal("unknown defect must 404")
	}
}

// TestDefectCaseRuns: the sketch's own scenario — one case, four runs
// (pass, fail-match, broken, fail-match) — plus paging, base
// resolution, the delta envelope and hidden-run exclusion.
func TestDefectCaseRuns(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	// Runs need real created_at ordering: stamp each before its results
	// (the project row must exist before any run lands — the FK).
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`); err != nil {
		t.Fatal(err)
	}
	run := func(id string, at int64) {
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT OR IGNORE INTO testruns (id, project_id, created_at, cnt_total) VALUES (?, 'p1', ?, 10)`, id, at); err != nil {
			t.Fatal(err)
		}
	}
	run("l1", 1000)
	run("l2", 2000)
	run("l3", 3000)
	run("l4", 4000)

	// The case under test runs in all four runs.
	// The case under test runs in all four runs. res/occ take the case
	// id: the D0 fix-round probes add more cases to the same world.
	res := func(caseID, resultID, runID, status, message, trace string, at int64) {
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
			 VALUES (?, 'p1', ?, 'full-name-hash', ?, ?, ?)`), caseID, "sk-"+caseID, "Suite."+caseID, caseID, at); err != nil {
			t.Fatal(err)
		}
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, message, trace, created_at, is_latest)
			 VALUES (abs(random()), ?, ?, 'p1', ?, 'f.json', 1, ?, ?, ?, ?, 1)`),
			resultID, runID, caseID, status, message, trace, at); err != nil {
			t.Fatal(err)
		}
	}

	// Seed the DEFECT with an occurrence of run l1's failure (the
	// sketch's base mark), then hand-place the rest.
	e.seedResultFull(t, "seedr", "sc", "failed", "boom alpha", "at Own.Code.first (code.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom alpha")
	// THE PASS'S OWN COMPLETION (add-test-strategy 6.3; law L1: no oracle
	// waits on a transient state). The confirm kicked the detached
	// members pass (service.go: an attach-only replay over the project's
	// failures of the confirmed shape), and cr1 below IS that shape: a
	// pass still running would attach cr1 between the test's own result
	// insert and its hand-placed occurrence, and the second insert of
	// the pair fails on the match link's unique constraint (the ledger:
	// one whole-package pass in ten). The wait reads the pass's state off
	// running, which the pass publishes only after its last chunk
	// committed (retriage.go, runReTriage); the fixture keeps matching,
	// because the base resolution over matching occurrences is the
	// test's intent (design 6.3's ruling).
	awaitRetriage(t, e.svc, d.ID)

	res("cc", "cr1", "l1", "failed", "boom alpha", "at Own.Code.first (code.ts:1)", 1100)           // match (base itself)
	res("cc", "cr2", "l2", "passed", "", "", 2100)                                                  // no match
	res("cc", "cr3", "l3", "broken", "boom alpha different", "at Own.Code.first (code.ts:1)", 3100) // match, message differs
	res("cc", "cr4", "l4", "failed", "boom alpha", "at Moved.Away (z.ts:9)", 4100)                  // match, trace differs
	// Link the sketch's case so it rides the linked ∪ affected set
	// (the case row exists now — the res() calls above seeded it).
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, 'cc', 1)`, d.ID); err != nil {
		t.Fatal(err)
	}
	// The defect owns cr1, cr3, cr4 as occurrences (deterministic
	// stamps: cr1 is the oldest → the default base).
	occ := func(caseID, rid, runID string, at int64) {
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
			 VALUES (?, ?, 'p1', ?, ?, ?, 'match')`), d.ID, rid, caseID, runID, at); err != nil {
			t.Fatal(err)
		}
	}
	occ("cc", "cr1", "l1", 11)
	occ("cc", "cr3", "l3", 31)
	occ("cc", "cr4", "l4", 41)

	out, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if out.BaseResolved != "oldest" || out.BaseRID != "cr1" {
		t.Fatalf("base resolution: %+v", out)
	}
	var group *CaseRunGroup
	for i := range out.Items {
		if out.Items[i].CaseID == "cc" {
			group = &out.Items[i]
		}
	}
	if group == nil {
		t.Fatalf("the linked case must appear: %+v", out.Items)
	}
	if len(group.Runs) != 4 || group.Matches != 3 {
		t.Fatalf("group shape: runs %d matches %d, want 4 runs 3 matches", len(group.Runs), group.Matches)
	}
	// Newest first: cr4 (match, trace), cr3 (match, message), cr2 (no
	// match, body null), cr1 (match, same).
	if group.Runs[0].RID != "cr4" || group.Runs[0].Body == nil || *group.Runs[0].Body != BodyTrace {
		t.Fatalf("newest row: %+v", group.Runs[0])
	}
	if group.Runs[1].RID != "cr3" || *group.Runs[1].Body != BodyMessage {
		t.Fatalf("broken row: %+v", group.Runs[1])
	}
	if group.Runs[2].RID != "cr2" || group.Runs[2].Match || group.Runs[2].Body != nil {
		t.Fatalf("passed row must be match-less with null body: %+v", group.Runs[2])
	}
	if group.Runs[3].RID != "cr1" || !group.Runs[3].Match || *group.Runs[3].Body != BodySame {
		t.Fatalf("base row: %+v", group.Runs[3])
	}
	// Delta over the whole set: cc contributes failed 2, broken 1,
	// passed 1; the seed case contributes its own failed+match row.
	if out.Delta.Matches != 4 || out.Delta.Failed != 3 || out.Delta.Broken != 1 || out.Delta.Passed != 1 {
		t.Fatalf("delta: %+v", out.Delta)
	}
	if out.Delta.Cases != 2 || out.Delta.Runs != 4 {
		t.Fatalf("delta cases/runs: %+v", out.Delta)
	}

	// Explicit base: cr1 stays the reference; a foreign rid is the
	// honest 400.
	if _, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "cr4", "", 50); err != nil {
		t.Fatalf("explicit base: %v", err)
	}
	if _, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "res_nope", "", 50); err == nil {
		t.Fatal("foreign base must refuse 400")
	}

	// runs=2 window: only the two newest runs per case.
	out, err = e.svc.DefectCaseRuns(ctx, "p1", d.ID, 2, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for i := range out.Items {
		if out.Items[i].CaseID == "cc" && len(out.Items[i].Runs) != 2 {
			t.Fatalf("runs=2 window: %+v", out.Items[i])
		}
	}

	// Keyset paging by case: limit=1 then walk the cursor.
	page1, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page1.Items) != 1 || page1.NextCursor == "" || page1.Total != out.Delta.Cases {
		t.Fatalf("page 1: items %d cursor %q total %d", len(page1.Items), page1.NextCursor, page1.Total)
	}
	page2, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "", page1.NextCursor, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.Items) == 0 || page2.Items[0].CaseID == page1.Items[0].CaseID {
		t.Fatalf("page 2 must advance the case: %+v", page2.Items)
	}
	// A cursor from another walk refuses.
	if _, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 5, "", page1.NextCursor, 1); err == nil {
		t.Fatal("cross-walk cursor must refuse")
	}
	// A cursor built for base=A replayed with base=B refuses too: the
	// fingerprint pins the RESOLVED base — a mid-walk base swap is a
	// different walk, never silently re-paired (D0 fix-round probe).
	pa, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "cr1", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "cr4", pa.NextCursor, 1); err == nil {
		t.Fatal("a base-swapped cursor must refuse (different walk)")
	}

	// --- D0 fix-round probes -------------------------------------------------
	//
	// (i) a case SKIPPED in the recent runs (no rows in l3/l4): its
	// last-N window is PER-CASE — the two newest runs that EXECUTED it
	// (l2 then l1), never "the project's newest runs".
	res("cs", "cs1", "l1", "failed", "boom alpha", "at Own.Code.first (code.ts:1)", 1300)
	res("cs", "cs2", "l2", "passed", "", "", 2300)
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, 'cs', 1)`, d.ID); err != nil {
		t.Fatal(err)
	}
	outS, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 2, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	var gS *CaseRunGroup
	for i := range outS.Items {
		if outS.Items[i].CaseID == "cs" {
			gS = &outS.Items[i]
		}
	}
	if gS == nil || len(gS.Runs) != 2 || gS.Runs[0].RID != "cs2" || gS.Runs[1].RID != "cs1" {
		t.Fatalf("skipped-in-recent-runs case must reach back per-case: %+v", gS)
	}

	// (ii) an over-cap runs= CLAMPS to the cap (100), never silently to
	// the default 20: a case with 25 executing runs shows all 25 under
	// runs=200 (and runs=500 clamps the same way).
	for i := 1; i <= 25; i++ {
		runID := fmt.Sprintf("z%d", i)
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT OR IGNORE INTO testruns (id, project_id, created_at, cnt_total) VALUES (?, 'p1', ?, 10)`),
			runID, int64(5000+i)); err != nil {
			t.Fatal(err)
		}
		res("cz", fmt.Sprintf("cz%d", i), runID, "failed", "boom alpha", "at Own.Code.first (code.ts:1)", int64(6000+i))
	}
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, 'cz', 1)`, d.ID); err != nil {
		t.Fatal(err)
	}
	outZ, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 200, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	var gZ *CaseRunGroup
	for i := range outZ.Items {
		if outZ.Items[i].CaseID == "cz" {
			gZ = &outZ.Items[i]
		}
	}
	if gZ == nil || len(gZ.Runs) != 25 {
		t.Fatalf("runs=200 must clamp to the cap and show all 25 executing runs: %d", len(gZ.Runs))
	}
	outZ5, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 500, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for i := range outZ5.Items {
		if outZ5.Items[i].CaseID == "cz" && len(outZ5.Items[i].Runs) != 25 {
			t.Fatalf("runs=500 must clamp to 100, never silently the default 20: %d runs", len(outZ5.Items[i].Runs))
		}
	}

	// (iii) a RETRIED (case, run) pair: an explicit base naming the
	// EARLIER attempt resolves to the pair's LATEST attempt (the row the
	// rail shows), never a 400 over a superseded rid.
	res("cr", "cr5a", "l4", "failed", "boom alpha first try", "at A.Code (a.ts:1)", 4600)
	res("cr", "cr5b", "l4", "failed", "boom alpha second try", "at B.Code (b.ts:1)", 4700)
	occ("cr", "cr5a", "l4", 46)
	occ("cr", "cr5b", "l4", 47)
	if _, err := e.d.Write.ExecContext(ctx,
		`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, 'cr', 1)`, d.ID); err != nil {
		t.Fatal(err)
	}
	outR, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "cr5a", "", 50)
	if err != nil {
		t.Fatalf("a retried base must resolve, not refuse: %v", err)
	}
	if outR.BaseResolved != "explicit" || outR.BaseRID != "cr5b" {
		t.Fatalf("retried base must resolve to the pair's latest attempt: %s (%s)", outR.BaseRID, outR.BaseResolved)
	}

	// (iv) collation pin: the byte-wise (name, id) sort is the ONE
	// order — the full walk is byte-sorted AND a limit=1 cursor walk
	// visits exactly the same cases in the same order (no skip, no
	// repeat — what a non-C Postgres collation would break at the page
	// boundary, D0 fix-round item 2).
	for _, nm := range []string{"Zeta", "apple", "\u00c1pple"} {
		caseID := "cx-" + nm
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
			 VALUES (?, 'p1', ?, 'full-name-hash', ?, ?, 500)`), caseID, "sk-"+caseID, nm, nm); err != nil {
			t.Fatal(err)
		}
		if _, err := e.d.Write.ExecContext(ctx,
			`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, ?, 1)`, d.ID, caseID); err != nil {
			t.Fatal(err)
		}
	}
	full, err := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "", "", 200)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for i := range full.Items {
		names = append(names, full.Items[i].CaseName)
	}
	sorted := append([]string(nil), names...)
	sort.Strings(sorted)
	for i := range names {
		if names[i] != sorted[i] {
			t.Fatalf("full walk must be byte-wise sorted (collation law): %v", names)
		}
	}
	var walked []string
	cur := ""
	for {
		pg, perr := e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "", cur, 1)
		if perr != nil {
			t.Fatal(perr)
		}
		if len(pg.Items) == 0 {
			break
		}
		walked = append(walked, pg.Items[0].CaseName)
		if pg.NextCursor == "" {
			break
		}
		cur = pg.NextCursor
	}
	if len(walked) != len(names) {
		t.Fatalf("cursor walk must visit every case exactly once: %d vs %d", len(walked), len(names))
	}
	for i := range walked {
		if walked[i] != names[i] {
			t.Fatalf("cursor walk order must equal the full walk (no skip/repeat): %v vs %v", walked, names)
		}
	}

	// Hidden runs are excluded: hide l4 and the row vanishes (match
	// count drops with it).
	if _, err := e.d.Write.ExecContext(ctx, `UPDATE testruns SET hidden = 1 WHERE id = 'l4'`); err != nil {
		t.Fatal(err)
	}
	out, err = e.svc.DefectCaseRuns(ctx, "p1", d.ID, 20, "", "", 50)
	if err != nil {
		t.Fatal(err)
	}
	for i := range out.Items {
		g := &out.Items[i]
		for _, r := range g.Runs {
			if r.TestRunID == "l4" {
				t.Fatalf("hidden run leaked into the rail: %+v", r)
			}
		}
		if g.CaseID == "cc" && (len(g.Runs) != 3 || g.Matches != 2) {
			t.Fatalf("hidden-run exclusion: %+v", g)
		}
	}
}

// TestAbsorbAttachAdversarial: the design's explicit bar — broadening a
// pattern to cover a CURRENT-RUN failure must leave the occurrence row
// AND the case link on the defect after the save, not a drained Queue
// with an unchanged defect (the owner's "I don't see current runs").
func TestAbsorbAttachAdversarial(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	msg := "boom alpha"
	traceA := "at Own.Code.first (code.ts:1)\nat Own.Code.second (code.ts:2)"
	traceB := "at Own.Code.first (code.ts:1)\nat Totally.Different (other.ts:9)"

	// The defect: traceA shape.
	e.seedResultFull(t, "r1", "c1", "failed", msg, traceA)
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom alpha")

	// The current run's failure: traceB shape → an open suggestion
	// pointing nowhere (the queue entry the owner stared at).
	e.seedResultFull(t, "rcur", "ccur", "failed", msg, traceB)
	e.poll(t)
	cur := e.openFingerprintSuggestion(t)
	if cur == nil {
		t.Fatal("the current-run failure must open a suggestion")
	}

	out, err := e.svc.SavePatternOverride(ctx, "human", "p1", d.ID, `boom\s+alpha`, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if out.Absorbed != 1 || out.Attached != 1 {
		t.Fatalf("broaden must absorb AND attach the current run: %+v", out)
	}
	// THE BAR: occurrence row + case link exist after the save.
	if got := e.count(t, `SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = 'rcur'`, d.ID); got != 1 {
		t.Fatalf("current-run occurrence missing after broaden: %d rows", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM defect_links WHERE defect_id = ? AND case_id = 'ccur'`, d.ID); got != 1 {
		t.Fatalf("current-run case link missing after broaden: %d rows", got)
	}
	if got := e.count(t, `SELECT occurrences FROM defects WHERE id = ?`, d.ID); got != 2 {
		t.Fatalf("defect occurrences after broaden = %d, want 2", got)
	}
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE state = 'open'`); got != 0 {
		t.Fatalf("queue must drain: %d open", got)
	}
	// The absorbed row carries its defect pointer — resolved-with-
	// attachment now points at the defect the way ConfirmSuggestion's
	// suppress path does (D0 fix-round: defect_id set on absorb).
	if got := e.count(t, `SELECT COUNT(*) FROM triage_suggestions WHERE id = ? AND state = 'confirmed' AND defect_id = ?`, cur.ID, d.ID); got != 1 {
		t.Fatalf("the absorbed suggestion must carry the defect pointer: %d", got)
	}
}

// TestPatternPreviewRunsWindow: bucket (c) walks exactly the last 20
// runs — a matching failure in the 21st-oldest run stays OUT of the
// merge nudge (D0 fix-round probe: the window cap is a cap).
func TestPatternPreviewRunsWindow(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	// D: the defect under preview.
	e.seedResultFull(t, "r1", "c1", "failed", "boom alpha", "at Own.Code.first (code.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom alpha")

	// A foreign defect F (its seed rides the pipeline's run l1, which
	// the bulk window below leaves OUTSIDE the last 20 runs).
	e.seedResultFull(t, "rf", "cf", "failed", "boom foreign", "at F.Code (f.ts:1)")
	e.poll(t)
	sgF := e.openFingerprintSuggestion(t)
	if sgF == nil {
		t.Fatal("foreign failure must open a suggestion")
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgF.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	f := e.defectByTitle(t, "boom foreign")

	// 21 runs NEWER than l1, each carrying one failure owned by F —
	// the preview pair matches every one of them, but the window keeps
	// only the 20 newest: w1 (the 21st-oldest run) must stay out.
	now := time.Now().UnixMilli()
	if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
		`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		 VALUES ('cw', 'p1', 'sk-cw', 'full-name-hash', 'Suite.cw', 'cw', ?)`), now); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 21; i++ {
		runID := fmt.Sprintf("w%d", i)
		rid := fmt.Sprintf("w-r%d", i)
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT OR IGNORE INTO testruns (id, project_id, created_at, cnt_total) VALUES (?, 'p1', ?, 1)`),
			runID, now+int64(1000+i)); err != nil {
			t.Fatal(err)
		}
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, message, trace, created_at, is_latest)
			 VALUES (abs(random()), ?, ?, 'p1', 'cw', 'f.json', 1, 'failed', ?, 'at F.Code (f.ts:1)', ?, 1)`),
			rid, runID, "boom foreign sample", now+int64(1000+i)); err != nil {
			t.Fatal(err)
		}
		if _, err := e.d.Write.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
			 VALUES (?, ?, 'p1', 'cw', ?, ?, 'match')`), f.ID, rid, runID, now+int64(1000+i)); err != nil {
			t.Fatal(err)
		}
	}

	out, err := e.svc.PatternPreview(ctx, "p1", d.ID, `boom\s+foreign`, "")
	if err != nil {
		t.Fatal(err)
	}
	if out.WouldAlsoMatch.Count != 20 {
		t.Fatalf("the 20-run window must cap the also-match bucket: %d (the 21st-oldest run must stay out)", out.WouldAlsoMatch.Count)
	}
	if out.WouldAlsoMatch.Defects != 1 {
		t.Fatalf("all windowed matches are F's: %d owning defects", out.WouldAlsoMatch.Defects)
	}
	for _, rid := range out.WouldAlsoMatch.SampleRids {
		if rid == "w-r1" {
			t.Fatalf("the 21st-oldest run's failure leaked into the samples: %v", out.WouldAlsoMatch.SampleRids)
		}
	}
}

// TestPatternPreviewBulkMatches: a broad pattern over a fat 20-run
// window (5,000 matching failures, two owning defects) must ANSWER with
// exact counts — the owner-count join rides the window query itself
// (constant bind count at any scale); the old shape shipped the whole
// matched-rid list in one IN (?,...) (a 5001-bind statement at this
// size — over the pre-3.32 SQLite ceiling of 999, a third of the way to
// the probed modernc ceiling of 32766, and a 500 on every broad preview
// of a busy project). D0 fix-round item 1.
func TestPatternPreviewBulkMatches(t *testing.T) {
	e := newMatchEnv(t)
	ctx := context.Background()

	// D: the defect under preview.
	e.seedResultFull(t, "r1", "c1", "failed", "boom alpha", "at Own.Code.first (code.ts:1)")
	e.poll(t)
	sg := e.openFingerprintSuggestion(t)
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sg.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	d := e.defectByTitle(t, "boom alpha")

	// Two foreign defects: F owns the whole bulk, G CO-OWNS the first 40
	// (the dedup pin: the distinct-result count stays 5,000 while the
	// owning-defect count is 2 — a (result, owner) join row pair must
	// never double-count the result).
	e.seedResultFull(t, "rf", "cf", "failed", "boom bulk foreign", "at F.Code (f.ts:1)")
	e.seedResultFull(t, "rg", "cg", "failed", "boom bulk gamma", "at G.Code (g.ts:1)")
	e.poll(t)
	var sgF, sgG *Suggestion
	items, _, err := e.svc.ListSuggestions(ctx, "p1", "open", "fingerprint", "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	for i := range items {
		if strings.Contains(items[i].SampleMessage, "foreign") {
			sgF = &items[i]
		}
		if strings.Contains(items[i].SampleMessage, "gamma") {
			sgG = &items[i]
		}
	}
	if sgF == nil || sgG == nil {
		t.Fatalf("foreign/gamma failures must open suggestions: %v %v", sgF, sgG)
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgF.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ConfirmSuggestion(ctx, "human", "p1", sgG.ID, "", "", ""); err != nil {
		t.Fatal(err)
	}
	f := e.defectByTitle(t, "boom bulk foreign")
	g := e.defectByTitle(t, "boom bulk gamma")

	// 20 NEWER runs × 250 failures each, seeded SERVER-SIDE (one
	// cross-join CTE per table — the pin's cost must live in the preview
	// walk, not the seeding; no events, the consumer never sees raw rows).
	const runsN, perRun = 20, 250
	now := time.Now().UnixMilli()
	tx, err := e.d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }() // the seed's undo; after the commit it answers sql.ErrTxDone only
	if _, err := tx.ExecContext(ctx, e.d.Rebind(
		`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		 VALUES ('cbulk', 'p1', 'sk-cbulk', 'full-name-hash', 'Suite.cbulk', 'cbulk', ?)`), now); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= runsN; i++ {
		if _, err := tx.ExecContext(ctx, e.d.Rebind(
			`INSERT INTO testruns (id, project_id, created_at, cnt_total) VALUES (?, 'p1', ?, ?)`),
			fmt.Sprintf("bl-%d", i), now+int64(5000+i), perRun); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := tx.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, message, trace, created_at, is_latest)
		 SELECT abs(random()), 'bk-' || ((x - 1) * `+strconv.Itoa(perRun)+` + y), 'bl-' || x, 'p1', 'cbulk', 'f.json', 1, 'failed',
		        'boom bulk foreign sample', 'at F.Code (f.ts:1)', `+strconv.FormatInt(now+6000, 10)+` + (x - 1) * `+strconv.Itoa(perRun)+` + y, 1
		 FROM (WITH RECURSIVE
		       ax(x) AS (SELECT 1 UNION ALL SELECT x + 1 FROM ax WHERE x < `+strconv.Itoa(runsN)+`),
		       by(y) AS (SELECT 1 UNION ALL SELECT y + 1 FROM by WHERE y < `+strconv.Itoa(perRun)+`)
		       SELECT ax.x AS x, by.y AS y FROM ax, by)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		 SELECT ?, r.id, 'p1', 'cbulk', r.testrun_id, r.created_at, 'match'
		 FROM test_results r WHERE r.id LIKE 'bk-%'`), f.ID); err != nil {
		t.Fatal(err)
	}
	// G CO-OWNS the first 40 as MANUAL evidence (one match per result —
	// the partial unique's law; the preview's owning-defect count still
	// sees the co-owner through any-kind links).
	if _, err := tx.ExecContext(ctx, e.d.Rebind(
		`INSERT INTO defect_occurrences (defect_id, result_id, project_id, case_id, testrun_id, created_at, link_kind)
		 SELECT ?, r.id, 'p1', 'cbulk', r.testrun_id, r.created_at, 'manual'
		 FROM test_results r WHERE r.id LIKE 'bk-%' AND CAST(substr(r.id, 4) AS INTEGER) <= 40`), g.ID); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	out, err := e.svc.PatternPreview(ctx, "p1", d.ID, `boom\s+bulk`, "")
	if err != nil {
		t.Fatalf("a broad preview over %d matches must answer, never blow the bind limit: %v", runsN*perRun, err)
	}
	if out.WouldAlsoMatch.Count != runsN*perRun {
		t.Fatalf("bulk also-match count (distinct results, co-owned never double-counted): %d, want %d", out.WouldAlsoMatch.Count, runsN*perRun)
	}
	if out.WouldAlsoMatch.Defects != 2 {
		t.Fatalf("bulk owning-defect count (F owns all, G co-owns 40): %d, want 2", out.WouldAlsoMatch.Defects)
	}
	if out.WouldDetach.Count != 1 {
		t.Fatalf("the pair no longer claims r1: detach = %d, want 1", out.WouldDetach.Count)
	}
}
