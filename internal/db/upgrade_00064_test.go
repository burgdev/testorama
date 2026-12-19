package db_test

// upgrade_00064_test.go — the MCP session table's migration pins (openspec
// add-mcp-session-store, P9): the applied shape is design §3's DDL on BOTH
// engines — the table with its three NOT NULL columns and its one index by
// name — and nothing of it survives Down; the house's up/down/up cycle test
// (TestMigrationUpDownUpCycle) covers the chain. The Postgres half takes the
// embedded container (skips without docker; CI's R10 guard keeps the skip
// honest); the SQLite leg carries the laws.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// TestUpgrade00064Shape pins the table, its columns and its index on a fully
// migrated SQLite database, and that Down removes exactly them.
func TestUpgrade00064Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()
	for _, name := range []string{"mcp_sessions", "ix_mcp_sessions_last_seen"} {
		if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name); n != 1 {
			t.Errorf("sqlite_master: %s count=%d, want 1", name, n)
		}
	}
	// The three columns, every one NOT NULL, in the design's order.
	rows, err := d.Read.QueryContext(ctx, `SELECT name, "notnull", type FROM pragma_table_info('mcp_sessions')`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	for rows.Next() {
		var name, typ string
		var notNull int
		if err := rows.Scan(&name, &notNull, &typ); err != nil {
			t.Fatal(err)
		}
		if notNull != 1 {
			t.Errorf("column %s is nullable", name)
		}
		cols = append(cols, name+" "+typ)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := []string{"id_hash TEXT", "created_at BIGINT", "last_seen_at BIGINT"}
	if len(cols) != len(want) {
		t.Fatalf("columns = %v, want %v (P7: the row is a digest and two timestamps, nothing else)", cols, want)
	}
	for i := range want {
		if cols[i] != want[i] {
			t.Errorf("column %d = %q, want %q", i, cols[i], want[i])
		}
	}
	// The primary key is the digest alone, NOT NULL written on it; no CHECK
	// constraint (design §3); no tenant column (design §6.4: global by ruling).
	var pkSQL string
	if err := d.Read.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name = 'mcp_sessions'`).Scan(&pkSQL); err != nil {
		t.Fatal(err)
	}
	pk := strings.Join(strings.Fields(pkSQL), " ")
	if !strings.Contains(pk, "id_hash TEXT NOT NULL PRIMARY KEY") || strings.Contains(strings.ToUpper(pk), "CHECK") {
		t.Fatalf("the table's DDL: %q", pkSQL)
	}
	if strings.Contains(pk, "org_id") || strings.Contains(pk, "project_id") {
		t.Fatalf("a tenant column on the global table: %q", pkSQL)
	}
	// The index's column (the sweep's range).
	var idxSQL string
	if err := d.Read.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name = 'ix_mcp_sessions_last_seen'`).Scan(&idxSQL); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(idxSQL, "(last_seen_at)") {
		t.Errorf("ix_mcp_sessions_last_seen = %q, want (last_seen_at)", idxSQL)
	}
	// Down removes the table and its index; Up restores them.
	if _, err := provider.DownTo(ctx, 63); err != nil {
		t.Fatalf("down to 63: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name LIKE 'mcp_sessions%' OR name LIKE 'ix_mcp_sessions%'`); n != 0 {
		t.Fatalf("Down left %d object(s) of 00064 behind", n)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'mcp_sessions'`); n != 1 {
		t.Fatal("re-Up did not restore the table")
	}
}

// TestUpgrade00064Postgres is the Postgres half: the same shape under
// information_schema and pg_indexes, the Down round trip.
func TestUpgrade00064Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00064 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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
	defer func() { _ = d.Close() }() // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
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
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = $1`, "mcp_sessions").Scan(&n); err != nil || n != 1 {
		t.Fatalf("pg table: count=%d err=%v", n, err)
	}
	// Three NOT NULL columns — exactly three (P7).
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = $1 AND is_nullable = 'NO'`, "mcp_sessions").Scan(&n); err != nil || n != 3 {
		t.Fatalf("pg NOT NULL columns: %d err=%v, want 3", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = $1`, "mcp_sessions").Scan(&n); err != nil || n != 3 {
		t.Fatalf("pg columns: %d err=%v, want 3 (no tenant column)", n, err)
	}
	var idxdef string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT indexdef FROM pg_indexes WHERE indexname = $1`, "ix_mcp_sessions_last_seen").Scan(&idxdef); err != nil {
		t.Fatalf("pg index ix_mcp_sessions_last_seen: %v", err)
	}
	if !strings.Contains(idxdef, "last_seen_at") {
		t.Fatalf("pg index columns: %q", idxdef)
	}
	// The primary key is the digest alone.
	var pkCount int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.key_column_usage WHERE table_name = $1 AND constraint_name = 'mcp_sessions_pkey'`, "mcp_sessions").Scan(&pkCount); err != nil || pkCount != 1 {
		t.Fatalf("pg primary key columns: %d err=%v, want 1 (id_hash)", pkCount, err)
	}
	// The Down round trip: the table and its index go whole.
	if _, err := provider.DownTo(ctx, 63); err != nil {
		t.Fatalf("down to 63: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = $1`, "mcp_sessions").Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg table survived Down: count=%d err=%v", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_indexes WHERE indexname LIKE $1`, "ix_mcp_sessions%").Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg indexes survived Down: count=%d err=%v", n, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	// The table answers the store's statement shapes under $n rebinding: the
	// mint's two statements, the read, the touch, the terminate, the batched
	// sweep (the IN-subquery with its LIMIT parameter).
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO mcp_sessions (id_hash, created_at, last_seen_at)
		VALUES ($1, $2, $3)`, "h", int64(1), int64(1)); err != nil {
		t.Fatalf("pg insert: %v", err)
	}
	var got string
	if err := d.Read.QueryRowContext(ctx, `SELECT id_hash FROM mcp_sessions WHERE id_hash = $1`, "h").Scan(&got); err != nil || got != "h" {
		t.Fatalf("pg read back: %q err=%v", got, err)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE mcp_sessions SET last_seen_at = $1 WHERE id_hash = $2`, int64(2), "h"); err != nil {
		t.Fatalf("pg touch: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM mcp_sessions WHERE id_hash IN (SELECT s.id_hash FROM mcp_sessions AS s WHERE s.last_seen_at <= $1 LIMIT $2)`, int64(3), int64(500)); err != nil {
		t.Fatalf("pg sweep: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_sessions WHERE id_hash = $1`, "h").Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg sweep left the expired row: count=%d err=%v", n, err)
	}
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO mcp_sessions (id_hash, created_at, last_seen_at)
		VALUES ($1, $2, $3)`, "h2", int64(9), int64(9)); err != nil {
		t.Fatalf("pg re-insert: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, `DELETE FROM mcp_sessions WHERE id_hash = $1`, "h2"); err != nil {
		t.Fatalf("pg terminate: %v", err)
	}
}
