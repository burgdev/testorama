// orgs_stamp_test.go — the tenancy schema-discipline gates (openspec
// add-orgs-tenancy slice 1, task 1.8):
//
//   - STAMP: every table (orgs itself and goose's bookkeeping excepted)
//     carries org_id NOT NULL with an FK to orgs(id) and the DEFAULT
//     set to the seeded default-org literal (model.DefaultOrgID).
//   - DUAL KEYS: the hot-plane tables carry the internal bigint inside a
//     composite (created_at|stored_at, rid) PK with the public id /
//     natural key UNIQUE (design rules 4 + 11).
//   - SLUG LAW: the two project partial unique indexes + the org-scoped
//     spaces slug index exist (rule 5/6b).
//   - UP/DOWN/UP: the migration chain cycle converges to the same schema
//     (the alpha-policy Down drops the whole schema; re-up recreates it).
//
// SQLite always runs; the same assertions run against a disposable
// Postgres when docker is usable (parity by construction, not by hope).
package db_test

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// stampTables returns every user table of the CURRENT schema on d.
func stampTables(t *testing.T, d *db.DB) []string {
	t.Helper()
	if d.Dialect == db.DialectSQLite {
		rows, err := d.Read.QueryContext(context.Background(),
			`SELECT name FROM sqlite_master WHERE type='table' ORDER BY name`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				t.Fatal(err)
			}
			out = append(out, n)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT table_name FROM information_schema.tables
		 WHERE table_schema = 'public' AND table_type = 'BASE TABLE' ORDER BY table_name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// stampCheck asserts the org_id discipline for one table: NOT NULL, FK
// to orgs(id), and the DEFAULT stamped with the default-org literal.
func stampCheck(t *testing.T, d *db.DB, table string) {
	t.Helper()
	ctx := context.Background()
	if d.Dialect == db.DialectSQLite {
		var notNull int
		if err := d.Read.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = 'org_id' AND "notnull" = 1`,
			table).Scan(&notNull); err != nil {
			t.Fatalf("%s: pragma table_info: %v", table, err)
		}
		if notNull != 1 {
			t.Errorf("%s: org_id missing or nullable (want NOT NULL)", table)
		}
		var fk int
		if err := d.Read.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM pragma_foreign_key_list(?) WHERE "table" = 'orgs' AND "from" = 'org_id'`,
			table).Scan(&fk); err != nil {
			t.Fatalf("%s: pragma fk list: %v", table, err)
		}
		if fk != 1 {
			t.Errorf("%s: no FK org_id -> orgs(id)", table)
		}
		var dflt sql.NullString
		if err := d.Read.QueryRowContext(ctx,
			`SELECT dflt_value FROM pragma_table_info(?) WHERE name = 'org_id'`,
			table).Scan(&dflt); err != nil {
			t.Fatalf("%s: pragma dflt_value: %v", table, err)
		}
		if !dflt.Valid || strings.Trim(dflt.String, "'") != model.DefaultOrgID {
			t.Errorf("%s: org_id DEFAULT = %v, want the seeded default org %q (kept in sync with model.DefaultOrgID)",
				table, dflt.String, model.DefaultOrgID)
		}
		return
	}
	var nullable string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT is_nullable FROM information_schema.columns
		 WHERE table_name = $1 AND column_name = 'org_id'`, table).Scan(&nullable); err != nil {
		if strings.Contains(err.Error(), "no rows") {
			t.Errorf("%s: org_id column missing", table)
			return
		}
		t.Fatalf("%s: information_schema: %v", table, err)
	}
	if nullable != "NO" {
		t.Errorf("%s: org_id nullable (want NOT NULL)", table)
	}
	var fk int
	if err := d.Read.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.table_constraints tc
		JOIN information_schema.key_column_usage k ON k.constraint_name = tc.constraint_name
		JOIN information_schema.constraint_column_usage u ON u.constraint_name = tc.constraint_name
		WHERE tc.constraint_type = 'FOREIGN KEY' AND tc.table_name = $1
		  AND k.column_name = 'org_id' AND u.table_name = 'orgs'`, table).Scan(&fk); err != nil {
		t.Fatalf("%s: fk probe: %v", table, err)
	}
	if fk != 1 {
		t.Errorf("%s: no FK org_id -> orgs(id)", table)
	}
	var dflt sql.NullString
	if err := d.Read.QueryRowContext(ctx,
		`SELECT column_default FROM information_schema.columns
		 WHERE table_name = $1 AND column_name = 'org_id'`, table).Scan(&dflt); err != nil {
		t.Fatalf("%s: column_default probe: %v", table, err)
	}
	// PG renders string defaults with a cast suffix ('org_…'::character
	// varying); strip it before comparing to the literal.
	if before, _, found := strings.Cut(dflt.String, "::"); found {
		dflt.String = before
	}
	if !dflt.Valid || strings.Trim(dflt.String, "'") != model.DefaultOrgID {
		t.Errorf("%s: org_id DEFAULT = %v, want the seeded default org %q (kept in sync with model.DefaultOrgID)",
			table, dflt.String, model.DefaultOrgID)
	}
}

// hotPlane tables and their (PK columns, public-unique column or natural
// key) contract (design rules 4 + 11).
var hotPlane = []struct {
	table    string
	pkCols   string // comma-joined, exact order
	uniqueOn string // SQL condition naming the public/natural unique key
}{
	{"test_results", "created_at,rid", "id"},
	// Storage v2 (add-storage-v2): test_labels became the compatibility
	// VIEW over the dictionary — the label hot plane is the pair table
	// (PK both columns, WITHOUT ROWID on SQLite) plus the dictionary
	// itself; (result_id, name, value) uniqueness holds by construction
	// (pair PK + dictionary UNIQUE) and is pinned behaviorally by
	// TestStorageV2ViewContract.
	{"result_labels", "result_rid,label_id", "result_rid, label_id"},
	{"label_values", "id", "project_id, kind, value"},
	{"attachments", "stored_at,rid", "id"},
	{"metric_rows", "created_at,rid", "id"},
}

func hotPlaneCheck(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	for _, h := range hotPlane {
		var pk string
		if d.Dialect == db.DialectSQLite {
			if err := d.Read.QueryRowContext(ctx,
				`SELECT group_concat(name, ',') FROM (SELECT name FROM pragma_table_info(?) WHERE pk > 0 ORDER BY pk)`,
				h.table).Scan(&pk); err != nil || pk == "" {
				t.Errorf("%s: pk probe failed: %v", h.table, err)
				continue
			}
		} else {
			if err := d.Read.QueryRowContext(ctx, `
				SELECT string_agg(a.attname, ',' ORDER BY x.ord)
				FROM pg_index i
				JOIN pg_class c ON c.oid = i.indrelid
				JOIN pg_namespace n ON n.oid = c.relnamespace
				JOIN LATERAL unnest(i.indkey) WITH ORDINALITY x(attnum, ord) ON true
				JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = x.attnum
				WHERE i.indisprimary AND c.relname = $1 AND n.nspname = 'public'`, h.table).Scan(&pk); err != nil || pk == "" {
				t.Errorf("%s: pk probe failed: %v", h.table, err)
				continue
			}
		}
		if !strings.EqualFold(pk, h.pkCols) {
			t.Errorf("%s: composite PK = %q, want (%s) — the partition shape (rule 11) must hold from day one", h.table, pk, h.pkCols)
		}
	}
	// The internal bigint columns exist (rid/lid — never exposed).
	for _, h := range []struct{ table, col string }{
		{"test_results", "rid"}, {"result_labels", "result_rid"}, {"attachments", "rid"}, {"metric_rows", "rid"},
	} {
		var probe int
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT COUNT(*) FROM `+h.table+` WHERE `+h.col+` = -1`)).Scan(&probe); err != nil {
			t.Errorf("%s: internal bigint %s missing: %v", h.table, h.col, err)
		}
	}
	// The public-id UNIQUE constraints (SQLite: index list; PG: pg_index).
	for _, table := range []string{"test_results", "attachments", "metric_rows"} {
		if !uniqueIndexOn(t, d, table, "id") {
			t.Errorf("%s: public id is not UNIQUE (rule 4: idempotent ON CONFLICT unchanged)", table)
		}
	}
	// The label natural key under storage v2: the DICTIONARY's project-
	// scoped UNIQUE plus the pair PK carry (result_id, name, value)
	// uniqueness the old wide table enforced with one index (the view
	// has no indexes of its own — the law moved into the structure).
	if !uniqueIndexOn(t, d, "label_values", "project_id, kind, value") {
		t.Errorf("label_values: (project_id, kind, value) is not UNIQUE (rule 4, storage v2)")
	}
	if !uniqueIndexOn(t, d, "result_labels", "result_rid, label_id") {
		t.Errorf("result_labels: pair PK is not UNIQUE (rule 4, storage v2)")
	}
}

func uniqueIndexOn(t *testing.T, d *db.DB, table, cols string) bool {
	t.Helper()
	ctx := context.Background()
	want := strings.Join(strings.Fields(strings.ReplaceAll(cols, ",", " ")), ",")
	if d.Dialect == db.DialectSQLite {
		idxRows, err := d.Read.QueryContext(ctx,
			`SELECT name FROM pragma_index_list(?) WHERE "unique" = 1 AND origin IN ('u', 'pk')`, table)
		if err != nil {
			return false
		}
		defer idxRows.Close()
		var names []string
		for idxRows.Next() {
			var n string
			_ = idxRows.Scan(&n)
			names = append(names, n)
		}
		_ = idxRows.Err()
		for _, name := range names {
			var got []string
			rows, err := d.Read.QueryContext(ctx, d.Rebind(`SELECT name FROM pragma_index_info(?)`), name)
			if err != nil {
				continue
			}
			for rows.Next() {
				var c string
				_ = rows.Scan(&c)
				got = append(got, c)
			}
			if err := rows.Err(); err != nil {
				t.Fatalf("pragma_index_info(%s): %v", name, err)
			}
			_ = rows.Close() //nolint:sqlclosecheck // closed inside the loop over the index names: a defer would hold the rows open until the function returns (fix-lint-resources, R-LR-3)
			if strings.EqualFold(strings.Join(got, ","), want) {
				return true
			}
		}
		return false
	}
	var n int
	if err := d.Read.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM pg_index i
		JOIN pg_class c ON c.oid = i.indrelid
		JOIN pg_namespace ns ON ns.oid = c.relnamespace
		WHERE i.indisunique AND c.relname = $1 AND ns.nspname = 'public'
		  AND (SELECT string_agg(a.attname, ',' ORDER BY x.ord)
		       FROM unnest(i.indkey) WITH ORDINALITY x(attnum, ord)
		       JOIN pg_attribute a ON a.attrelid = c.oid AND a.attnum = x.attnum) = $2`,
		table, want).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

// exemptTables sit outside the org stamp by construction.
var exemptTables = map[string]bool{
	"orgs":             true, // the tenancy root
	"goose_db_version": true, // goose's bookkeeping
	"sqlite_sequence":  true, // AUTOINCREMENT bookkeeping (engine internal)
	"sqlite_stat1":     true, // ANALYZE stats (engine internal)
}

// stampExempt tables sit outside the org STAMP by derivation
// (add-storage-v2): the labels dictionary and its pair table key on
// project_id — org derives via projects (the dictionary is
// project-scoped by design; NO org_id is the approved shape, not an
// omission) — and both cascade-delete through projects/results, so
// the tenancy purge paths are unaffected. storage_meta is
// instance-global backfill bookkeeping. Exempt from the STAMP gates
// only: the up/down cycle test still requires every one of them to be
// dropped by its Down.
//
// add-message-search: the message/trace dictionaries are
// CONTENT-addressed (hash = sha256 of the text, GLOBAL by design —
// see 00044's header) — org never derives, and the tenancy purge
// reaches them only through results (dictionary rows survive an org
// purge as unreferenced content, like the blob plane's sha256 refs).
// The FTS5 external-content tables (+ their engine-managed shadow
// tables, which sqlite_master reports as tables) index the dictionary
// only — same derivation, same exemption.
//
// add-oidc-state-store: oidc_flow_states is the single sign-on flow
// state — one authorize round-trip per row, keyed by the state's digest,
// WRITTEN BEFORE ANY PRINCIPAL EXISTS (the sign-in is what mints one):
// no org derives, GLOBAL by design (design §2: "No tenant column: the
// row is born before any principal exists"). A row lives at most its
// ten-minute budget and is claimed by delete at the callback; the
// tenancy purge never reaches it (a flow is no tenant's). Its queries
// carry check-org-scope.sh's `tenancy: global` marker — that lint's
// concern, not this gate's. Exempt from the STAMP gates only: its Down
// drops it whole (the up/down cycle test below).
//
// add-mcp-session-store: mcp_sessions is the hosted MCP endpoint's
// transport session — one streamable-http session per row, keyed by the
// session id's digest, holding only that digest and two timestamps (the
// created and the last-seen time). GLOBAL by ruling (design §6.4): an
// operator principal (the admin token, auth mode none) has NO org, so an
// org_id NOT NULL column could only lie with the default stamp; the row
// holds no tenant data and no authority (the tenant resolves per request
// from the credential, with the standing org stamps — the session
// authenticates nothing); and the org census (DeleteOrg) refuses an org's
// deletion while any org-stamped row stands, which a thirty-minute
// transport handle must never do (the credential's own rows already stand
// in it: when they go, the session is dead on its next request and idles
// out). Its queries carry the `tenancy: global` marker likewise. Exempt
// from the STAMP gates only: its Down drops it whole.
var stampExempt = map[string]bool{
	"label_values":  true,
	"result_labels": true,
	"storage_meta":  true,

	"messages": true,
	"traces":   true,

	"oidc_flow_states": true,
	"mcp_sessions":     true,
	// The FTS5 tables and their shadows (engine internals with the
	// vtable's lifetime — DROP TABLE messages_fts drops them with it).
	"messages_fts":         true,
	"messages_fts_data":    true,
	"messages_fts_idx":     true,
	"messages_fts_docsize": true,
	"messages_fts_config":  true,
	"traces_fts":           true,
	"traces_fts_data":      true,
	"traces_fts_idx":       true,
	"traces_fts_docsize":   true,
	"traces_fts_config":    true,
}

func runTenancySchemaGates(t *testing.T, d *db.DB) {
	t.Helper()
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	tables := stampTables(t, d)
	if len(tables) < 40 {
		t.Fatalf("schema scan found %d tables — the extractor is broken", len(tables))
	}
	stamped := 0
	for _, tb := range tables {
		if exemptTables[tb] || stampExempt[tb] {
			continue
		}
		stampCheck(t, d, tb)
		stamped++
	}
	if stamped < 40 {
		t.Fatalf("only %d stamped tables — the schema collapsed", stamped)
	}
	hotPlaneCheck(t, d)

	// Slug law (rule 5/6b): live violation probes over the two partial
	// uniques — two GROUPED same-slug projects collide; two UNGROUPED
	// same-slug projects collide; a grouped and an ungrouped pair with
	// the same slug coexist (different namespaces).
	ctx := context.Background()
	must := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed %q %v: %v", q, args, err)
		}
	}
	const org = "org_00000000000000000000000001"
	insU := `INSERT INTO projects (id, org_id, slug, kind, name, created_at)
		VALUES (?, ?, ?, 'real', ?, 1)`
	insG := `INSERT INTO projects (id, org_id, slug, space_id, kind, name, created_at)
		VALUES (?, ?, ?, ?, 'real', ?, 1)`
	must(`INSERT INTO spaces (id, org_id, slug, name, created_at)
		VALUES ('spc_gate_1', ?, 'gate-space', 'gate', 1)`, org)
	must(insG, "g1", org, "same", "spc_gate_1", "g1")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(insG), "g2", org, "same", "spc_gate_1", "g2"); err == nil {
		t.Fatal("two grouped same-slug projects did not collide (uq_projects_slug_space missing)")
	}
	must(insU, "u1", org, "same", "u1")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(insU), "u2", org, "same", "u2"); err == nil {
		t.Fatal("two ungrouped same-slug projects did not collide (uq_projects_slug_org missing)")
	}

	// Behavioral stamp check: a writer that omits org_id (the slice-1
	// world — direct tool/test inserts before the middleware exists)
	// lands in the seeded default org (the column DEFAULT is live, not
	// just declared — complements the per-table DEFAULT probe above).
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO projects (id, slug, kind, name, created_at)
			 VALUES ('stamp-default-probe', 'stamp-default-probe', 'real', 'probe', 1)`)); err != nil {
		t.Fatalf("insert without org_id: %v", err)
	}
	var stampedOrg string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT org_id FROM projects WHERE id = 'stamp-default-probe'`)).Scan(&stampedOrg); err != nil {
		t.Fatal(err)
	}
	if stampedOrg != model.DefaultOrgID {
		t.Fatalf("omitted org_id stamped %q, want the default org %q", stampedOrg, model.DefaultOrgID)
	}

	// --- add-rbac-model gates (tasks 1.1/1.3/1.5) --------------------------
	// ORG MEMBERSHIP ROLE CHECK: only the five org roles store (the
	// org_members CHECK constraint — the pre-RBAC 'editor' value must
	// refuse; the vocabulary says developer now).
	must(`INSERT INTO users (id, org_id, login, instance_admin, created_at)
		VALUES ('usr_stamp_1', ?, 'stamp.one', 0, 1)`, org)
	for _, role := range []string{"owner", "admin", "maintainer", "developer", "viewer"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO org_members (user_id, org_id, role, created_at) VALUES ('usr_stamp_1', ?, ?, 1)`),
			org, role); err != nil {
			t.Fatalf("valid org role %q refused: %v", role, err)
		}
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`DELETE FROM org_members WHERE user_id = 'usr_stamp_1'`)); err != nil {
			t.Fatal(err)
		}
	}
	for _, bad := range []string{"editor", "superuser", "member", ""} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO org_members (user_id, org_id, role, created_at) VALUES ('usr_stamp_1', ?, ?, 1)`),
			org, bad); err == nil {
			t.Fatalf("invalid org role %q accepted by the CHECK constraint", bad)
		}
	}
	// MEMBERSHIP COVERAGE (task 1.5): every user carries a membership row
	// in their home org — the invariant query must return ZERO uncovered
	// users on any schema-conformant database. NOT VACUOUSLY: the probe
	// user is still uncovered here, so the query must first DETECT them
	// (a broken query that always answers 0 would otherwise pass this
	// gate unseen — the review's vacuity finding); the covering insert
	// then flips the answer to zero.
	var uncovered int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM users u
			 WHERE NOT EXISTS (SELECT 1 FROM org_members m
			WHERE m.user_id = u.id AND m.org_id = u.org_id AND m.disabled = 0)`)).Scan(&uncovered); err != nil {
		t.Fatal(err)
	}
	if uncovered != 1 {
		t.Fatalf("uncovered-users probe = %d, want 1 (usr_stamp_1 has no membership row yet — the invariant query must detect them)", uncovered)
	}
	must(`INSERT INTO org_members (user_id, org_id, role, created_at) VALUES ('usr_stamp_1', ?, 'viewer', 1)`, org)
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM users u
			 WHERE NOT EXISTS (SELECT 1 FROM org_members m
			WHERE m.user_id = u.id AND m.org_id = u.org_id AND m.disabled = 0)`)).Scan(&uncovered); err != nil {
		t.Fatal(err)
	}
	if uncovered != 0 {
		t.Fatalf("%d user(s) without an active home-org membership — the door law is violated", uncovered)
	}
	// ORG SETTINGS (task 1.3): the KV exists and sharing.public is OFF by
	// absence — nothing seeds it (the public-dashboard tier rides the
	// org-governance toggle; dashboard slice E consumes it).
	if v, ok, err := d.OrgSetting(ctx, org, "sharing.public"); err != nil || ok || v != "" {
		t.Fatalf("sharing.public = (%q,%v,%v), want the default-off absence", v, ok, err)
	}
	if err := d.SetOrgSetting(ctx, org, "sharing.public", "on", "stamp"); err != nil {
		t.Fatalf("set org setting: %v", err)
	}
	if v, ok, err := d.OrgSetting(ctx, org, "sharing.public"); err != nil || !ok || v != "on" {
		t.Fatalf("org setting round-trip = (%q,%v,%v)", v, ok, err)
	}
}

// TestSQLiteBINARYOrderingForIDs pins rule 10's SQLite half: TEXT
// comparison is byte-wise (BINARY) by default — the ULID/base32 ids sort
// correctly under it, mirroring what LC_COLLATE=C buys on Postgres.
func TestSQLiteBINARYOrderingForIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ctx := context.Background()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	ids := []string{"a", "Z", "0", "z", "A"} // byte order: 0 < A < Z < a < z
	for _, id := range ids {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO projects (id, slug, kind, name, created_at) VALUES (?, ?, 'real', ?, 1)`),
			"p"+id, "s"+id, "p"+id); err != nil {
			t.Fatal(err)
		}
	}
	rows, err := d.Read.QueryContext(ctx, `SELECT id FROM projects ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{"p0", "pA", "pZ", "pa", "pz"} // byte-wise: digits, upper, lower
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ORDER BY id = %v, want %v (byte order — collation is not BINARY)", got, want)
		}
	}
}

// TestTenancySchemaGatesSQLite runs the stamp/dual-key/slug gates on the
// default dialect (always).
func TestTenancySchemaGatesSQLite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	runTenancySchemaGates(t, d)
}

// TestTenancySchemaGatesPostgres runs the SAME gates against a disposable
// Postgres — the migration set must hold on both dialects (parity by
// construction). Skips with a note when docker is unavailable.
func TestTenancySchemaGatesPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres stamp gates skipped (SQLite suite covers the DDL): %v", err)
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
	runTenancySchemaGates(t, d)
}

// migrationsFSForTest exposes the embedded migration FS to this test
// through the dialect-aware accessor (the split twins of one version
// would collide as duplicates on a single-dialect provider; the db
// package's own migrations() is unexported — this file lives in
// db_test).
func migrationsFSForTest(t *testing.T) fs.FS {
	t.Helper()
	mfs, err := db.MigrationsFS(db.DialectSQLite)
	if err != nil {
		t.Fatal(err)
	}
	return mfs
}

//go:embed migrations/*.sql
var migrationsTestFS embed.FS

// orgLiteralRe matches every org_-shaped id literal in the migration
// sources (column defaults, the orgs seed INSERT, comments alike — one
// distinct value is allowed to exist in the whole chain).
var orgLiteralRe = regexp.MustCompile(`org_[0-9A-HJKMNP-TVWXYZ]{26}`)

// TestDefaultOrgIDMatchesMigrationLiteral pins the sync law between
// model.DefaultOrgID and the SQL literal baked into the base migration
// chain (00001 seeds the default-org row and stamps every org_id column
// DEFAULT with it): the ONE org_ literal in the sources must be exactly
// the model constant, and a migrated database must carry the seeded row
// under that id. Nothing else pinned this — a drifted literal would
// silently fork the stamp (inserts via DEFAULT vs inserts via the model
// constant would land in two different "default" orgs).
func TestDefaultOrgIDMatchesMigrationLiteral(t *testing.T) {
	// The RAW embed (not the dialect-filtered provider FS): the literal
	// pin must cover BOTH dialect twins of a split migration — a drifted
	// literal in either engine's file would fork the org stamp.
	mfs, err := fs.Sub(migrationsTestFS, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	entries, err := fs.Glob(mfs, "*.sql")
	if err != nil || len(entries) == 0 {
		t.Fatalf("migration glob: %v (entries=%d)", err, len(entries))
	}
	literals := map[string][]string{} // literal -> files using it
	for _, name := range entries {
		raw, err := fs.ReadFile(mfs, name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for _, m := range orgLiteralRe.FindAll(raw, -1) {
			literals[string(m)] = append(literals[string(m)], name)
		}
	}
	if len(literals) != 1 {
		t.Fatalf("the chain must carry exactly ONE org_ literal (the default org), found %d: %v", len(literals), literals)
	}
	for lit := range literals {
		if lit != model.DefaultOrgID {
			t.Fatalf("migration literal %q != model.DefaultOrgID %q — the stamp would fork", lit, model.DefaultOrgID)
		}
	}
	if files := literals[model.DefaultOrgID]; len(files) < 2 {
		t.Fatalf("the default-org literal appears in only %v — it must seed orgs AND stamp column defaults", files)
	}

	// The seed row: a migrated database carries the default org under
	// exactly the model constant's id.
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := d.Read.QueryRowContext(context.Background(),
		`SELECT id FROM orgs`).Scan(&id); err != nil {
		t.Fatalf("default org row missing: %v", err)
	}
	if id != model.DefaultOrgID {
		t.Fatalf("seeded default org id = %q, want model.DefaultOrgID %q", id, model.DefaultOrgID)
	}
	if !model.ValidID(id) || model.IDKind(id) != model.PrefixOrg {
		t.Fatalf("the seeded default org %q is not a grammar-conforming org_ id", id)
	}
}

// TestMigrationUpDownUpCycle pins the chain round trip: full up, full down
// (every file's Down runs, dropping the whole schema), up again —
// converging to the same table set (the fresh-schema policy keeps every
// Down a plain DROP of exactly what its file created).
func TestMigrationUpDownUpCycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.sqlite3")
	d, err := db.Open(context.Background(), "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	ctx := context.Background()
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	before := stampTables(t, d)
	provider, err := goose.NewProvider(goose.DialectSQLite3, d.Write, migrationsFSForTest(t))
	if err != nil {
		t.Fatalf("goose provider: %v", err)
	}
	if _, err := provider.DownTo(ctx, 0); err != nil {
		t.Fatalf("down to 0 (drop the whole schema): %v", err)
	}
	// DownTo(0) must leave NO user table: only goose's own bookkeeping
	// (and engine internals) may survive — previously this was only
	// indirectly tested via the up/down/up convergence below.
	var leftover []string
	for _, tb := range stampTables(t, d) {
		if !exemptTables[tb] {
			leftover = append(leftover, tb)
		}
	}
	if len(leftover) > 0 {
		t.Fatalf("DownTo(0) left %d user table(s) behind: %v — every Down must drop exactly what its file created", len(leftover), leftover)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	after := stampTables(t, d)
	if len(before) != len(after) {
		t.Fatalf("up/down/up changed the table set: %d -> %d", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("up/down/up drifted: %s -> %s", before[i], after[i])
		}
	}
}
