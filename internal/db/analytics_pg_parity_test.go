// analytics_pg_parity_test.go — fix-analytics-rollup-postgres, P1: the
// dialect-parity pin for RollupProjectDay (design 4). The defect (the
// owner's Dec 21 report): with NO promoted key the GROUP BY carried the
// bare ” promotedValue literal — SQLSTATE 42601 on Postgres, green on
// SQLite. The pin rolls the SAME world on both dialects and holds the
// Postgres rows identical to the SQLite rows: the no-key slice (the
// defect's own path), the with-key slice (the value dimension intact,
// the ” value bucket included). This file REPLACES the spec lane's
// reproduction (analytics_pg_repro_test.go): the red it proved is now
// the pin's own red on the defect tree. Mutants (design 4, named):
// M1 the bare ” restored as a grouping term — this leg reds on
// Postgres ALONE (a constant is a lawful, grouping-inert grouping term
// on SQLite); M2 the bind order drifts — the with-key leg reds on BOTH
// dialects; M3 the conditional inverted — the with-key leg reds on both
// (Postgres 42803, SQLite bucket collapse). The only sanctioned skip is
// the tree's docker/Postgres unavailable vocabulary — the leg NEVER
// skips on the dialect (the CI guard turns even a docker-outage skip
// red).
package db

import (
	"context"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// startPGAn starts the parity leg's Postgres (the tree's startPG
// pattern: postgres:17-alpine through testcontainers, migrate, close at
// the end).
func startPGAn(t *testing.T) *DB {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — analytics PG parity skipped (SQLite suite covers semantics): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

// anDialectOf names a leg's dialect in failure messages.
func anDialectOf(d *DB) string {
	if d.Dialect == DialectPostgres {
		return "postgres"
	}
	return "sqlite"
}

// anParityWorld seeds the SAME world on either dialect: two days, three
// visible runs plus one hidden run on day one (hidden: never counted;
// run5 shares run1's milestone with a DIFFERENT promoted value — the
// value dimension must split the milestone bucket), one run on day two,
// and component properties (source api on run1, ci on run2, file on
// run5, none on run4 — the ” value bucket under the key).
func anParityWorld(t *testing.T, d *DB) {
	t.Helper()
	anProject(t, d, "p1")
	anMilestone(t, d, "p1", "mst_a", "open")
	anRun(t, d, "p1", "run1", 1000, 9000, "mst_a", false, "passed")
	setProp(t, d, "run1", "component", "api", "api")
	anRun(t, d, "p1", "run2", 1100, 9100, "", false, "violated")
	setProp(t, d, "run2", "component", "web", "ci")
	anRun(t, d, "p1", "run3", 1200, 9200, "mst_a", true, "passed") // hidden: never counted
	anRun(t, d, "p1", "run5", 1300, 9300, "mst_a", false, "")
	setProp(t, d, "run5", "component", "web", "file")
	anRun(t, d, "p1", "run4", 86401000, 86409000, "", false, "")
}

// anBucketSkeleton reads the day/milestone/key/value bucket keys with
// their run counts, ordered — the surface the mutants move.
func anBucketSkeleton(t *testing.T, d *DB) []string {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(), d.Rebind(`
		SELECT bucket_day, milestone_id, promoted_key, promoted_value, cnt_runs
		FROM analytics_daily
		ORDER BY bucket_day, milestone_id, promoted_key, promoted_value`))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var day, mst, key, value string
		var runs int64
		if err := rows.Scan(&day, &mst, &key, &value, &runs); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s|%s|%s|%s|runs=%d", day, mst, key, value, runs))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// anCanonicalRows reads every analytics_daily row's buckets AND
// counters as canonical lines (created_at/updated_at stamps aside —
// they are the caller's now, not the world) — the identical-rows pin.
func anCanonicalRows(t *testing.T, d *DB) []string {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(), d.Rebind(`
		SELECT bucket_day, milestone_id, promoted_key, promoted_value,
		       cnt_runs, cnt_runs_failed, cnt_passed, cnt_failed, cnt_broken, cnt_skipped,
		       cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails,
		       duration_ms, cnt_gate_runs, cnt_gate_passed
		FROM analytics_daily
		ORDER BY bucket_day, milestone_id, promoted_key, promoted_value`))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var day, mst, key, value string
		var runs, runsFailed, passed, failed, broken, skipped, unknown, total int64
		var flaky, known, newFails, dur, gateRuns, gatePassed int64
		if err := rows.Scan(&day, &mst, &key, &value,
			&runs, &runsFailed, &passed, &failed, &broken, &skipped,
			&unknown, &total, &flaky, &known, &newFails, &dur, &gateRuns, &gatePassed); err != nil {
			t.Fatal(err)
		}
		out = append(out, fmt.Sprintf("%s|%s|%s|%s|runs=%d runsFailed=%d passed=%d failed=%d broken=%d skipped=%d unknown=%d total=%d flaky=%d known=%d new=%d dur=%d gates=%d/%d",
			day, mst, key, value, runs, runsFailed, passed, failed, broken, skipped,
			unknown, total, flaky, known, newFails, dur, gateRuns, gatePassed))
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// TestRollupParityNoPromotedKey — P1's no-key half: the day slice rolls
// green on BOTH dialects (the owner's 42601 lived here), every bucket
// exactly the world's, and the Postgres rows IDENTICAL to the SQLite
// rows. M1 (the bare ” restored) reds this leg on Postgres alone. The
// skeleton compare is Errorf'd per dialect BEFORE the other dialect's
// roll can fatal — one mutant run reports every dialect's face.
func TestRollupParityNoPromotedKey(t *testing.T) {
	ctx := context.Background()
	sq := newAnalyticsTestDB(t)
	anParityWorld(t, sq)
	pg := startPGAn(t)
	anParityWorld(t, pg)
	// The world's buckets (the '' milestone bucket sorts first on both
	// dialects): run2 -> ('', '') on day one, run1 + run5 -> (mst_a, '');
	// the hidden run3 never counts; run4 -> ('', '') on day two.
	want := []string{
		"1970-01-01||||runs=1",
		"1970-01-01|mst_a|||runs=2",
		"1970-01-02||||runs=1",
	}
	for _, d := range []*DB{sq, pg} {
		for _, day := range []string{"1970-01-01", "1970-01-02"} {
			if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "", 10000); err != nil {
				t.Fatalf("%s: no-key rollup of %s: %v", anDialectOf(d), day, err)
			}
		}
		if got := anBucketSkeleton(t, d); !reflect.DeepEqual(got, want) {
			t.Errorf("%s bucket skeleton: got %v, want %v", anDialectOf(d), got, want)
		}
	}
	if sqRows, pgRows := anCanonicalRows(t, sq), anCanonicalRows(t, pg); !reflect.DeepEqual(sqRows, pgRows) {
		t.Errorf("no-key rows differ between dialects:\nsqlite:   %v\npostgres: %v", sqRows, pgRows)
	}
}

// TestRollupParityWithPromotedKey — P1's with-key half: the value
// dimension rolls green on BOTH dialects, the ” value bucket included,
// and the Postgres rows IDENTICAL to the SQLite rows. M2 (the bind
// order drift) and M3 (the conditional inverted) red this leg on both
// dialects — run5 sharing run1's milestone with a DIFFERENT value makes
// the value-dimension collapse visible on SQLite, not only on
// Postgres's SQLSTATE 42803.
func TestRollupParityWithPromotedKey(t *testing.T) {
	ctx := context.Background()
	sq := newAnalyticsTestDB(t)
	anParityWorld(t, sq)
	pg := startPGAn(t)
	anParityWorld(t, pg)
	// The world's value buckets (the '' milestone bucket sorts first on
	// both dialects): run2 (component=web, source ci) -> ('', 'web');
	// run1 (component=api, source api) and run5 (component=web, source
	// file) -> two value rows under (mst_a); run4 (no property) -> ('', '')
	// on day two — the '' value bucket.
	want := []string{
		"1970-01-01||component|web|runs=1",
		"1970-01-01|mst_a|component|api|runs=1",
		"1970-01-01|mst_a|component|web|runs=1",
		"1970-01-02||component||runs=1",
	}
	for _, d := range []*DB{sq, pg} {
		for _, day := range []string{"1970-01-01", "1970-01-02"} {
			if _, err := d.RollupProjectDay(ctx, d.Write, "p1", day, "component", 10000); err != nil {
				t.Fatalf("%s: with-key rollup of %s: %v", anDialectOf(d), day, err)
			}
		}
		if got := anBucketSkeleton(t, d); !reflect.DeepEqual(got, want) {
			t.Errorf("%s bucket skeleton: got %v, want %v", anDialectOf(d), got, want)
		}
	}
	if sqRows, pgRows := anCanonicalRows(t, sq), anCanonicalRows(t, pg); !reflect.DeepEqual(sqRows, pgRows) {
		t.Errorf("with-key rows differ between dialects:\nsqlite:   %v\npostgres: %v", sqRows, pgRows)
	}
}
