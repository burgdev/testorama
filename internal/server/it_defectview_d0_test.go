// D0 defect-view backend battery (openspec add-defect-view-refactoring
// R1, DESIGN-REDESIGN A8/A9/B3): the ABSORB-ATTACH fix over the real
// pipeline (broaden → occurrences AND case links exist after save — the
// owner's "I don't see current runs" bar), the read-only pattern
// preview (three buckets, NO row-count drift), the case-runs grouped
// rail (match flags, body digests, delta, keyset paging, hidden-run
// exclusion), OccurrenceView run totals, and the scope planes: the
// defects:read gate on both new surfaces, org-admin content-blind 403
// on the write plane the fix rides, and cross-org byte-identical 404s.
package server_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

// --- helpers -------------------------------------------------------------------------

// d0Snapshot pins the WHOLE write surface a rogue write could touch:
// row counts for the mutation tables PLUS the event/outbox/consumer
// and audit planes, and full-row checksums of defects and
// defect_occurrences — an UPDATE that leaves counts intact (updated_at
// bumps, state flips, occurrence rewrites) cannot pass unnoticed
// either (D0 fix-round item 4).
func (e *triageEnv) d0Snapshot(t *testing.T) map[string]string {
	t.Helper()
	q := func(s string) string {
		var n int64
		if err := e.dbh.Read.QueryRow(s).Scan(&n); err != nil {
			t.Fatalf("count %q: %v", s, err)
		}
		return strconv.FormatInt(n, 10)
	}
	snap := map[string]string{
		"defects":            q(`SELECT COUNT(*) FROM defects`),
		"defect_occurrences": q(`SELECT COUNT(*) FROM defect_occurrences`),
		"defect_links":       q(`SELECT COUNT(*) FROM defect_links`),
		"triage_suggestions": q(`SELECT COUNT(*) FROM triage_suggestions`),
		"mutes":              q(`SELECT COUNT(*) FROM mutes`),
		"triage":             q(`SELECT COUNT(*) FROM triage`),
		"test_results":       q(`SELECT COUNT(*) FROM test_results`),
		"event_outbox":       q(`SELECT COUNT(*) FROM event_outbox`),
		"audit_log":          q(`SELECT COUNT(*) FROM audit_log`),
		"triage_consumer":    q(`SELECT COUNT(*) FROM triage_consumer`),
		"notify_consumer":    q(`SELECT COUNT(*) FROM notify_consumer`),
		"tracker_consumer":   q(`SELECT COUNT(*) FROM tracker_consumer`),
	}
	snap["checksum:defects"] = e.d0Checksum(t, "defects", "id")
	snap["checksum:defect_occurrences"] = e.d0Checksum(t, "defect_occurrences", "defect_id, result_id")
	return snap
}

// d0Settle lets the async planes go quiet BEFORE a d0Snapshot bracket
// (openspec fix-server-red-set-2, R8; fix-test-mechanics-batch-6). The
// snapshot counts the mutation tables AND the event, outbox, consumer
// and audit planes, and the seeded uploads drain asynchronously: taken
// right after the HTTP responses, two brackets read the triage
// consumer's work in flight (the T1: triage_suggestions 1 -> 2 and
// audit_log 2 -> 4 around the case-runs GET; event_outbox 24 -> 25
// around the previews — both green alone). THE BRACKET IS NOT WEAKENED:
// it still compares everything unfiltered; newTriageEnvRaw boots
// config.RoleAPI so ops.Registry background jobs (analytics-rollup,
// audit-prune, state-snapshot, usage-refresh, milestone-pull, quota,
// gc) never run and cannot race the bracket (pinned up front by
// !e.srv.RunsJobs()), while the settle waits for triage.Consumer to be
// idle first — (1) triage_consumer.last_event_id at the tail of the
// stream it tails (consumer.pollOnce reads the result.ingested rows
// past the cursor), then (2) a steady probe: two whole snapshots one
// consumer poll apart (60 ms) reading equal. The loop is bounded by the
// shared eventually bound; a plane that never settles is a failure
// naming what moved. A write the bracket's own request makes still
// lands inside the bracket and reds it (the mutants: a case-runs audit
// row, a preview outbox row, an in-place defects update).
func (e *triageEnv) d0Settle(t *testing.T) {
	t.Helper()
	if e.srv.RunsJobs() {
		t.Fatalf("d0Settle requires an API-role server (RunsJobs() == false) so ops.Registry background jobs cannot race the unfiltered d0Snapshot bracket")
	}
	deadline := time.Now().Add(eventuallyBound)
	for {
		moved, ok := e.d0Quiet(t)
		if ok {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the planes never settled before the bracket: %s", moved)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

// d0Quiet is one settle attempt: ok when the triage consumer has drained
// its stream and two whole snapshots one consumer poll apart read equal;
// else the reason (the backlog, or the tables that moved).
func (e *triageEnv) d0Quiet(t *testing.T) (string, bool) {
	t.Helper()
	var pending int
	if err := e.dbh.Read.QueryRow(
		`SELECT COUNT(*) FROM event_outbox o WHERE o.event_type = 'result.ingested'
		 AND o.id > COALESCE((SELECT last_event_id FROM triage_consumer WHERE id = 1), '')`).Scan(&pending); err != nil {
		t.Fatalf("read the triage consumer's backlog: %v", err)
	}
	if pending > 0 {
		return fmt.Sprintf("%d result.ingested event(s) still behind the triage consumer's cursor", pending), false
	}
	a := e.d0Snapshot(t)
	time.Sleep(60 * time.Millisecond)
	b := e.d0Snapshot(t)
	var moved []string
	for tbl, n := range a {
		if b[tbl] != n {
			moved = append(moved, fmt.Sprintf("%s %s -> %s", tbl, n, b[tbl]))
		}
	}
	if len(moved) > 0 {
		sort.Strings(moved)
		return strings.Join(moved, ", ") + " (within one consumer poll of a drained cursor)", false
	}
	return "", true
}

// d0Checksum folds every column of every row into one sha256 digest.
func (e *triageEnv) d0Checksum(t *testing.T, table, order string) string {
	t.Helper()
	rows, err := e.dbh.Read.Query(`SELECT * FROM ` + table + ` ORDER BY ` + order) //nolint:gosec // G202: the table and the order clause come from this test's own callers, a constant list of table names and column lists (fix-lint-gosec, R-LG-7)
	if err != nil {
		t.Fatalf("checksum %s: %v", table, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatalf("checksum %s columns: %v", table, err)
	}
	h := sha256.New()
	raw := make([]any, len(cols))
	for i := range raw {
		raw[i] = new([]byte)
	}
	for rows.Next() {
		if err := rows.Scan(raw...); err != nil {
			t.Fatalf("checksum %s scan: %v", table, err)
		}
		for i, c := range cols {
			fmt.Fprintf(h, "%s=%x;", c, *raw[i].(*[]byte))
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("checksum %s: %v", table, err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// d0QueueState counts open suggestions.
func (e *triageEnv) d0QueueState(t *testing.T, state string) int {
	t.Helper()
	return len(e.queueSuggestions(t, state))
}

// --- 1. the absorb-attach fix (design A9, the explicit bar) ---------------------------

func TestDefectD0AbsorbAttach(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// The defect: the traceA shape (confirmed from its own suggestion).
	defectID, _ := e.s0SeedDefect(t, "57000000-0000-0000-0000-00000000000a", "hist-d0a",
		"ShopTests.d0 absorb", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(2), nil)

	// The CURRENT RUN's failure: same message, different surviving trace
	// → the message tier, an open suggestion pointing at the defect (the
	// queue entry the owner stared at while the Runs tab stayed empty).
	code, up := e.upload(t, s0Result("57000000-0000-0000-0000-00000000000b", "hist-d0b",
		"ShopTests.d0 current", "expected 'OK' got 'CARD_DECLINED'",
		"AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.nowhere (now.spec.ts:77)", nil))
	if code != 200 {
		t.Fatalf("current-run upload: %d %v", code, up)
	}
	var sugg map[string]any
	eventually(t, "open message-tier suggestion", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if mstr(t, s, "defectId") == defectID {
				sugg = s
			}
		}
		return sugg != nil
	})
	curRid := mstr(t, sugg, "resultId")
	curRun := mstr(t, sugg, "caseId")

	// THE BAR: broaden the pattern over the current run — the suggestion
	// must resolve confirmed AND its result must land as an occurrence
	// with its case linked (not a drained queue over an unchanged defect).
	code, pb := e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": `(?i)expected\s+ok\s+got\s+card_declined`})
	if code != 200 {
		t.Fatalf("broaden: %d %v", code, pb)
	}
	res := pb["data"].(map[string]any)
	if mnum(t, res, "detached") != 0 || mnum(t, res, "absorbed") != 1 || mnum(t, res, "attached") != 1 {
		t.Fatalf("broaden must absorb 1 and ATTACH 1 (the fix): %v", res)
	}
	if e.d0QueueState(t, "open") != 0 {
		t.Fatalf("queue must drain after absorb: %d open", e.d0QueueState(t, "open"))
	}
	e.s0WaitOcc(t, defectID, 2)
	// The ingest stamp (B1) lands occurrences SYNCHRONOUSLY, so the wait
	// above can return before the async triage consumer drains run 3's
	// broken event — a suggestion minting between our snapshots would
	// look like a write. Settle the consumer first (queue steady), then
	// re-confirm the count.
	eventually(t, "consumer settles after the synchronous stamp", func() bool {
		return e.d0QueueState(t, "open") == 0
	})
	e.s0WaitOcc(t, defectID, 2)
	// The occurrence is the current run's result, visible on the paged
	// occurrences surface (and the run total rides along — deliverable 4).
	code, ob := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?order=desc&limit=10", nil)
	if code != 200 {
		t.Fatalf("occurrences: %d %v", code, ob)
	}
	rows := ob["data"].([]any)
	newest := rows[0].(map[string]any)
	if mstr(t, newest, "resultId") != curRid {
		t.Fatalf("newest occurrence must be the current run's failure: %v", newest)
	}
	if mnum(t, newest, "runTotal") != 1 {
		t.Fatalf("runTotal must mirror the run's counters (1 result), got %v", newest["runTotal"])
	}
	// The case link exists (the merge the suggestion promised).
	var linked int
	if err := e.dbh.Read.QueryRow(
		`SELECT COUNT(*) FROM defect_links WHERE defect_id = ? AND case_id = ?`, defectID, curRun).Scan(&linked); err != nil || linked != 1 {
		t.Fatalf("absorb-attach case link: %d (%v)", linked, err)
	}

	// The same path through the ATOMIC MERGE: a plain-miss suggestion of
	// a third shape opens; a second defect S carries an OVERRIDE whose
	// message matches that shape; merging S into D broadens D's pair over
	// it → the suggestion resolves WITH its result attached (the merge's
	// absorb rides the same fix — defect_merge.go's broaden step).
	code, up = e.upload(t, s0Result("57000000-0000-0000-0000-00000000000c", "hist-d0c",
		"ShopTests.d0 merge-current", "gateway payment 4711 timed out",
		"AssertionError: gateway down\n    at ShopTests.pay (pay.spec.ts:3)", nil))
	if code != 200 {
		t.Fatalf("merge-current upload: %d %v", code, up)
	}
	var f3 map[string]any
	eventually(t, "third-shape plain-miss suggestion", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if strings.Contains(mstr(t, s, "sampleMessage"), "gateway payment") {
				f3 = s
			}
		}
		return f3 != nil
	})
	if dv := f3["defectId"]; dv != nil && dv != "" {
		t.Fatalf("the third shape must be a PLAIN miss (absorb candidate): %v", f3)
	}
	thirdRid := mstr(t, f3, "resultId")
	// S: a second defect with an override whose message matches the
	// third shape (so the MERGED pair — D's message | S's message —
	// covers it while D's own pair does not).
	srcID, _ := e.s0SeedDefect(t, "57000000-0000-0000-0000-00000000000d", "hist-d0d",
		"ShopTests.d0 merge src", "expected 'OK' got 'EXPIRED_CARD'",
		"AssertionError: expired\n    at ShopTests.charge (charge.spec.ts:5)", nil)
	if code, ob := e.put(t, "/api/v1/projects/proj/defects/"+srcID+"/pattern",
		map[string]any{"message": `(?i)gateway\s+payment\s+\d+\s+timed\s+out`}); code != 200 {
		t.Fatalf("S override: %d %v", code, ob)
	}
	code, mb := e.post(t, "/api/v1/projects/proj/defects/"+srcID+"/merge",
		map[string]any{"into": defectID}, nil)
	if code != 200 {
		t.Fatalf("merge: %d %v", code, mb)
	}
	if mb["data"].(map[string]any)["broadened"] != true {
		t.Fatalf("the merge must broaden (merged pair ≠ D's pair): %v", mb)
	}
	// F3's suggestion resolved by the merge's absorb — with its result
	// ATTACHED to D (the bar, on the merge path). S's own occurrence
	// re-enters triage honestly (the merged pair covers its override's
	// shape, not S's original fingerprint — over-split, humans merge).
	eventually(t, "third suggestion resolved by the merge's absorb", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if strings.Contains(mstr(t, s, "sampleMessage"), "gateway payment") {
				return false
			}
		}
		return true
	})
	var occ3 int
	if err := e.dbh.Read.QueryRow(
		`SELECT COUNT(*) FROM defect_occurrences WHERE defect_id = ? AND result_id = ?`, defectID, thirdRid).Scan(&occ3); err != nil || occ3 != 1 {
		t.Fatalf("merge absorb-attach: third-shape occurrence = %d (%v) — the merge path must attach too", occ3, err)
	}
}

// --- 1b. the retention-prune poison pill (a pruned sample never freezes the save) ----

// TestDefectD0AbsorbPrunedResult: an open suggestion whose sample
// result retention already pruned must still absorb on broaden —
// WITHOUT an attachment (there is no row to attach) — and a LATER save
// on the same defect must also 200 (D0 fix-round item 3: the frozen-
// queue 500 the defensive branch guards).
func TestDefectD0AbsorbPrunedResult(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// D (traceA) + an open message-tier suggestion of the traceB shape
	// pointing at it.
	defectID, _ := e.s0SeedDefect(t, "57500000-0000-0000-0000-00000000000a", "hist-d0pp",
		"ShopTests.d0 pruned", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(3), nil)
	code, up := e.upload(t, s0Result("57500000-0000-0000-0000-00000000000b", "hist-d0pp2",
		"ShopTests.d0 pruned-b", "expected 'OK' got 'CARD_DECLINED'",
		"AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.later (b.spec.ts:8)", nil))
	if code != 200 {
		t.Fatalf("pruned-sample upload: %d %v", code, up)
	}
	var sugg map[string]any
	eventually(t, "open suggestion", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if mstr(t, s, "defectId") == defectID {
				sugg = s
			}
		}
		return sugg != nil
	})
	suggID, rid := mstr(t, sugg, "id"), mstr(t, sugg, "resultId")

	// The prune. FKs would cascade the queue row away with its sample
	// (triage_suggestions.result_id → test_results ON DELETE CASCADE),
	// so the survivor state the absorb's defensive branch guards is
	// simulated exactly: the nullable pointer NULLed FIRST, THEN the
	// result row deleted — an open suggestion whose sample is gone.
	ctx := context.Background()
	if _, err := e.dbh.Write.ExecContext(ctx, `UPDATE triage_suggestions SET result_id = NULL WHERE id = ?`, suggID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(ctx, `DELETE FROM test_results WHERE id = ?`, rid); err != nil {
		t.Fatal(err)
	}

	// Broaden: the suggestion resolves (absorbed 1) with nothing to
	// attach (attached 0) — HTTP 200, never a poison-pill 500.
	code, pb := e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": `(?i)expected\s+ok\s+got\s+card_declined`})
	if code != 200 {
		t.Fatalf("broaden over a pruned sample: %d %v (the save must never 500)", code, pb)
	}
	res := pb["data"].(map[string]any)
	if mnum(t, res, "absorbed") != 1 || mnum(t, res, "attached") != 0 {
		t.Fatalf("pruned sample: absorbed 1 attached 0 — %v", res)
	}
	// The absorbed row carries its defect pointer (resolved-with-
	// attachment now points at the defect, D0 fix-round item 9).
	var owner string
	if err := e.dbh.Read.QueryRow(
		`SELECT COALESCE(defect_id,'') FROM triage_suggestions WHERE id = ?`, suggID).Scan(&owner); err != nil || owner != defectID {
		t.Fatalf("absorbed suggestion defect_id: %q (%v)", owner, err)
	}
	// The defect's own occurrence is untouched by the missing attach.
	e.s0WaitOcc(t, defectID, 1)

	// A LATER save also 200s — the queue is not frozen behind the pruned
	// sample (absorbs nothing further).
	code, pb = e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": `(?i)expected\s+ok`})
	if code != 200 {
		t.Fatalf("second save after the prune: %d %v", code, pb)
	}
	if mnum(t, pb["data"].(map[string]any), "absorbed") != 0 {
		t.Fatalf("second save must absorb nothing: %v", pb["data"])
	}
}

// --- 2. the pattern preview (read-only, three buckets) --------------------------------

func TestDefectD0PatternPreview(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// D: traceA shape; the open suggestion: traceB shape (same message).
	defectID, _ := e.s0SeedDefect(t, "57100000-0000-0000-0000-00000000000a", "hist-d0p",
		"ShopTests.d0 preview", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(5), nil)
	e.upload(t, s0Result("57100000-0000-0000-0000-00000000000b", "hist-d0p2",
		"ShopTests.d0 preview-b", "expected 'OK' got 'CARD_DECLINED'",
		"AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.other (b.spec.ts:8)", nil))
	eventually(t, "open suggestion", func() bool { return e.d0QueueState(t, "open") == 1 })
	suggRid := mstr(t, e.queueSuggestions(t, "open")[0], "resultId")

	// A SECOND defect owning a failure the broadened pattern would also
	// match (the merge-nudge bucket). Its message shares the broadened
	// phrase but NOT the seed needle's first 20 chars (the traceB
	// suggestion above already matches those — the helper would grab the
	// wrong queue entry and merge into D instead of forking).
	otherID, otherRid := e.s0SeedDefect(t, "57100000-0000-0000-0000-00000000000c", "hist-d0p3",
		"ShopTests.d0 other", "expected 'OK' but got DECLINED twice",
		"AssertionError: twice\n    at ShopTests.x (x.spec.ts:1)", nil)
	_ = otherID

	preview := func(body map[string]any) (int, map[string]any) {
		t.Helper()
		return e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern/preview", body, nil)
	}

	// Narrow preview (the defect's own shape: message AND trace sides —
	// an empty side is a wildcard, so a message-only pair would still
	// broaden over the traceB suggestion): everything stays.
	// The planes settle first (d0Settle, R8); the bracket is as it was.
	e.d0Settle(t)
	before := e.d0Snapshot(t)
	code, pv := preview(map[string]any{
		"message": `(?i)expected\s+ok\s+got\s+card_declined`, "trace": `shop\.spec\.ts:5`})
	if code != 200 {
		t.Fatalf("narrow preview: %d %v", code, pv)
	}
	narrow := pv["data"].(map[string]any)
	if mnum(t, narrow["wouldDetach"].(map[string]any), "count") != 0 {
		t.Fatalf("narrow preview detach: %v", narrow["wouldDetach"])
	}
	if mnum(t, narrow["wouldAbsorb"].(map[string]any), "count") != 0 {
		t.Fatalf("narrow preview absorb: %v", narrow["wouldAbsorb"])
	}
	if mnum(t, narrow["wouldAlsoMatch"].(map[string]any), "count") != 0 {
		t.Fatalf("narrow preview also-match: %v", narrow["wouldAlsoMatch"])
	}

	// Broaden (message-only, matches all three shapes): 0 detach, 1
	// absorb (the traceB suggestion), 1 also-match owned by 1 other
	// defect — and NO row count, checksum, event, outbox or audit row
	// moves.
	code, pv = preview(map[string]any{"message": `(?i)expected\s+ok`})
	if code != 200 {
		t.Fatalf("broaden preview: %d %v", code, pv)
	}
	broad := pv["data"].(map[string]any)
	if mnum(t, broad["wouldDetach"].(map[string]any), "count") != 0 {
		t.Fatalf("broaden preview detach: %v", broad["wouldDetach"])
	}
	absorb := broad["wouldAbsorb"].(map[string]any)
	if mnum(t, absorb, "count") != 1 {
		t.Fatalf("broaden preview absorb: %v", absorb)
	}
	if rid, ok := absorb["sampleRids"].([]any)[0].(string); !ok || rid != suggRid {
		t.Fatalf("absorb sample rid must be the suggestion's result: %v", absorb["sampleRids"])
	}
	also := broad["wouldAlsoMatch"].(map[string]any)
	if mnum(t, also, "count") != 1 || mnum(t, also, "defects") != 1 {
		t.Fatalf("broaden preview also-match: %v", also)
	}
	if rid, ok := also["sampleRids"].([]any)[0].(string); !ok || rid != otherRid {
		t.Fatalf("also-match sample rid: %v", also["sampleRids"])
	}
	after := e.d0Snapshot(t)
	for tbl, n := range before {
		if after[tbl] != n {
			t.Fatalf("preview wrote %s: %s -> %s (read-only surface)", tbl, n, after[tbl])
		}
	}

	// Narrowing to nothing: own occurrence detaches (sampled).
	code, pv = preview(map[string]any{"message": `card_declined`, "trace": `never-present-frame`})
	if code != 200 {
		t.Fatalf("narrowing preview: %d %v", code, pv)
	}
	if mnum(t, pv["data"].(map[string]any)["wouldDetach"].(map[string]any), "count") != 1 {
		t.Fatalf("narrowing preview detach: %v", pv["data"])
	}

	// Validation: both-empty and uncompilable are the save's contract.
	if code, vb := preview(map[string]any{}); code != 400 {
		t.Fatalf("both-empty preview: %d %v", code, vb)
	}
	if code, vb := preview(map[string]any{"message": "boom("}); code != 400 {
		t.Fatalf("uncompilable preview: %d %v", code, vb)
	}
	// Ownership first: an unknown defect id is the honest 404 BEFORE
	// any body opinion (byte-identity pinned in the sweep).
	if code, vb := e.post(t, "/api/v1/projects/proj/defects/dfc_nope/pattern/preview",
		map[string]any{"message": "x"}, nil); code != 404 {
		t.Fatalf("unknown defect preview: %d %v", code, vb)
	}
}

// --- 3. case-runs (the B3 grouped rail) ------------------------------------------------

func TestDefectD0CaseRuns(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	msg := "expected 'OK' got 'CARD_DECLINED'"

	// The sketch's case across four runs: fail-match (oldest, the
	// defect's seed), passed, broken, fail-match. Real uploads keep the
	// run counters honest.
	defectID, ridBase := e.s0SeedDefect(t, "57200000-0000-0000-0000-00000000000a", "hist-d0c",
		"ShopTests.d0 sketch", msg, traceDeclined(7), nil)
	caseOf := func(needle string) string {
		t.Helper()
		var caseID string
		if err := e.dbh.Read.QueryRow(
			`SELECT case_id FROM test_results WHERE id = ?`, needle).Scan(&caseID); err != nil {
			t.Fatalf("case of %s: %v", needle, err)
		}
		return caseID
	}
	sketchCase := caseOf(ridBase)

	// Run 2: the case passes (the non-match row — "what did it look
	// like when it passed").
	code, up2 := e.upload(t, passedResult("57200000-0000-0000-0000-00000000000b", "hist-d0c", "ShopTests.d0 sketch"))
	if code != 200 {
		t.Fatalf("pass upload: %d %v", code, up2)
	}
	// Run 3: the case breaks with a DIFFERENT message (a non-match
	// broken row — the sketch's ⚠ row).
	broken := s0Result("57200000-0000-0000-0000-00000000000c", "hist-d0c", "ShopTests.d0 sketch",
		"connection refused while uploading artifacts",
		"ConnectionError: refused\n    at Artifacts.push (a.spec.ts:2)", nil)
	broken["status"] = "broken"
	if code, up3 := e.upload(t, broken); code != 200 {
		t.Fatalf("broken upload: %d %v", code, up3)
	}
	// Run 4: the failure again — attaches to the defect by fingerprint
	// (a match with an identical body → same).
	code, up4 := e.upload(t, s0Result("57200000-0000-0000-0000-00000000000d", "hist-d0c",
		"ShopTests.d0 sketch", msg, traceDeclined(7), nil))
	if code != 200 {
		t.Fatalf("fail-4 upload: %d %v", code, up4)
	}
	e.s0WaitOcc(t, defectID, 2)

	// The planes settle first (d0Settle, R8): the seeded uploads have
	// drained, so what the bracket reads is the GET's own work.
	e.d0Settle(t)
	beforeSnap := e.d0Snapshot(t)
	code, cb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?runs=20", nil)
	if code != 200 {
		t.Fatalf("case-runs: %d %v", code, cb)
	}
	// The rail is a read: nothing moves under it (same snapshot law as
	// the preview — counts, checksums, events, outbox, audit).
	afterSnap := e.d0Snapshot(t)
	for tbl, n := range beforeSnap {
		if afterSnap[tbl] != n {
			t.Fatalf("case-runs wrote %s: %s -> %s (read-only surface)", tbl, n, afterSnap[tbl])
		}
	}
	var group map[string]any
	for _, it := range cb["data"].([]any) {
		g := it.(map[string]any)
		if mstr(t, g, "caseId") == sketchCase {
			group = g
		}
	}
	if group == nil {
		t.Fatalf("the sketch case must appear: %v", cb["data"])
	}
	if mnum(t, group, "matches") != 2 || len(group["runs"].([]any)) != 4 {
		t.Fatalf("group shape (4 runs, 2 matches): %v", group)
	}
	// Rows newest first: fail match (same), broken (no match, null
	// body), passed (no match), fail match (same, the base row).
	rows := group["runs"].([]any)
	r0 := rows[0].(map[string]any)
	if mstr(t, r0, "status") != "failed" || r0["match"] != true || mstr(t, r0, "body") != "same" {
		t.Fatalf("newest row: %v", r0)
	}
	r1 := rows[1].(map[string]any)
	if mstr(t, r1, "status") != "broken" || r1["match"] != false || r1["body"] != nil {
		t.Fatalf("broken row: %v", r1)
	}
	r2 := rows[2].(map[string]any)
	if mstr(t, r2, "status") != "passed" || r2["match"] != false || r2["body"] != nil {
		t.Fatalf("passed row: %v", r2)
	}
	r3 := rows[3].(map[string]any)
	if mstr(t, r3, "status") != "failed" || r3["match"] != true || mstr(t, r3, "body") != "same" {
		t.Fatalf("base row: %v", r3)
	}
	// Base: the defect's oldest occurrence, echoed.
	base := cb["base"].(map[string]any)
	if mstr(t, base, "resolved") != "oldest" || mstr(t, base, "rid") != ridBase {
		t.Fatalf("base: %v", base)
	}
	// Delta over the whole set.
	delta := cb["delta"].(map[string]any)
	if mnum(t, delta, "matches") != 2 || mnum(t, delta, "failed") != 2 ||
		mnum(t, delta, "broken") != 1 || mnum(t, delta, "passed") != 1 {
		t.Fatalf("delta: %v", delta)
	}

	// Explicit base + foreign base.
	if code, xb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?base="+ridBase, nil); code != 200 ||
		mstr(t, xb["base"].(map[string]any), "resolved") != "explicit" {
		t.Fatalf("explicit base: %d %v", code, xb["base"])
	}
	if code, xb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?base=res_nope", nil); code != 400 {
		t.Fatalf("foreign base: %d %v", code, xb)
	}

	// runs=1: only the newest run per case.
	if code, wb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?runs=1", nil); code != 200 {
		t.Fatalf("runs=1: %d %v", code, wb)
	} else {
		for _, it := range wb["data"].([]any) {
			if len(it.(map[string]any)["runs"].([]any)) != 1 {
				t.Fatalf("runs=1 window: %v", it)
			}
		}
	}
	// Bad runs / limit shapes.
	if code, _ := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?runs=0", nil); code != 400 {
		t.Fatalf("runs=0 must 400, got %d", code)
	}
	// An over-cap runs= clamps to the documented cap (100), never
	// silently back to the default 20 — the HTTP side of the clamp the
	// unit battery pins with a 25-run case (D0 fix-round item 7).
	if code, wb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?runs=500", nil); code != 200 {
		t.Fatalf("runs=500 must clamp to the cap and 200, got %d %v", code, wb)
	}
	if code, _ := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?limit=x", nil); code != 400 {
		t.Fatalf("limit=x must 400, got %d", code)
	}

	// Keyset paging by case (limit=1 then the cursor) — a SECOND case
	// (linked, passing) makes the walk real: two groups, one per page.
	code, up5 := e.upload(t, passedResult("57200000-0000-0000-0000-00000000000e", "hist-d0c2", "ShopTests.d0 sibling"))
	if code != 200 {
		t.Fatalf("sibling pass upload: %d %v", code, up5)
	}
	var sibCase string
	if err := e.dbh.Read.QueryRow(
		`SELECT case_id FROM test_results WHERE testrun_id = ? LIMIT 1`, mstr(t, up5, "testrunId")).Scan(&sibCase); err != nil {
		t.Fatal(err)
	}
	if code, lb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/links",
		map[string]any{"caseIds": []string{sibCase}}, nil); code != 200 {
		t.Fatalf("link sibling case: %d %v", code, lb)
	}
	code, p1 := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?limit=1", nil)
	if code != 200 || len(p1["data"].([]any)) != 1 {
		t.Fatalf("page 1: %d %v", code, p1)
	}
	if mnum(t, p1["page"].(map[string]any), "total") != 2 {
		t.Fatalf("page total must count the whole set's cases: %v", p1["page"])
	}
	next := mstr(t, p1["links"].(map[string]any), "next")
	if next == "" {
		t.Fatalf("page 1 must advertise next: %v", p1["links"])
	}
	code, p2 := e.get(t, next, nil)
	if code != 200 || len(p2["data"].([]any)) != 1 ||
		mstr(t, p2["data"].([]any)[0].(map[string]any), "caseId") == mstr(t, p1["data"].([]any)[0].(map[string]any), "caseId") {
		t.Fatalf("page 2 must advance: %d %v", code, p2)
	}

	// A cursor built for base=A replayed with base=B is the honest 400:
	// the cursor fingerprint pins the RESOLVED base — a mid-walk swap
	// is a different walk, never silently re-paired (D0 fix-round
	// item 5). Runs here, after the second case exists, so a base-A
	// page 1 (limit=1) actually advertises a cursor.
	var otherRid string
	if err := e.dbh.Read.QueryRow(
		`SELECT result_id FROM defect_occurrences WHERE defect_id = ? AND result_id <> ? LIMIT 1`,
		defectID, ridBase).Scan(&otherRid); err != nil {
		t.Fatal(err)
	}
	code, pbA := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?limit=1&base="+ridBase, nil)
	if code != 200 || mstr(t, pbA["base"].(map[string]any), "resolved") != "explicit" {
		t.Fatalf("base-A page 1: %d %v", code, pbA)
	}
	nextA := mstr(t, pbA["links"].(map[string]any), "next")
	u, err := url.Parse(nextA)
	if err != nil || u.Query().Get("cursor") == "" {
		t.Fatalf("base-A page 1 must advertise a cursor: %q (%v)", nextA, err)
	}
	if code, xb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs?limit=1&base="+
		otherRid+"&cursor="+url.QueryEscape(u.Query().Get("cursor")), nil); code != 400 {
		t.Fatalf("a base-swapped cursor must 400, got %d %v", code, xb)
	}

	// Hidden runs are excluded (the gateCompareRun posture).
	var runOf string
	if err := e.dbh.Read.QueryRow(
		`SELECT testrun_id FROM test_results WHERE id = ?`, ridBase).Scan(&runOf); err != nil {
		t.Fatal(err)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), `UPDATE testruns SET hidden = 1 WHERE id = ?`, runOf); err != nil {
		t.Fatal(err)
	}
	code, hb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs", nil)
	if code != 200 {
		t.Fatalf("hidden-run case-runs: %d %v", code, hb)
	}
	for _, it := range hb["data"].([]any) {
		for _, r := range it.(map[string]any)["runs"].([]any) {
			if mstr(t, r.(map[string]any), "testrunId") == runOf {
				t.Fatalf("hidden run leaked into the rail: %v", r)
			}
		}
	}

	// Unknown defect + foreign project: honest 404s.
	if code, _ := e.get(t, "/api/v1/projects/proj/defects/dfc_nope/case-runs", nil); code != 404 {
		t.Fatalf("unknown defect: %d", code)
	}
	fSt, fB := e.get(t, "/api/v1/projects/otherproj/defects/"+defectID+"/case-runs", nil)
	mSt, mB := e.get(t, "/api/v1/projects/otherproj/defects/dfc_nope/case-runs", nil)
	if fSt != 404 || mSt != 404 {
		t.Fatalf("foreign project: %d %d", fSt, mSt)
	}
	fRaw, _ := json.Marshal(fB)
	mRaw, _ := json.Marshal(mB)
	// Byte-identity modulo the request's own echoed id (the sweep law).
	if strings.ReplaceAll(string(fRaw), defectID, "dfc_nope") != string(mRaw) {
		t.Fatalf("foreign vs unknown must be byte-identical: %s vs %s", fRaw, mRaw)
	}
}

// TestDefectD0CaseRunsBase (fix-false-claims-rest R7, C11): `base` names
// the resolved base in full: its testrun, the run's title and creation,
// the named result's own status and its case, whether or not a row of the
// walk is that result.
func TestDefectD0CaseRunsBase(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	msg := "expected 'OK' got 'CARD_DECLINED'"
	defectID, ridBase := e.s0SeedDefect(t, "57200000-0000-0000-0000-0000000000c1", "hist-c11",
		"ShopTests.c11 base", msg, traceDeclined(7), nil)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(q), args...); err != nil {
			t.Fatal(err)
		}
	}
	var runID, caseID string
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT testrun_id, case_id FROM test_results WHERE id = ?`), ridBase).Scan(&runID, &caseID); err != nil {
		t.Fatal(err)
	}
	// The run's creation and the occurrence's stamp are told apart: `at`
	// is the run's.
	const runAt, occAt = int64(1700000000000), int64(1700000009000)
	exec(`UPDATE testruns SET title = 'nightly c11', created_at = ? WHERE id = ?`, runAt, runID)
	exec(`UPDATE defect_occurrences SET created_at = ? WHERE result_id = ?`, occAt, ridBase)

	walk := func(query string) (map[string]any, []any) {
		t.Helper()
		code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs"+query, nil)
		if code != 200 {
			t.Fatalf("case-runs%s: %d %v", query, code, body)
		}
		return body["base"].(map[string]any), body["data"].([]any)
	}
	rowOf := func(data []any, rid string) (map[string]any, map[string]any) {
		for _, it := range data {
			g := it.(map[string]any)
			for _, r := range g["runs"].([]any) {
				if row := r.(map[string]any); row["rid"] == rid {
					return g, row
				}
			}
		}
		return nil, nil
	}
	named := func(label string, base map[string]any, resolved, rid, status string) {
		t.Helper()
		want := map[string]any{
			"rid": rid, "resolved": resolved, "testrunId": runID, "runTitle": "nightly c11",
			"at": float64(runAt), "status": status, "caseId": caseID, "caseName": "ShopTests.c11 base",
		}
		if !reflect.DeepEqual(base, want) {
			t.Fatalf("%s: base %v, want %v", label, base, want)
		}
	}

	// A base on the page: equal to its row and its group.
	base, data := walk("")
	named("on the page", base, "oldest", ridBase, "failed")
	group, row := rowOf(data, ridBase)
	if row == nil {
		t.Fatalf("the base must be a row: %v", data)
	}
	for _, k := range []string{"testrunId", "runTitle", "at", "status"} {
		if base[k] != row[k] {
			t.Fatalf("base %s %v differs from its row's %v", k, base[k], row[k])
		}
	}
	if base["caseId"] != group["caseId"] || base["caseName"] != group["caseName"] {
		t.Fatalf("base case %v differs from its group %v", base, group)
	}
	base, _ = walk("?base=" + ridBase)
	named("explicit", base, "explicit", ridBase, "failed")

	// A broken base.
	exec(`UPDATE test_results SET status = 'broken' WHERE id = ?`, ridBase)
	base, _ = walk("")
	named("broken", base, "oldest", ridBase, "broken")

	// A base outside the window of `runs`: the case ran since.
	if code, b := e.upload(t, passedResult("57200000-0000-0000-0000-0000000000c2", "hist-c11", "ShopTests.c11 base")); code != 200 {
		t.Fatalf("later upload: %d %v", code, b)
	}
	for _, q := range []string{"?runs=1", "?runs=1&base=" + ridBase} {
		base, data = walk(q)
		if _, row := rowOf(data, ridBase); row != nil {
			t.Fatalf("%s must leave the base outside the window: %v", q, data)
		}
		resolved := "oldest"
		if strings.Contains(q, "base=") {
			resolved = "explicit"
		}
		named("outside the window "+q, base, resolved, ridBase, "broken")
	}

	// A default base that is an earlier attempt: its status, not the one
	// of the attempt the rail shows.
	const retry = "res_c11retry"
	exec(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
	        name, full_name, message, trace, created_at, is_latest)
	      SELECT rid + 1, ?, org_id, testrun_id, project_id, case_id, filename, seq + 1, 'failed',
	        name, full_name, message, trace, created_at, 1 FROM test_results WHERE id = ?`, retry, ridBase)
	exec(`UPDATE test_results SET is_latest = 0 WHERE id = ?`, ridBase)
	exec(`INSERT INTO defect_occurrences (defect_id, result_id, org_id, project_id, case_id, testrun_id, created_at, link_kind)
	      SELECT defect_id, ?, org_id, project_id, case_id, testrun_id, ?, 'match'
	      FROM defect_occurrences WHERE result_id = ?`, retry, occAt+1000, ridBase)
	base, data = walk("")
	if _, row := rowOf(data, retry); row == nil || row["status"] != "failed" {
		t.Fatalf("the rail must show the last attempt: %v", data)
	}
	named("an earlier attempt", base, "oldest", ridBase, "broken")

	// No visible occurrence: rid "" and the six fields empty.
	exec(`UPDATE testruns SET hidden = 1 WHERE id = ?`, runID)
	base, _ = walk("")
	empty := map[string]any{
		"rid": "", "resolved": "oldest", "testrunId": "", "runTitle": "",
		"at": float64(0), "status": "", "caseId": "", "caseName": "",
	}
	if !reflect.DeepEqual(base, empty) {
		t.Fatalf("no visible occurrence: base %v, want %v", base, empty)
	}
}

// --- 4. OccurrenceView run totals ------------------------------------------------------

func TestDefectD0OccurrenceRunTotals(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	// One run with THREE results (the counters the join reads): the
	// failing case seeds the defect; two passing siblings ride along.
	defectID, rid := e.s0SeedDefect(t, "57300000-0000-0000-0000-00000000000a", "hist-d0t",
		"ShopTests.d0 totals", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(9), nil)
	if code, up := e.upload(t, passedResult("57300000-0000-0000-0000-00000000000b", "hist-d0t", "ShopTests.d0 green1")); code != 200 {
		t.Fatalf("green1: %d %v", code, up)
	}
	if code, up := e.upload(t, passedResult("57300000-0000-0000-0000-00000000000c", "hist-d0t", "ShopTests.d0 green2")); code != 200 {
		t.Fatalf("green2: %d %v", code, up)
	}
	_ = rid
	// The three uploads share nothing (X-Testrun-Ref = uuid → three
	// separate runs): the assertion below pins each row's OWN total (1).
	code, ob := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences", nil)
	if code != 200 {
		t.Fatalf("occurrences: %d %v", code, ob)
	}
	rows := ob["data"].([]any)
	if len(rows) == 0 {
		t.Fatal("occurrence rows missing")
	}
	for _, r := range rows {
		row := r.(map[string]any)
		if mnum(t, row, "runTotal") != 1 {
			t.Fatalf("runTotal must mirror the run's own counters: %v", row)
		}
	}
	// A multi-result run pins the counter join for real: one batch
	// upload, two results (the failing case + a passing sibling), one
	// run → runTotal 2. The failed result rides the SAME case/historyId
	// as the seed (same fingerprint → full-tier attach, not a fork).
	code, mb := e.uploadMultipart(t, map[string][]byte{
		"57300000-0000-0000-0000-00000000000d-result.json": d0JSON(t, "57300000-0000-0000-0000-00000000000d", "hist-d0t", "ShopTests.d0 totals", "failed",
			"expected 'OK' got 'CARD_DECLINED'", traceDeclined(9)),
		"57300000-0000-0000-0000-00000000000e-result.json": d0JSON(t, "57300000-0000-0000-0000-00000000000e", "hist-d0t2", "ShopTests.d0 batch2", "passed", "", ""),
	}, "d0-batch-ref")
	if code != 200 {
		t.Fatalf("batch upload: %d %v", code, mb)
	}
	e.s0WaitOcc(t, defectID, 2)
	code, ob = e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences", nil)
	if code != 200 {
		t.Fatalf("occurrences 2: %d %v", code, ob)
	}
	var batchRow map[string]any
	for _, r := range ob["data"].([]any) {
		if mstr(t, r.(map[string]any), "caseName") == "ShopTests.d0 totals" &&
			mstr(t, r.(map[string]any), "resultId") != rid {
			batchRow = r.(map[string]any)
		}
	}
	if batchRow == nil {
		t.Fatalf("the batch failure must be an occurrence: %v", ob["data"])
	}
	if mnum(t, batchRow, "runTotal") != 2 {
		t.Fatalf("the shared run's total (2 results) must ride the row: %v", batchRow)
	}
}

// d0JSON renders one allure2 result file for the multipart batch lane.
func d0JSON(t *testing.T, uuid, historyID, fullName, status, message, trace string) []byte {
	t.Helper()
	raw, err := json.Marshal(map[string]any{
		"uuid": uuid, "historyId": historyID, "name": fullName, "fullName": fullName,
		"status": status, "stage": "finished",
		"statusDetails": map[string]any{"message": message, "trace": trace},
		"start":         int64(1700000000000), "stop": int64(1700000001500),
	})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// --- 5. the scope planes: defects:read gating + org-admin 403 + cross-org 404 ---------

func TestDefectViewAuthScopes(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthKeys
		c.AdminToken = adminToken
		c.KeyPepper = "view-pepper"
		c.RateReadPerMin = 0
	}, nil)
	adminHdr := map[string]string{"Authorization": "Bearer " + adminToken}
	mkKey := func(role string) map[string]string {
		code, kb := e.post(t, "/api/v1/admin/keys",
			map[string]any{"name": role, "projects": []string{"proj"}, "role": role}, adminHdr)
		if code != 201 {
			t.Fatalf("create %s key: %d %v", role, code, kb)
		}
		return map[string]string{"Authorization": "Bearer " + mstr(t, kb, "token")}
	}
	viewer, triager := mkKey("viewer"), mkKey("triager")

	// Seed the defect the D0/S0 probes target.
	if code, ub := e.uploadResult(t, failedResult("57400000-0000-0000-0000-00000000000f",
		"hist-d0s", "Auth.d0", msgTimeout, "TimeoutError: t"), adminHdr); code != 200 {
		t.Fatalf("seed: %d %v", code, ub)
	}
	eventually(t, "suggestion", func() bool { return len(e.queueSuggestionsAdmin(t)) == 1 })
	sugg := e.queueSuggestionsAdmin(t)[0]
	code, cb := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sugg, "id")+"/confirm",
		map[string]any{}, adminHdr)
	if code != 200 {
		t.Fatalf("confirm: %d %v", code, cb)
	}
	defectID := mstr(t, cb["data"].(map[string]any), "defectId")

	// --- D0 surfaces: defects:read reaches both (the POST preview is a
	// read — writes nothing); the pattern PUT stays defects:write.
	if code, pv := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern/preview",
		map[string]any{"message": "timeout"}, viewer); code != 200 {
		t.Fatalf("viewer preview: %d %v", code, pv)
	}
	if code, cr := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/case-runs", viewer); code != 200 {
		t.Fatalf("viewer case-runs: %d %v", code, cr)
	}
	if c := e.reqStatus(t, http.MethodPut, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": "timeout"}, viewer); c != 403 {
		t.Fatalf("viewer pattern put: %d", c)
	}

	// --- S0 surfaces (folded from TestDefectS0AuthScopes): viewer
	// (read:*) reaches every new GET; viewer 403s on every new write.
	for _, path := range []string{
		"/occurrences", "/timeline", "/activity", "/compare",
	} {
		if code, rb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+path, viewer); code != 200 {
			t.Fatalf("viewer read %s: %d %v", path, code, rb)
		}
	}
	if code, bb := e.get(t, "/api/v1/projects/proj/defects/timeline?ids="+defectID, viewer); code != 200 {
		t.Fatalf("viewer batch timeline: %d %v", code, bb)
	}
	if c := e.reqStatus(t, http.MethodPatch, "/api/v1/projects/proj/defects/"+defectID,
		map[string]any{"title": "x"}, viewer); c != 403 {
		t.Fatalf("viewer patch: %d", c)
	}
	if c := e.reqStatus(t, http.MethodPost, "/api/v1/projects/proj/defects/"+defectID+"/merge",
		map[string]any{"into": "other"}, viewer); c != 403 {
		t.Fatalf("viewer merge: %d", c)
	}
	if c := e.reqStatus(t, http.MethodPost, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": "c1", "reason": "r", "defectId": defectID}, viewer); c != 403 {
		t.Fatalf("viewer defect mute: %d", c)
	}
	// Developer (triager) writes land — BEFORE the audit count below.
	if c := e.reqStatus(t, http.MethodPatch, "/api/v1/projects/proj/defects/"+defectID,
		map[string]any{"title": "renamed by triager"}, triager); c != 200 {
		t.Fatalf("triager patch: %d", c)
	}

	// --- Org admin (one login, the D0+S0 pair of rulings): governance
	// is content-blind BOTH ways — the write plane 403s at the middleware
	// BEFORE any handler (never a 404 existence leak), and (the D0
	// ruling) so do content reads: the org-admin bundle carries no
	// content scopes at all. The throwaway first user absorbs the empty
	// install's bootstrap (the first-user law).
	code, fb := e.post(t, "/api/v1/admin/users",
		map[string]any{"login": "view.installer", "password": "password-one", "org_role": "developer"}, adminHdr)
	if code != 201 {
		t.Fatalf("first-user absorber: %d %v", code, fb)
	}
	code, ab := e.post(t, "/api/v1/admin/users",
		map[string]any{"login": "view.orgadmin", "password": "password-one", "org_role": "admin"}, adminHdr)
	if code != 201 {
		t.Fatalf("create org admin: %d %v", code, ab)
	}
	code, lb := e.post(t, "/api/v1/auth/login",
		map[string]any{"login": "view.orgadmin", "password": "password-one", "session_name": "view"}, nil)
	if code != 200 {
		t.Fatalf("org admin login: %d %v", code, lb)
	}
	orgAdmin := map[string]string{"Authorization": "Bearer " + mstr(t, lb, "token")}
	if c := e.reqStatus(t, http.MethodPut, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": "timeout"}, orgAdmin); c != 403 {
		t.Fatalf("org admin pattern put: %d (content-blind 403)", c)
	}
	if c := e.reqStatus(t, http.MethodGet, "/api/v1/projects/proj/defects/"+defectID+"/case-runs", nil, orgAdmin); c != 403 {
		t.Fatalf("org admin case-runs read: %d (content-blind 403, not a 404 leak)", c)
	}
	if c := e.reqStatus(t, http.MethodPatch, "/api/v1/projects/proj/defects/"+defectID,
		map[string]any{"title": "x"}, orgAdmin); c != 403 {
		t.Fatalf("org admin patch: %d", c)
	}
	if c := e.reqStatus(t, http.MethodPost, "/api/v1/projects/proj/defects/"+defectID+"/merge",
		map[string]any{"into": "dfc_nope"}, orgAdmin); c != 403 {
		t.Fatalf("org admin merge: %d", c)
	}

	// --- Audit single-row (S0 fix-round finding 7): the landed PATCH
	// wrote EXACTLY one defect.update row — the service layer's auditf
	// is the single writer. (Runs before the V2 confirm-into below,
	// which adds its own defect writes.)
	code, audit := e.get(t, "/api/v1/admin/audit?limit=200", adminHdr)
	if code != 200 {
		t.Fatalf("audit list: %d %v", code, audit)
	}
	updates := 0
	for _, r := range audit["data"].([]any) {
		rm := r.(map[string]any)
		if mstr(t, rm, "action") == "defect.update" && mstr(t, rm, "target") == "defect:"+defectID {
			updates++
		}
	}
	if updates != 1 {
		t.Fatalf("PATCH must write exactly one defect.update audit row, got %d", updates)
	}

	// --- Pre-auth (D0): 401 on both D0 surfaces, never data.
	if c := e.reqStatus(t, http.MethodPost, "/api/v1/projects/proj/defects/"+defectID+"/pattern/preview",
		map[string]any{"message": "x"}, nil); c != 401 {
		t.Fatalf("unauthenticated preview: %d", c)
	}
	if c := e.reqStatus(t, http.MethodGet, "/api/v1/projects/proj/defects/"+defectID+"/case-runs", nil, nil); c != 401 {
		t.Fatalf("unauthenticated case-runs: %d", c)
	}

	// --- V2 surfaces (folded from TestDefectV2AnchorAndAuthScopes):
	// the anchor defect, its subject reads, the confirm-into write lane,
	// and the mutes activity read.
	if code, ub := e.uploadResult(t, failedResult("64000000-0000-0000-0000-000000000001",
		"hist-v2auth", "Auth.v2", "AUTH anchor", "at auth.A (a.py:1)\nat auth.B (b.py:2)"), adminHdr); code != 200 {
		t.Fatalf("seed v2: %d %v", code, ub)
	}
	var sg map[string]any
	eventually(t, "suggestion v2", func() bool {
		for _, s := range e.queueSuggestionsAdmin(t) {
			if strings.Contains(mstr(t, s, "sampleMessage"), "AUTH anchor") {
				sg = s
				return true
			}
		}
		return false
	})
	code, cb2 := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sg, "id")+"/confirm",
		map[string]any{}, adminHdr)
	if code != 200 {
		t.Fatalf("confirm v2: %d %v", code, cb2)
	}
	defectID2 := mstr(t, cb2["data"].(map[string]any), "defectId")

	// The anchor rides the defect detail (default posture: top/default).
	code, db := e.get(t, "/api/v1/projects/proj/defects/"+defectID2, adminHdr)
	if code != 200 {
		t.Fatalf("detail: %d %v", code, db)
	}
	if sa, ok := db["data"].(map[string]any)["signatureAnchor"].(map[string]any); !ok ||
		mstr(t, sa, "anchor") != "top" || mstr(t, sa, "effectiveAnchor") != "top" || mstr(t, sa, "plane") != "default" {
		t.Fatalf("defect signatureAnchor = %v", db["data"].(map[string]any)["signatureAnchor"])
	}
	// Viewer (read:*) reaches every new subject GET; the writes stay
	// triager-plane.
	for _, path := range []string{
		"/api/v1/projects/proj/triage/queue/" + mstr(t, sg, "id"),
		"/api/v1/projects/proj/triage/queue/" + mstr(t, sg, "id") + "/occurrences",
		"/api/v1/projects/proj/triage/queue/" + mstr(t, sg, "id") + "/activity",
	} {
		if code, rb := e.get(t, path, viewer); code != 200 {
			t.Fatalf("viewer read %s: %d %v", path, code, rb)
		}
	}
	// A second suggestion for the confirm-into write probes.
	if code, ub := e.uploadResult(t, failedResult("64000000-0000-0000-0000-000000000002",
		"hist-v2auth2", "Auth.v2b", "AUTH anchor two", "at auth.C (c.py:1)\nat auth.D (d.py:2)"), adminHdr); code != 200 {
		t.Fatalf("seed v2 2: %d %v", code, ub)
	}
	var sg2 map[string]any
	eventually(t, "suggestion v2 2", func() bool {
		for _, s := range e.queueSuggestionsAdmin(t) {
			if strings.Contains(mstr(t, s, "sampleMessage"), "anchor two") {
				sg2 = s
				return true
			}
		}
		return false
	})
	sg2Path := "/api/v1/projects/proj/triage/queue/" + mstr(t, sg2, "id") + "/confirm"
	if code, vb := e.post(t, sg2Path, map[string]any{"targetDefectId": defectID2}, viewer); code != 403 {
		t.Fatalf("viewer confirm-into: %d %v", code, vb)
	}
	if code, tb := e.post(t, sg2Path, map[string]any{"targetDefectId": defectID2}, triager); code != 200 {
		t.Fatalf("triager confirm-into: %d %v", code, tb)
	}
	// The mutes activity read rides mutes:read (viewer via read:*).
	code, ml := e.get(t, "/api/v1/projects/proj/mutes?limit=1", viewer)
	if code != 200 || len(ml["data"].([]any)) == 0 {
		t.Fatalf("mutes list (viewer): %d %v", code, ml)
	}
	muteID := mstr(t, mapify(t, ml["data"].([]any)[0]), "id")
	if code, ma := e.get(t, "/api/v1/projects/proj/mutes/"+muteID+"/activity", viewer); code != 200 {
		t.Fatalf("viewer mute activity: %d %v", code, ma)
	}
}

func (e *triageEnv) reqStatus(t *testing.T, method, path string, body any, hdr map[string]string) int {
	t.Helper()
	var raw []byte
	if body != nil {
		raw, _ = json.Marshal(body)
	}
	req, err := http.NewRequest(method, e.ts.URL+path, strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	code, _ := e.do(t, req)
	return code
}

// --- 5. the scope planes: defects:read gating + org-admin 403 (the
// pointed cross-org byte-identity pin lives in it_defectview_d0_orgs_test.go,
// the internal package the orgs battery's bootBattEnv cast lives in) --------
