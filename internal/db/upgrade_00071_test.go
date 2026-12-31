package db_test

// upgrade_00071_test.go — the side table of each attachment ref's source,
// migration pins (openspec fix-attachments-swapped, design R1 and R5): the
// columns, the key over (result_id, name, source), the index over
// (testrun_id, stored_at), the two foreign keys, one set of attachments
// rows left as they were and NO BACKFILL on a run from before, a deleted
// result taking its rows, and Down dropping the table with its index. The
// tenancy stamp of org_id is TestTenancySchemaGates'. The Postgres half
// takes the embedded container (skips without docker).

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// shape00071 is the catalog queries of one engine; each answers one line.
type shape00071 struct {
	// present counts the table and its index.
	present string
	// columns lists "name type notnull" in order.
	columns string
	// primaryKey and index list their columns in key order.
	primaryKey, index string
	// foreignKeys lists "column>table on_delete" by column.
	foreignKeys string
}

func pins00071(t *testing.T, d *db.DB, provider *goose.Provider, shape shape00071) {
	t.Helper()
	ctx := context.Background()
	// line reads one line; an aggregate over nothing reads "".
	line := func(q string, args ...any) string {
		t.Helper()
		var s sql.NullString
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&s); err != nil {
			t.Fatalf("%s: %v", firstLine(q), err)
		}
		return s.String
	}
	count := func(q string, args ...any) (n int) {
		t.Helper()
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", firstLine(q), err)
		}
		return n
	}
	exec := func(q string, args ...any) error {
		_, err := d.Write.ExecContext(ctx, d.Rebind(q), args...)
		return err
	}
	must := func(q string, args ...any) {
		t.Helper()
		if err := exec(q, args...); err != nil {
			t.Fatalf("%s: %v", firstLine(q), err)
		}
	}
	const attachment = `SELECT id || ' ' || org_id || ' ' || project_id || ' ' || testrun_id || ' ' || result_id
		|| ' ' || name || ' ' || mime || ' ' || size || ' ' || hash || ' ' || ref || ' ' || stored_at FROM attachments`

	// A run from before: a result with its attachments row, no table yet.
	if _, err := provider.DownTo(ctx, 70); err != nil {
		t.Fatalf("down to 70: %v", err)
	}
	if n := count(shape.present); n != 0 {
		t.Fatalf("the table or its index exists below 71 (%d)", n)
	}
	seedResultWorld(t, d, "run-0071")
	must(`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		VALUES (1, 'att-0071', ?, 'pro-0068', 'run-0071', 'res-0068', 'notes.md', 'text/markdown', 3, 'hash-a', 'ref-a', 100)`,
		model.DefaultOrgID)
	before := line(attachment)
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("up to 71: %v", err)
	}
	if after := line(attachment); after != before {
		t.Errorf("the attachments row changed:\n before %s\n after  %s", before, after)
	}
	if n := count(`SELECT COUNT(*) FROM attachment_sources`); n != 0 {
		t.Errorf("a run from before has %d sources, want none (no backfill)", n)
	}

	// The shape.
	for _, pin := range []struct{ what, query, want string }{
		{"columns", shape.columns, "org_id VARCHAR(30) 1, testrun_id VARCHAR(30) 1, result_id VARCHAR(30) 1, " +
			"name TEXT 1, source TEXT 1, hash TEXT 1, stored_at BIGINT 1"},
		{"primary key", shape.primaryKey, "result_id, name, source"},
		{"index", shape.index, "testrun_id, stored_at"},
		{"foreign keys", shape.foreignKeys, "org_id>orgs NO ACTION, result_id>test_results CASCADE"},
	} {
		if got := line(pin.query); got != pin.want {
			t.Errorf("%s = %q, want %q", pin.what, got, pin.want)
		}
	}

	// Two refs of one name keep one source each, also over one content; one
	// ref keeps one row.
	const insert = `INSERT INTO attachment_sources (org_id, testrun_id, result_id, name, source, hash, stored_at)
		VALUES (?, 'run-0071', 'res-0068', 'notes.md', ?, ?, 100)`
	must(insert, model.DefaultOrgID, "a-attachment.md", "hash-a")
	must(insert, model.DefaultOrgID, "b-attachment.md", "hash-a")
	if err := exec(insert, model.DefaultOrgID, "a-attachment.md", "hash-b"); err == nil {
		t.Error("a second row for one (result_id, name, source) landed")
	}

	// The rows leave with their result, beside its attachments rows.
	must(`DELETE FROM test_results WHERE id = 'res-0068'`)
	if n := count(`SELECT COUNT(*) FROM attachment_sources`); n != 0 {
		t.Errorf("the deleted result left %d sources", n)
	}

	if _, err := provider.DownTo(ctx, 70); err != nil {
		t.Fatalf("down to 70: %v", err)
	}
	if n := count(shape.present); n != 0 {
		t.Fatalf("Down left the table or its index (%d)", n)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if n := count(shape.present); n != 2 {
		t.Fatalf("re-Up restored %d of the table and its index, want 2", n)
	}
}

func TestUpgrade00071Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	pins00071(t, d, provider, shape00071{
		present: `SELECT COUNT(*) FROM sqlite_master WHERE tbl_name = 'attachment_sources'
			AND name IN ('attachment_sources', 'ix_attachment_sources_run')`,
		columns: `SELECT group_concat(name || ' ' || type || ' ' || "notnull", ', ')
			FROM (SELECT name, type, "notnull" FROM pragma_table_info('attachment_sources') ORDER BY cid)`,
		primaryKey: `SELECT group_concat(name, ', ')
			FROM (SELECT name FROM pragma_table_info('attachment_sources') WHERE pk > 0 ORDER BY pk)`,
		index: `SELECT group_concat(name, ', ')
			FROM (SELECT name FROM pragma_index_info('ix_attachment_sources_run') ORDER BY seqno)`,
		foreignKeys: `SELECT group_concat("from" || '>' || "table" || ' ' || on_delete, ', ')
			FROM (SELECT "from", "table", on_delete FROM pragma_foreign_key_list('attachment_sources') ORDER BY "from")`,
	})
}

func TestUpgrade00071Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00071 Postgres pins skipped: %v", err)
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
	var d *db.DB
	// The container logs "ready" once before its restart: give the port a
	// moment.
	for deadline := time.Now().Add(30 * time.Second); ; time.Sleep(200 * time.Millisecond) {
		if d, err = db.Open(ctx, dsn); err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(err)
		}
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
	pins00071(t, d, provider, shape00071{
		present: `SELECT (SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'attachment_sources')
			+ (SELECT COUNT(*) FROM pg_indexes WHERE tablename = 'attachment_sources' AND indexname = 'ix_attachment_sources_run')`,
		columns: `SELECT string_agg(column_name || ' '
				|| CASE WHEN data_type = 'character varying' THEN 'VARCHAR(' || character_maximum_length || ')' ELSE upper(data_type) END
				|| CASE WHEN is_nullable = 'NO' THEN ' 1' ELSE ' 0' END, ', ' ORDER BY ordinal_position)
			FROM information_schema.columns WHERE table_name = 'attachment_sources'`,
		primaryKey: `SELECT string_agg(a.attname, ', ' ORDER BY x.ord)
			FROM pg_index i
			JOIN LATERAL unnest(i.indkey) WITH ORDINALITY x(attnum, ord) ON true
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = x.attnum
			WHERE i.indisprimary AND i.indrelid = 'attachment_sources'::regclass`,
		index: `SELECT string_agg(a.attname, ', ' ORDER BY x.ord)
			FROM pg_index i
			JOIN LATERAL unnest(i.indkey) WITH ORDINALITY x(attnum, ord) ON true
			JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = x.attnum
			WHERE i.indexrelid = 'ix_attachment_sources_run'::regclass`,
		foreignKeys: `SELECT string_agg(a.attname || '>' || f.relname || ' '
				|| CASE con.confdeltype WHEN 'c' THEN 'CASCADE' WHEN 'a' THEN 'NO ACTION' ELSE con.confdeltype::text END,
				', ' ORDER BY a.attname)
			FROM pg_constraint con
			JOIN pg_class f ON f.oid = con.confrelid
			JOIN pg_attribute a ON a.attrelid = con.conrelid AND a.attnum = con.conkey[1]
			WHERE con.contype = 'f' AND con.conrelid = 'attachment_sources'::regclass`,
	})
}
