package blobledger

// blobledger_postgres_test.go — the Postgres legs of the registry's
// three statements (openspec fix-storage-trust-registered-blobs; the code
// review's D1: a hand-written statement that reaches both engines through
// one path gets a test on each). `Registered` (the bounded IN-list), `Landed`
// and `FlagMissing` run their whole SQLite bodies on a disposable
// postgres:17-alpine (testcontainers — the package family's standing
// pattern; skips loudly when docker is down). The mutants of the SQLite
// pins (M5 trust without refcount, M6 trust without the flag guard) red
// here too: the bodies are the same.

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// openLedgerPG boots one migrated Postgres for the seam's statements.
func openLedgerPG(t *testing.T) *db.DB {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — blobledger PG legs skipped (the SQLite pins cover semantics): %v", err)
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
	return d
}

func TestRegisteredProbePostgres(t *testing.T)                { registeredProbePin(t, openLedgerPG(t)) }
func TestLandedClearsFlagAndRecordsSizePostgres(t *testing.T) { landedPin(t, openLedgerPG(t)) }
func TestFlagMissingWritesOncePostgres(t *testing.T)          { flagMissingPin(t, openLedgerPG(t)) }
func TestAnyColdPostgres(t *testing.T)                        { anyColdPin(t, openLedgerPG(t)) }
func TestAnyColdPlanPostgres(t *testing.T)                    { anyColdPlanPin(t, openLedgerPG(t)) }
