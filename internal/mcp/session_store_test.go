// session_store_test.go — the MCP session store's pins (openspec
// add-mcp-session-store, design §4): the replica pin (P1), terminated
// everywhere (P3), expiry (P4), the row and the digest (P5), the sweep
// riding the mint (P10), the touch throttle (P11), the nil answer (P12),
// fail closed (P14) and the store's half of the log law (P15), on SQLite
// through a copy of the per-binary migrated template (the auth tests'
// shape; the package imports no auth package). The replica simulation is
// two stores over one *db.DB. Each pin names the mutant that reds (design
// §4's table); the detached writes are awaited through the store's flush
// seam.
package mcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// TestMain removes the template's root on the binary's own exit (openspec
// add-db-template-fixture, design 7: a fixture removes its resources on
// every exit path of the package) — the auth package's TestMain, copied.
func TestMain(m *testing.M) {
	code := m.Run()
	if err := dbtemplate.Remove(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if code == 0 {
			code = 1 // a leak of this binary's own root is its failure, not a warning
		}
	}
	os.Exit(code)
}

// testDB answers a copy of the per-binary migrated template (the auth
// tests' shape: built once, copied per test, opened with no Migrate).
func testDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "mcp-sessions.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

// twoStores is the replica simulation: two stores over one database.
func twoStores(t *testing.T) (*MCPSessionStore, *MCPSessionStore, *db.DB) {
	t.Helper()
	d := testDB(t)
	return NewMCPSessionStore(d, time.Hour), NewMCPSessionStore(d, time.Hour), d
}

// fixedNow pins the store's clock at start and restores it at the end.
func fixedNow(t *testing.T, start time.Time) *time.Time {
	t.Helper()
	prev := Now
	now := start
	Now = func() time.Time { return now }
	t.Cleanup(func() { Now = prev })
	return &now
}

func sessionRows(t *testing.T, d *db.DB) int64 {
	t.Helper()
	var n int64
	if err := d.Read.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM mcp_sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// sessionRow reads one row by digest: created, last-seen, found.
func sessionRow(t *testing.T, d *db.DB, hash string) (int64, int64, bool) {
	t.Helper()
	var created, seen int64
	err := d.Read.QueryRowContext(context.Background(), d.Rebind(`SELECT created_at, last_seen_at FROM mcp_sessions WHERE id_hash = ?`), hash).Scan(&created, &seen)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return created, seen, true
}

// insertSession writes a row by hand (the sweep's and the expiry's setups),
// rebinding like every hand-written query in the house (Postgres reads $n).
func insertSession(t *testing.T, d *db.DB, hash string, created, seen int64) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`INSERT INTO mcp_sessions (id_hash, created_at, last_seen_at) VALUES (?, ?, ?)`), hash, created, seen); err != nil {
		t.Fatal(err)
	}
}

// awaitDetached waits for the detached writes in flight on both stores.
func awaitDetached(stores ...*MCPSessionStore) {
	for _, s := range stores {
		s.flush()
	}
}

// TestMCPSessionStoreReplicaPin (P1): a session minted on store A validates
// on store B over the same database; B's termination is refused by A. M1: a
// process-local map (or a write on first read) reds here.
func TestMCPSessionStoreReplicaPin(t *testing.T) {
	a, b, d := twoStores(t)
	ctx := context.Background()
	readsBefore := SessionReads()
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatalf("mint on A: %v", err)
	}
	if !ValidSessionID(id) {
		t.Fatalf("minted id is not of the shape: %q", id)
	}
	if err := b.Validate(ctx, id); err != nil {
		t.Fatalf("validate on B = %v, want the row A wrote", err)
	}
	if n := sessionRows(t, d); n != 1 {
		t.Fatalf("rows = %d, want 1 (the id minted once, stored once)", n)
	}
	if err := b.Terminate(ctx, id); err != nil {
		t.Fatalf("terminate on B: %v", err)
	}
	if err := a.Validate(ctx, id); !errors.Is(err, errUnknownSessionID) {
		t.Fatalf("validate on A after B's termination = %v, want the unknown refusal", err)
	}
	if err := b.Validate(ctx, id); !errors.Is(err, errUnknownSessionID) {
		t.Fatalf("validate on B after the termination = %v, want the unknown refusal", err)
	}
	if n := sessionRows(t, d); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
	// The store's reads: the three validates that reached the database
	// (the mint and the terminate are no read), and no more.
	if got := SessionReads() - readsBefore; got != 3 {
		t.Fatalf("reads = %d, want exactly the three validates", got)
	}
}

// TestMCPSessionStoreTerminateEverywhere (P3): the delete IS the termination
// on every replica; no tombstone (the ended id and a never-issued id are one
// refusal); the termination is idempotent. M3: a memory tombstone reds.
func TestMCPSessionStoreTerminateEverywhere(t *testing.T) {
	a, b, d := twoStores(t)
	ctx := context.Background()
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Terminate(ctx, id); err != nil {
		t.Fatalf("terminate on A: %v", err)
	}
	for name, s := range map[string]*MCPSessionStore{"A": a, "B": b} {
		if err := s.Validate(ctx, id); !errors.Is(err, errUnknownSessionID) {
			t.Fatalf("validate on %s after the termination = %v, want the unknown refusal", name, err)
		}
	}
	if n := sessionRows(t, d); n != 0 {
		t.Fatalf("rows = %d, want 0", n)
	}
	// Idempotent: the same delete again, and a never-issued id, are no error
	// and no statement's worth of difference.
	if err := a.Terminate(ctx, id); err != nil {
		t.Fatalf("second terminate = %v, want nil (idempotent)", err)
	}
	never, err := newSessionID()
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Terminate(ctx, never); err != nil {
		t.Fatalf("terminate of a never-issued id = %v, want nil", err)
	}
	if err := b.Validate(ctx, never); !errors.Is(err, errUnknownSessionID) {
		t.Fatalf("validate of a never-issued id = %v, want the same refusal as the ended id", err)
	}
	// The transport's shape: the request-bound manager answers (false, nil).
	m := a.Resolver().ResolveSessionIdManager(httptest.NewRequest(http.MethodDelete, "/mcp", nil))
	if notAllowed, err := m.Terminate(never); notAllowed || err != nil {
		t.Fatalf("manager Terminate of a never-issued id = (%v, %v), want (false, nil)", notAllowed, err)
	}
}

// TestMCPSessionStoreExpiry (P4): a row idle past the TTL is refused on
// either store and removed by that presentation — the detached delete
// landed — with no mint since; a row inside the TTL validates. M4: the
// expiry check dropped; M4b: the expired row left in place.
func TestMCPSessionStoreExpiry(t *testing.T) {
	a, b, d := twoStores(t)
	const ttl = time.Hour
	for _, s := range []*MCPSessionStore{a, b} {
		s.ttl = ttl
	}
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	now := fixedNow(t, t0)
	ctx := context.Background()
	// A row made expired by hand: no touch can move its clock.
	old, _ := newSessionID()
	insertSession(t, d, sessionDigest(old), t0.UnixMilli()-2*ttl.Milliseconds(), t0.UnixMilli()-ttl.Milliseconds()-1)
	if err := b.Validate(ctx, old); !errors.Is(err, errExpiredSessionID) {
		t.Fatalf("validate of an expired row = %v, want the expired refusal", err)
	}
	awaitDetached(a, b)
	if _, _, ok := sessionRow(t, d, sessionDigest(old)); ok {
		t.Fatal("the expired row survived its presentation (M4b: the detached delete never ran or was dropped)")
	}
	// A live session: valid inside the TTL, its clock advanced by its
	// touches; expired exactly at last-seen + TTL, removed at that read.
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	hash := sessionDigest(id)
	if _, seen, _ := sessionRow(t, d, hash); seen != t0.UnixMilli() {
		t.Fatalf("minted last_seen_at = %d, want the mint's now %d", seen, t0.UnixMilli())
	}
	*now = t0.Add(ttl - time.Millisecond)
	if err := b.Validate(ctx, id); err != nil {
		t.Fatalf("validate inside the TTL = %v, want nil", err)
	}
	awaitDetached(a, b)
	_, seen, ok := sessionRow(t, d, hash)
	if !ok {
		t.Fatal("the live row vanished inside the TTL")
	}
	*now = time.UnixMilli(seen).Add(ttl)
	if err := b.Validate(ctx, id); !errors.Is(err, errExpiredSessionID) {
		t.Fatalf("validate at last-seen + TTL = %v, want the expired refusal", err)
	}
	awaitDetached(a, b)
	if n := sessionRows(t, d); n != 0 {
		t.Fatalf("rows = %d, want 0: the expired row removed by its presentation, no mint since", n)
	}
	// And the unknown afterwards is the plain unknown — no tombstone.
	if err := a.Validate(ctx, id); !errors.Is(err, errUnknownSessionID) {
		t.Fatalf("validate after the expiry's delete = %v, want the unknown refusal", err)
	}
}

// TestMCPSessionStoreRowAndDigest (P5): the row's key is the 64-hex SHA-256
// of the id, never the id; no column holds the value; a thousand mints are
// a thousand distinct ids of the minted shape; an id of another shape is
// refused by Validate and Terminate alike with NO statement issued. M5: the
// id stored in the clear; M5b: a uuid or a short id; (M5c lives at the
// transport — hosted_test.go).
func TestMCPSessionStoreRowAndDigest(t *testing.T) {
	a, _, d := twoStores(t)
	ctx := context.Background()
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(id))
	wantHash := hex.EncodeToString(sum[:])
	var gotHash string
	var created, seen int64
	if err := d.Read.QueryRowContext(context.Background(), `SELECT id_hash, created_at, last_seen_at FROM mcp_sessions`).Scan(&gotHash, &created, &seen); err != nil {
		t.Fatal(err)
	}
	if gotHash != wantHash || len(gotHash) != 64 {
		t.Fatalf("id_hash = %q, want the 64-hex SHA-256 %q of the id", gotHash, wantHash)
	}
	// No column holds the value (P7: the row is a digest and two timestamps).
	if strings.Contains(gotHash+fmt.Sprint(created)+fmt.Sprint(seen), id) || strings.Contains(gotHash, id[len(SessionIDPrefix):]) {
		t.Fatal("a column holds the session id or its body (M5)")
	}
	var cols []string
	rows, err := d.Read.QueryContext(ctx, `SELECT name FROM pragma_table_info('mcp_sessions') ORDER BY cid`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		cols = append(cols, c)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if strings.Join(cols, ",") != "id_hash,created_at,last_seen_at" {
		t.Fatalf("columns = %v, want exactly the three", cols)
	}
	// A thousand mints: a thousand distinct ids of the minted shape.
	shape := regexp.MustCompile(`^mcp-session-[A-Za-z0-9_-]{43}$`)
	seenIDs := map[string]bool{id: true}
	for i := 0; i < 999; i++ {
		m, err := a.Generate(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !shape.MatchString(m) || !ValidSessionID(m) {
			t.Fatalf("mint %d = %q, want mcp-session- + 43 base64url chars (M5b)", i, m)
		}
		if seenIDs[m] {
			t.Fatalf("mint %d repeated an id: %q", i, m)
		}
		seenIDs[m] = true
	}
	if n := sessionRows(t, d); n != 1000 {
		t.Fatalf("rows = %d, want 1000", n)
	}
	// The shape check: junk and foreign shapes are refused BEFORE any
	// statement — proved on a store whose pools are CLOSED: a refused shape
	// answers its refusal (no statement to fail), a well-formed id answers
	// the store's failure (the statement ran and failed).
	closed := NewMCPSessionStore(d, time.Hour)
	_ = d.Read.Close()
	_ = d.Write.Close()
	t.Cleanup(func() { _ = d.Close() })
	if err := closed.Validate(ctx, id); !errors.Is(err, ErrMCPSessionStore) {
		t.Fatalf("validate of a well-formed id on a closed store = %v, want ErrMCPSessionStore (the read ran)", err)
	}
	if err := closed.Terminate(ctx, id); !errors.Is(err, ErrMCPSessionStore) {
		t.Fatalf("terminate of a well-formed id on a closed store = %v, want ErrMCPSessionStore (the delete ran)", err)
	}
	for name, junk := range map[string]string{
		"empty":         "",
		"prefix only":   SessionIDPrefix,
		"short":         SessionIDPrefix + "short",
		"too long":      SessionIDPrefix + strings.Repeat("A", 44),
		"not base64url": SessionIDPrefix + strings.Repeat("+", 43),
		"other prefix":  "session-" + strings.Repeat("A", 43),
		"uuid shaped":   SessionIDPrefix + "3f2504e0-4f89-41d3-9a0c-0305e82c3301",
		"raw digest":    wantHash,
	} {
		if err := closed.Validate(ctx, junk); !errors.Is(err, errInvalidSessionID) {
			t.Fatalf("validate of %s junk = %v, want the malformed refusal with no statement", name, err)
		}
		if err := closed.Terminate(ctx, junk); err != nil {
			t.Fatalf("terminate of %s junk = %v, want nil with no statement", name, err)
		}
		m := closed.Resolver().ResolveSessionIdManager(httptest.NewRequest(http.MethodDelete, "/mcp", nil))
		if notAllowed, err := m.Terminate(junk); notAllowed || err != nil {
			t.Fatalf("manager Terminate of %s junk = (%v, %v), want (false, nil)", name, notAllowed, err)
		}
	}
}

// TestMCPSessionStoreSweepRidesTheMint (P10): the mint's transaction removes
// a bounded batch of expired rows before its own insert and keeps the live
// ones. M10: the sweep statement dropped; M10b: the batch bound dropped.
func TestMCPSessionStoreSweepRidesTheMint(t *testing.T) {
	a, b, d := twoStores(t)
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	fixedNow(t, t0)
	ttlMs := a.ttl.Milliseconds()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		insertSession(t, d, fmt.Sprintf("expired-%d", i), t0.UnixMilli()-2*ttlMs, t0.UnixMilli()-ttlMs-1)
	}
	for i := 0; i < 2; i++ {
		insertSession(t, d, fmt.Sprintf("live-%d", i), t0.UnixMilli(), t0.UnixMilli())
	}
	if _, err := b.Generate(ctx); err != nil { // the mint on ANOTHER store sweeps too
		t.Fatal(err)
	}
	var expiredLeft int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_sessions WHERE id_hash LIKE 'expired-%'`).Scan(&expiredLeft); err != nil {
		t.Fatal(err)
	}
	if expiredLeft != 0 {
		t.Fatalf("expired rows left after a mint = %d, want 0 (M10: the sweep dropped)", expiredLeft)
	}
	var liveLeft int
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_sessions WHERE id_hash LIKE 'live-%'`).Scan(&liveLeft); err != nil {
		t.Fatal(err)
	}
	if liveLeft != 2 {
		t.Fatalf("live rows left = %d, want 2", liveLeft)
	}
	// The batch bound: 1,100 expired rows; each mint removes at most 500.
	for i := 0; i < 1100; i++ {
		insertSession(t, d, fmt.Sprintf("batch-expired-%04d", i), t0.UnixMilli()-2*ttlMs, t0.UnixMilli()-ttlMs-1)
	}
	count := func() int {
		var n int
		if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM mcp_sessions WHERE id_hash LIKE 'batch-expired-%'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, err := a.Generate(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 600 {
		t.Fatalf("after one mint %d of 1,100 expired rows remain, want 600 (one batch of %d removed; M10b: the bound dropped removes them all)", n, sweepBatch)
	}
	if _, err := b.Generate(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 100 {
		t.Fatalf("after two mints %d expired rows remain, want 100 (at least one hundred behind: the batch bound)", n)
	}
}

// TestMCPSessionStoreTouchThrottle (P11): within a sixth of the TTL of the
// last touch, validates leave last_seen_at where it was; past it, the next
// validate advances it to now — on either store; the row is the throttle (no
// replica can disagree). M11: a touch per validate.
func TestMCPSessionStoreTouchThrottle(t *testing.T) {
	a, b, d := twoStores(t)
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	now := fixedNow(t, t0)
	ctx := context.Background()
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	hash := sessionDigest(id)
	sixth := a.ttl.Milliseconds() / 6
	seen := func() int64 {
		_, s, ok := sessionRow(t, d, hash)
		if !ok {
			t.Fatal("the row vanished")
		}
		return s
	}
	*now = t0.Add(time.Duration(sixth-1) * time.Millisecond)
	for i := 0; i < 20; i++ {
		if err := b.Validate(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	awaitDetached(a, b)
	if got := seen(); got != t0.UnixMilli() {
		t.Fatalf("last_seen_at = %d inside the sixth, want %d untouched (M11: a touch per validate)", got, t0.UnixMilli())
	}
	*now = t0.Add(time.Duration(sixth+1) * time.Millisecond)
	if err := b.Validate(ctx, id); err != nil {
		t.Fatal(err)
	}
	awaitDetached(a, b)
	if got := seen(); got != now.UnixMilli() {
		t.Fatalf("last_seen_at = %d past the sixth, want the touch's now %d", got, now.UnixMilli())
	}
	for i := 0; i < 50; i++ {
		if err := a.Validate(ctx, id); err != nil {
			t.Fatal(err)
		}
		if err := b.Validate(ctx, id); err != nil {
			t.Fatal(err)
		}
	}
	*now = now.Add(time.Millisecond)
	if err := b.Validate(ctx, id); err != nil {
		t.Fatal(err)
	}
	awaitDetached(a, b)
	if got := seen(); got != now.UnixMilli()-1 {
		t.Fatalf("last_seen_at = %d within a sixth of the last touch, want %d", got, now.UnixMilli()-1)
	}
	*now = time.UnixMilli(seen()).Add(time.Duration(sixth+1) * time.Millisecond)
	if err := a.Validate(ctx, id); err != nil {
		t.Fatal(err)
	}
	awaitDetached(a, b)
	if got := seen(); got != now.UnixMilli() {
		t.Fatalf("last_seen_at = %d, want the next touch's now %d", got, now.UnixMilli())
	}
}

// TestMCPSessionStoreNilAnswer (P12): the resolver's nil answer is a
// non-nil manager whose Terminate deletes no row — the library's own memory
// sweep asks with no request and must never end a session. M12: a nil
// manager (the sweeper's panic ends its sweeps for the process's life).
func TestMCPSessionStoreNilAnswer(t *testing.T) {
	a, _, d := twoStores(t)
	ctx := context.Background()
	mgr := a.Resolver().ResolveSessionIdManager(nil)
	if mgr == nil {
		t.Fatal("ResolveSessionIdManager(nil) = nil: the sweeper would panic on it (M12)")
	}
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if notAllowed, err := mgr.Terminate(id); notAllowed || err != nil {
		t.Fatalf("the nil-request Terminate = (%v, %v), want (false, nil)", notAllowed, err)
	}
	if err := a.Validate(ctx, id); err != nil {
		t.Fatalf("validate after the nil-request Terminate = %v, want the row untouched", err)
	}
	if n := sessionRows(t, d); n != 1 {
		t.Fatalf("rows = %d, want 1 (the bookkeeping manager deletes nothing)", n)
	}
	if got := mgr.Generate(); got != "" {
		t.Fatalf("the nil-request Generate = %q, want \"\"", got)
	}
	if _, err := mgr.Validate(id); err == nil {
		t.Fatal("the nil-request Validate = nil, want a refusal (it is never called; it does not guess)")
	}
	// A REQUEST resolves to the request-bound manager — the mint's path.
	req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	if _, ok := a.Resolver().ResolveSessionIdManager(req).(requestManager); !ok {
		t.Fatalf("a request resolved to %T, want the request-bound manager", a.Resolver().ResolveSessionIdManager(req))
	}
	// And a GET carrying no session id gets the id-less answer (design §3's
	// MINT): its Generate is "" — nothing is written for the anonymous stream.
	get := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	if got := a.Resolver().ResolveSessionIdManager(get).Generate(); got != "" {
		t.Fatalf("an id-less GET's Generate = %q, want \"\" (M5c: the resolver minting on the GET)", got)
	}
	if n := sessionRows(t, d); n != 1 {
		t.Fatalf("rows = %d, want 1 (the id-less GET minted nothing)", n)
	}
	get.Header.Set(SessionIDHeader, id)
	if got := a.Resolver().ResolveSessionIdManager(get).Generate(); got == "" {
		t.Fatal("a GET carrying a session id resolves to a manager that cannot mint (the id-less rule is scoped to the empty header)")
	}
}

// TestMCPSessionStoreFailClosed (P14, the store's half): a store over a
// closed database refuses everything — Validate and Terminate error, the
// request-bound Generate answers "" — and nothing is honoured from memory.
// M14: a memory fallback minting an id.
func TestMCPSessionStoreFailClosed(t *testing.T) {
	d := testDB(t)
	s := NewMCPSessionStore(d, time.Hour)
	ctx := context.Background()
	id, err := s.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	if err := s.Validate(ctx, id); !errors.Is(err, ErrMCPSessionStore) {
		t.Fatalf("validate on a closed store = %v, want ErrMCPSessionStore (never a valid verdict)", err)
	}
	if err := s.Terminate(ctx, id); !errors.Is(err, ErrMCPSessionStore) {
		t.Fatalf("terminate on a closed store = %v, want ErrMCPSessionStore", err)
	}
	if got, err := s.Generate(ctx); got != "" || !errors.Is(err, ErrMCPSessionStore) {
		t.Fatalf("mint on a closed store = (%q, %v), want (\"\", ErrMCPSessionStore)", got, err)
	}
	m := s.Resolver().ResolveSessionIdManager(httptest.NewRequest(http.MethodPost, "/mcp", nil))
	if got := m.Generate(); got != "" {
		t.Fatalf("the request-bound Generate on a closed store = %q, want \"\" (M14: a memory fallback)", got)
	}
	if _, err := m.Validate(id); !errors.Is(err, ErrMCPSessionStore) {
		t.Fatalf("the request-bound Validate on a closed store = %v, want ErrMCPSessionStore", err)
	}
	awaitDetached(s)
}

// TestMCPSessionStoreNoLogs (P15, the store's half): through a mint, a
// validate, a terminate, an expiry and a failure, no log line carries the
// session id VALUE (the digest may). M15: a log line carrying the id.
func TestMCPSessionStoreNoLogs(t *testing.T) {
	var buf syncBuffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })

	d := testDB(t)
	a := NewMCPSessionStore(d, time.Hour)
	b := NewMCPSessionStore(d, time.Hour)
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	now := fixedNow(t, t0)
	ctx := context.Background()
	id, err := a.Generate(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Validate(ctx, id); err != nil {
		t.Fatal(err)
	}
	// Every store line a session id could ride: the unknown refusal (a
	// well-formed id never issued), the malformed refusal, the expiry, the
	// touch, the termination — then the failure path below. A log line
	// carrying the id on ANY of them reds this pin (M15).
	unknown, _ := newSessionID()
	if err := b.Validate(ctx, unknown); !errors.Is(err, errUnknownSessionID) {
		t.Fatalf("validate of a never-issued id = %v, want the unknown refusal", err)
	}
	if err := b.Validate(ctx, "mcp-session-junk"); !errors.Is(err, errInvalidSessionID) {
		t.Fatalf("validate of junk = %v, want the malformed refusal", err)
	}
	expiring, _ := newSessionID()
	insertSession(t, d, sessionDigest(expiring), t0.UnixMilli(), t0.UnixMilli())
	*now = t0.Add(2 * time.Hour)
	if err := b.Validate(ctx, expiring); !errors.Is(err, errExpiredSessionID) {
		t.Fatalf("expiry = %v, want the expired refusal", err)
	}
	*now = t0.Add(time.Hour/6 + time.Millisecond) // past the sixth since the mint: the touch's path
	if err := a.Validate(ctx, id); err != nil {
		t.Fatal(err)
	}
	if err := b.Terminate(ctx, id); err != nil {
		t.Fatal(err)
	}
	awaitDetached(a, b)
	if err := d.Close(); err != nil {
		t.Fatal(err)
	}
	_, _ = a.Generate(ctx) // the failure path, logged at Error
	out := buf.String()
	for _, value := range []string{id, expiring, unknown} {
		if value != "" && strings.Contains(out, value) {
			t.Fatalf("the log stream carries a session id value (M15):\n%s", out)
		}
		if value != "" && strings.Contains(out, value[len(SessionIDPrefix):]) {
			t.Fatalf("the log stream carries a session id body (M15):\n%s", out)
		}
	}
	if !strings.Contains(out, "mcp session store") {
		t.Fatalf("the store logged nothing — the capture saw no store line to inspect:\n%s", out)
	}
	if !strings.Contains(out, sessionDigest(expiring)) {
		t.Fatalf("the expired row's digest did not appear (the digest MAY):\n%s", out)
	}
}

// syncBuffer serializes handler writes (slog handlers may log from any
// goroutine; the detached writes here do).
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// TestMCPSessionStoreExpiryDeleteIsDetached (design §3's VALIDATE, round 1's
// D4 — code review round 1, D2): the expired row's delete never runs on the
// request path. The write pool's ONE connection is held in an open
// transaction while an expired row is presented: the refusal must come back
// at once — a synchronous delete would wait on the single writer behind the
// held transaction — and the delete lands once the writer is released.
// M4c: the delete made synchronous on the request's context (the refusal
// waits for the writer; under the deadline the delete fails).
func TestMCPSessionStoreExpiryDeleteIsDetached(t *testing.T) {
	d := testDB(t)
	s := NewMCPSessionStore(d, time.Hour)
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	fixedNow(t, t0)
	ctx := context.Background()
	old, _ := newSessionID()
	hash := sessionDigest(old)
	insertSession(t, d, hash, t0.UnixMilli()-2*time.Hour.Milliseconds(), t0.UnixMilli()-time.Hour.Milliseconds()-1)
	// Hold the single writer: SQLite's write pool has one connection.
	held, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.Rollback() }()
	// The read pool answers under the writer (a reader never waits on the
	// lock), and the refusal never does: under a deadline, so that a
	// synchronous delete fails the deadline instead of hanging this test.
	vctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	started := time.Now()
	verdict := s.Validate(vctx, old)
	elapsed := time.Since(started)
	if !errors.Is(verdict, errExpiredSessionID) {
		t.Fatalf("validate of an expired row under a held writer = %v, want the expired refusal", verdict)
	}
	if elapsed > 500*time.Millisecond {
		t.Fatalf("the refusal took %v behind the held writer: the delete ran on the request path (M4c)", elapsed)
	}
	// Release the writer: the detached delete lands.
	if err := held.Rollback(); err != nil {
		t.Fatal(err)
	}
	awaitDetached(s)
	if _, _, ok := sessionRow(t, d, hash); ok {
		t.Fatal("the expired row survived the release of the writer (the detached delete never ran)")
	}
}

// TestMCPSessionStoreDetachedWritesCarryNoRequestValues (design §3's TOUCH,
// round 1's D5 — code review round 1, D2): the detached writes run under
// context.Background() with a timeout, never a derivative of the request's
// context — which carries the caller's bearer. Two pins: the source names
// Background and never WithoutCancel (the house's grep-gate shape, read by
// the test), and a detached closure sees no caller at all. M11b: detach on
// WithoutCancel(request); M11c: a request context threaded into the
// detached closure.
func TestMCPSessionStoreDetachedWritesCarryNoRequestValues(t *testing.T) {
	src, err := os.ReadFile("session_store.go")
	if err != nil {
		t.Fatal(err)
	}
	text := string(src)
	if !strings.Contains(text, "context.WithTimeout(context.Background(), detachedWriteTimeout)") {
		t.Fatal("detach no longer names context.Background() (M11b: the detached context derives from the request's)")
	}
	if strings.Contains(text, "context.WithoutCancel(") {
		t.Fatal("detach derives its context from the request's through WithoutCancel (M11b): that context carries the caller's bearer")
	}
	// Behavioural: a detached closure is handed a context without a caller,
	// even when the Validate that scheduled it carried one.
	s := NewMCPSessionStore(testDB(t), time.Hour)
	t0 := time.UnixMilli(1_700_000_000_000).UTC()
	now := fixedNow(t, t0)
	id, err := s.Generate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	seen := make(chan *caller, 4)
	s.detach(func(dctx context.Context) { seen <- callerFrom(dctx) })
	if c := <-seen; c != nil {
		t.Fatalf("a detached closure saw a caller: %+v (M11c: the request's context reached the detached write)", c)
	}
	// The real touch: a validate past a sixth of the TTL, on a request
	// context that carries a caller — what the transport hands — lands the
	// write; the bearer never rides it (the wire pin reads the log).
	*now = t0.Add(time.Hour/6 + time.Millisecond)
	reqCtx := WithCaller(context.Background(), "tor_bearer_of_the_request", "192.0.2.1:9")
	if err := s.Validate(reqCtx, id); err != nil {
		t.Fatal(err)
	}
	awaitDetached(s)
	if _, seenAt, _ := sessionRow(t, s.d, sessionDigest(id)); seenAt != now.UnixMilli() {
		t.Fatalf("the touch did not land: last_seen_at = %d, want %d", seenAt, now.UnixMilli())
	}
}
