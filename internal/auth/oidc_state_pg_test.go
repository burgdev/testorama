// oidc_state_pg_test.go — the sign-in state store's Postgres leg (openspec
// add-oidc-state-store, P17): the replica pin (P1), the delete-claim race
// (P2), the row's shape and the seal at rest (P9, P19) and the pepper
// (P20) on Postgres, through the house's embedded container (the ops
// package's startPG shape: testcontainers, db.Open, Migrate; skipped
// without the docker socket — CI's R10 guard keeps that skip from being
// silent). P1's run is Put's TRANSACTION through the private rebinding
// adapter (design 3, D2): with WithTx bare the `?` reaches pgx un-rebound
// and this leg is the first to see the syntax error.
package auth

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// startPG is internal/ops/gc_postgres_test.go's helper, copied: a
// Postgres 17 container, the whole chain migrated, skipped without docker.
func startPG(t *testing.T) *db.DB {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — auth PG parity skipped (SQLite suite covers semantics): %v", err)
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
		t.Fatalf("migrate: %v", err)
	}
	return d
}

// TestOIDCStateStorePostgres runs the store pins on Postgres.
func TestOIDCStateStorePostgres(t *testing.T) {
	ctx := context.Background()
	d := startPG(t)
	if d.Dialect != db.DialectPostgres {
		t.Fatalf("dialect = %q, want postgres", d.Dialect)
	}
	a := NewOIDCStateStore(d, testPepper)
	b := NewOIDCStateStore(d, testPepper)

	// P1: put on A, take on B — Put's transaction through the rebind
	// adapter (D2): a `?` un-rebound is a syntax error here.
	r := rec("pg-state-replica", "10.0.0.1", time.Minute)
	if v, _, err := a.Put(ctx, r, oidcPerIPFlows, maxPendingFlows); err != nil || v != OIDCPutOK {
		t.Fatalf("put on A (Postgres): verdict %v err %v", v, err)
	}
	got, claimed, err := b.Take(ctx, r.StateHash)
	if err != nil || !claimed || got.Verifier != r.Verifier || got.NextPath != r.NextPath {
		t.Fatalf("take on B (Postgres): claimed %v err %v record %+v", claimed, err, got)
	}
	if _, claimed, err := a.Take(ctx, r.StateHash); err != nil || claimed {
		t.Fatalf("a second take claimed %v (err %v)", claimed, err)
	}

	// P2: the race is real on Postgres (READ COMMITTED): exactly one
	// winner among concurrent takes.
	r2 := rec("pg-state-race", "10.0.0.2", time.Minute)
	if _, _, err := a.Put(ctx, r2, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var wins atomic.Int32
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, claimed, err := b.Take(ctx, r2.StateHash); err == nil && claimed {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 {
		t.Fatalf("Postgres race: %d winners, want exactly 1", wins.Load())
	}

	// P9/P19: the row's shape and the seal at rest.
	r3 := rec("pg-state-seal", "10.0.0.3", time.Minute)
	if _, _, err := a.Put(ctx, r3, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	raw := rawColumn(t, d, "verifier", r3.StateHash)
	if raw == "" || raw == r3.Verifier || strings.Contains(raw, r3.Verifier) {
		t.Fatalf("the raw verifier column on Postgres holds the verifier: %q", raw)
	}
	if v, err := b.open(r3.StateHash, raw); err != nil || v != r3.Verifier {
		t.Fatalf("open(seal(v)) on Postgres = %q, %v", v, err)
	}

	// P20: another pepper refuses, removes the row, leaks no plaintext.
	other := NewOIDCStateStore(d, []byte("pg-other-pepper"))
	if rec3, claimed, err := other.Take(ctx, r3.StateHash); !errors.Is(err, ErrOIDCSeal) || claimed || rec3.Verifier != "" {
		t.Fatalf("Postgres: pepper B took pepper A's row: claimed %v err %v", claimed, err)
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states WHERE state_hash = ?`, r3.StateHash); c != 0 {
		t.Fatal("Postgres: the unopenable row survived")
	}

	// The sweep and the verdicts through the same transaction.
	r4 := rec("pg-expired", "10.0.0.4", time.Minute)
	r4.CreatedAt, r4.ExpiresAt = Now().Add(-2*time.Minute).UnixMilli(), Now().Add(-time.Minute).UnixMilli()
	insertRaw(t, d, r4)
	if _, _, err := b.Put(ctx, rec("pg-new", "10.0.0.5", time.Minute), oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states WHERE state_hash = ?`, r4.StateHash); c != 0 {
		t.Fatal("Postgres: the sweep inside Put did not remove the expired row")
	}
	if v, _, err := b.Put(ctx, rec("pg-cap", "10.0.0.5", time.Minute), 1, maxPendingFlows); err != nil || v != OIDCPutPerIPCap {
		t.Fatalf("Postgres per-IP cap: verdict %v err %v", v, err)
	}
}
