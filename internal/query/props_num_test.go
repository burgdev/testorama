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
	"strconv"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// bootPropStack boots one SQLite DB shared by the ingest writer and the
// query reader — the properties ride the REAL write seam
// (environment.properties in a results batch), so what the filters see
// is exactly what ingest projected. The database is a copy of the template
// the binary migrated once (openspec add-db-template-fixture, design 2),
// opened through db.Open with no Migrate.
func bootPropStack(t *testing.T) (*Service, *ingest.Service, *db.DB) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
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

// seedConfirmedKey registers (or confirms) one property key for
// project "props" (the typed lanes read property_keys; the static
// resolver carries no types) — same shape as the conformance matrix
// seeder, as an UPSERT because the ingest type inference may already
// have an 'inferred' row for the key.
func seedConfirmedKey(t *testing.T, d *db.DB, key, typ string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
			values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, 'props', ?, '', ?, '', 'confirmed', 1, 1, 1, 1, 1, 'props')
		ON CONFLICT (project_id, key) DO UPDATE SET type = excluded.type, status = 'confirmed'`),
		model.DefaultOrgID, key, typ); err != nil {
		t.Fatalf("seed property_key %s: %v", key, err)
	}
}

// want400 asserts the filter is refused with a 400 naming the field.
func want400(t *testing.T, s *Service, filter, field string) {
	t.Helper()
	_, aerr := s.ListTestRuns(context.Background(), model.DefaultOrgID, "props", ListOpts{Filter: filter, Limit: 5})
	if aerr == nil || aerr.Status != 400 {
		t.Fatalf("filter %q must 400, got %+v", filter, aerr)
	}
	if !strings.Contains(aerr.Message, field) {
		t.Fatalf("filter %q 400 must name the field %q: %s", filter, field, aerr.Message)
	}
}

// TestRegistryNumericFieldEquality (fable B3R2-02, FABLE-DECIDED): the
// field registry declares build_order numeric (prop build.order), and
// "confirmed" in the B3-01 ruling covers registry-declared numerics —
// build_order keeps NUMERIC comparison on EVERY operator: ==42
// matches the runs storing "42.0" and "05"-shaped text through the
// write-time projection, and junk literals are a 400 naming the field
// (build_order=gt=abc must not fall back to a lexical comparison).
// The untyped ruling stands for UNCONFIRMED keys: build==42 stays
// exact string comparison.
func TestRegistryNumericFieldEquality(t *testing.T) {
	s, ing, _ := bootPropStack(t)
	for i, v := range []string{"42.0", "42", "7", "05"} {
		uploadPropRun(t, ing, fmt.Sprintf("ci#bo%d", i), "build.order", v)
	}
	uploadPropRun(t, ing, "ci#bo-untyped", "build", "42.0")

	got := filterPropValues(t, s, "build_order==42", "build.order")
	wantValues(t, got, "42.0", "42") // numeric equality: 42 == "42.0"
	got = filterPropValues(t, s, "build_order=in=(7,42.0)", "build.order")
	wantValues(t, got, "7", "42", "42.0") // numeric membership
	got = filterPropValues(t, s, "build_order=lt=8", "build.order")
	wantValues(t, got, "7", "05") // "05" projects to 5
	got = filterPropValues(t, s, "build_order!=7", "build.order")
	wantValues(t, got, "42.0", "42", "05")

	want400(t, s, "build_order==junk", "build_order")
	want400(t, s, "build_order=gt=abc", "build_order")
	want400(t, s, "build_order=in=(42,junk)", "build_order")

	// The untyped ruling is untouched (the contrast leg): an
	// unconfirmed key compares its stored text exactly.
	got = filterPropValues(t, s, "build==42", "build")
	wantValues(t, got)
	got = filterPropValues(t, s, "build==42.0", "build")
	wantValues(t, got, "42.0")
}

// TestNumericLiteralGrammar (fable B3R2-03): ONE grammar for writes
// and literals — the strict decimal/scientific model.PropNumValue
// grammar, finite only. strconv.ParseFloat also accepts inf/nan and
// hex-float spellings, and a NaN bound splits the dialects (SQLite
// binds NaN as NULL → no rows; Postgres float8 orders NaN above
// everything → every row). Every numeric lane — registry-declared
// (build_order) and confirmed int/float keys — refuses them with a
// 400; scientific decimal stays legal.
func TestNumericLiteralGrammar(t *testing.T) {
	s, ing, d := bootPropStack(t)
	uploadPropRun(t, ing, "ci#lit1", "build.order", "10")
	uploadPropRun(t, ing, "ci#lit2", "bo.float", "10")
	seedConfirmedKey(t, d, "bo.float", "float") // after the uploads: the FK needs project "props" to exist
	for _, lit := range []string{"inf", "+inf", "-inf", "nan", "NaN", "0x1p3", "0x10", "1e999"} {
		for _, f := range []string{"build_order", "bo.float"} {
			for _, op := range []string{"==", "=gt=", "=lt="} {
				want400(t, s, f+op+lit, f)
			}
		}
	}
	// The strict grammar still accepts scientific decimal.
	got := filterPropValues(t, s, "build_order=lt=1e3", "build.order")
	wantValues(t, got, "10")
	got = filterPropValues(t, s, "bo.float=lt=1e3", "bo.float")
	wantValues(t, got, "10")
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

// seedConfirmedDerivedKey confirms a BASE key with a derivation regex
// plus its derived group's registry row (the settings seam's shape:
// SetPropertyKey writes the parent with its regex; group rows ride the
// parent's confirmation). The project must already exist — the
// property_keys FK needs it.
func seedConfirmedDerivedKey(t *testing.T, d *db.DB, parent, pattern, group, typ string) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
			values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, 'props', ?, '', 'date', ?, 'confirmed', 0, 0, 0, 1, 1, 'props')
		ON CONFLICT(project_id, key) DO UPDATE SET regex = excluded.regex, status = 'confirmed'`),
		model.DefaultOrgID, parent, pattern); err != nil {
		t.Fatalf("seed parent key %s: %v", parent, err)
	}
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`
		INSERT INTO property_keys (org_id, project_id, key, parent_key, type, regex, status,
			values_seen, values_matching, distinct_values, first_seen_at, updated_at, updated_by)
		VALUES (?, 'props', ?, ?, ?, '', 'confirmed', 0, 0, 0, 1, 1, 'props')
		ON CONFLICT(project_id, key) DO UPDATE SET type = excluded.type, status = 'confirmed'`),
		model.DefaultOrgID, parent+"."+group, parent, typ); err != nil {
		t.Fatalf("seed derived key %s.%s: %v", parent, group, err)
	}
}

// TestDerivedDateMsBoundary (fable B3-01's third named test, delivered
// by B3R2-05): the derived date-ms projection is 8-byte — two stamps
// 30 s apart stay on OPPOSITE sides of a boundary filter. REAL
// (Postgres float4) spacing at 1.7e12 ms is 131 s, so the old column
// class fused the pair: both rows answered every side of the bound.
// The property rides the REAL ingest seam (uploadPropRun); the derived
// rows are written by maintainDerivedPropsTx at upload time.
func TestDerivedDateMsBoundary(t *testing.T) {
	s, ing, d := bootPropStack(t)
	ctx := context.Background()
	// The registry must be confirmed BEFORE the uploads: derived rows
	// materialize at write time from the confirmed parent's regex.
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('props', 'props', 1)`); err != nil {
		t.Fatal(err)
	}
	seedConfirmedDerivedKey(t, d, "deploy.at", `^(?P<stamp>\d{13})$`, "stamp", "date")
	base := int64(1700000000000) // 13-digit ms (the heartbeat shape)
	late := base + 30*1000       // 30 s past the bound
	uploadPropRun(t, ing, "ci#dmb-a", "deploy.at", strconv.FormatInt(base, 10))
	uploadPropRun(t, ing, "ci#dmb-b", "deploy.at", strconv.FormatInt(late, 10))

	got := filterPropValues(t, s, "deploy.at.stamp=lt="+strconv.FormatInt(late, 10), "deploy.at")
	wantValues(t, got, strconv.FormatInt(base, 10)) // only the early row
	got = filterPropValues(t, s, "deploy.at.stamp=ge="+strconv.FormatInt(late, 10), "deploy.at")
	wantValues(t, got, strconv.FormatInt(late, 10)) // only the late row
	// The RFC3339 literal shape rides the same ms projection.
	got = filterPropValues(t, s, "deploy.at.stamp=ge=2023-11-14T22:13:50Z", "deploy.at")
	wantValues(t, got, strconv.FormatInt(late, 10))
}

// seedRatioRuns seeds finished runs whose success ratio carries float8
// digits (fable B3R2-05): 123456789/1000000000 = 0.123456789 — REAL
// (Postgres float4) keeps ~7 significant digits and rounds it to
// 0.12345679, so an equality or boundary filter answers different rows
// per dialect. Distinct verdicts give the group lane one run per group
// (AVG over a single value is that value exactly).
func seedRatioRuns(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('ratios', 'ratios', 1)`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		id, verdict, ref  string
		passed, failed    int64
		created, finished int64
	}{
		{"run-ratio-passed", "passed", "ratio#0", 123456789, 876543211, 1, 1},
		{"run-ratio-broken", "broken", "ratio#1", 1, 2, 2, 2},
	} {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict,
				created_at, finished_at, cnt_passed, cnt_failed, cnt_total)
			VALUES (?, 'ratios', ?, 'finished', ?, ?, ?, ?, ?, ?)`),
			tc.id, tc.ref, tc.verdict, tc.created, tc.finished,
			tc.passed, tc.failed, tc.passed+tc.failed); err != nil {
			t.Fatal(err)
		}
	}
}

// TestSuccessRatioFloat8 (fable B3R2-05): success_ratio is a counter
// ratio — never property text — read through the projection lane as
// CAST(cnt_passed AS DOUBLE PRECISION)/cnt_total: float8 on BOTH
// dialects, so the equality/boundary cells and the group AVG answer the
// same rows/values everywhere. The Postgres twin is the red leg (REAL
// there is float4).
func TestSuccessRatioFloat8(t *testing.T) {
	t.Parallel()
	s := newMstTestService(t)
	seedRatioRuns(t, s)
	ctx := context.Background()
	res, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "ratios", ListOpts{Filter: "success_ratio==0.123456789", Limit: 10})
	if aerr != nil {
		t.Fatalf("success_ratio==: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "run-ratio-passed" {
		t.Fatalf("success_ratio==0.123456789 matched %d runs, want exactly run-ratio-passed", len(res.Items))
	}
	res, aerr = s.ListTestRuns(ctx, model.DefaultOrgID, "ratios", ListOpts{Filter: "success_ratio=le=0.123456789", Limit: 10})
	if aerr != nil {
		t.Fatalf("success_ratio=le=: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	if len(res.Items) != 1 || res.Items[0].ID != "run-ratio-passed" {
		t.Fatalf("success_ratio=le=0.123456789 matched %d runs, want exactly run-ratio-passed (the boundary is inclusive)", len(res.Items))
	}
	// The group lane (the AVG cast in service.go): one finished run per
	// group averages to the ratio itself, exactly.
	g, aerr := s.ListTestRuns(ctx, model.DefaultOrgID, "ratios", ListOpts{GroupBy: "verdict", Limit: 10})
	if aerr != nil {
		t.Fatalf("group_by=verdict: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	for _, grp := range g.Groups {
		if grp.Group["verdict"] != "passed" {
			continue
		}
		if grp.SuccessRatio != 0.123456789 {
			t.Fatalf("group success_ratio = %.17g, want exactly 0.123456789 (float8 digits, never float4)", grp.SuccessRatio)
		}
	}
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
