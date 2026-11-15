// The Postgres lane of the B3-02 compile conformance matrix: the same
// every-field × every-operator execution against a disposable Postgres
// (the dialect whose executor turns placeholder/arg mismatches and junk
// casts into opaque 500s). Skips with a clear note when docker is
// unavailable (internal/server/postgres_test.go pattern).
package query

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

func TestCompileConformanceMatrixPostgres(t *testing.T) {
	ctx := context.Background()
	pgc, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — Postgres conformance matrix skipped (SQLite matrix covers the compiler): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = pgc.Terminate(sctx)
	})
	dsn, cerr := pgc.ConnectionString(ctx, "sslmode=disable")
	if cerr != nil {
		t.Fatalf("connection string: %v", cerr)
	}
	d, derr := db.Open(ctx, dsn)
	if derr != nil {
		t.Fatalf("open postgres: %v", derr)
	}
	t.Cleanup(func() { _ = d.Close() })
	if derr := d.Migrate(ctx); derr != nil {
		t.Fatalf("migrate postgres: %v", derr)
	}
	s := NewService(d, ExportOptions{})
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('matrix', 'matrix', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES ('run-matrix', 'matrix', 'matrix#1', 1)`)); err != nil {
		t.Fatal(err)
	}
	seedMatrixTypes(t, s)
	runConformanceMatrix(t, s)
}
