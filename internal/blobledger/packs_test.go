package blobledger

// packs_test.go — the ledger's pack pins (openspec add-ingest-batch-packs,
// design §9 P10, §7): a packed reference creates a `pack` row and never
// changes a `blob` row; the door's landing sets `blob` (M16 reds a Landed
// that does not); the reconcile re-creates `pack` for an all-packed hash
// (M17 reds a reconcile that inserts `blob`); a `pack` row with no
// reference is dropped like any unreferenced row; and the door's predicate
// trusts a blob row alone.

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/db"
)

const (
	p10PackRefA = "p/demo/l/run_01/packs/0123456789abcdef0123456789abcdef.tpk/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	p10HashA    = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	p10HashB    = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

func ledgerRow(t *testing.T, d *db.DB, hash string) (storedAs string, refcount int64, missingAt int64) {
	t.Helper()
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT stored_as, refcount, missing_at FROM blobs WHERE org_id = 'org1' AND hash = ?`), hash).
		Scan(&storedAs, &refcount, &missingAt); err != nil {
		t.Fatalf("ledger row %s: %v", hash[:8], err)
	}
	return storedAs, refcount, missingAt
}

// TestP10PackedReferenceCreatesPackRow: RefPacked creates the row as
// `pack` and increments it without ever changing a value; a blob row
// stays blob under a packed reference; the registry trusts a blob row
// alone; and a landing through the door sets `blob` (M16).
func TestP10PackedReferenceCreatesPackRow(t *testing.T) {
	d := openLedgerDB(t)
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES ('org1', 'org1', 'org1', 1)`)); err != nil {
		t.Fatal(err)
	}
	// A packed reference creates a pack row.
	if err := RefPacked(ctx, d.Write, d.Rebind, "org1", p10HashA, 10, 4, 1000); err != nil {
		t.Fatal(err)
	}
	if as, n, _ := ledgerRow(t, d, p10HashA); as != StoredAsPack || n != 1 {
		t.Fatalf("after RefPacked: stored_as %q refcount %d, want pack 1", as, n)
	}
	if err := RefPacked(ctx, d.Write, d.Rebind, "org1", p10HashA, 10, 4, 1001); err != nil {
		t.Fatal(err)
	}
	if as, n, _ := ledgerRow(t, d, p10HashA); as != StoredAsPack || n != 2 {
		t.Fatalf("after a second RefPacked: stored_as %q refcount %d, want pack 2", as, n)
	}
	// The registry does not trust a pack row: nothing stands at the blob key.
	standing, err := Registered(ctx, d.Read, d.Rebind, "org1", []string{p10HashA})
	if err != nil {
		t.Fatal(err)
	}
	if s, ok := standing[p10HashA]; !ok || s.StoredAs != StoredAsPack || s.Registered() {
		t.Fatalf("a pack row answers %+v %v: it must not be registered", s, ok)
	}
	// A blob row is created by Ref (the blob plane) and a packed reference
	// never changes it.
	if err := Ref(ctx, d.Write, d.Rebind, "org1", p10HashB, 20, 8, 1000); err != nil {
		t.Fatal(err)
	}
	if err := RefPacked(ctx, d.Write, d.Rebind, "org1", p10HashB, 20, 8, 1001); err != nil {
		t.Fatal(err)
	}
	if as, n, _ := ledgerRow(t, d, p10HashB); as != StoredAsBlob || n != 2 {
		t.Fatalf("a blob row under a packed reference: stored_as %q refcount %d, want blob 2 (a reference into a pack never changes an existing row)", as, n)
	}
	if standing, err = Registered(ctx, d.Read, d.Rebind, "org1", []string{p10HashB}); err != nil || !standing[p10HashB].Registered() {
		t.Fatalf("a blob row must be registered: %+v %v", standing[p10HashB], err)
	}
	// A landing through the door sets blob: the object now stands at the
	// key, and the row is registered from then on (M16: without it the
	// row would stay pack and every later blob-plane write would repeat).
	if wrote, err := Landed(ctx, d.Write, d.Rebind, "org1", p10HashA, 7, 2000); err != nil || !wrote {
		t.Fatalf("Landed on the pack row = wrote %v err %v, want a write", wrote, err)
	}
	if as, n, _ := ledgerRow(t, d, p10HashA); as != StoredAsBlob || n != 2 {
		t.Fatalf("after Landed: stored_as %q refcount %d, want blob 2 (M16)", as, n)
	}
	var compressed int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT compressed_size FROM blobs WHERE org_id = 'org1' AND hash = ?`), p10HashA).Scan(&compressed); err != nil || compressed != 7 {
		t.Fatalf("after Landed the stored size is %d (%v), want the blob object's 7", compressed, err)
	}
	if standing, err = Registered(ctx, d.Read, d.Rebind, "org1", []string{p10HashA}); err != nil || !standing[p10HashA].Registered() {
		t.Fatalf("after Landed the row must be registered: %+v %v", standing[p10HashA], err)
	}
	// A landing on a row that is already blob changes nothing.
	if wrote, err := Landed(ctx, d.Write, d.Rebind, "org1", p10HashA, 7, 2001); err != nil || wrote {
		t.Fatalf("Landed on a healthy blob row = wrote %v err %v, want no write", wrote, err)
	}
}

// seedArtifactRef writes one live run-artifact attachment row naming ref
// for hash: the referrer shape the reconcile reads (a test fixture; the
// ledger's single-owner gate exempts tests).
var seedRid int64

func seedArtifactRef(t *testing.T, d *db.DB, id, hash, ref string) {
	t.Helper()
	seedRid++
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(
		`INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, size, hash, ref, source, created_at)
		 VALUES (?, ?, 'org1', 'proj', 'run_01', 'attachment', ?, 10, ?, ?, 'ingested', 1)`),
		seedRid, id, id, hash, ref); err != nil {
		t.Fatalf("seed run_artifact %s: %v", id, err)
	}
}

// TestP10ReconcileRecreatesPackForAllPackedHash: a live hash whose every
// reference names a pack member, with no ledger row, is re-created by the
// reconcile as `pack`; a hash with one blob-shaped reference is `blob`
// (M17 reds a reconcile that writes blob for the all-packed hash); and a
// pack row nothing references is dropped like any unreferenced row.
func TestP10ReconcileRecreatesPackForAllPackedHash(t *testing.T) {
	d := openLedgerDB(t)
	ctx := context.Background()
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES ('org1', 'org1', 'org1', 1)`)); err != nil {
		t.Fatal(err)
	}
	seedArtifactRef(t, d, "ra_pack_a", p10HashA, p10PackRefA)
	seedArtifactRef(t, d, "ra_pack_b", p10HashA, p10PackRefA[:len(p10PackRefA)-64]+p10HashB)
	seedArtifactRef(t, d, "ra_blob_c", "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc", "org1/blobs/cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc")
	// A mix on one hash: one packed reference and one blob-shaped one.
	seedArtifactRef(t, d, "ra_mix_pack", "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",
		"p/demo/l/run_01/packs/fedcba9876543210fedcba9876543210.tpk/dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd")
	seedArtifactRef(t, d, "ra_mix_blob", "dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd",
		"org1/blobs/dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd")
	// A pack row nothing references: dropped by the reconcile.
	if err := RefPacked(ctx, d.Write, d.Rebind, "org1", "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee", 1, 0, 1000); err != nil {
		t.Fatal(err)
	}

	if _, _, err := Reconcile(ctx, d, nil); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	for hash, want := range map[string]string{
		p10HashA: StoredAsPack, // every live reference is pack-shaped
		"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc": StoredAsBlob,
		"dddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddddd": StoredAsBlob, // one blob-shaped reference is enough
	} {
		as, n, _ := ledgerRow(t, d, hash)
		if as != want || n < 1 {
			t.Errorf("%s re-created as %q (refcount %d), want %q (M17)", hash[:8], as, n, want)
		}
	}
	var left int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM blobs WHERE org_id = 'org1' AND hash = ?`), "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee").Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Fatalf("an unreferenced pack row survived the reconcile (%d rows): it is dropped as any unreferenced row is, with no object to delete", left)
	}
	// The re-created pack row is not trusted at the blob key.
	standing, err := Registered(ctx, d.Read, d.Rebind, "org1", []string{p10HashA})
	if err != nil || standing[p10HashA].Registered() {
		t.Fatalf("the re-created pack row must not be registered: %+v %v", standing[p10HashA], err)
	}
}
