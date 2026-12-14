// Metric history e2e (openspec add-metric-history, slice 1): upload →
// extraction (toggle-gated) → registry/series/chart API, group-by join
// resolution over point context, serving transparency of the +metrics
// MIME marker, and rebuild/reconcile safety of the forever-lived rows.
package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	testcase "github.com/burgdev/testorama/internal/case"
)

// metricFixture builds one allure2 result carrying all three carriers plus
// its attachment files, and environment.properties with a serial number
// (the group-by demo surface).
func metricFixture() map[string][]byte {
	result := []byte(`{
		"uuid": "9a0f6c3e-2222-4aaa-9001-0000000000aa",
		"historyId": "hist-metrics-1",
		"testCaseId": "tc-metrics-1",
		"name": "device boots and drains",
		"fullName": "MetricsTests.device boots and drains",
		"status": "passed",
		"stage": "finished",
		"start": 1767139200000,
		"stop": 1767139209000,
		"labels": [
			{ "name": "env", "value": "staging" },
			{ "name": "tag", "value": "metrics" }
		],
		"attachments": [
			{ "name": "boot-metrics", "source": "att-boot-attachment.csv", "type": "text/csv" },
			{ "name": "battery", "source": "att-battery-attachment.csv", "type": "text/csv+metrics" },
			{ "name": "app-state", "source": "att-state-attachment.json", "type": "application/json+metrics" }
		]
	}`)
	return map[string][]byte{
		"00-metrics-result.json": result,
		"att-boot-attachment.csv": []byte("metric,value,unit,device\n" +
			"boot_ms,1234,ms,SN-DEMO-42\n"),
		"att-battery-attachment.csv": []byte("t,battery_v\n0,3.9\n0.5,3.88\n"),
		"att-state-attachment.json":  []byte(`{"metric":"app_state","value":"on","dims":{"device":"SN-DEMO-42"}}`),
		"environment.properties":     []byte("serial_number=SN-DEMO-42\n"),
	}
}

// seedProject inserts the project row (the settings surface requires an
// existing project — in production the first upload or an admin creates it
// before metrics are enabled).
func seedProject(t *testing.T, e *env, id string) {
	t.Helper()
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1000)`, id, id); err != nil {
		t.Fatalf("seed project: %v", err)
	}
}

// putMetricsSettings flips the project toggle (+ optional dim allowlist).
func putMetricsSettings(t *testing.T, e *env, project, mode string, dims string) {
	t.Helper()
	body := fmt.Sprintf(`{"mode":%q,"dims":%s}`, mode, dims)
	req, err := http.NewRequest(http.MethodPut, e.ts.URL+"/api/v1/projects/"+project+"/metrics/settings",
		strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	resp, m := e.do(t, req)
	if resp.StatusCode != 200 {
		t.Fatalf("settings PUT = %d: %v", resp.StatusCode, m)
	}
	if resp.Header.Get("Content-Type") != "application/json; charset=utf-8" {
		// sanity: response envelope shape
		t.Errorf("settings content-type = %q", resp.Header.Get("Content-Type"))
	}
}

// TestMetricsOffByDefaultE2E: without the toggle, metric attachments stay
// plain attachments — no rows, empty registry.
func TestMetricsOffByDefaultE2E(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.postMultipart(t, "/api/v1/projects/mlab/uploads", metricFixture(),
		map[string]string{"X-Testrun-Ref": "m#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	status, _, reg := getJSON(t, e, "/api/v1/projects/mlab/metrics")
	if status != 200 {
		t.Fatalf("registry = %d: %v", status, reg)
	}
	if data, _ := reg["data"].([]any); len(data) != 0 {
		t.Fatalf("toggle off: registry must be empty, got %v", data)
	}
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM metric_rows`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("toggle off: %d metric rows (err %v)", n, err)
	}
	// Default settings view: off, empty allowlist.
	status, _, set := getJSON(t, e, "/api/v1/projects/mlab/metrics/settings")
	if status != 200 {
		t.Fatalf("settings = %d", status)
	}
	if set["data"].(map[string]any)["mode"] != "off" {
		t.Errorf("default mode = %v", set["data"])
	}
}

// TestMetricsExtractAndQueryE2E: toggle auto → all three carriers extract →
// registry, series (points + offsets + summaries), dims filters, and
// group_by over testRun properties / labels (query-time joins).
func TestMetricsExtractAndQueryE2E(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedProject(t, e, "mlab")
	putMetricsSettings(t, e, "mlab", "auto",
		`[{"key":"device","class":"identity"}]`)

	resp, body := e.postMultipart(t, "/api/v1/projects/mlab/uploads", metricFixture(),
		map[string]string{"X-Testrun-Ref": "m#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}

	// Registry: three metrics with types/units.
	status, _, reg := getJSON(t, e, "/api/v1/projects/mlab/metrics")
	if status != 200 {
		t.Fatalf("registry = %d", status)
	}
	items, _ := reg["data"].([]any)
	if len(items) != 3 {
		t.Fatalf("registry wants 3 metrics, got %v", reg)
	}
	regByName := map[string]map[string]any{}
	for _, it := range items {
		m, _ := it.(map[string]any)
		regByName[m["name"].(string)] = m
	}
	if m := regByName["boot_ms"]; m["type"] != "number" || m["scalar"] != true {
		t.Errorf("boot_ms registry entry = %v", m)
	} else if units, _ := m["units"].([]any); len(units) != 1 || units[0] != "ms" {
		t.Errorf("boot_ms units = %v", m["units"])
	}
	if m := regByName["battery_v"]; m["dense"] != true {
		t.Errorf("battery_v registry entry = %v", m)
	}
	if m := regByName["app_state"]; m["type"] != "state" {
		t.Errorf("app_state registry entry = %v", m)
	}

	// Series: scalar boot_ms — captured_at anchored to the result start.
	status, _, ser := getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=boot_ms")
	if status != 200 {
		t.Fatalf("series = %d: %v", status, ser)
	}
	data, _ := ser["data"].(map[string]any)
	series, _ := data["series"].([]any)
	if len(series) != 1 {
		t.Fatalf("ungrouped series wants 1 bucket: %v", data)
	}
	pts, _ := series[0].(map[string]any)["points"].([]any)
	if len(pts) != 1 {
		t.Fatalf("boot_ms wants 1 point: %v", series[0])
	}
	p0, _ := pts[0].(map[string]any)
	if p0["capturedAt"].(float64) != 1767139200000 {
		t.Errorf("capturedAt = %v (want result start_ms)", p0["capturedAt"])
	}
	if p0["value"].(float64) != 1234 || p0["unit"] != "ms" {
		t.Errorf("point = %v", p0)
	}

	// Dense battery_v: offsets from t (seconds).
	status, _, ser = getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=battery_v")
	if status != 200 {
		t.Fatalf("series = %d", status)
	}
	data, _ = ser["data"].(map[string]any)
	series, _ = data["series"].([]any)
	pts, _ = series[0].(map[string]any)["points"].([]any)
	if len(pts) != 2 {
		t.Fatalf("battery_v wants 2 points: %v", series[0])
	}
	p1, _ := pts[1].(map[string]any)
	if p1["capturedAt"].(float64) != 1767139200500 {
		t.Errorf("t=0.5 offset: capturedAt = %v", p1["capturedAt"])
	}
	// Per-run summary rides along (min/max/mean/p95 over 2 numeric points).
	runs, _ := data["runs"].([]any)
	if len(runs) != 1 {
		t.Fatalf("battery_v wants 1 run summary: %v", data)
	}
	run, _ := runs[0].(map[string]any)
	if run["count"].(float64) != 2 || run["min"].(float64) != 3.88 || run["max"].(float64) != 3.9 {
		t.Errorf("battery_v run summary = %v", run)
	}

	// dims filter: unknown-but-annotated dims filter points.
	status, _, ser = getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=app_state&dims=device=SN-DEMO-42")
	if status != 200 {
		t.Fatalf("series dims = %d", status)
	}
	data, _ = ser["data"].(map[string]any)
	series, _ = data["series"].([]any)
	pts, _ = series[0].(map[string]any)["points"].([]any)
	if len(pts) != 1 {
		t.Fatalf("dims filter: app_state wants 1 point: %v", series)
	}

	// group_by over testRun properties (env.serial_number — joins to
	// testrun_properties, no denormalization).
	status, _, ser = getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=boot_ms&group_by=env.serial_number")
	if status != 200 {
		t.Fatalf("series group env = %d: %v", status, ser)
	}
	data, _ = ser["data"].(map[string]any)
	series, _ = data["series"].([]any)
	if len(series) != 1 || series[0].(map[string]any)["group"] != "SN-DEMO-42" {
		t.Fatalf("env.serial_number buckets = %v", series)
	}
	// group_by over test labels (label.env — joins to test_labels).
	status, _, ser = getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=boot_ms&group_by=label.env")
	if status != 200 {
		t.Fatalf("series group label = %d", status)
	}
	data, _ = ser["data"].(map[string]any)
	series, _ = data["series"].([]any)
	if len(series) != 1 || series[0].(map[string]any)["group"] != "staging" {
		t.Fatalf("label.env buckets = %v", series)
	}
	// tag == label.tag.
	status, _, ser = getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=boot_ms&group_by=tag")
	if status != 200 {
		t.Fatalf("series group tag = %d", status)
	}
	data, _ = ser["data"].(map[string]any)
	series, _ = data["series"].([]any)
	if len(series) != 1 || series[0].(map[string]any)["group"] != "metrics" {
		t.Fatalf("tag buckets = %v", series)
	}
	// Illegal group key: 400 with guidance.
	status, _, ser = getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=boot_ms&group_by=testRuns.total")
	if status != 400 {
		t.Fatalf("illegal group_by = %d: %v", status, ser)
	}
}

// TestMetricsUnitDriftE2E: a later testRun reporting boot_ms in `s` quarantines
// the new rows; the registry surfaces the conflict.
func TestMetricsUnitDriftE2E(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedProject(t, e, "mlab")
	putMetricsSettings(t, e, "mlab", "auto", `[]`)
	resp, body := e.postMultipart(t, "/api/v1/projects/mlab/uploads", metricFixture(),
		map[string]string{"X-Testrun-Ref": "m#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload 1 = %d: %v", resp.StatusCode, body)
	}
	drift := map[string][]byte{
		"00-metrics-result.json": []byte(`{
			"uuid": "9a0f6c3e-3333-4aaa-9001-0000000000bb",
			"historyId": "hist-metrics-1",
			"testCaseId": "tc-metrics-1",
			"name": "device boots and drains",
			"fullName": "MetricsTests.device boots and drains",
			"status": "passed", "stage": "finished",
			"start": 1767142800000, "stop": 1767142809000,
			"attachments": [
				{ "name": "boot", "source": "att-boot2-attachment.csv", "type": "text/csv" }
			]
		}`),
		"att-boot2-attachment.csv": []byte("metric,value,unit\nboot_ms,1.2,s\n"),
	}
	resp, body = e.postMultipart(t, "/api/v1/projects/mlab/uploads", drift,
		map[string]string{"X-Testrun-Ref": "m#2"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload 2 = %d: %v", resp.StatusCode, body)
	}
	status, _, ser := getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=boot_ms")
	if status != 200 {
		t.Fatalf("series = %d: %v", status, ser)
	}
	data, _ := ser["data"].(map[string]any)
	if data["metric"].(map[string]any)["unitConflict"] != true {
		t.Fatalf("registry must surface the unit conflict: %v", data["metric"])
	}
	var quarantined int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM metric_rows WHERE name = 'boot_ms' AND quarantine = 1`).Scan(&quarantined); err != nil || quarantined != 1 {
		t.Fatalf("quarantined rows = %d (err %v)", quarantined, err)
	}
}

// TestMetricsChartPrefsE2E: auto-proposed default by type, user override,
// invalid override rejected, invalid stored pref falls back to default.
func TestMetricsChartPrefsE2E(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedProject(t, e, "mlab")
	putMetricsSettings(t, e, "mlab", "auto", `[]`)
	resp, body := e.postMultipart(t, "/api/v1/projects/mlab/uploads", metricFixture(),
		map[string]string{"X-Testrun-Ref": "m#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}

	// Default: boot_ms is a number scalar → gauge.
	status, _, view := getJSON(t, e, "/api/v1/projects/mlab/metrics/boot_ms/chart")
	if status != 200 {
		t.Fatalf("chart = %d: %v", status, view)
	}
	data, _ := view["data"].(map[string]any)
	if data["stored"] != nil {
		t.Errorf("no stored pref yet: %v", data)
	}
	eff, _ := json.Marshal(data["effective"])
	if !strings.Contains(string(eff), "gauge") {
		t.Errorf("scalar number default = gauge, got %s", eff)
	}

	// User override (grouped histogram-ish option) sticks and is returned.
	pref := `{"query":{"group_by":"env.serial_number"},"option":{"series":[{"type":"bar","name":"boot_ms"}]}}`
	req, err := http.NewRequest(http.MethodPut,
		e.ts.URL+"/api/v1/projects/mlab/metrics/boot_ms/chart", strings.NewReader(pref))
	if err != nil {
		t.Fatal(err)
	}
	resp2, m := e.do(t, req)
	if resp2.StatusCode != 200 {
		t.Fatalf("chart PUT = %d: %v", resp2.StatusCode, m)
	}
	_, _, view = getJSON(t, e, "/api/v1/projects/mlab/metrics/boot_ms/chart")
	data, _ = view["data"].(map[string]any)
	if data["stored"] == nil {
		t.Fatalf("stored pref missing: %v", data)
	}
	eff, _ = json.Marshal(data["effective"])
	if !strings.Contains(string(eff), `"bar"`) {
		t.Errorf("override not effective: %s", eff)
	}

	// Invalid override rejected: JS function string smuggled as a string.
	bad := `{"option":{"formatter":"function(p){return p}"}}`
	req, _ = http.NewRequest(http.MethodPut,
		e.ts.URL+"/api/v1/projects/mlab/metrics/boot_ms/chart", strings.NewReader(bad))
	resp3, m3 := e.do(t, req)
	if resp3.StatusCode != 400 {
		t.Fatalf("invalid pref = %d: %v", resp3.StatusCode, m3)
	}

	// Smuggled invalid STORED pref (direct DB write — validation evolved /
	// older write path): GET falls back to the default, invalid=true.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO metric_chart_prefs (project_id, name, pref_json, updated_at)
		 VALUES ('mlab', 'battery_v', '{"option":{"f":"eval(1)"}}', 1)`); err != nil {
		t.Fatal(err)
	}
	status, _, view = getJSON(t, e, "/api/v1/projects/mlab/metrics/battery_v/chart")
	if status != 200 {
		t.Fatalf("chart battery = %d", status)
	}
	data, _ = view["data"].(map[string]any)
	if data["invalid"] != true {
		t.Errorf("smuggled pref must report invalid: %v", data)
	}
	eff, _ = json.Marshal(data["effective"])
	if !strings.Contains(string(eff), "line") {
		t.Errorf("dense number default must be line on invalid fallback: %s", eff)
	}

	// Unknown metric: 404.
	status, _, _ = getJSON(t, e, "/api/v1/projects/mlab/metrics/nope/chart")
	if status != 404 {
		t.Fatalf("unknown metric chart = %d", status)
	}
}

// TestMetricsServingTransparencyE2E: the +metrics marker never reaches a
// consumer — the raw attachment endpoint serves the same content type as a
// plain CSV, and the synthesized viewer data carries the base type.
func TestMetricsServingTransparencyE2E(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedProject(t, e, "mlab")
	putMetricsSettings(t, e, "mlab", "auto", `[]`)
	resp, body := e.postMultipart(t, "/api/v1/projects/mlab/uploads", metricFixture(),
		map[string]string{"X-Testrun-Ref": "m#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	testRunID, _ := body["testrunId"].(string)

	// The marker survives in the DB (its job is ingest-side detection).
	var mime string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT mime FROM attachments WHERE name = 'battery'`).Scan(&mime); err != nil {
		t.Fatalf("attachment row: %v", err)
	}
	if mime != "text/csv+metrics" {
		t.Fatalf("DB must keep the marker verbatim, got %q", mime)
	}

	// Raw serving: text/csv+metrics behaves EXACTLY like text/csv (the
	// strict allowlist downgrades both to inert text/plain downloads).
	getAtt := func(hash string) (int, http.Header) {
		status, hdr, _ := getRaw(t, e, "/testruns/"+testRunID+"/report/awesome/data/attachments/"+hash)
		return status, hdr
	}
	var hashMarker, hashPlain string
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT name, hash FROM attachments WHERE testrun_id = ?`, testRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var name, hash string
		_ = rows.Scan(&name, &hash)
		switch name {
		case "battery":
			hashMarker = hash
		case "boot-metrics":
			hashPlain = hash
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("attachment hashes: %v", err)
	}
	stM, hdrM := getAtt(hashMarker)
	stP, hdrP := getAtt(hashPlain)
	if stM != 200 || stP != 200 {
		t.Fatalf("attachment serving: marker=%d plain=%d", stM, stP)
	}
	if hdrM.Get("Content-Type") != hdrP.Get("Content-Type") ||
		hdrM.Get("Content-Disposition") != hdrP.Get("Content-Disposition") {
		t.Fatalf("marker csv served differently: %q/%q vs %q/%q",
			hdrM.Get("Content-Type"), hdrM.Get("Content-Disposition"),
			hdrP.Get("Content-Type"), hdrP.Get("Content-Disposition"))
	}

	// Synthesized viewer data: contentType is the base type (the Awesome
	// viewer prefix-matches text/ but exact-matches application/json —
	// dropping the suffix keeps rendering identical). The result data file
	// carries the attachment link list.
	var resultID string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? ORDER BY seq LIMIT 1`, testRunID).Scan(&resultID); err != nil {
		t.Fatalf("result row: %v", err)
	}
	status, _, dataBody := getRaw(t, e, "/testruns/"+testRunID+"/report/awesome/data/test-results/"+resultID+".json")
	if status != 200 {
		t.Fatalf("result data file = %d", status)
	}
	if !bytes.Contains(dataBody, []byte(`"contentType":"text/csv"`)) {
		t.Errorf("viewer data must present text/csv (marker dropped): %s", snippet(dataBody))
	}
	if bytes.Contains(dataBody, []byte("+metrics")) {
		t.Errorf("viewer data leaks the +metrics marker")
	}
}

// snippet prints a bounded window of body around contentType for debug.
func snippet(b []byte) string {
	i := bytes.Index(b, []byte("contentType"))
	if i < 0 {
		return string(b[:min(len(b), 200)])
	}
	lo := i - 100
	if lo < 0 {
		lo = 0
	}
	hi := i + 160
	if hi > len(b) {
		hi = len(b)
	}
	return string(b[lo:hi])
}

// TestMetricsReconcilePreservesHistoryE2E: the report-only case reconcile
// (the drift guard a rebuild replays) never touches metric history — the
// rebuild-exclusion registration (spec 03) honored in practice.
func TestMetricsReconcilePreservesHistoryE2E(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedProject(t, e, "mlab")
	putMetricsSettings(t, e, "mlab", "auto", `[]`)
	resp, body := e.postMultipart(t, "/api/v1/projects/mlab/uploads", metricFixture(),
		map[string]string{"X-Testrun-Ref": "m#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	var before, summaries int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM metric_rows`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM metric_run_summaries`).Scan(&summaries); err != nil {
		t.Fatal(err)
	}
	m := testcase.NewMaintainer(e.dbh, nil)
	rep, err := m.Reconcile(context.Background(), 1e-9, 50)
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if rep.Status != "clean" && rep.Status != "drift" {
		t.Fatalf("reconcile status = %q", rep.Status)
	}
	var after int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM metric_rows`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Fatalf("reconcile changed metric rows: %d → %d", before, after)
	}
	var afterSummaries int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM metric_run_summaries`).Scan(&afterSummaries); err != nil {
		t.Fatal(err)
	}
	if afterSummaries != summaries {
		t.Fatalf("reconcile changed summaries: %d → %d", summaries, afterSummaries)
	}
	// And the series API still answers.
	status, _, ser := getJSON(t, e, "/api/v1/projects/mlab/metrics/series?name=boot_ms")
	if status != 200 {
		t.Fatalf("series after reconcile = %d: %v", status, ser)
	}
}
