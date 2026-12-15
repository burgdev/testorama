// upgrade_00055_test.go — the upgrade-path regression IT (openspec
// fix-migration-upgrade-path): the typed-fingerprint + case-view
// columns MUST reach databases created before them.
//
// The bug class this pins: add-fingerprint-types and add-case-view
// folded their columns into the applied base CREATEs (00002/00006/00024)
// instead of shipping new migrations. Fresh databases (every other IT)
// got the typed shape and stayed green; UPGRADED databases keep the old
// tables while goose marks the versions applied — and broke at the
// first typed-fp query ("list defects: SQL logic error: no such column:
// fp_type", the owner's live demo hit). This file builds an OLD-SHAPE
// database (the four pre-typed tables, goose stamped through 00054),
// migrates up, and replays the exact runtime surfaces that failed:
// the defects list projection, the matcher's typed ON CONFLICT upsert,
// the registry's typed-PK alias upsert, the categories import write,
// and the comment thread insert.
//
// It also pins the FRESH-INSTALL law: 00055 runs on fresh databases too
// (goose applies every pending version), so it must be shape-tolerant —
// the second test fresh-migrates with and without 00055 and requires
// the resulting schemas to be semantically identical (normalized
// sqlite_master: same objects, same shape; the dance's rename quotes
// and ALTER-append spacing are cosmetic and normalize away).
package db_test

import (
	"context"
	"database/sql"
	"io/fs"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/pressly/goose/v3"

	"github.com/burgdev/testorama/internal/db"
)

// oldShape00055 is the pre-00055 world: the four tables as a database
// migrated through 00054 has them — no fp_type columns, the untyped
// alias PK, the kind CHECK without 'category', no comment threads —
// plus the minimal FK parents the seeds need. Every pre-typed upgrade
// (including the hand-healed demo's vintage) looks like this to 00055.
var oldShape00055 = []string{
	`CREATE TABLE orgs (id VARCHAR(30) PRIMARY KEY)`,
	`CREATE TABLE projects (id TEXT PRIMARY KEY)`,
	`CREATE TABLE test_cases (id TEXT PRIMARY KEY)`,
	`CREATE TABLE test_results (id VARCHAR(30) PRIMARY KEY, defect_id VARCHAR(30) NOT NULL DEFAULT '')`,
	`CREATE TABLE milestones (id VARCHAR(30) PRIMARY KEY)`,
	// result_fingerprints @ 00051 (stamped applied in this world — every
	// pre-00055 database had it; the fixture lacked it and 00058's
	// versioned re-key walks provider.Up through the whole pending chain,
	// exposing the gap):
	`CREATE TABLE result_fingerprints (
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    fp_type    TEXT NOT NULL,
    hash       TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (result_id, fp_type)
)`,
	`CREATE INDEX ix_result_fp ON result_fingerprints(project_id, fp_type, hash)`,

	// defects @ 00002 pre-typed + 00036's root_cause_key (applied long
	// before the typed era): fingerprint without its type column.
	`CREATE TABLE defects (
		id VARCHAR(30) PRIMARY KEY,
		org_id VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001',
		project_id TEXT NOT NULL,
		title TEXT NOT NULL DEFAULT '',
		state TEXT NOT NULL DEFAULT 'new',
		category TEXT NOT NULL DEFAULT 'product',
		created_by TEXT NOT NULL DEFAULT '',
		created_at BIGINT NOT NULL,
		updated_at BIGINT NOT NULL,
		fingerprint TEXT NOT NULL DEFAULT '',
		message TEXT NOT NULL DEFAULT '',
		fixed_at BIGINT,
		verified_at BIGINT,
		occurrences BIGINT NOT NULL DEFAULT 0,
		last_occurrence_at BIGINT,
		signature TEXT NOT NULL DEFAULT '',
		message_key TEXT NOT NULL DEFAULT '',
		match_source TEXT NOT NULL DEFAULT 'computed',
		override_message TEXT NOT NULL DEFAULT '',
		override_trace TEXT NOT NULL DEFAULT '',
		overridden_by TEXT NOT NULL DEFAULT '',
		overridden_at BIGINT,
		verify_override TEXT NOT NULL DEFAULT '',
		verify_exempt INTEGER NOT NULL DEFAULT 0,
		introduced_milestone_id VARCHAR(30),
		fixed_milestone_id VARCHAR(30),
		root_cause_key TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX ix_defects_fingerprint ON defects(project_id, fingerprint)`,

	// triage_suggestions @ 00006 pre-typed/pre-category + 00036's
	// root_cause_key + 00054's proposed_by (goose always applies 54
	// before 55, so any database reaching 00055 has both).
	`CREATE TABLE triage_suggestions (
		id VARCHAR(30) PRIMARY KEY,
		org_id VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001',
		project_id TEXT NOT NULL,
		kind TEXT NOT NULL CHECK (kind IN ('fingerprint', 'scope', 'verify')),
		fingerprint TEXT NOT NULL DEFAULT '',
		defect_id VARCHAR(30),
		case_id TEXT,
		result_id VARCHAR(30),
		category TEXT NOT NULL DEFAULT 'product',
		state TEXT NOT NULL DEFAULT 'open',
		resolution TEXT NOT NULL DEFAULT '',
		absorbed_into VARCHAR(30),
		title TEXT NOT NULL DEFAULT '',
		draft_message_re TEXT NOT NULL DEFAULT '',
		draft_trace_re TEXT NOT NULL DEFAULT '',
		draft_by TEXT NOT NULL DEFAULT '',
		draft_at BIGINT,
		note TEXT NOT NULL DEFAULT '',
		pinned INTEGER NOT NULL DEFAULT 0,
		dismissed_until BIGINT,
		dismissed_seen BIGINT NOT NULL DEFAULT 0,
		dismissed_run_id VARCHAR(30) NOT NULL DEFAULT '',
		split_from_defect VARCHAR(30),
		sample_status TEXT NOT NULL DEFAULT '',
		sample_message TEXT NOT NULL DEFAULT '',
		sample_trace TEXT NOT NULL DEFAULT '',
		occurrences BIGINT NOT NULL DEFAULT 1,
		first_seen_at BIGINT NOT NULL,
		last_seen_at BIGINT NOT NULL,
		resolved_at BIGINT,
		resolved_by TEXT NOT NULL DEFAULT '',
		updated_at BIGINT NOT NULL,
		last_result_id VARCHAR(30) NOT NULL DEFAULT '',
		confidence TEXT NOT NULL DEFAULT '',
		signature TEXT NOT NULL DEFAULT '',
		anchor_at BIGINT NOT NULL DEFAULT 0,
		root_cause_key TEXT NOT NULL DEFAULT '',
		proposed_by TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE UNIQUE INDEX uq_suggestions_live_fp
		ON triage_suggestions(project_id, fingerprint)
		WHERE kind = 'fingerprint' AND state IN ('open', 'dismissed')`,
	`CREATE INDEX ix_suggestions_state ON triage_suggestions(project_id, state, kind)`,

	// defect_occurrences @ 00006 (add-custom-patterns made 00056 touch
	// it: the specimen must carry the pre-link_kind shape so the chain
	// past 00055 — whose Up() now includes 00056/00057 — can run).
	`CREATE TABLE defect_occurrences (
		defect_id  VARCHAR(30) NOT NULL,
		result_id  VARCHAR(30) NOT NULL,
		org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001',
		project_id TEXT NOT NULL,
		case_id    TEXT NOT NULL,
		testrun_id VARCHAR(30) NOT NULL,
		created_at BIGINT NOT NULL,
		PRIMARY KEY (defect_id, result_id)
	)`,

	// defect_fingerprint_aliases @ 00006 pre-typed: PK (project_id,
	// fingerprint), no fp_type, source without the 'attach' tier.
	`CREATE TABLE defect_fingerprint_aliases (
		project_id TEXT NOT NULL,
		fingerprint TEXT NOT NULL,
		defect_id VARCHAR(30) NOT NULL,
		org_id VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001',
		source TEXT NOT NULL CHECK (source IN ('confirm-into', 'merge-candidate', 'defect-merge')),
		created_by TEXT NOT NULL DEFAULT '',
		created_at BIGINT NOT NULL,
		seed_result_id VARCHAR(30),
		PRIMARY KEY (project_id, fingerprint)
	)`,
	`CREATE INDEX ix_fp_alias_defect ON defect_fingerprint_aliases(defect_id)`,

	// case_comments @ 00024 pre-threads: no parent_id.
	`CREATE TABLE case_comments (
		id TEXT PRIMARY KEY,
		org_id VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001',
		project_id TEXT NOT NULL,
		case_id TEXT NOT NULL,
		author TEXT NOT NULL,
		author_name TEXT NOT NULL DEFAULT '',
		body TEXT NOT NULL,
		created_at BIGINT NOT NULL,
		edited_at BIGINT NOT NULL DEFAULT 0,
		edited INTEGER NOT NULL DEFAULT 0,
		deleted_at BIGINT,
		deleted_by TEXT NOT NULL DEFAULT ''
	)`,
	`CREATE INDEX ix_case_comments_case ON case_comments(case_id, created_at, id)`,
}

// oldShapeSeed00055 seeds rows whose survival the migration must prove:
// two defects under different fingerprints, a live fingerprint
// suggestion (occurrences 3, a carried proposed_by attribution), a
// scope suggestion, one registry alias, and two comments.
var oldShapeSeed00055 = []string{
	`INSERT INTO orgs (id) VALUES ('org_00000000000000000000000001')`,
	`INSERT INTO projects (id) VALUES ('proj_seed_1')`,
	`INSERT INTO test_cases (id) VALUES ('case_seed_1')`,
	`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences, last_occurrence_at, signature, message_key, match_source, root_cause_key)
	 VALUES ('dfc_seed_0001', 'org_00000000000000000000000001', 'proj_seed_1', 'NPE on checkout', 'known', 'product', 'user:u1', 100, 200, 'AAA111', 'NPE at checkout', 7, 200, 'sig-1', 'mk-1', 'computed', 'rc-1')`,
	`INSERT INTO defects (id, org_id, project_id, title, state, category, created_by, created_at, updated_at, fingerprint, message, occurrences, match_source)
	 VALUES ('dfc_seed_0002', 'org_00000000000000000000000001', 'proj_seed_1', 'Flaky login', 'new', 'test', 'user:u1', 110, 210, 'BBB222', 'timeout waiting login', 2, 'computed')`,
	`INSERT INTO triage_suggestions (id, org_id, project_id, kind, fingerprint, category, state, occurrences, first_seen_at, last_seen_at, updated_at, signature, root_cause_key, proposed_by)
	 VALUES ('sug_seed_0001', 'org_00000000000000000000000001', 'proj_seed_1', 'fingerprint', 'AAA111', 'product', 'open', 3, 100, 200, 200, 'sig-1', 'rc-1', 'message')`,
	`INSERT INTO triage_suggestions (id, org_id, project_id, kind, defect_id, case_id, category, state, occurrences, first_seen_at, last_seen_at, updated_at)
	 VALUES ('sug_seed_0002', 'org_00000000000000000000000001', 'proj_seed_1', 'scope', 'dfc_seed_0002', 'case_seed_1', 'product', 'open', 1, 110, 210, 210)`,
	`INSERT INTO defect_fingerprint_aliases (project_id, fingerprint, defect_id, org_id, source, created_by, created_at)
	 VALUES ('proj_seed_1', 'AAA111', 'dfc_seed_0001', 'org_00000000000000000000000001', 'confirm-into', 'user:u1', 150)`,
	`INSERT INTO case_comments (id, org_id, project_id, case_id, author, author_name, body, created_at)
	 VALUES ('cmt_seed_0001', 'org_00000000000000000000000001', 'proj_seed_1', 'case_seed_1', 'user:u1', 'Ada', 'first root', 300)`,
	`INSERT INTO case_comments (id, org_id, project_id, case_id, author, author_name, body, created_at, deleted_at, deleted_by)
	 VALUES ('cmt_seed_0002', 'org_00000000000000000000000001', 'proj_seed_1', 'case_seed_1', 'user:u2', 'Bob', 'deleted placeholder', 310, 320, 'user:admin')`,
}

// TestUpgrade00055TypedFpColumns is the missing upgrade-path test: an
// old-shape database migrates up through 00055 and every typed surface
// answers — the exact replay of the demo failure plus the queries that
// would have broken right behind it.
func TestUpgrade00055TypedFpColumns(t *testing.T) {
	ctx := context.Background()
	d := buildOldShapeDB(t, scratchDBPath(t))
	defer d.Close()

	// The upgrade itself: only 00055 is pending (everything else is
	// stamped), so this run IS the upgraded-database path.
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	// Own top: a later migration may need a table this hand-built fixture never had.
	if _, err := provider.UpTo(ctx, 55); err != nil {
		t.Fatalf("migrate up (the demo's break): %v", err)
	}

	// --- shape: the four columns exist with the fresh defaults, the
	// registry PK is typed, and the fresh column ORDER is preserved
	// (the recreate mirrors the base CREATEs, not an ALTER append).
	assertColumnInfo(t, d, "defects", "fp_type", 10, "TEXT", 1, "'top'")
	assertColumnInfo(t, d, "triage_suggestions", "fp_type", 35, "TEXT", 1, "'top'")
	assertColumnInfo(t, d, "case_comments", "parent_id", 7, "TEXT", 0, "")
	assertColumnInfo(t, d, "defect_fingerprint_aliases", "fp_type", 1, "TEXT", 1, "'top'")
	for _, c := range []struct {
		col string
		pk  int
	}{
		{"project_id", 1}, {"fp_type", 2}, {"fingerprint", 3},
	} {
		assertColumnInfo(t, d, "defect_fingerprint_aliases", c.col, -1, "", -1, "")
		row := d.Read.QueryRowContext(ctx,
			"SELECT pk FROM pragma_table_info('defect_fingerprint_aliases') WHERE name = ?", c.col)
		var pk int
		if err := row.Scan(&pk); err != nil || pk != c.pk {
			t.Fatalf("alias PK part %s: got pk=%d err=%v, want %d (the typed registry key)", c.col, pk, err, c.pk)
		}
	}

	// --- data survival: nothing the migration touches is lost, the
	// typed columns land on their documented backfill values.
	var n int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM defects`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("defects survived: count=%d err=%v, want 2", n, err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM triage_suggestions`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("suggestions survived: count=%d err=%v, want 2", n, err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM case_comments`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("comments survived: count=%d err=%v, want 2", n, err)
	}
	var fp, fpType, rc string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT fingerprint, fp_type, root_cause_key FROM defects WHERE id = 'dfc_seed_0001'`).
		Scan(&fp, &fpType, &rc); err != nil || fp != "AAA111" || fpType != "top" || rc != "rc-1" {
		t.Fatalf("defect row after upgrade: fp=%q fp_type=%q rc=%q err=%v — want AAA111/top/rc-1 (backfill 'top', data intact)", fp, fpType, rc, err)
	}
	var proposed string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT proposed_by FROM triage_suggestions WHERE id = 'sug_seed_0001'`).Scan(&proposed); err != nil || proposed != "message" {
		t.Fatalf("suggestion proposed_by after upgrade: %q err=%v — the copy must carry 00054's column", proposed, err)
	}
	var parentID *string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT parent_id FROM case_comments WHERE id = 'cmt_seed_0001'`).Scan(&parentID); err != nil || parentID != nil {
		t.Fatalf("comment parent_id after upgrade: %v err=%v — pre-thread comments are roots (NULL)", parentID, err)
	}

	// --- THE DEMO REPLAY: the defects list projection (triage/defects.go
	// defectCols) answers on the upgraded database.
	rows, err := d.Read.QueryContext(ctx, `
		SELECT id, project_id, title, state, category, COALESCE(fingerprint,''),
		       COALESCE(fp_type,'top'), COALESCE(message,'')
		FROM defects
		WHERE project_id = 'proj_seed_1'
		ORDER BY created_at`)
	if err != nil {
		t.Fatalf("defects list (the demo's exact failure): %v", err)
	}
	defer rows.Close()
	var listed int
	for rows.Next() {
		var id, pid, title, state, category, fingerprint, typ, message string
		if err := rows.Scan(&id, &pid, &title, &state, &category, &fingerprint, &typ, &message); err != nil {
			t.Fatalf("scan defects list: %v", err)
		}
		if typ != "top" {
			t.Fatalf("defect %s listed with fp_type=%q, want 'top'", id, typ)
		}
		listed++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("defects list rows: %v", err)
	}
	if listed != 2 {
		t.Fatalf("defects list returned %d rows, want 2", listed)
	}

	// --- the matcher replay (triage/matcher.go): the typed ON CONFLICT
	// target. A 'top' re-failure BUMPS the live row; the SAME shape
	// under 'bottom' mints a NEW row — the typed-world law the old
	// untyped unique index made impossible (both a wrong bump and an
	// unmatchable conflict target).
	bump := `
		INSERT INTO triage_suggestions
			(id, org_id, project_id, kind, fingerprint, fp_type, category, state,
			 occurrences, first_seen_at, last_seen_at, updated_at)
		VALUES ('sug_replay_top', 'org_00000000000000000000000001', 'proj_seed_1',
			'fingerprint', 'AAA111', 'top', 'product', 'open', 1, 250, 250, 250)
		ON CONFLICT (project_id, fp_type, fingerprint)
		WHERE kind = 'fingerprint' AND state IN ('open', 'dismissed')
		DO UPDATE SET occurrences = triage_suggestions.occurrences + 1,
		              last_seen_at = excluded.last_seen_at,
		              updated_at = excluded.updated_at`
	if _, err := d.Write.ExecContext(ctx, bump); err != nil {
		t.Fatalf("matcher upsert (typed uq_suggestions_live_fp): %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT occurrences FROM triage_suggestions WHERE id = 'sug_seed_0001'`).Scan(&n); err != nil || n != 4 {
		t.Fatalf("sticky bump: occurrences=%d err=%v, want 4 (3 seeded + 1 bump)", n, err)
	}
	mint := strings.ReplaceAll(bump, "sug_replay_top", "sug_replay_bottom")
	mint = strings.ReplaceAll(mint, "'top', 'product'", "'bottom', 'product'")
	mint = strings.Replace(mint, "VALUES", "VALUES", 1)
	if _, err := d.Write.ExecContext(ctx, mint); err != nil {
		t.Fatalf("matcher mint under another type (the typed-world law): %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM triage_suggestions WHERE fingerprint = 'AAA111' AND fp_type = 'bottom'`).
		Scan(&n); err != nil || n != 1 {
		t.Fatalf("bottom-type mint: count=%d err=%v, want 1", n, err)
	}

	// --- the registry replay (triage/fingerprint_aliases.go): the
	// typed-PK upsert, reclaiming the alias for another defect with
	// the 'attach' source tier the old CHECK rejected.
	if _, err := d.Write.ExecContext(ctx, `
		INSERT INTO defect_fingerprint_aliases
			(project_id, fp_type, fingerprint, defect_id, org_id, source, created_by, created_at)
		VALUES ('proj_seed_1', 'top', 'AAA111', 'dfc_seed_0002',
			'org_00000000000000000000000001', 'attach', 'user:u2', 260)
		ON CONFLICT (project_id, fp_type, fingerprint)
		DO UPDATE SET defect_id = excluded.defect_id, source = excluded.source`); err != nil {
		t.Fatalf("alias upsert (typed registry PK + 'attach' tier): %v", err)
	}
	var defectID, source string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT defect_id, source FROM defect_fingerprint_aliases
		 WHERE project_id = 'proj_seed_1' AND fp_type = 'top' AND fingerprint = 'AAA111'`).
		Scan(&defectID, &source); err != nil || defectID != "dfc_seed_0002" || source != "attach" {
		t.Fatalf("alias after upsert: defect=%q source=%q err=%v — want dfc_seed_0002/attach", defectID, source, err)
	}

	// --- the categories replay (triage/categories.go): kind='category'
	// writes and their idempotence index — both impossible on the old
	// CHECK/shape.
	if _, err := d.Write.ExecContext(ctx, `
		INSERT INTO triage_suggestions
			(id, org_id, project_id, kind, title, draft_message_re, draft_trace_re,
			 category, state, occurrences, first_seen_at, last_seen_at, updated_at)
		VALUES ('sug_replay_cat', 'org_00000000000000000000000001', 'proj_seed_1',
			'category', 'Broken auth', '.*login failed.*', '', 'product', 'open', 1, 270, 270, 270)
		ON CONFLICT (project_id, title, draft_message_re, draft_trace_re)
		WHERE kind = 'category'
		DO NOTHING`); err != nil {
		t.Fatalf("category import write (kind CHECK + uq_suggestions_category): %v", err)
	}

	// --- the threads replay (the case view): a reply attaches to a
	// pre-thread root through the new self-FK.
	if _, err := d.Write.ExecContext(ctx, `
		INSERT INTO case_comments
			(id, org_id, project_id, case_id, author, author_name, body, parent_id, created_at)
		VALUES ('cmt_replay_0001', 'org_00000000000000000000000001', 'proj_seed_1',
			'case_seed_1', 'user:u2', 'Bob', 'a reply', 'cmt_seed_0001', 330)`); err != nil {
		t.Fatalf("threaded reply insert (case_comments.parent_id): %v", err)
	}

	// --- FK hygiene: the recreate dropped and rebuilt four tables under
	// foreign_keys=OFF — no orphan may survive it.
	if fkrows, err := d.Read.QueryContext(ctx, `PRAGMA foreign_key_check`); err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	} else {
		defer fkrows.Close()
		if fkrows.Next() {
			t.Fatalf("foreign_key_check reported orphans after the upgrade dance")
		}
		if err := fkrows.Err(); err != nil {
			t.Fatal(err)
		}
	}
}

// TestUpgrade00055MidFileCrashResumes proves the crash story
// empirically, not by claim (review must-fix 1): the sqlite twin runs
// autocommit-per-statement under NO TRANSACTION, so its per-table
// BEGIN IMMEDIATE/COMMIT blocks are the only atomicity — this test
// executes the REAL migration's statements one by one on a dedicated
// connection, DIES at the worst gap (right after the
// triage_suggestions DROP, with the copy sitting in _new inside the
// open transaction), closes the connection without committing — the
// crash — and then re-runs 00055 through goose. The per-block
// transaction must have rolled the block back (table restored, _new
// gone, earlier committed blocks intact) and the re-run must converge
// with every seeded row alive. Before the fix, the autocommitted DROP
// left the table gone with _new holding the only copy — unrecoverable.
func TestUpgrade00055MidFileCrashResumes(t *testing.T) {
	ctx := context.Background()
	dbPath := scratchDBPath(t)
	d := buildOldShapeDB(t, dbPath)
	defer d.Close()

	// The real file, statement-split the way goose runs it (comments
	// stripped — they carry semicolons — then split on statement
	// terminators at line ends).
	raw, err := fs.ReadFile(migrationsFSForTest(t), "00055_upgrade_typed_fp_columns.sqlite.sql")
	if err != nil {
		t.Fatalf("read 00055: %v", err)
	}
	stmts := splitMigrationStatements(string(raw))
	if len(stmts) < 30 {
		t.Fatalf("statement split found %d statements — broken parser", len(stmts))
	}

	// Dedicated single connection (the migration's own execution shape:
	// one serialized writer), foreign_keys per-connection — the prefix
	// includes the file's own PRAGMA.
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
		if strings.TrimSpace(st) == "DROP TABLE triage_suggestions" {
			stopped = true // the crash lands HERE: tx open, copy in _new, table dropped
			break
		}
	}
	if !stopped {
		t.Fatalf("never reached the crash point — the migration text changed; update the marker statement")
	}
	// THE CRASH: close the connection with the per-block transaction
	// open and uncommitted. SQLite's recovery is the rollback.
	if err := crash.Close(); err != nil {
		t.Fatalf("crash close: %v", err)
	}

	// --- the crash state: the open block rolled back whole — the table
	// is BACK (this is the assertion the pre-fix version could not
	// make: the autocommitted DROP had already eaten it), the _new copy
	// is gone, the data survived, and the earlier committed block
	// (defects) stayed all-new.
	var n int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM triage_suggestions`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("after crash: triage_suggestions count=%d err=%v, want 2 — the per-block transaction must roll the DROP back", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE name = 'triage_suggestions_new'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after crash: triage_suggestions_new exists (count=%d err=%v) — the uncommitted CREATE must be rolled back", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('defects') WHERE name = 'fp_type'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("after crash: defects.fp_type count=%d err=%v, want 1 — the committed defects block must survive", n, err)
	}

	// --- the re-run: goose applies 00055 on the crashed database and
	// it converges — no manual repair, no leftover to clean.
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	// Own top: a later migration may need a table this hand-built fixture never had.
	if _, err := provider.UpTo(ctx, 55); err != nil {
		t.Fatalf("re-run after crash (resumability): %v", err)
	}
	for _, c := range []struct {
		table string
		want  int
	}{
		{"defects", 2}, {"triage_suggestions", 2}, {"defect_fingerprint_aliases", 1}, {"case_comments", 2},
	} {
		if err := d.Read.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+c.table).Scan(&n); err != nil || n != c.want {
			t.Fatalf("after re-run: %s count=%d err=%v, want %d", c.table, n, err, c.want)
		}
	}
	assertColumnInfo(t, d, "triage_suggestions", "fp_type", 35, "TEXT", 1, "'top'")
	var fpType string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT fp_type FROM triage_suggestions WHERE id = 'sug_seed_0001'`).Scan(&fpType); err != nil || fpType != "top" {
		t.Fatalf("after re-run: seeded suggestion fp_type=%q err=%v — data re-converged to 'top'", fpType, err)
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

// buildOldShapeDB opens a scratch database, creates the pre-00055
// world (old-shape tables + seeds) and stamps goose through every
// embedded version except 00055 — the authentic starting state of an
// upgraded database, shared by the upgrade and crash tests.
func buildOldShapeDB(t *testing.T, dbPath string) *db.DB {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	for _, stmt := range append(oldShape00055, oldShapeSeed00055...) {
		if _, err := d.Write.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("fixture: %v\n  %s", err, firstLine(stmt))
		}
	}
	stampAppliedVersionsExcept00055(t, d)
	return d
}

// splitMigrationStatements renders a goose SQL migration as the
// statement list its runner executes: annotations and comments out
// (comments carry semicolons that would split mid-prose), statements
// split on their terminating semicolon at a line end.
func splitMigrationStatements(src string) []string {
	body := normCommentRe.ReplaceAllString(src, "")
	body = reSplitSemi.ReplaceAllString(body, ";\x00")
	var out []string
	for _, st := range strings.Split(body, "\x00") {
		st = strings.TrimSuffix(strings.TrimSpace(st), ";")
		if st != "" {
			out = append(out, st)
		}
	}
	return out
}

// TestFreshSchemaUnchangedBy00055 pins the fresh-install law: 00055
// also runs on fresh databases (goose applies every pending version),
// so it must leave the fresh schema semantically IDENTICAL to a chain
// without it. sqlite_master SQL text is compared after normalization
// (comments, identifier quotes, whitespace, ALTER-append spacing) —
// object sets, columns, constraints and indexes must not drift.
func TestFreshSchemaUnchangedBy00055(t *testing.T) {
	with55 := freshMigrateTo(t, scratchDBPath(t), migrationsFSForTest(t))
	defer with55.Close()

	mfs, err := db.MigrationsFS(db.DialectSQLite)
	if err != nil {
		t.Fatal(err)
	}
	rdfs, ok := mfs.(fs.ReadDirFS)
	if !ok {
		t.Fatalf("migrations fs does not implement ReadDirFS — the filter needs directory listings")
	}
	without55 := freshMigrateTo(t, scratchDBPath(t), skipMigrations{ReadDirFS: rdfs, prefixes: []string{"00055_upgrade_typed_fp_columns"}})
	defer without55.Close()

	a := schemaDump(t, without55)
	b := schemaDump(t, with55)
	if len(a) == 0 || len(a) != len(b) {
		t.Fatalf("schema object counts differ: without55=%d with55=%d (empty dump is a broken test)", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("00055 changed the fresh schema:\n  without: %s\n  with:    %s", a[i], b[i])
		}
	}
}

// --- helpers -------------------------------------------------------------

// scratchDBPath gives each caller its own temp-file database.
func scratchDBPath(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "t.sqlite3")
}

// firstLine renders a fixture statement's first line for failure messages.
func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// stampAppliedVersionsExcept00055 marks every embedded migration BELOW
// 00055 as applied — the authentic pre-00055 database state (goose's
// own table shape, from goose's sqlite3 store dialect). Versions ABOVE
// 55 are NOT stamped: the specimen's old-shape tables predate them
// too, and stamping them would make the pending 00055 an out-of-order
// migration (goose refuses versions lower than the database's max —
// add-custom-patterns added 00056/00057 above and surfaced this).
func stampAppliedVersionsExcept00055(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, `CREATE TABLE goose_db_version (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		version_id INTEGER NOT NULL,
		is_applied INTEGER NOT NULL,
		tstamp TIMESTAMP DEFAULT (datetime('now')))`,
	); err != nil {
		t.Fatalf("goose table: %v", err)
	}
	seen := map[int]bool{}
	// Version 0 first: goose itself inserts it when it creates the table
	// (its existence check probes version 0 on dialects without a
	// TableExists query), and every real goose-created database has it.
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO goose_db_version (version_id, is_applied) VALUES (0, 1)`); err != nil {
		t.Fatalf("stamp version 0: %v", err)
	}
	for _, v := range embeddedVersions(t) {
		if v >= 55 || seen[v] {
			continue // 00055 stays pending; later versions never ran on this vintage
		}
		seen[v] = true
		if _, err := d.Write.ExecContext(ctx,
			`INSERT INTO goose_db_version (version_id, is_applied) VALUES (?, 1)`, v); err != nil {
			t.Fatalf("stamp %d: %v", v, err)
		}
	}
}

// embeddedVersions lists the migration version numbers visible to the
// SQLite dialect (dialect twins collapse to one number).
func embeddedVersions(t *testing.T) []int {
	t.Helper()
	mfs := migrationsFSForTest(t)
	ents, err := fs.ReadDir(mfs, ".")
	if err != nil {
		t.Fatalf("read migrations fs: %v", err)
	}
	var out []int
	for _, e := range ents {
		name := e.Name()
		i := strings.IndexByte(name, '_')
		if i <= 0 {
			continue
		}
		v, err := strconv.Atoi(name[:i])
		if err != nil {
			continue
		}
		out = append(out, v)
	}
	if len(out) < 40 {
		t.Fatalf("migration fs scan found %d versions — broken", len(out))
	}
	return out
}

// assertColumnInfo pins one pragma_table_info row; cid -1 skips the
// position check, notnull/-1 the nullability check, default "" the
// default check.
func assertColumnInfo(t *testing.T, d *db.DB, table, column string, wantCid int, wantType string, wantNotnull int, wantDefault string) {
	t.Helper()
	var cid, notnull, pk int
	var typ, dflt sql.NullString
	err := d.Read.QueryRowContext(context.Background(),
		"SELECT cid, type, `notnull`, dflt_value, pk FROM pragma_table_info(?) WHERE name = ?",
		table, column).Scan(&cid, &typ, &notnull, &dflt, &pk)
	if err != nil {
		t.Fatalf("%s.%s missing after upgrade: %v", table, column, err)
	}
	if wantCid >= 0 && cid != wantCid {
		t.Fatalf("%s.%s at cid %d, want %d (the fresh-shape column order)", table, column, cid, wantCid)
	}
	if wantType != "" && typ.String != wantType {
		t.Fatalf("%s.%s type %q, want %q", table, column, typ.String, wantType)
	}
	if wantNotnull >= 0 && notnull != wantNotnull {
		t.Fatalf("%s.%s notnull %d, want %d", table, column, notnull, wantNotnull)
	}
	if wantDefault != "" && dflt.String != wantDefault {
		t.Fatalf("%s.%s default %q, want %q", table, column, dflt.String, wantDefault)
	}
}

// schemaDump renders the whole schema (sans engine internals and goose's
// bookkeeping) as normalized, comparable lines.
func schemaDump(t *testing.T, d *db.DB) []string {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT type || '|' || name || '|' || COALESCE(sql, '') FROM sqlite_master
		 WHERE name NOT LIKE 'sqlite_%' AND name != 'goose_db_version'
		 ORDER BY type, name`)
	if err != nil {
		t.Fatalf("schema dump: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatalf("scan dump: %v", err)
		}
		out = append(out, normalizeSchemaSQL(line))
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("dump rows: %v", err)
	}
	return out
}

var (
	normCommentRe = regexp.MustCompile(`--[^\n]*`)
	normSpaceRe   = regexp.MustCompile(`\s+`)
	reSplitSemi   = regexp.MustCompile(`;\s*\n`)
)

// normalizeSchemaSQL strips what the dance legitimately perturbs:
// comments, identifier quotes from ALTER RENAME, whitespace runs, and
// the stray spacing ALTER ADD COLUMN leaves around the punctuation of
// appended columns (", col" / " )"). Everything semantic (names,
// types, constraints, key order, partial WHERE clauses) survives the
// normalization byte-for-byte — and the transform is deterministic, so
// literals normalize identically on both sides.
func normalizeSchemaSQL(s string) string {
	s = normCommentRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, `"`, "")
	s = normSpaceRe.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, " ,", ",")
	s = strings.ReplaceAll(s, " )", ")")
	s = strings.ReplaceAll(s, "( ", "(")
	return strings.TrimSpace(s)
}

// freshMigrateTo opens a scratch database and runs the full chain.
func freshMigrateTo(t *testing.T, dbPath string, mfs fs.FS) *db.DB {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, mfs)
	if err != nil {
		_ = d.Close() // an abort path: the setup's own error is fatal on the next line; the close only releases the pools (fix-lint-gosec, R-LG-2)
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		_ = d.Close() // an abort path: the setup's own error is fatal on the next line; the close only releases the pools (fix-lint-gosec, R-LG-2)
		t.Fatalf("fresh migrate: %v", err)
	}
	return d
}

// skipMigrations hides files whose base name starts with any prefix.
type skipMigrations struct {
	fs.ReadDirFS
	prefixes []string
}

func (s skipMigrations) skip(name string) bool {
	base := path.Base(name)
	for _, p := range s.prefixes {
		if strings.HasPrefix(base, p) {
			return true
		}
	}
	return false
}

func (s skipMigrations) Open(name string) (fs.File, error) {
	if s.skip(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return s.ReadDirFS.Open(name)
}

func (s skipMigrations) ReadDir(name string) ([]fs.DirEntry, error) {
	ents, err := s.ReadDirFS.ReadDir(name)
	if err != nil {
		return nil, err
	}
	out := ents[:0]
	for _, e := range ents {
		if !s.skip(e.Name()) {
			out = append(out, e)
		}
	}
	return out, nil
}
