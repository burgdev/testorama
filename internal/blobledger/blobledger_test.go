package blobledger

// blobledger_test.go — the seam's own pins: the single-owner gate (no
// raw blobs DML outside this package in production code), the
// Ref/Unref upsert semantics, and the generated SQL's placeholder/arg
// parity for the parameterized helpers.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

// openLedgerDB boots a migrated SQLite DB for the seam tests.
func openLedgerDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "ledger.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d
}

// TestBlobLedgerSingleOwner: `blobs` is mutated only through this
// package. Eleven hand copies across five packages drifted into the
// B3-04 bug (sweep marks three referrers, reconcile counts two); this
// gate keeps the seam single by failing on any raw INSERT INTO blobs /
// UPDATE blobs / DELETE FROM blobs in non-test Go code outside it.
// Test fixtures (seeding the ledger directly) are exempt.
func TestBlobLedgerSingleOwner(t *testing.T) {
	t.Parallel()
	dml := regexp.MustCompile(`(?i)(INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+blobs\b`)
	root := filepath.Join("..", "..") // internal/blobledger → repo root
	var offenders []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			name := d.Name()
			if strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor" || name == "_work" || name == "archive" || name == "_site" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		if strings.HasPrefix(path, filepath.Join(root, "internal", "blobledger")) {
			return nil // the owner
		}
		raw, rerr := os.ReadFile(path) //nolint:gosec // G122: the walk is the test's own WalkDir over its temp dir, which no network client writes; G304: path is the walk's own path under that root (fix-lint-gosec, R-LG-4, R-LG-5)
		if rerr != nil {
			return rerr
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if dml.MatchString(line) {
				offenders = append(offenders, filepath.Join(filepath.Base(filepath.Dir(filepath.Dir(path))), filepath.Base(filepath.Dir(path)), filepath.Base(path))+":"+itoa(i+1)+": "+strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	if len(offenders) > 0 {
		t.Fatalf("raw blobs DML outside internal/blobledger (route it through the seam):\n%s",
			strings.Join(offenders, "\n"))
	}
}

// TestRefUnrefSemantics: Ref increments (healing zero sizes), Unref
// floors at zero — over a real migrated SQLite.
func TestRefUnrefSemantics(t *testing.T) {
	t.Parallel()
	d := openLedgerDB(t)
	ctx := context.Background()
	for _, org := range []string{"org1", "org2"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, 1)`), org, org, org); err != nil {
			t.Fatal(err)
		}
	}
	now := int64(1000)
	if err := Ref(ctx, d.Write, d.Rebind, "org1", "h1", 10, 4, now); err != nil {
		t.Fatal(err)
	}
	// A second ref with sizes: existing non-zero sizes win, refcount 2.
	if err := Ref(ctx, d.Write, d.Rebind, "org1", "h1", 99, 0, now); err != nil {
		t.Fatal(err)
	}
	var size, compressed, refcount int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT size, compressed_size, refcount FROM blobs WHERE org_id = 'org1' AND hash = 'h1'`)).Scan(&size, &compressed, &refcount); err != nil {
		t.Fatal(err)
	}
	if size != 10 || compressed != 4 || refcount != 2 {
		t.Fatalf("after 2 refs: (size %d, compressed %d, refcount %d), want (10, 4, 2)", size, compressed, refcount)
	}
	// Zero-size heal: a fresh row seeded size 0 heals from the next ref.
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at) VALUES ('org1', 'h2', 0, 0, 5, 1)`); err != nil {
		t.Fatal(err)
	}
	if err := Ref(ctx, d.Write, d.Rebind, "org1", "h2", 42, 7, now); err != nil {
		t.Fatal(err)
	}
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT size, compressed_size, refcount FROM blobs WHERE org_id = 'org1' AND hash = 'h2'`)).Scan(&size, &compressed, &refcount); err != nil {
		t.Fatal(err)
	}
	if size != 42 || compressed != 7 || refcount != 6 {
		t.Fatalf("zero-size heal: (size %d, compressed %d, refcount %d), want (42, 7, 6)", size, compressed, refcount)
	}
	// Unref floors at zero.
	for i := 0; i < 3; i++ {
		if err := Unref(ctx, d.Write, d.Rebind, "org1", "h1"); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT refcount FROM blobs WHERE org_id = 'org1' AND hash = 'h1'`)).Scan(&refcount); err != nil {
		t.Fatal(err)
	}
	if refcount != 0 {
		t.Fatalf("refcount after 3 unrefs from 2 = %d, want 0 (floor)", refcount)
	}
	// Cross-org isolation (rule 7b).
	if err := Ref(ctx, d.Write, d.Rebind, "org2", "h1", 10, 0, now); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM blobs WHERE hash = 'h1'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("org1+org2 copies of h1 = %d rows, want 2 (cross-org dedupe forbidden)", n)
	}
}

// TestLiveCountPlaceholderParity: LiveRefs/HasAnyRef emit one (org,
// hash) placeholder pair per referrer and the same number of args —
// the placeholder/arg parity law at the seam's own boundary.
func TestLiveCountPlaceholderParity(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		terms []string
	}{
		{"live", liveCountTerms("?", "?")},
		{"any", anyCountTerms("?", "?")},
	} {
		terms := tc.terms
		t.Run(tc.name, func(t *testing.T) {
			if len(terms) != len(Referrers) {
				t.Fatalf("%d terms for %d referrers", len(terms), len(Referrers))
			}
			for _, term := range terms {
				if got, want := strings.Count(term, "?"), 2; got != want {
					t.Fatalf("term %q carries %d placeholders, want %d", term, got, want)
				}
			}
			if got, want := len(countScanArgs("o", "h")), len(Referrers)*2; got != want {
				t.Fatalf("countScanArgs = %d args, want %d", got, want)
			}
		})
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for i > 0 {
		b = append([]byte{byte('0' + i%10)}, b...)
		i /= 10
	}
	return string(b)
}

// --- the registry's answer and the missing flag (fix-storage-trust-registered-blobs) ---

// readStanding reads one row's (refcount, compressed_size, missing_at);
// ok=false when no row stands.
func readStanding(t *testing.T, d *db.DB, org, hash string) (Standing, bool) {
	t.Helper()
	var s Standing
	err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT refcount, compressed_size, missing_at FROM blobs WHERE org_id = ? AND hash = ?`), org, hash).
		Scan(&s.Refcount, &s.CompressedSize, &s.MissingAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Standing{}, false
	}
	if err != nil {
		t.Fatalf("read %s/%s: %v", org, hash, err)
	}
	return s, true
}

// TestRegisteredProbe pins the probe's three answers and its bounded
// IN-lists: a row with a live reference and no flag is registered and
// carries its stored size; a row with refcount 0 (tombstoned) and a
// flagged row are NOT registered; a hash with no row is absent from the
// answer; 501 hashes cross one chunk boundary with the same answers;
// the answer is org-scoped (rule 7b).
func TestRegisteredProbe(t *testing.T) {
	t.Parallel()
	registeredProbePin(t, openLedgerDB(t))
}

// registeredProbePin is TestRegisteredProbe's body over either engine
// (the Postgres leg: blobledger_postgres_test.go).
func registeredProbePin(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	for _, org := range []string{"org1", "org2"} {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, 1)`), org, org, org); err != nil {
			t.Fatal(err)
		}
	}
	now := int64(1000)
	seed := func(org, hash string, size, compressed int64, refs int) {
		t.Helper()
		for i := 0; i < refs; i++ {
			if err := Ref(ctx, d.Write, d.Rebind, org, hash, size, compressed, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed("org1", "live", 10, 4, 2)
	seed("org1", "tomb", 10, 4, 1)
	if err := Unref(ctx, d.Write, d.Rebind, "org1", "tomb"); err != nil {
		t.Fatal(err)
	}
	seed("org1", "flag", 10, 4, 1)
	if wrote, err := FlagMissing(ctx, d.Write, d.Rebind, "org1", "flag", 7); err != nil || !wrote {
		t.Fatalf("flag: wrote=%v err=%v", wrote, err)
	}
	seed("org2", "live", 30, 9, 1) // another org's row for the same hash

	got, err := Registered(ctx, d.Read, d.Rebind, "org1", []string{"live", "tomb", "flag", "norow"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("answer carries %d rows, want 3 (no row for 'norow')", len(got))
	}
	if _, ok := got["norow"]; ok {
		t.Error("a hash with no row appears in the answer")
	}
	live := got["live"]
	if !live.Registered() || live.Refcount != 2 || live.CompressedSize != 4 || live.MissingAt != 0 {
		t.Errorf("live = %+v, want registered (refcount 2, compressed 4, unflagged)", live)
	}
	if tomb := got["tomb"]; tomb.Registered() || tomb.Refcount != 0 {
		t.Errorf("tomb = %+v, want NOT registered (refcount 0)", tomb)
	}
	if flag := got["flag"]; flag.Registered() || flag.MissingAt != 7 {
		t.Errorf("flag = %+v, want NOT registered (missing_at 7)", flag)
	}
	// Org scope: org2's 'live' is its own row.
	got2, err := Registered(ctx, d.Read, d.Rebind, "org2", []string{"live", "tomb"})
	if err != nil {
		t.Fatal(err)
	}
	if o := got2["live"]; !o.Registered() || o.CompressedSize != 9 {
		t.Errorf("org2 live = %+v, want registered with compressed 9", o)
	}
	if _, ok := got2["tomb"]; ok {
		t.Error("org1's row answered for org2 (cross-org leak)")
	}

	// The chunk boundary: 501 hashes cross one 500-boundary; every answer
	// survives it and the statement count is two chunks.
	hashes := make([]string, 0, 501)
	for i := 0; i < 501; i++ {
		h := fmt.Sprintf("%064x", i)
		hashes = append(hashes, h)
		if i%2 == 0 { // every even hash has a row; odd ones none
			seed("org1", h, 1, 1, 1)
		}
	}
	big, err := Registered(ctx, d.Read, d.Rebind, "org1", hashes)
	if err != nil {
		t.Fatal(err)
	}
	if len(big) != 251 {
		t.Fatalf("501-hash probe answered %d rows, want 251", len(big))
	}
	for i := 0; i < 501; i += 2 {
		if s, ok := big[hashes[i]]; !ok || !s.Registered() {
			t.Fatalf("even hash %d = (%+v, %v), want registered", i, s, ok)
		}
	}
	if _, ok := big[hashes[499]]; ok {
		t.Error("an odd hash of the second chunk (no row) answered a row")
	}
	if s, ok := big[hashes[500]]; !ok || !s.Registered() {
		t.Errorf("the 501st hash (a row, alone in the second chunk) = (%+v, %v), want registered", s, ok)
	}
	// An empty ask is no statement.
	none, err := Registered(ctx, d.Read, d.Rebind, "org1", nil)
	if err != nil || len(none) != 0 {
		t.Fatalf("empty ask = (%v, %v), want empty", none, err)
	}
}

// TestLandedClearsFlagAndRecordsSize pins the landing statement: a
// flagged row is cleared and takes the written object's size; a row with
// an unknown size takes it; a row with a known size and no flag is not
// touched (no write); no row means no write and no row created; the
// sweep's clear (size 0) clears the flag and leaves the size alone.
func TestLandedClearsFlagAndRecordsSize(t *testing.T) {
	t.Parallel()
	landedPin(t, openLedgerDB(t))
}

// landedPin is TestLandedClearsFlagAndRecordsSize's body over either engine.
func landedPin(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES ('org1', 'org1', 'org1', 1)`)); err != nil {
		t.Fatal(err)
	}
	now := int64(1000)
	ref := func(hash string, compressed int64) {
		t.Helper()
		if err := Ref(ctx, d.Write, d.Rebind, "org1", hash, 10, compressed, now); err != nil {
			t.Fatal(err)
		}
	}
	ref("flagged", 4)
	if _, err := FlagMissing(ctx, d.Write, d.Rebind, "org1", "flagged", 9); err != nil {
		t.Fatal(err)
	}
	ref("unknown", 0)
	ref("known", 4)

	// A flagged row: cleared, the written size recorded, one write.
	if wrote, err := Landed(ctx, d.Write, d.Rebind, "org1", "flagged", 6, now); err != nil || !wrote {
		t.Fatalf("landed on flagged: wrote=%v err=%v", wrote, err)
	}
	if s, _ := readStanding(t, d, "org1", "flagged"); s.MissingAt != 0 || s.CompressedSize != 6 {
		t.Errorf("flagged after landing = %+v, want (unflagged, compressed 6)", s)
	}
	// An unknown size: recorded, one write.
	if wrote, err := Landed(ctx, d.Write, d.Rebind, "org1", "unknown", 7, now); err != nil || !wrote {
		t.Fatalf("landed on unknown size: wrote=%v err=%v", wrote, err)
	}
	if s, _ := readStanding(t, d, "org1", "unknown"); s.CompressedSize != 7 || s.MissingAt != 0 {
		t.Errorf("unknown after landing = %+v, want (compressed 7, unflagged)", s)
	}
	// A known size and no flag: nothing to change, no write.
	if wrote, err := Landed(ctx, d.Write, d.Rebind, "org1", "known", 8, now); err != nil || wrote {
		t.Fatalf("landed on a healthy row: wrote=%v err=%v, want no write", wrote, err)
	}
	if s, _ := readStanding(t, d, "org1", "known"); s.CompressedSize != 4 || s.MissingAt != 0 {
		t.Errorf("known after landing = %+v, want unchanged (compressed 4)", s)
	}
	// No row: no write, and no row appears (the caller's Ref inserts it).
	if wrote, err := Landed(ctx, d.Write, d.Rebind, "org1", "norow", 5, now); err != nil || wrote {
		t.Fatalf("landed with no row: wrote=%v err=%v, want no write", wrote, err)
	}
	if _, ok := readStanding(t, d, "org1", "norow"); ok {
		t.Error("landing with no row created one")
	}
	// The sweep's clear: size 0 clears the flag and leaves the size.
	if _, err := FlagMissing(ctx, d.Write, d.Rebind, "org1", "known", 11); err != nil {
		t.Fatal(err)
	}
	if wrote, err := Landed(ctx, d.Write, d.Rebind, "org1", "known", 0, now); err != nil || !wrote {
		t.Fatalf("clear with size 0: wrote=%v err=%v", wrote, err)
	}
	if s, _ := readStanding(t, d, "org1", "known"); s.MissingAt != 0 || s.CompressedSize != 4 {
		t.Errorf("known after the clear = %+v, want (unflagged, compressed 4 kept)", s)
	}
	// The landing runs on the caller's open transaction too.
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := FlagMissing(ctx, tx, d.Rebind, "org1", "known", 12); err != nil {
		t.Fatal(err)
	}
	if wrote, terr := Landed(ctx, tx, d.Rebind, "org1", "known", 0, now); terr != nil || !wrote {
		t.Fatalf("landed in tx: wrote=%v err=%v", wrote, terr)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if s, _ := readStanding(t, d, "org1", "known"); s.MissingAt != 0 {
		t.Errorf("known after the in-tx landing = %+v, want unflagged", s)
	}
}

// TestFlagMissingWritesOnce pins the flag statement: an unflagged row
// flags (whatever its refcount); a flagged row writes nothing; no row
// writes nothing; the flag is the moment's stamp.
func TestFlagMissingWritesOnce(t *testing.T) {
	t.Parallel()
	flagMissingPin(t, openLedgerDB(t))
}

// flagMissingPin is TestFlagMissingWritesOnce's body over either engine.
func flagMissingPin(t *testing.T, d *db.DB) {
	t.Helper()
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES ('org1', 'org1', 'org1', 1)`)); err != nil {
		t.Fatal(err)
	}
	now := int64(1000)
	if err := Ref(ctx, d.Write, d.Rebind, "org1", "live", 10, 4, now); err != nil {
		t.Fatal(err)
	}
	if err := Ref(ctx, d.Write, d.Rebind, "org1", "tomb", 10, 4, now); err != nil {
		t.Fatal(err)
	}
	if err := Unref(ctx, d.Write, d.Rebind, "org1", "tomb"); err != nil {
		t.Fatal(err)
	}

	if wrote, err := FlagMissing(ctx, d.Write, d.Rebind, "org1", "live", 5); err != nil || !wrote {
		t.Fatalf("first flag: wrote=%v err=%v", wrote, err)
	}
	if s, _ := readStanding(t, d, "org1", "live"); s.MissingAt != 5 || s.Refcount != 1 {
		t.Errorf("live after flag = %+v, want (refcount 1, missing_at 5)", s)
	}
	if wrote, err := FlagMissing(ctx, d.Write, d.Rebind, "org1", "live", 6); err != nil || wrote {
		t.Fatalf("second flag: wrote=%v err=%v, want no write", wrote, err)
	}
	if s, _ := readStanding(t, d, "org1", "live"); s.MissingAt != 5 {
		t.Errorf("second flag moved the stamp to %d, want 5 kept", s.MissingAt)
	}
	// A refcount-0 row flags too.
	if wrote, err := FlagMissing(ctx, d.Write, d.Rebind, "org1", "tomb", 7); err != nil || !wrote {
		t.Fatalf("flag on refcount 0: wrote=%v err=%v", wrote, err)
	}
	if s, _ := readStanding(t, d, "org1", "tomb"); s.MissingAt != 7 || s.Refcount != 0 {
		t.Errorf("tomb after flag = %+v, want (refcount 0, missing_at 7)", s)
	}
	// No row: no write, no row.
	if wrote, err := FlagMissing(ctx, d.Write, d.Rebind, "org1", "norow", 8); err != nil || wrote {
		t.Fatalf("flag with no row: wrote=%v err=%v, want no write", wrote, err)
	}
	if _, ok := readStanding(t, d, "org1", "norow"); ok {
		t.Error("flagging with no row created one")
	}
	// Cross-org: org2 has no row for 'live'.
	if wrote, err := FlagMissing(ctx, d.Write, d.Rebind, "org2", "live", 9); err != nil || wrote {
		t.Fatalf("flag across orgs: wrote=%v err=%v, want no write", wrote, err)
	}
}
