// The Postgres twin of the B3-01 property numeric tests (fable Block 3):
// the same filters, the same seeded values, through the real ingest seam
// against a disposable Postgres — the dialect where the query-time CAST
// raised 22P02 (the opaque 500) and REAL (float4) collided integers
// above 2^24. Skips with a clear note when docker is unavailable
// (internal/server/postgres_test.go pattern).
package query

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/storage"
)

func bootPropStackPG(t *testing.T) (*Service, *ingest.Service) {
	t.Helper()
	ctx := context.Background()
	pgc, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres property parity skipped (SQLite suite covers the compiler): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = pgc.Terminate(sctx)
	})
	dsn, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	st, err := storage.NewFS(t.TempDir())
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	ing := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	return NewService(d, ExportOptions{}), ing
}

// TestPropertyNumericOrderJunkTextPostgres: junk text under an ordering
// operator never surfaces a 22P02 as an opaque 500, and the numeric rows
// are exactly the strict-grammar ones (12abc has no projection).
func TestPropertyNumericOrderJunkTextPostgres(t *testing.T) {
	s, ing := bootPropStackPG(t)
	for i, v := range []string{"10", "abc", "12abc", "1e5", "1234e56", "3"} {
		uploadPropRun(t, ing, "ci#pgjunk"+strconv.Itoa(i), "retries", v)
	}
	got := filterPropValues(t, s, "retries=lt=5", "retries")
	wantValues(t, got, "3")
	got = filterPropValues(t, s, "retries=gt=5", "retries")
	wantValues(t, got, "10", "1e5", "1234e56")
}

// TestPropertyBigIntPrecisionPostgres: REAL (float4) collided
// 1500000001 and 1500000002; the DOUBLE PRECISION projection keeps them
// distinct.
func TestPropertyBigIntPrecisionPostgres(t *testing.T) {
	s, ing := bootPropStackPG(t)
	uploadPropRun(t, ing, "ci#pgbig1", "pipeline", "1500000001")
	uploadPropRun(t, ing, "ci#pgbig2", "pipeline", "1500000002")
	got := filterPropValues(t, s, "pipeline=ge=1500000002", "pipeline")
	wantValues(t, got, "1500000002")
	got = filterPropValues(t, s, "pipeline=lt=1500000002", "pipeline")
	wantValues(t, got, "1500000001")
}

// TestPropertyEqualityStaysStringPostgres: the equality ruling holds on
// the Postgres lane too — build==42 is text comparison, 42.0 excluded.
func TestPropertyEqualityStaysStringPostgres(t *testing.T) {
	s, ing := bootPropStackPG(t)
	uploadPropRun(t, ing, "ci#pgeq1", "build", "42")
	uploadPropRun(t, ing, "ci#pgeq2", "build", "42.0")
	got := filterPropValues(t, s, "build==42", "build")
	wantValues(t, got, "42")
	got = filterPropValues(t, s, "build!=42", "build")
	wantValues(t, got, "42.0")
}
