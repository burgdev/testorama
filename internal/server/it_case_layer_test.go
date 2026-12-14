// Integration tests for the case layer (openspec add-case-layer): aggregate
// maintenance on scripted testRun scenarios (retries, late results,
// replacements, multiple testRuns), spec-01 flaky-rollup exactness,
// regression/recovered/new_failure/flaky events end-to-end (outbox rows +
// the SSE stream), per-project window config, maintenance idempotency, and
// the report-only reconcile drift guard.
package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	testcase "github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/events"
)

// resultJSON builds a minimal allure2 result for one case occurrence.
// Stable key = historyId ("hist-<name>"), the chain's 2nd link.
func resultJSON(name, status string, start, dur int64) []byte {
	b, _ := json.Marshal(map[string]any{
		"historyId":     "hist-" + name,
		"name":          name,
		"fullName":      "CaseLayer." + name,
		"status":        status,
		"stage":         "finished",
		"statusDetails": map[string]any{},
		"start":         start,
		"stop":          start + dur,
	})
	return b
}

// uploadCase pushes result files as one batch into a testRun (by external
// ref); file names force retry order within the batch (lower name = lower
// seq = earlier attempt). Returns the upload response (testRunId).
func uploadCase(t *testing.T, e *env, project, ref string, live bool, files map[string][]byte) map[string]any {
	t.Helper()
	u := "/api/v1/projects/" + project + "/uploads"
	if live {
		u += "?live=1"
	}
	return uploadFiles(t, e, u, files, map[string]string{"X-Testrun-Ref": ref})
}

// aggRow reads one case's maintained aggregate row.
type aggRow struct {
	currentStatus      string
	runs               int64
	flakyEver          int64
	windowTestRuns     int64
	windowFlakyTestRun int64
	flakyPct           float64
	p50, p95           int64
}

func readAgg(t *testing.T, e *env, project, stableKey string) aggRow {
	t.Helper()
	var a aggRow
	err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT a.current_status, a.runs, a.flaky_ever, a.window_testruns,
		        a.window_flaky_testruns, a.flaky_pct, a.duration_p50, a.duration_p95
		 FROM case_aggregates a JOIN test_cases c ON c.id = a.case_id
		 WHERE c.project_id = ? AND c.stable_key = ?`, project, stableKey).
		Scan(&a.currentStatus, &a.runs, &a.flakyEver, &a.windowTestRuns,
			&a.windowFlakyTestRun, &a.flakyPct, &a.p50, &a.p95)
	if err != nil {
		t.Fatalf("read aggregate for %s: %v", stableKey, err)
	}
	return a
}

// refPercentile mirrors the pre-aggregate Go-side nearest-rank used by the
// reference checks (it_query_test.go): equivalence, not coincidence.
func refPercentile(sorted []int64, p int) int64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := (p*len(sorted) + 99) / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

// latestDurations loads a case's per-testRun latest durations straight from
// test_results (what the aggregate must reproduce).
func latestDurations(t *testing.T, e *env, project, stableKey string) []int64 {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT r.duration_ms FROM test_results r
		 JOIN test_cases c ON c.id = r.case_id
		 WHERE c.project_id = ? AND c.stable_key = ? AND r.is_latest = 1`,
		project, stableKey)
	if err != nil {
		t.Fatalf("load durations: %v", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var d int64
		if err := rows.Scan(&d); err != nil {
			t.Fatalf("scan duration: %v", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("durations: %v", err)
	}
	return out
}

// maintainDirect re-runs maintenance in its own transaction with a stubbed
// emit — the sanctioned repair path for reconcile findings, and the
// idempotency probe (no events may fire on unchanged inputs).
func maintainDirect(t *testing.T, e *env, project, testRunID string, caseIDs []string, fired *int) {
	t.Helper()
	m := testcase.NewMaintainer(e.dbh, nil)
	tx, err := e.dbh.Write.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	emit := func(events.Event) error {
		if fired != nil {
			*fired++
		}
		return nil
	}
	if err := m.Maintain(context.Background(), tx, project, testRunID, caseIDs,
		time.Now().UnixMilli(), testcase.ReasonIngest, emit); err != nil {
		t.Fatalf("maintain: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
}

// TestCaseLayerFlakyWindowAndAggregates scripts 30 testRuns (the spec-01
// scenario shape: differing retries in 3 of the last 30 testRuns → 10%),
// then late results, a file replacement, and a per-project window override.
func TestCaseLayerFlakyWindowAndAggregates(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	const proj = "acme"
	const flakyCase, stableCase = "flaky win", "stable win"
	const flakyKey, stableKey = "hi:hist-flaky win", "hi:hist-stable win"

	// 30 testRuns; flaky-win disagrees in testRuns 3, 11, 27 (failed attempt
	// then passed retry in one batch); stable-win passes everywhere.
	// Distinct durations per testRun exercise the RLE percentile inputs.
	refs := make([]string, 30)
	for i := range refs {
		refs[i] = fmt.Sprintf("win-%02d", i)
		files := map[string][]byte{}
		start := int64(1760000000000 + i*1000)
		if i == 3 || i == 11 || i == 27 {
			files["00-attempt-result.json"] = resultJSON(flakyCase, "failed", start, int64(1000+i*7))
			files["01-retry-result.json"] = resultJSON(flakyCase, "passed", start+10, int64(1000+i*7))
		} else {
			files["00-attempt-result.json"] = resultJSON(flakyCase, "passed", start, int64(1000+i*7))
		}
		files["10-stable-result.json"] = resultJSON(stableCase, "passed", start, 500)
		uploadCase(t, e, proj, refs[i], false, files)
	}

	// Deterministic testRun ordering for the rank window: space created_at
	// hourly (uploads land within the same millisecond otherwise).
	base := time.Now().UnixMilli() - int64(31*60*60*1000)
	for i, ref := range refs {
		if _, err := e.dbh.Write.ExecContext(context.Background(),
			`UPDATE testruns SET created_at = ? WHERE project_id = ? AND external_ref = ?`,
			base+int64(i)*3600000, proj, ref); err != nil {
			t.Fatalf("space testRun: %v", err)
		}
	}

	// Spec-01 exactness: 3 flaky of 30 testRuns → flaky% = 0.1.
	a := readAgg(t, e, proj, flakyKey)
	if a.windowTestRuns != 30 || a.windowFlakyTestRun != 3 {
		t.Fatalf("flaky window = %d/%d, want 3/30", a.windowFlakyTestRun, a.windowTestRuns)
	}
	if d := a.flakyPct - 0.1; d > 1e-9 || d < -1e-9 {
		t.Fatalf("flaky_pct = %g, want 0.1", a.flakyPct)
	}
	if a.flakyEver != 3 || a.runs != 30 || a.currentStatus != "passed" {
		t.Fatalf("flaky case agg = %+v", a)
	}
	s := readAgg(t, e, proj, stableKey)
	if s.windowTestRuns != 30 || s.windowFlakyTestRun != 0 || s.flakyPct != 0 ||
		s.flakyEver != 0 || s.runs != 30 || s.currentStatus != "passed" {
		t.Fatalf("stable case agg = %+v", s)
	}

	// Percentile equivalence with the previous Go-side computation.
	for _, name := range []string{flakyCase, stableCase} {
		durs := latestDurations(t, e, proj, "hi:hist-"+name)
		sort.Slice(durs, func(i, j int) bool { return durs[i] < durs[j] })
		got := readAgg(t, e, proj, "hi:hist-"+name)
		if want := refPercentile(durs, 50); got.p50 != want {
			t.Errorf("%s p50 = %d, want %d (durations %v)", name, got.p50, want, durs)
		}
		if want := refPercentile(durs, 95); got.p95 != want {
			t.Errorf("%s p95 = %d, want %d (durations %v)", name, got.p95, want, durs)
		}
	}

	// Cases endpoint consumes the aggregate columns (shape and values).
	status, _, body := getJSON(t, e, "/api/v1/projects/"+proj+"/testcases?filter="+
		url.QueryEscape("name=='"+flakyCase+"'"))
	if status != http.StatusOK {
		t.Fatalf("cases: %d", status)
	}
	items := listItems(t, body)
	if len(items) != 1 {
		t.Fatalf("want 1 case, got %v", items)
	}
	it := items[0]
	if it["currentStatus"] != "passed" || it["runs"].(float64) != 30 || it["flaky"] != true {
		t.Fatalf("cases endpoint item: %v", it)
	}
	if it["durationP50"].(float64) != float64(a.p50) || it["durationP95"].(float64) != float64(a.p95) {
		t.Fatalf("cases endpoint percentiles: %v (want p50=%d p95=%d)", it, a.p50, a.p95)
	}
	if it["lastSeen"].(float64) <= 0 {
		t.Fatalf("lastSeen not populated: %v", it)
	}

	// Late result into the OLDEST testRun: a failed attempt lands after the
	// window was formed — stable-win flips to failed (most recent ingest),
	// the old testRun gains a disagreement, a regression fires.
	uploadCase(t, e, proj, refs[0], false, map[string][]byte{
		"90-late-result.json": resultJSON(stableCase, "failed", 1760000900000, 777),
	})
	s = readAgg(t, e, proj, stableKey)
	if s.currentStatus != "failed" || s.flakyEver != 1 || s.flakyPct != 1.0/30.0 {
		t.Fatalf("stable case after late result = %+v", s)
	}
	// The late failed retry both flips the settled status (regression) and
	// makes the old testRun's retries disagree (flaky, once per case+testRun).
	// Order-insensitive on purpose: both events commit in one transaction
	// and CROSS-transaction outbox order is only ms-approximate — the
	// intra-tx order contract has its own dedicated test.
	if kinds := statusChangedKinds(t, e, stableKey); !sameSet(kinds, []string{"regression", "flaky"}) {
		t.Fatalf("stable-win status changes = %v, want {regression, flaky}", kinds)
	}

	// File replacement: changed content for the same filename replaces the
	// indexed rows — aggregates must recompute from the surviving set.
	uploadCase(t, e, proj, refs[1], false, map[string][]byte{
		"10-stable-result.json": resultJSON(stableCase, "failed", 1760000901000, 888),
	})
	s = readAgg(t, e, proj, stableKey)
	if s.runs != 30 || s.currentStatus != "failed" {
		t.Fatalf("stable case after replacement = %+v", s)
	}

	// Per-project window override: last 2 testRuns, no time dimension.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO case_window_config (project_id, window_testruns, window_days) VALUES (?, 2, 0)`,
		proj); err != nil {
		t.Fatalf("set window config: %v", err)
	}
	uploadCase(t, e, proj, "win-30", false, map[string][]byte{
		"00-attempt-result.json": resultJSON(flakyCase, "failed", 1760000902000, 1099),
		"01-retry-result.json":   resultJSON(flakyCase, "passed", 1760000902010, 1099),
	})
	a = readAgg(t, e, proj, flakyKey)
	if a.windowTestRuns != 2 || a.windowFlakyTestRun != 1 {
		t.Fatalf("overridden window = %d/%d, want 1/2", a.windowFlakyTestRun, a.windowTestRuns)
	}
	if d := a.flakyPct - 0.5; d > 1e-9 || d < -1e-9 {
		t.Fatalf("overridden flaky_pct = %g, want 0.5", a.flakyPct)
	}

	// Maintenance is idempotent/deterministic: a direct re-run changes no
	// values and fires no events (the rebuild replay relies on this).
	var fired int
	maintainDirect(t, e, proj, "", []string{
		caseIDFor(t, e, proj, flakyKey), caseIDFor(t, e, proj, stableKey)}, &fired)
	if fired != 0 {
		t.Fatalf("idempotent maintenance fired %d events", fired)
	}
	if again := readAgg(t, e, proj, flakyKey); again != a {
		t.Fatalf("maintenance not deterministic: %+v then %+v", a, again)
	}
}

// TestCaseLayerStatusChangedEvents drives every spec-01 kind end-to-end:
// flaky (retry disagreement), regression, new_failure, recovered — asserted
// in the event_outbox, the case_status_history table, and on the SSE stream.
func TestCaseLayerStatusChangedEvents(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	const proj = "acme"
	conn := openSSE(t, e, "", "")
	defer conn.close()

	// TestRun A (live): checkout fails then retries to passed within one
	// batch — settled status passed (no transition), testRun flaky.
	up := uploadCase(t, e, proj, "scen-a", true, map[string][]byte{
		"00-login-result.json":          resultJSON("scen login", "passed", 1760001000000, 100),
		"01-checkout-result.json":       resultJSON("scen checkout", "failed", 1760001000100, 200),
		"02-checkout-retry-result.json": resultJSON("scen checkout", "passed", 1760001000200, 300),
	})
	// Explicit finish exercises the finish hook (live testRun).
	testRunID, _ := up["testrunId"].(string)
	if testRunID == "" {
		t.Fatalf("no testRunId in %v", up)
	}
	resp, fbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+proj+"/testruns/"+testRunID+"/finish",
		strings.NewReader(`{}`)))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("finish testRun A: %d %v", resp.StatusCode, fbody)
	}

	// TestRun B: checkout fails again (regression); a new case fails on its
	// first sighting (new_failure).
	uploadCase(t, e, proj, "scen-b", false, map[string][]byte{
		"00-checkout-result.json": resultJSON("scen checkout", "failed", 1760001000300, 200),
		"01-smoke-result.json":    resultJSON("scen smoke", "failed", 1760001000400, 50),
	})

	// End-to-end on the wire: the regression rides the SSE stream.
	f := conn.wait(t, 5*time.Second, "testcase.status_changed", "regression")
	if !strings.Contains(f.data, `"kind":"regression"`) || !strings.Contains(f.data, "hist-scen checkout") {
		t.Fatalf("SSE regression frame: %+v", f)
	}
	// TestRun C: still failing — no further event.
	uploadCase(t, e, proj, "scen-c", false, map[string][]byte{
		"00-checkout-result.json": resultJSON("scen checkout", "failed", 1760001000500, 200),
	})

	// TestRun D: checkout passes again — recovered.
	uploadCase(t, e, proj, "scen-d", false, map[string][]byte{
		"00-checkout-result.json": resultJSON("scen checkout", "passed", 1760001000600, 210),
	})

	// Outbox: exact kind MULTISET per case (order-insensitive: the three
	// events commit in three separate transactions, and cross-transaction
	// outbox order is only ms-approximate; same-tx order is pinned by
	// TestCaseLayerIntraTxEventOrderStable).
	kind := func(stableKey string) []string {
		return statusChangedKinds(t, e, stableKey)
	}
	if got := kind("hi:hist-scen checkout"); !sameSet(got, []string{"flaky", "regression", "recovered"}) {
		t.Fatalf("checkout kinds = %v, want {flaky, regression, recovered}", got)
	}
	if got := kind("hi:hist-scen smoke"); !sameSet(got, []string{"new_failure"}) {
		t.Fatalf("smoke kinds = %v, want {new_failure}", got)
	}
	if got := kind("hi:hist-scen login"); len(got) != 0 {
		t.Fatalf("login kinds = %v, want none", got)
	}

	// History table mirrors the events (deduped flaky per case+testRun).
	var hist int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM case_status_history`).Scan(&hist); err != nil || hist != 4 {
		t.Fatalf("case_status_history rows = %d err=%v, want 4", hist, err)
	}

	// from/to payload fields for the regression (payloads are BLOBs —
	// LIKE never matches; filter the typed rows in Go).
	var regression string
	for _, k := range statusChangedPayloads(t, e) {
		if strings.Contains(k, `"kind":"regression"`) {
			regression = k
			break
		}
	}
	if regression == "" {
		t.Fatalf("no regression event among %v", statusChangedPayloads(t, e))
	}
	for _, want := range []string{`"from":"passed"`, `"to":"failed"`, `"kind":"regression"`} {
		if !strings.Contains(regression, want) {
			t.Fatalf("regression payload %q missing %q", regression, want)
		}
	}
}

// TestCaseLayerIntraTxEventOrderStable pins the intra-transaction outbox
// contract (FIX review): two testcase.status_changed events committed by ONE
// ingest transaction (a regression and the same testRun's flaky) must
// replay in emission order — transition first, then flaky — on every run.
// Ids are minted per-transaction with a nonce+sequence suffix
// (ids.EventSequencer), so the same-millisecond coin flip of random ids is
// gone. It also pins the flaky payload (fix 10): the flaky event carries
// the flaky testRun's OWN latest result and omits the empty "from" key.
func TestCaseLayerIntraTxEventOrderStable(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	for run := 1; run <= 5; run++ {
		proj := fmt.Sprintf("ord%d", run)
		caseName := fmt.Sprintf("order pin %d", run)

		// Two testRuns, case passes in both.
		uploadCase(t, e, proj, "ord-a", false, map[string][]byte{
			"00-a-pass-result.json": resultJSON(caseName, "passed", 1760002000000, 100),
		})
		uploadCase(t, e, proj, "ord-b", false, map[string][]byte{
			"00-b-pass-result.json": resultJSON(caseName, "passed", 1760002000100, 100),
		})
		// Late failed retry into testRun A: one transaction flips the settled
		// status (regression) AND makes A's retries disagree (flaky).
		uploadCase(t, e, proj, "ord-a", false, map[string][]byte{
			"01-a-late-fail-result.json": resultJSON(caseName, "failed", 1760002000200, 150),
		})

		kinds := statusChangedKinds(t, e, "hi:hist-"+caseName)
		if len(kinds) != 2 || kinds[0] != "regression" || kinds[1] != "flaky" {
			t.Fatalf("run %d: outbox order by id = %v, want [regression flaky]", run, kinds)
		}

		// Flaky payload: testRun A's own latest result (the late failed
		// attempt), not the case-latest; no "from" key for the flaky kind.
		var lateResultID string
		if err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT r.id FROM test_results r JOIN testruns l ON l.id = r.testrun_id
			 WHERE l.project_id = ? AND l.external_ref = 'ord-a' AND r.is_latest = 1`, proj).
			Scan(&lateResultID); err != nil {
			t.Fatalf("run %d: late result: %v", run, err)
		}
		var flakyPayload string
		for _, p := range statusChangedPayloads(t, e) {
			var ev struct {
				StableKey string `json:"stableKey"`
				Kind      string `json:"kind"`
			}
			if json.Unmarshal([]byte(p), &ev) == nil && ev.Kind == "flaky" &&
				ev.StableKey == "hi:hist-"+caseName {
				flakyPayload = p
			}
		}
		if flakyPayload == "" {
			t.Fatalf("run %d: no flaky payload for %s", run, caseName)
		}
		if !strings.Contains(flakyPayload, `"resultId":"`+lateResultID+`"`) {
			t.Fatalf("run %d: flaky payload %s does not carry testRun A's own result %s", run, flakyPayload, lateResultID)
		}
		if strings.Contains(flakyPayload, `"from"`) {
			t.Fatalf("run %d: flaky payload %s must omit the empty from key", run, flakyPayload)
		}
	}
}

// TestCaseLayerReconcileDrift corrupts an aggregate, reconciles, and asserts
// the spec-03 drift-guard contract: report + warn, never silently rewrite.
func TestCaseLayerReconcileDrift(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	const proj = "acme"
	seedTestRun(t, e, proj, "rec-1", false)
	seedTestRun(t, e, proj, "rec-2", false)

	// Corrupt one case's stored aggregates behind the maintenance layer's
	// back (the "unexplained" in spec 03). The fixture's checkout case keys
	// on its ALLURE_ID label — resolve the row by name.
	const byName = `(SELECT id FROM test_cases WHERE project_id = 'acme'
		  AND name = 'guest can check out')`
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`UPDATE case_aggregates SET flaky_pct = 0.55, duration_p50 = 424242, runs = 99
		 WHERE case_id = `+byName); err != nil {
		t.Fatalf("corrupt: %v", err)
	}

	var warned []string
	logw := slog.New(slog.NewTextHandler(&stringWriter{lines: &warned}, nil))
	m := testcase.NewMaintainer(e.dbh, logw)
	rep, err := m.Reconcile(context.Background(), 1e-9, 50)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if rep.Status != "drift" || rep.CasesDrifted != 1 {
		t.Fatalf("report = %+v, want drift/1", rep)
	}
	if rep.MaxFlakyPctDelta < 0.44 {
		t.Fatalf("max flaky delta = %g, want ≥ 0.44 (checkout is flaky in both seed testRuns)", rep.MaxFlakyPctDelta)
	}
	fields := map[string]bool{}
	for _, d := range rep.Drift {
		fields[d.Field] = true
	}
	for _, want := range []string{"flaky_pct", "duration_p50", "runs"} {
		if !fields[want] {
			t.Fatalf("drift fields %v missing %q", fields, want)
		}
	}

	// Warning emitted...
	driftWarned := false
	for _, l := range warned {
		if strings.Contains(l, "drift") {
			driftWarned = true
		}
	}
	if !driftWarned {
		t.Fatalf("no drift warning logged: %v", warned)
	}
	// ...run recorded...
	var runStatus string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT status FROM case_reconcile_runs`).Scan(&runStatus); err != nil || runStatus != "drift" {
		t.Fatalf("reconcile run = %q err=%v, want drift", runStatus, err)
	}
	// ...and the stored row untouched (report-only, never a silent rewrite).
	var still float64
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT flaky_pct FROM case_aggregates WHERE case_id = `+byName).
		Scan(&still); err != nil || still != 0.55 {
		t.Fatalf("reconcile rewrote aggregates (flaky_pct=%g) — must be report-only", still)
	}

	// The sanctioned repair is re-running maintenance (same function, same
	// inputs) — afterwards reconcile is clean.
	var checkoutID string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_cases WHERE project_id = 'acme' AND name = 'guest can check out'`).
		Scan(&checkoutID); err != nil {
		t.Fatalf("resolve checkout case: %v", err)
	}
	maintainDirect(t, e, proj, "", []string{checkoutID}, nil)
	rep, err = m.Reconcile(context.Background(), 1e-9, 50)
	if err != nil {
		t.Fatalf("reconcile after repair: %v", err)
	}
	if rep.Status != "clean" || rep.CasesDrifted != 0 {
		t.Fatalf("report after repair = %+v, want clean/0", rep)
	}
}

// --- helpers ------------------------------------------------------------------

// statusChangedPayloads returns every testcase.status_changed payload raw, in
// outbox order (assertions match substrings; no SQL LIKE — payloads are
// stored as JSON bytes/BLOBs).
func statusChangedPayloads(t *testing.T, e *env) []string {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT payload FROM event_outbox WHERE event_type = ? ORDER BY id`, "testcase.status_changed")
	if err != nil {
		t.Fatalf("query status changes: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var payload string
		if err := rows.Scan(&payload); err != nil {
			t.Fatalf("scan payload: %v", err)
		}
		out = append(out, payload)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("status changes: %v", err)
	}
	return out
}

// statusChangedKinds returns the testcase.status_changed kinds for one case's
// stable key, in outbox order. Payloads are stored as JSON bytes (BLOBs in
// SQLite — LIKE never matches them), so filtering happens in Go.
func statusChangedKinds(t *testing.T, e *env, stableKey string) []string {
	t.Helper()
	var out []string
	for _, payload := range statusChangedPayloads(t, e) {
		var ev struct {
			StableKey string `json:"stableKey"`
			Kind      string `json:"kind"`
		}
		if err := json.Unmarshal([]byte(payload), &ev); err != nil {
			t.Fatalf("unmarshal %q: %v", payload, err)
		}
		if ev.StableKey == stableKey {
			out = append(out, ev.Kind)
		}
	}
	return out
}

// sameSet compares two slices as unordered multisets (order-insensitive
// event-kind assertions; outbox order across transactions is only
// ms-approximate).
func sameSet(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	g := append([]string(nil), got...)
	w := append([]string(nil), want...)
	sort.Strings(g)
	sort.Strings(w)
	for i := range g {
		if g[i] != w[i] {
			return false
		}
	}
	return true
}

// caseIDFor resolves a case id by stable key.
func caseIDFor(t *testing.T, e *env, project, stableKey string) string {
	t.Helper()
	var id string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_cases WHERE project_id = ? AND stable_key = ?`, project, stableKey).
		Scan(&id); err != nil {
		t.Fatalf("case id for %s: %v", stableKey, err)
	}
	return id
}

// stringWriter collects log lines for warning assertions.
type stringWriter struct{ lines *[]string }

func (w *stringWriter) Write(p []byte) (int, error) {
	*w.lines = append(*w.lines, string(p))
	return len(p), nil
}
