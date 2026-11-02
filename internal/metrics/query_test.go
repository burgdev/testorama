package metrics

import (
	"context"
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
		q := `INSERT INTO metric_rows (id, project_id, testrun_id, result_id, case_id, attachment,
			name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at)
			VALUES (?, 'p1', 'l1', 'r1', 'c1', 'a.csv', ?, '', 'number', ?, '', ?, ?, '{}', 0, 0, 1)`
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
		q := d.Rebind(`INSERT INTO metric_rows (id, project_id, testrun_id, result_id, case_id, attachment,
			name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at)
			VALUES (?, 'p1', 'l1', 'r1', 'c1', 'a.csv', ?, '', 'number', 1, '', ?, ?, '{}', 0, 0, 1)`)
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
