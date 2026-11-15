// B3-01 (fable Block 3): numeric property filters read a WRITE-TIME
// DOUBLE PRECISION projection, not a query-time CAST. The red tests seed
// real property values through the ingest seam and pin the ruling:
//
//   - junk text under an ordering operator: SQLite must not silently
//     coerce it to 0 (wrong rows), Postgres must not 500 (22P02);
//   - untyped property equality (==, !=, =in=, =out=) is EXACT STRING
//     comparison — build==42 no longer matches 42.0 (the ruling);
//   - only =gt= =ge= =lt= =le= with a numeric literal use the numeric
//     projection;
//   - big integers stay distinguishable (float4 on Postgres collided at
//     2^24; the projection is 8-byte on both dialects).
package query

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// bootPropStack boots one SQLite DB shared by the ingest writer and the
// query reader — the properties ride the REAL write seam
// (environment.properties in a results batch), so what the filters see
// is exactly what ingest projected.
func bootPropStack(t *testing.T) (*Service, *ingest.Service, *db.DB) {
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
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	ing := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	return NewService(d, ExportOptions{}), ing, d
}

// uploadPropRun lands one run whose property `key` holds `value`
// (through environment.properties, source=file).
func uploadPropRun(t *testing.T, ing *ingest.Service, ref, key, value string) {
	t.Helper()
	files := []ingest.FileInput{{
		Name:    "result.json",
		Content: []byte(fmt.Sprintf(`{"historyId":"hist-%s","name":"case %s","fullName":"Suite.case %s","status":"passed"}`, ref, ref, ref)),
	}, {
		Name:    "environment.properties",
		Content: []byte(key + "=" + value + "\n"),
	}}
	if _, aerr := ing.IngestBatch(context.Background(), model.DefaultOrgID, ingest.BatchRequest{
		Project: "props", ExternalRef: ref, Files: files,
	}); aerr != nil {
		t.Fatalf("IngestBatch(%s): %d %s (%s)", ref, aerr.Status, aerr.Message, aerr.Code)
	}
}

// filterPropValues lists runs matching filter and returns each run's
// stored value for key (the run→value map the assertions read).
func filterPropValues(t *testing.T, s *Service, filter, key string) map[string]string {
	t.Helper()
	res, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "props", ListOpts{Filter: filter, Limit: 100})
	if aerr != nil {
		t.Fatalf("ListTestRuns(filter=%q): %d %s (%s) — junk text under an ordering operator must never 500", filter, aerr.Status, aerr.Message, aerr.Code)
	}
	out := map[string]string{}
	for _, it := range res.Items {
		var v string
		if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
			`SELECT value FROM testrun_properties WHERE testrun_id = ? AND key = ?`), it.ID, key).Scan(&v); err != nil {
			t.Fatalf("prop read %s: %v", it.ID, err)
		}
		out[v] = it.ID
	}
	return out
}

func wantValues(t *testing.T, got map[string]string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d runs (%v), want exactly %v", len(got), got, want)
	}
	for _, w := range want {
		if _, ok := got[w]; !ok {
			t.Fatalf("value %q missing from result set %v", w, got)
		}
	}
}

// TestPropertyNumericOrderJunkText: one key holding 10, abc, 12abc, 1e5,
// 1234e56 and 3 — the ordering operators return EXACTLY the numeric
// rows. Red today on SQLite: CAST('abc' AS REAL) = 0 silently matches
// =lt=, CAST('12abc' AS REAL) = 12 silently matches =gt=.
func TestPropertyNumericOrderJunkText(t *testing.T) {
	s, ing, _ := bootPropStack(t)
	for i, v := range []string{"10", "abc", "12abc", "1e5", "1234e56", "3"} {
		uploadPropRun(t, ing, fmt.Sprintf("ci#junk%d", i), "retries", v)
	}
	got := filterPropValues(t, s, "retries=lt=5", "retries")
	wantValues(t, got, "3") // abc ('' coerced to 0) must NOT match
	got = filterPropValues(t, s, "retries=gt=5", "retries")
	wantValues(t, got, "10", "1e5", "1234e56") // 12abc must NOT match
}

// TestPropertyEqualityStaysString: the ruling — untyped property
// equality is exact string comparison. build==42 matches the run whose
// stored text is "42", never "42.0" (the confirmed registry, not the
// literal's shape, drives numeric comparison).
func TestPropertyEqualityStaysString(t *testing.T) {
	s, ing, _ := bootPropStack(t)
	for i, v := range []string{"42", "42.0"} {
		uploadPropRun(t, ing, fmt.Sprintf("ci#eq%d", i), "build", v)
	}
	got := filterPropValues(t, s, "build==42", "build")
	wantValues(t, got, "42")
	got = filterPropValues(t, s, "build=in=(42)", "build")
	wantValues(t, got, "42")
	got = filterPropValues(t, s, "build!=42", "build")
	wantValues(t, got, "42.0")
}

// TestPropertyBigIntPrecision: integers above 2^24 stay distinguishable.
// Postgres compared them at float4 (REAL) before — 1500000001 and
// 1500000002 collided; the projection is 8-byte on both dialects.
func TestPropertyBigIntPrecision(t *testing.T) {
	s, ing, _ := bootPropStack(t)
	uploadPropRun(t, ing, "ci#big1", "pipeline", "1500000001")
	uploadPropRun(t, ing, "ci#big2", "pipeline", "1500000002")
	got := filterPropValues(t, s, "pipeline=ge=1500000002", "pipeline")
	wantValues(t, got, "1500000002")
	got = filterPropValues(t, s, "pipeline=lt=1500000002", "pipeline")
	wantValues(t, got, "1500000001")
}

// TestIngestMaintainsNumProjection: the WRITE seam maintains the
// projection — a strict decimal grammar (finite only; no inf/nan/hex),
// junk text stores NULL, never a coerced 0.
func TestIngestMaintainsNumProjection(t *testing.T) {
	_, ing, d := bootPropStack(t)
	for i, v := range []string{"3", "abc", "12abc", "2.5", "1e3", "inf", "0x10", "-7"} {
		uploadPropRun(t, ing, fmt.Sprintf("ci#proj%d", i), "retries", v)
	}
	ctx := context.Background()
	for _, c := range []struct {
		value string
		want  any // nil = NULL
	}{
		{"3", float64(3)},
		{"abc", nil},
		{"12abc", nil},
		{"2.5", 2.5},
		{"1e3", float64(1000)},
		{"inf", nil},
		{"0x10", nil},
		{"-7", float64(-7)},
	} {
		var num any
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT num_value FROM testrun_properties WHERE key = 'retries' AND value = ?`), c.value).Scan(&num); err != nil {
			t.Fatalf("num_value read for %q: %v", c.value, err)
		}
		if num == nil && c.want != nil || num != nil && c.want == nil {
			t.Fatalf("num_value(%q) = %v, want %v", c.value, num, c.want)
		}
		if num != nil && num.(float64) != c.want.(float64) {
			t.Fatalf("num_value(%q) = %v, want %v", c.value, num, c.want)
		}
	}
}
