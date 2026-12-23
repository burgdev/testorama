package ingest

// The badge batch's POSTGRES leg (improve-dashboards, the code review's
// F1): the probe (`SELECT EXISTS (...)`) and the driven read must run
// GREEN on Postgres and answer exactly what they answer on SQLite. The
// review proved the opposite at a9a0a85b: pgx hands database/sql a Go
// bool for a boolean column, and the probe's `var some int` scan refused
// it — so on every Postgres deployment the batch errored on any page
// with a finished run, the list fell back to the per-row N+1, and the run
// detail silently lost its badge. No SQLite test could see it (EXISTS is
// an integer there); this leg runs the SAME parity, boundary and probe
// matrices on a disposable postgres:17-alpine (testcontainers — the
// finisher_postgres_test.go pattern; skips loudly when docker is down).
// The mutants of the SQLite pins (the batch's > as >=, the short-circuit
// removed, the probe's > as >=) red here too: they run through the same
// helpers.

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// bootBadgePG boots one migrated Postgres and the ingest service over it.
func bootBadgePG(t *testing.T) *Service {
	t.Helper()
	return bootBadgePGOver(t, nil)
}

// bootBadgePGOver is bootBadgePG with the storage wrapped by wrap BEFORE
// the service is built (the ledger-aware door is built over the store the
// service is given — fix-storage-trust-registered-blobs' Postgres legs
// count the door's writes through it).
func bootBadgePGOver(t *testing.T, wrap func(storage.Storage) storage.Storage) *Service {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — the badge batch's PG leg skipped (the SQLite pins cover the semantics): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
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
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	fs, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	var st storage.Storage = fs
	if wrap != nil {
		st = wrap(st)
	}
	return NewService(d, st, Options{AutoCreateProjects: true})
}

// TestResolvedSinceFailsBatchPostgres: the probe answers (no scan error),
// the batch runs, and both equal the per-row badge across the full
// matrices — on Postgres.
func TestResolvedSinceFailsBatchPostgres(t *testing.T) {
	s := bootBadgePG(t)
	badgeParity(t, s)
	badgeBoundaries(t, s)
	badgeProbeSkips(t, s)
}
