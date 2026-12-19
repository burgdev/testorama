// oidc_state_test.go — the sign-in state store's pins (openspec
// add-oidc-state-store, design §4): the replica pin (two stores over one
// database — P1), the delete-claim race (P2), the sweep riding the next
// put (P3), the caps counted on the table (P4's store half), the row's
// shape (P9), the seal at rest and the pepper (P19, P20), the RFC 5869
// vector that owns the hand-rolled HKDF, and the store's failure class
// (P16). SQLite through testDB; the Postgres leg is
// oidc_state_pg_test.go.
package auth

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// countRows is a plain-SQL count on the read pool (the tests' oracle —
// never the store's own queries).
func countRows(t *testing.T, d *db.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

// rawColumn reads one column of one row with plain SQL (the seal's
// at-rest oracle: what a reader of the table sees).
func rawColumn(t *testing.T, d *db.DB, col, stateHash string) string {
	t.Helper()
	var v string
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(`SELECT `+col+` FROM oidc_flow_states WHERE state_hash = ?`), stateHash).Scan(&v); err != nil {
		t.Fatalf("read %s: %v", col, err)
	}
	return v
}

// insertRaw writes a record with plain SQL (the verifier as given — the
// tests that never open it): the shape of rows a restore or a sweep's
// leftover leaves behind.
func insertRaw(t *testing.T, d *db.DB, r OIDCFlowRecord) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(`INSERT INTO oidc_flow_states (state_hash, issuer, redirect_uri, verifier, next_path, client_ip, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		r.StateHash, r.Issuer, r.RedirectURI, r.Verifier, r.NextPath, r.ClientIP, r.CreatedAt, r.ExpiresAt); err != nil {
		t.Fatalf("insert raw %s: %v", r.StateHash, err)
	}
}

// rec is a record for the tests: the digest of state, live for `live`.
func rec(state, ip string, live time.Duration) OIDCFlowRecord {
	now := Now()
	return OIDCFlowRecord{
		StateHash: OIDCStateDigest(state), Issuer: "https://sso.example.com", RedirectURI: "http://rp.example.com/cb",
		Verifier: "verifier-of-" + state, NextPath: "/next", ClientIP: ip,
		CreatedAt: now.UnixMilli(), ExpiresAt: now.Add(live).UnixMilli(),
	}
}

var testPepper = []byte("test-pepper")

// TestHKDFSHA256RFC5869 owns the hand-rolled KDF: the RFC's own vectors
// (Test Case 1 with salt and info; Test Case 3 with neither — the zero
// salt and the empty info the production call relies on). A swapped
// HMAC argument or a missing counter byte reds here instead of
// round-tripping through the seal (design §6.5, P19).
func TestHKDFSHA256RFC5869(t *testing.T) {
	ikm := []byte{0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b, 0x0b}
	hexb := func(s string) []byte {
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	// Test Case 1 (SHA-256): salt 13 octets, info 10 octets, L = 42.
	okm, err := hkdfSHA256(ikm, hexb("000102030405060708090a0b0c"), hexb("f0f1f2f3f4f5f6f7f8f9"), 42)
	if err != nil {
		t.Fatal(err)
	}
	if want := "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865"; hex.EncodeToString(okm) != want {
		t.Fatalf("RFC 5869 test case 1: OKM = %s, want %s", hex.EncodeToString(okm), want)
	}
	// Test Case 3 (SHA-256): zero-length salt and info, L = 42 — the
	// production shape's salt handling (a nil salt is HashLen zeros).
	okm, err = hkdfSHA256(ikm, nil, nil, 42)
	if err != nil {
		t.Fatal(err)
	}
	if want := "8da4e775a563c18f715f802a063c5a31b8a11f5c5ee1879ec3454e5f3c738d2d9d201395faa4b61a96c8"; hex.EncodeToString(okm) != want {
		t.Fatalf("RFC 5869 test case 3: OKM = %s, want %s", hex.EncodeToString(okm), want)
	}
	// The production derivation: 32 bytes (AES-256), the info separating it.
	key, err := hkdfSHA256(testPepper, nil, []byte(oidcFlowSealInfo), 32)
	if err != nil || len(key) != 32 {
		t.Fatalf("the sealing key: %d bytes, %v", len(key), err)
	}
	other, _ := hkdfSHA256(testPepper, nil, []byte("another-info"), 32)
	if hex.EncodeToString(key) == hex.EncodeToString(other) {
		t.Fatal("the info does not separate the derivations")
	}
}

// TestOIDCStateStoreReplicaPin (P1): a flow put through store A is
// taken whole through store B — two stores over one database, two
// replicas' worth of no shared memory — and a second take, on either, is
// false. M1 reds it: a process-local map instead of the row.
func TestOIDCStateStoreReplicaPin(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	a := NewOIDCStateStore(d, testPepper)
	b := NewOIDCStateStore(d, testPepper)
	r := rec("state-replica", "10.0.0.1", time.Minute)
	if v, _, err := a.Put(ctx, r, oidcPerIPFlows, maxPendingFlows); err != nil || v != OIDCPutOK {
		t.Fatalf("put on A: verdict %v err %v", v, err)
	}
	got, claimed, err := b.Take(ctx, r.StateHash)
	if err != nil || !claimed {
		t.Fatalf("take on B: claimed %v err %v", claimed, err)
	}
	if got.Verifier != r.Verifier || got.Issuer != r.Issuer || got.RedirectURI != r.RedirectURI ||
		got.NextPath != r.NextPath || got.ClientIP != r.ClientIP || got.CreatedAt != r.CreatedAt || got.ExpiresAt != r.ExpiresAt ||
		got.StateHash != r.StateHash {
		t.Fatalf("store B answered another record: %+v", got)
	}
	for _, s := range []*OIDCStateStore{a, b} {
		if _, claimed, err := s.Take(ctx, r.StateHash); err != nil || claimed {
			t.Fatalf("a second take claimed %v (err %v) — the delete IS the claim", claimed, err)
		}
	}
}

// TestOIDCStateStoreTakeRace (P2): N concurrent takes of one digest —
// exactly one wins. M2 reds it: a take that peeks without the delete.
func TestOIDCStateStoreTakeRace(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	s := NewOIDCStateStore(d, testPepper)
	r := rec("state-race", "10.0.0.1", time.Minute)
	if _, _, err := s.Put(ctx, r, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	const n = 16
	var wg sync.WaitGroup
	var wins atomic.Int32
	var errs atomic.Int32
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, claimed, err := s.Take(ctx, r.StateHash)
			if err != nil {
				errs.Add(1)
				return
			}
			if claimed {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	if wins.Load() != 1 || errs.Load() != 0 {
		t.Fatalf("takes: %d won, %d errored — want exactly 1 winner, no error", wins.Load(), errs.Load())
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); c != 0 {
		t.Fatalf("rows after the race = %d, want 0", c)
	}
}

// TestOIDCStateStoreSweep (P3): three expired rows and two live ones; a
// put on ANOTHER store removes the three and keeps the two. M3 reds it:
// the sweep statement dropped from Put.
func TestOIDCStateStoreSweep(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	a := NewOIDCStateStore(d, testPepper)
	b := NewOIDCStateStore(d, testPepper)
	// Two live rows through the store, then three expired rows nobody
	// completed — written by hand, AFTER the live ones, since every put
	// sweeps before it inserts.
	for _, st := range []string{"live-1", "live-2"} {
		if _, _, err := a.Put(ctx, rec(st, "10.1.0.2", time.Minute), oidcPerIPFlows, maxPendingFlows); err != nil {
			t.Fatal(err)
		}
	}
	for _, st := range []string{"exp-1", "exp-2", "exp-3"} {
		insertRaw(t, d, rec(st, "10.1.0.1", -time.Minute))
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); c != 5 {
		t.Fatalf("rows before the sweep = %d, want 5", c)
	}
	if _, _, err := b.Put(ctx, rec("new", "10.1.0.3", time.Minute), oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states`); c != 3 {
		t.Fatalf("rows after another store's put = %d, want 3 (the two live and the new; the three expired swept)", c)
	}
	for _, st := range []string{"exp-1", "exp-2", "exp-3"} {
		if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states WHERE state_hash = ?`, OIDCStateDigest(st)); c != 0 {
			t.Fatalf("expired row %s survived the sweep", st)
		}
	}
}

// TestOIDCStateStoreCaps (P4's store half): the verdicts are counted on
// the table — across stores — and a refused put writes no row; the
// counts sit inside the put (two concurrent puts from one IP at the
// edge cannot overshoot on SQLite). M4 reds the first (a count kept per
// process), M4b the second (the counts moved out of the transaction).
func TestOIDCStateStoreCaps(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	a := NewOIDCStateStore(d, testPepper)
	b := NewOIDCStateStore(d, testPepper)
	// The per-IP cap across two stores.
	for i := 0; i < oidcPerIPFlows; i++ {
		s := a
		if i%2 == 1 {
			s = b
		}
		if v, _, err := s.Put(ctx, rec("cap-"+strings.Repeat("x", i), "10.2.0.1", time.Minute), oidcPerIPFlows, maxPendingFlows); err != nil || v != OIDCPutOK {
			t.Fatalf("put %d: verdict %v err %v", i, v, err)
		}
	}
	for _, s := range []*OIDCStateStore{a, b} {
		v, live, err := s.Put(ctx, rec("cap-over-"+s.d.Dialect, "10.2.0.1", time.Minute), oidcPerIPFlows, maxPendingFlows)
		if err != nil || v != OIDCPutPerIPCap || live != oidcPerIPFlows {
			t.Fatalf("the ninth put from one IP: verdict %v live %d err %v, want the per-IP cap at %d", v, live, err, oidcPerIPFlows)
		}
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states WHERE client_ip = ?`, "10.2.0.1"); c != oidcPerIPFlows {
		t.Fatalf("a refused put wrote a row: %d live from the IP", c)
	}
	// The global cap, lowered: two more IPs and the third is refused.
	if v, _, err := b.Put(ctx, rec("cap-other-ip", "10.2.0.2", time.Minute), oidcPerIPFlows, maxPendingFlows); err != nil || v != OIDCPutOK {
		t.Fatalf("another IP: verdict %v err %v", v, err)
	}
	if v, live, err := a.Put(ctx, rec("cap-global", "10.2.0.3", time.Minute), oidcPerIPFlows, oidcPerIPFlows+1); err != nil || v != OIDCPutGlobalCap || live != oidcPerIPFlows+1 {
		t.Fatalf("the global cap: verdict %v live %d err %v, want the global cap", v, live, err)
	}
	// THE COUNTS SIT INSIDE THE PUT (M4b's net, deterministic on SQLite's
	// one writer): the test holds a write transaction with an eighth row
	// from the IP uncommitted; a put from that IP blocks at BEGIN until
	// the test commits, then counts EIGHT and refuses. Counts taken on the
	// read pool before BEGIN would see seven (the uncommitted row is
	// invisible) and overshoot after the commit.
	d2 := testDB(t)
	c := NewOIDCStateStore(d2, testPepper)
	for i := 0; i < oidcPerIPFlows-1; i++ {
		if _, _, err := c.Put(ctx, rec("edge-"+strings.Repeat("y", i), "10.3.0.1", time.Minute), oidcPerIPFlows, maxPendingFlows); err != nil {
			t.Fatal(err)
		}
	}
	tx, err := d2.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	eighth := rec("edge-uncommitted", "10.3.0.1", time.Minute)
	if _, err := tx.ExecContext(ctx, d2.Rebind(`INSERT INTO oidc_flow_states (state_hash, issuer, redirect_uri, verifier, next_path, client_ip, created_at, expires_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		eighth.StateHash, eighth.Issuer, eighth.RedirectURI, eighth.Verifier, eighth.NextPath, eighth.ClientIP, eighth.CreatedAt, eighth.ExpiresAt); err != nil {
		t.Fatal(err)
	}
	type putResult struct {
		v   OIDCPutVerdict
		err error
	}
	done := make(chan putResult, 1)
	go func() {
		v, _, err := c.Put(ctx, rec("edge-race", "10.3.0.1", time.Minute), oidcPerIPFlows, maxPendingFlows)
		done <- putResult{v, err}
	}()
	// The put waits for the write pool's one connection (the test's
	// transaction holds it): the pool's wait count proves the put reached
	// BEGIN — whatever it counted before, it counted. Then the test
	// commits its eighth row and the put proceeds.
	deadline := time.Now().Add(10 * time.Second)
	for d2.Write.Stats().WaitCount == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if d2.Write.Stats().WaitCount == 0 {
		t.Fatal("the put never waited for the writer")
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	got := <-done
	if got.err != nil || got.v != OIDCPutPerIPCap {
		t.Fatalf("the put after the uncommitted eighth row: verdict %v err %v, want the per-IP cap (the count inside the write saw eight)", got.v, got.err)
	}
	if n := countRows(t, d2, `SELECT COUNT(*) FROM oidc_flow_states WHERE client_ip = ?`, "10.3.0.1"); n != oidcPerIPFlows {
		t.Fatalf("live rows from the IP = %d, want %d", n, oidcPerIPFlows)
	}
}

// TestOIDCStateStoreRowShape (P9): the row is keyed by the state's
// digest — never the value — and the raw verifier column is the seal.
func TestOIDCStateStoreRowShape(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	s := NewOIDCStateStore(d, testPepper)
	r := rec("state-shape", "10.4.0.1", time.Minute)
	if _, _, err := s.Put(ctx, r, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte("state-shape"))
	if r.StateHash != hex.EncodeToString(sum[:]) || len(r.StateHash) != 64 {
		t.Fatalf("the row's key is not the hex sha256 of the state: %q", r.StateHash)
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states WHERE state_hash = ?`, "state-shape"); c != 0 {
		t.Fatal("the state value is stored in the clear")
	}
	raw := rawColumn(t, d, "verifier", r.StateHash)
	if raw == r.Verifier || strings.Contains(raw, r.Verifier) || raw == "" {
		t.Fatalf("the raw verifier column holds the verifier: %q", raw)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil || len(decoded) != 12+len(r.Verifier)+16 {
		t.Fatalf("the sealed column is not base64url(nonce || ciphertext || tag): %d bytes, %v", len(decoded), err)
	}
	if got := rawColumn(t, d, "next_path", r.StateHash); got != "/next" {
		t.Fatalf("next_path = %q", got)
	}
}

// assertFreshNonces decodes two sealed columns and requires their nonce
// bytes (the first 12) to differ and never to be all zero.
func assertFreshNonces(t *testing.T, sealedA, sealedB string) {
	t.Helper()
	a, err := base64.RawURLEncoding.DecodeString(sealedA)
	if err != nil {
		t.Fatal(err)
	}
	b, err := base64.RawURLEncoding.DecodeString(sealedB)
	if err != nil {
		t.Fatal(err)
	}
	na, nb := a[:12], b[:12]
	if bytes.Equal(na, nb) {
		t.Fatalf("two seals share a nonce (%x): a repeated nonce under one key is the forbidden pair", na)
	}
	if bytes.Equal(na, make([]byte, 12)) || bytes.Equal(nb, make([]byte, 12)) {
		t.Fatal("a nonce is all zero")
	}
}

// TestOIDCStateStoreSealAtRest (P19): a plain-SQL read of the raw column
// holds neither the verifier nor the state; open(seal(v)) is v under the
// same pepper; a ciphertext transplanted into another row does not open
// (the digest is the seal's additional data); every seal has a fresh
// nonce (M-nonce reds a constant one). M19 reds the first.
func TestOIDCStateStoreSealAtRest(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	s := NewOIDCStateStore(d, testPepper)
	r := rec("state-seal", "10.5.0.1", time.Minute)
	if _, _, err := s.Put(ctx, r, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	raw := rawColumn(t, d, "verifier", r.StateHash)
	if strings.Contains(raw, r.Verifier) || strings.Contains(raw, "state-seal") {
		t.Fatalf("the raw column carries a secret: %q", raw)
	}
	// The round trip under the same pepper.
	v, err := s.open(r.StateHash, raw)
	if err != nil || v != r.Verifier {
		t.Fatalf("open(seal(v)) = %q, %v", v, err)
	}
	// THE NONCE IS FRESH PER SEAL (design §6.5; M-nonce): two seals of one
	// verifier under one digest differ in their nonce bytes, and a nonce is
	// never all zero — under AES-256-GCM a repeated nonce would cost the
	// confidentiality of the pair and the authenticity of the key. Two
	// ROWS with one verifier, read raw, differ the same way (the
	// production path: Put seals each row afresh).
	seal1, _ := s.seal(r.StateHash, r.Verifier)
	seal2, _ := s.seal(r.StateHash, r.Verifier)
	assertFreshNonces(t, seal1, seal2)
	ra, rb := rec("state-nonce-a", "10.5.0.3", time.Minute), rec("state-nonce-b", "10.5.0.4", time.Minute)
	rb.Verifier = ra.Verifier
	for _, rr := range []OIDCFlowRecord{ra, rb} {
		if _, _, err := s.Put(ctx, rr, oidcPerIPFlows, maxPendingFlows); err != nil {
			t.Fatal(err)
		}
	}
	assertFreshNonces(t, rawColumn(t, d, "verifier", ra.StateHash), rawColumn(t, d, "verifier", rb.StateHash))
	// A transplant into another row: the same ciphertext under another
	// digest does not open.
	other := rec("state-other", "10.5.0.2", time.Minute)
	sealed, err := s.seal(r.StateHash, r.Verifier)
	if err != nil {
		t.Fatal(err)
	}
	other.Verifier = sealed
	insertRaw(t, d, other)
	if _, claimed, err := s.Take(ctx, other.StateHash); !errors.Is(err, ErrOIDCSeal) || claimed {
		t.Fatalf("a transplanted ciphertext opened: claimed %v err %v", claimed, err)
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states WHERE state_hash = ?`, other.StateHash); c != 0 {
		t.Fatal("the unopenable row survived its refusal")
	}
	// The honest row still redeems whole.
	if got, claimed, err := s.Take(ctx, r.StateHash); err != nil || !claimed || got.Verifier != r.Verifier {
		t.Fatalf("the honest row: claimed %v err %v", claimed, err)
	}
}

// TestOIDCStateStorePepper (P20): a row sealed under pepper A is
// refused by a store built with pepper B — ErrOIDCSeal, the row removed,
// no plaintext to the caller — and a store holding A's pepper opens it.
// M20 reds it: a key not derived from the pepper.
func TestOIDCStateStorePepper(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	a := NewOIDCStateStore(d, []byte("pepper-a"))
	r := rec("state-pepper", "10.6.0.1", time.Minute)
	if _, _, err := a.Put(ctx, r, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	// A second row for B's refusal (the refusal consumes the row).
	r2 := rec("state-pepper-2", "10.6.0.2", time.Minute)
	if _, _, err := a.Put(ctx, r2, oidcPerIPFlows, maxPendingFlows); err != nil {
		t.Fatal(err)
	}
	b := NewOIDCStateStore(d, []byte("pepper-b"))
	got, claimed, err := b.Take(ctx, r.StateHash)
	if !errors.Is(err, ErrOIDCSeal) || claimed || got.Verifier != "" {
		t.Fatalf("pepper B took pepper A's row: claimed %v err %v record %+v", claimed, err, got)
	}
	if errors.Is(err, ErrOIDCStore) {
		t.Fatal("an unopenable row was reported as a store failure")
	}
	if c := countRows(t, d, `SELECT COUNT(*) FROM oidc_flow_states WHERE state_hash = ?`, r.StateHash); c != 0 {
		t.Fatal("the row refused under another pepper survived")
	}
	// Pepper A again (a replica sharing it): opens.
	a2 := NewOIDCStateStore(d, []byte("pepper-a"))
	if got, claimed, err := a2.Take(ctx, r2.StateHash); err != nil || !claimed || got.Verifier != r2.Verifier {
		t.Fatalf("the sealing pepper did not open its own row: claimed %v err %v", claimed, err)
	}
}

// TestOIDCStateStoreFailureClass (P16, the store): a store over a closed
// database answers ErrOIDCStore from both calls — never a flow refusal.
func TestOIDCStateStoreFailureClass(t *testing.T) {
	ctx := context.Background()
	d := testDB(t)
	s := NewOIDCStateStore(d, testPepper)
	_ = d.Close() // a read-side pool close the test owns: no reader for its error (fix-lint-gosec, R-LG-2)
	if _, _, err := s.Put(ctx, rec("state-closed", "10.7.0.1", time.Minute), oidcPerIPFlows, maxPendingFlows); !errors.Is(err, ErrOIDCStore) {
		t.Fatalf("put on a closed store = %v, want ErrOIDCStore", err)
	}
	if _, _, err := s.Take(ctx, OIDCStateDigest("state-closed")); !errors.Is(err, ErrOIDCStore) {
		t.Fatalf("take on a closed store = %v, want ErrOIDCStore", err)
	}
}
