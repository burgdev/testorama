// session_store_pg_test.go — the MCP session store's Postgres leg (openspec
// add-mcp-session-store, P17): the replica pin (P1), terminated everywhere
// (P3), the row and the digest (P5) and the sweep riding the mint (P10) on
// Postgres, through the house's embedded container (the auth package's
// startPG shape: testcontainers, db.Open, Migrate; skipped without the
// docker socket — CI's R10 guard keeps that skip from being silent). P1's
// mint is the TRANSACTION through the private rebinding adapter (design §3):
// with WithTx bare the `?` reaches pgx un-rebound and this leg is the first
// to see the syntax error.
package mcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// startPG is internal/auth/oidc_state_pg_test.go's helper, copied: a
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
		t.Skipf("docker/Postgres unavailable — mcp session store PG parity skipped (SQLite suite covers semantics): %v", err)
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

// TestMCPSessionStorePostgres runs P1, P3, P5 and P10 on Postgres: two
// stores over one database, the digest row, the mint's transaction through
// the rebinding adapter and its batched sweep.
func TestMCPSessionStorePostgres(t *testing.T) {
	d := startPG(t)
	ctx := context.Background()
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	fixedNow(t, t0)
	a := NewMCPSessionStore(d, time.Hour)
	b := NewMCPSessionStore(d, time.Hour)

	// P5: the row is the digest of the id, never the id; the shape holds.
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatalf("mint on Postgres (the transaction through the rebind adapter): %v", err)
	}
	if !ValidSessionID(id) {
		t.Fatalf("minted id is not of the shape: %q", id)
	}
	sum := sha256.Sum256([]byte(id))
	wantHash := hex.EncodeToString(sum[:])
	var gotHash string
	var created, seen int64
	if err := d.Read.QueryRowContext(ctx, `SELECT id_hash, created_at, last_seen_at FROM mcp_sessions`).Scan(&gotHash, &created, &seen); err != nil {
		t.Fatal(err)
	}
	if gotHash != wantHash || strings.Contains(gotHash, id) {
		t.Fatalf("id_hash = %q, want the digest %q and never the id", gotHash, wantHash)
	}
	if created != t0.UnixMilli() || seen != t0.UnixMilli() {
		t.Fatalf("created/last_seen = %d/%d, want the mint's now %d", created, seen, t0.UnixMilli())
	}
	distinct := map[string]bool{id: true}
	for i := 0; i < 99; i++ {
		m, err := a.Generate(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if distinct[m] || !ValidSessionID(m) {
			t.Fatalf("mint %d repeated or malformed: %q", i, m)
		}
		distinct[m] = true
	}

	// P1: validate on B, terminate on B, refused on A.
	fresh, err := a.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Validate(ctx, fresh); err != nil {
		t.Fatalf("validate on B = %v, want the row A wrote", err)
	}
	if err := b.Terminate(ctx, fresh); err != nil {
		t.Fatalf("terminate on B: %v", err)
	}
	// P3: refused everywhere afterwards; idempotent.
	for name, s := range map[string]*MCPSessionStore{"A": a, "B": b} {
		if err := s.Validate(ctx, fresh); !errors.Is(err, errUnknownSessionID) {
			t.Fatalf("validate on %s after B's termination = %v, want the unknown refusal", name, err)
		}
	}
	if err := a.Terminate(ctx, fresh); err != nil {
		t.Fatalf("second terminate = %v, want nil (idempotent)", err)
	}

	// P10: the mint's transaction sweeps a bounded batch and keeps the live.
	ttlMs := a.ttl.Milliseconds()
	for i := 0; i < 3; i++ {
		insertSession(t, d, fmt.Sprintf("pg-expired-%d", i), t0.UnixMilli()-2*ttlMs, t0.UnixMilli()-ttlMs-1)
	}
	for i := 0; i < 2; i++ {
		insertSession(t, d, fmt.Sprintf("pg-live-%d", i), t0.UnixMilli(), t0.UnixMilli())
	}
	for i := 0; i < 1100; i++ {
		insertSession(t, d, fmt.Sprintf("pg-batch-%04d", i), t0.UnixMilli()-2*ttlMs, t0.UnixMilli()-ttlMs-1)
	}
	count := func(like string) int {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_sessions WHERE id_hash LIKE $1`, like).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	expired := func() int { return count("pg-expired-%") + count("pg-batch-%") }
	if _, err := b.Generate(ctx); err != nil {
		t.Fatal(err)
	}
	// One batch of 500 of the 1,103 expired rows goes — which 500 the LIMIT
	// picks is the engine's, so the total is the pin — and no live row does.
	if n := expired(); n != 1103-sweepBatch {
		t.Fatalf("expired rows after one mint = %d, want %d (one batch of %d; M10b drops the bound and removes them all)", n, 1103-sweepBatch, sweepBatch)
	}
	if n := count("pg-live-%"); n != 2 {
		t.Fatalf("live rows left = %d, want 2", n)
	}
	if _, err := a.Generate(ctx); err != nil {
		t.Fatal(err)
	}
	if n := expired(); n != 1103-2*sweepBatch {
		t.Fatalf("expired rows after two mints = %d, want %d (at least one hundred behind: the batch bound)", n, 1103-2*sweepBatch)
	}
	if _, err := a.Generate(ctx); err != nil {
		t.Fatal(err)
	}
	if n := expired(); n != 0 {
		t.Fatalf("expired rows after three mints = %d, want 0 (the sweep rides the mint on Postgres; M10 drops it)", n)
	}
	awaitDetached(a, b)
}
