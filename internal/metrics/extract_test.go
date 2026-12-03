package metrics

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// testDB boots a migrated SQLite DB with one project, testRun, case and
// result seeded for direct extraction tests.
func testDB(t *testing.T) *db.DB {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	seed := []string{
		`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1000)`,
		`INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at) VALUES ('l1', 'p1', 'ci#1', 'live', 1000)`,
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, first_seen_at) VALUES ('c1', 'p1', 'k1', 'full-name-hash', 1000)`,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, start_ms, stop_ms, created_at)
		 VALUES (abs(random()), 'r1', 'l1', 'p1', 'c1', 'res-0.json', 1, 'passed', 1700000000000, 1700000001500, 1000)`,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, start_ms, stop_ms, created_at)
		 VALUES (abs(random()), 'r2', 'l1', 'p1', 'c1', 'res-0.json', 2, 'passed', 1700000100000, 1700000101500, 1000)`,
	}
	for _, q := range seed {
		if _, err := d.Write.ExecContext(ctx, q); err != nil {
			t.Fatalf("seed: %v (%s)", err, q)
		}
	}
	return d
}

func setMode(t *testing.T, d *db.DB, mode Mode, dims ...DimRule) {
	t.Helper()
	if err := SaveConfig(context.Background(), d, "p1", Config{Mode: mode, Dims: dims}, 1); err != nil {
		t.Fatalf("save config: %v", err)
	}
}

func rows(t *testing.T, d *db.DB, query string, args ...any) *sql.Rows {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(), d.Rebind(query), args...)
	if err != nil {
		t.Fatalf("query %s: %v", query, err)
	}
	return rows
}

func countRows(t *testing.T, d *db.DB, table string, where string, args ...any) int {
	t.Helper()
	q := fmt.Sprintf("SELECT COUNT(*) FROM %s", table)
	if where != "" {
		q += " WHERE " + where
	}
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func longCSVAtt() Attachment {
	return Attachment{
		ResultFile: "res-0.json", Name: "boot metrics", Source: "att-boot.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,unit,device\nboot_ms,1234,ms,SN-1\npeak_mem_mb,220,MB,SN-1\n"),
	}
}

// TestExtractOffByDefault: no metrics_config row → nothing extracted, ever.
func TestExtractOffByDefault(t *testing.T) {
	d := testDB(t)
	x := NewExtractor(d, nil)
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	if n := countRows(t, d, "metric_rows", ""); n != 0 {
		t.Fatalf("toggle off by default: %d metric rows appeared", n)
	}
}

// TestExtractLongCSV: rows land at result grain with dims split per the
// allowlist, captured_at anchored to the result start_ms.
func TestExtractLongCSV(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto, DimRule{Key: "device", Class: DimIdentity})
	x := NewExtractor(d, nil)
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})

	if n := countRows(t, d, "metric_rows", ""); n != 2 {
		t.Fatalf("want 2 rows, got %d", n)
	}
	var captured int64
	var unit, typ, dims, identity string
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT captured_at, unit, type, dims_json, identity_json FROM metric_rows WHERE name = 'boot_ms'`)).
		Scan(&captured, &unit, &typ, &dims, &identity); err != nil {
		t.Fatalf("row: %v", err)
	}
	// The testRun-land retry chain keeps both attempts; extraction anchors
	// to the LATEST result (same ORDER BY seq DESC rule as ingest's
	// resultIDForFile): start_ms of the seq-2 attempt.
	if captured != 1700000100000 {
		t.Fatalf("captured_at = %d, want latest result start_ms", captured)
	}
	if unit != "ms" || typ != "number" {
		t.Fatalf("unit/type = %s/%s", unit, typ)
	}
	if identity != `{"device":"SN-1"}` {
		t.Fatalf("identity_json = %s", identity)
	}
	if dims != `{"device":"SN-1"}` {
		t.Fatalf("dims_json = %s", dims)
	}
	// scalar row: dense = 0 (lives forever)
	if n := countRows(t, d, "metric_rows", "dense = 1"); n != 0 {
		t.Fatalf("long CSV rows are scalars, %d dense", n)
	}
	// summary: one per (testRun, case, metric)
	if n := countRows(t, d, "metric_run_summaries", ""); n != 2 {
		t.Fatalf("want 2 summaries, got %d", n)
	}
	var cnt int64
	var mean float64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT cnt, mean FROM metric_run_summaries WHERE name = 'boot_ms'`)).Scan(&cnt, &mean); err != nil {
		t.Fatalf("summary: %v", err)
	}
	if cnt != 1 || mean != 1234 {
		t.Fatalf("summary cnt/mean = %d/%v", cnt, mean)
	}
}

// TestExtractAllowlistGating: unknown dims are annotations only; identity
// class partitions series; breakdown class annotates.
func TestExtractAllowlistGating(t *testing.T) {
	d := testDB(t)
	// No allowlist: device is an annotation, identity empty.
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	var identity string
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT identity_json FROM metric_rows WHERE name = 'boot_ms'`)).Scan(&identity); err != nil {
		t.Fatal(err)
	}
	if identity != "{}" {
		t.Fatalf("empty allowlist must not partition: identity=%s", identity)
	}

	// breakdown class: annotated but not identity.
	setMode(t, d, ModeAuto, DimRule{Key: "device", Class: DimBreakdown})
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT identity_json FROM metric_rows WHERE name = 'boot_ms'`)).Scan(&identity); err != nil {
		t.Fatal(err)
	}
	if identity != "{}" {
		t.Fatalf("breakdown dim must not partition: identity=%s", identity)
	}
	// dims still carry the annotation.
	var dims string
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT dims_json FROM metric_rows WHERE name = 'boot_ms'`)).Scan(&dims); err != nil {
		t.Fatal(err)
	}
	if dims != `{"device":"SN-1"}` {
		t.Fatalf("annotation dims lost: %s", dims)
	}

	// identity class partitions: two devices → two series (identity_json).
	att2 := Attachment{ResultFile: "res-0.json", Name: "boot metrics", Source: "att-boot2.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,unit,device\nboot_ms,1400,ms,SN-2\n")}
	setMode(t, d, ModeAuto, DimRule{Key: "device", Class: DimIdentity})
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt(), att2})
	r := rows(t, d, `SELECT DISTINCT identity_json FROM metric_rows WHERE name = 'boot_ms' ORDER BY identity_json`)
	defer r.Close() // the helper hands the rows over; the caller closes
	var ids []string
	for r.Next() {
		if err := r.Scan(&identity); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, identity)
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	if len(ids) != 2 {
		t.Fatalf("identity dim must partition: identities=%v", ids)
	}
}

// TestExtractUnitDriftQuarantine: same series (case, name, identity),
// different unit → new rows quarantined, never silently merged.
func TestExtractUnitDriftQuarantine(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto, DimRule{Key: "device", Class: DimIdentity})
	x := NewExtractor(d, nil)
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	drifted := Attachment{ResultFile: "res-0.json", Name: "boot", Source: "att-boot-drift.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,unit,device\nboot_ms,1.2,s,SN-1\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{drifted})
	if n := countRows(t, d, "metric_rows", "quarantine = 1"); n != 1 {
		t.Fatalf("drifted row must be quarantined, got %d", n)
	}
	if n := countRows(t, d, "metric_rows", "quarantine = 0 AND name = 'boot_ms' AND unit = 'ms'"); n != 1 {
		t.Fatalf("original ms row must stay unquarantined, got %d", n)
	}
}

// TestExtractSummaryExcludesQuarantined: quarantined (unit-drifted) rows
// never merge into the forever summaries — min/max/mean/p95 stay over the
// series' canonical unit — and reverting to the canonical unit unflags
// cleanly (no re-drift against the drifted rows).
func TestExtractSummaryExcludesQuarantined(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	ms := Attachment{ResultFile: "res-0.json", Name: "ms", Source: "att-ms.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,unit\ndur,100,ms\ndur,200,ms\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{ms})
	drift := Attachment{ResultFile: "res-0.json", Name: "drift", Source: "att-drift.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,unit\ndur,900,s\ndur,1000,s\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{drift})

	if n := countRows(t, d, "metric_rows", "quarantine = 1"); n != 2 {
		t.Fatalf("drifted rows must be quarantined, got %d", n)
	}
	var cnt int64
	var minV, maxV, meanV, p95V sql.NullFloat64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT cnt, min, max, mean, p95 FROM metric_run_summaries WHERE name = 'dur'`)).
		Scan(&cnt, &minV, &maxV, &meanV, &p95V); err != nil {
		t.Fatal(err)
	}
	if cnt != 2 || !minV.Valid || minV.Float64 != 100 || maxV.Float64 != 200 ||
		meanV.Float64 != 150 || p95V.Float64 != 200 {
		t.Fatalf("summary must exclude quarantined rows: cnt=%d min=%v max=%v mean=%v p95=%v",
			cnt, minV.Float64, maxV.Float64, meanV.Float64, p95V.Float64)
	}

	// unit revert (ms -> s -> ms): rows store UNFLAGGED against the
	// canonical unit, and the summary folds them in.
	revert := Attachment{ResultFile: "res-0.json", Name: "revert", Source: "att-revert.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,unit\ndur,300,ms\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{revert})
	if n := countRows(t, d, "metric_rows", "quarantine = 1 AND unit = 'ms'"); n != 0 {
		t.Fatalf("canonical-unit rows must never quarantine, got %d", n)
	}
	if n := countRows(t, d, "metric_rows", "quarantine = 0 AND name = 'dur'"); n != 3 {
		t.Fatalf("want 3 canonical rows, got %d", n)
	}
	var cnt2 int64
	var mean2 float64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT cnt, mean FROM metric_run_summaries WHERE name = 'dur'`)).Scan(&cnt2, &mean2); err != nil {
		t.Fatal(err)
	}
	if cnt2 != 3 || mean2 != 200 {
		t.Fatalf("post-revert summary cnt/mean = %d/%v, want 3/200", cnt2, mean2)
	}
}

// TestExtractAnchorDeterministic: the fallback anchor for timestamp-less
// results is the EARLIEST positive start_ms of the batch (a deterministic
// min, never map-iteration order) — replays converge on identical
// captured_at and row ids.
func TestExtractAnchorDeterministic(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	seed := []string{
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, start_ms, created_at)
		 VALUES (abs(random()), 'ra', 'l1', 'p1', 'c1', 'late.json', 5, 'passed', 1700000900000, 1000)`,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, start_ms, created_at)
		 VALUES (abs(random()), 'rb', 'l1', 'p1', 'c1', 'early.json', 6, 'passed', 1700000500000, 1000)`,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, start_ms, created_at)
		 VALUES (abs(random()), 'rc', 'l1', 'p1', 'c1', 'nostamp.json', 7, 'passed', 0, 1000)`,
	}
	for _, q := range seed {
		if _, err := d.Write.ExecContext(context.Background(), q); err != nil {
			t.Fatal(err)
		}
	}
	mk := func() []Attachment {
		return []Attachment{
			{ResultFile: "late.json", Name: "late", Source: "att-late.csv",
				Mime: "text/csv", Content: []byte("metric,value\nlate_v,1\n")},
			{ResultFile: "early.json", Name: "early", Source: "att-early.csv",
				Mime: "text/csv", Content: []byte("metric,value\nearly_v,1\n")},
			{ResultFile: "nostamp.json", Name: "s", Source: "att-nostamp.csv",
				Mime: "text/csv", Content: []byte("metric,value\nanchor_v,7\n")},
		}
	}
	x.Extract(context.Background(), "p1", "l1", mk())
	var captured1 int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT captured_at FROM metric_rows WHERE name = 'anchor_v'`)).Scan(&captured1); err != nil {
		t.Fatal(err)
	}
	if captured1 != 1700000500000 {
		t.Fatalf("anchor must be the earliest positive start_ms (1700000500000), got %d", captured1)
	}
	// replay: identical anchor → identical captured_at → identical ids
	x.Extract(context.Background(), "p1", "l1", mk())
	if n := countRows(t, d, "metric_rows", ""); n != 3 {
		t.Fatalf("replay must converge, got %d rows", n)
	}
	var captured2 int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT captured_at FROM metric_rows WHERE name = 'anchor_v'`)).Scan(&captured2); err != nil {
		t.Fatal(err)
	}
	if captured1 != captured2 {
		t.Fatalf("anchor nondeterministic across replays: %d vs %d", captured1, captured2)
	}
}

// TestExtractCardinalityCap: new series beyond the cap drop-and-log; an
// existing series keeps appending.
func TestExtractCardinalityCap(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto, DimRule{Key: "idx", Class: DimIdentity})
	x := NewExtractor(d, nil)
	x.cap = 3 // small cap for the test
	mk := func(i int) Attachment {
		return Attachment{ResultFile: "res-0.json", Name: "m", Source: fmt.Sprintf("att-%d.csv", i),
			Mime:    "text/csv",
			Content: []byte(fmt.Sprintf("metric,value,idx\nm,%d,v%d\n", i, i))}
	}
	x.Extract(context.Background(), "p1", "l1", []Attachment{mk(1), mk(2), mk(3)}) // 3 series admitted
	if n := countRows(t, d, "metric_rows", ""); n != 3 {
		t.Fatalf("want 3 admitted rows, got %d", n)
	}
	x.Extract(context.Background(), "p1", "l1", []Attachment{mk(4)}) // 4th series: cap
	if n := countRows(t, d, "metric_rows", "name = 'm' AND identity_json LIKE '%v4%'"); n != 0 {
		t.Fatalf("series beyond cap must drop, got %d", n)
	}
	if n := countRows(t, d, "metric_rows", ""); n != 3 {
		t.Fatalf("cap must not admit a 4th series, got %d", n)
	}
	// existing series appends regardless of budget.
	appendAtt := Attachment{ResultFile: "res-0.json", Name: "more", Source: "att-1b.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,idx\nm,99,v1\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{appendAtt})
	if n := countRows(t, d, "metric_rows", "identity_json LIKE '%v1%'"); n != 2 {
		t.Fatalf("existing series must append past the cap, got %d", n)
	}
}

// TestExtractCardinalityCapExcludesRequirementSnapshots: requirement
// coverage snapshot rows (written straight to metric_rows by ingest's
// SnapshotRequirementCoverage, bypassing admission) must NOT consume the
// cardinality budget — a project with many requirements must still admit
// real metric series (snapshots are bounded by the requirements table,
// not by user data). The cap itself stays enforced for real series.
func TestExtractCardinalityCapExcludesRequirementSnapshots(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto, DimRule{Key: "idx", Class: DimIdentity})
	x := NewExtractor(d, nil)
	x.cap = 2
	// Snapshot rows exactly as SnapshotRequirementCoverage writes them
	// (post the explicit scope fix): run scope, identity
	// {"requirement":…} — five requirements > cap. All values static:
	// the insert is parameterized throughout.
	snapshots := []struct{ id, identity string }{
		{"reqcov:l1:r0", `{"requirement":"R0"}`},
		{"reqcov:l1:r1", `{"requirement":"R1"}`},
		{"reqcov:l1:r2", `{"requirement":"R2"}`},
		{"reqcov:l1:r3", `{"requirement":"R3"}`},
		{"reqcov:l1:r4", `{"requirement":"R4"}`},
	}
	for _, s := range snapshots {
		if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`
			INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
				name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at, scope, stop_at)
			VALUES (abs(random()), ?, 'p1', 'l1', '', '', '', 'requirement_coverage_pct', '%', 'number', 100, '', 1, ?, ?, 0, 0, 1, 'run', 0)`),
			s.id, s.identity, s.identity); err != nil {
			t.Fatal(err)
		}
	}
	mk := func(i int) Attachment {
		return Attachment{ResultFile: "res-0.json", Name: "m", Source: fmt.Sprintf("att-%d.csv", i),
			Mime:    "text/csv",
			Content: []byte(fmt.Sprintf("metric,value,idx\nm,%d,v%d\n", i, i))}
	}
	// Snapshots at 5 > cap 2: real series still admit beside them.
	x.Extract(context.Background(), "p1", "l1", []Attachment{mk(1), mk(2)})
	if n := countRows(t, d, "metric_rows", "name = 'm'"); n != 2 {
		t.Fatalf("real series must be admitted beside snapshot rows, got %d", n)
	}
	// A genuinely new real series still drops at the cap.
	x.Extract(context.Background(), "p1", "l1", []Attachment{mk(3)})
	if n := countRows(t, d, "metric_rows", "identity_json LIKE '%v3%'"); n != 0 {
		t.Fatalf("cap must still bind real series, got %d", n)
	}
}

// TestExtractIdempotent: re-running the same attachment converges (no
// duplicate rows, same ids, same summaries).
func TestExtractIdempotent(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	if n := countRows(t, d, "metric_rows", ""); n != 2 {
		t.Fatalf("idempotent re-extract: %d rows (want 2)", n)
	}
	if n := countRows(t, d, "metric_run_summaries", ""); n != 2 {
		t.Fatalf("idempotent re-extract: %d summaries (want 2)", n)
	}
}

// TestExtractOrphanSweepReplacementConverges: a replaced file re-lands
// on the SAME deterministic result id (ingest's resultIDFor) — the
// per-(result, attachment) delete supersedes its scalars and the fresh
// rows anchor to the replacement's start_ms.
func TestExtractOrphanSweepReplacementConverges(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	// simulate a replaced file: the old attempts die, the replacement
	// re-lands on the same deterministic id (extraction anchored to r2)
	// with a new seq + start_ms
	if _, err := d.Write.ExecContext(context.Background(),
		`DELETE FROM test_results WHERE filename = 'res-0.json'`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, start_ms, created_at)
		 VALUES (abs(random()), 'r2', 'l1', 'p1', 'c1', 'res-0.json', 3, 'passed', 1700000200000, 1000)`); err != nil {
		t.Fatal(err)
	}
	x.Extract(context.Background(), "p1", "l1", []Attachment{longCSVAtt()})
	if n := countRows(t, d, "metric_rows", ""); n != 2 {
		t.Fatalf("replacement convergence: %d rows (want 2 fresh)", n)
	}
	var captured int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT MIN(captured_at) FROM metric_rows WHERE name = 'boot_ms'`)).Scan(&captured); err != nil {
		t.Fatal(err)
	}
	if captured != 1700000200000 {
		t.Fatalf("stale scalars survived the replacement: captured_at %d", captured)
	}
}

// TestExtractOrphanSweepSurvivesPurge: when a result row is purged by
// retention/quota (NOT replaced), its scalar rows are forever history and
// must SURVIVE the next extraction pass; only dense rows sweep (they die
// with their result/blob). Spec 03: history outlives attachments.
func TestExtractOrphanSweepSurvivesPurge(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	// one attachment carrying both postures: a scalar row (no t value)
	// and a dense row (t set — long-CSV series sample)
	mixed := Attachment{ResultFile: "res-0.json", Name: "mixed", Source: "att-mixed.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value,unit,t\nboot_ms,1234,ms,\nsoc_temp,41.5,C,1.5\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{mixed})
	if n := countRows(t, d, "metric_rows", ""); n != 2 {
		t.Fatalf("want 2 rows (1 scalar + 1 dense), got %d", n)
	}
	if n := countRows(t, d, "metric_rows", "name = 'soc_temp' AND dense = 1"); n != 1 {
		t.Fatalf("long-CSV row with t must be dense, got %d", n)
	}
	// quota/retention purge: the result rows die; a fresh file lands on
	// the same testRun carrying its own metrics
	if _, err := d.Write.ExecContext(context.Background(),
		`DELETE FROM test_results WHERE testrun_id = 'l1'`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(context.Background(),
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, start_ms, created_at)
		 VALUES (abs(random()), 'r3', 'l1', 'p1', 'c1', 'res-1.json', 1, 'passed', 1700000300000, 1000)`); err != nil {
		t.Fatal(err)
	}
	fresh := Attachment{ResultFile: "res-1.json", Name: "fresh", Source: "att-heap.csv",
		Mime:    "text/csv",
		Content: []byte("metric,value\nheap_mb,10\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{fresh})

	// the purged result's scalar SURVIVES…
	if n := countRows(t, d, "metric_rows", "name = 'boot_ms'"); n != 1 {
		t.Fatalf("purged result's scalar must survive, got %d rows", n)
	}
	// …its dense row sweeps with the dead result…
	if n := countRows(t, d, "metric_rows", "name = 'soc_temp'"); n != 0 {
		t.Fatalf("purged result's dense row must sweep, got %d rows", n)
	}
	// …and the fresh upload lands.
	if n := countRows(t, d, "metric_rows", "name = 'heap_mb'"); n != 1 {
		t.Fatalf("fresh metrics must land, got %d rows", n)
	}
	// summaries keep the trend: every summary survives (forever by
	// design), including the dense one's after its rows pruned.
	if n := countRows(t, d, "metric_run_summaries", ""); n != 3 {
		t.Fatalf("want 3 summaries (boot_ms, soc_temp, heap_mb), got %d", n)
	}
}

// TestExtractWideCSVTimeOffset: t offsets anchor to the result start.
func TestExtractWideCSVTimeOffset(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeStrict)
	x := NewExtractor(d, nil)
	att := Attachment{ResultFile: "res-0.json", Name: "battery", Source: "att-batt.csv",
		Mime:    MIMEWideCSV,
		Content: []byte("t,battery_v\n0,3.9\n0.5,3.88\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{att})
	if n := countRows(t, d, "metric_rows", ""); n != 2 {
		t.Fatalf("want 2 dense rows, got %d", n)
	}
	if n := countRows(t, d, "metric_rows", "dense = 1"); n != 2 {
		t.Fatalf("wide CSV rows must be dense")
	}
	r := rows(t, d, `SELECT captured_at FROM metric_rows ORDER BY captured_at`)
	defer r.Close() // the helper hands the rows over; the caller closes
	var ts []int64
	for r.Next() {
		var v int64
		if err := r.Scan(&v); err != nil {
			t.Fatal(err)
		}
		ts = append(ts, v)
	}
	if err := r.Err(); err != nil {
		t.Fatal(err)
	}
	if len(ts) != 2 || ts[0] != 1700000100000 || ts[1] != 1700000100500 {
		t.Fatalf("captured_at offsets wrong: %v", ts)
	}
}

// TestExtractStrictModeGating: strict extracts declared carriers only.
func TestExtractStrictModeGating(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeStrict)
	x := NewExtractor(d, nil)
	// undeclared JSON envelope with exact shape: NOT extracted in strict.
	jsonAtt := Attachment{ResultFile: "res-0.json", Name: "j", Source: "att.json",
		Mime:    "application/json",
		Content: []byte(`{"metric":"boot_ms","value":900,"unit":"ms"}`)}
	x.Extract(context.Background(), "p1", "l1", []Attachment{jsonAtt})
	if n := countRows(t, d, "metric_rows", ""); n != 0 {
		t.Fatalf("strict must not auto-shape JSON, got %d rows", n)
	}
	// declared JSON envelope: extracted even in strict.
	jsonAtt.Mime = MIMEJSON
	x.Extract(context.Background(), "p1", "l1", []Attachment{jsonAtt})
	if n := countRows(t, d, "metric_rows", ""); n != 1 {
		t.Fatalf("declared JSON must extract in strict, got %d rows", n)
	}
}

// TestExtractMalformedNeverFails: a declared carrier that fails to parse is
// skipped whole (best-effort contract), the healthy attachment still lands.
func TestExtractMalformedNeverFails(t *testing.T) {
	d := testDB(t)
	setMode(t, d, ModeAuto)
	x := NewExtractor(d, nil)
	bad := Attachment{ResultFile: "res-0.json", Name: "bad", Source: "att-bad.csv",
		Mime: MIMEWideCSV, Content: []byte("x,y\n1,2\n")}
	x.Extract(context.Background(), "p1", "l1", []Attachment{bad, longCSVAtt()})
	if n := countRows(t, d, "metric_rows", ""); n != 2 {
		t.Fatalf("healthy attachment must still land, got %d rows", n)
	}
}
