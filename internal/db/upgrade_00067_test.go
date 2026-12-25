package db_test

// upgrade_00067_test.go — the batch packs' index migration pins (openspec
// add-ingest-batch-packs, design §3): the two tables with their columns,
// primary keys, foreign keys and the three indexes; the CHECKs live at the
// database (a memberless pack, a foreign encoding, a zero-length frame, a
// negative offset and a foreign stored_as are each refused by themselves);
// every pre-existing blobs row reads 'blob'; a pack dies with its batch, a
// member with its pack; and Down drops exactly the two tables, the three
// indexes and the column. The house's up/down/up cycle
// (TestMigrationUpDownUpCycle) covers the chain; the tenancy gates cover
// the org stamp on both new tables. The Postgres half takes the embedded
// container (skips without docker; CI's R10 guard keeps the skip honest);
// the SQLite leg carries the laws.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// packProbe seeds one batch and returns its id: the CHECK probes ride a
// seeded batch because the pack row's FK needs one.
func packProbe(t *testing.T, e interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}, rebind func(string) string, org string) string {
	t.Helper()
	const id = "0123456789abcdef0123456789abcdef"
	if _, err := e.ExecContext(context.Background(), rebind(
		`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at)
		 VALUES (?, ?, ?, ?, 0, 0, 1)`), id, org, "proj_packs", "run packs"); err != nil {
		t.Fatalf("seed batch: %v", err)
	}
	return id
}

const packProbeHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

// packInsert is a valid pack row for the probe batch, with one column
// overridden by each probe.
const packInsert = `INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, created_at)
	VALUES (?, ?, 'proj_packs', 'run packs', ?, ?, 100, 1, 1)`

// TestUpgrade00067Shape pins the schema on a fully migrated SQLite
// database: the tables and their columns in the design's order, the
// primary keys, the foreign keys (the pack's id IS its batch's; a member
// dies with its pack), the three indexes (the flagged one partial), the
// CHECKs refusing on their own, the 'blob' default on an existing ledger
// row, and the Down round trip.
func TestUpgrade00067Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()
	const org = "org_00000000000000000000000001"

	// The columns, in order, none nullable. (last_accessed_at rides
	// 00069_access_stamps, place and placed_at ride
	// 00070_cold_storage_place, not this file — named here because the
	// shape reads the fully migrated table.)
	for table, want := range map[string]string{
		"raw_packs":        "id,org_id,project_id,testrun_id,storage_key,sha256,size,members,format_version,created_at,missing_at,last_accessed_at,place,placed_at",
		"raw_pack_members": "pack_id,org_id,hash,frame_offset,frame_len,size,encoding",
	} {
		cols, nullable := sqliteColumns(t, d, table)
		if strings.Join(cols, ",") != want {
			t.Fatalf("%s columns = %v, want %s", table, cols, want)
		}
		if nullable != 0 {
			t.Fatalf("%s: %d nullable columns, want none", table, nullable)
		}
	}

	// The primary keys: the pack's id; (pack_id, hash) on the member.
	for table, want := range map[string]string{"raw_packs": "id", "raw_pack_members": "pack_id,hash"} {
		var pk string
		if err := d.Read.QueryRowContext(ctx,
			`SELECT group_concat(name, ',') FROM (SELECT name FROM pragma_table_info(?) WHERE pk > 0 ORDER BY pk)`, table).Scan(&pk); err != nil {
			t.Fatalf("%s: pk probe: %v", table, err)
		}
		if pk != want {
			t.Errorf("%s primary key = %q, want %q", table, pk, want)
		}
	}

	// The foreign keys: the pack's id → its batch (cascade), the member's
	// pack → the pack (cascade), and the org stamp on both tables.
	for table, want := range map[string][]string{
		"raw_packs":        {"id>upload_batches", "org_id>orgs"},
		"raw_pack_members": {"pack_id>raw_packs", "org_id>orgs"},
	} {
		got := sqliteForeignKeys(t, d, table)
		if len(got) != len(want) {
			t.Errorf("%s carries %d foreign keys %v, want exactly %v", table, len(got), got, want)
		}
		for _, fk := range want {
			if !got[fk] {
				t.Errorf("%s lacks the foreign key %s (has %v)", table, fk, got)
			}
		}
	}

	// The three indexes (the flagged one partial) and the unique storage key.
	idx := sqliteIndexes(t, d)
	for _, want := range []string{"ix_raw_packs_testrun", "ix_raw_packs_missing", "ix_raw_pack_members_hash"} {
		if _, ok := idx[want]; !ok {
			t.Errorf("index %s missing (have %v)", want, keys(idx))
		}
	}
	if !strings.Contains(idx["ix_raw_packs_missing"], "WHERE missing_at != 0") {
		t.Errorf("the flagged-packs index is not partial: %q", idx["ix_raw_packs_missing"])
	}
	// The defaults: an existing ledger row reads 'blob'; a pack row's flag
	// and version default.
	var storedAs string
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO blobs (org_id, hash, size, stored_at) VALUES (?, ?, 1, 1)`), org, packProbeHash); err != nil {
		t.Fatalf("seed blob: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT stored_as FROM blobs WHERE org_id = ? AND hash = ?`), org, packProbeHash).Scan(&storedAs); err != nil {
		t.Fatal(err)
	}
	if storedAs != "blob" {
		t.Fatalf("a pre-existing blobs row reads stored_as %q, want 'blob' (nothing rewritten)", storedAs)
	}

	// The CHECKs are live at the database, each refusing by itself.
	batch := packProbe(t, d.Write, d.Rebind, org)
	const key = "p/proj_packs/l/run packs/packs/" + "0123456789abcdef0123456789abcdef" + ".tpk"
	const memberInsert = `INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding) VALUES (%s, ?, ?, %s, %s, 5, '%s')`
	for _, probe := range []struct {
		name, stmt string
		args       []any
	}{
		{"members >= 1", strings.Replace(packInsert, "100, 1, 1)", "100, 0, 1)", 1), []any{batch, org, key, packProbeHash}},
		{"encoding", fmt.Sprintf(memberInsert, "?", "0", "10", "gzip"), []any{batch, org, packProbeHash}},
		{"frame_len > 0", fmt.Sprintf(memberInsert, "?", "0", "0", "raw"), []any{batch, org, packProbeHash}},
		{"frame_offset >= 0", fmt.Sprintf(memberInsert, "?", "-1", "10", "raw"), []any{batch, org, packProbeHash}},
		{"a member's pack (the FK)", fmt.Sprintf(memberInsert, "'ffffffffffffffffffffffffffffffff'", "0", "10", "raw"), []any{org, packProbeHash}},
		{"a pack's batch (the FK)", strings.Replace(packInsert, "VALUES (?, ?, 'proj_packs'", "VALUES ('ffffffffffffffffffffffffffffffff', ?, 'proj_packs'", 1), []any{org, key, packProbeHash}},
	} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(probe.stmt), probe.args...); err == nil {
			t.Errorf("SQLite: %s did not refuse", probe.name)
		}
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`UPDATE blobs SET stored_as = 'tile' WHERE hash = ?`), packProbeHash); err == nil {
		t.Error("SQLite: the stored_as CHECK did not refuse 'tile'")
	}
	// A member row needs its pack first: the valid pair stores, 'pack' stores.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(packInsert), batch, org, key, packProbeHash); err != nil {
		t.Fatalf("the valid pack row refused: %v", err)
	}
	// One object per storage key: a second batch under the same key refuses
	// (the UNIQUE constraint; SQLite's auto-index carries no SQL to read).
	other := "fedcba9876543210fedcba9876543210"
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at) VALUES (?, ?, 'proj_packs', 'run packs', 0, 0, 1)`), other, org); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(packInsert), other, org, key, packProbeHash); err == nil {
		t.Error("SQLite: a second pack row under the same storage key was accepted (storage_key must be UNIQUE)")
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding) VALUES (?, ?, ?, 6, 59, 5, 'zstd')`), batch, org, packProbeHash); err != nil {
		t.Fatalf("the valid member row refused: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`UPDATE blobs SET stored_as = 'pack' WHERE hash = ?`), packProbeHash); err != nil {
		t.Fatalf("stored_as 'pack' refused: %v", err)
	}
	var version, missing int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT format_version, missing_at FROM raw_packs WHERE id = ?`), batch).Scan(&version, &missing); err != nil {
		t.Fatal(err)
	}
	if version != 1 || missing != 0 {
		t.Fatalf("a fresh pack row reads version %d flag %d, want 1 0", version, missing)
	}
	// The pack's id IS its batch's: the batch's delete takes the pack and
	// its member with it (both cascades).
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`DELETE FROM upload_batches WHERE id = ?`), batch); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"raw_packs", "raw_pack_members"} {
		var n int
		if err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT COUNT(*) FROM `+table)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%s kept %d row(s) after the batch's delete (the cascade is missing)", table, n)
		}
	}

	// Down drops exactly the two tables, the three indexes and the column;
	// Up restores them.
	if _, err := provider.DownTo(ctx, 66); err != nil {
		t.Fatalf("down to 66: %v", err)
	}
	for _, name := range []string{"raw_packs", "raw_pack_members", "ix_raw_packs_testrun", "ix_raw_packs_missing", "ix_raw_pack_members_hash"} {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("Down left %s behind", name)
		}
	}
	var left int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info('blobs') WHERE name = 'stored_as'`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatal("Down left blobs.stored_as behind")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE name IN ('raw_packs', 'raw_pack_members')`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 2 {
		t.Fatalf("re-Up restored %d pack tables, want 2", left)
	}
}

// TestUpgrade00067Postgres is the Postgres half: the same shape under
// information_schema, the CHECKs refusing on their own, the 'blob'
// default on an existing row, both cascades, and the Down round trip.
func TestUpgrade00067Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00067 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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
	t.Cleanup(func() { _ = d.Close() })
	pgFS, err := db.MigrationsFS(db.DialectPostgres)
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, d.Write, pgFS)
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("migrate up: %v", err)
	}
	const org = "org_00000000000000000000000001"

	// The columns, every one NOT NULL, in order.
	for table, want := range map[string]string{
		"raw_packs":        "id,org_id,project_id,testrun_id,storage_key,sha256,size,members,format_version,created_at,missing_at,last_accessed_at,place,placed_at",
		"raw_pack_members": "pack_id,org_id,hash,frame_offset,frame_len,size,encoding",
	} {
		cols, nullable := postgresColumns(t, d, table)
		if strings.Join(cols, ",") != want {
			t.Fatalf("Postgres %s columns = %v, want %s", table, cols, want)
		}
		if nullable != 0 {
			t.Fatalf("Postgres %s: %d nullable columns, want none", table, nullable)
		}
	}
	var dflt string
	if err := d.Read.QueryRowContext(ctx, `
		SELECT column_default FROM information_schema.columns
		WHERE table_name = 'blobs' AND column_name = 'stored_as'`).Scan(&dflt); err != nil {
		t.Fatalf("blobs.stored_as: %v (M10a reds a missing column)", err)
	}
	if !strings.Contains(dflt, "'blob'") {
		t.Errorf("blobs.stored_as default = %q, want 'blob'", dflt)
	}

	// An existing ledger row reads 'blob'; the CHECK refuses 'tile'; 'pack' stores.
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO blobs (org_id, hash, size, stored_at) VALUES ($1, $2, 1, 1)`, org, packProbeHash); err != nil {
		t.Fatalf("seed blob: %v", err)
	}
	var storedAs string
	if err := d.Read.QueryRowContext(ctx, `SELECT stored_as FROM blobs WHERE org_id = $1 AND hash = $2`, org, packProbeHash).Scan(&storedAs); err != nil {
		t.Fatal(err)
	}
	if storedAs != "blob" {
		t.Fatalf("Postgres: a pre-existing blobs row reads stored_as %q, want 'blob'", storedAs)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE blobs SET stored_as = 'tile' WHERE hash = $1`, packProbeHash); err == nil {
		t.Error("Postgres: the stored_as CHECK did not refuse 'tile'")
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE blobs SET stored_as = 'pack' WHERE hash = $1`, packProbeHash); err != nil {
		t.Fatalf("Postgres: stored_as 'pack' refused: %v", err)
	}

	// The CHECK probes ride a seeded batch; each refuses by itself.
	batch := packProbe(t, d.Write, d.Rebind, org)
	const key = "p/proj_packs/l/run packs/packs/0123456789abcdef0123456789abcdef.tpk"
	// The placeholders are re-bound ($n) from the same portable spelling.
	pgMember := func(pack, offset, length, enc string) string {
		return d.Rebind(fmt.Sprintf(`INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding) VALUES (%s, ?, ?, %s, %s, 5, '%s')`, pack, offset, length, enc))
	}
	for _, probe := range []struct {
		name, stmt string
		args       []any
	}{
		{"members >= 1", d.Rebind(strings.Replace(packInsert, "100, 1, 1)", "100, 0, 1)", 1)), []any{batch, org, key, packProbeHash}},
		{"encoding", pgMember("?", "0", "10", "gzip"), []any{batch, org, packProbeHash}},
		{"frame_len > 0", pgMember("?", "0", "0", "raw"), []any{batch, org, packProbeHash}},
		{"frame_offset >= 0", pgMember("?", "-1", "10", "raw"), []any{batch, org, packProbeHash}},
		{"a member's pack (the FK)", pgMember("'ffffffffffffffffffffffffffffffff'", "0", "10", "raw"), []any{org, packProbeHash}},
		{"a pack's batch (the FK)", d.Rebind(strings.Replace(packInsert, "VALUES (?, ?, 'proj_packs'", "VALUES ('ffffffffffffffffffffffffffffffff', ?, 'proj_packs'", 1)), []any{org, key, packProbeHash}},
	} {
		if _, err := d.Write.ExecContext(ctx, probe.stmt, probe.args...); err == nil {
			t.Errorf("Postgres: %s did not refuse", probe.name)
		}
	}
	// The valid pair stores; the batch's delete takes both rows with it.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(packInsert), batch, org, key, packProbeHash); err != nil {
		t.Fatalf("Postgres: the valid pack row refused: %v", err)
	}
	other := "fedcba9876543210fedcba9876543210"
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at) VALUES ($1, $2, 'proj_packs', 'run packs', 0, 0, 1)`, other, org); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(packInsert), other, org, key, packProbeHash); err == nil {
		t.Error("Postgres: a second pack row under the same storage key was accepted (storage_key must be UNIQUE)")
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding) VALUES ($1, $2, $3, 6, 59, 5, 'zstd')`, batch, org, packProbeHash); err != nil {
		t.Fatalf("Postgres: the valid member row refused: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM upload_batches WHERE id = $1`, batch); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"raw_packs", "raw_pack_members"} {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("Postgres: %s kept %d row(s) after the batch's delete (the cascade is missing)", table, n)
		}
	}

	// Down drops exactly the two tables and the column; Up restores them.
	if _, err := provider.DownTo(ctx, 66); err != nil {
		t.Fatalf("down to 66: %v", err)
	}
	for _, probe := range []struct{ q, what string }{
		{`SELECT COUNT(*) FROM information_schema.tables WHERE table_name IN ('raw_packs', 'raw_pack_members')`, "pack tables"},
		{`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = 'blobs' AND column_name = 'stored_as'`, "blobs.stored_as"},
	} {
		var left int
		if err := d.Read.QueryRowContext(ctx, probe.q).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if left != 0 {
			t.Fatalf("Postgres Down left %d %s behind", left, probe.what)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	var back int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM information_schema.tables WHERE table_name IN ('raw_packs', 'raw_pack_members')`).Scan(&back); err != nil {
		t.Fatal(err)
	}
	if back != 2 {
		t.Fatalf("Postgres re-Up restored %d pack tables, want 2", back)
	}
}

// sqliteColumns lists a table's columns in order and counts its nullable
// ones (pragma_table_info: "notnull" is 1 for NOT NULL).
func sqliteColumns(t *testing.T, d *db.DB, table string) ([]string, int) {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT name, "notnull" FROM pragma_table_info(?) ORDER BY cid`, table)
	if err != nil {
		t.Fatalf("%s: pragma table_info: %v", table, err)
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	nullable := 0
	for rows.Next() {
		var name string
		var notNull int
		if err := rows.Scan(&name, &notNull); err != nil {
			t.Fatal(err)
		}
		cols = append(cols, name)
		if notNull != 1 {
			nullable++
			t.Errorf("%s.%s is nullable", table, name)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return cols, nullable
}

// sqliteForeignKeys lists a table's foreign keys as from>table pairs.
func sqliteForeignKeys(t *testing.T, d *db.DB, table string) map[string]bool {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT "from", "table" FROM pragma_foreign_key_list(?)`, table)
	if err != nil {
		t.Fatalf("%s: fk list: %v", table, err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string]bool{}
	for rows.Next() {
		var from, target string
		if err := rows.Scan(&from, &target); err != nil {
			t.Fatal(err)
		}
		got[from+">"+target] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return got
}

// sqliteIndexes lists the indexes on the two pack tables by name with
// their SQL (an auto-index carries none).
func sqliteIndexes(t *testing.T, d *db.DB) map[string]string {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(),
		`SELECT name, COALESCE(sql, '') FROM sqlite_master WHERE type = 'index' AND tbl_name IN ('raw_packs', 'raw_pack_members')`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	idx := map[string]string{}
	for rows.Next() {
		var name, body string
		if err := rows.Scan(&name, &body); err != nil {
			t.Fatal(err)
		}
		idx[name] = body
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return idx
}

// postgresColumns lists a table's columns in order and counts its nullable
// ones (information_schema.columns).
func postgresColumns(t *testing.T, d *db.DB, table string) ([]string, int) {
	t.Helper()
	rows, err := d.Read.QueryContext(context.Background(), `
		SELECT column_name, is_nullable FROM information_schema.columns
		WHERE table_name = $1 ORDER BY ordinal_position`, table)
	if err != nil {
		t.Fatalf("%s: information_schema: %v", table, err)
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	nullable := 0
	for rows.Next() {
		var name, isNullable string
		if err := rows.Scan(&name, &isNullable); err != nil {
			t.Fatal(err)
		}
		if isNullable != "NO" {
			nullable++
			t.Errorf("%s.%s is nullable", table, name)
		}
		cols = append(cols, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return cols, nullable
}

// keys is a small helper for the index probes.
func keys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
