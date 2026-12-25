package db_test

// upgrade_00068_test.go — the container fixtures' store, migration pins
// (openspec add-allure2-container-ingest, design §5 and §11 P16/M23; the
// house's per-migration shape of 00066/00067): the column on test_results
// with NOT NULL DEFAULT '', the partial index that serves the
// children-to-rows probe, the result_containers side table (columns, keys,
// the child index, the cascade from its testrun, the compressed-content
// columns read back byte-identical), NO BACKFILL (a row ingested before
// the migration reads '' after it), and Down dropping exactly the three;
// the house's up/down/up cycle (TestMigrationUpDownUpCycle) covers the
// chain. The Postgres half takes the embedded container (skips without
// docker; CI's R10 guard keeps the skip honest); the SQLite leg carries
// the laws. The EXPLAIN pin of the probe itself lives with the ingest's
// (internal/ingest/att_explain_test.go, the shared builder's render).

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// seedResultWorld seeds one project, run, case and result row through
// Rebind (the same statements on either dialect) so a test_results row
// exists to read source_uuid off. The result INSERT names nothing this
// migration adds: the row is the shape an ingest before 00068 left.
func seedResultWorld(t *testing.T, d *db.DB, run string) {
	t.Helper()
	ctx := context.Background()
	exec := func(sqlStr string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(sqlStr), args...); err != nil {
			t.Fatalf("%s: %v", firstLine(sqlStr), err)
		}
	}
	exec(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES (?, ?, 'pro-0068', 'pro-0068', 1)`,
		"pro-0068", model.DefaultOrgID)
	exec(`INSERT INTO testruns (id, org_id, project_id, external_ref, title, lifecycle, created_at)
		VALUES (?, ?, 'pro-0068', 'ref-0068', '', 'live', 100)`, run, model.DefaultOrgID)
	exec(`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		VALUES ('case-0068', ?, 'pro-0068', 'sk-0068', 'full-name-hash', 'fn-0068', 'case-0068', 1)`, model.DefaultOrgID)
	exec(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (1, 'res-0068', ?, ?, 'pro-0068', 'case-0068', 'r-result.json', 1, 'passed', 100)`,
		model.DefaultOrgID, run)
}

// TestUpgrade00068Shape pins the column, its default, the partial index
// with its WHERE, the side table's shape and cascade, the no-backfill law
// (a row seeded at 67 reads the empty string at 68), and the Down round
// trip, on SQLite.
func TestUpgrade00068Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()

	// The pre-migration state: nothing of this file exists, and a result
	// row ingested there keeps source_uuid '' once the file lands (no
	// backfill: the DB alone cannot derive the uuid).
	if _, err := provider.DownTo(ctx, 67); err != nil {
		t.Fatalf("down to 67: %v", err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('test_results') WHERE name = 'source_uuid'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("the column exists below 68")
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE name = 'result_containers'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("the table exists below 68")
	}
	seedResultWorld(t, d, "run-0068")
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up to 68: %v", err)
	}

	// The column: NOT NULL, default '' (every pre-migration row reads it).
	rows, err := d.Read.QueryContext(ctx, `SELECT "notnull", type, COALESCE(dflt_value, '') FROM pragma_table_info('test_results') WHERE name = 'source_uuid'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	cols := 0
	for rows.Next() {
		var typ, dflt string
		var notNull int
		if err := rows.Scan(&notNull, &typ, &dflt); err != nil {
			t.Fatal(err)
		}
		cols++
		if notNull != 1 {
			t.Errorf("column source_uuid is nullable")
		}
		if typ != "TEXT" || dflt != "''" {
			t.Errorf("column source_uuid = %s default %q, want TEXT default ''", typ, dflt)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	if cols != 1 {
		t.Fatalf("source_uuid columns = %d, want exactly one", cols)
	}
	var su string
	if err := d.Read.QueryRowContext(ctx, `SELECT source_uuid FROM test_results WHERE id = 'res-0068'`).Scan(&su); err != nil {
		t.Fatal(err)
	}
	if su != "" {
		t.Fatalf("a pre-migration result reads source_uuid %q, want '' (no backfill)", su)
	}

	// The partial index, with its WHERE.
	var sqlText string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE type = 'index' AND name = 'ix_results_source_uuid'`).Scan(&sqlText); err != nil {
		t.Fatalf("ix_results_source_uuid: %v", err)
	}
	if !strings.Contains(sqlText, "(testrun_id, source_uuid)") || !strings.Contains(sqlText, "WHERE source_uuid <> ''") {
		t.Errorf("ix_results_source_uuid = %q, want the (testrun_id, source_uuid) partial index on source_uuid <> ''", sqlText)
	}

	// The side table's columns (name, type, notnull) in order.
	wantCols := []struct{ name, typ string }{
		{"rid", "BIGINT"}, {"id", "TEXT"}, {"org_id", "VARCHAR(30)"}, {"project_id", "TEXT"},
		{"testrun_id", "VARCHAR(30)"}, {"child_uuid", "TEXT"}, {"container_uuid", "TEXT"},
		{"filename", "TEXT"}, {"version", "INTEGER"}, {"befores_json", "BYTEA"},
		{"afters_json", "BYTEA"}, {"created_at", "BIGINT"},
	}
	crows, err := d.Read.QueryContext(ctx,
		`SELECT name, type, "notnull" FROM pragma_table_info('result_containers') ORDER BY cid`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = crows.Close() }()
	var got []string
	for crows.Next() {
		var name, typ string
		var notNull int
		if err := crows.Scan(&name, &typ, &notNull); err != nil {
			t.Fatal(err)
		}
		if notNull != 1 {
			t.Errorf("result_containers.%s is nullable", name)
		}
		got = append(got, name+" "+typ)
	}
	if err := crows.Err(); err != nil {
		t.Fatal(err)
	}

	if len(got) != len(wantCols) {
		t.Fatalf("result_containers columns = %v", got)
	}
	for i, w := range wantCols {
		if got[i] != w.name+" "+w.typ {
			t.Errorf("result_containers column %d = %q, want %q", i, got[i], w.name+" "+w.typ)
		}
	}
	// Its keys: the unique (testrun_id, filename, child_uuid) — a
	// constraint, so its autoindex carries no SQL text: read it through
	// index_list/index_info — and the child index.
	sawUnique := false
	ilrows, err := d.Read.QueryContext(ctx, `SELECT name FROM pragma_index_list('result_containers') WHERE "unique" = 1 AND origin = 'u'`)
	if err != nil {
		t.Fatalf("the unique keys: %v", err)
	}
	defer func() { _ = ilrows.Close() }()
	var uniqueIdx []string
	for ilrows.Next() {
		var name string
		if err := ilrows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		uniqueIdx = append(uniqueIdx, name)
	}
	if err := ilrows.Err(); err != nil {
		t.Fatal(err)
	}

	for _, name := range uniqueIdx {
		var cols string
		if err := d.Read.QueryRowContext(ctx,
			`SELECT group_concat(name, ', ') FROM (SELECT name FROM pragma_index_info(?) ORDER BY seqno)`, name).Scan(&cols); err != nil {
			t.Fatalf("the unique key %s: %v", name, err)
		}
		if cols == "testrun_id, filename, child_uuid" {
			sawUnique = true
		}
	}
	if !sawUnique {
		t.Errorf("no unique key over (testrun_id, filename, child_uuid) on result_containers (unique indexes: %v)", uniqueIdx)
	}
	var childSQL string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE type = 'index' AND name = 'ix_result_containers_child'`).Scan(&childSQL); err != nil {
		t.Fatalf("ix_result_containers_child: %v", err)
	}
	if !strings.Contains(childSQL, "(testrun_id, child_uuid)") {
		t.Errorf("ix_result_containers_child = %q, want (testrun_id, child_uuid)", childSQL)
	}
	fkrows, err := d.Read.QueryContext(ctx, `SELECT "table", on_delete FROM pragma_foreign_key_list('result_containers')`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = fkrows.Close() }()
	sawCascade := false
	for fkrows.Next() {
		var table, onDelete string
		if err := fkrows.Scan(&table, &onDelete); err != nil {
			t.Fatal(err)
		}
		if table == "testruns" && onDelete == "CASCADE" {
			sawCascade = true
		}
	}
	if err := fkrows.Err(); err != nil {
		t.Fatal(err)
	}

	if !sawCascade {
		t.Errorf("result_containers does not cascade from testruns")
	}

	// The compressed-content columns: bytes in, the same bytes out; the
	// codec's frame decodes to the entries as written; the run's purge
	// sweeps the row.
	befores := db.CompressContent([]byte(`[{"name":"login session","status":"passed","start":1900,"stop":1990}]`))
	afters := db.CompressContent([]byte(`[{"name":"logout session","status":"passed"}]`))
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO result_containers (rid, id, org_id, project_id, testrun_id, child_uuid, container_uuid, filename, version, befores_json, afters_json, created_at)
		VALUES (7, 'rc-0068', ?, 'pro-0068', 'run-0068', '9f8e7d6c', '7a6b5c4d', 'b2c3d4e5-container.json', 1, ?, ?, 100)`),
		model.DefaultOrgID, befores, afters); err != nil {
		t.Fatalf("insert a container row: %v", err)
	}
	var gotB, gotA []byte
	if err := d.Read.QueryRowContext(ctx,
		`SELECT befores_json, afters_json FROM result_containers WHERE id = 'rc-0068'`).Scan(&gotB, &gotA); err != nil {
		t.Fatalf("read the container row: %v", err)
	}
	if string(gotB) != string(befores) || string(gotA) != string(afters) {
		t.Errorf("the compressed columns read back altered: %d/%d bytes in, %d/%d out", len(befores), len(afters), len(gotB), len(gotA))
	}
	if dec, ok := db.DecompressContent(gotB); !ok || !strings.Contains(string(dec), "login session") {
		t.Errorf("befores_json does not decode to the entries as written: %q", dec)
	}
	// The unique key is the law: the same (run, filename, child) twice is refused.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO result_containers (rid, id, org_id, project_id, testrun_id, child_uuid, container_uuid, filename, version, befores_json, afters_json, created_at)
		VALUES (8, 'rc-0068b', ?, 'pro-0068', 'run-0068', '9f8e7d6c', '7a6b5c4d', 'b2c3d4e5-container.json', 1, ?, ?, 100)`),
		model.DefaultOrgID, befores, afters); err == nil {
		t.Fatal("a second row under the same (testrun_id, filename, child_uuid) landed: the unique key is gone")
	}
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM testruns WHERE id = 'run-0068'`); err != nil {
		t.Fatalf("purge the run: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM result_containers WHERE testrun_id = 'run-0068'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("the run's purge left %d container rows behind (CASCADE)", n)
	}

	// Down drops exactly the table, the index and the column; Up restores them.
	if _, err := provider.DownTo(ctx, 67); err != nil {
		t.Fatalf("down to 67: %v", err)
	}
	for _, probe := range []struct {
		what, q string
	}{
		{"source_uuid column", `SELECT COUNT(*) FROM pragma_table_info('test_results') WHERE name = 'source_uuid'`},
		{"ix_results_source_uuid", `SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'ix_results_source_uuid'`},
		{"result_containers", `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'result_containers'`},
		{"ix_result_containers_child", `SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'ix_result_containers_child'`},
	} {
		if err := d.Read.QueryRowContext(ctx, probe.q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("Down left the %s behind", probe.what)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('test_results') WHERE name = 'source_uuid'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("re-Up restored %d source_uuid columns, want 1", n)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'result_containers'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("re-Up restored %d result_containers tables, want 1", n)
	}
}

// TestUpgrade00068Postgres is the Postgres half: the same shape under
// information_schema (the two compressed columns BYTEA there), the
// partial index, the no-backfill read and the Down round trip.
func TestUpgrade00068Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00068 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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

	// The column: name, type, default, nullability.
	var typ, dflt, nullable string
	if err := d.Read.QueryRowContext(ctx, `
		SELECT data_type, column_default, is_nullable
		FROM information_schema.columns
		WHERE table_name = 'test_results' AND column_name = 'source_uuid'`).Scan(&typ, &dflt, &nullable); err != nil {
		t.Fatalf("source_uuid on Postgres: %v", err)
	}
	if nullable != "NO" || typ != "text" {
		t.Errorf("column source_uuid = %s nullable=%s, want text NOT NULL", typ, nullable)
	}
	if !strings.Contains(dflt, "''") {
		t.Errorf("column source_uuid default = %q, want ''", dflt)
	}

	// The partial index, with its WHERE.
	var indexdef string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT indexdef FROM pg_indexes WHERE indexname = 'ix_results_source_uuid'`).Scan(&indexdef); err != nil {
		t.Fatalf("ix_results_source_uuid on Postgres: %v", err)
	}
	if !strings.Contains(indexdef, "(testrun_id, source_uuid)") || !strings.Contains(indexdef, "WHERE") {
		t.Errorf("ix_results_source_uuid = %q, want a partial index on (testrun_id, source_uuid)", indexdef)
	}

	// The side table: the two compressed columns are bytea; the child index
	// and the unique key stand.
	rows, err := d.Read.QueryContext(ctx, `
		SELECT column_name, data_type, is_nullable FROM information_schema.columns
		WHERE table_name = 'result_containers' ORDER BY ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	cols := map[string][2]string{}
	for rows.Next() {
		var name, dt, nul string
		if err := rows.Scan(&name, &dt, &nul); err != nil {
			t.Fatal(err)
		}
		cols[name] = [2]string{dt, nul}
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	for _, c := range []string{"rid", "id", "org_id", "project_id", "testrun_id", "child_uuid", "container_uuid", "filename", "version", "befores_json", "afters_json", "created_at"} {
		if _, ok := cols[c]; !ok {
			t.Errorf("result_containers lacks %s", c)
		} else if cols[c][1] != "NO" {
			t.Errorf("result_containers.%s is nullable", c)
		}
	}
	if cols["befores_json"][0] != "bytea" || cols["afters_json"][0] != "bytea" {
		t.Errorf("the compressed columns = %s/%s, want bytea/bytea", cols["befores_json"][0], cols["afters_json"][0])
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT indexdef FROM pg_indexes WHERE indexname = 'ix_result_containers_child'`).Scan(&indexdef); err != nil {
		t.Fatalf("ix_result_containers_child on Postgres: %v", err)
	}
	if !strings.Contains(indexdef, "(testrun_id, child_uuid)") {
		t.Errorf("ix_result_containers_child = %q, want (testrun_id, child_uuid)", indexdef)
	}

	// A seeded row: source_uuid defaults to '' (no backfill); the
	// compressed columns take the bytes.
	seedResultWorld(t, d, "run-pg-0068")
	var su string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT source_uuid FROM test_results WHERE id = 'res-0068'`).Scan(&su); err != nil {
		t.Fatal(err)
	}
	if su != "" {
		t.Fatalf("a result seeded without the column reads source_uuid %q, want ''", su)
	}
	befores := db.CompressContent([]byte(`[{"name":"login session","status":"passed","start":1900,"stop":1990}]`))
	if _, err := d.Write.ExecContext(ctx, `
		INSERT INTO result_containers (rid, id, org_id, project_id, testrun_id, child_uuid, container_uuid, filename, version, befores_json, afters_json, created_at)
		VALUES (7, 'rc-pg-0068', $1, 'pro-0068', 'run-pg-0068', '9f8e7d6c', '7a6b5c4d', 'b2c3d4e5-container.json', 1, $2, $3, 100)`,
		model.DefaultOrgID, befores, befores); err != nil {
		t.Fatalf("insert a container row on Postgres: %v", err)
	}
	var gotB []byte
	if err := d.Read.QueryRowContext(ctx,
		`SELECT befores_json FROM result_containers WHERE id = 'rc-pg-0068'`).Scan(&gotB); err != nil {
		t.Fatalf("read the container row on Postgres: %v", err)
	}
	if string(gotB) != string(befores) {
		t.Errorf("befores_json read back altered on Postgres: %d bytes in, %d out", len(befores), len(gotB))
	}

	if _, err := provider.DownTo(ctx, 67); err != nil {
		t.Fatalf("down to 67: %v", err)
	}
	var left int
	if err := d.Read.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'test_results' AND column_name = 'source_uuid'`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("Postgres Down left the source_uuid column behind")
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'result_containers'`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("Postgres Down left result_containers behind")
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_indexes WHERE indexname = 'ix_results_source_uuid'`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("Postgres Down left ix_results_source_uuid behind")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
}
