package server_test

// The runs scope + the timeline's retry-law fields (openspec
// add-defect-view-refactoring, owner round 2026-11-10, items 1+3+5):
//
//   - GET /defects/{id}/occurrences?scope=runs answers the runs tab's
//     universe: linked ∪ affected cases × their LATEST attempt per run,
//     one row per (case, run) pair, each row carrying the honest
//     matchState (matched | ran | passed | skipped; ran means
//     failed/broken without a match, the dot's ranNoMatch law), the
//     case full name, the result's own full name, and the attempt set
//     (retries never ride as peer rows: the last attempt is the row).
//   - GET /defects/{id}/timeline ticks gain latestOccurrences (the hit
//     dot's count under the retry law), ranNoMatch (the honest
//     failed-without-matching fact) and retries (the aria mention).
//
// Adversarial legs keep the family's laws: the hidden seam (a hidden
// latest attempt never surfaces), the plain-404 boundary, and the
// plain occurrence walk unchanged under the default scope.

import (
	"strings"
	"testing"
	"time"
)

// runsStateOf reads one runs-scope row's matchState.
func runsStateOf(t *testing.T, row map[string]any) string {
	t.Helper()
	return mstr(t, row, "matchState")
}

// runsRowByRun picks the (single-case) row of one run out of a page.
func runsRowByRun(t *testing.T, body map[string]any, runID string) map[string]any {
	t.Helper()
	for _, r := range body["data"].([]any) {
		row := r.(map[string]any)
		if mstr(t, row, "testrunId") == runID {
			return row
		}
	}
	t.Fatalf("no runs row for run %s: %v", runID, body["data"])
	return nil
}

// skippedResult is a finished, skipped attempt of a case: neither a
// pass nor a failure. The runs scope must classify it neutral
// ('skipped'), never 'ran' (the review's should 3: the timeline dot's
// ranNoMatch counts failed/broken only, and the tab must agree).
func skippedResult(uuid, historyID, fullName string) map[string]any {
	return map[string]any{
		"uuid": uuid, "historyId": historyID, "name": fullName, "fullName": fullName,
		"status": "skipped", "stage": "finished",
		"start": time.Now().UnixMilli() - 500, "stop": time.Now().UnixMilli(),
	}
}

func TestDefectRunsScope(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// Run 1: the seed failure (matched). The defect's case universe is
	// this one case (affected via the occurrence).
	defectID, _ := e.s0SeedDefect(t, "71000000-0000-0000-0000-000000000001", "hist-runs",
		"RunsTests.checkout card", msgDeclined, traceDeclined(31), nil)
	e.s0WaitOcc(t, defectID, 1)
	// Run 2: the same case fails with a DIFFERENT shape (ran, no match).
	if code, ub := e.upload(t, s0Result("71000000-0000-0000-0000-000000000002", "hist-runs",
		"RunsTests.checkout card", msgTimeout, "Traceback (most recent call last):\n  somewhere else", nil)); code != 200 {
		t.Fatalf("upload run 2: %d %v", code, ub)
	}
	// Run 3: the same case passes.
	_, up3 := e.upload(t, passedResult("71000000-0000-0000-0000-000000000003", "hist-runs",
		"RunsTests.checkout card"))
	if mstr(t, up3, "testrunId") == "" {
		t.Fatalf("upload run 3: %v", up3)
	}
	run3 := mstr(t, up3, "testrunId")
	// Run 4: the same case is SKIPPED (no failure, no pass): the honest
	// neutral row, never 'ran' (the review's should 3).
	if code, ub := e.upload(t, skippedResult("71000000-0000-0000-0000-000000000004", "hist-runs",
		"RunsTests.checkout card")); code != 200 {
		t.Fatalf("upload run 4: %d %v", code, ub)
	}

	// The runs scope: four pairs, one per run, with the honest states.
	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?scope=runs", nil)
	if code != 200 {
		t.Fatalf("runs scope: %d %v", code, body)
	}
	rows := body["data"].([]any)
	if len(rows) != 4 {
		t.Fatalf("want 4 rows (one per case x run), got %v", rows)
	}
	if int64(mnum(t, body["page"].(map[string]any), "total")) != 4 {
		t.Fatalf("total: %v", body["page"])
	}
	byRun := map[string]map[string]any{}
	for _, r := range rows {
		row := r.(map[string]any)
		byRun[mstr(t, row, "testrunId")] = row
	}
	// The owner's item 2: the full names ride every row.
	for _, row := range byRun {
		if mstr(t, row, "caseFullName") != "RunsTests.checkout card" {
			t.Fatalf("caseFullName: %v", row)
		}
		if mstr(t, row, "resultFullName") != "RunsTests.checkout card" {
			t.Fatalf("resultFullName: %v", row)
		}
	}
	var matched, ran, passed, skipped int
	for _, row := range byRun {
		switch runsStateOf(t, row) {
		case "matched":
			matched++
			if mstr(t, row, "status") != "failed" {
				t.Fatalf("matched row status: %v", row)
			}
			if row["bodyDiffers"] != false {
				t.Fatalf("same-shape match must not differ: %v", row)
			}
		case "ran":
			ran++
			if mstr(t, row, "status") != "failed" {
				t.Fatalf("ran row status: %v", row)
			}
		case "passed":
			passed++
			if mstr(t, row, "testrunId") != run3 || mstr(t, row, "status") != "passed" {
				t.Fatalf("passed row: %v", row)
			}
		case "skipped":
			skipped++
			if mstr(t, row, "status") != "skipped" {
				t.Fatalf("skipped row status: %v", row)
			}
		default:
			t.Fatalf("unknown matchState: %v", row)
		}
	}
	if matched != 1 || ran != 1 || passed != 1 || skipped != 1 {
		t.Fatalf("states matched=%d ran=%d passed=%d skipped=%d", matched, ran, passed, skipped)
	}

	// The default scope is unchanged: the occurrence walk, one row.
	code, occBody := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences", nil)
	if code != 200 || len(occBody["data"].([]any)) != 1 {
		t.Fatalf("default scope changed: %d %v", code, occBody)
	}
	if runsStateOf(t, occBody["data"].([]any)[0].(map[string]any)) != "matched" {
		t.Fatalf("plain rows are always matched: %v", occBody["data"])
	}

	// Paging: the keyset walk pages by (run, case); the next link keeps
	// the scope (a cursor from the other walk must be refused).
	code, p1 := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?scope=runs&limit=2", nil)
	if code != 200 || len(p1["data"].([]any)) != 2 {
		t.Fatalf("page 1: %d %v", code, p1)
	}
	next := mstr(t, p1["links"].(map[string]any), "next")
	if next == "" || !strings.Contains(next, "scope=runs") || !strings.Contains(next, "cursor=") {
		t.Fatalf("next link: %q", next)
	}
	code, p2 := e.get(t, next, nil)
	if code != 200 || len(p2["data"].([]any)) != 2 {
		t.Fatalf("page 2: %d %v", code, p2)
	}
	if mstr(t, p2["links"].(map[string]any), "next") != "" {
		t.Fatalf("final page must not advertise a next: %v", p2["links"])
	}

	// Validation and boundary keep the family's laws.
	if code, vb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?scope=sideways", nil); code != 400 {
		t.Fatalf("bad scope: %d %v", code, vb)
	}
	if fSt, _ := e.get(t, "/api/v1/projects/otherproj/defects/"+defectID+"/occurrences?scope=runs", nil); fSt != 404 {
		t.Fatalf("foreign project runs scope: %d", fSt)
	}
}

// s0RunProps stamps one run property row (the s0Branch pattern,
// generalized) — the runs scope's runProperties fold reads the same
// table with the same last-source-wins law.
func (e *triageEnv) s0RunProp(t *testing.T, runID, key, value, source string) {
	t.Helper()
	var orgID string
	if err := e.dbh.Read.QueryRow(`SELECT org_id FROM testruns WHERE id = ?`, runID).Scan(&orgID); err != nil {
		t.Fatalf("org of run %s: %v", runID, err)
	}
	if _, err := e.dbh.Write.Exec(e.dbh.Rebind(
		`INSERT INTO testrun_properties (org_id, testrun_id, key, value, source) VALUES (?, ?, ?, ?, ?)`),
		orgID, runID, key, value, source); err != nil {
		t.Fatalf("prop stamp %s=%s: %v", key, value, err)
	}
}

// TestDefectRunsScopeRunProperties pins owner round 3 item 8's wire:
// every runs-scope row carries its run's PUBLIC properties, folded
// with the run detail's own law (last source wins per key, _-prefixed
// internal keys stripped) — the run group header's props line +
// popover source. The plain occurrence scope carries nothing.
func TestDefectRunsScopeRunProperties(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	// Run 1: the seed failure (matched; no properties stamped).
	defectID, _ := e.s0SeedDefect(t, "74000000-0000-0000-0000-000000000001", "hist-props",
		"PropsTests.login", msgDeclined, traceDeclined(21), nil)
	e.s0WaitOcc(t, defectID, 1)
	var run1 string
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT testrun_id FROM defect_occurrences WHERE defect_id = ? LIMIT 1`), defectID).Scan(&run1); err != nil {
		t.Fatalf("run 1 id: %v", err)
	}
	// Run 2: the case passes (the linked universe gains the run).
	_, up2 := e.upload(t, passedResult("74000000-0000-0000-0000-000000000002", "hist-props",
		"PropsTests.login"))
	run2 := mstr(t, up2, "testrunId")
	if run2 == "" || run2 == run1 {
		t.Fatalf("run 2 id: %q (run1 %q)", run2, run1)
	}

	// Run 2's properties: two sources fight over env.stage (the file
	// source wins — the fold walks sources ascending, last write wins,
	// the run detail's own law), an internal key never leaves the
	// server, branch and build.order ride like any public property.
	e.s0RunProp(t, run2, "env.stage", "staging", "executor")
	e.s0RunProp(t, run2, "env.stage", "production", "file")
	e.s0RunProp(t, run2, "_internal", "never-on-the-wire", "file")
	e.s0RunProp(t, run2, "build.order", "31", "executor")
	e.s0RunProp(t, run2, "branch", "feature-x", "file")

	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?scope=runs", nil)
	if code != 200 {
		t.Fatalf("runs scope: %d %v", code, body)
	}
	for _, r := range body["data"].([]any) {
		row := r.(map[string]any)
		runID := mstr(t, row, "testrunId")
		props, _ := row["runProperties"].(map[string]any)
		switch runID {
		case run2:
			if len(props) != 3 {
				t.Fatalf("run 2 runProperties: %v", props)
			}
			if props["env.stage"] != "production" || props["build.order"] != "31" || props["branch"] != "feature-x" {
				t.Fatalf("run 2 runProperties fold: %v", props)
			}
			if _, ok := props["_internal"]; ok {
				t.Fatalf("internal key leaked: %v", props)
			}
		case run1:
			// a property-less run carries NO map (omitempty), never {}
			if props != nil {
				t.Fatalf("run 1 must carry no runProperties: %v", props)
			}
		default:
			t.Fatalf("unexpected run %s in the universe: %v", runID, row)
		}
	}

	// The default scope is unchanged: the occurrence walk carries no
	// runProperties (the field is the runs scope's).
	code, occBody := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences", nil)
	if code != 200 || len(occBody["data"].([]any)) != 1 {
		t.Fatalf("default scope: %d %v", code, occBody)
	}
	if _, ok := occBody["data"].([]any)[0].(map[string]any)["runProperties"]; ok {
		t.Fatalf("plain occurrence rows carry no runProperties: %v", occBody["data"])
	}
}

func TestDefectRunsScopeRetries(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)
	ref := "72000000-0000-0000-0000-00000000000a"

	// Attempt 1 (the seed): failed, matching — the defect + occurrence.
	defectID, ridAtt1 := e.s0SeedDefect(t, ref, "hist-retry", "RetryTests.flaky login",
		msgDeclined, traceDeclined(8), nil)
	e.s0WaitOcc(t, defectID, 1)

	// Attempt 2: a DIFFERENT result uuid under the SAME X-Testrun-Ref —
	// the same testrun, the ingest retry chain (is_latest flips).
	att2 := passedResult("72000000-0000-0000-0000-00000000000b", "hist-retry", "RetryTests.flaky login")
	if code, ub := e.uploadResult(t, att2, map[string]string{"X-Testrun-Ref": ref}); code != 200 {
		t.Fatalf("upload attempt 2: %d %v", code, ub)
	}

	code, body := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?scope=runs", nil)
	if code != 200 {
		t.Fatalf("runs scope: %d %v", code, body)
	}
	rows := body["data"].([]any)
	if len(rows) != 1 {
		t.Fatalf("retries never render as peer rows: want 1 pair, got %v", rows)
	}
	row := rows[0].(map[string]any)
	// The LAST attempt is the row's state: it passed, and it carries no
	// occurrence of its own (attempt 1's occurrence stays in history).
	if runsStateOf(t, row) != "passed" || mstr(t, row, "status") != "passed" {
		t.Fatalf("row state: %v", row)
	}
	if mstr(t, row, "resultId") == ridAtt1 {
		t.Fatalf("the row must be the LATEST attempt: %v", row)
	}
	if int64(mnum(t, row, "retries")) != 1 {
		t.Fatalf("retries: %v", row)
	}
	atts, ok := row["attempts"].([]any)
	if !ok || len(atts) != 2 {
		t.Fatalf("attempts: %v", row["attempts"])
	}
	a1 := atts[0].(map[string]any)
	a2 := atts[1].(map[string]any)
	if int64(mnum(t, a1, "attemptNo")) != 1 || int64(mnum(t, a2, "attemptNo")) != 2 {
		t.Fatalf("attempt numbers: %v %v", a1, a2)
	}
	if a1["matched"] != true || mstr(t, a1, "status") != "failed" || mstr(t, a1, "resultId") != ridAtt1 {
		t.Fatalf("attempt 1 (the match, kept in the collapsible): %v", a1)
	}
	if a2["matched"] != false || mstr(t, a2, "status") != "passed" {
		t.Fatalf("attempt 2: %v", a2)
	}

	// The occurrence count on the defect is unchanged (the match rode
	// attempt 1; nothing detached, nothing double-counted).
	if n := e.s0OccCount(t, defectID); n != 1 {
		t.Fatalf("occurrence count after retry: %d", n)
	}

	// The timeline's retry-law fields: the tick reads the newest
	// attempt's outcome (latestOccurrences 0, retries 1).
	code, tb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/timeline", nil)
	if code != 200 {
		t.Fatalf("timeline: %d %v", code, tb)
	}
	ticks := tb["data"].([]any)
	if len(ticks) != 1 {
		t.Fatalf("ticks: %v", ticks)
	}
	tick := ticks[0].(map[string]any)
	if int64(mnum(t, tick, "occurrences")) != 1 || int64(mnum(t, tick, "latestOccurrences")) != 0 ||
		int64(mnum(t, tick, "retries")) != 1 {
		t.Fatalf("tick fields: %v", tick)
	}
}

func TestDefectRunsTimelineRanNoMatch(t *testing.T) {
	t.Parallel()
	e := newTriageEnv(t, nil, nil)

	defectID, _ := e.s0SeedDefect(t, "73000000-0000-0000-0000-000000000001", "hist-ran",
		"RanTests.login", msgDeclined, traceDeclined(11), nil)
	e.s0WaitOcc(t, defectID, 1)
	// The case fails differently (no match)...
	if code, ub := e.upload(t, s0Result("73000000-0000-0000-0000-000000000002", "hist-ran",
		"RanTests.login", msgTimeout, "a wholly different trace", nil)); code != 200 {
		t.Fatalf("upload ran run: %d %v", code, ub)
	}
	// ...and passes in a third run.
	if code, ub := e.upload(t, passedResult("73000000-0000-0000-0000-000000000003", "hist-ran", "RanTests.login")); code != 200 {
		t.Fatalf("upload passed run: %d %v", code, ub)
	}
	// ...and is SKIPPED in a fourth run: neutral everywhere (the review's
	// should 3). The pin below holds BOTH surfaces to the same answer:
	// the dot's ranNoMatch must not count it AND the tab's matchState
	// must not call it ran (the two used to disagree).
	var run4 string
	if code, ub := e.upload(t, skippedResult("73000000-0000-0000-0000-000000000004", "hist-ran", "RanTests.login")); code != 200 {
		t.Fatalf("upload skipped run: %d %v", code, ub)
	} else {
		run4 = mstr(t, ub, "testrunId")
	}
	if run4 == "" {
		t.Fatalf("upload skipped run: no testrunId")
	}

	// LINK the case: the ran/passed runs enter the timeline (a linked
	// case exercised them), which is what the header dots read.
	var caseID string
	if err := e.dbh.Read.QueryRow(e.dbh.Rebind(
		`SELECT c.id FROM test_cases c WHERE c.full_name = ? AND c.project_id = 'proj'`),
		"RanTests.login").Scan(&caseID); err != nil {
		t.Fatalf("case id: %v", err)
	}
	if code, lb := e.post(t, "/api/v1/projects/proj/defects/"+defectID+"/links",
		map[string]any{"caseId": caseID}, nil); code != 200 {
		t.Fatalf("link: %d %v", code, lb)
	}

	code, tb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/timeline", nil)
	if code != 200 {
		t.Fatalf("timeline: %d %v", code, tb)
	}
	byRun := map[string]map[string]any{}
	for _, tk := range tb["data"].([]any) {
		tick := tk.(map[string]any)
		byRun[mstr(t, tick, "testrunId")] = tick
	}
	if len(byRun) != 4 {
		t.Fatalf("want 4 ticks after the link, got %v", byRun)
	}
	for runID, tick := range byRun {
		occ := int64(mnum(t, tick, "occurrences"))
		latest := int64(mnum(t, tick, "latestOccurrences"))
		ran := int64(mnum(t, tick, "ranNoMatch"))
		ev := tick["evidence"] == true
		switch {
		case runID == run4:
			// the DOT side: a skipped attempt is never ranNoMatch
			if occ != 0 || latest != 0 || ran != 0 || ev {
				t.Fatalf("skipped tick %s must be neutral: %v", runID, tick)
			}
		case occ == 1:
			if latest != 1 || ran != 0 || ev {
				t.Fatalf("hit tick %s: %v", runID, tick)
			}
		case ev:
			if ran != 0 {
				t.Fatalf("passed tick %s: %v", runID, tick)
			}
		default:
			if ran != 1 || latest != 0 {
				t.Fatalf("ran tick %s: %v", runID, tick)
			}
		}
	}

	// The TAB side of the agreement: the same skipped pair's row reads
	// matchState 'skipped' (never 'ran'), and the run's other rows keep
	// their own honest states.
	code, rb := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?scope=runs", nil)
	if code != 200 {
		t.Fatalf("runs scope: %d %v", code, rb)
	}
	skippedRow := runsRowByRun(t, rb, run4)
	if runsStateOf(t, skippedRow) != "skipped" || mstr(t, skippedRow, "status") != "skipped" {
		t.Fatalf("skipped pair on the tab (must agree with the dot): %v", skippedRow)
	}

	// The hidden seam: hiding the passed run's result drops its runs
	// row AND its tick (a hidden latest attempt never surfaces).
	if _, err := e.dbh.Write.Exec(e.dbh.Rebind(
		`UPDATE test_results SET hidden = 1 WHERE case_id = ? AND status = 'passed'`), caseID); err != nil {
		t.Fatalf("hide passed: %v", err)
	}
	code, rb2 := e.get(t, "/api/v1/projects/proj/defects/"+defectID+"/occurrences?scope=runs", nil)
	if code != 200 {
		t.Fatalf("runs scope after hide: %d %v", code, rb2)
	}
	for _, r := range rb2["data"].([]any) {
		if mstr(t, r.(map[string]any), "status") == "passed" {
			t.Fatalf("hidden passed row surfaced: %v", r)
		}
	}
}
