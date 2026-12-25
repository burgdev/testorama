package db_test

// upgrade_00069_test.go — the access stamps, migration pins (openspec
// add-access-aware-retention, design §5): three last_accessed_at columns
// (testruns, blobs, raw_packs), BIGINT NOT NULL DEFAULT 0, nothing
// rewritten, no index in the letter, Down dropping exactly the three in
// reverse; the house's up/down/up cycle (TestMigrationUpDownUpCycle)
// covers the chain round trip. The Postgres half takes the embedded
// container (skips without docker; the SQLite leg carries the laws).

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

// stampTables00069 is the three tables the migration stamps, in the
// file's Up order (Down drops them in reverse).
var stampTables00069 = []string{"testruns", "blobs", "raw_packs"}

// assertStampColumn00069 pins one stamped table's column on SQLite:
// present, integer, NOT NULL, DEFAULT 0.
func assertStampColumn00069(t *testing.T, d *db.DB, table string) {
	t.Helper()
	var typ, dflt string
	var notNull int
	err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT type, COALESCE(dflt_value, ''), "notnull" FROM pragma_table_info(?) WHERE name = 'last_accessed_at'`),
		table).Scan(&typ, &dflt, &notNull)
	if err != nil {
		t.Fatalf("%s.last_accessed_at: %v", table, err)
	}
	if notNull != 1 {
		t.Errorf("%s.last_accessed_at is nullable", table)
	}
	if !strings.Contains(strings.ToUpper(typ), "INT") {
		t.Errorf("%s.last_accessed_at type = %q, want an integer", table, typ)
	}
	if dflt != "0" {
		t.Errorf("%s.last_accessed_at default = %q, want 0", table, dflt)
	}
}

// TestUpgrade00069Shape pins the three columns, their DEFAULT 0 (every
// pre-existing row reads "never read", its effective access its own
// write — the migration rewrites no data), the 0 read on seeded rows,
// and the Down round trip dropping exactly the three columns.
func TestUpgrade00069Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()

	for _, table := range stampTables00069 {
		assertStampColumn00069(t, d, table)
	}

	// Seeded rows read 0 before any write: the migration rewrites no
	// data, so the ladder's behaviour on existing data is exactly
	// today's until a read lands.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at) VALUES (?, 'h-0069', 10, 4, 1, 1)`),
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	var stamp int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT last_accessed_at FROM blobs WHERE hash = 'h-0069'`).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	if stamp != 0 {
		t.Fatalf("a pre-existing row reads last_accessed_at = %d, want 0 (never read)", stamp)
	}
	// The stamp stores (the recorder's flush target — MAX-merged there,
	// written plainly here, the column's own shape pin).
	if _, err := d.Write.ExecContext(ctx, `UPDATE blobs SET last_accessed_at = 5 WHERE hash = 'h-0069'`); err != nil {
		t.Fatalf("stamping the row refused: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT last_accessed_at FROM blobs WHERE hash = 'h-0069'`).Scan(&stamp); err != nil || stamp != 5 {
		t.Fatalf("stamped row reads %d (err %v), want 5", stamp, err)
	}

	// Down drops exactly the three columns, in reverse; Up restores them.
	if _, err := provider.DownTo(ctx, 68); err != nil {
		t.Fatalf("down to 68: %v", err)
	}
	for _, table := range stampTables00069 {
		var n int
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = 'last_accessed_at'`),
			table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("Down left %s.last_accessed_at behind", table)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	for _, table := range stampTables00069 {
		assertStampColumn00069(t, d, table)
	}
}

// TestUpgrade00069Postgres is the Postgres half: the same three columns
// under information_schema, the 0 read on a seeded row and the Down
// round trip.
func TestUpgrade00069Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00069 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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

	for _, table := range stampTables00069 {
		var typ, dflt, nullable string
		if err := d.Read.QueryRowContext(ctx, `
			SELECT data_type, column_default, is_nullable
			FROM information_schema.columns
			WHERE table_name = $1 AND column_name = 'last_accessed_at'`, table).Scan(&typ, &dflt, &nullable); err != nil {
			t.Fatalf("%s.last_accessed_at on Postgres: %v", table, err)
		}
		if nullable != "NO" {
			t.Errorf("%s.last_accessed_at is nullable", table)
		}
		if !strings.Contains(strings.ToUpper(typ), "INT") {
			t.Errorf("%s.last_accessed_at type = %q, want an integer", table, typ)
		}
		if !strings.Contains(dflt, "0") {
			t.Errorf("%s.last_accessed_at default = %q, want 0", table, dflt)
		}
	}

	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at) VALUES ($1, 'h-0069', 10, 4, 1, 1)`,
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	var stamp int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT last_accessed_at FROM blobs WHERE hash = 'h-0069'`).Scan(&stamp); err != nil {
		t.Fatal(err)
	}
	if stamp != 0 {
		t.Fatalf("a pre-existing row reads last_accessed_at = %d, want 0 (never read)", stamp)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE blobs SET last_accessed_at = 5 WHERE hash = 'h-0069'`); err != nil {
		t.Fatalf("stamping the row refused: %v", err)
	}

	if _, err := provider.DownTo(ctx, 68); err != nil {
		t.Fatalf("down to 68: %v", err)
	}
	for _, table := range stampTables00069 {
		var left int
		if err := d.Read.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM information_schema.columns
			WHERE table_name = $1 AND column_name = 'last_accessed_at'`, table).Scan(&left); err != nil {
			t.Fatal(err)
		}
		if left != 0 {
			t.Fatalf("Postgres Down left %s.last_accessed_at behind", table)
		}
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
}
