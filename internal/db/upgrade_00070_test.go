package db_test

// upgrade_00070_test.go — the cold storage place, migration pins (openspec
// add-cold-storage-tier, K24): place and placed_at on blobs and raw_packs,
// every pre-existing row hot, a value outside the two refused, one partial
// index per table on the cold rows, Down dropping them all. The Postgres
// half takes the embedded container (skips without docker).

import (
	"context"
	"testing"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
)

// pins00070 runs the round trip on a database migrated to the latest.
// columns counts a table's place columns; indexes the cold indexes.
func pins00070(t *testing.T, d *db.DB, provider *goose.Provider, columns, indexes string) {
	t.Helper()
	ctx := context.Background()
	count := func(q string, args ...any) (n int) {
		t.Helper()
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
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
			t.Fatalf("%s: %v", q, err)
		}
	}

	// A row written before the migration reads hot.
	if _, err := provider.DownTo(ctx, 69); err != nil {
		t.Fatalf("down to 69: %v", err)
	}
	for _, table := range []string{"blobs", "raw_packs"} {
		if n := count(columns, table); n != 0 {
			t.Fatalf("Down left %d place columns on %s", n, table)
		}
	}
	if n := count(indexes); n != 0 {
		t.Fatalf("Down left %d cold indexes", n)
	}
	must(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at) VALUES (?, 'h-0070', 10, 4, 1, 1)`, model.DefaultOrgID)
	must(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', 1)`)
	must(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at) VALUES ('r1', 'p1', 'l', 'finished', 'explicit', 1, 1)`)
	must(`INSERT INTO upload_batches (id, project_id, testrun_id, created_at) VALUES ('p-0070', 'p1', 'r1', 1)`)
	must(`INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, created_at)
		VALUES ('p-0070', ?, 'p1', 'r1', 'k', 's', 1, 1, 1)`, model.DefaultOrgID)
	if _, err := provider.Up(ctx); err != nil {
		t.Fatalf("re-up: %v", err)
	}
	for _, table := range []string{"blobs", "raw_packs"} {
		if n := count(columns, table); n != 2 {
			t.Fatalf("%s has %d place columns, want 2", table, n)
		}
		if n := count(`SELECT COUNT(*) FROM ` + table + ` WHERE place = 'hot' AND placed_at = 0`); n != 1 {
			t.Errorf("%s: the pre-existing row is not hot", table)
		}
		must(`UPDATE ` + table + ` SET place = 'cold', placed_at = 5`)
		if err := exec(`UPDATE ` + table + ` SET place = 'warm'`); err == nil {
			t.Errorf("%s accepted place = 'warm'", table)
		}
	}
	if n := count(indexes); n != 2 {
		t.Errorf("%d cold indexes, want 2", n)
	}
}

func TestColdK24Migration(t *testing.T) {
	d, provider := newMigratedDB(t)
	pins00070(t, d, provider,
		`SELECT COUNT(*) FROM pragma_table_info(?) WHERE name IN ('place', 'placed_at')`,
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name IN ('ix_blobs_cold', 'ix_raw_packs_cold')`)
}

func TestColdK24MigrationPostgres(t *testing.T) {
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — 00070 Postgres pins skipped: %v", err)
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
	pins00070(t, d, provider,
		`SELECT COUNT(*) FROM information_schema.columns WHERE table_name = ? AND column_name IN ('place', 'placed_at')`,
		`SELECT COUNT(*) FROM pg_indexes WHERE indexname IN ('ix_blobs_cold', 'ix_raw_packs_cold')`)
}
