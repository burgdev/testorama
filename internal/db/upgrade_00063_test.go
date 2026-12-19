package db_test

// upgrade_00063_test.go — the OIDC flow state table's migration pins
// (openspec add-oidc-state-store, P18): the applied shape is design §2's
// DDL on BOTH engines — the table with its eight NOT NULL columns and
// its two indexes by name — and nothing of it survives Down; the house's
// up/down/up cycle (TestMigrationUpDownUpCycle) covers the chain. The
// Postgres half takes the embedded container (skips without docker; CI's
// R10 guard keeps the skip honest); the SQLite leg carries the laws.

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// TestUpgrade00063Shape pins the table, its columns and its indexes on a
// fully migrated SQLite database, and that Down removes exactly them.
func TestUpgrade00063Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()
	// The table and its two indexes, by name.
	for _, name := range []string{"oidc_flow_states", "ix_oidc_flow_states_expires", "ix_oidc_flow_states_ip_expires"} {
		if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = ?`, name); n != 1 {
			t.Errorf("sqlite_master: %s count=%d, want 1", name, n)
		}
	}
	// The eight columns, every one NOT NULL, in the design's order.
	rows, err := d.Read.QueryContext(ctx, `SELECT name, "notnull", type FROM pragma_table_info('oidc_flow_states')`)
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
	want := []string{"state_hash TEXT", "issuer TEXT", "redirect_uri TEXT", "verifier TEXT",
		"next_path TEXT", "client_ip TEXT", "created_at BIGINT", "expires_at BIGINT"}
	if len(cols) != len(want) {
		t.Fatalf("columns = %v, want %v", cols, want)
	}
	for i := range want {
		if cols[i] != want[i] {
			t.Errorf("column %d = %q, want %q", i, cols[i], want[i])
		}
	}
	// The primary key is the digest alone; no CHECK constraint (design §2).
	var pkSQL string
	if err := d.Read.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name = 'oidc_flow_states'`).Scan(&pkSQL); err != nil {
		t.Fatal(err)
	}
	// (The DDL's aligned columns are compared with the blank runs folded.)
	if pk := strings.Join(strings.Fields(pkSQL), " "); !strings.Contains(pk, "state_hash TEXT NOT NULL PRIMARY KEY") || strings.Contains(strings.ToUpper(pk), "CHECK") {
		t.Fatalf("the table's DDL: %q", pkSQL)
	}
	// The indexes' columns.
	for name, want := range map[string]string{
		"ix_oidc_flow_states_expires":    "(expires_at)",
		"ix_oidc_flow_states_ip_expires": "(client_ip, expires_at)",
	} {
		var idxSQL string
		if err := d.Read.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE name = ?`, name).Scan(&idxSQL); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(idxSQL, want) {
			t.Errorf("%s = %q, want columns %s", name, idxSQL, want)
		}
	}
	// Down removes the table and both indexes; Up restores them.
	if _, err := provider.DownTo(ctx, 62); err != nil {
		t.Fatalf("down to 62: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name LIKE 'oidc_flow_states%' OR name LIKE 'ix_oidc_flow_states%'`); n != 0 {
		t.Fatalf("Down left %d object(s) of 00063 behind", n)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if n := count(t, d, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'oidc_flow_states'`); n != 1 {
		t.Fatal("re-Up did not restore the table")
	}
}

// TestUpgrade00063Postgres is the Postgres half: the same shape under
// information_schema and pg_indexes, the Down round trip.
func TestUpgrade00063Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00063 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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
	defer d.Close() // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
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
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = $1`, "oidc_flow_states").Scan(&n); err != nil || n != 1 {
		t.Fatalf("pg table: count=%d err=%v", n, err)
	}
	// Eight NOT NULL columns.
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = $1 AND is_nullable = 'NO'`, "oidc_flow_states").Scan(&n); err != nil || n != 8 {
		t.Fatalf("pg NOT NULL columns: %d err=%v, want 8", n, err)
	}
	for _, name := range []string{"ix_oidc_flow_states_expires", "ix_oidc_flow_states_ip_expires"} {
		var idxdef string
		if err := d.Read.QueryRowContext(ctx,
			`SELECT indexdef FROM pg_indexes WHERE indexname = $1`, name).Scan(&idxdef); err != nil {
			t.Fatalf("pg index %s: %v", name, err)
		}
	}
	// The primary key is the digest alone.
	var pkCount int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.key_column_usage WHERE table_name = $1 AND constraint_name = 'oidc_flow_states_pkey'`, "oidc_flow_states").Scan(&pkCount); err != nil || pkCount != 1 {
		t.Fatalf("pg primary key columns: %d err=%v, want 1 (state_hash)", pkCount, err)
	}
	// The Down round trip: the table and its indexes go whole.
	if _, err := provider.DownTo(ctx, 62); err != nil {
		t.Fatalf("down to 62: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM information_schema.tables WHERE table_name = $1`, "oidc_flow_states").Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg table survived Down: count=%d err=%v", n, err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_indexes WHERE indexname LIKE $1`, "ix_oidc_flow_states%").Scan(&n); err != nil || n != 0 {
		t.Fatalf("pg indexes survived Down: count=%d err=%v", n, err)
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	// The table answers the store's statement shapes under $n rebinding.
	if _, err := d.Write.ExecContext(ctx, `INSERT INTO oidc_flow_states (state_hash, issuer, redirect_uri, verifier, next_path, client_ip, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, "h", "i", "r", "v", "", "10.0.0.1", int64(1), int64(2)); err != nil {
		t.Fatalf("pg insert: %v", err)
	}
	var got string
	if err := d.Read.QueryRowContext(ctx, `SELECT verifier FROM oidc_flow_states WHERE state_hash = $1`, "h").Scan(&got); err != nil || got != "v" {
		t.Fatalf("pg read back: %q err=%v", got, err)
	}
}
