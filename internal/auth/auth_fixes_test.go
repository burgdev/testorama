// FIX-review regression tests (change add-auth-config): SSE testRun-topic
// isolation (cross-project leak), pre-auth per-IP rate cap, unknown-token
// negative cache, and the soft-revocation race. Run with -race (CI does).
package auth

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	dbqueries "github.com/burgdev/testorama/internal/db/queries"
)

// --- 1: SSE topic isolation ---------------------------------------------------------

func TestEventsTestRunTopicDeniedToProjectKeys(t *testing.T) {
	var store *KeyStore
	_, _, c := mwEnv(t, ModeKeys, func(mc *MiddlewareConfig) { store = mc.Store })
	ctx := context.Background()
	tok, _, err := store.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "scoped", Projects: []string{"own"}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	get := func(path, token string) (int, string) {
		t.Helper()
		resp := c.do("GET", path, token)
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(raw)
	}

	// testRun topics are denied to project-scoped keys ENTIRELY — testRun ids
	// are caller-chosen and carry no project mapping on the stream.
	status, body := get("/api/v1/events?topics=testrun.attacker-chosen-id", tok)
	if status != http.StatusForbidden {
		t.Fatalf("testRun topic for scoped key = %d %s", status, body)
	}
	if strings.Contains(body, "attacker-chosen-id") {
		t.Fatalf("404/403 body echoes the testRun id (existence oracle): %s", body)
	}
	// comma-joined topics are checked per part (mirrors the SSE handler's
	// parse) — the foreign project in the list must 404-no-leak.
	if status, _ := get("/api/v1/events?topics=project.own,project.foreign", tok); status != http.StatusNotFound {
		t.Fatalf("comma-joined foreign project topic = %d, want 404", status)
	}
	if status, _ := get("/api/v1/events?topics=project.foreign", tok); status != http.StatusNotFound {
		t.Fatal("foreign project topic must 404")
	}
	// own project passes the middleware (the SSE handler itself streams)
	if status, _ := get("/api/v1/events?topics=project.own", tok); status != http.StatusOK {
		t.Fatal("own project topic rejected")
	}
	// unrestricted principals keep testRun topics (admin token)
	if status, body := get("/api/v1/events?topics=testrun.anything", "tor_adminsecret"); status != http.StatusOK || !strings.Contains(body, "admin/admin") {
		t.Fatalf("admin testRun topic = %d %s", status, body)
	}
}

// --- 6: pre-auth per-IP cap --------------------------------------------------------

func TestIPRateLimitPreAuth429(t *testing.T) {
	_, _, c := mwEnv(t, ModeKeys, func(mc *MiddlewareConfig) { mc.IPRatePerMin = 3 })
	// unknown-but-valid-shaped token: first 3 requests burn authn (401),
	// then the per-IP bucket 429s BEFORE any token work.
	seen := map[int]int{}
	for i := 0; i < 5; i++ {
		resp := c.do("GET", "/api/v1/projects/own/testruns", "tor_unknownbutwellformed1234567890")
		seen[resp.StatusCode]++
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	}
	if seen[http.StatusUnauthorized] != 3 || seen[http.StatusTooManyRequests] != 2 {
		t.Fatalf("per-IP cap did not fire pre-auth: %v", seen)
	}

	// valid traffic under the cap is unaffected (fresh middleware).
	var store *KeyStore
	_, _, c2 := mwEnv(t, ModeKeys, func(mc *MiddlewareConfig) { mc.IPRatePerMin = 3; store = mc.Store })
	tok, _, err := store.Create(context.Background(), NewKey{Org: model.DefaultOrgID, Name: "ok", Projects: []string{"own"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		resp := c2.do("GET", "/api/v1/projects/own/testruns", tok)
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("valid key throttled under the cap: %d", resp.StatusCode)
		}
	}
}

// readCountingDBTX counts QueryRow calls so tests can assert the negative
// cache really keeps unknown tokens off the DB.
type readCountingDBTX struct {
	*sql.DB
	reads atomic.Int64
}

func (d *readCountingDBTX) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	d.reads.Add(1)
	return d.DB.QueryRowContext(ctx, query, args...)
}

func TestNegativeCacheStopsUnknownTokenDBReads(t *testing.T) {
	d := testDB(t)
	rc := &readCountingDBTX{DB: d.Read}
	s := &KeyStore{
		w: dbqueries.NewRebind(d.Write, d.Rebind),
		r: dbqueries.New(rc),
		d: d, pepper: []byte("pepper"), log: slog.Default(),
		cacheTTL: defaultCacheTTL, negTTL: negativeCacheTTL,
	}
	unknown := "tor_definitelynotarealkey0123456789"
	if s.Authenticate(unknown) != nil {
		t.Fatal("unknown token authenticated")
	}
	if n := rc.reads.Load(); n != 1 {
		t.Fatalf("first probe = %d reads, want 1", n)
	}
	// a burst of the same junk token: ZERO further DB reads
	for i := 0; i < 50; i++ {
		if s.Authenticate(unknown) != nil {
			t.Fatal("unknown token authenticated on repeat")
		}
	}
	if n := rc.reads.Load(); n != 1 {
		t.Fatalf("negative cache did not stop DB reads: %d", n)
	}
	// malformed tokens never reach the DB at all
	if s.Authenticate("notor") != nil || s.Authenticate("") != nil {
		t.Fatal("malformed token authenticated")
	}
	if n := rc.reads.Load(); n != 1 {
		t.Fatalf("malformed token hit the DB: %d", n)
	}
	// known keys still resolve through the same store
	tok, _, err := s.Create(context.Background(), NewKey{Org: model.DefaultOrgID, Name: "real"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.Authenticate(tok) == nil {
		t.Fatal("real key rejected")
	}
	if n := rc.reads.Load(); n != 2 {
		t.Fatalf("real key lookup = %d reads, want 2", n)
	}
}

// --- 4: soft revocation race -------------------------------------------------------

func TestRevokeImmediateUnderConcurrentAuthn(t *testing.T) {
	d := testDB(t)
	s := NewKeyStore(d, []byte("pepper"))
	ctx := context.Background()
	tok, rec, err := s.Create(ctx, NewKey{Org: model.DefaultOrgID, Name: "hammered", Projects: []string{"ci"}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	stop := make(chan struct{})
	var wg sync.WaitGroup
	for w := 0; w < 4; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					s.Authenticate(tok)
				}
			}
		}()
	}
	time.Sleep(20 * time.Millisecond) // let the hammering warm the cache
	if _, err := s.Revoke(ctx, "", rec.ID); err != nil {
		t.Fatal(err)
	}
	// The instant Revoke returns, NO authentication may observe the key:
	// the revMu barrier makes (row flip + dropCache) atomic against
	// miss-path (lookup + store), so no stale entry can outlive the drop.
	for i := 0; i < 200; i++ {
		if rec := s.Authenticate(tok); rec != nil {
			body, _ := json.Marshal(rec)
			t.Fatalf("revoked key authenticated %d ms after revoke: %s", i, body)
		}
	}
	close(stop)
	wg.Wait()
}

// --- audit retention ---------------------------------------------------------------

func TestAuditPruneDropsRowsPastRetention(t *testing.T) {
	d := testDB(t)
	w := NewAuditWriter(dbqueries.NewRebind(d.Write, d.Rebind))
	ctx := context.Background()
	cutoff := Now().AddDate(0, 0, -180).UnixMilli()
	old := Now().AddDate(0, 0, -400).UnixMilli()
	fresh := Now().UnixMilli()
	for i, at := range []int64{old, fresh, old} {
		if err := w.w.InsertAudit(ctx, dbqueries.InsertAuditParams{
			ID: fmt.Sprintf("audit-prune-%d", i), OrgID: model.DefaultOrgID, Actor: "system", Action: "test.prune",
			Target: fmt.Sprint(i), CreatedAt: at,
		}); err != nil {
			t.Fatal(err)
		}
	}
	if n := w.Prune(ctx, 180); n != 2 {
		t.Fatalf("pruned %d rows, want 2 (the backdated ones)", n)
	}
	rows, err := w.List(ctx, "", 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].CreatedAt < cutoff {
		t.Fatalf("fresh row pruned or missing: %+v", rows)
	}
	// days <= 0 falls back to the default window (180)
	if err := w.w.InsertAudit(ctx, dbqueries.InsertAuditParams{
		ID: "audit-prune-old2", OrgID: model.DefaultOrgID, Actor: "system", Action: "test.prune", CreatedAt: old,
	}); err != nil {
		t.Fatal(err)
	}
	if n := w.Prune(ctx, 0); n != 1 {
		t.Fatalf("default-window prune = %d, want 1", n)
	}
}

// TestIPRateLimitDefaultZeroUsesDefaultIPPerMin pins fix-test-mechanics-batch-4
// Item 3 at a frozen clock: MiddlewareConfig{IPRatePerMin: 0} installs an
// active pre-auth per-IP limiter at DefaultIPPerMin (600/min), exhausting one
// client IP after exactly 600 calls while leaving a second client IP untouched.
func TestIPRateLimitDefaultZeroUsesDefaultIPPerMin(t *testing.T) {
	if DefaultIPPerMin != 600 {
		t.Fatalf("DefaultIPPerMin = %d, want 600", DefaultIPPerMin)
	}
	m := NewMiddleware(MiddlewareConfig{Mode: ModeKeys, IPRatePerMin: 0})
	if m.ipLimiter == nil {
		t.Fatal("IPRatePerMin == 0 left ipLimiter nil, want active DefaultIPPerMin limiter")
	}
	if m.ipLimiter.perMin != DefaultIPPerMin {
		t.Fatalf("ipLimiter.perMin = %d, want %d", m.ipLimiter.perMin, DefaultIPPerMin)
	}
	now := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	for i := range DefaultIPPerMin {
		if ok, _ := m.ipLimiter.Allow("198.51.100.10", now); !ok {
			t.Fatalf("call %d of %d unexpectedly denied at frozen clock", i+1, DefaultIPPerMin)
		}
	}
	if ok, retryAfter := m.ipLimiter.Allow("198.51.100.10", now); ok || retryAfter <= 0 {
		t.Fatalf("call %d: got ok=%v retryAfter=%v, want denied with retryAfter > 0", DefaultIPPerMin+1, ok, retryAfter)
	}
	if ok, _ := m.ipLimiter.Allow("198.51.100.20", now); !ok {
		t.Fatal("second IP unexpectedly denied when first IP exhausted default bucket")
	}
}
