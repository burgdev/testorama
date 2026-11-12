package ops

// add-storage-v3 GC pin: attachment-class files whose bytes went to the
// blob plane have NO upload_files row — the blob plane's refcount plus the
// attachments table are the record. This exercises that world through the
// REAL ingest path (not hand-seeded rows): the retention ladder must keep
// the blob alive while the attachment ref lives, retire it by refcount
// when the attachment expires, and find NOTHING to purge on the raw plane
// for the row-less file (no orphan object, no stray registry row).

import (
	"context"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/ingest"
)

// TestGCV3BlobPlaneAttachmentNoRegistryRow: the full v3 arc — write-time
// invariants (no row, no raw object, blob + refcount are the record),
// young GC (nothing dies), aged GC (attachment tombstones → blob sweep
// reclaims the bytes by refcount; the row-less file leaves no residue).
func TestGCV3BlobPlaneAttachmentNoRegistryRow(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	ctx := context.Background()

	// Real ingest: one failed result declaring a screenshot, uploaded in
	// the SAME batch (the registry-skip classification).
	svc := ingest.NewService(e.d, e.store, ingest.Options{AutoCreateProjects: true})
	shot := []byte("v3-gc-screenshot-bytes")
	res, aerr := svc.IngestBatch(ctx, "", ingest.BatchRequest{
		Project: "p-v3", ExternalRef: "v3gc#1",
		Files: []ingest.FileInput{
			{Name: "v3res-result.json", Content: []byte(`{"uuid":"u1","name":"t","status":"failed","stage":"finished","start":1,"stop":2,` +
				`"attachments":[{"name":"shot","source":"shot.png","type":"image/png"}]}`)},
			{Name: "shot.png", Content: shot},
		},
	})
	if aerr != nil {
		t.Fatalf("ingest: %v", aerr)
	}
	hash := attachmentHash(t, shot)

	// Write-time invariants (the v3 law): no upload_files row and no raw
	// object for the attachment file; the blob + the attachments row +
	// refcount 1 are the record.
	if n := e.count(`SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND filename = 'shot.png'`, res.TestRunID); n != 0 {
		t.Fatalf("registry-skip broken: shot.png has %d upload_files rows, want 0", n)
	}
	if ok, _ := e.store.Exists(ctx, "p/p-v3/l/"+res.TestRunID+"/raw/shot.png"); ok {
		t.Fatal("raw object for a blob-plane attachment must not exist")
	}
	if !e.blobExists(hash) {
		t.Fatal("blob for the attachment must exist (the single copy)")
	}
	if n := e.count(`SELECT refcount FROM blobs WHERE hash = ?`, hash); n != 1 {
		t.Fatalf("blob refcount = %d, want 1 (one live attachments row)", n)
	}
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE testrun_id = ? AND hash = ?`, res.TestRunID, hash); n != 1 {
		t.Fatalf("attachments rows = %d, want 1", n)
	}

	// Young GC (now = write time): nothing dies — the ref keeps the blob.
	e.fakeNow = time.Now()
	s := e.runGC()
	if s.BlobsDeleted != 0 {
		t.Fatalf("young GC deleted %d blobs, want 0 (live ref)", s.BlobsDeleted)
	}
	if !e.blobExists(hash) {
		t.Fatal("young GC swept a referenced blob")
	}

	// Aged GC (fakeNow is 400d past the write — past attachments_days
	// 365 and raw.failed 180d): the attachment ref tombstones, the blob
	// sweep reclaims the bytes by refcount, and the row-less file leaves
	// NO residue on the raw plane (there was never an object or row).
	e.fakeNow = time.Now().Add(400 * 24 * time.Hour)
	s = e.runGC()
	if s.BlobsDeleted != 1 {
		t.Fatalf("aged GC deleted %d blobs, want 1 (refcount reached zero)", s.BlobsDeleted)
	}
	if e.blobExists(hash) {
		t.Fatal("blob survived its last ref's expiry")
	}
	if n := e.count(`SELECT COUNT(*) FROM blobs WHERE hash = ?`, hash); n != 0 {
		t.Fatal("blobs ledger row survived the zero-ref sweep")
	}
	if n := e.count(`SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND filename = 'shot.png'`, res.TestRunID); n != 0 {
		t.Fatal("a registry row materialized for the row-less attachment during GC")
	}
	// The result file (a row-KEEPER) followed its own raw ladder: the
	// failed result's raw is tombstoned past raw.failed — the registry
	// row and object die together, never leaking.
	if n := e.count(`SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND filename = 'res.json'`, res.TestRunID); n != 0 {
		t.Fatalf("result file's registry row survived its raw purge: %d rows left", n)
	}
	if ok, _ := e.store.Exists(ctx, "p/p-v3/l/"+res.TestRunID+"/raw/res.json"); ok {
		t.Fatal("result raw object survived its purge")
	}
}
