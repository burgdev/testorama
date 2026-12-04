package db_test

// upgrade_00059_test.go — the JS detector table's migration regression
// ITs (openspec add-js-detector-runtime, task 4, Zone C: the table):
//
//  1. TestUpgrade00059TwinsAndShape — the dialect twins are each visible
//     to their own engine only, and the applied shape is the spec's DDL:
//     the four-part key under the PARTIAL unique index, the suffix index,
//     the generations' single-active index, the immutability trigger.
//
//  2. TestUpgrade00059MidFileCrashResumes — the crash story on BOTH
//     paths (the 00057 law, ONE block): the Up walk dies inside the open
//     BEGIN IMMEDIATE right after the trigger (the most work done), the
//     connection closes uncommitted, nothing of 00059 survives, and goose
//     re-runs it whole; the Down walk dies after the first DROP TABLE,
//     the full surface is restored, and goose's Down converges.
//
//  3. TestUpgrade00059DownRoundTrip — both tables, their indexes and the
//     trigger drop whole; the re-Up converges (data is not preserved —
//     the authoring surface's to re-create; the fingerprint tables are
//     untouched).
//
//  4. TestJSDetectorKey — the four-part key's laws: a second org's same
//     slug is another key; the same org's duplicate is refused; a
//     soft-deleted slug is REUSABLE and the re-create mints a NEW row id
//     (the slug-reuse ruling — the host-side domain tag embeds the row
//     id, so the new row's hashes can never match the old rows'); the
//     org tier's owner IS the org (the CHECK); a dotted slug is refused
//     (one detector declares exactly ONE type); the tier vocabulary.
//
//  5. TestJSDetectorGenerationsImmutable — the storage-layer laws: an
//     UPDATE naming a content column FAILS (the trigger) while a
//     lifecycle-only UPDATE passes; each state carries its stamps (the
//     CHECK); at most ONE active generation per detector; a detector with
//     history refuses a hard delete (NO cascade); the generations survive
//     the detector's soft delete.
//
//  6. TestJSDetectorGenerationsSurfaceIsImmutable — the sqlc surface IS
//     the law: the SQL-text oracle (every UPDATE of the generations
//     table names ONLY lifecycle columns; no DELETE on either table),
//     then the behavioural one through the generated code — the
//     transitions are compare-and-sets (1 then 0), the content is
//     byte-identical across the lifecycle, the trail survives the soft
//     delete, the key read and the DET- suffix probe answer.
//
//  7. TestUpgrade00059PostgresTwin — the Postgres half (embedded
//     Postgres; skips when docker is unavailable — the SQLite suite
//     covers the same DDL laws): the shape, the key laws, the trigger,
//     the sqlc surface under $n rebinding, the Down round-trip with the
//     function dropped by name.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
)

const (
	orgOne = "org_00000000000000000000000001" // the migration-seeded default org
	orgTwo = "org_00000000000000000000000002"
)

// detID / dgnID mint grammar-shaped fixture ids: the prefix + a 26-char
// Crockford body whose LAST 7 chars render n — the DET-<last7> reader
// form the suffix probe answers (detSuffix).
func detID(n int) string     { return "det_" + "01JSDET" + fmt.Sprintf("%019d", n) }
func dgnID(n int) string     { return "dgn_" + "01JSDGN" + fmt.Sprintf("%019d", n) }
func detSuffix(n int) string { return fmt.Sprintf("%07d", n) }

// seedOrgTwo adds the second org the cross-org key laws need (the
// default org is seeded by 00001).
const seedOrgTwo = `INSERT INTO orgs (id, slug, name, created_at) VALUES ('` + orgTwo + `', 'org-two', 'Org Two', 1)`

// newMigratedDB opens a scratch SQLite database, migrates to the top and
// returns it with a goose provider for the walk-downs.
func newMigratedDB(t *testing.T) (*db.DB, *goose.Provider) {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+scratchDBPath(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	return d, provider
}

// count runs a scalar COUNT query.
func count(t *testing.T, d *db.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", firstLine(query), err)
	}
	return n
}

// --- 1. the twins and the shape ------------------------------------------

func TestUpgrade00059TwinsAndShape(t *testing.T) {
	// each engine sees its own twin and NOT the other's
	for dialect, twins := range map[string][2]string{
		db.DialectSQLite:   {"00059_js_detectors.sqlite.sql", "00059_js_detectors.postgres.sql"},
		db.DialectPostgres: {"00059_js_detectors.postgres.sql", "00059_js_detectors.sqlite.sql"},
	} {
		want, hidden := twins[0], twins[1]
		mfs, err := db.MigrationsFS(dialect)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fs.ReadFile(mfs, want); err != nil {
			t.Errorf("%s: its own twin %s is not visible: %v", dialect, want, err)
		}
		if _, err := fs.ReadFile(mfs, hidden); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("%s: the other engine's twin %s must be hidden, got err=%v", dialect, hidden, err)
		}
	}

	d, _ := newMigratedDB(t)
	ctx := context.Background()
	// the two tables and their four indexes + the trigger, by name
	for _, name := range []string{
		"js_detectors", "js_detector_generations",
		"uq_js_detectors_key", "ix_js_detectors_suffix",
		"uq_js_detector_generations_active", "ix_js_detector_generations_detector",
		"trg_js_detector_generations_immutable",
	} {
		if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name); n != 1 {
			t.Errorf("sqlite_master: %s count=%d, want 1", name, n)
		}
	}
	// THE KEY IS PARTIAL: unique among LIVE rows only
	var idxSQL string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE name = 'uq_js_detectors_key'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "(org_id, tier, owner_id, slug)") ||
		!strings.Contains(idxSQL, "WHERE deleted_at IS NULL") {
		t.Fatalf("uq_js_detectors_key is the partial four-part key: %q err=%v", idxSQL, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE name = 'uq_js_detector_generations_active'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "(detector_id)") || !strings.Contains(idxSQL, "WHERE state = 'active'") {
		t.Fatalf("the single-active index: %q err=%v", idxSQL, err)
	}
	// THE SUFFIX INDEX is 00053's expression verbatim
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE name = 'ix_js_detectors_suffix'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "UPPER(SUBSTR(id, LENGTH(id) - 6, 7))") {
		t.Fatalf("the DET- suffix index: %q err=%v", idxSQL, err)
	}
	// THE TRIGGER guards exactly the content columns
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE name = 'trg_js_detector_generations_immutable'`).Scan(&idxSQL); err != nil ||
		!strings.Contains(idxSQL, "BEFORE UPDATE OF id, detector_id, org_id, code, code_hash, created_by, created_at") {
		t.Fatalf("the immutability trigger: %q err=%v", idxSQL, err)
	}
	// the column shapes: 12 / 13 columns, the nullables
	if n := count(t, d, `SELECT COUNT(*) FROM pragma_table_info('js_detectors')`); n != 12 {
		t.Errorf("js_detectors columns: %d, want 12", n)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM pragma_table_info('js_detector_generations')`); n != 13 {
		t.Errorf("js_detector_generations columns: %d, want 13", n)
	}
	// foreign keys are intact after the file (no PRAGMA dance left them off)
	if fkrows, err := d.Read.QueryContext(ctx, `PRAGMA foreign_key_check`); err != nil {
		t.Fatalf("foreign_key_check: %v", err)
	} else {
		// The close is deferred AFTER the probe: the explicit close that
		// stood here ran BEFORE Next, so the check read a closed cursor and
		// was vacuous.
		defer fkrows.Close()
		if fkrows.Next() {
			t.Fatal("foreign_key_check reported orphans on a fresh chain")
		}
		if err := fkrows.Err(); err != nil {
			t.Fatal(err)
		}
	}
}

// --- 2. the crash story, both paths ---------------------------------------

// splitGooseStatements renders a goose SQL migration as the statement
// list its runner executes — like splitMigrationStatements, but
// TRIGGER-AWARE: a `-- +goose StatementBegin … StatementEnd` span is
// ONE statement (its body carries semicolons the naive splitter would
// cut on). Annotations, comment lines and blank lines are dropped.
func splitGooseStatements(src string) []string {
	var out []string
	var cur []string
	inBlock := false
	flush := func() {
		st := strings.TrimSuffix(strings.TrimSpace(strings.Join(cur, "\n")), ";")
		if st != "" {
			out = append(out, st)
		}
		cur = nil
	}
	for _, line := range strings.Split(src, "\n") {
		tr := strings.TrimSpace(line)
		switch {
		case tr == "-- +goose StatementBegin":
			flush()
			inBlock = true
		case tr == "-- +goose StatementEnd":
			inBlock = false
			st := strings.TrimSpace(strings.Join(cur, "\n"))
			if st != "" {
				out = append(out, st)
			}
			cur = nil
		case inBlock:
			cur = append(cur, line)
		case strings.HasPrefix(tr, "--") || tr == "":
			// annotation, comment or blank line
		default:
			cur = append(cur, line)
			if strings.HasSuffix(tr, ";") {
				flush()
			}
		}
	}
	flush()
	return out
}

// upDownSections splits a migration file at the Down marker.
func upDownSections(t *testing.T, raw string) (up, down string) {
	t.Helper()
	const marker = "-- +goose Down"
	i := strings.Index(raw, marker)
	if i < 0 {
		t.Fatal("the file has no Down marker")
	}
	return raw[:i], raw[i+len(marker):]
}

// walkUntil executes statements one by one on a dedicated single
// connection (the migration's own execution shape) and STOPS — the
// crash — right after the first statement with the given prefix,
// closing the connection with whatever transaction is open uncommitted.
func walkUntil(t *testing.T, dbPath string, stmts []string, crashAfterPrefix string) {
	t.Helper()
	ctx := context.Background()
	crash, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open crash conn: %v", err)
	}
	crash.SetMaxOpenConns(1)
	stopped := false
	for _, st := range stmts {
		if _, err := crash.ExecContext(ctx, st); err != nil {
			t.Fatalf("prefix exec %q: %v", firstLine(st), err)
		}
		if strings.HasPrefix(st, crashAfterPrefix) {
			stopped = true
			break
		}
	}
	if !stopped {
		_ = crash.Close()
		t.Fatalf("never reached the crash point %q — the migration text changed; update the marker", crashAfterPrefix)
	}
	if err := crash.Close(); err != nil {
		t.Fatalf("crash close: %v", err)
	}
}

func TestUpgrade00059MidFileCrashResumes(t *testing.T) {
	ctx := context.Background()
	raw, err := fs.ReadFile(migrationsFSForTest(t), "00059_js_detectors.sqlite.sql")
	if err != nil {
		t.Fatalf("read 00059: %v", err)
	}
	up, down := upDownSections(t, string(raw))
	upStmts := splitGooseStatements(up)
	downStmts := splitGooseStatements(down)
	// BEGIN, 2×CREATE TABLE, 4×CREATE INDEX, the trigger, COMMIT — and
	// BEGIN, DROP TRIGGER, 2×DROP TABLE, COMMIT
	// 10 up (the delete-guard trigger's StatementBegin/End body is ONE
	// statement) / 6 down (its DROP TRIGGER); the split is pinned so a
	// parser drift fails loudly
	if len(upStmts) != 10 || len(downStmts) != 6 {
		t.Fatalf("statement split: up=%d down=%d, want 10/6 — broken parser or changed file", len(upStmts), len(downStmts))
	}
	if upStmts[0] != "BEGIN IMMEDIATE" || upStmts[len(upStmts)-1] != "COMMIT" {
		t.Fatalf("the Up must be ONE BEGIN IMMEDIATE … COMMIT block, got %q … %q", upStmts[0], upStmts[len(upStmts)-1])
	}
	// the trigger is ONE statement (the StatementBegin span), body whole
	trig := upStmts[7]
	if !strings.HasPrefix(trig, "CREATE TRIGGER trg_js_detector_generations_immutable") || !strings.HasSuffix(trig, "END;") {
		t.Fatalf("the trigger statement is not whole: %q", trig)
	}

	// --- THE UP PATH: the edge of 00059, then the crash inside the open
	// block right after the trigger (the most work done)
	dbPath := scratchDBPath(t)
	d, err := db.Open(ctx, "sqlite://"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.UpTo(ctx, 58); err != nil {
		t.Fatalf("walk up to 00058: %v", err)
	}
	walkUntil(t, dbPath, upStmts, "CREATE TRIGGER")

	// the crash state: the open block rolled back WHOLE — no table, no
	// index, no trigger; the version is still 58
	for _, name := range []string{"js_detectors", "js_detector_generations", "trg_js_detector_generations_immutable", "trg_js_detector_generations_no_delete", "uq_js_detectors_key"} {
		if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name); n != 0 {
			t.Errorf("after the Up crash: %s survived (count=%d) — the block must roll back whole", name, n)
		}
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 58 {
		t.Fatalf("after the Up crash: version=%d err=%v, want 58", v, err)
	}
	// the re-run converges — no manual repair, no "already exists" (to
	// 00059's own top: later files are each their own cycle test's)
	if _, err := provider.UpTo(ctx, 59); err != nil {
		t.Fatalf("re-run after the Up crash (resumability): %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name IN ('js_detectors','js_detector_generations','trg_js_detector_generations_immutable','uq_js_detectors_key','ix_js_detectors_suffix','uq_js_detector_generations_active','ix_js_detector_generations_detector')`); n != 7 {
		t.Fatalf("after re-run: 00059 objects=%d, want 7", n)
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 59 {
		t.Fatalf("after re-run: version=%d err=%v, want 59", v, err)
	}

	// --- THE DOWN PATH: apply, then die after the first DROP TABLE
	// (the generations gone, the detectors and the trigger still inside
	// the open block)
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, created_at, updated_at)
		 VALUES (?, ?, 'org', ?, 'crash', 1, 1)`, detID(90), orgOne, orgOne); err != nil {
		t.Fatalf("seed a detector: %v", err)
	}
	if downStmts[0] != "BEGIN IMMEDIATE" || downStmts[1] != "DROP TRIGGER IF EXISTS trg_js_detector_generations_no_delete" ||
		downStmts[2] != "DROP TRIGGER IF EXISTS trg_js_detector_generations_immutable" ||
		downStmts[3] != "DROP TABLE IF EXISTS js_detector_generations" {
		t.Fatalf("the Down's shape changed: %q", downStmts)
	}
	walkUntil(t, dbPath, downStmts, "DROP TABLE IF EXISTS js_detector_generations")
	// the crash state: the FULL surface is back (tables, trigger, the row)
	for _, name := range []string{"js_detectors", "js_detector_generations", "trg_js_detector_generations_immutable", "trg_js_detector_generations_no_delete"} {
		if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name); n != 1 {
			t.Errorf("after the Down crash: %s count=%d, want 1 — the block must roll back whole", name, n)
		}
	}
	if n := count(t, d, `SELECT COUNT(*) FROM js_detectors`); n != 1 {
		t.Errorf("after the Down crash: the seeded row must survive, count=%d", n)
	}
	// goose's Down converges
	if _, err := provider.DownTo(ctx, 58); err != nil {
		t.Fatalf("down after the Down crash: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name LIKE '%js_detector%'`); n != 0 {
		t.Fatalf("after down: 00059 objects=%d, want 0", n)
	}
	// and the re-Up converges (fresh tables)
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name IN ('js_detectors','js_detector_generations','trg_js_detector_generations_immutable','uq_js_detectors_key','ix_js_detectors_suffix','uq_js_detector_generations_active','ix_js_detector_generations_detector')`); n != 7 {
		t.Fatalf("after re-up: 00059 objects=%d, want 7", n)
	}
}

// --- 3. the down round-trip -------------------------------------------------

func TestUpgrade00059DownRoundTrip(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, created_at, updated_at)
		 VALUES (?, ?, 'org', ?, 'roundtrip', 1, 1)`, detID(91), orgOne, orgOne); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, created_at)
		 VALUES (?, ?, ?, 'key(r)', 'h1', 1)`, dgnID(91), orgOne, detID(91)); err != nil {
		t.Fatalf("seed generation: %v", err)
	}
	if _, err := provider.DownTo(ctx, 58); err != nil {
		t.Fatalf("down 00059: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name LIKE '%js_detector%'`); n != 0 {
		t.Fatalf("after down: 00059 objects=%d, want 0 (both tables, their indexes, the trigger)", n)
	}
	// the rest of the chain is untouched
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'result_fp_parks'`); n != 1 {
		t.Fatalf("after down: 00058's parks table count=%d, want 1", n)
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 58 {
		t.Fatalf("after down: version=%d err=%v, want 58", v, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up after down: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name IN ('js_detectors','js_detector_generations','trg_js_detector_generations_immutable','uq_js_detectors_key','ix_js_detectors_suffix','uq_js_detector_generations_active','ix_js_detector_generations_detector')`); n != 7 {
		t.Fatalf("after re-up: 00059 objects=%d, want 7", n)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM js_detectors`); n != 0 {
		t.Fatalf("after re-up: the data is not preserved (count=%d) — the Down drops whole", n)
	}
}

// --- 4. the four-part key's laws ---------------------------------------------

func TestJSDetectorKey(t *testing.T) {
	d, _ := newMigratedDB(t)
	ctx := context.Background()
	exec := func(label, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	refused := func(label, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err == nil {
			t.Fatalf("%s: the statement must be refused", label)
		}
	}
	insert := `INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, created_at, updated_at)
	          VALUES (?, ?, ?, ?, ?, 1, 1)`
	if _, err := d.Write.ExecContext(ctx, seedOrgTwo); err != nil {
		t.Fatalf("seed org two: %v", err)
	}

	// THE KEY: (org, tier, owner, slug) — the org tier's owner is the org
	exec("org one's js:g.foo", insert, detID(1), orgOne, "org", orgOne, "foo")
	// a second org's same slug is ANOTHER key — never a conflict
	exec("org two's js:g.foo", insert, detID(2), orgTwo, "org", orgTwo, "foo")
	// the same org's duplicate is refused — at the same owner plane
	refused("org one's duplicate js:g.foo", insert, detID(3), orgOne, "org", orgOne, "foo")
	// ...and across the tiers of one org (the tier is part of the key
	// only when the owner differs; the same owner + slug under another
	// tier name is a different key — the key is the four-tuple)
	exec("org one's js:g.bar (another slug)", insert, detID(4), orgOne, "org", orgOne, "bar")
	exec("org one's project-tier foo (another owner)", insert, detID(5), orgOne, "project", "pro_01JSPRO0000000000000000001", "foo")
	refused("the same project's duplicate foo", insert, detID(6), orgOne, "project", "pro_01JSPRO0000000000000000001", "foo")

	// THE ORG TIER'S OWNER IS THE ORG (org_id always the owning org)
	refused("org tier with a foreign owner", insert, detID(7), orgOne, "org", orgTwo, "zed")
	// THE TIER VOCABULARY
	refused("an unknown tier", insert, detID(8), orgOne, "global", orgOne, "zed")
	// ONE DETECTOR DECLARES EXACTLY ONE TYPE: no dots in the slug
	refused("a dotted slug", insert, detID(9), orgOne, "org", orgOne, "foo.bar")
	refused("an empty slug", insert, detID(10), orgOne, "org", orgOne, "")
	// the org id must EXIST (the FK; foreign keys are on in the pool)
	refused("an unknown org", insert, detID(11), "org_000000000000000000000000FF", "org", "org_000000000000000000000000FF", "nope")

	// THE SOFT DELETE FREES THE KEY, the re-create mints a NEW row id
	exec("soft-delete org one's js:g.bar", `UPDATE js_detectors SET deleted_at = 5 WHERE id = ?`, detID(4))
	var newID string
	exec("re-create js:g.bar under the freed key", insert, detID(12), orgOne, "org", orgOne, "bar")
	newID = detID(12)
	if newID == detID(4) {
		t.Fatal("the re-create must mint a NEW row id")
	}
	// the old row is still there (soft), the key probe answers the NEW row
	if n := count(t, d, `SELECT COUNT(*) FROM js_detectors WHERE slug = 'bar'`); n != 2 {
		t.Fatalf("rows for the reused slug: %d, want 2 (the soft-deleted old + the new)", n)
	}
	var liveID string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT id FROM js_detectors WHERE org_id = ? AND tier = 'org' AND owner_id = ? AND slug = 'bar' AND deleted_at IS NULL`,
		orgOne, orgOne).Scan(&liveID); err != nil || liveID != newID {
		t.Fatalf("the live key read answers the NEW row: got %q err=%v, want %q", liveID, err, newID)
	}
	// a THIRD live row under the same key is refused again (the partial
	// index tracks the live rows only)
	refused("a second live js:g.bar", insert, detID(13), orgOne, "org", orgOne, "bar")

	// THE SUFFIX PROBE: DET-<last7> resolves the live row (00053's
	// expression — the index answers)
	var gotID string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT id FROM js_detectors WHERE org_id = ? AND UPPER(SUBSTR(id, LENGTH(id) - 6, 7)) = ? AND deleted_at IS NULL`,
		orgOne, detSuffix(12)).Scan(&gotID); err != nil || gotID != detID(12) {
		t.Fatalf("DET-%s resolves to the new row: got %q err=%v", detSuffix(12), gotID, err)
	}
	// a soft-deleted row's suffix does not resolve as live
	if err := d.Read.QueryRowContext(ctx,
		`SELECT id FROM js_detectors WHERE org_id = ? AND UPPER(SUBSTR(id, LENGTH(id) - 6, 7)) = ? AND deleted_at IS NULL`,
		orgOne, detSuffix(4)).Scan(&gotID); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("a soft-deleted DET-%s must not resolve as live: got %q err=%v", detSuffix(4), gotID, err)
	}
}

// --- 5. the generations' storage-layer laws --------------------------------

func TestJSDetectorGenerationsImmutable(t *testing.T) {
	d, _ := newMigratedDB(t)
	ctx := context.Background()
	exec := func(label, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err != nil {
			t.Fatalf("%s: %v", label, err)
		}
	}
	refusedWith := func(label, substr, stmt string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, stmt, args...); err == nil || !strings.Contains(err.Error(), substr) {
			t.Fatalf("%s: want a refusal naming %q, got err=%v", label, substr, err)
		}
	}
	exec("detector", `INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, created_at, updated_at)
		VALUES (?, ?, 'org', ?, 'gen', 1, 1)`, detID(20), orgOne, orgOne)
	insGen := `INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, created_by, created_at)
	           VALUES (?, ?, ?, ?, ?, 'author', ?)`
	exec("draft 1", insGen, dgnID(1), orgOne, detID(20), "key(r) { return r; }", "hash-1", 10)
	exec("draft 2 (another draft of the same detector)", insGen, dgnID(2), orgOne, detID(20), "key(r) { return r.message; }", "hash-2", 20)

	// THE TRIGGER: an UPDATE naming a content column FAILS — whoever writes
	for _, col := range []string{"id", "code", "code_hash", "detector_id", "org_id", "created_by", "created_at"} {
		refusedWith("UPDATE "+col, "immutable",
			`UPDATE js_detector_generations SET `+col+` = NULL WHERE id = ?`, dgnID(1))
	}
	// THE DELETE GUARD (the review's advisory 2 — immutability under ANY
	// writer): a hand-written DELETE is refused; the trail is append-only
	refusedWith("DELETE a generation", "never deleted",
		`DELETE FROM js_detector_generations WHERE id = ?`, dgnID(2))
	// even an unchanged value is refused (BEFORE UPDATE OF fires on the NAME)
	refusedWith("UPDATE code to the same bytes", "immutable",
		`UPDATE js_detector_generations SET code = code WHERE id = ?`, dgnID(1))
	// a lifecycle-only UPDATE passes the trigger (draft -> active)
	exec("activate draft 1 (lifecycle columns only)", `UPDATE js_detector_generations
		SET state = 'active', activated_at = 30, activated_by = 'op', acl_recheck_json = '{"ok":true}'
		WHERE id = ?`, dgnID(1))
	var code, state string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT code, state FROM js_detector_generations WHERE id = ?`, dgnID(1)).Scan(&code, &state); err != nil ||
		code != "key(r) { return r; }" || state != "active" {
		t.Fatalf("the lifecycle write left the content intact: code=%q state=%q err=%v", code, state, err)
	}
	// ONE ACTIVE PER DETECTOR: a second active is refused by the partial
	// unique index (an active row may be born active with its stamp).
	// SQLite names the indexed column, not the index, in this message.
	refusedWith("a second active generation", "UNIQUE constraint failed: js_detector_generations.detector_id",
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, activated_at, activated_by, created_at)
		 VALUES (?, ?, ?, 'x', 'h', 'active', 31, 'op', 31)`, dgnID(3), orgOne, detID(20))
	// another detector may have its own active
	exec("detector two", `INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, created_at, updated_at)
		VALUES (?, ?, 'org', ?, 'gen2', 1, 1)`, detID(21), orgOne, orgOne)
	exec("detector two's active", `INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, activated_at, activated_by, created_at)
		VALUES (?, ?, ?, 'x', 'h', 'active', 31, 'op', 31)`, dgnID(4), orgOne, detID(21))

	// THE STATE/STAMP CHECK: each state carries exactly its own stamps
	// (SQLite names the CHECK expression, not the table, in this message)
	refusedWith("an active row without its activation stamp", "CHECK constraint failed",
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, created_at)
		 VALUES (?, ?, ?, 'x', 'h', 'active', 40)`, dgnID(5), orgOne, detID(20))
	refusedWith("a draft carrying a retirement stamp", "CHECK constraint failed",
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, retired_at, created_at)
		 VALUES (?, ?, ?, 'x', 'h', 'draft', 41, 41)`, dgnID(5), orgOne, detID(20))
	refusedWith("a retired row without its retirement stamp", "CHECK constraint failed",
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, activated_at, created_at)
		 VALUES (?, ?, ?, 'x', 'h', 'retired', 42, 42)`, dgnID(5), orgOne, detID(20))
	// the abandon arm: a retired-from-draft row (no activation) is legal
	exec("a retired-from-draft row", `INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, retired_at, retired_by, created_at)
		VALUES (?, ?, ?, 'x', 'h', 'retired', 43, 'op', 43)`, dgnID(5), orgOne, detID(20))
	// the code bound and the empty refusals
	refusedWith("an empty code", "CHECK constraint failed",
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, created_at)
		 VALUES (?, ?, ?, '', 'h', 44)`, dgnID(6), orgOne, detID(20))
	refusedWith("an empty code hash", "CHECK constraint failed",
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, created_at)
		 VALUES (?, ?, ?, 'x', '', 44)`, dgnID(6), orgOne, detID(20))
	refusedWith("an oversized code", "CHECK constraint failed",
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, created_at)
		 VALUES (?, ?, ?, ?, 'h', 44)`, dgnID(6), orgOne, detID(20), strings.Repeat("a", 65537))
	// the detector must exist (the FK)
	refusedWith("an unknown detector", "FOREIGN KEY constraint failed",
		insGen, dgnID(6), orgOne, detID(99), "x", "h", 45)

	// NO CASCADE: a detector with history refuses a hard delete
	refusedWith("hard delete of a detector with generations", "FOREIGN KEY constraint failed",
		`DELETE FROM js_detectors WHERE id = ?`, detID(20))
	// THE SOFT DELETE keeps the trail whole (the three rows that ever
	// landed for this detector: drafts 1 and 2, the retired-from-draft)
	exec("soft delete the detector", `UPDATE js_detectors SET deleted_at = 60 WHERE id = ?`, detID(20))
	if n := count(t, d, `SELECT COUNT(*) FROM js_detector_generations WHERE detector_id = ?`, detID(20)); n != 3 {
		t.Fatalf("the generations survive the soft delete: %d, want 3", n)
	}
	// a detector with NO history hard-deletes fine (the RESTRICT is
	// about history, not a ban)
	exec("a history-less detector", `INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, created_at, updated_at)
		VALUES (?, ?, 'org', ?, 'ephemeral', 1, 1)`, detID(22), orgOne, orgOne)
	exec("hard delete of a history-less detector", `DELETE FROM js_detectors WHERE id = ?`, detID(22))
}

// --- 6. the sqlc surface is the law ----------------------------------------

func TestJSDetectorGenerationsSurfaceIsImmutable(t *testing.T) {
	// (a) THE SQL-TEXT ORACLE: read the committed query file and pin
	// its write-set. Every UPDATE of the generations table names ONLY
	// lifecycle columns; no statement DELETEs a generation or a detector.
	raw, err := os.ReadFile(filepath.Join("queries", "js_detectors.sql"))
	if err != nil {
		t.Fatalf("read the query file: %v", err)
	}
	src := string(raw)
	lifecycle := map[string]bool{"state": true, "activated_at": true, "activated_by": true,
		"retired_at": true, "retired_by": true, "acl_recheck_json": true}
	setRe := regexp.MustCompile(`(?is)UPDATE\s+js_detector_generations\s+SET\s+(.*?)\s+WHERE`)
	updates := setRe.FindAllStringSubmatch(src, -1)
	if len(updates) != 3 {
		t.Fatalf("lifecycle transitions on the generations table: %d, want exactly 3 (activate, retire-the-active, abandon-a-draft)", len(updates))
	}
	for _, m := range updates {
		setList := m[1]
		// split on commas that are not inside quotes
		var cols []string
		var inQuote bool
		start := 0
		for i, c := range setList {
			switch c {
			case '\'':
				inQuote = !inQuote
			case ',':
				if !inQuote {
					cols = append(cols, setList[start:i])
					start = i + 1
				}
			}
		}
		cols = append(cols, setList[start:])
		for _, c := range cols {
			col := strings.ToLower(strings.TrimSpace(strings.SplitN(c, "=", 2)[0]))
			if !lifecycle[col] {
				t.Errorf("an UPDATE of js_detector_generations names the non-lifecycle column %q: %s", col, setList)
			}
		}
	}
	for _, banned := range []string{"DELETE FROM js_detector_generations", "DELETE FROM js_detectors"} {
		if strings.Contains(src, banned) {
			t.Errorf("the surface must carry no %q", banned)
		}
	}
	// the migrations carry the trigger on BOTH twins (the storage-layer
	// twin of this law)
	for dialect, twin := range map[string]string{
		db.DialectSQLite:   "00059_js_detectors.sqlite.sql",
		db.DialectPostgres: "00059_js_detectors.postgres.sql",
	} {
		mfs, err := db.MigrationsFS(dialect)
		if err != nil {
			t.Fatal(err)
		}
		mraw, err := fs.ReadFile(mfs, twin)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(mraw), "BEFORE UPDATE OF id, detector_id, org_id, code, code_hash, created_by, created_at") {
			t.Errorf("%s: the immutability trigger is missing", twin)
		}
	}

	// (b) THE BEHAVIOURAL ORACLE, through the generated code
	d, _ := newMigratedDB(t)
	ctx := context.Background()
	q := dbqueries.NewRebind(d.Write, d.Rebind)
	if _, err := d.Write.ExecContext(ctx, seedOrgTwo); err != nil {
		t.Fatalf("seed org two: %v", err)
	}
	mustCreate := func(id, org, owner, slug string) {
		t.Helper()
		if err := q.CreateJSDetector(ctx, dbqueries.CreateJSDetectorParams{
			ID: id, OrgID: org, Tier: "org", OwnerID: owner, Slug: slug,
			Name: "Flaky wire", Description: "d", ConfigSchema: "{}", CreatedBy: "author", CreatedAt: 1, UpdatedAt: 1,
		}); err != nil {
			t.Fatalf("CreateJSDetector %s: %v", slug, err)
		}
	}
	mustCreate(detID(30), orgOne, orgOne, "surface")
	mustCreate(detID(31), orgTwo, orgTwo, "surface") // the same slug, another org

	// the reads: by key (org-scoped — org two's row is not org one's), by
	// id, by suffix
	if row, err := q.GetJSDetectorByKey(ctx, orgOne, "org", orgOne, "surface"); err != nil || row.ID != detID(30) {
		t.Fatalf("GetJSDetectorByKey: %v %+v", err, row)
	}
	if row, err := q.GetJSDetectorByKey(ctx, orgTwo, "org", orgTwo, "surface"); err != nil || row.ID != detID(31) {
		t.Fatalf("GetJSDetectorByKey (org two): %v %+v", err, row)
	}
	if _, err := q.GetJSDetectorByKey(ctx, orgOne, "org", orgTwo, "surface"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("the key read is org-scoped: org one must not read org two's row, err=%v", err)
	}
	if _, err := q.GetJSDetectorByKey(ctx, orgOne, "project", orgOne, "surface"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("the key read names the tier: err=%v, want no rows", err)
	}
	if row, err := q.GetJSDetector(ctx, orgTwo, detID(30)); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetJSDetector is org-scoped: %v %+v", err, row)
	}
	if row, err := q.GetJSDetectorBySuffix(ctx, orgOne, detSuffix(30)); err != nil || row.ID != detID(30) {
		t.Fatalf("GetJSDetectorBySuffix: %v %+v", err, row)
	}
	if rows, err := q.ListJSDetectors(ctx, orgOne); err != nil || len(rows) != 1 || rows[0].ID != detID(30) {
		t.Fatalf("ListJSDetectors(org one): %v %d rows", err, len(rows))
	}
	if rows, err := q.ListJSDetectorsByOwner(ctx, orgOne, "org", orgOne); err != nil || len(rows) != 1 {
		t.Fatalf("ListJSDetectorsByOwner: %v %d rows", err, len(rows))
	}

	// the meta form edits the detectors row (it is NOT immutable — only
	// the generations are); the slug/key never edits through the surface
	if n, err := q.UpdateJSDetectorMeta(ctx, dbqueries.UpdateJSDetectorMetaParams{
		Name: "Renamed", Description: "d2", ConfigSchema: `{"type":"object"}`, UpdatedAt: 2, OrgID: orgOne, ID: detID(30),
	}); err != nil || n != 1 {
		t.Fatalf("UpdateJSDetectorMeta: rows=%d err=%v", n, err)
	}
	if row, err := q.GetJSDetector(ctx, orgOne, detID(30)); err != nil || row.Name != "Renamed" || row.ConfigSchema != `{"type":"object"}` || row.UpdatedAt != 2 {
		t.Fatalf("the meta saved: %v %+v", err, row)
	}

	// THE GENERATIONS: a draft is BORN a draft (the DEFAULT), with its
	// content — the only content write, and it is an INSERT
	ts := func(v int64) *int64 { return &v }
	mustDraft := func(id, det, code, hash string, at int64) {
		t.Helper()
		if err := q.CreateJSDetectorGeneration(ctx, dbqueries.CreateJSDetectorGenerationParams{
			ID: id, OrgID: orgOne, DetectorID: det, Code: code, CodeHash: hash, CreatedBy: "author", CreatedAt: at,
		}); err != nil {
			t.Fatalf("CreateJSDetectorGeneration %s: %v", id, err)
		}
	}
	mustDraft(dgnID(10), detID(30), "key(r) { return r.message; }", "gen-a", 10)
	mustDraft(dgnID(11), detID(30), "key(r) { return r.name; }", "gen-b", 20)
	g0, err := q.GetJSDetectorGeneration(ctx, orgOne, dgnID(10))
	if err != nil || g0.State != "draft" || g0.ActivatedAt != nil || g0.RetiredAt != nil {
		t.Fatalf("a draft is born a draft with no stamps: %v %+v", err, g0)
	}
	// no active yet — the resolver's read answers no rows
	if _, err := q.GetActiveJSDetectorGeneration(ctx, orgOne, detID(30)); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("no active generation yet: err=%v, want no rows", err)
	}
	// THE ACTIVATION is a compare-and-set: 1 row now, 0 the second time
	if n, err := q.ActivateJSDetectorGeneration(ctx, ts(30), "op", `{"recheck":"ok"}`, orgOne, dgnID(10)); err != nil || n != 1 {
		t.Fatalf("activate: rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.ActivateJSDetectorGeneration(ctx, ts(31), "op", "{}", orgOne, dgnID(10)); err != nil || n != 0 {
		t.Fatalf("a second activation is a no-op: rows=%d err=%v, want 0", n, err)
	}
	// retiring a DRAFT by the active-retire query is a no-op (the CAS
	// guard names the active state)
	if n, err := q.RetireActiveJSDetectorGeneration(ctx, ts(32), "op", orgOne, detID(31)); err != nil || n != 0 {
		t.Fatalf("retire-the-active on a detector with no active: rows=%d err=%v, want 0", n, err)
	}
	// the resolver reads THE active row — codeGen from it, never the draft
	act, err := q.GetActiveJSDetectorGeneration(ctx, orgOne, detID(30))
	if err != nil || act.ID != dgnID(10) || act.CodeHash != "gen-a" || act.ActivatedAt == nil || *act.ActivatedAt != 30 || act.ActivatedBy != "op" || act.AclRecheckJson != `{"recheck":"ok"}` {
		t.Fatalf("the active generation: %v %+v", err, act)
	}
	// THE CONTENT IS BYTE-IDENTICAL across the lifecycle
	g1, _ := q.GetJSDetectorGeneration(ctx, orgOne, dgnID(10))
	if g1.Code != g0.Code || g1.CodeHash != g0.CodeHash || g1.DetectorID != g0.DetectorID || g1.OrgID != g0.OrgID || g1.CreatedBy != g0.CreatedBy || g1.CreatedAt != g0.CreatedAt {
		t.Fatalf("the lifecycle edited the content: %+v -> %+v", g0, g1)
	}
	// THE ACTIVATION FLOW in one transaction: retire the active, activate
	// the next draft — never two actives
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	qt := q.WithTx(tx)
	if n, err := qt.RetireActiveJSDetectorGeneration(ctx, ts(40), "op", orgOne, detID(30)); err != nil || n != 1 {
		_ = tx.Rollback()
		t.Fatalf("retire the active: rows=%d err=%v, want 1", n, err)
	}
	if n, err := qt.ActivateJSDetectorGeneration(ctx, ts(40), "op", "{}", orgOne, dgnID(11)); err != nil || n != 1 {
		_ = tx.Rollback()
		t.Fatalf("activate the next draft: rows=%d err=%v, want 1", n, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit the activation flow: %v", err)
	}
	act, _ = q.GetActiveJSDetectorGeneration(ctx, orgOne, detID(30))
	if act.ID != dgnID(11) || act.CodeHash != "gen-b" {
		t.Fatalf("the new active generation: %+v", act)
	}
	// the trail, oldest first, with the retired row's stamps
	trail, err := q.ListJSDetectorGenerations(ctx, orgOne, detID(30))
	if err != nil || len(trail) != 2 || trail[0].ID != dgnID(10) || trail[0].State != "retired" || trail[0].RetiredAt == nil || *trail[0].RetiredAt != 40 || trail[1].ID != dgnID(11) || trail[1].State != "active" {
		t.Fatalf("the trail: %v %+v", err, trail)
	}
	// a retire-the-active on a detector with NO active is a no-op
	if n, err := q.RetireActiveJSDetectorGeneration(ctx, ts(41), "op", orgOne, detID(31)); err != nil || n != 0 {
		t.Fatalf("retire-the-active on a detector with none: rows=%d err=%v, want 0", n, err)
	}
	// THE ABANDON PATH: a draft retires with no activation stamp
	mustDraft(dgnID(12), detID(30), "key(r) { return r.stack; }", "gen-c", 50)
	if n, err := q.AbandonJSDetectorDraft(ctx, ts(51), "op", orgOne, dgnID(12)); err != nil || n != 1 {
		t.Fatalf("abandon the draft: rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.AbandonJSDetectorDraft(ctx, ts(52), "op", orgOne, dgnID(12)); err != nil || n != 0 {
		t.Fatalf("a second abandon is a no-op: rows=%d err=%v, want 0", n, err)
	}
	ab, _ := q.GetJSDetectorGeneration(ctx, orgOne, dgnID(12))
	if ab.State != "retired" || ab.ActivatedAt != nil || ab.RetiredAt == nil || *ab.RetiredAt != 51 || ab.RetiredBy != "op" {
		t.Fatalf("the abandoned draft: %+v", ab)
	}
	// abandoning an ACTIVE row by the draft-abandon query is a no-op
	if n, err := q.AbandonJSDetectorDraft(ctx, ts(53), "op", orgOne, dgnID(11)); err != nil || n != 0 {
		t.Fatalf("abandon on an active row: rows=%d err=%v, want 0", n, err)
	}

	// THE SOFT DELETE frees the key; the trail survives; the reads hide
	// the dead row; a second delete is a no-op
	if n, err := q.SoftDeleteJSDetector(ctx, ts(60), 60, orgOne, detID(30)); err != nil || n != 1 {
		t.Fatalf("soft delete: rows=%d err=%v, want 1", n, err)
	}
	if n, err := q.SoftDeleteJSDetector(ctx, ts(61), 61, orgOne, detID(30)); err != nil || n != 0 {
		t.Fatalf("a second soft delete is a no-op: rows=%d err=%v, want 0", n, err)
	}
	if _, err := q.GetJSDetector(ctx, orgOne, detID(30)); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("the deleted detector must not read as live: err=%v", err)
	}
	if _, err := q.GetJSDetectorByKey(ctx, orgOne, "org", orgOne, "surface"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("the freed key reads no live row: err=%v", err)
	}
	if n, err := q.UpdateJSDetectorMeta(ctx, dbqueries.UpdateJSDetectorMetaParams{
		Name: "zombie", Description: "", ConfigSchema: "", UpdatedAt: 62, OrgID: orgOne, ID: detID(30),
	}); err != nil || n != 0 {
		t.Fatalf("a deleted detector never edits: rows=%d err=%v, want 0", n, err)
	}
	if rows, err := q.ListJSDetectors(ctx, orgOne); err != nil || len(rows) != 0 {
		t.Fatalf("the listing hides the deleted row: %v %d rows", err, len(rows))
	}
	if trail, err := q.ListJSDetectorGenerations(ctx, orgOne, detID(30)); err != nil || len(trail) != 3 {
		t.Fatalf("the trail survives the soft delete: %v %d rows, want 3", err, len(trail))
	}
	// the generation reads stay org-scoped after the delete
	if _, err := q.GetJSDetectorGeneration(ctx, orgTwo, dgnID(10)); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("GetJSDetectorGeneration is org-scoped: err=%v", err)
	}
	// THE SLUG REUSE: the freed key re-registers under a NEW row id, with
	// NO generations of its own — zero cross-generation claims
	mustCreate(detID(32), orgOne, orgOne, "surface")
	if row, err := q.GetJSDetectorByKey(ctx, orgOne, "org", orgOne, "surface"); err != nil || row.ID != detID(32) || row.ID == detID(30) {
		t.Fatalf("the re-created row is a NEW row: %v %+v", err, row)
	}
	if trail, err := q.ListJSDetectorGenerations(ctx, orgOne, detID(32)); err != nil || len(trail) != 0 {
		t.Fatalf("the new row starts with no generations: %v %d rows", err, len(trail))
	}
	if _, err := q.GetActiveJSDetectorGeneration(ctx, orgOne, detID(32)); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("the new row has no active generation: err=%v", err)
	}
	// the OLD row's active generation is still readable as history by id
	if g, err := q.GetJSDetectorGeneration(ctx, orgOne, dgnID(11)); err != nil || g.State != "active" {
		t.Fatalf("the old row's trail is intact: %v %+v", err, g)
	}
}

// --- 7. the Postgres twin ---------------------------------------------------

func TestUpgrade00059PostgresTwin(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00059 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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

	// THE SHAPE: two tables, the indexes with their predicates, the
	// trigger and its function
	for _, name := range []string{"js_detectors", "js_detector_generations"} {
		var n int
		if err := d.Read.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = $1`, name).Scan(&n); err != nil || n != 1 {
			t.Fatalf("pg table %s: count=%d err=%v", name, n, err)
		}
	}
	var idxdef string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT indexdef FROM pg_indexes WHERE indexname = 'uq_js_detectors_key'`).Scan(&idxdef); err != nil ||
		!strings.Contains(idxdef, "WHERE (deleted_at IS NULL)") {
		t.Fatalf("pg uq_js_detectors_key is partial: %q err=%v", idxdef, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT indexdef FROM pg_indexes WHERE indexname = 'uq_js_detector_generations_active'`).Scan(&idxdef); err != nil ||
		!strings.Contains(idxdef, "WHERE (state = 'active'::text)") && !strings.Contains(idxdef, "WHERE (state = 'active')") {
		t.Fatalf("pg single-active index: %q err=%v", idxdef, err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_trigger WHERE tgname = 'trg_js_detector_generations_immutable'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("pg trigger: count=%d err=%v", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_proc WHERE proname = 'js_detector_generations_immutable'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("pg trigger function: count=%d err=%v", n, err)
	}

	// THE KEY LAWS and the TRIGGER, through the sqlc surface under $n
	// rebinding (the portable-SQL claim, proved)
	q := dbqueries.NewRebind(d.Write, d.Rebind)
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO orgs (id, slug, name, created_at) VALUES ($1, 'org-two', 'Org Two', 1)`, orgTwo); err != nil {
		t.Fatalf("pg seed org two: %v", err)
	}
	mk := func(id, org string) error {
		return q.CreateJSDetector(ctx, dbqueries.CreateJSDetectorParams{
			ID: id, OrgID: org, Tier: "org", OwnerID: org, Slug: "pg", Name: "n", CreatedBy: "a", CreatedAt: 1, UpdatedAt: 1,
		})
	}
	if err := mk(detID(40), orgOne); err != nil {
		t.Fatalf("pg create: %v", err)
	}
	if err := mk(detID(41), orgTwo); err != nil {
		t.Fatalf("pg: a second org's same slug is another key: %v", err)
	}
	if err := mk(detID(42), orgOne); err == nil {
		t.Fatal("pg: the same org's duplicate must be refused")
	}
	if row, err := q.GetJSDetectorByKey(ctx, orgTwo, "org", orgTwo, "pg"); err != nil || row.ID != detID(41) {
		t.Fatalf("pg GetJSDetectorByKey: %v %+v", err, row)
	}
	if row, err := q.GetJSDetectorBySuffix(ctx, orgOne, detSuffix(40)); err != nil || row.ID != detID(40) {
		t.Fatalf("pg GetJSDetectorBySuffix: %v %+v", err, row)
	}
	ts := func(v int64) *int64 { return &v }
	if err := q.CreateJSDetectorGeneration(ctx, dbqueries.CreateJSDetectorGenerationParams{
		ID: dgnID(20), OrgID: orgOne, DetectorID: detID(40), Code: "key(r){return r;}", CodeHash: "pg-1", CreatedBy: "a", CreatedAt: 1,
	}); err != nil {
		t.Fatalf("pg draft: %v", err)
	}
	// THE TRIGGER on Postgres: the content edit fails, naming the law
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE js_detector_generations SET code = 'x' WHERE id = $1`, dgnID(20)); err == nil || !strings.Contains(err.Error(), "immutable") {
		t.Fatalf("pg: the content edit must fail naming immutability, got err=%v", err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE js_detector_generations SET code_hash = code_hash WHERE id = $1`, dgnID(20)); err == nil || !strings.Contains(err.Error(), "immutable") {
		t.Fatalf("pg: an unchanged-value content edit is refused too (BEFORE UPDATE OF names), got err=%v", err)
	}
	// the lifecycle passes
	if n, err := q.ActivateJSDetectorGeneration(ctx, ts(2), "op", "{}", orgOne, dgnID(20)); err != nil || n != 1 {
		t.Fatalf("pg activate: rows=%d err=%v", n, err)
	}
	// ONE ACTIVE: a second active is refused
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash, state, activated_at, created_at)
		 VALUES ($1, $2, $3, 'x', 'h', 'active', 3, 3)`, dgnID(21), orgOne, detID(40)); err == nil {
		t.Fatal("pg: a second active generation must be refused")
	}
	// NO CASCADE: a detector with history refuses a hard delete
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM js_detectors WHERE id = $1`, detID(40)); err == nil {
		t.Fatal("pg: a detector with history must refuse a hard delete")
	}
	// THE SOFT DELETE frees the key; the trail survives; the re-create
	// is a NEW row
	if n, err := q.SoftDeleteJSDetector(ctx, ts(5), 5, orgOne, detID(40)); err != nil || n != 1 {
		t.Fatalf("pg soft delete: rows=%d err=%v", n, err)
	}
	if err := mk(detID(43), orgOne); err != nil {
		t.Fatalf("pg: the freed key must be reusable: %v", err)
	}
	if trail, err := q.ListJSDetectorGenerations(ctx, orgOne, detID(40)); err != nil || len(trail) != 1 {
		t.Fatalf("pg: the trail survives the soft delete: %v %d rows", err, len(trail))
	}

	// DOWN round-trips: both tables, the trigger AND its function
	if _, err := provider.DownTo(ctx, 58); err != nil {
		t.Fatalf("down to 58: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name IN ('js_detectors','js_detector_generations')`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after down: pg tables=%d err=%v, want 0", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_proc WHERE proname = 'js_detector_generations_immutable'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("after down: the function must drop by name, count=%d err=%v", n, err)
	}
	if v, err := provider.GetDBVersion(ctx); err != nil || v != 58 {
		t.Fatalf("after down: version=%d err=%v, want 58", v, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_trigger WHERE tgname = 'trg_js_detector_generations_immutable'`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("after re-up: the trigger is back, count=%d err=%v", n, err)
	}
}
