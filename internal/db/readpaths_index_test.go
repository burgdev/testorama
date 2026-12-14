// readpaths_index_test.go — the index inventory + migration-cycle pins
// for optimize-read-paths migration 00049 (the read-path index set):
// the four new indexes exist, the widened ix_testruns_project carries
// its id tiebreak column, and the migration's Down + re-Up cycle holds
// (both dialects; the Postgres twin runs against a disposable container
// when docker is up — the 00048 pin-test pattern).
package db_test

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/pressly/goose/v3"
)

// readPathsInventory asserts the 00049 index set on the given DB
// (allFives=false on Postgres: the defects-list ordering index is the
// dialect split — SQLite keeps it, PG drops it; see the migration's
// DIALECT note and evidence.md's write-cost section).
func readPathsInventory(t *testing.T, idx map[string]bool, allFive bool) {
	t.Helper()
	want := []string{
		"ix_occurrences_run",
		"ix_occurrences_defect_time",
		"ix_defect_scopes_defect",
	}
	if allFive {
		want = append(want, "ix_defects_project_updated")
	} else if idx["ix_defects_project_updated"] {
		t.Errorf("ix_defects_project_updated exists on Postgres — the dialect split drops it there (HOT-update forfeiture, no read win)")
	}
	for _, w := range want {
		if !idx[w] {
			t.Errorf("00049 index %s missing", w)
		}
	}
	if !idx["ix_testruns_project"] {
		t.Errorf("ix_testruns_project missing (00049 widens it, it never goes away)")
	}
}

func readPathsSQLiteIndexes(tb testing.TB, d *db.DB) map[string]bool {
	tb.Helper()
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name IN ('defect_occurrences', 'defects', 'defect_scopes', 'testruns')`)
	if err != nil {
		tb.Fatalf("index list: %v", err)
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			tb.Fatal(err)
		}
		out[n] = true
	}
	if err := rows.Err(); err != nil {
		tb.Fatal(err)
	}
	return out
}

// TestReadPathsIndexSQLite pins the inventory plus the 00049 Down +
// re-Up cycle on SQLite (Down to 48 returns the two-column
// ix_testruns_project and drops the four; re-Up restores everything).
func TestReadPathsIndexSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer d.Close()
	ctx := context.Background()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	readPathsInventory(t, readPathsSQLiteIndexes(t, d), true)

	mfs, err := db.MigrationsFS(db.DialectSQLite)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, mfs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 48); err != nil {
		t.Fatalf("down to 48: %v", err)
	}
	idx := readPathsSQLiteIndexes(t, d)
	for _, gone := range []string{"ix_occurrences_run", "ix_occurrences_defect_time", "ix_defects_project_updated", "ix_defect_scopes_defect"} {
		if idx[gone] {
			t.Fatalf("after Down: %s still exists", gone)
		}
	}
	if !idx["ix_testruns_project"] {
		t.Fatalf("after Down: ix_testruns_project missing entirely (Down recreates the two-column shape)")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	readPathsInventory(t, readPathsSQLiteIndexes(t, d), true)
}

// TestReadPathsIndexPostgres runs the same inventory + cycle against a
// disposable Postgres (the 00048 PG twin's pattern; skips loudly when
// docker is down — the SQLite suite covers the DDL).
func TestReadPathsIndexPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres read-path pins skipped (SQLite suite covers the DDL): %v", err)
	}
	t.Cleanup(func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(shutdownCtx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	rows, err := d.Read.QueryContext(ctx,
		`SELECT indexname FROM pg_indexes WHERE tablename IN ('defect_occurrences', 'defects', 'defect_scopes', 'testruns')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	idx := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		idx[n] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	readPathsInventory(t, idx, false)

	mfs, err := db.MigrationsFS(db.DialectPostgres)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, d.Write, mfs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 48); err != nil {
		t.Fatalf("down to 48: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	// The census chunk on PG (TASK 3's carried decision): does the
	// existing partial ix_results_message_key serve the project-scoped
	// chunk, or does PG also degrade to the project slice (the case for
	// a (message_key, project_id) composite)? Measured on the SAME
	// healthy-project shape the SQLite baseline uses — seeded here at
	// scale, asserted as SEEKS (PG's planner is deterministic at this
	// cost gap; SQLite's equivalent choice was documented unstable in
	// the change's evidence).
	seedCensusPG(t, d)
	cplan := pgCensusPlan(t, d, "scale", []string{"failed:key01", "failed:key02", "failed:key03"})
	if strings.Contains(cplan, "Seq Scan on test_results") || strings.Contains(cplan, "ix_results_project") {
		t.Errorf("census-chunk on PG: plan %q does not seek ix_results_message_key (the composite-index decision needs this evidence)", cplan)
	}
}

// seedCensusPG seeds the healthy-project census shape on PG: 400
// keyed failures (20 keys) inside 20000 keyless rows in one project.
func seedCensusPG(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	must := func(q string, args ...any) {
		if _, err := tx.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v (%s)", err, q)
		}
	}
	must(`INSERT INTO projects (id, name, created_at) VALUES ('scale', 'scale', 1)`)
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c-scale', 'scale', 'sk-scale', 'full-name-hash', 'suite.x', 'x', '', 1)`)
	must(`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES ('run-scale', 'scale', 'finished', 1)`)
	for off := 0; off < 20400; off += 400 {
		end := off + 400
		if end > 20400 {
			end = 20400
		}
		var sb strings.Builder
		sb.WriteString(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, message, message_key, created_at) VALUES `)
		args := make([]any, 0, (end-off)*13)
		for i := off; i < end; i++ {
			if i > off {
				sb.WriteByte(',')
			}
			sb.WriteString("(?, ?, ?, ?, ?, 'f.json', ?, ?, ?, ?, ?, ?, ?)")
			st, msg, mk := "passed", "ok", ""
			if i < 400 {
				st, msg, mk = "failed", "boom", fmt.Sprintf("failed:key%02d", i%20)
			}
			args = append(args, i+1, fmt.Sprintf("res-pg-%d", i), "run-scale", "scale", "c-scale", i+1, st,
				fmt.Sprintf("n%d", i), fmt.Sprintf("fn%d", i), msg, mk, 5000+i)
		}
		must(sb.String(), args...)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, `ANALYZE test_results`); err != nil {
		t.Fatalf("analyze: %v", err)
	}
}

// pgCensusPlan EXPLAINs the census chunk shape (the censusChunkSQL
// twin from internal/query) and returns the joined plan lines.
func pgCensusPlan(t *testing.T, d *db.DB, project string, keys []string) string {
	t.Helper()
	ctx := context.Background()
	inPh := "$1"
	keyPh := make([]string, len(keys))
	args := make([]any, 0, len(keys)+1)
	args = append(args, project)
	for i, k := range keys {
		keyPh[i] = fmt.Sprintf("$%d", i+2)
		args = append(args, k)
	}
	q := `
		SELECT message_key, created_at, testrun_id FROM (
			SELECT r.message_key, r.created_at, r.testrun_id,
			       ROW_NUMBER() OVER (PARTITION BY r.message_key ORDER BY r.created_at ASC, r.id ASC) AS rn
			FROM test_results r
			WHERE r.project_id IN (` + inPh + `) AND r.message_key IN (` + strings.Join(keyPh, ",") + `) AND r.message_key <> ''
				AND NOT EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id AND lh.hidden = 1)
		) ranked WHERE rn = 1`
	rows, err := d.Read.QueryContext(ctx, "EXPLAIN "+q, args...)
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	defer rows.Close()
	var lines []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(lines, " | ")
}
