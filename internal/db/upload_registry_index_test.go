// upload_registry_index_test.go — the planner pins for the
// optimize-db-schema index swap (migration 00048): ix_upload_files_latest
// (full (testrun_id, filename, version)) was DROPPED as redundant — every
// status-filtered consumer already prefers the partial unique
// uq_upload_files_version — and the noop rows the un-filtered consumers
// need are covered by the tiny partial ix_upload_files_noop. These tests
// pin the planner's choice per reshaped query (an index swap that
// silently degrades a consumer to a table scan at millions of rows must
// fail HERE, not in production), pin the index inventory (the dropped
// index stays dropped; its replacement exists; the KEEP verdict's
// ix_upload_files_project survives), and exercise the migration's
// Down + re-Up cycle on SQLite. The Postgres twin runs the same
// inventory + EXPLAIN pins against a disposable container when docker
// is up (the orgs stamp-test pattern).
package db_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

// seedUploadRegistryRows seeds one landed row (v1), its replaced v2, a
// same-filename idempotent noop shadow, and a cross-filename dedupe noop
// shadow — the four row shapes the planner must distinguish. ANALYZE
// after, so SQLite's stat4 has something to say.
func seedUploadRegistryRows(tb testing.TB, d *db.DB) {
	tb.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			tb.Fatalf("seed: %v (%s)", err, q)
		}
	}
	must(`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at, completed_at)
		VALUES ('b1', ?, 'p', 'run1', 0, 0, 1, 1)`, model.DefaultOrgID)
	must(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version,
		content_hash, size, storage_key, status, detail, created_at)
		VALUES ('f1', ?, 'b1', 'run1', 'p', 'a.json', 1, 'h1', 10, 'raw/p/run1/a.json/v1', 'stored', '', 1)`, model.DefaultOrgID)
	must(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version,
		content_hash, size, storage_key, status, detail, created_at)
		VALUES ('f2', ?, 'b1', 'run1', 'p', 'a.json', 2, 'h2', 10, 'raw/p/run1/a.json/v2', 'stored', '', 2)`, model.DefaultOrgID)
	must(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version,
		content_hash, size, storage_key, status, detail, created_at)
		VALUES ('f3', ?, 'b1', 'run1', 'p', 'b.json', 2, 'h2', 10, 'raw/p/run1/a.json/v2', 'noop', 'identical re-upload', 3)`, model.DefaultOrgID)
	// The same-filename idempotent shadow: a re-upload of a.json's CURRENT
	// version (v2, h2) — the fourth row shape (the gc-delete-noop pin's
	// WHERE now matches rows, not an empty set). It rides its OWN batch
	// (the re-upload's), the UNIQUE (batch_id, filename, version) shape
	// the real writer produces.
	must(`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at, completed_at)
		VALUES ('b2', ?, 'p', 'run1', 0, 0, 4, 4)`, model.DefaultOrgID)
	must(`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version,
		content_hash, size, storage_key, status, detail, created_at)
		VALUES ('f4', ?, 'b2', 'run1', 'p', 'a.json', 2, 'h2', 10, 'raw/p/run1/a.json/v2', 'noop', 'identical re-upload', 4)`, model.DefaultOrgID)
	if _, err := d.Write.ExecContext(ctx, `ANALYZE upload_files`); err != nil {
		tb.Fatalf("analyze: %v", err)
	}
}

// sqliteIndexNames lists the indexes that exist on upload_files.
func sqliteIndexNames(tb testing.TB, d *db.DB) map[string]bool {
	tb.Helper()
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name = 'upload_files'`)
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

// sqliteQueryPlan renders EXPLAIN QUERY PLAN's detail column joined with
// " | " (the specimen instrument's shape).
func sqliteQueryPlan(tb testing.TB, d *db.DB, q string, args ...any) string {
	tb.Helper()
	rows, err := d.Read.QueryContext(context.Background(), "EXPLAIN QUERY PLAN "+q, args...)
	if err != nil {
		tb.Fatalf("explain: %v (%s)", err, q)
	}
	defer rows.Close()
	var parts []string
	for rows.Next() {
		var seq, parent, notused int64
		var detail string
		if err := rows.Scan(&seq, &parent, &notused, &detail); err != nil {
			tb.Fatal(err)
		}
		parts = append(parts, detail)
	}
	if err := rows.Err(); err != nil {
		tb.Fatal(err)
	}
	return strings.Join(parts, " | ")
}

// wantIndexPlan asserts the plan SEEKS the named index (a SEARCH/USING
// hit) and never degrades to a full-table SCAN of upload_files.
func wantIndexPlan(tb testing.TB, name, plan, index string) {
	tb.Helper()
	if !strings.Contains(plan, "USING INDEX "+index) && !strings.Contains(plan, "USING COVERING INDEX "+index) {
		tb.Errorf("%s: plan %q does not use %s", name, plan, index)
	}
	if strings.Contains(plan, "SCAN upload_files") {
		tb.Errorf("%s: plan %q degrades to a table scan", name, plan)
	}
	if testing.Verbose() {
		tb.Logf("plan %s: %s", name, plan)
	}
}

// TestUploadRegistryIndexPlannerSQLite pins every reshaped consumer's
// index choice on SQLite plus the index inventory (drop + replacement +
// the KEEP verdict's survivor), then cycles migration 00048 Down and
// back Up through the goose provider.
func TestUploadRegistryIndexPlannerSQLite(t *testing.T) {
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
	seedUploadRegistryRows(t, d)

	pins := []struct{ name, q string }{
		{"dedup-probe", `SELECT version, content_hash, storage_key FROM upload_files
			WHERE testrun_id = ? AND filename = ? AND status != 'noop' ORDER BY version DESC LIMIT 1`},
		{"landed-hashes", `SELECT DISTINCT content_hash FROM upload_files
			WHERE testrun_id = ? AND status != 'noop'`},
		{"attach-readback", `SELECT content_hash, storage_key FROM upload_files
			WHERE testrun_id = ? AND filename = ? AND status != 'noop' ORDER BY version DESC LIMIT 1`},
		{"artifact-probe", `SELECT 1 FROM upload_files
			WHERE testrun_id = ? AND storage_key = ? AND status != 'noop' LIMIT 1`},
		{"remoteimport-max", `SELECT COALESCE(MAX(version), 0) + 1 FROM upload_files
			WHERE testrun_id = ? AND filename = ? AND status != 'noop'`},
		{"gc-scan-nonnoop-arm", `SELECT filename, storage_key FROM upload_files
			WHERE testrun_id = ? AND status != 'noop'`},
		{"gc-delete-nonnoop", `DELETE FROM upload_files
			WHERE testrun_id = ? AND filename = ? AND status != 'noop'`},
	}
	for _, p := range pins {
		wantIndexPlan(t, p.name, sqliteQueryPlan(t, d, d.Rebind(p.q), "run1", "a.json", "k"), "uq_upload_files_version")
	}
	// The noop arm (and only it) rides the replacement partial index.
	noopPins := []struct{ name, q string }{
		{"gc-scan-noop-arm", `SELECT filename, storage_key FROM upload_files
			WHERE testrun_id = ? AND status = 'noop'`},
		{"gc-delete-noop", `DELETE FROM upload_files
			WHERE testrun_id = ? AND filename = ? AND status = 'noop'`},
		// openspec fix-attachments-swapped, design R7: the attachment
		// read-back's noop arm (ingest.attachmentFromRegistry: a name with
		// no stored row answers from its newest noop shadow, by created_at —
		// a noop row carries its ANCHOR's version and is no order). The
		// statement is spelled as the reader spells it.
		{"attach-readback-noop-arm", `SELECT content_hash, storage_key FROM upload_files
			WHERE testrun_id = ? AND filename = ? AND status = 'noop'
			ORDER BY created_at DESC LIMIT 1`},
	}
	for _, p := range noopPins {
		wantIndexPlan(t, p.name, sqliteQueryPlan(t, d, d.Rebind(p.q), "run1", "a.json"), "ix_upload_files_noop")
	}
	// The two-arm UNION ALL (the GC sweep's actual scan) must use BOTH
	// partial indexes — one per arm.
	unionPlan := sqliteQueryPlan(t, d, d.Rebind(`SELECT filename, storage_key FROM upload_files
		WHERE testrun_id = ? AND status != 'noop'
		UNION ALL
		SELECT filename, storage_key FROM upload_files WHERE testrun_id = ? AND status = 'noop'`), "run1", "run1")
	wantIndexPlan(t, "gc-scan-union", unionPlan, "uq_upload_files_version")
	wantIndexPlan(t, "gc-scan-union", unionPlan, "ix_upload_files_noop")

	// Inventory: dropped stays dropped, the replacement exists, and the
	// KEEP verdict's index survives (its consumer — the usage rollup's
	// covering GROUP BY — is why it stays).
	idx := sqliteIndexNames(t, d)
	if idx["ix_upload_files_latest"] {
		t.Errorf("ix_upload_files_latest still exists after migration 00048")
	}
	if !idx["ix_upload_files_noop"] {
		t.Errorf("ix_upload_files_noop missing after migration 00048")
	}
	if !idx["ix_upload_files_project"] {
		t.Errorf("ix_upload_files_project missing — the KEEP verdict's consumer (ops.ProjectDBBytes) needs it")
	}
	// The KEEP evidence: the usage rollup's GROUP BY stays a scan of the
	// NARROW covering index — never the wide heap (a covering INDEX scan
	// is the intended shape for COUNT(*) GROUP BY project_id).
	plan := sqliteQueryPlan(t, d, `SELECT project_id, COUNT(*) FROM upload_files GROUP BY project_id`)
	if !strings.Contains(plan, "USING COVERING INDEX ix_upload_files_project") {
		t.Errorf("usage-rollup: plan %q lost its covering index (the KEEP verdict's reason)", plan)
	}

	// The Down + re-Up cycle for 00048 exactly (DownTo 47, then Up): the
	// old index returns, the replacement goes, and the pins hold again
	// after re-Up.
	mfs, err := db.MigrationsFS(db.DialectSQLite)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, mfs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 47); err != nil {
		t.Fatalf("down to 47: %v", err)
	}
	idx = sqliteIndexNames(t, d)
	if !idx["ix_upload_files_latest"] || idx["ix_upload_files_noop"] {
		t.Fatalf("after Down: ix_upload_files_latest=%v ix_upload_files_noop=%v (want true/false)", idx["ix_upload_files_latest"], idx["ix_upload_files_noop"])
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	idx = sqliteIndexNames(t, d)
	if idx["ix_upload_files_latest"] || !idx["ix_upload_files_noop"] {
		t.Fatalf("after re-Up: ix_upload_files_latest=%v ix_upload_files_noop=%v (want false/true)", idx["ix_upload_files_latest"], idx["ix_upload_files_noop"])
	}
	// The rows survived the index-only down cycle (dropping an index
	// drops no data) — no re-seed, just re-pin the planner choice.
	plan = sqliteQueryPlan(t, d, d.Rebind(`SELECT version, content_hash, storage_key FROM upload_files
		WHERE testrun_id = ? AND filename = ? AND status != 'noop' ORDER BY version DESC LIMIT 1`), "run1", "a.json")
	wantIndexPlan(t, "dedup-probe-after-cycle", plan, "uq_upload_files_version")
}

// TestUploadRegistryIndexPlannerPostgres runs the same inventory + planner
// pins against a disposable Postgres (the migration set must hold on both
// dialects — parity by construction; the partial-index swap is portable
// DDL). EXPLAIN with enable_seqscan=off forces the index choice so the
// pin asserts the index CAN serve each query (the planner's cost-based
// pick on a 4-row table is not the point). Skips with a note when docker
// is unavailable (the orgs stamp-test pattern).
func TestUploadRegistryIndexPlannerPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres planner pins skipped (SQLite suite covers the DDL): %v", err)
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
	seedUploadRegistryRows(t, d)

	// Inventory: same three laws as SQLite.
	rows, err := d.Read.QueryContext(ctx,
		`SELECT indexname FROM pg_indexes WHERE tablename = 'upload_files'`)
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
	if idx["ix_upload_files_latest"] || !idx["ix_upload_files_noop"] || !idx["ix_upload_files_project"] {
		t.Fatalf("pg index inventory: latest=%v noop=%v project=%v", idx["ix_upload_files_latest"], idx["ix_upload_files_noop"], idx["ix_upload_files_project"])
	}

	// Planner pins: each reshaped query is servable by its partial index.
	// SET rides ONE dedicated *sql.Conn — enable_seqscan is
	// connection-scoped, and d.Read is a pool: a pooled SET would land
	// on one connection while the EXPLAINs run on others (the review's
	// should-fix; the pin was unforced before).
	conn, cerr := d.Read.Conn(ctx)
	if cerr != nil {
		t.Fatalf("pin a read conn: %v", cerr)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `SET enable_seqscan = off`); err != nil {
		t.Fatalf("set enable_seqscan: %v", err)
	}
	pgPlan := func(name, q string, args ...any) {
		t.Helper()
		prows, perr := conn.QueryContext(ctx, d.Rebind("EXPLAIN "+q), args...)
		if perr != nil {
			t.Fatalf("explain %s: %v", name, perr)
		}
		defer prows.Close()
		var lines []string
		for prows.Next() {
			var line string
			if err := prows.Scan(&line); err != nil {
				t.Fatal(err)
			}
			lines = append(lines, line)
		}
		if err := prows.Err(); err != nil {
			t.Fatal(err)
		}
		plan := strings.Join(lines, " | ")
		if testing.Verbose() {
			t.Logf("plan %s: %s", name, plan)
		}
		if strings.Contains(plan, "Seq Scan on upload_files") {
			t.Errorf("%s: plan %q degrades to a seq scan", name, plan)
		}
	}
	pgPlan("dedup-probe", `SELECT version, content_hash, storage_key FROM upload_files
		WHERE testrun_id = $1 AND filename = $2 AND status != 'noop' ORDER BY version DESC LIMIT 1`, "run1", "a.json")
	pgPlan("artifact-probe", `SELECT 1 FROM upload_files
		WHERE testrun_id = $1 AND storage_key = $2 AND status != 'noop' LIMIT 1`, "run1", "k")
	pgPlan("remoteimport-max", `SELECT COALESCE(MAX(version), 0) + 1 FROM upload_files
		WHERE testrun_id = $1 AND filename = $2 AND status != 'noop'`, "run1", "a.json")
	pgPlan("gc-scan-noop-arm", `SELECT filename, storage_key FROM upload_files
		WHERE testrun_id = $1 AND status = 'noop'`, "run1")
	pgPlan("gc-delete-noop", `DELETE FROM upload_files
		WHERE testrun_id = $1 AND filename = $2 AND status = 'noop'`, "run1", "a.json")
	pgPlan("attach-readback-noop-arm", `SELECT content_hash, storage_key FROM upload_files
		WHERE testrun_id = $1 AND filename = $2 AND status = 'noop'
		ORDER BY created_at DESC LIMIT 1`, "run1", "b.json")

	// The 00048 down + re-up cycle on Postgres.
	mfs, err := db.MigrationsFS(db.DialectPostgres)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, d.Write, mfs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.DownTo(ctx, 47); err != nil {
		t.Fatalf("down to 47: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
}
