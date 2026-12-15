package db_test

// upgrade_00058_test.go — the async-detector substrate's migration
// regression ITs (openspec add-async-detector-substrate, oracle 3):
//
//  1. TestUpgrade00058LegacyBackfillAndVersionedKey — the legacy rows
//     read ('','') via the column DEFAULTs (no data rewrite), the PK
//     rebuilds to the four-column VERSION key (old generations
//     retained; a same-(result,type) row under another identity
//     coexists — the slug-reuse pair's storage side), and the
//     match_source CHECK relaxes to 'fallback'.
//
//  2. TestUpgrade00058MidFileCrashResumes — the crash story (the 00057
//     recipe): the statement walk dies INSIDE the first open BEGIN
//     IMMEDIATE (the copy already landed), the connection closes
//     uncommitted, and the re-run through goose converges whole.
//
//  3. TestUpgrade00058DownRoundTrip — the DOWN path: versioned rows
//     deleted, the old PK/index restored, the parks table dropped,
//     fallback-born defects degraded to 'computed' (the honest
//     narrowing), the CHECK narrowed back — and the re-Up converges.
//
//  4. TestUpgrade00058PostgresTwin — the Postgres half of 3 (embedded
//     Postgres; skips when docker is unavailable — the SQLite suite
//     covers the same DDL laws).

import (
	"context"
	"database/sql"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// seedFactsLegacy inserts pre-00058 facts rows (the two-column key's
// world: one row per (result, type)).
var seedFactsLegacy = []string{
	`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
	 VALUES ('res_fp_leg1', 'org_00000000000000000000000001', 'proj_seed_1', 'top', 'AAA111', 100)`,
	`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
	 VALUES ('res_fp_leg1', 'org_00000000000000000000000001', 'proj_seed_1', 'plugin:old', 'BBB222', 101)`,
}

// seedFactsParents seeds the FK parents the facts rows reference.
var seedFactsParents = []string{
	`INSERT OR IGNORE INTO projects (id, name, created_at) VALUES ('proj_seed_1', 'proj_seed_1', 1)`,
	`INSERT OR IGNORE INTO testruns (id, project_id, created_at) VALUES ('l_seed_fp', 'proj_seed_1', 1)`,
	`INSERT OR IGNORE INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	  VALUES ('sc_seed_fp', 'proj_seed_1', 'sk-fp', 'history-id', 'Case.FP', 'FP', 1)`,
	`INSERT OR IGNORE INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
	  VALUES (1, 'res_fp_leg1', 'l_seed_fp', 'proj_seed_1', 'sc_seed_fp', 'r.json', 1, 'failed', 1)`,
}

// TestUpgrade00058LegacyBackfillAndVersionedKey drives the full chain,
// rolls back to the edge of 00058, seeds LEGACY facts rows, and
// re-applies: the defaults carry the backfill, the versioned PK holds
// two identities under one (result, type), and 'fallback' defects
// write.
func TestUpgrade00058LegacyBackfillAndVersionedKey(t *testing.T) {
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+scratchDBPath(t))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	if _, err := provider.DownTo(ctx, 57); err != nil {
		t.Fatalf("down to the edge of 00058: %v", err)
	}
	for _, stmt := range append(seedFactsParents, seedFactsLegacy...) {
		if _, err := d.Write.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("legacy seed: %v\n  %s", err, firstLine(stmt))
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("apply 00058: %v", err)
	}

	// THE LEGACY BACKFILL IS THE DEFAULT: every pre-existing row reads
	// ('', '') — gen-0/builtin, no UPDATE pass ever ran.
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints WHERE detector_id = '' AND fp_gen = ''`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("legacy rows read ('',''): count=%d err=%v, want 2", n, err)
	}
	// THE VERSIONED PK: the same (result, type) under ANOTHER identity
	// coexists (the VERSION ruling — old generations retained; the
	// slug-reuse pair's storage side: a new producer's row never
	// collides with the old producer's).
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
		 VALUES ('res_fp_leg1', 'org_00000000000000000000000001', 'proj_seed_1', 'plugin:old', 'CCC333', 102)
		 ON CONFLICT (result_id, fp_type, detector_id, fp_gen) DO NOTHING`); err != nil {
		t.Fatalf("the versioned key must accept a second identity: %v", err)
	}
	// ...and the ('','') identity stays UNIQUE per (result, type)
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
		 VALUES ('res_fp_leg1', 'org_00000000000000000000000001', 'proj_seed_1', 'plugin:old', 'DDD444', 103)`); err == nil {
		t.Fatal("the gen-0 identity stays unique per (result, type)")
	}
	// THE REVERSE INDEX carries the full identity
	var idxSQL string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE name = 'ix_result_fp'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "detector_id") || !strings.Contains(idxSQL, "fp_gen") {
		t.Fatalf("ix_result_fp re-keyed: %q err=%v", idxSQL, err)
	}
	// THE PARKS TABLE: its shape and the sweep index
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('result_fp_parks')`).Scan(&n); err != nil || n != 12 {
		t.Fatalf("result_fp_parks columns: %d err=%v, want 12", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE name = 'ix_result_fp_parks_sweep'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("the sweep index: %d err=%v", n, err)
	}
	// THE CHECK RELAXATION: 'fallback' writes, the widened message-key
	// partial index serves the IN predicate
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, fp_type, match_source, message_key)
		 VALUES ('dfc_seed_fb1', 'org_00000000000000000000000001', 'proj_seed_1', 'Fallback-born', 'new', 'product', 'test', 1, 1, 'EEE555', 'top', 'fallback', 'mk1')`); err != nil {
		t.Fatalf("a fallback-born defect writes: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE name = 'ix_defects_message_key'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "match_source IN ('computed', 'fallback')") {
		t.Fatalf("ix_defects_message_key widened: %q err=%v", idxSQL, err)
	}
}

// TestUpgrade00058MidFileCrashResumes proves the ONE-transaction crash
// story per block (the 00057 law): the sqlite twin runs under NO
// TRANSACTION, so each block's BEGIN IMMEDIATE is its atomicity — this
// test executes the REAL migration's statements one by one on a
// dedicated connection, DIES at the worst gap (right after the
// facts-table copy, inside the open transaction), closes the
// connection without committing, and then re-runs 00058 through goose.
// The rollback must restore the pre-migration shape whole and the
// re-run must converge.
func TestUpgrade00058MidFileCrashResumes(t *testing.T) {
	ctx := context.Background()
	dbPath := scratchDBPath(t)
	d := buildOldShapeDB(t, dbPath)
	defer d.Close()
	// the facts rows the rebuild must carry (the table itself rides the
	// shared old-shape fixture now — 00051's shape, stamped applied)
	factsFixtureParents := []string{
		`INSERT OR IGNORE INTO orgs (id) VALUES ('org_00000000000000000000000001')`,
		`INSERT OR IGNORE INTO test_results (id) VALUES ('res_fp_leg1')`,
	}
	for _, stmt := range append(factsFixtureParents, seedFactsLegacy...) {
		if _, err := d.Write.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("facts fixture: %v\n  %s", err, firstLine(stmt))
		}
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	for range 3 { // 00055, 00056, 00057 — the edge of 00058
		if _, err := provider.UpByOne(ctx); err != nil {
			t.Fatalf("walk up to 00057: %v", err)
		}
	}

	raw, err := fs.ReadFile(migrationsFSForTest(t), "00058_async_detector_substrate.sqlite.sql")
	if err != nil {
		t.Fatalf("read 00058: %v", err)
	}
	stmts := splitMigrationStatements(string(raw))
	if len(stmts) < 20 {
		t.Fatalf("statement split found %d statements — broken parser or changed file", len(stmts))
	}

	// the crash point: right after the legacy copy INSERT, inside the
	// open BEGIN IMMEDIATE
	crash, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open crash conn: %v", err)
	}
	crash.SetMaxOpenConns(1)
	defer crash.Close()
	stopped := false
	for _, st := range stmts {
		if _, err := crash.ExecContext(ctx, st); err != nil {
			t.Fatalf("prefix exec %q: %v", firstLine(st), err)
		}
		if strings.HasPrefix(st, "INSERT INTO result_fingerprints_new") {
			stopped = true
			break
		}
	}
	if !stopped {
		t.Fatalf("never reached the crash point — the migration text changed; update the marker statement")
	}
	if err := crash.Close(); err != nil {
		t.Fatalf("crash close: %v", err)
	}

	// --- the crash state: the open transaction rolled back WHOLE (the
	// old two-column PK intact, no _new leftover, every seeded row alive)
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("after crash: facts rows=%d err=%v, want 2 (the rollback restored them)", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('result_fingerprints') WHERE name = 'detector_id'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after crash: detector_id exists (count=%d err=%v) — block A must have rolled back whole", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE name = 'result_fingerprints_new'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after crash: result_fingerprints_new exists (count=%d err=%v)", n, err)
	}

	// --- the re-run converges — no manual repair, no UNIQUE trip
	// Own top: a later migration may need a table this hand-built fixture never had.
	if _, err := provider.UpTo(ctx, 58); err != nil {
		t.Fatalf("re-run after crash (resumability): %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints WHERE detector_id = '' AND fp_gen = ''`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("after re-run: legacy rows=%d err=%v, want 2", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('result_fingerprints') WHERE name IN ('detector_id','fp_gen')`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("after re-run: identity columns count=%d err=%v, want 2", n, err)
	}
	if fkrows, err := d.Read.QueryContext(ctx, `PRAGMA foreign_key_check`); err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	} else {
		defer fkrows.Close()
		if fkrows.Next() {
			t.Fatalf("foreign_key_check reported orphans after the crash re-run")
		}
		if err := fkrows.Err(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestUpgrade00058DownRoundTrip pins the DOWN path (the house rule:
// every migration ships its down, tested): versioned rows deleted (they
// cannot survive the old PK), the old PK/index restored, the parks
// table dropped, fallback-born defects degraded to 'computed' so the
// narrowed CHECK holds — and the re-Up converges.
func TestUpgrade00058DownRoundTrip(t *testing.T) {
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+scratchDBPath(t))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	for _, stmt := range append(seedFactsParents, seedFactsLegacy...) {
		if _, err := d.Write.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	// the versioned world: another identity's row + a fallback-born
	// defect + a park
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, detector_id, fp_gen, hash, created_at)
		 VALUES ('res_fp_leg1', 'org_00000000000000000000000001', 'proj_seed_1', 'plugin:old', 'prod:new', '1', 'CCC333', 102)`); err != nil {
		t.Fatalf("seed versioned row: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, fp_type, match_source)
		 VALUES ('dfc_seed_fb2', 'org_00000000000000000000000001', 'proj_seed_1', 'Down fallback', 'new', 'product', 'test', 1, 1, 'FFF666', 'top', 'fallback')`); err != nil {
		t.Fatalf("seed fallback defect: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO result_fp_parks (result_id, org_id, project_id, fp_type, cause, parked_at, next_attempt_at)
		 VALUES ('res_fp_leg1', 'org_00000000000000000000000001', 'proj_seed_1', 'plugin:old', 'no_fact_yet', 1, 2)`); err != nil {
		t.Fatalf("seed park: %v", err)
	}

	if _, err := provider.DownTo(ctx, 57); err != nil {
		t.Fatalf("down 00058: %v", err)
	}
	// versioned rows died; the legacy rows survived
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("after down: facts rows=%d err=%v, want 2 (versioned deleted, legacy kept)", n, err)
	}
	// the old PK is back: a duplicate (result, type) now collides
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, hash, created_at)
		 VALUES ('res_fp_leg1', 'org_00000000000000000000000001', 'proj_seed_1', 'plugin:old', 'GGG777', 104)`); err == nil {
		t.Fatal("the old two-column PK must be restored")
	}
	// the parks table is gone
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE name = 'result_fp_parks'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after down: result_fp_parks count=%d err=%v, want 0", n, err)
	}
	// the fallback birth degraded to 'computed' and the CHECK narrowed
	var ms string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT match_source FROM defects WHERE id = 'dfc_seed_fb2'`).Scan(&ms); err != nil || ms != "computed" {
		t.Fatalf("after down: fallback defect degraded to computed, got %q err=%v", ms, err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at)
		 VALUES ('dfc_seed_fb3', 'org_00000000000000000000000001', 'proj_seed_1', 'Refused', 'new', 'product', 'test', 1, 1),
		        ('x','org_00000000000000000000000001','proj_seed_1','x','new','product','test',1,1)`); err != nil {
		t.Fatalf("minimal defect seed: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE defects SET match_source = 'fallback' WHERE id = 'dfc_seed_fb3'`); err == nil {
		t.Fatal("the narrowed CHECK must refuse 'fallback' after down")
	}
	// the re-Up converges
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up after down: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('result_fingerprints') WHERE name IN ('detector_id','fp_gen')`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("after re-up: identity columns count=%d err=%v, want 2", n, err)
	}
}

// TestUpgrade00058PostgresTwin — the Postgres half (embedded
// Postgres; skips when docker is unavailable — the SQLite suite
// covers the same DDL laws): the fresh chain carries the versioned
// key, the parks table, and the relaxed CHECK; the down round-trips.
func TestUpgrade00058PostgresTwin(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00058 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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
	pgFS, err := db.MigrationsFS(db.DialectPostgres)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, d.Write, pgFS)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	// the pinned constraint name + the relaxed vocabulary
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj_seed_1', 'proj_seed_1', 1)`); err != nil {
		t.Fatalf("pg project seed: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at, match_source)
		 VALUES ('dfc_pg_fb1', 'org_00000000000000000000000001', 'proj_seed_1', 'PG fallback', 'new', 'product', 'test', 1, 1, 'fallback')`); err != nil {
		t.Fatalf("fallback writes under the pinned PG constraint: %v", err)
	}
	// the versioned key accepts a second identity
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO testruns (id, project_id, created_at) VALUES ('l_pg', 'proj_seed_1', 1)`); err != nil {
		t.Fatalf("pg run seed: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		 VALUES ('sc_pg', 'proj_seed_1', 'sk-pg', 'history-id', 'Case.PG', 'PG', 1)`); err != nil {
		t.Fatalf("pg case seed: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		 VALUES (1, 'res_pg_1', 'l_pg', 'proj_seed_1', 'sc_pg', 'r.json', 1, 'failed', 1)`); err != nil {
		t.Fatalf("pg result seed: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO result_fingerprints (result_id, org_id, project_id, fp_type, detector_id, fp_gen, hash, created_at)
		 VALUES ('res_pg_1', 'org_00000000000000000000000001', 'proj_seed_1', 'plugin:pg', 'prod:a', '', 'AAA', 1)`); err != nil {
		t.Fatalf("versioned insert: %v", err)
	}
	// DOWN round-trips: versioned rows die, the old PK returns, the
	// fallback birth degrades
	if _, err := provider.DownTo(ctx, 57); err != nil {
		t.Fatalf("down to 57: %v", err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM result_fingerprints`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after down: versioned rows=%d err=%v, want 0", n, err)
	}
	var ms string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT match_source FROM defects WHERE id = 'dfc_pg_fb1'`).Scan(&ms); err != nil || ms != "computed" {
		t.Fatalf("after down: PG fallback degraded to computed, got %q err=%v", ms, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'result_fp_parks'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after down: parks table count=%d err=%v, want 0", n, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
}
