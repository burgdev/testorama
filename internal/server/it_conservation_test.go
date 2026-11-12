// it_conservation_test.go — conservation invariants at the ingest→
// synthesis seam (add-integration-hardening Tier 1.4): after EVERY
// mutation path, the stored run counters must equal an independent
// recomputation from the raw result rows (per-case latest attempt wins,
// hidden attempts never happened), and the API must serve exactly the
// stored numbers. The invariant is asserted at the seam — DB rows and
// the GET response — not per-handler, so any mutation path that forgets
// to re-derive (the class that produced the KPI/hidden-counter bugs)
// reds here regardless of which handler wrote the rows.
//
// Mutation paths walked: batch upload (implicit finish), changed-content
// re-upload (retry flip), explicit create+post+finish, result hide →
// unhide, result delete, run hide → unhide, run delete (purge marker),
// and the deterministic rebuild replay (snapshot export → corrupted
// counters → snapshot import must re-derive them).
package server_test

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
)

// conservedCounters recomputes the de-duplicated counters from raw rows,
// mirroring the derivation contract (recountTx): ORDER BY seq per case,
// last visible attempt wins, flaky when a case's attempts disagreed (or
// a flaky hint on the latest), hidden attempts excluded entirely.
func conservedCounters(t *testing.T, e *authEnv, runID string) (counts map[string]int64, byCase map[string]string) {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(t.Context(), e.dbh.Rebind(
		`SELECT case_id, status, flaky_hint FROM test_results
		 WHERE testrun_id = ? AND hidden = 0 ORDER BY seq`), runID)
	if err != nil {
		t.Fatalf("conservation query: %v", err)
	}
	defer func() { _ = rows.Close() }()
	type attempt struct {
		status string
		flaky  bool
	}
	order := []string{}
	byCase = map[string]string{}
	statuses := map[string][]string{}
	flakyHint := map[string]bool{}
	for rows.Next() {
		var caseID, status string
		var fh int
		if err := rows.Scan(&caseID, &status, &fh); err != nil {
			t.Fatalf("conservation scan: %v", err)
		}
		if _, seen := byCase[caseID]; !seen {
			order = append(order, caseID)
		}
		byCase[caseID] = status // last by seq wins
		statuses[caseID] = append(statuses[caseID], status)
		if fh != 0 {
			flakyHint[caseID] = true
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("conservation rows: %v", err)
	}
	counts = map[string]int64{"passed": 0, "failed": 0, "broken": 0, "skipped": 0, "unknown": 0, "total": 0, "flaky": 0}
	for _, caseID := range order {
		counts[byCase[caseID]]++
		counts["total"]++
		distinct := map[string]bool{}
		for _, s := range statuses[caseID] {
			distinct[s] = true
		}
		if len(distinct) > 1 || flakyHint[caseID] {
			counts["flaky"]++
		}
	}
	return counts, byCase
}

// assertConserved is THE seam assertion: stored cnt_* == recomputed ==
// API-served counters.
func assertConserved(t *testing.T, e *authEnv, project, runID string) {
	t.Helper()
	want, _ := conservedCounters(t, e, runID)
	var got struct {
		Passed, Failed, Broken, Skipped, Unknown, Total, Flaky int64
	}
	err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky
		 FROM testruns WHERE id = ?`), runID).
		Scan(&got.Passed, &got.Failed, &got.Broken, &got.Skipped, &got.Unknown, &got.Total, &got.Flaky)
	if err != nil {
		t.Fatalf("stored counters read: %v", err)
	}
	if got.Passed != want["passed"] || got.Failed != want["failed"] || got.Broken != want["broken"] ||
		got.Skipped != want["skipped"] || got.Unknown != want["unknown"] ||
		got.Total != want["total"] || got.Flaky != want["flaky"] {
		t.Fatalf("conservation broken in DB for run %s: stored %+v, recomputed %v", runID, got, want)
	}
	// The API serves exactly the stored numbers (unless the run is
	// hidden, which removes it from the read plane — the sweep tests
	// own that).
	status, _, body := e.call("GET", "/api/v1/projects/"+project+"/testruns/"+runID, adminToken, nil, nil)
	if status == 200 {
		data, _ := body["data"].(map[string]any)
		served, _ := data["counters"].(map[string]any)
		f := func(k string) float64 { v, _ := served[k].(float64); return v }
		if served == nil ||
			int64(f("passed")) != want["passed"] || int64(f("failed")) != want["failed"] ||
			int64(f("total")) != want["total"] || int64(f("flaky")) != want["flaky"] {
			t.Fatalf("API counters drift for run %s: served %v, recomputed %v", runID, served, want)
		}
	}
}

// getRawBody issues an admin GET and returns the raw response bytes
// (e.call parses JSON and discards the wire form; snapshot round-trips
// need the exact bytes).
func getRawBody(t *testing.T, e *authEnv, path string) []byte {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != 200 {
		t.Fatalf("GET %s = %d", path, resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestConservationAcrossMutationPaths walks every mutation path and
// asserts the invariant after each step.
func TestConservationAcrossMutationPaths(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	project := "alpha"

	// 1. Batch upload (implicit finish): 2 cases, 1 flaky retry.
	files := allureFixture(t)
	payload, ctype := multipartBody(t, files)
	status, _, body := e.call("POST", "/api/v1/projects/"+project+"/uploads", adminToken,
		bytes.NewReader(payload), map[string]string{"Content-Type": ctype})
	if status != 200 {
		t.Fatalf("upload: %d %v", status, body)
	}
	runID, _ := body["testrunId"].(string)
	if runID == "" {
		t.Fatalf("no testrunId: %v", body)
	}
	assertConserved(t, e, project, runID)
	wantFlaky := int64(1) // the fixture's disagreed retry

	// 2. Changed-content re-upload: the retry flips to failed — counters
	// must move with it (new immutable version, still one latest row).
	changed := make(map[string][]byte, len(files))
	for k, v := range files {
		changed[k] = v
	}
	var flip []byte
	for name, data := range files {
		if strings.Contains(name, "retry") || strings.Contains(strings.ToLower(string(data)), "passed") {
			flip = bytes.Replace(data, []byte(`"passed"`), []byte(`"failed"`), 1)
			if !bytes.Equal(flip, data) {
				changed[name] = flip
				break
			}
		}
	}
	payload2, ctype2 := multipartBody(t, changed)
	if status, _, body = e.call("POST", "/api/v1/projects/"+project+"/uploads", adminToken,
		bytes.NewReader(payload2), map[string]string{"Content-Type": ctype2}); status != 200 {
		t.Fatalf("re-upload: %d %v", status, body)
	}
	assertConserved(t, e, project, runID)

	// 3. Hide one result → its case falls back to the previous attempt
	// (or vanishes); unhide → back.
	var resID, resCase string
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT id, case_id FROM test_results WHERE testrun_id = ? AND hidden = 0 LIMIT 1`),
		runID).Scan(&resID, &resCase); err != nil {
		t.Fatal(err)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/testruns/"+runID+"/results/"+resID+"/hide",
		adminToken, strings.NewReader(`{}`), nil); status != 200 {
		t.Fatalf("hide result: %d", status)
	}
	assertConserved(t, e, project, runID)
	if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/testruns/"+runID+"/results/"+resID+"/unhide",
		adminToken, strings.NewReader(`{}`), nil); status != 200 {
		t.Fatalf("unhide result: %d", status)
	}
	assertConserved(t, e, project, runID)

	// 4. Result delete → same re-derivation shape (never resurrects).
	if status, _, _ = e.call("DELETE", "/api/v1/projects/"+project+"/testruns/"+runID+"/results/"+resID,
		adminToken, nil, nil); status != 200 && status != 204 && status != 202 {
		t.Fatalf("delete result: %d", status)
	}
	assertConserved(t, e, project, runID)

	// 5. Run hide → unhide: counters untouched by visibility (the run
	// leaves surfaces, not the ledger).
	if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/testruns/"+runID+"/hide",
		adminToken, strings.NewReader(`{}`), nil); status != 200 {
		t.Fatalf("hide run: %d", status)
	}
	assertConserved(t, e, project, runID)
	if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/testruns/"+runID+"/unhide",
		adminToken, strings.NewReader(`{}`), nil); status != 200 {
		t.Fatalf("unhide run: %d", status)
	}
	assertConserved(t, e, project, runID)

	// 6. Run delete (purge marker): the row stays through the grace
	// window; counters still conserved while it exists.
	if status, _, _ = e.call("DELETE", "/api/v1/projects/"+project+"/testruns/"+runID,
		adminToken, nil, nil); status != 202 {
		t.Fatalf("delete run: %d", status)
	}
	assertConserved(t, e, project, runID)

	_ = wantFlaky
}

// TestConservationExplicitFinishAndRebuildReplay covers the remaining
// mutation paths: the explicit create→post→finish lane, and the
// deterministic rebuild replay (export → corrupt → import re-derives).
func TestConservationExplicitFinishAndRebuildReplay(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	seedProj(t, e.dbh, "alpha")
	project := "alpha"

	// Explicit lane: create, two results on one case (retry), finish.
	status, _, body := e.call("POST", "/api/v1/projects/"+project+"/testruns", adminToken,
		strings.NewReader(`{"external_ref":"conservation#1","title":"conservation run"}`), nil)
	if status != 201 {
		t.Fatalf("create: %d %v", status, body)
	}
	runID, _ := body["id"].(string)
	for _, res := range []string{
		`{"name":"cons case","status":"passed","start":1,"stop":2}`,
		`{"name":"cons case","status":"failed","start":1,"stop":3}`,
	} {
		if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/testruns/"+runID+"/results",
			adminToken, strings.NewReader(res), nil); status != 201 && status != 200 {
			t.Fatalf("post result %s: %d", res, status)
		}
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/testruns/"+runID+"/finish", adminToken,
		strings.NewReader(`{"finish_reason":"explicit"}`), nil); status != 200 {
		t.Fatalf("finish: %d", status)
	}
	assertConserved(t, e, project, runID)
	want, _ := conservedCounters(t, e, runID)
	if want["total"] != 1 || want["failed"] != 1 || want["flaky"] != 1 {
		t.Fatalf("recomputed counters after retry: %v (want 1 failed flaky case)", want)
	}

	// Rebuild replay (the importer's contract: hidden-flag DECISIONS ride
	// the snapshot; every run HOLDING hidden results re-derives its
	// counters on import — runs without hidden results are recomputed by
	// the re-ingest step of the documented restore path, not here). Hide
	// the failed retry, export, CORRUPT the stored counters, import —
	// the importer must re-derive them to the post-hide truth.
	var hidRes string
	if err := e.dbh.Read.QueryRowContext(t.Context(), e.dbh.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ? AND hidden = 0 AND status = 'failed' LIMIT 1`),
		runID).Scan(&hidRes); err != nil {
		t.Fatalf("failed result for hide: %v", err)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/testruns/"+runID+"/results/"+hidRes+"/hide",
		adminToken, strings.NewReader(`{}`), nil); status != 200 {
		t.Fatalf("hide retry: %d", status)
	}
	assertConserved(t, e, project, runID) // post-hide truth: 1 passed case

	doc := getRawBody(t, e, "/api/v1/projects/"+project+"/snapshot")
	if _, err := e.dbh.Write.ExecContext(t.Context(), e.dbh.Rebind(
		`UPDATE testruns SET cnt_passed = 999, cnt_failed = 999, cnt_total = 999 WHERE id = ?`), runID); err != nil {
		t.Fatal(err)
	}
	if status, _, _ = e.call("POST", "/api/v1/projects/"+project+"/snapshot/import", adminToken,
		bytes.NewReader(doc), nil); status != 200 {
		t.Fatalf("snapshot import: %d", status)
	}
	assertConserved(t, e, project, runID)
}
