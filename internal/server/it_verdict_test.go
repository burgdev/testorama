// Verdict end-to-end IT (openspec add-run-verdict-known-fails, task 1.5):
// the unstable snapshot flows through the real API surface — SSE
// testrun.finished payload, run detail/list RSQL filters, report-status
// JSON — and the snapshot stays immutable when a defect resolves after
// the finish while the live badge counts it.
package server_test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
)

// verdictFiles builds two failing + one passing allure2 results.
func verdictFiles(t *testing.T) map[string][]byte {
	t.Helper()
	mk := func(name, historyID, status string) []byte {
		return []byte(fmt.Sprintf(
			`{"historyId":%q,"name":%q,"fullName":"Suite.%s","status":%q,"start":1000,"stop":1500}`,
			historyID, historyID, historyID, status))
	}
	return map[string][]byte{
		"01-fail-a-result.json": mk("01-fail-a-result.json", "case-a", "failed"),
		"02-fail-b-result.json": mk("02-fail-b-result.json", "case-b", "failed"),
		"03-pass-c-result.json": mk("03-pass-c-result.json", "case-c", "passed"),
	}
}

// seedOpenDefect links a fresh open defect to the run's failing case
// #failIdx (case-level link), returning its id.
func seedOpenDefect(t *testing.T, e *env, project, testRunID string, failIdx int) string {
	t.Helper()
	defectID := fmt.Sprintf("defect-%s-%d", testRunID, failIdx)
	var caseID string
	err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT case_id FROM test_results WHERE testrun_id = ? AND is_latest = 1
		 AND status IN ('failed','broken') ORDER BY seq LIMIT 1 OFFSET ?`),
		testRunID, failIdx).Scan(&caseID)
	if err != nil {
		t.Fatalf("failing case %d: %v", failIdx, err)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO defects (id, project_id, title, state, category, created_by, created_at, updated_at, occurrences)
		 VALUES (?, ?, ?, 'new', 'product', 'it', 1, 1, 0)`), defectID, project, defectID); err != nil {
		t.Fatalf("seed defect: %v", err)
	}
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`INSERT INTO defect_links (defect_id, case_id, created_at) VALUES (?, ?, 1)`), defectID, caseID); err != nil {
		t.Fatalf("seed link: %v", err)
	}
	return defectID
}

func finishViaAPI(t *testing.T, e *env, project, id string) map[string]any {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/testruns/"+id+"/finish", nil)
	resp, body := e.do(t, req)
	if resp.StatusCode != 200 {
		t.Fatalf("finish: %d %v", resp.StatusCode, body)
	}
	return body
}

// TestVerdictUnstableEndToEnd: two fails both linked to open defects +
// one pass → unstable. SSE carries verdict + counters; detail/list/report
// status carry the same fields; resolving a defect after the finish never
// rewrites the snapshot but flips the live badge on.
func TestVerdictUnstableEndToEnd(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		c.SSEPollInterval = 30 * time.Millisecond
		c.HeartbeatTimeout = 10 * time.Second // no race with the finisher
	})
	conn := openSSE(t, e, "", "")
	defer conn.close()

	body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1",
		verdictFiles(t), map[string]string{"X-Testrun-Ref": "verdict-e2e"})
	runID, _ := body["testrunId"].(string)
	if runID == "" {
		t.Fatalf("no testRunId in %v", body)
	}
	// Both fails link to open defects BEFORE the finish: at the snapshot
	// moment the run is all-known.
	seedOpenDefect(t, e, "acme", runID, 0)
	defectB := seedOpenDefect(t, e, "acme", runID, 1)

	finBody := finishViaAPI(t, e, "acme", runID)

	// Finish response view: presented verdict + counters.
	if v, _ := finBody["verdict"].(string); v != "unstable" {
		t.Fatalf("finish response verdict = %q, want unstable", v)
	}
	if counters, _ := finBody["counters"].(map[string]any); counters == nil ||
		int(counters["knownFails"].(float64)) != 2 || int(counters["newFails"].(float64)) != 0 {
		t.Fatalf("finish response counters = %v, want knownFails=2 newFails=0", finBody["counters"])
	}

	// SSE testrun.finished carries verdict + counters (task 1.4).
	fin := conn.wait(t, 5*time.Second, "testrun.finished", runID)
	for _, want := range []string{`"verdict":"unstable"`, `"knownFails":2`, `"newFails":0`, `"reason":"explicit"`} {
		if !strings.Contains(fin.data, want) {
			t.Errorf("testrun.finished payload lacks %s: %s", want, fin.data)
		}
	}

	// Detail row: presented verdict, snapshot counters, no live badge yet.
	status, _, d := getJSON(t, e, "/api/v1/projects/acme/testruns/"+runID)
	if status != 200 {
		t.Fatalf("detail: %d", status)
	}
	data := listData(t, d)
	if data["verdict"] != "unstable" {
		t.Fatalf("detail verdict = %v, want unstable", data["verdict"])
	}
	if _, ok := data["knownFailsResolvedSince"]; ok {
		t.Fatalf("detail must omit knownFailsResolvedSince while nothing resolved: %v", data)
	}

	// RSQL: verdict==unstable matches; new_fails>0 and verdict==failed do not.
	filtered := func(filter string) int {
		st, _, b := getJSON(t, e, "/api/v1/projects/acme/testruns?filter="+filter)
		if st != 200 {
			t.Fatalf("list %q: %d %v", filter, st, b)
		}
		items, _ := b["data"].([]any)
		return len(items)
	}
	if n := filtered("verdict==unstable"); n != 1 {
		t.Errorf("verdict==unstable matched %d runs, want 1", n)
	}
	if n := filtered("verdict==failed"); n != 0 {
		t.Errorf("verdict==failed matched %d runs, want 0 (all fails known)", n)
	}
	if n := filtered("new_fails=gt=0"); n != 0 {
		t.Errorf("new_fails>0 matched %d runs, want 0", n)
	}
	if n := filtered("known_fails=ge=2"); n != 1 {
		t.Errorf("known_fails>=2 matched %d runs, want 1", n)
	}

	// Report status JSON: same fields.
	st, _, rb := getJSON(t, e, "/api/v1/projects/acme/testruns/"+runID+"/report")
	if st != 200 {
		t.Fatalf("report status: %d", st)
	}
	rdata := listData(t, rb)
	if rdata["verdict"] != "unstable" {
		t.Errorf("report status verdict = %v, want unstable", rdata["verdict"])
	}
	if int(rdata["knownFails"].(float64)) != 2 || int(rdata["newFails"].(float64)) != 0 {
		t.Errorf("report status counters = %v, want 2/0", rdata)
	}

	// Defect B resolves AFTER the snapshot: stored verdict/counters frozen,
	// live badge counts it (one fail now unknown, one still known).
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(
		`UPDATE defects SET state='fixed',
		 fixed_at = (SELECT finished_at FROM testruns WHERE id = ?) + 60000,
		 updated_at = (SELECT finished_at FROM testruns WHERE id = ?) + 60000
		 WHERE id = ?`), runID, runID, defectB); err != nil {
		t.Fatalf("resolve defect: %v", err)
	}
	_, _, d2 := getJSON(t, e, "/api/v1/projects/acme/testruns/"+runID)
	data2 := listData(t, d2)
	if data2["verdict"] != "unstable" {
		t.Errorf("stored verdict rewrote after resolution: %v", data2["verdict"])
	}
	counters2, _ := data2["counters"].(map[string]any)
	if int(counters2["knownFails"].(float64)) != 2 || int(counters2["newFails"].(float64)) != 0 {
		t.Errorf("stored counters rewrote after resolution: %v", counters2)
	}
	if int(data2["knownFailsResolvedSince"].(float64)) != 1 {
		t.Errorf("knownFailsResolvedSince = %v, want 1", data2["knownFailsResolvedSince"])
	}
	// Report status carries the badge too.
	_, _, rb2 := getJSON(t, e, "/api/v1/projects/acme/testruns/"+runID+"/report")
	if rs := int(listData(t, rb2)["knownFailsResolvedSince"].(float64)); rs != 1 {
		t.Errorf("report status knownFailsResolvedSince = %d, want 1", rs)
	}
	// RSQL still matches unstable on the FROZEN snapshot values.
	if n := filtered("verdict==unstable"); n != 1 {
		t.Errorf("verdict==unstable after resolution matched %d, want 1 (snapshot frozen)", n)
	}
}

// TestVerdictOrderSeverity IT-pins order=verdict semantics: rows sort
// by SEVERITY (passed < unstable < failed), not the presented string —
// alphabetical (failed < passed < unstable) was the accidental behavior
// the review flagged; severity was picked and is pinned over the API.
func TestVerdictOrderSeverity(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(c *config.Config, o *ingest.Options) {
		c.HeartbeatTimeout = 10 * time.Second // no race with the finisher
	})
	mk := func(name, historyID, status string) map[string][]byte {
		return map[string][]byte{name + "-result.json": []byte(fmt.Sprintf(
			`{"historyId":%q,"name":%q,"fullName":"Suite.%s","status":%q,"start":1000,"stop":1500}`,
			historyID, historyID, historyID, status))}
	}
	// One finished run per verdict: passed; unstable (fail + open defect
	// linked BEFORE the finish so the snapshot is all-known); failed.
	up := func(ref string, files map[string][]byte, seedBeforeFinish bool) string {
		body := uploadFiles(t, e, "/api/v1/projects/acme/uploads?live=1", files,
			map[string]string{"X-Testrun-Ref": ref})
		id, _ := body["testrunId"].(string)
		if id == "" {
			t.Fatalf("upload %s: no testrunId in %v", ref, body)
		}
		if seedBeforeFinish {
			seedOpenDefect(t, e, "acme", id, 0)
		}
		finishViaAPI(t, e, "acme", id)
		return id
	}
	up("order#passed", mk("p", "case-p", "passed"), false)
	up("order#unstable", mk("u", "case-u", "failed"), true)
	up("order#failed", mk("f", "case-f", "failed"), false)

	order := func(dir string) []string {
		st, _, b := getJSON(t, e, "/api/v1/projects/acme/testruns?filter=lifecycle==finished&order=verdict:"+dir+"&limit=10")
		if st != 200 {
			t.Fatalf("list order=verdict:%s: %d %v", dir, st, b)
		}
		var refs []string
		for _, it := range b["data"].([]any) {
			m, _ := it.(map[string]any)
			refs = append(refs, m["externalRef"].(string))
		}
		return refs
	}
	if got := order("asc"); len(got) >= 3 && (got[0] != "order#passed" || got[1] != "order#unstable" || got[2] != "order#failed") {
		t.Errorf("order=verdict:asc = %v, want [order#passed order#unstable order#failed] (severity, healthiest first)", got)
	}
	if got := order("desc"); len(got) >= 3 && (got[0] != "order#failed" || got[1] != "order#unstable" || got[2] != "order#passed") {
		t.Errorf("order=verdict:desc = %v, want [order#failed order#unstable order#passed] (worst first)", got)
	}
}
