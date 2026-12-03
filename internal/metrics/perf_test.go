package metrics

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

func TestIsPerfFileName(t *testing.T) {
	for name, want := range map[string]bool{
		"performance.json":         true,
		"a1b2c3d4-perf.json":       true,
		"home-page-perf.json":      true,
		"perf.json":                false, // bare — not the documented shape
		"performance-perf.json":    true,
		"a1b2c3d4-result.json":     false,
		"executor.json":            false,
		"a1b2c3d4-attachment.json": false,
		"performance.jsonx":        false,
		"Performance.json":         false, // case-sensitive like every other matcher
	} {
		if got := IsPerfFileName(name); got != want {
			t.Errorf("IsPerfFileName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestParsePerfFileStrict(t *testing.T) {
	valid := `[{"id":"home-page","key":"page.load","value":1240,"start":1792065109697,"stop":1792065110937}]`
	ms, ignored, err := ParsePerfFile([]byte(valid))
	if err != nil || ignored != 0 || len(ms) != 1 {
		t.Fatalf("valid: ms=%v ignored=%d err=%v", ms, ignored, err)
	}
	want := PerfMeasurement{ID: "home-page", Key: "page.load", Value: 1240,
		StartMs: 1792065109697, StopMs: 1792065110937}
	if ms[0] != want {
		t.Fatalf("parsed %+v, want %+v", ms[0], want)
	}

	for name, body := range map[string]string{
		"missing id":    `[{"key":"k","value":1,"start":2,"stop":3}]`,
		"missing key":   `[{"id":"o","value":1,"start":2,"stop":3}]`,
		"missing value": `[{"id":"o","key":"k","start":2,"stop":3}]`,
		"missing start": `[{"id":"o","key":"k","value":1,"stop":3}]`,
		"missing stop":  `[{"id":"o","key":"k","value":1,"start":2}]`,
		"null value":    `[{"id":"o","key":"k","value":null,"start":2,"stop":3}]`,
		"null start":    `[{"id":"o","key":"k","value":1,"start":null,"stop":3}]`,
		"string value":  `[{"id":"o","key":"k","value":"1240","start":2,"stop":3}]`,
		"bool value":    `[{"id":"o","key":"k","value":true,"start":2,"stop":3}]`,
		"object value":  `[{"id":"o","key":"k","value":{"ms":1},"start":2,"stop":3}]`,
		"empty id":      `[{"id":"","key":"k","value":1,"start":2,"stop":3}]`,
		"empty key":     `[{"id":"o","key":"","value":1,"start":2,"stop":3}]`,
		"entry not obj": `["nope"]`,
		// Timestamps are ms-since-epoch: values outside int64 convert to
		// implementation-defined garbage — rejected like any bad field.
		"start 1e300":   `[{"id":"o","key":"k","value":1,"start":1e300,"stop":3}]`,
		"stop 1e300":    `[{"id":"o","key":"k","value":1,"start":2,"stop":1e300}]`,
		"start -9.3e18": `[{"id":"o","key":"k","value":1,"start":-9.3e18,"stop":3}]`,
	} {
		ms, ignored, err := ParsePerfFile([]byte(body))
		if err != nil {
			t.Errorf("%s: unexpected error %v", name, err)
			continue
		}
		if len(ms) != 0 || ignored != 1 {
			t.Errorf("%s: ms=%v ignored=%d — want one ignored entry, nothing stored", name, ms, ignored)
		}
	}

	// Mixed: ignored entries never block valid ones (never fatal).
	mixed := `[
		{"id":"a","key":"k","value":1,"start":10,"stop":20},
		{"id":"b","key":"k","value":"bad","start":10,"stop":20},
		{"id":"c","key":"k","value":3,"start":30,"stop":40},
		{"id":"d","key":"k","value":4}
	]`
	ms, ignored, err = ParsePerfFile([]byte(mixed))
	if err != nil {
		t.Fatalf("mixed: %v", err)
	}
	if len(ms) != 2 || ignored != 2 {
		t.Fatalf("mixed: %d valid, %d ignored — want 2/2", len(ms), ignored)
	}

	// Fractional timestamps round to ms; extra fields tolerated; numeric
	// id/key that decode as strings only when strings.
	odd := `[{"id":"o","key":"k","value":1.5,"start":10.4,"stop":20.6,"extra":"tolerated"}]`
	ms, _, err = ParsePerfFile([]byte(odd))
	if err != nil || len(ms) != 1 {
		t.Fatalf("odd: ms=%v err=%v", ms, err)
	}
	if ms[0].StartMs != 10 || ms[0].StopMs != 21 || ms[0].Value != 1.5 {
		t.Fatalf("odd rounding: %+v", ms[0])
	}

	// Huge-but-int64 timestamps parse (2^62 is exactly representable in
	// float64); only out-of-int64 values are rejected.
	big := `[{"id":"o","key":"k","value":1,"start":4611686018427387904,"stop":-4611686018427387904}]`
	ms, _, err = ParsePerfFile([]byte(big))
	if err != nil || len(ms) != 1 ||
		ms[0].StartMs != 4611686018427387904 || ms[0].StopMs != -4611686018427387904 {
		t.Fatalf("int64-range timestamps must parse: %+v err=%v", ms, err)
	}

	// File-level failures.
	for name, body := range map[string]string{
		"not json":   `{`,
		"not array":  `{"id":"o"}`,
		"json never": ``,
	} {
		if _, _, err := ParsePerfFile([]byte(body)); err == nil {
			t.Errorf("%s: expected file-level error", name)
		}
	}

	// Empty array: valid, nothing measured.
	ms, ignored, err = ParsePerfFile([]byte(`[]`))
	if err != nil || len(ms) != 0 || ignored != 0 {
		t.Fatalf("empty array: ms=%v ignored=%d err=%v", ms, ignored, err)
	}
}

// extractPerfFiles is the helper the ingest wiring mirrors: run one
// perf-file batch through the extractor.
func extractPerfFiles(t *testing.T, d interface {
}, x *Extractor, files ...PerfFile) {
	t.Helper()
	x.ExtractPerf(context.Background(), "p1", "l1", files)
}

func TestExtractPerfOffModeStoresNothing(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeOff)
	x := NewExtractor(d, nil)
	extractPerfFiles(t, d, x, PerfFile{Source: "run-perf.json", Content: []byte(
		`[{"id":"home","key":"page.load","value":1,"start":2,"stop":3}]`)})
	if n := countRows(t, d, "metric_rows", ""); n != 0 {
		t.Fatalf("off mode stored %d rows", n)
	}
}

func TestExtractPerfStoresRunAnchoredRowsAndSummaries(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	content := []byte(`[
		{"id":"home-page","key":"page.load","value":1240,"start":1000,"stop":2240},
		{"id":"search-page","key":"page.load","value":1515,"start":3000,"stop":4515},
		{"id":"home-page","key":"heap.mb","value":220,"start":1000,"stop":1100}
	]`)
	extractPerfFiles(t, d, x, PerfFile{Source: "metrics-perf.json", Content: content})

	// Run-anchored rows: empty result/case sentinel + scope 'run',
	// identity = the measured object, key -> name, start/stop stored.
	if n := countRows(t, d, "metric_rows", "scope = 'run'"); n != 3 {
		t.Fatalf("want 3 run-anchored rows, got %d", n)
	}
	r := rows(t, d, `SELECT result_id, case_id, attachment, name, type, value_num,
		captured_at, stop_at, identity_json, dims_json, dense
		FROM metric_rows WHERE scope = 'run' ORDER BY name, captured_at`)
	defer r.Close()
	type wantRow struct {
		name, identity string
		value, stop    float64
		captured       int64
	}
	wants := []wantRow{
		{"heap.mb", `{"id":"home-page"}`, 220, 1100, 1000},
		{"page.load", `{"id":"home-page"}`, 1240, 2240, 1000},
		{"page.load", `{"id":"search-page"}`, 1515, 4515, 3000},
	}
	i := 0
	for r.Next() {
		var resultID, caseID, attachment, name, typ, identity, dims string
		var value float64
		var captured, stop int64
		var dense int
		if err := r.Scan(&resultID, &caseID, &attachment, &name, &typ, &value,
			&captured, &stop, &identity, &dims, &dense); err != nil {
			t.Fatal(err)
		}
		w := wants[i]
		if resultID != "" || caseID != "" || attachment != "metrics-perf.json" ||
			name != w.name || typ != "number" || value != w.value ||
			captured != w.captured || stop != int64(w.stop) ||
			identity != w.identity || dense != 0 {
			t.Fatalf("row %d: got (%s,%s,%s,%s,%s,%v,%d,%d,%s,%d) want %+v",
				i, resultID, caseID, attachment, name, typ, value, captured, stop, identity, dense, w)
		}
		i++
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	if i != 3 {
		t.Fatalf("scanned %d rows", i)
	}

	// Per-(identity, name) summaries through the SAME machinery: run scope,
	// per-object min/max/mean within the run.
	r2 := rows(t, d, `SELECT name, identity_json, cnt, min, max, mean, scope
		FROM metric_run_summaries WHERE testrun_id = 'l1' ORDER BY name, identity_json`)
	defer r2.Close()
	type sumWant struct {
		name, identity, scope string
		cnt                   int64
		min, max, mean        float64
	}
	sums := []sumWant{
		{"heap.mb", `{"id":"home-page"}`, "run", 1, 220, 220, 220},
		{"page.load", `{"id":"home-page"}`, "run", 1, 1240, 1240, 1240},
		{"page.load", `{"id":"search-page"}`, "run", 1, 1515, 1515, 1515},
	}
	j := 0
	for r2.Next() {
		var name, identity, scope string
		var cnt int64
		var minV, maxV, meanV float64
		if err := r2.Scan(&name, &identity, &cnt, &minV, &maxV, &meanV, &scope); err != nil {
			t.Fatal(err)
		}
		w := sums[j]
		if name != w.name || identity != w.identity || cnt != w.cnt ||
			minV != w.min || maxV != w.max || meanV != w.mean || scope != w.scope {
			t.Fatalf("summary %d: (%s,%s,%d,%v,%v,%v,%s) want %+v", j, name, identity, cnt, minV, maxV, meanV, scope, w)
		}
		j++
	}
	if err := r2.Err(); err != nil {
		t.Fatal(err)
	}
	if j != 3 {
		t.Fatalf("scanned %d summaries", j)
	}
}

func TestExtractPerfIdempotentAndReplaces(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeStrict) // declared carriers extract in strict too
	x := NewExtractor(d, nil)
	first := `[{"id":"o","key":"k","value":1,"start":10,"stop":20}]`
	extractPerfFiles(t, d, x, PerfFile{Source: "a-perf.json", Content: []byte(first)})
	extractPerfFiles(t, d, x, PerfFile{Source: "a-perf.json", Content: []byte(first)})
	if n := countRows(t, d, "metric_rows", "scope = 'run'"); n != 1 {
		t.Fatalf("re-import must be a no-op: %d rows", n)
	}

	// Same file name, changed content: prior rows replaced, summaries
	// recomputed (never merged).
	changed := `[{"id":"o","key":"k","value":9,"start":10,"stop":20},{"id":"p","key":"k","value":3,"start":30,"stop":40}]`
	extractPerfFiles(t, d, x, PerfFile{Source: "a-perf.json", Content: []byte(changed)})
	if n := countRows(t, d, "metric_rows", "scope = 'run'"); n != 2 {
		t.Fatalf("changed content must replace: %d rows", n)
	}
	var mean float64
	var cnt int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT mean, cnt FROM metric_run_summaries WHERE testrun_id = 'l1' AND name = 'k' AND identity_json = ?`),
		`{"id":"o"}`).Scan(&mean, &cnt); err != nil || cnt != 1 || mean != 9 {
		t.Fatalf("summary after replace: mean=%v cnt=%d err=%v", mean, cnt, err)
	}
}

func TestExtractPerfSkipsUnparseableAndCountsIgnored(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	extractPerfFiles(t, d, x,
		PerfFile{Source: "bad-perf.json", Content: []byte(`{"not":"an array"}`)},
		PerfFile{Source: "good-perf.json", Content: []byte(
			`[{"id":"o","key":"k","value":5,"start":1,"stop":2},{"id":"","key":"k","value":6,"start":1,"stop":2}]`)})
	if n := countRows(t, d, "metric_rows", "scope = 'run'"); n != 1 {
		t.Fatalf("unparseable file must not block the good one: %d rows", n)
	}
	var attachment string
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT attachment FROM metric_rows WHERE scope = 'run'`)).Scan(&attachment); err != nil ||
		attachment != "good-perf.json" {
		t.Fatalf("stored row from %q (err %v)", attachment, err)
	}
}

func TestExtractPerfCardinalityCap(t *testing.T) {
	t.Setenv("TESTORAMA_METRICS_CARDINALITY_CAP", "1")
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil) // reads the env at construction
	extractPerfFiles(t, d, x, PerfFile{Source: "a-perf.json", Content: []byte(
		`[{"id":"o","key":"k1","value":1,"start":1,"stop":2}]`)})
	extractPerfFiles(t, d, x, PerfFile{Source: "b-perf.json", Content: []byte(
		`[{"id":"o","key":"k2","value":1,"start":1,"stop":2}]`)})
	if n := countRows(t, d, "metric_rows", "scope = 'run'"); n != 1 {
		t.Fatalf("cap must drop the new series: %d rows", n)
	}
	var name string
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT name FROM metric_rows WHERE scope = 'run'`)).Scan(&name); err != nil || name != "k1" {
		t.Fatalf("first series must survive: %q (err %v)", name, err)
	}
}

func TestExtractPerfDoesNotTouchCaseScope(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	// A case-scope attachment metric named like a perf key: the two scopes
	// never merge (rows or summaries).
	x.Extract(context.Background(), "p1", "l1", []Attachment{{
		ResultFile: "res-0.json", Name: "att", Source: "att-metrics.csv", Mime: "text/csv",
		Content: []byte("metric,value\npage.load,10\n"),
	}})
	extractPerfFiles(t, d, x, PerfFile{Source: "p-perf.json", Content: []byte(
		`[{"id":"o","key":"page.load","value":99,"start":1,"stop":2}]`)})
	if n := countRows(t, d, "metric_rows", "scope = 'case'"); n != 1 {
		t.Fatalf("case row lost: %d", n)
	}
	var scope string
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT scope FROM metric_run_summaries WHERE name = 'page.load' AND identity_json = '{}'`),
		&scope).Scan(&scope); err != nil || scope != "case" {
		t.Fatalf("case summary scope: %q (err %v)", scope, err)
	}
	var cnt int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT cnt FROM metric_run_summaries WHERE name = 'page.load' AND identity_json = ?`),
		`{"id":"o"}`).Scan(&cnt); err != nil || cnt != 1 {
		t.Fatalf("run summary missing: cnt=%d err=%v", cnt, err)
	}
}

// TestRunMetrics drives two runs' perf files and pins the run surface:
// per-key aggregates, current values, and the delta of the average
// against the previous run carrying the key, with the better direction
// deciding worse.
func TestRunMetrics(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	if err := SaveConfig(context.Background(), d, "p1", Config{
		Mode:   ModeAuto,
		Better: map[string]BetterDir{"page.load": BetterLower, "api.rps": BetterHigher},
	}, 1); err != nil {
		t.Fatalf("save config: %v", err)
	}
	x := NewExtractor(d, nil)
	ctx := context.Background()

	// Run 1 (l1): page.load avg 1200 across two objects.
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "r1-perf.json", Content: []byte(`[
		{"id":"home-page","key":"page.load","value":1000,"start":1000,"stop":2000},
		{"id":"search-page","key":"page.load","value":1400,"start":3000,"stop":4400}
	]`)}})
	// Run 2 (l2): page.load avg 1500 (worse per lower), api.rps new.
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at) VALUES ('l2', 'p1', 'ci#2', 'live', 2000)`); err != nil {
		t.Fatal(err)
	}
	x.ExtractPerf(ctx, "p1", "l2", []PerfFile{{Source: "r2-perf.json", Content: []byte(`[
		{"id":"home-page","key":"page.load","value":1500,"start":5000,"stop":6500},
		{"id":"api","key":"api.rps","value":420,"start":5000,"stop":5100}
	]`)}})

	q := NewQueryService(d)
	got, err := q.RunMetrics(ctx, "p1", "l2")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 keys, got %+v", got)
	}
	byName := map[string]RunMetric{}
	for _, m := range got {
		byName[m.Name] = m
	}
	pl := byName["page.load"]
	if pl.Count != 1 || pl.Objects != 1 || pl.Mean == nil || *pl.Mean != 1500 {
		t.Fatalf("page.load aggregates: %+v", pl)
	}
	if pl.PreviousRunID != "l1" || pl.PreviousMean == nil || *pl.PreviousMean != 1200 {
		t.Fatalf("page.load previous: %+v", pl)
	}
	if pl.Delta == nil || *pl.Delta != 300 || pl.DeltaPercent == nil || *pl.DeltaPercent != 25 {
		t.Fatalf("page.load delta: %+v", pl)
	}
	if pl.Better != "lower" || pl.Worse == nil || !*pl.Worse {
		t.Fatalf("page.load better/worse: %+v", pl)
	}
	if len(pl.Values) != 1 || pl.Values[0].Object != "home-page" ||
		pl.Values[0].File != "r2-perf.json" || pl.Values[0].StopMs != 6500 {
		t.Fatalf("page.load values: %+v", pl.Values)
	}
	rps := byName["api.rps"]
	if rps.PreviousRunID != "" || rps.Delta != nil || rps.Worse != nil {
		t.Fatalf("api.rps has no history: %+v", rps)
	}
	if rps.Better != "higher" {
		t.Fatalf("api.rps better: %+v", rps)
	}

	// Run 1 sees no previous run (its own key), deltas nil.
	got1, err := q.RunMetrics(ctx, "p1", "l1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got1) != 1 || got1[0].PreviousRunID != "" || got1[0].Delta != nil {
		t.Fatalf("l1 surface: %+v", got1)
	}

	// A testRun without run metrics answers empty (nil), not an error.
	gotNone, err := q.RunMetrics(ctx, "p1", "no-such-run")
	if err != nil || gotNone != nil {
		t.Fatalf("empty run: %+v err=%v", gotNone, err)
	}
}

// TestBetterConfigRoundtrip pins the additive settings field: validated
// on write, canonical on storage, surfaced on read.
func TestBetterConfigRoundtrip(t *testing.T) {
	d := testDB(t)
	cfg := Config{Mode: ModeAuto, Better: map[string]BetterDir{
		"page.load": BetterLower, "api.rps": BetterHigher,
	}}
	if err := SaveConfig(context.Background(), d, "p1", cfg, 1); err != nil {
		t.Fatal(err)
	}
	loaded, err := loadConfig(context.Background(), d, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Better["page.load"] != BetterLower || loaded.Better["api.rps"] != BetterHigher {
		t.Fatalf("roundtrip: %+v", loaded.Better)
	}
	var raw string
	if err := d.Read.QueryRowContext(context.Background(),
		`SELECT better_json FROM metrics_config WHERE project_id = 'p1'`).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var m map[string]string
	if json.Unmarshal([]byte(raw), &m) != nil || len(m) != 2 || m["page.load"] != "lower" {
		t.Fatalf("stored better_json not canonical: %s", raw)
	}
	// Invalid direction rejected.
	bad := Config{Mode: ModeAuto, Better: map[string]BetterDir{"k": "sideways"}}
	if err := bad.Validate(); err == nil {
		t.Fatal("invalid direction must fail validation")
	}
	// Empty map = absent ({} on the wire, omitted in JSON views).
	empty := Config{Mode: ModeOff}
	if err := empty.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestRegistryRunRowsNotCases(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	extractPerfFiles(t, d, x, PerfFile{Source: "a-perf.json", Content: []byte(
		`[{"id":"o","key":"k","value":1,"start":1,"stop":2}]`)})
	items, err := NewQueryService(d).Registry(context.Background(), "p1")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Name != "k" || items[0].Cases != 0 {
		t.Fatalf("run rows must not count as cases: %+v", items)
	}
}

func TestSeriesScopeFilter(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	x.Extract(context.Background(), "p1", "l1", []Attachment{{
		ResultFile: "res-0.json", Name: "att", Source: "att.csv", Mime: "text/csv",
		Content: []byte("metric,value\nk,10\n"),
	}})
	extractPerfFiles(t, d, x, PerfFile{Source: "a-perf.json", Content: []byte(
		`[{"id":"o","key":"k","value":99,"start":1,"stop":2}]`)})
	q := NewQueryService(d)
	ctx := context.Background()
	both, err := q.Series(ctx, "p1", SeriesOpts{Name: "k"})
	if err != nil {
		t.Fatal(err)
	}
	if both.Total != 2 {
		t.Fatalf("unscoped series must see both scopes: %+v", both.Total)
	}
	runOnly, err := q.Series(ctx, "p1", SeriesOpts{Name: "k", Scope: ScopeRun})
	if err != nil {
		t.Fatal(err)
	}
	if runOnly.Total != 1 || len(runOnly.Series[0].Points) != 1 ||
		runOnly.Series[0].Points[0].Value != 99 {
		t.Fatalf("run-scoped series: %+v", runOnly)
	}
	if len(runOnly.Runs) != 1 || runOnly.Runs[0].CaseID != "" {
		t.Fatalf("run-scoped summaries: %+v", runOnly.Runs)
	}
}

// insertRun creates a bare testruns row (chronology anchor for the
// previous-run resolution; measurement timestamps never reorder runs).
func insertRun(t *testing.T, d *db.DB, id string, createdAt int64) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at) VALUES (?, 'p1', ?, 'live', ?)`,
		id, "ref:"+id, createdAt); err != nil {
		t.Fatal(err)
	}
}

// runMetricOf fetches one key's row off a testRun's run surface.
func runMetricOf(t *testing.T, d *db.DB, runID, name string) RunMetric {
	t.Helper()
	got, err := NewQueryService(d).RunMetrics(context.Background(), "p1", runID)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range got {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("key %s not on %s's run surface: %+v", name, runID, got)
	return RunMetric{}
}

// TestExtractPerfReimportSweepsVanishedObjectSummaries (review F1): a
// re-imported perf file minus one object must lose that object's rows AND
// summary — the forever-lived summaries are the run surface's history, and
// a ghost there haunts the aggregates and every later run's delta.
func TestExtractPerfReimportSweepsVanishedObjectSummaries(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	ctx := context.Background()
	// l1 is seeded by testDB at created_at 1000.
	insertRun(t, d, "l2", 2000)

	two := `[{"id":"o","key":"k","value":10,"start":10,"stop":20},{"id":"p","key":"k","value":30,"start":30,"stop":40}]`
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "a-perf.json", Content: []byte(two)}})
	if rm := runMetricOf(t, d, "l1", "k"); rm.Count != 2 || rm.Mean == nil || *rm.Mean != 20 {
		t.Fatalf("two objects: %+v", rm)
	}

	// Re-import the same file with object p removed.
	one := `[{"id":"o","key":"k","value":12,"start":10,"stop":20}]`
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "a-perf.json", Content: []byte(one)}})
	var ghosts int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM metric_run_summaries WHERE testrun_id = 'l1' AND name = 'k' AND identity_json = ?`),
		`{"id":"p"}`).Scan(&ghosts); err != nil || ghosts != 0 {
		t.Fatalf("vanished object's summary survived: %d (err %v)", ghosts, err)
	}
	if n := countRows(t, d, "metric_rows", "scope = 'run'"); n != 1 {
		t.Fatalf("vanished object's rows survived: %d", n)
	}
	rm := runMetricOf(t, d, "l1", "k")
	if rm.Count != 1 || rm.Objects != 1 || rm.Mean == nil || *rm.Mean != 12 {
		t.Fatalf("aggregates after re-import: %+v", rm)
	}

	// A later run's delta aggregates the SWEPT reality: previous mean is
	// 12, not the ghost-weighted (12+30)/2 = 21.
	x.ExtractPerf(ctx, "p1", "l2", []PerfFile{{Source: "a-perf.json", Content: []byte(
		`[{"id":"o","key":"k","value":40,"start":10,"stop":20}]`)}})
	rm2 := runMetricOf(t, d, "l2", "k")
	if rm2.PreviousRunID != "l1" || rm2.PreviousMean == nil || *rm2.PreviousMean != 12 ||
		rm2.Delta == nil || *rm2.Delta != 28 {
		t.Fatalf("delta after sweep: %+v", rm2)
	}

	// Re-import reduced to an empty array: the file's rows and summaries
	// all go (changed content converges — an emptied file is a change).
	x.ExtractPerf(ctx, "p1", "l2", []PerfFile{{Source: "a-perf.json", Content: []byte(`[]`)}})
	if n := countRows(t, d, "metric_rows", "testrun_id = 'l2'"); n != 0 {
		t.Fatalf("emptied file left rows: %d", n)
	}
	var sums int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM metric_run_summaries WHERE testrun_id = 'l2'`)).Scan(&sums); err != nil || sums != 0 {
		t.Fatalf("emptied file left summaries: %d (err %v)", sums, err)
	}
	if got, err := NewQueryService(d).RunMetrics(ctx, "p1", "l2"); err != nil || got != nil {
		t.Fatalf("run surface after empty re-import: %+v err=%v", got, err)
	}
}

// TestRunMetricsPreviousRunAggregatesAllObjects (review F3): the previous
// run's aggregation must cover ALL its objects — 250 objects (> the old
// 200-row window) with distinct values, so any partial window mis-means.
// Full mean = mean(0..249) = 124.5.
func TestRunMetricsPreviousRunAggregatesAllObjects(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	ctx := context.Background()
	// l1 is seeded by testDB at created_at 1000.
	insertRun(t, d, "l2", 2000)

	parts := make([]string, 0, 250)
	for i := 0; i < 250; i++ {
		parts = append(parts, fmt.Sprintf(
			`{"id":"o%03d","key":"k","value":%d,"start":%d,"stop":%d}`, i, i, 1000+i, 1010+i))
	}
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "a-perf.json", Content: []byte("[" + strings.Join(parts, ",") + "]")}})
	x.ExtractPerf(ctx, "p1", "l2", []PerfFile{{Source: "a-perf.json", Content: []byte(
		`[{"id":"o000","key":"k","value":250,"start":10,"stop":20}]`)}})

	rm := runMetricOf(t, d, "l2", "k")
	if rm.PreviousRunID != "l1" || rm.PreviousMean == nil || *rm.PreviousMean != 124.5 ||
		rm.Delta == nil || *rm.Delta != 125.5 {
		t.Fatalf("previous run must aggregate all 250 objects: %+v", rm)
	}
}

// TestRunMetricsDeltaPercentNegativePrevious (review F4): the relative
// delta is a magnitude ratio against |previousMean| — a negative baseline
// must not flip its sign (a change from -200 to -100 is +50%, not -50%).
func TestRunMetricsDeltaPercentNegativePrevious(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	ctx := context.Background()
	// l1 is seeded by testDB at created_at 1000.
	insertRun(t, d, "l2", 2000)
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "a-perf.json", Content: []byte(
		`[{"id":"o","key":"mem.delta","value":-200,"start":10,"stop":20}]`)}})
	x.ExtractPerf(ctx, "p1", "l2", []PerfFile{{Source: "a-perf.json", Content: []byte(
		`[{"id":"o","key":"mem.delta","value":-100,"start":10,"stop":20}]`)}})

	rm := runMetricOf(t, d, "l2", "mem.delta")
	if rm.Delta == nil || *rm.Delta != 100 {
		t.Fatalf("delta: %+v", rm)
	}
	if rm.DeltaPercent == nil || *rm.DeltaPercent != 50 {
		t.Fatalf("deltaPercent must use |previousMean|: %+v", rm)
	}
}

// TestRunMetricsPreviousRunTieBreakSameTimestamp (review F5): ties on
// created_at break on testrun id DESC (deterministic pick), and runs
// sharing this run's created_at are NEVER its predecessors (strict <) —
// a same-millisecond pair renders directionless instead of guessing.
func TestRunMetricsPreviousRunTieBreakSameTimestamp(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	ctx := context.Background()
	insertRun(t, d, "ra", 1000)
	insertRun(t, d, "rb", 2000)
	insertRun(t, d, "rc", 2000) // same millisecond as rb
	insertRun(t, d, "rd", 3000)
	perf := func(v int) []PerfFile {
		return []PerfFile{{Source: "a-perf.json", Content: []byte(fmt.Sprintf(
			`[{"id":"o","key":"k","value":%d,"start":10,"stop":20}]`, v))}}
	}
	x.ExtractPerf(ctx, "p1", "ra", perf(1))
	x.ExtractPerf(ctx, "p1", "rb", perf(5))
	x.ExtractPerf(ctx, "p1", "rc", perf(9))
	x.ExtractPerf(ctx, "p1", "rd", perf(2))

	// rd's previous: rb/rc share created_at 2000 — id DESC picks rc.
	if rm := runMetricOf(t, d, "rd", "k"); rm.PreviousRunID != "rc" ||
		rm.PreviousMean == nil || *rm.PreviousMean != 9 {
		t.Fatalf("tie must break on id DESC: %+v", rm)
	}
	// rc's previous: rb shares rc's created_at — never a predecessor;
	// the previous run is ra.
	if rm := runMetricOf(t, d, "rc", "k"); rm.PreviousRunID != "ra" ||
		rm.PreviousMean == nil || *rm.PreviousMean != 1 {
		t.Fatalf("same-timestamp run must not be a predecessor: %+v", rm)
	}
	if rm := runMetricOf(t, d, "rb", "k"); rm.PreviousRunID != "ra" ||
		rm.PreviousMean == nil || *rm.PreviousMean != 1 {
		t.Fatalf("rb previous: %+v", rm)
	}
}

// TestAdmitSeriesCoverageSnapshotCarveOutTight (review F7): the
// requirement-coverage snapshot carve-out must not swallow USER data —
// snapshots (run scope, identity {"requirement":…}/{"scope":"project"})
// bypass the cap, but a user perf series named exactly
// requirement_coverage_pct (identity {"id":…}) counts toward it.
func TestAdmitSeriesCoverageSnapshotCarveOutTight(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	x.cap = 2 // tight budget: two user series, no slack
	ctx := context.Background()

	// Snapshot rows exactly as SnapshotRequirementCoverage writes them.
	// All values static: the insert is parameterized throughout.
	snapshots := []struct{ id, identity string }{
		{"snap0", `{"requirement":"S001"}`},
		{"snap1", `{"requirement":"S002"}`},
		{"snap2", `{"scope":"project"}`},
	}
	for _, s := range snapshots {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(`
			INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
				name, unit, type, value_num, value_str, captured_at, dims_json, identity_json,
				dense, quarantine, created_at, scope, stop_at)
			VALUES (abs(random()), ?, 'p1', 'l0', '', '', '', 'requirement_coverage_pct', '%', 'number', 50, '', 1, ?, ?, 0, 0, 1, 'run', 0)`),
			s.id, s.identity, s.identity); err != nil {
			t.Fatal(err)
		}
	}

	// Side A: snapshots crowd nothing out — under a cap of 2, both new
	// user series are admitted (a leaky carve-out would starve them).
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "a-perf.json", Content: []byte(
		`[{"id":"o","key":"page.load","value":1,"start":1,"stop":2}]`)}})
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "b-perf.json", Content: []byte(
		`[{"id":"o","key":"requirement_coverage_pct","value":50,"start":1,"stop":2}]`)}})
	var admitted int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM metric_rows WHERE attachment IN ('a-perf.json','b-perf.json')`)).
		Scan(&admitted); err != nil || admitted != 2 {
		t.Fatalf("user series (incl. the reqcov-named one) must be admitted: %d (err %v)", admitted, err)
	}

	// Side B: the user reqcov-named series CONSUMED budget — the third new
	// series drops (under the old name+empty-case predicate it was
	// invisible to the count and bypassed the cap).
	x.ExtractPerf(ctx, "p1", "l1", []PerfFile{{Source: "c-perf.json", Content: []byte(
		`[{"id":"o","key":"third.key","value":1,"start":1,"stop":2}]`)}})
	var leaked int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM metric_rows WHERE attachment = 'c-perf.json'`)).Scan(&leaked); err != nil || leaked != 0 {
		t.Fatalf("cap-bypass via the reqcov name: %d rows stored (err %v)", leaked, err)
	}

	// The snapshots themselves stay untouched by admission.
	if n := countRows(t, d, "metric_rows", "id LIKE 'snap%'"); n != 3 {
		t.Fatalf("snapshot rows must survive: %d", n)
	}
}
