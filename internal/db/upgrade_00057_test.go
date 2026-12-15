// upgrade_00057_test.go — the override-retirement regression ITs
// (openspec add-custom-patterns, opus review fixes 6/13/14):
//
//  1. TestUpgrade00056OverrideData — REAL override data through the
//     00055→00056→00057 chain (the review's finding 14: no test drove
//     override rows through the pair): two override defects — one
//     known-state, one newer duplicate pair — plus multi-row results
//     exercise the custom-row mint (priority from the OLD state order,
//     the duplicate-pair MIN-id law), the kept no-resurrection gate,
//     and the link-kind existing-rows rule.
//
//  2. TestUpgrade00057MidFileCrashResumes — the crash story for the
//     ONE-transaction shape (review fix 6): the statement walk dies
//     INSIDE the open BEGIN IMMEDIATE (the copy already inserted), the
//     connection closes uncommitted, and the re-run through goose
//     converges. The pre-fix per-block shape died permanently at the
//     same gap (block 1 committed; the re-run hit the pair's UNIQUE).
package db_test

import (
	"context"
	"database/sql"
	"io/fs"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/burgdev/testorama/internal/db"
)

// overrideSeed00056 is the additive override-world specimen (applied
// on top of oldShapeSeed00055): a known-state override defect, a newer
// duplicate-pair sibling (loses the pair, keeps its gate), and two
// multi-row results — one with the frozen first-match stamp pointing
// at the override defect, one unstamped (the earliest created_at wins
// the match link; every other pre-existing row becomes manual).
var overrideSeed00056 = []string{
	`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences, match_source, override_message, override_trace, overridden_by, overridden_at)
	 VALUES ('dfc_seed_ovr1', 'org_00000000000000000000000001', 'proj_seed_1', 'Known override holder', 'known', 'product', 'user:u1', 120, 220, 'CCC333', 'boom known', 3, 'override', 'flaky.*wire', '', 'user:u1', 150)`,
	`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences, match_source, override_message, override_trace, overridden_by, overridden_at)
	 VALUES ('dfc_seed_ovr2', 'org_00000000000000000000000001', 'proj_seed_1', 'Newer duplicate pair', 'new', 'test', 'user:u2', 130, 230, 'DDD444', 'boom newer', 1, 'override', 'flaky.*wire', '', 'user:u2', 155)`,
	// The stamped multi-row result: the stamp names ovr1; both defects
	// carry an occurrence row (the legacy multi-owner shape 00056's
	// existing-rows rule must total).
	`INSERT INTO test_results (id, defect_id) VALUES ('res_seed_multi', 'dfc_seed_ovr1')`,
	`INSERT INTO defect_occurrences (defect_id, result_id, org_id, project_id, case_id, testrun_id, created_at)
	 VALUES ('dfc_seed_ovr1', 'res_seed_multi', 'org_00000000000000000000000001', 'proj_seed_1', 'case_seed_1', 'l1', 160)`,
	`INSERT INTO defect_occurrences (defect_id, result_id, org_id, project_id, case_id, testrun_id, created_at)
	 VALUES ('dfc_seed_0002', 'res_seed_multi', 'org_00000000000000000000000001', 'proj_seed_1', 'case_seed_1', 'l1', 161)`,
	// The unstamped multi-row result: no frozen stamp, the EARLIEST
	// created_at row becomes the match (deterministic defect_id
	// tie-break), the later row stays manual.
	`INSERT INTO test_results (id, defect_id) VALUES ('res_seed_nostamp', '')`,
	`INSERT INTO defect_occurrences (defect_id, result_id, org_id, project_id, case_id, testrun_id, created_at)
	 VALUES ('dfc_seed_ovr2', 'res_seed_nostamp', 'org_00000000000000000000000001', 'proj_seed_1', 'case_seed_1', 'l1', 170)`,
	`INSERT INTO defect_occurrences (defect_id, result_id, org_id, project_id, case_id, testrun_id, created_at)
	 VALUES ('dfc_seed_0002', 'res_seed_nostamp', 'org_00000000000000000000000001', 'proj_seed_1', 'case_seed_1', 'l1', 171)`,
}

// buildOverrideShapeDB is buildOldShapeDB plus the override specimen.
func buildOverrideShapeDB(t *testing.T, dbPath string) *db.DB {
	t.Helper()
	d := buildOldShapeDB(t, dbPath)
	ctx := context.Background()
	for _, stmt := range overrideSeed00056 {
		if _, err := d.Write.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("override fixture: %v\n  %s", err, firstLine(stmt))
		}
	}
	return d
}

// TestUpgrade00056OverrideData drives REAL override data through
// 00056/00057 (review fix 14) and asserts the three laws the review
// named: the custom row (shape, priority, the duplicate-pair winner),
// the KEPT no-resurrection gate, and the link kinds.
func TestUpgrade00056OverrideData(t *testing.T) {
	ctx := context.Background()
	d := buildOverrideShapeDB(t, scratchDBPath(t))
	defer d.Close()

	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	// Own top: a later migration may need a table this hand-built fixture never had.
	if _, err := provider.UpTo(ctx, 57); err != nil {
		t.Fatalf("migrate up (00055→00056→00057 over real override data): %v", err)
	}

	// --- THE CUSTOM ROW: exactly one for the pair, targeting the
	// MIN-id defect (the duplicate-pair law), replace mode, auto_merge
	// on, priority 3 — the OLD state order (known → 3; review fix 13:
	// the retired tier ranked known over new, and the migration must
	// not silently reorder overlapping regexes).
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM custom_patterns WHERE message_re = 'flaky.*wire' AND trace_re = ''`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("custom row for the override pair: count=%d err=%v, want 1 (the duplicate pair keeps ONE row)", n, err)
	}
	var target, mode string
	var priority, autoMerge int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(target_defect_id,''), mode, priority, auto_merge FROM custom_patterns WHERE message_re = 'flaky.*wire'`).Scan(&target, &mode, &priority, &autoMerge); err != nil {
		t.Fatalf("custom row load: %v", err)
	}
	if target != "dfc_seed_ovr1" || mode != "replace" || priority != 3 {
		t.Fatalf("custom row shape: target=%q mode=%q priority=%d, want dfc_seed_ovr1/replace/3 (MIN id wins the pair; priority from the old state order)", target, mode, priority)
	}
	if autoMerge != 1 {
		t.Fatalf("custom row auto_merge=%d, want 1 (the migrated override attaches directly)", autoMerge)
	}

	// --- THE KEPT GATE: both override defects stay match_source
	// 'override' — the no-resurrection law survives the retirement
	// (including the duplicate-pair loser, whose regex no longer
	// routes anywhere: honest for a shape two tier-0 rules could
	// never express).
	for _, id := range []string{"dfc_seed_ovr1", "dfc_seed_ovr2"} {
		var ms string
		if err := d.Read.QueryRowContext(ctx,
			`SELECT match_source FROM defects WHERE id = ?`, id).Scan(&ms); err != nil || ms != "override" {
			t.Fatalf("defect %s match_source=%q err=%v, want 'override' (the gate survives the retirement)", id, ms, err)
		}
	}

	// --- THE RETIRED COLUMNS: gone from the rebuilt defects table.
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('defects') WHERE name IN ('override_message','override_trace','overridden_by','overridden_at')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("retired columns still present: count=%d err=%v, want 0", n, err)
	}

	// --- THE LINK KINDS (the existing-rows rule over real multi-row
	// results): the stamped result's stamp-holder is the match, the
	// other pre-existing row manual; the unstamped result's earliest
	// row is the match, the later manual.
	link := func(resultID, defectID string) string {
		var kind string
		if err := d.Read.QueryRowContext(ctx,
			`SELECT link_kind FROM defect_occurrences WHERE result_id = ? AND defect_id = ?`, resultID, defectID).Scan(&kind); err != nil {
			t.Fatalf("link %s/%s: %v", resultID, defectID, err)
		}
		return kind
	}
	if k := link("res_seed_multi", "dfc_seed_ovr1"); k != "match" {
		t.Fatalf("stamped result: holder's link=%q, want match (the frozen stamp names the match)", k)
	}
	if k := link("res_seed_multi", "dfc_seed_0002"); k != "manual" {
		t.Fatalf("stamped result: other row link=%q, want manual (evidence, not occurrence)", k)
	}
	if k := link("res_seed_nostamp", "dfc_seed_ovr2"); k != "match" {
		t.Fatalf("unstamped result: earliest link=%q, want match (the deterministic existing-rows rule)", k)
	}
	if k := link("res_seed_nostamp", "dfc_seed_0002"); k != "manual" {
		t.Fatalf("unstamped result: later link=%q, want manual", k)
	}

	// --- FK hygiene: the rebuild ran under foreign_keys=OFF; no
	// orphan may survive (the custom row's target must resolve).
	if fkrows, err := d.Read.QueryContext(ctx, `PRAGMA foreign_key_check`); err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	} else {
		defer fkrows.Close()
		if fkrows.Next() {
			t.Fatalf("foreign_key_check reported orphans after the override retirement")
		}
		if err := fkrows.Err(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestUpgrade00057MidFileCrashResumes proves the ONE-transaction crash
// story (review fix 6): the sqlite twin runs under NO TRANSACTION, so
// its single BEGIN IMMEDIATE block is the only atomicity — this test
// executes the REAL migration's statements one by one on a dedicated
// connection, DIES at the worst gap (right after the custom_patterns
// copy INSERT, inside the open transaction), closes the connection
// without committing, and then re-runs 00057 through goose. The
// rollback must restore the pre-migration shape whole (no custom rows,
// the override columns still present, every seeded row alive) and the
// re-run must converge. The pre-fix per-block shape died at the same
// gap: block 1 had committed, and the re-run hit uq_custom_patterns_pair.
func TestUpgrade00057MidFileCrashResumes(t *testing.T) {
	ctx := context.Background()
	dbPath := scratchDBPath(t)
	d := buildOverrideShapeDB(t, dbPath)
	defer d.Close()

	// Bring the chain to the edge of 00057: 00055 then 00056 (UpByOne
	// walks the pending versions oldest-first).
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	for range 2 {
		if _, err := provider.UpByOne(ctx); err != nil {
			t.Fatalf("walk up to 00056: %v", err)
		}
	}

	// The real 00057 file, statement-split the way goose runs it.
	raw, err := fs.ReadFile(migrationsFSForTest(t), "00057_retire_override_columns.sqlite.sql")
	if err != nil {
		t.Fatalf("read 00057: %v", err)
	}
	stmts := splitMigrationStatements(string(raw))
	if len(stmts) < 20 {
		t.Fatalf("statement split found %d statements — broken parser or changed file", len(stmts))
	}

	// Dedicated single connection (the migration's own execution shape),
	// executing the prefix statement by statement until the copy lands
	// INSIDE the open transaction — the crash point.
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
		if strings.HasPrefix(st, "INSERT INTO custom_patterns") {
			stopped = true // the crash lands HERE: tx open, copy inserted, rebuild not run
			break
		}
	}
	if !stopped {
		t.Fatalf("never reached the crash point — the migration text changed; update the marker statement")
	}
	if err := crash.Close(); err != nil {
		t.Fatalf("crash close: %v", err)
	}

	// --- the crash state: the open transaction rolled back WHOLE.
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM custom_patterns WHERE message_re = 'flaky.*wire'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after crash: copied custom rows=%d err=%v, want 0 — the uncommitted copy must roll back", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('defects') WHERE name = 'override_message'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("after crash: defects.override_message count=%d err=%v, want 1 — the pre-migration shape must be intact", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE name = 'defects_new'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after crash: defects_new exists (count=%d err=%v) — the rebuild must not have started", n, err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM defects`).Scan(&n); err != nil || n != 4 {
		t.Fatalf("after crash: defects count=%d err=%v, want 4 (2 base + 2 override)", n, err)
	}

	// --- the re-run: goose applies 00057 on the crashed database and
	// it converges — no manual repair, no UNIQUE trip.
	// Own top: a later migration may need a table this hand-built fixture never had.
	if _, err := provider.UpTo(ctx, 57); err != nil {
		t.Fatalf("re-run after crash (resumability): %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM custom_patterns WHERE message_re = 'flaky.*wire'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("after re-run: custom rows=%d err=%v, want 1", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('defects') WHERE name IN ('override_message','override_trace','overridden_by','overridden_at')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after re-run: retired columns count=%d err=%v, want 0", n, err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM defects`).Scan(&n); err != nil || n != 4 {
		t.Fatalf("after re-run: defects count=%d err=%v, want 4", n, err)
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
