package db_test

// upgrade_00066_test.go — the blobs ledger's missing flag, migration
// pins (openspec fix-storage-trust-registered-blobs, design §4; the
// house's per-migration shape of 00065): the column on `blobs` with NOT
// NULL DEFAULT 0, the partial index that keeps every reader of the flag
// off the full ledger, every pre-existing row reading 0 (trusted), and
// Down dropping exactly the two; the house's up/down/up cycle
// (TestMigrationUpDownUpCycle) covers the chain. The Postgres half takes
// the embedded container (skips without docker; CI's R10 guard keeps the
// skip honest); the SQLite leg carries the laws.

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

// TestUpgrade00066Shape pins the column, its default and the partial
// index on a fully migrated SQLite database, the 0 read on a seeded row,
// and the Down round trip.
func TestUpgrade00066Shape(t *testing.T) {
	d, provider := newMigratedDB(t)
	ctx := context.Background()

	// The column: NOT NULL, default 0 (zero is trusted).
	rows, err := d.Read.QueryContext(ctx, `SELECT "notnull", type, COALESCE(dflt_value, '') FROM pragma_table_info('blobs') WHERE name = 'missing_at'`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	for rows.Next() {
		var typ, dflt string
		var notNull int
		if err := rows.Scan(&notNull, &typ, &dflt); err != nil {
			t.Fatal(err)
		}
		if notNull != 1 {
			t.Errorf("column missing_at is nullable")
		}
		if dflt != "0" {
			t.Errorf("column missing_at default = %q, want 0", dflt)
		}
		cols = append(cols, typ+" "+dflt)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if len(cols) != 1 {
		t.Fatalf("missing_at columns = %v, want exactly one", cols)
	}

	// The partial index, with its WHERE.
	var sqlText string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT sql FROM sqlite_master WHERE type = 'index' AND name = 'ix_blobs_missing'`).Scan(&sqlText); err != nil {
		t.Fatalf("ix_blobs_missing: %v", err)
	}
	if !strings.Contains(sqlText, "WHERE missing_at > 0") {
		t.Errorf("ix_blobs_missing = %q, want the partial predicate", sqlText)
	}

	// A seeded row reads 0 before any write (nothing rewritten by the
	// migration), and the index carries only flagged rows.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at) VALUES (?, 'h-0066', 10, 4, 1, 1)`),
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	var missing int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT missing_at FROM blobs WHERE hash = 'h-0066'`).Scan(&missing); err != nil {
		t.Fatal(err)
	}
	if missing != 0 {
		t.Fatalf("a pre-existing row reads missing_at = %d, want 0 (trusted)", missing)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM blobs WHERE missing_at > 0`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("flagged rows on a trusted ledger = %d, want 0", n)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE blobs SET missing_at = 5 WHERE hash = 'h-0066'`); err != nil {
		t.Fatalf("flagging the row refused: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx, `SELECT missing_at FROM blobs WHERE hash = 'h-0066'`).Scan(&missing); err != nil || missing != 5 {
		t.Fatalf("flagged row reads %d (err %v), want 5", missing, err)
	}

	// Down drops exactly the column and the index; Up restores them.
	if _, err := provider.DownTo(ctx, 65); err != nil {
		t.Fatalf("down to 65: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('blobs') WHERE name = 'missing_at'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("Down left the missing_at column behind")
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'ix_blobs_missing'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("Down left ix_blobs_missing behind")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pragma_table_info('blobs') WHERE name = 'missing_at'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("re-Up restored %d missing_at columns, want 1", n)
	}
}

// TestUpgrade00066Postgres is the Postgres half: the same shape under
// information_schema, the partial index, the 0 read and the Down round
// trip.
func TestUpgrade00066Postgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00066 Postgres pins skipped (SQLite suite covers the DDL): %v", err)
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
		WHERE table_name = 'blobs' AND column_name = 'missing_at'`).Scan(&typ, &dflt, &nullable); err != nil {
		t.Fatalf("missing_at on Postgres: %v", err)
	}
	if nullable != "NO" {
		t.Errorf("column missing_at is nullable")
	}
	if !strings.Contains(dflt, "0") {
		t.Errorf("column missing_at default = %q, want 0", dflt)
	}

	// The partial index, with its WHERE.
	var indexdef string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT indexdef FROM pg_indexes WHERE indexname = 'ix_blobs_missing'`).Scan(&indexdef); err != nil {
		t.Fatalf("ix_blobs_missing on Postgres: %v", err)
	}
	if !strings.Contains(indexdef, "missing_at") || !strings.Contains(indexdef, "WHERE") {
		t.Errorf("ix_blobs_missing = %q, want a partial index on missing_at", indexdef)
	}

	// A seeded row reads 0 before any write; the flag stores.
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at) VALUES ($1, 'h-0066', 10, 4, 1, 1)`,
		model.DefaultOrgID); err != nil {
		t.Fatal(err)
	}
	var missing int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT missing_at FROM blobs WHERE hash = 'h-0066'`).Scan(&missing); err != nil {
		t.Fatal(err)
	}
	if missing != 0 {
		t.Fatalf("a pre-existing row reads missing_at = %d, want 0 (trusted)", missing)
	}
	if _, err := d.Write.ExecContext(ctx, `UPDATE blobs SET missing_at = 5 WHERE hash = 'h-0066'`); err != nil {
		t.Fatalf("flagging the row refused: %v", err)
	}

	if _, err := provider.DownTo(ctx, 65); err != nil {
		t.Fatalf("down to 65: %v", err)
	}
	var left int
	if err := d.Read.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM information_schema.columns
		WHERE table_name = 'blobs' AND column_name = 'missing_at'`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("Postgres Down left the missing_at column behind")
	}
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM pg_indexes WHERE indexname = 'ix_blobs_missing'`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("Postgres Down left ix_blobs_missing behind")
	}
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
}
