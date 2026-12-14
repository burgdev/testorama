package ops

// purgeRaw × blob-keyed registry rows (openspec
// fix-db-bloat-and-storage-view): attachment files registered with their
// content-addressed blob key (the writer's single-copy dedupe) must lose
// their REGISTRY rows when raw retention expires, but their BLOB objects
// are never deleted here — the blob plane's refcount sweep owns those
// bytes (deleting them on the raw ladder would kill live blobs whose
// attachments TTL outlives the raw TTL).
import (
	"context"
	"testing"
)

func TestPurgeRawSparesBlobKeyedObjects(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 400}},
	})
	// A blob-keyed registry row: the shape the deduped writer produces for
	// a same-batch-referenced attachment. Its bytes live at the blob key,
	// referenced by a LIVE attachments row (the reason the row exists).
	blobKey := "org_00000000000000000000000001/blobs/" + repeatHex(32)
	if _, err := e.store.Put(context.Background(), blobKey, bytesReader(bytesOf(64))); err != nil {
		t.Fatalf("seed blob: %v", err)
	}
	// A young second run referencing the SAME hash: the dedupe case —
	// the blob must outlive the old run's raw purge because a live
	// referrer keeps it marked (the blob plane's refcount semantics).
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
		VALUES ('L2', 'p1', 'l2', 'finished', 'explicit', ?, ?)`, e.ago(2), e.ago(3))
	e.exec(`INSERT INTO test_results (rid, id, project_id, testrun_id, case_id, filename, seq, status,
		name, full_name, created_at) VALUES (99, 'r2', 'p1', 'L2', 'c1', 'res2.json', 1, 'passed', 'y', 'y', ?)`, e.ago(2))
	e.exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size,
		hash, ref, stored_at) VALUES (2, 'att1', 'p1', 'L2', 'r2', 'shot', 'image/png', 64, ?, ?, ?)`,
		repeatHex(32), blobKey, e.ago(1))
	e.exec(`INSERT INTO upload_files (id, project_id, batch_id, testrun_id, filename, version,
		content_hash, size, storage_key, status, detail, created_at)
		VALUES ('uf2', 'p1', 'b1', 'L1', 'shot-1.png', 1, ?, 64, ?, 'stored', '', ?)`,
		repeatHex(32), blobKey, e.ago(400))
	if _, err := e.store.Get(context.Background(), blobKey); err != nil {
		t.Fatalf("blob object must exist pre-sweep: %v", err)
	}

	s := e.runGC()
	if s.Errors != 0 {
		t.Fatalf("sweep errors: %+v", s)
	}
	// Registry rows for the file die with the run's raw (both keys).
	if n := e.count(`SELECT COUNT(*) FROM upload_files WHERE filename = 'shot-1.png'`); n != 0 {
		t.Fatalf("blob-keyed registry row must die with the run's raw: left %d", n)
	}
	// The BLOB object must survive: purgeRaw spares it AND the blob sweep
	// marks it live (its attachments row references the hash).
	if _, err := e.store.Get(context.Background(), blobKey); err != nil {
		t.Fatalf("blob-keyed object must NOT be deleted by purgeRaw (refcount owns it): %v", err)
	}
	// The raw-keyed file (seeded by seedSpec) still purges its object —
	// the skip is scoped to blob keys only.
	if _, err := e.store.Get(context.Background(), "p/p1/l/L1/raw/res.json-v1"); err == nil {
		t.Fatal("raw-keyed object must still be deleted by purgeRaw")
	}
}

// repeatHex builds a deterministic 64-char hex string (a sha256 shape).
func repeatHex(n int) string {
	out := make([]byte, 0, n*2)
	const hexd = "0123456789abcdef"
	for i := 0; len(out) < n*2; i++ {
		out = append(out, hexd[i%16])
	}
	return string(out)
}
