package reports_test

// registry_pg_test.go — the Postgres legs of the report's registry pins
// (openspec fix-storage-trust-registered-blobs; the code review's D1: a
// hand-written statement that reaches both engines through one path gets a
// test on each): the attachments query's LEFT JOIN on the ledger (P8's
// truth table) and attStamp's two statements (P9's memo). The bodies are
// the SQLite pins', booted over a disposable postgres:17-alpine
// (testcontainers — the package family's standing pattern; skips loudly
// when docker is down). The mutants (M11, M12, M13) red here too.

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// newPGReportEnv is newReportEnv over a migrated Postgres.
func newPGReportEnv(t *testing.T) *rEnv {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — the report registry's PG legs skipped (the SQLite pins cover semantics): %v", err)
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
	t.Cleanup(func() { _ = d.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	svc.AttachMetrics(obs.NewMetrics(d, 0), "fs")
	return &rEnv{t: t, db: d, st: st, ctx: ctx, svc: svc}
}
