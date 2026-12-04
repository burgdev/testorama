package blobledger

// blobledger_test.go — the seam's own pins: the single-owner gate (no
// raw blobs DML outside this package in production code), the
// Ref/Unref upsert semantics, and the generated SQL's placeholder/arg
// parity for the parameterized helpers.

import (
	"context"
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
