// S0 defect-view integration battery (openspec add-defect-view-refactoring):
// the paged occurrence list, the run timeline (single + batched), the
// activity feed, the inline PATCH, the ATOMIC merge, POST /mutes with
// defectId, GET /defects?result=, and the defect-compare star pairing —
// each with the adversarial legs the S0 task names: foreign-project ids
// (404, byte-identical to unknown), hidden runs (rows vanish), the
// defects:write scope boundary (viewer vs developer bundles), and the
// orgs-slice-2 cross-org law (pointed byte-identical no-leak probes on
// top of the route sweep).
package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
)

// --- local helpers ---------------------------------------------------------------

// s0Result builds a failed allure2 result with fixed timestamps
// (deterministic 1500ms durations) and optional parameters.
func s0Result(uuid, historyID, fullName, message, trace string, params map[string]string) map[string]any {
	var plist []map[string]any
	for k, v := range params {
		plist = append(plist, map[string]any{"name": k, "value": v})
	}
	r := map[string]any{
		"uuid": uuid, "historyId": historyID, "name": fullName, "fullName": fullName,
		"status": "failed", "stage": "finished",
		"statusDetails": map[string]any{"message": message, "trace": trace},
		"parameters":    plist,
		"start":         int64(1700000000000), "stop": int64(1700000001500),
	}
	return r
}

// s0OccCount reads the defect detail's embedded occurrence count.
func (e *triageEnv) s0OccCount(t *testing.T, defectID string) int {
	t.Helper()
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
	if code != 200 {
		t.Fatalf("defect detail: %d %v", code, body)
	}
	return len(body["data"].(map[string]any)["occurrences"].([]any))
}

// s0WaitOcc waits until the defect carries exactly n occurrences.
func (e *triageEnv) s0WaitOcc(t *testing.T, defectID string, n int) {
	t.Helper()
	eventually(t, fmt.Sprintf("defect %s carries %d occurrences", defectID, n), func() bool {
		return e.s0OccCount(t, defectID) == n
	})
}

// s0RidOfRun reads the (single) result id of a run straight from the DB.
func (e *triageEnv) s0RidOfRun(t *testing.T, runID string) string {
	t.Helper()
	var rid string
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ? ORDER BY seq LIMIT 1`), runID).Scan(&rid); err != nil {
		t.Fatalf("rid of run %s: %v", runID, err)
	}
	return rid
}

// s0Branch stamps a run's branch property (source file — the property
// rule the occurrence rows and compare read).
func (e *triageEnv) s0Branch(t *testing.T, runID, branch string) {
	t.Helper()
	var orgID string
	if err := e.dbh.Read.QueryRow(`SELECT org_id FROM testruns WHERE id = ?`, runID).Scan(&orgID); err != nil {
		t.Fatalf("org of run %s: %v", runID, err)
	}
	if _, err := e.dbh.Write.Exec(e.dbh.Rebind(
		`INSERT INTO testrun_properties (org_id, testrun_id, key, value, source) VALUES (?, ?, 'branch', ?, 'file')`),
		orgID, runID, branch); err != nil {
		t.Fatalf("branch stamp: %v", err)
	}
}

// s0SeedDefect uploads the FIRST failure of a shape, waits for its
// open suggestion, confirms it, and answers (defectID, rid of the
// confirmed occurrence). The one-call seeding path every S0 test
// starts from.
func (e *triageEnv) s0SeedDefect(t *testing.T, uuid, historyID, fullName, message, trace string, params map[string]string) (string, string) {
	t.Helper()
	if code, ub := e.upload(t, s0Result(uuid, historyID, fullName, message, trace, params)); code != 200 {
		t.Fatalf("seed upload %s: %d %v", fullName, code, ub)
	}
	var sugg map[string]any
	eventually(t, "open suggestion "+fullName, func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if strings.Contains(mstr(t, s, "sampleMessage"), message[:min(20, len(message))]) {
				sugg = s
			}
		}
		return sugg != nil
	})
	rid := mstr(t, sugg, "resultId")
	code, body := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sugg, "id")+"/confirm",
		map[string]any{"note": "s0 seed"}, nil)
	if code != 200 {
		t.Fatalf("seed confirm %s: %d %v", fullName, code, body)
	}
	defectID := mstr(t, body["data"].(map[string]any), "defectId")
	e.s0WaitOcc(t, defectID, 1)
	return defectID, rid
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// s0Confirm confirms the open suggestion whose sample message contains
// needle and returns the outcome map.
func (e *triageEnv) s0Confirm(t *testing.T, needle string) map[string]any {
	t.Helper()
	var sugg map[string]any
	eventually(t, "open suggestion "+needle, func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if strings.Contains(mstr(t, s, "sampleMessage"), needle) {
				sugg = s
			}
		}
		return sugg != nil
	})
	code, body := e.post(t, "/api/v1/projects/proj/triage/queue/"+mstr(t, sugg, "id")+"/confirm",
		map[string]any{"note": "s0 confirm"}, nil)
	if code != 200 {
		t.Fatalf("confirm %s: %d %v", needle, code, body)
	}
	return body["data"].(map[string]any)
}

// patch sends one JSON PATCH.
func (e *triageEnv) patch(t *testing.T, url string, body any) (int, map[string]any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPatch, e.ts.URL+url, strings.NewReader(string(raw)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	return e.do(t, req)
}

// s0ConfirmDefect confirms the needle suggestion and returns its defect id.
func (e *triageEnv) s0ConfirmDefect(t *testing.T, needle string) string {
	t.Helper()
	out := e.s0Confirm(t, needle)
	return mstr(t, out, "defectId")
}

// --- occurrences: paging, context, differs, adversarial ----------------------------

func TestDefectS0Occurrences(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	msg := "expected 'OK' got 'CARD_DECLINED'"
	tr := traceDeclined(42)
	chrome := map[string]string{"browser": "chrome"}
	firefox := map[string]string{"browser": "firefox"}

	// Three occurrences of one defect: same case+message+trace, params
	// vary (same fingerprint — params are not signature input — but the
	// failure BODY differs: the differs mark's source).
	defectID, _ := e.s0SeedDefect(t, "51000000-0000-0000-0000-00000000000a", "hist-s0",
		"ShopTests.s0 checkout", msg, tr, chrome)
	e.s0WaitOcc(t, defectID, 1)
	ucode, up := e.upload(t, s0Result("51000000-0000-0000-0000-00000000000b", "hist-s0", "ShopTests.s0 checkout", msg, tr, firefox))
	if ucode != 200 {
		t.Fatalf("upload B: %d %v", ucode, up)
	}
	runB := mstr(t, up, "testrunId")
	e.s0WaitOcc(t, defectID, 2)
	_, up2 := e.upload(t, s0Result("51000000-0000-0000-0000-00000000000c", "hist-s0", "ShopTests.s0 checkout", msg, tr, chrome))
	runC := mstr(t, up2, "testrunId")
	e.s0WaitOcc(t, defectID, 3)
	// A fourth occurrence: the exact-multiple paging pin (4 rows / 2 per
	// page — the FINAL full page must not advertise a next).
	_, up3 := e.upload(t, s0Result("51000000-0000-0000-0000-00000000000d", "hist-s0", "ShopTests.s0 checkout", msg, tr, chrome))
	_ = up3
	e.s0WaitOcc(t, defectID, 4)
	e.s0Branch(t, runB, "beta")

	// Default page: newest first, full context per row.
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences", nil)
	if code != 200 {
		t.Fatalf("occurrences: %d %v", code, body)
	}
	page := body["data"].([]any)
	if len(page) != 4 {
		t.Fatalf("want 4 rows, got %v", page)
	}
	if int64(mnum(t, body["page"].(map[string]any), "total")) != 4 {
		t.Fatalf("total: %v", body["page"])
	}
	newest := page[0].(map[string]any)
	if mstr(t, newest, "status") != "failed" || mstr(t, newest, "caseName") != "ShopTests.s0 checkout" {
		t.Fatalf("row context: %v", newest)
	}
	if mstr(t, newest, "messageFirstLine") != msg {
		t.Fatalf("messageFirstLine: %q", mstr(t, newest, "messageFirstLine"))
	}
	if mnum(t, newest, "durationMs") != 1500 {
		t.Fatalf("durationMs: %v", newest["durationMs"])
	}
	// Branch context: run B carries beta; the others ''.
	branchOf := map[string]string{}
	for _, row := range page {
		r := row.(map[string]any)
		branchOf[mstr(t, r, "testrunId")] = mstr(t, r, "branch")
	}
	if branchOf[runB] != "beta" || branchOf[runC] != "" {
		t.Fatalf("branch per row: %v", branchOf)
	}

	// Differs: the reference is the FIRST (oldest) occurrence (chrome);
	// the firefox row differs, chrome rows do not.
	code, ascBody := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?order=asc", nil)
	if code != 200 {
		t.Fatalf("occurrences asc: %d %v", code, ascBody)
	}
	asc := ascBody["data"].([]any)
	first := asc[0].(map[string]any)
	if mstr(t, first, "branch") != "" || mstr(t, first, "testrunId") == runB {
		t.Fatalf("asc[0] should be the oldest (chrome) row: %v", first)
	}
	if first["bodyDiffers"] != false {
		t.Fatalf("the reference row must not differ from itself: %v", first)
	}
	for _, row := range asc[1:] {
		r := row.(map[string]any)
		want := mstr(t, r, "testrunId") == runB
		if r["bodyDiffers"] != want {
			t.Fatalf("bodyDiffers for %s = %v, want %v", mstr(t, r, "testrunId"), r["bodyDiffers"], want)
		}
	}

	// Keyset paging, both final-page shapes pinned (fix-round finding 1:
	// the old whole-set-count cursor advertised a next on the FINAL page):
	// limit 2 → page 2 is the last FULL page (exact multiple) — no next.
	code, p1 := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?limit=2", nil)
	if code != 200 || len(p1["data"].([]any)) != 2 {
		t.Fatalf("page 1: %d %v", code, p1)
	}
	next := mstr(t, p1["links"].(map[string]any), "next")
	if next == "" {
		t.Fatal("page 1 must carry links.next")
	}
	code, p2 := e.get(t, next, nil)
	if code != 200 || len(p2["data"].([]any)) != 2 {
		t.Fatalf("page 2: %d %v", code, p2)
	}
	if mnum(t, p2["page"].(map[string]any), "total") != 4 {
		t.Fatalf("page 2 total: %v", p2["page"])
	}
	if nxt := mstr(t, p2["links"].(map[string]any), "next"); nxt != "" {
		t.Fatalf("EXACT-MULTIPLE final page must not advertise next (4 rows, limit 2): %q", nxt)
	}
	// limit 3 → page 2 carries the remainder (1 row) — still no next.
	code, q1 := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?limit=3", nil)
	if code != 200 || len(q1["data"].([]any)) != 3 {
		t.Fatalf("3-page 1: %d %v", code, q1)
	}
	qNext := mstr(t, q1["links"].(map[string]any), "next")
	if qNext == "" {
		t.Fatal("limit-3 page 1 must carry links.next")
	}
	code, q2 := e.get(t, qNext, nil)
	if code != 200 || len(q2["data"].([]any)) != 1 {
		t.Fatalf("3-page 2: %d %v", code, q2)
	}
	if nxt := mstr(t, q2["links"].(map[string]any), "next"); nxt != "" {
		t.Fatalf("FINAL partial page must not advertise next (4 rows, limit 3): %q", nxt)
	}
	badCursor := strings.Replace(next, "cursor=", "cursor=ZmFrZQ%3D%3D", 1)
	badCursor = strings.Replace(badCursor, "&order=", "&xorder=", 1) // keep the raw walk
	if code, eb := e.get(t, badCursor+"&order=asc", nil); code != 400 {
		t.Fatalf("cursor/order cross-walk: want 400, got %d %v", code, eb)
	}

	// Foreign project: the same defect id under another project is the
	// byte-identical 404 of an unknown id (no oracle).
	fSt, fBody := e.get(t, "/api/v1/projects/otherproj/defects/"+defectID+"/occurrences", nil)
	mSt, mBody := e.get(t, "/api/v1/projects/proj/defects/dfc_nope/occurrences", nil)
	if fSt != 404 || mSt != 404 {
		t.Fatalf("foreign/unknown: %d vs %d", fSt, mSt)
	}
	fRaw, _ := json.Marshal(fBody)
	mRaw, _ := json.Marshal(mBody)
	fNorm := strings.ReplaceAll(string(fRaw), "otherproj", "proj")
	fNorm = strings.ReplaceAll(fNorm, defectID, "dfc_nope")
	if fNorm != string(mRaw) {
		t.Fatalf("foreign-project 404 is not byte-identical to unknown: %s vs %s", fNorm, mRaw)
	}

	// Hidden run: the occurrence and its row vanish (3 of 4 remain).
	if code, hb := e.post(t, "/api/v1/projects/proj/testruns/"+runC+"/hide", map[string]any{}, nil); code != 200 && code != 202 {
		t.Fatalf("hide run: %d %v", code, hb)
	}
	code, hidden := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences", nil)
	if code != 200 || len(hidden["data"].([]any)) != 3 {
		t.Fatalf("after hide: %d %v", code, hidden)
	}
	// Validation shape.
	if code, vb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?order=sideways", nil); code != 400 {
		t.Fatalf("bad order: %d %v", code, vb)
	}
	if code, vb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?limit=0", nil); code != 400 {
		t.Fatalf("bad limit: %d %v", code, vb)
	}
}

// --- timeline: ticks, evidence, batch ----------------------------------------------

func TestDefectS0TimelineAndBatch(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	msg := "expected 'OK' got 'CARD_DECLINED'"
	defectID, _ := e.s0SeedDefect(t, "52000000-0000-0000-0000-00000000000a", "hist-tl",
		"ShopTests.s0 tl", msg, traceDeclined(7), nil)

	// A second occurrence run …
	e.upload(t, s0Result("52000000-0000-0000-0000-00000000000b", "hist-tl", "ShopTests.s0 tl", msg, traceDeclined(7), nil))
	e.s0WaitOcc(t, defectID, 2)
	// … and a green run of the LINKED case: an evidence tick (no occurrence).
	_, green := e.upload(t, passedResult("52000000-0000-0000-0000-00000000000c", "hist-tl", "ShopTests.s0 tl"))
	greenRun := mstr(t, green, "testrunId")

	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/timeline", nil)
	if code != 200 {
		t.Fatalf("timeline: %d %v", code, body)
	}
	ticks := body["data"].([]any)
	if len(ticks) != 3 {
		t.Fatalf("want 3 ticks (2 occurrence runs + 1 green), got %v", ticks)
	}
	var evidence, occTicks int
	for _, tk := range ticks {
		tick := tk.(map[string]any)
		if tick["evidence"] == true {
			evidence++
			if mstr(t, tick, "testrunId") != greenRun || mnum(t, tick, "occurrences") != 0 {
				t.Fatalf("evidence tick shape: %v", tick)
			}
		}
		if mnum(t, tick, "occurrences") > 0 {
			occTicks++
		}
	}
	if evidence != 1 || occTicks != 2 {
		t.Fatalf("ticks: evidence=%d occurrence=%d", evidence, occTicks)
	}
	// Newest first.
	if mstr(t, ticks[0].(map[string]any), "testrunId") != greenRun {
		t.Fatalf("timeline not newest-first: %v", ticks)
	}

	// Batched: runs=N caps the walk; unknown ids are absent (no oracle).
	code, batch := e.get(t, "/api/v1/projects/proj/defects/timeline?ids="+defectID+",dfc_nope&runs=2", nil)
	if code != 200 {
		t.Fatalf("timeline batch: %d %v", code, batch)
	}
	data := batch["data"].(map[string]any)
	if len(data) != 1 {
		t.Fatalf("batch must answer only the visible id: %v", data)
	}
	if len(data[defectID].([]any)) != 2 {
		t.Fatalf("runs=2 cap: %v", data[defectID])
	}
	if code, eb := e.get(t, "/api/v1/projects/proj/defects/timeline", nil); code != 400 {
		t.Fatalf("batch without ids: %d %v", code, eb)
	}
	// Foreign project: byte-identical 404 twin (the orgs law, pointed).
	fSt, _ := e.get(t, "/api/v1/projects/otherproj/defects/"+defectID+"/timeline", nil)
	if fSt != 404 {
		t.Fatalf("foreign timeline: %d", fSt)
	}
}

// --- activity feed ------------------------------------------------------------------

func TestDefectS0Activity(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	defectID, _ := e.s0SeedDefect(t, "53000000-0000-0000-0000-00000000000a", "hist-act",
		"ShopTests.s0 act", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(1), nil)

	if code, b := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "fixed", "note": "fixed in 1.2.3"}, nil); code != 200 {
		t.Fatalf("transition: %d %v", code, b)
	}
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/activity", nil)
	if code != 200 {
		t.Fatalf("activity: %d %v", code, body)
	}
	entries := body["data"].([]any)
	if len(entries) < 3 { // created + known (confirm) + fixed
		t.Fatalf("want >=3 entries, got %v", entries)
	}
	// Newest first: the transition moment's rows lead (the human note and,
	// same millisecond, the system's defect-driven mute lift), and the
	// human note rides verbatim.
	found := false
	for _, e := range entries[:min(2, len(entries))] {
		en := e.(map[string]any)
		if strings.Contains(mstr(t, en, "note"), "fixed in 1.2.3") {
			if mstr(t, en, "actor") == "" {
				t.Fatalf("actor missing: %v", en)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("the human note must lead the feed: %v", entries)
	}
	lastAt := mnum(t, entries[0].(map[string]any), "createdAt")
	for _, e := range entries[1:] {
		en := e.(map[string]any)
		if mnum(t, en, "createdAt") > lastAt {
			t.Fatalf("feed not newest-first: %v", entries)
		}
		lastAt = mnum(t, en, "createdAt")
	}
	if int64(mnum(t, body["page"].(map[string]any), "total")) < 3 {
		t.Fatalf("activity total: %v", body["page"])
	}
	// A foreign defect id is the plain 404.
	if code, _ := e.get(t, "/api/v1/projects/proj/defects/dfc_nope/activity", nil); code != 404 {
		t.Fatal("unknown defect activity must 404")
	}
}

// --- the atomic merge -----------------------------------------------------------------

func TestDefectS0MergeAtomic(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// Two signature-distinct defects, one occurrence each.
	src, _ := e.s0SeedDefect(t, "53100000-0000-0000-0000-00000000000a", "hist-mrg1",
		"ShopTests.s0 merge src", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(3), nil)
	tgt, _ := e.s0SeedDefect(t, "53100000-0000-0000-0000-00000000000b", "hist-mrg2",
		"ShopTests.s0 merge tgt", msgTimeout, "TimeoutError: page.waitForSelector: Timeout 30000ms exceeded\n    at ShopTests.pay (pay.spec.ts:9)", nil)
	if e.s0OccCount(t, src) != 1 || e.s0OccCount(t, tgt) != 1 {
		t.Fatalf("seed occurrence counts: src=%d tgt=%d", e.s0OccCount(t, src), e.s0OccCount(t, tgt))
	}

	// Guards first: self-merge, unknown target, foreign-project target.
	if code, b := e.post(t, "/api/v1/projects/proj/defects/"+src+"/merge", map[string]any{"into": src}, nil); code != 400 {
		t.Fatalf("self merge: %d %v", code, b)
	}
	if code, b := e.post(t, "/api/v1/projects/proj/defects/"+src+"/merge", map[string]any{"into": "dfc_nope"}, nil); code != 404 {
		t.Fatalf("unknown into: %d %v", code, b)
	}
	fSt, _ := e.post(t, "/api/v1/projects/otherproj/defects/"+src+"/merge", map[string]any{"into": tgt}, nil)
	if fSt != 404 {
		t.Fatalf("foreign source: %d", fSt)
	}

	// The happy merge: broaden + void + retire, ONE transaction.
	code, out := e.post(t, "/api/v1/projects/proj/defects/"+src+"/merge",
		map[string]any{"into": tgt, "invalidate": true}, nil)
	if code != 200 {
		t.Fatalf("merge: %d %v", code, out)
	}
	res := out["data"].(map[string]any)
	if res["broadened"] != true || res["reason"] != nil {
		t.Fatalf("merge result: %v", res)
	}
	if mnum(t, res, "detached") < 1 {
		t.Fatalf("detached: %v", res)
	}
	// The source's occurrence re-attached to the TARGET (its shape now
	// matches the broadened override); the source is empty and invalid.
	e.s0WaitOcc(t, tgt, 2)
	if e.s0OccCount(t, src) != 0 {
		t.Fatalf("source must be emptied, has %d", e.s0OccCount(t, src))
	}
	if mstr(t, res["source"].(map[string]any), "state") != "invalid" {
		t.Fatalf("source state: %v", res["source"])
	}
	if mstr(t, res["defect"].(map[string]any), "matchSource") != "override" {
		t.Fatalf("target matchSource: %v", res["defect"])
	}
	// Invalid target (fix-round finding 2): src is invalid now (the
	// invalidate above) — merging INTO it refuses 409, nothing can ever
	// attach to a voided defect (and the write never ran: src's
	// occurrences stay 0, its void override untouched).
	if code, b := e.post(t, "/api/v1/projects/proj/defects/"+tgt+"/merge",
		map[string]any{"into": src}, nil); code != 409 {
		t.Fatalf("invalid target: %d %v", code, b)
	}
	if e.s0OccCount(t, src) != 0 {
		t.Fatalf("invalid-target refusal must not mutate: src has %d", e.s0OccCount(t, src))
	}
	// A new failure of the source's shape attaches to the TARGET now.
	e.upload(t, s0Result("53000000-0000-0000-0000-00000000000d", "hist-merge-src", "ShopTests.s0 pay",
		msgTimeout, "TimeoutError: page.waitForSelector: Timeout 30000ms exceeded\n    at ShopTests.pay (pay.spec.ts:9)", nil))
	e.s0WaitOcc(t, tgt, 3)

	// opposite-wildcards: a signature-less source cannot widen a
	// signature-bearing target — the source voids, the target does NOT
	// broaden (reason rides the result, the client strip's honest case).
	code, cb := e.post(t, "/api/v1/projects/proj/defects", map[string]any{"title": "hand-made defect"}, nil)
	if code != 201 {
		t.Fatalf("hand create: %d %v", code, cb)
	}
	handID := mstr(t, cb["data"].(map[string]any), "id")
	code, ow := e.post(t, "/api/v1/projects/proj/defects/"+handID+"/merge", map[string]any{"into": tgt}, nil)
	if code != 200 {
		t.Fatalf("opposite-wildcards merge: %d %v", code, ow)
	}
	owRes := ow["data"].(map[string]any)
	if owRes["broadened"] != false || mstr(t, owRes, "reason") != "opposite-wildcards" {
		t.Fatalf("opposite-wildcards result: %v", owRes)
	}
	if mstr(t, owRes["source"].(map[string]any), "matchSource") != "override" {
		t.Fatalf("voided source matchSource: %v", owRes["source"])
	}

	// target-patternless (fix-round finding 5): a signature-bearing
	// source merging INTO a signature-less computed target — the
	// target's empty pair is NO pattern (fingerprint-only matching),
	// never an already-covered wildcard. The source still voids.
	code, ac2 := e.post(t, "/api/v1/projects/proj/defects", map[string]any{"title": "second hand"}, nil)
	if code != 201 {
		t.Fatalf("second hand create: %d %v", code, ac2)
	}
	hand2 := mstr(t, ac2["data"].(map[string]any), "id")
	src2, _ := e.s0SeedDefect(t, "53100000-0000-0000-0000-00000000000c", "hist-mrg3",
		"ShopTests.s0 merge src2", "expected 'OK' got 'EXPIRED_CARD'",
		"AssertionError: card expired\n    at ShopTests.charge (charge.spec.ts:7)", nil)
	if e.s0OccCount(t, src2) != 1 {
		t.Fatalf("src2 seed occurrence count: %d", e.s0OccCount(t, src2))
	}
	code, tp := e.post(t, "/api/v1/projects/proj/defects/"+src2+"/merge", map[string]any{"into": hand2}, nil)
	if code != 200 {
		t.Fatalf("target-patternless merge: %d %v", code, tp)
	}
	tpRes := tp["data"].(map[string]any)
	if tpRes["broadened"] != false || mstr(t, tpRes, "reason") != "target-patternless" {
		t.Fatalf("target-patternless result: %v", tpRes)
	}
	if mstr(t, tpRes["source"].(map[string]any), "matchSource") != "override" {
		t.Fatalf("patternless merge must still void the source: %v", tpRes["source"])
	}
	tgtOut := tpRes["defect"].(map[string]any)
	if mstr(t, tgtOut, "matchSource") != "computed" || tgtOut["patternOverride"] != nil {
		t.Fatalf("patternless target must stay computed and un-overridden: %v", tgtOut)
	}
	// The source's occurrence did NOT re-attach to the patternless
	// target (nothing can attach to it) — it went back to triage.
	eventually(t, "src2's occurrence re-enters the queue", func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if strings.Contains(mstr(t, s, "sampleMessage"), "EXPIRED_CARD") {
				return true
			}
		}
		return false
	})

	// already-covered, the honest shape: a target whose override EQUALS
	// the source's generated pair (the union is the target's own pair —
	// nothing to broaden). Seed src3, pin its generated pair onto hand2
	// as an override, then merge: reason already-covered, both survive.
	src3, _ := e.s0SeedDefect(t, "53100000-0000-0000-0000-00000000000d", "hist-mrg4",
		"ShopTests.s0 merge src3", "expected 'OK' got 'CARD_CANCELED'",
		"AssertionError: canceled\n    at ShopTests.cancel (cancel.spec.ts:5)", nil)
	code, s3d := e.get(t, "/api/v1/projects/proj/defects/"+src3, nil)
	if code != 200 {
		t.Fatalf("src3 detail: %d %v", code, s3d)
	}
	gen := s3d["data"].(map[string]any)["defect"].(map[string]any)["generatedPattern"].(map[string]any)
	if code, pb := e.put(t, "/api/v1/projects/proj/defects/"+hand2+"/pattern",
		map[string]any{"message": mstr(t, gen, "message"), "trace": mstr(t, gen, "trace")}); code != 200 {
		t.Fatalf("pin override for already-covered: %d %v", code, pb)
	}
	code, acv := e.post(t, "/api/v1/projects/proj/defects/"+src3+"/merge", map[string]any{"into": hand2}, nil)
	if code != 200 {
		t.Fatalf("already-covered merge: %d %v", code, acv)
	}
	acRes := acv["data"].(map[string]any)
	if acRes["broadened"] != false || mstr(t, acRes, "reason") != "already-covered" {
		t.Fatalf("already-covered result: %v", acRes)
	}
	// already-covered still ABSORBS the source's occurrences — the
	// target's own pair already claims that shape, so the voided
	// source's rows re-attach to the unchanged target (that IS
	// "covered"); only the pair itself is untouched.
	if n := mnum(t, acRes["defect"].(map[string]any), "occurrences"); n < 1 {
		t.Fatalf("already-covered target must absorb the source's rows via its own pair: %v", acRes["defect"])
	}
}

// --- PATCH -----------------------------------------------------------------------------

func TestDefectS0Patch(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	defectID, _ := e.s0SeedDefect(t, "53200000-0000-0000-0000-00000000000a", "hist-pat",
		"ShopTests.s0 patch", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(4), nil)

	code, out := e.patch(t, "/api/v1/projects/proj/defects/"+defectID,
		map[string]any{"title": "Checkout declines every card", "category": "test"})
	if code != 200 {
		t.Fatalf("patch: %d %v", code, out)
	}
	d := out["data"].(map[string]any)
	if mstr(t, d, "title") != "Checkout declines every card" || mstr(t, d, "category") != "test" {
		t.Fatalf("patched fields: %v", d)
	}
	// Category-only and title-only both work; the untouched field holds.
	if code, ob := e.patch(t, "/api/v1/projects/proj/defects/"+defectID, map[string]any{"category": "env"}); code != 200 {
		t.Fatalf("category patch: %d %v", code, ob)
	} else if mstr(t, ob["data"].(map[string]any), "title") != "Checkout declines every card" {
		t.Fatalf("title must hold: %v", ob)
	}
	// Validation: empty body, empty title, bad category — all 400.
	if code, vb := e.patch(t, "/api/v1/projects/proj/defects/"+defectID, map[string]any{}); code != 400 {
		t.Fatalf("empty patch: %d %v", code, vb)
	}
	if code, vb := e.patch(t, "/api/v1/projects/proj/defects/"+defectID, map[string]any{"title": "  "}); code != 400 {
		t.Fatalf("blank title: %d %v", code, vb)
	}
	if code, vb := e.patch(t, "/api/v1/projects/proj/defects/"+defectID, map[string]any{"category": "nope"}); code != 400 {
		t.Fatalf("bad category: %d %v", code, vb)
	}
	// Foreign + unknown ids: byte-identical 404s.
	fSt, fB := e.patch(t, "/api/v1/projects/otherproj/defects/"+defectID, map[string]any{"title": "x"})
	mSt, mB := e.patch(t, "/api/v1/projects/proj/defects/dfc_nope", map[string]any{"title": "x"})
	if fSt != 404 || mSt != 404 {
		t.Fatalf("patch ids: %d %d", fSt, mSt)
	}
	fRaw, _ := json.Marshal(fB)
	mRaw, _ := json.Marshal(mB)
	fNorm := strings.ReplaceAll(string(fRaw), "otherproj", "proj")
	fNorm = strings.ReplaceAll(fNorm, defectID, "dfc_nope")
	if fNorm != string(mRaw) {
		t.Fatalf("foreign patch 404 not byte-identical: %s vs %s", fNorm, mRaw)
	}
}

// --- POST /mutes with defectId -----------------------------------------------------------

func TestDefectS0MuteUntilFixed(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	// The defect under test …
	defectID, _ := e.s0SeedDefect(t, "53300000-0000-0000-0000-00000000000a", "hist-mute1",
		"ShopTests.s0 mute1", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(5), nil)
	// … and an UNLINKED case to mute (no auto-mute row can pre-exist for
	// it — the idempotent re-create returns the AUTO row otherwise).
	_, _ = e.s0SeedDefect(t, "53300000-0000-0000-0000-00000000000b", "hist-mute2",
		"ShopTests.s0 mute2", msgTimeout, "TimeoutError: page.waitForSelector: Timeout 30000ms exceeded\n    at ShopTests.pay (pay.spec.ts:9)", nil)
	code, db2 := e.get(t, "/api/v1/projects/proj/defects?state=known&category=product", nil)
	if code != 200 {
		t.Fatalf("defect list: %d %v", code, db2)
	}
	var other string
	for _, d := range db2["data"].([]any) {
		dm := d.(map[string]any)
		if mstr(t, dm, "id") != defectID {
			other = mstr(t, dm, "id")
		}
	}
	code, db2 = e.get(t, "/api/v1/projects/proj/defects/"+other, nil)
	if code != 200 {
		t.Fatalf("other detail: %d %v", code, db2)
	}
	links := db2["data"].(map[string]any)["links"].([]any)
	if len(links) != 1 {
		t.Fatalf("other links: %v", links)
	}
	caseID := mstr(t, links[0].(map[string]any), "caseId")

	// defectId mute: 201, the row carries the defect, no expiry.
	code, mb := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseIds": []string{caseID}, "reason": "Known defect: declines", "defectId": defectID}, nil)
	if code != 201 {
		t.Fatalf("defect mute: %d %v", code, mb)
	}
	mute := mb["data"].([]any)[0].(map[string]any)
	if mstr(t, mute, "defectId") != defectID || mute["until"] != nil {
		t.Fatalf("defect mute row: %v", mute)
	}
	muteID := mstr(t, mute, "id")

	// Idempotent per (case, defect), BOTH fields re-POSTed (fix-round
	// finding 4): the re-POST answers the SAME row and the new call's
	// until/reason are IGNORED (documented in the OpenAPI MuteBody —
	// POST is idempotent-create, not PATCH; lift + re-create to change).
	later := time.Now().Add(72 * time.Hour).UnixMilli()
	code, mb2 := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseIds": []string{caseID}, "reason": "again", "until": later, "defectId": defectID}, nil)
	if code != 201 {
		t.Fatalf("re-mute: %d %v", code, mb2)
	}
	reRow := mb2["data"].([]any)[0].(map[string]any)
	if got := mstr(t, reRow, "id"); got != muteID {
		t.Fatalf("re-mute must answer the existing row: %s vs %s", got, muteID)
	}
	if reRow["until"] != nil {
		t.Fatalf("re-mute must NOT apply the new until: %v", reRow)
	}
	if mstr(t, reRow, "reason") != "Known defect: declines" {
		t.Fatalf("re-mute must NOT apply the new reason: %v", reRow)
	}

	// until+defectId COMPOSE (fix-round finding 4): a fresh (case,
	// defect) pair with BOTH fields creates a row carrying both —
	// whichever comes first lifts it. Third seed = a third case.
	_, _ = e.s0SeedDefect(t, "53300000-0000-0000-0000-00000000000c", "hist-mute3",
		"ShopTests.s0 mute3", "expected 'OK' got 'DUPLICATE_CHARGE'",
		"AssertionError: double charge\n    at ShopTests.dup (dup.spec.ts:3)", nil)
	code, db3 := e.get(t, "/api/v1/projects/proj/defects?state=known&category=product", nil)
	if code != 200 {
		t.Fatalf("defect list: %d %v", code, db3)
	}
	var third string
	for _, d := range db3["data"].([]any) {
		dm := d.(map[string]any)
		if mstr(t, dm, "id") != defectID && mstr(t, dm, "id") != other {
			third = mstr(t, dm, "id")
		}
	}
	code, dd3 := e.get(t, "/api/v1/projects/proj/defects/"+third, nil)
	if code != 200 {
		t.Fatalf("third detail: %d %v", code, dd3)
	}
	case3 := mstr(t, dd3["data"].(map[string]any)["links"].([]any)[0].(map[string]any), "caseId")
	code, ub := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": case3, "reason": "dated + defect", "until": later, "defectId": defectID}, nil)
	if code != 201 {
		t.Fatalf("both-fields mute: %d %v", code, ub)
	}
	bothRow := ub["data"].([]any)[0].(map[string]any)
	if mstr(t, bothRow, "defectId") != defectID || int64(mnum(t, bothRow, "until")) != later {
		t.Fatalf("both-fields row must carry until AND defectId: %v", bothRow)
	}
	bothID := mstr(t, bothRow, "id")

	// The plain dated control (no defectId): must survive every defect
	// fix that follows — expiry is its only death.
	code, dub := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": caseID, "reason": "dated", "until": later}, nil)
	if code != 201 {
		t.Fatalf("dated mute: %d %v", code, dub)
	}

	// Guards: unknown defect 404 (byte-identical to a foreign one),
	// unknown case 404.
	if code, gb := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": caseID, "reason": "x", "defectId": "dfc_nope"}, nil); code != 404 {
		t.Fatalf("unknown defect mute: %d %v", code, gb)
	}
	if code, gb := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": "case_nope", "reason": "x", "defectId": defectID}, nil); code != 404 {
		t.Fatalf("unknown case mute: %d %v", code, gb)
	}

	// defectId against an ALREADY-CLOSED defect refuses 409
	// (fix-round finding 3): the lift rides the TRANSITION, so this mute
	// would live forever. Fix `other` first, then try to tie a mute to it.
	if code, tb := e.post(t, "/api/v1/projects/proj/defects/"+other+"/transition",
		map[string]any{"to": "fixed"}, nil); code != 200 {
		t.Fatalf("fix other: %d %v", code, tb)
	}
	if code, gb := e.post(t, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": caseID, "reason": "too late", "defectId": other}, nil); code != 409 {
		t.Fatalf("defect mute on a fixed defect: %d %v", code, gb)
	}

	// THE LIFT: fixed lifts BOTH defect-driven rows — the bare one and
	// the dated+defect composite (until still 72h out — the defect's
	// fix wins the race); the plain dated row survives.
	if code, tb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/transition",
		map[string]any{"to": "fixed"}, nil); code != 200 {
		t.Fatalf("fixed: %d %v", code, tb)
	}
	gone := map[string]bool{muteID: true, bothID: true}
	code, lst := e.get(t, "/api/v1/projects/proj/mutes?case="+caseID, nil)
	if code != 200 {
		t.Fatalf("mutes list: %d %v", code, lst)
	}
	datedSurvived := false
	for _, m := range lst["data"].([]any) {
		mm := m.(map[string]any)
		if gone[mstr(t, mm, "id")] {
			t.Fatalf("defect-driven mute survived the fix: %v", mm)
		}
		if mm["defectId"] == nil && strings.Contains(mstr(t, mm, "reason"), "dated") {
			datedSurvived = true
		}
	}
	if !datedSurvived {
		t.Fatalf("the dated mute must survive the defect's fix: %v", lst["data"])
	}
	code, lst3 := e.get(t, "/api/v1/projects/proj/mutes?case="+case3, nil)
	if code != 200 {
		t.Fatalf("mutes list case3: %d %v", code, lst3)
	}
	for _, m := range lst3["data"].([]any) {
		mm := m.(map[string]any)
		if mstr(t, mm, "id") == bothID {
			t.Fatalf("the dated+defect composite must lift on the fix (until notwithstanding): %v", mm)
		}
	}
}

// --- GET /defects?result= (the known-defect chip) -----------------------------------------

func TestDefectS0DefectsByResult(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	defectID, rid := e.s0SeedDefect(t, "53400000-0000-0000-0000-00000000000a", "hist-chip",
		"ShopTests.s0 chip", "expected 'OK' got 'CARD_DECLINED'", traceDeclined(6), nil)
	_ = defectID

	code, dd := e.get(t, "/api/v1/projects/proj/defects/"+defectID, nil)
	if code != 200 {
		t.Fatalf("detail: %d %v", code, dd)
	}
	occs := dd["data"].(map[string]any)["occurrences"].([]any)
	if mstr(t, occs[0].(map[string]any), "resultId") != rid {
		t.Fatalf("detail rid mismatch: %v", occs[0])
	}

	code, lst := e.get(t, "/api/v1/projects/proj/defects?result="+rid, nil)
	if code != 200 {
		t.Fatalf("by result: %d %v", code, lst)
	}
	items := lst["data"].([]any)
	if len(items) != 1 || mstr(t, items[0].(map[string]any), "id") != defectID {
		t.Fatalf("chip lookup: %v", items)
	}
	// A passed result's rid and a garbage rid: the honest empty list.
	_, green := e.upload(t, passedResult("54000000-0000-0000-0000-00000000000e", "hist-chip", "ShopTests.s0 chip"))
	grun := mstr(t, green, "testrunId")
	grid := e.s0RidOfRun(t, grun)
	for _, probe := range []string{grid, "res_nope"} {
		code, eb := e.get(t, "/api/v1/projects/proj/defects?result="+probe, nil)
		if code != 200 || len(eb["data"].([]any)) != 0 {
			t.Fatalf("result=%s: %d %v", probe, code, eb)
		}
	}
}

// --- compare: the star pairing -------------------------------------------------------------

func TestDefectS0Compare(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	msgA := "expected 'OK' got 'CARD_DECLINED'"
	msgB := "expected 'OK' got 'INSUFFICIENT_FUNDS'"
	trA := traceDeclined(42)
	// trB must NORMALIZE differently from trA (a different frame, not
	// just a different line number — numbers collapse to <n>): under the
	// unscoped default the case key no longer splits same-shape failures,
	// so a normalize-identical trace would FULL-tier attach instead of
	// opening the message-tier row this step exists to create.
	trB := "AssertionError: expected 'OK' got 'CARD_DECLINED'\n    at ShopTests.regression (other.spec.ts:9)\n    at runTest (runner.js:100)"
	chrome := map[string]string{"browser": "chrome"}

	// A (oldest), B, C: one case; params vary. Serialised attaches keep
	// created_at strictly increasing (the base resolution's order).
	defectID, ridA := e.s0SeedDefect(t, "55000000-0000-0000-0000-00000000000a", "hist-cmp",
		"ShopTests.s0 cmp", msgA, trA, chrome)
	e.s0WaitOcc(t, defectID, 1)
	_, upB := e.upload(t, s0Result("55000000-0000-0000-0000-00000000000b", "hist-cmp", "ShopTests.s0 cmp", msgA, trA, map[string]string{"browser": "firefox"}))
	_ = upB
	e.s0WaitOcc(t, defectID, 2)
	_, upC := e.upload(t, s0Result("55000000-0000-0000-0000-00000000000c", "hist-cmp", "ShopTests.s0 cmp", msgA, trA, chrome))
	_ = upC
	e.s0WaitOcc(t, defectID, 3)

	// D: case 2, same message, different trace → message-tier merge on
	// confirm (a sameCase=false, trace-differs row).
	e.upload(t, s0Result("55000000-0000-0000-0000-00000000000d", "hist-cmp2", "ShopTests.s0 other", msgA, trB, chrome))
	out := e.s0Confirm(t, "CARD_DECLINED")
	if out["attached"] != true {
		t.Fatalf("message-tier confirm must attach: %v", out)
	}
	e.s0WaitOcc(t, defectID, 4)

	// Broaden the message via an override (trace wildcard: every existing
	// row keeps its claim), then E attaches with msgB — a message-differs
	// row with an identical trace and params.
	if code, pb := e.put(t, "/api/v1/projects/proj/defects/"+defectID+"/pattern",
		map[string]any{"message": `(?i)expected ok got`, "trace": ""}); code != 200 {
		t.Fatalf("pattern broaden: %d %v", code, pb)
	}
	_, upE := e.upload(t, s0Result("55000000-0000-0000-0000-00000000000e", "hist-cmp3", "ShopTests.s0 third", msgB, trA, chrome))
	eventually(t, "E lands (attach or suggestion)", func() bool {
		return e.s0OccCount(t, defectID) == 5 || len(e.queueSuggestions(t, "open")) > 0
	})
	if e.s0OccCount(t, defectID) != 5 {
		qs := e.queueSuggestions(t, "open")
		if len(qs) == 0 {
			t.Fatalf("E neither attached nor suggested (defect %s occ=%d)", defectID, e.s0OccCount(t, defectID))
		}
		sg := qs[0]
		rid := mstr(t, sg, "resultId")
		var name, message, testrun string
		var params []byte
		if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
			`SELECT COALESCE(name,''), COALESCE(message,''), testrun_id, parameters_json FROM test_results WHERE id = ?`), rid).
			Scan(&name, &message, &testrun, &params); err != nil {
			t.Fatalf("probe result %s: %v", rid, err)
		}
		t.Fatalf("E minted a suggestion instead of override-attaching: sg=%v result name=%s msg=%s run=%s params=%s", sg, name, message, testrun, params)
	}

	ridA_ := ridA
	_ = ridA_
	runE := mstr(t, upE, "testrunId")
	ridE := e.s0RidOfRun(t, runE)
	_ = ridA_

	// Default: base = oldest occurrence (echoed), newest-first walk.
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare", nil)
	if code != 200 {
		t.Fatalf("compare: %d %v", code, body)
	}
	if mstr(t, body["base"].(map[string]any), "resolved") != "oldest" {
		t.Fatalf("base resolved: %v", body["base"])
	}
	baseRID := mstr(t, body["base"].(map[string]any), "rid")
	if baseRID != ridA {
		t.Fatalf("base rid: %s want %s", baseRID, ridA)
	}
	// The delta over the WHOLE set: same 2 (A, C), message 1 (E),
	// trace 1 (D), other 1 (B: params).
	delta := body["delta"].(map[string]any)
	for field, want := range map[string]float64{"same": 2, "messageDiffers": 1, "traceDiffers": 1, "otherDiffers": 1} {
		if mnum(t, delta, field) != want {
			t.Fatalf("delta.%s = %v, want %v (delta %v)", field, delta[field], want, delta)
		}
	}
	if mnum(t, delta, "cases") != 3 || mnum(t, delta, "runs") != 5 {
		t.Fatalf("delta cases/runs: %v", delta)
	}
	// Items: newest first; E first with body=message and delta 0.
	items := body["data"].([]any)
	if len(items) != 5 {
		t.Fatalf("items: %v", items)
	}
	top := items[0].(map[string]any)
	if mstr(t, top, "rid") != ridE || mstr(t, top, "body") != "message" || top["sameCase"] != false {
		t.Fatalf("newest item: %v", top)
	}
	if mnum(t, top, "durationDelta") != 0 {
		t.Fatalf("durationDelta (all 1500ms): %v", top)
	}

	// Explicit base; a base outside the defect is an honest 400.
	code, bb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare?base="+ridE, nil)
	if code != 200 || mstr(t, bb["base"].(map[string]any), "resolved") != "explicit" {
		t.Fatalf("explicit base: %d %v", code, bb)
	}
	if code, xb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare?base=res_nope", nil); code != 400 {
		t.Fatalf("foreign base: %d %v", code, xb)
	}

	// Scope filters: case (base's case only) — D and E drop.
	code, cb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare?scope=case&order=asc", nil)
	if code != 200 {
		t.Fatalf("scope case: %d %v", code, cb)
	}
	cItems := cb["data"].([]any)
	if len(cItems) != 3 || mnum(t, cb["page"].(map[string]any), "total") != 3 {
		t.Fatalf("scope=case items: %v", cb)
	}
	for _, it := range cItems {
		if it.(map[string]any)["sameCase"] != true {
			t.Fatalf("scope=case leaked a foreign-case row: %v", it)
		}
	}

	// Keyset paging with the cursor pin; a cursor from another walk
	// (order flipped) refuses.
	code, p1 := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare?limit=2&order=asc", nil)
	if code != 200 || len(p1["data"].([]any)) != 2 {
		t.Fatalf("compare page 1: %d %v", code, p1)
	}
	next := mstr(t, p1["links"].(map[string]any), "next")
	if next == "" || !strings.Contains(next, "base=") {
		t.Fatalf("cursor pin: %q", next)
	}
	crossWalk := strings.Replace(next, "order=asc", "order=desc", 1)
	if code, bad := e.get(t, crossWalk, nil); code != 400 {
		t.Fatalf("cross-walk cursor: %d %v", code, bad)
	}
	seen := len(p1["data"].([]any))
	pages := 1
	for next != "" && pages < 5 {
		code, p2 := e.get(t, next, nil)
		if code != 200 {
			t.Fatalf("compare page %d: %d %v", pages+1, code, p2)
		}
		seen += len(p2["data"].([]any))
		next = mstr(t, p2["links"].(map[string]any), "next")
		pages++
	}
	if seen != 5 {
		t.Fatalf("walked %d items over %d pages, want all 5", seen, pages)
	}

	// Hidden run: its row leaves the pairing and the delta.
	if code, hb := e.post(t, "/api/v1/projects/proj/testruns/"+runE+"/hide", map[string]any{}, nil); code != 200 && code != 202 {
		t.Fatalf("hide: %d %v", code, hb)
	}
	code, hidden := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare", nil)
	if code != 200 || len(hidden["data"].([]any)) != 4 {
		t.Fatalf("hidden compare: %d %v", code, hidden)
	}
	if mnum(t, hidden["delta"].(map[string]any), "messageDiffers") != 0 {
		t.Fatalf("hidden delta must drop E: %v", hidden["delta"])
	}

	// Foreign defect: byte-identical 404 twin.
	fSt, fBody := e.get(t, "/api/v1/projects/otherproj/defects/"+defectID+"/compare", nil)
	mSt, mBody := e.get(t, "/api/v1/projects/proj/defects/dfc_nope/compare", nil)
	if fSt != 404 || mSt != 404 {
		t.Fatalf("compare ids: %d %d", fSt, mSt)
	}
	fRaw, _ := json.Marshal(fBody)
	mRaw, _ := json.Marshal(mBody)
	fNorm := strings.ReplaceAll(string(fRaw), "otherproj", "proj")
	fNorm = strings.ReplaceAll(fNorm, defectID, "dfc_nope")
	if fNorm != string(mRaw) {
		t.Fatalf("foreign compare 404 not byte-identical: %s vs %s", fNorm, mRaw)
	}
	// Bad scope and bad order refuse.
	if code, sb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare?scope=everything", nil); code != 400 {
		t.Fatalf("bad scope: %d %v", code, sb)
	}
	if code, ob := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/compare?order=down", nil); code != 400 {
		t.Fatalf("bad order: %d %v", code, ob)
	}
}

// s0ConfirmSuggResult returns the result id of the suggestion's
// triggering occurrence (the confirmed attach's rid).
func (e *triageEnv) s0ConfirmSuggResult(t *testing.T, needle string) string {
	t.Helper()
	var sugg map[string]any
	eventually(t, "open suggestion "+needle, func() bool {
		for _, s := range e.queueSuggestions(t, "open") {
			if strings.Contains(mstr(t, s, "sampleMessage"), needle) {
				sugg = s
			}
		}
		return sugg != nil
	})
	return mstr(t, sugg, "resultId")
}

// --- the defects:write scope boundary (content-plane law) -----------------------------------

func TestDefectS0AuthScopes(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, func(c *config.Config) {
		c.AuthMode = config.AuthKeys
		c.AdminToken = adminToken
		c.KeyPepper = "s0-pepper"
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

	// Seed one defect + one failure for the mute guard.
	if code, ub := e.uploadResult(t, failedResult("56000000-0000-0000-0000-00000000000f",
		"hist-s0a", "Auth.s0", msgTimeout, "TimeoutError: t"), adminHdr); code != 200 {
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

	// Reads: viewer (read:*) reaches every new GET.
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
	// Writes: viewer 403s on every new write surface (PATCH, merge, and
	// the defectId mute rides mutes:write — probed via a plain mute too).
	req403 := func(method, path string, body any, hdr map[string]string) int {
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
	if c := req403(http.MethodPatch, "/api/v1/projects/proj/defects/"+defectID,
		map[string]any{"title": "x"}, viewer); c != 403 {
		t.Fatalf("viewer patch: %d", c)
	}
	if c := req403(http.MethodPost, "/api/v1/projects/proj/defects/"+defectID+"/merge",
		map[string]any{"into": "other"}, viewer); c != 403 {
		t.Fatalf("viewer merge: %d", c)
	}
	if c := req403(http.MethodPost, "/api/v1/projects/proj/mutes",
		map[string]any{"caseId": "c1", "reason": "r", "defectId": defectID}, viewer); c != 403 {
		t.Fatalf("viewer defect mute: %d", c)
	}
	// Developer (triager) writes land.
	if c := req403(http.MethodPatch, "/api/v1/projects/proj/defects/"+defectID,
		map[string]any{"title": "renamed by triager"}, triager); c != 200 {
		t.Fatalf("triager patch: %d", c)
	}

	// Org admin (fix-round finding 8): governance is content-blind by
	// the user ruling — the org-admin bundle carries no defects:write,
	// so PATCH and merge answer the middleware's 403 BEFORE any handler
	// runs (never a 404 that would leak the defect's existence). The
	// throwaway first user absorbs the empty install's bootstrap (the
	// first-user law would otherwise mint our admin as owner).
	code, fb := e.post(t, "/api/v1/admin/users",
		map[string]any{"login": "s0.installer", "password": "password-one", "org_role": "developer"}, adminHdr)
	if code != 201 {
		t.Fatalf("first-user absorber: %d %v", code, fb)
	}
	code, ab := e.post(t, "/api/v1/admin/users",
		map[string]any{"login": "s0.orgadmin", "password": "password-one", "org_role": "admin"}, adminHdr)
	if code != 201 {
		t.Fatalf("create org admin: %d %v", code, ab)
	}
	code, lb := e.post(t, "/api/v1/auth/login",
		map[string]any{"login": "s0.orgadmin", "password": "password-one", "session_name": "s0"}, nil)
	if code != 200 {
		t.Fatalf("org admin login: %d %v", code, lb)
	}
	orgAdmin := map[string]string{"Authorization": "Bearer " + mstr(t, lb, "token")}
	if c := req403(http.MethodPatch, "/api/v1/projects/proj/defects/"+defectID,
		map[string]any{"title": "x"}, orgAdmin); c != 403 {
		t.Fatalf("org admin patch: %d", c)
	}
	if c := req403(http.MethodPost, "/api/v1/projects/proj/defects/"+defectID+"/merge",
		map[string]any{"into": "dfc_nope"}, orgAdmin); c != 403 {
		t.Fatalf("org admin merge: %d", c)
	}

	// Audit single-row (fix-round finding 7): the landed PATCH wrote
	// EXACTLY one defect.update row — the service layer's auditf is the
	// single writer (the route-level Record was the duplicate).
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
}
