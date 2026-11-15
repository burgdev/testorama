// The Postgres lane of the B3-02 compile conformance matrix: the same
// every-field × every-operator execution over a POPULATED dataset
// against a disposable Postgres — the dialect whose executor turns
// placeholder/arg mismatches and junk casts into opaque 500s, and the
// only one where row-level cast/overflow errors (B3R2-07(1)) can
// surface: plan-time type checks pass while the rows raise them.
//
// When docker is unavailable the lane SKIPS — never hard-fails (docker
// absent is a legal environment) — but the skip is LOUD (fable
// B3R2-07(8)): skipPostgresLane emits the CI-greppable pgSkipMarker
// line with the running skip counter, so a committed battery that ran
// without docker shows the gap instead of silently not gating.
package query

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// pgSkipMarker is the stable marker line CI greps for over -v/-json
// test output (fable B3R2-07(8)); pgLaneSkips counts every Postgres
// lane skipped this run, so `grep -c pgSkipMarker` answers "how many
// Postgres gates did NOT run".
const pgSkipMarker = "testorama-pg-lane-skipped"

var pgLaneSkips atomic.Int64

// skipPostgresLane makes a docker-absent skip loud: a distinctive
// t.Logf line carrying the running counter, then the skip itself (the
// marker rides both). Shared by this package's Postgres lanes.
func skipPostgresLane(t *testing.T, lane string, err error) {
	t.Helper()
	n := pgLaneSkips.Add(1)
	t.Logf("%s [%d]: %s skipped — docker/Postgres unavailable: %v", pgSkipMarker, n, lane, err)
	t.Skipf("%s [%d]: %s skipped (docker/Postgres unavailable; the SQLite lane covers the compiler, not the dialect): %v",
		pgSkipMarker, n, lane, err)
}

func TestCompileConformanceMatrixPostgres(t *testing.T) {
	ctx := context.Background()
	pgc, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		skipPostgresLane(t, "conformance matrix", err)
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
	seedMatrixTypes(t, s)
	seedMatrixRows(t, s)
	runConformanceMatrix(t, s)
}
