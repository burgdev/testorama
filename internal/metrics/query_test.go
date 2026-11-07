package metrics

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// seedSeries inserts n rows for one metric directly at row grain (query
// layer isolation — extraction is covered in extract_test.go), captured
// 1000ms apart, alternating a device dim between SN-1 and SN-2.
func seedSeries(t *testing.T, d *db.DB, name string, n int) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		device := "SN-1"
		if i%2 == 1 {
			device = "SN-2"
		}
		q := `INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
			name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at)
			VALUES (abs(random()), ?, 'p1', 'l1', 'r1', 'c1', 'a.csv', ?, '', 'number', ?, '', ?, ?, '{}', 0, 0, 1)`
		id := fmt.Sprintf("q-%s-%d", name, i)
		dims := fmt.Sprintf(`{"device":%q}`, device)
		// Static literal query; every varying value (id, name, value,
		// captured_at, dims_json) is a bound ? parameter — Rebind only
		// rewrites placeholders for the dialect.
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q),
			id, name, float64(i), int64(1700000000000+i*1000), dims); err != nil {
			t.Fatalf("seed %s[%d]: %v", name, i, err)
		}
	}
}

// TestSeriesDimsFilterBeyondLimit: dims filters apply in the SQL, BEFORE
// the limit — matches beyond the limit-fetched window are found and Total
// counts every matching row, not just the first limit+1 fetched. (A Go
// post-filter would fetch the first limit+1 rows, keep the matching
// subset, and silently miss the rest.)
func TestSeriesDimsFilterBeyondLimit(t *testing.T) {
	d := testDB(t)
	seedSeries(t, d, "dur", 12) // SN-1 at even offsets, SN-2 at odd
	s := NewQueryService(d)
	res, err := s.Series(context.Background(), "p1", SeriesOpts{
		Name: "dur", Dims: map[string]string{"device": "SN-2"}, Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	// 6 SN-2 rows exist. The post-limit Go filter of the old code fetched
	// the first limit+1 = 6 rows (mixed devices), kept 3 of them, and
	// reported Total = 3 with the later SN-2 matches invisible.
	if res.Total != 6 {
		t.Fatalf("Total = %d, want 6 (every SN-2 row, not the fetched-window subset)", res.Total)
	}
	if len(res.Series) != 1 || len(res.Series[0].Points) != 5 {
		t.Fatalf("series = %+v, want 1 group with 5 points (the limit)", res.Series)
	}
	for _, p := range res.Series[0].Points {
		if p.Dims["device"] != "SN-2" {
			t.Fatalf("non-matching point returned: %+v", p)
		}
	}
}

// TestSeriesDimsFilterRequiresKey: a dims filter matches points that CARRY
// the key with exactly that value; a missing key never matches — not even
// against an empty-string filter (SQL NULL semantics, pinned here).
func TestSeriesDimsFilterRequiresKey(t *testing.T) {
	d := testDB(t)
	seedSeries(t, d, "dur", 4) // every row carries device, none carries nosuch
	s := NewQueryService(d)
	res, err := s.Series(context.Background(), "p1", SeriesOpts{
		Name: "dur", Dims: map[string]string{"nosuch": ""}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 0 || len(res.Series) != 1 || len(res.Series[0].Points) != 0 {
		t.Fatalf("missing dim key must never match, got total=%d series=%v", res.Total, res.Series)
	}
}

// TestSeriesDimsFilterExactValues: multi-key dims filter ANDs exactly;
// empty-value keys match only points carrying the key with an empty value.
func TestSeriesDimsFilterExactValues(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	ins := func(id, name, dims string, captured int64) {
		t.Helper()
		q := d.Rebind(`INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
			name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at)
			VALUES (abs(random()), ?, 'p1', 'l1', 'r1', 'c1', 'a.csv', ?, '', 'number', 1, '', ?, ?, '{}', 0, 0, 1)`)
		if _, err := d.Write.ExecContext(ctx, q, id, name, captured, dims); err != nil {
			t.Fatalf("seed %s: %v", id, err)
		}
	}
	ins("m-a", "mem", `{"device":"SN-1","pool":"cache"}`, 1700000000000)
	ins("m-b", "mem", `{"device":"SN-1","pool":"heap"}`, 1700000001000)
	ins("m-c", "mem", `{"device":"SN-2","pool":"cache"}`, 1700000002000)
	ins("m-d", "mem", `{"device":"SN-1"}`, 1700000003000) // no pool key
	s := NewQueryService(d)

	res, err := s.Series(ctx, "p1", SeriesOpts{Name: "mem",
		Dims: map[string]string{"device": "SN-1", "pool": "cache"}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 || len(res.Series[0].Points) != 1 ||
		res.Series[0].Points[0].CapturedAt != 1700000000000 {
		t.Fatalf("ANDed dims filter: %+v", res)
	}

	// empty value: matches only a point carrying the key WITH an empty
	// value — m-d lacks the key entirely, m-b carries pool="heap"
	res, err = s.Series(ctx, "p1", SeriesOpts{Name: "mem",
		Dims: map[string]string{"pool": ""}})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 0 {
		t.Fatalf("empty-value dims must match only present-and-empty keys, got %d", res.Total)
	}
}

// TestVisibilityGate (add-user-management slice 3, review fix): a
// boundary viewer sees only their runs' metric rows — the registry
// counts, the series points AND run summaries, the chart's shape (an
// invisible-only metric 404s like a missing one), and run-level deltas
// never resolve an invisible previous run.
func TestVisibilityGate(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	// testDB already seeds l1 (live); add l2 as the invisible twin.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES ('l2', 'p1', 'finished', 2000)`)); err != nil {
		t.Fatalf("seed run l2: %v", err)
	}
	seedSeries(t, d, "dur", 4) // all rows on l1
	seedSeriesOn(t, d, "dur", 2, "l2")
	seedSeriesOn(t, d, "secret", 2, "l2") // lives ONLY in the invisible run
	s := NewQueryService(d)
	s.StandingFilter = func(context.Context, string) (string, []any, error) {
		return "(l.id = ?)", []any{"l1"}, nil
	}
	// Registry: dur present (4 points), secret absent.
	reg, err := s.Registry(ctx, "p1")
	if err != nil {
		t.Fatal(err)
	}
	if len(reg) != 1 || reg[0].Name != "dur" || reg[0].Points != 4 {
		t.Fatalf("gated registry: %+v", reg)
	}
	// Series: only l1's points and run summaries.
	res, err := s.Series(ctx, "p1", SeriesOpts{Name: "dur"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 4 {
		t.Fatalf("gated series total: %d", res.Total)
	}
	for _, r := range res.Runs {
		if r.TestRunID != "l1" {
			t.Fatalf("invisible run summary leaked: %+v", r)
		}
	}
	// Chart: the invisible-only metric is a 404 (ok=false).
	if _, ok, err := s.Chart(ctx, "p1", "secret"); err != nil || ok {
		t.Fatalf("invisible-only chart: ok=%v err=%v", ok, err)
	}
	if _, ok, err := s.Chart(ctx, "p1", "dur"); err != nil || !ok {
		t.Fatalf("visible chart: ok=%v err=%v", ok, err)
	}
	// Run-level deltas: the previous run carrying the key is invisible →
	// no delta resolves it (PreviousRunID empty).
	rms, err := s.RunMetrics(ctx, "p1", "l1")
	if err != nil {
		t.Fatal(err)
	}
	for _, rm := range rms {
		if rm.PreviousRunID == "l2" || rm.PreviousRunID != "" {
			t.Fatalf("previous run leaked into the delta: %+v", rm)
		}
	}
	// Fail-closed: a resolution error refuses the read.
	s.StandingFilter = func(context.Context, string) (string, []any, error) {
		return "", nil, errors.New("auth store down")
	}
	if _, err := s.Registry(ctx, "p1"); !errors.Is(err, ErrVisibilityUnavailable) {
		t.Fatalf("resolution failure must fail closed: %v", err)
	}
}

// seedSeriesOn seeds n rows for one metric on ONE named run (the
// visibility gate's fixture — points and summaries keyed by run).
func seedSeriesOn(t *testing.T, d *db.DB, name string, n int, run string) {
	t.Helper()
	ctx := context.Background()
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("q-%s-%s-%d", name, run, i)
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
			name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at)
			VALUES (abs(random()), ?, 'p1', ?, 'r1', 'c1', 'a.csv', ?, '', 'number', ?, '', ?, '{}', '{}', 0, 0, 1)`),
			id, run, name, float64(i), int64(1700000000000+i*1000)); err != nil {
			t.Fatalf("seed %s[%d] on %s: %v", name, i, run, err)
		}
	}
	// One run-scope summary per (run, name) — the UNIQUE key.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO metric_run_summaries (id, project_id, testrun_id, case_id, name, unit, identity_json,
		cnt, min, max, mean, p95, first_at, last_at, updated_at)
		VALUES (?, 'p1', ?, 'c1', ?, '', '{}', ?, ?, ?, ?, ?, ?, ?, 1)`),
		"sum-"+name+"-"+run, run, name, n, 0.0, float64(n), float64(n)/2, float64(n), 1700000000000, 1700000001000); err != nil {
		t.Fatalf("seed summary %s/%s: %v", name, run, err)
	}
}
