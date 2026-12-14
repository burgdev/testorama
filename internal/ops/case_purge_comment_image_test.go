// The commented-image purge lifecycle (openspec fix-case-view task 4b):
// a test case carrying a comment with an image attachment is DELETED
// (hide + purge intent); the retention ladder expires its results, the
// case row hard-deletes past the grace window, and the CASCADE takes
// the comment and its attachment refs with it. The blob ledger
// reconcile then drops the unreferenced ledger row and the GC sweep
// reaps the bytes from the store — the lifecycle holds via the cascade
// + ledger, nothing ad hoc (the proposal's storage principle).
package ops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

func TestCasePurgeReapsCommentedImage(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)

	// one run + one result on case c1 (seed's deterministic ids)
	_, rids := e.seed(seedSpec{testRunAgeDays: 10, results: []struct {
		file   string
		status string
		age    int
	}{{"f1.json", "passed", 10}}})
	rid := rids["f1.json"]

	// a comment on the case carrying an IMAGE attachment through the
	// blob plane: bytes in the store, the ledger row via blobledger.Ref
	content := []byte("PNGDATA-fixture-bytes")
	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])
	if _, _, err := e.store.PutIfAbsent(context.Background(), storage.BlobKey(model.DefaultOrgID, hash), bytesReader(content)); err != nil {
		t.Fatalf("store blob: %v", err)
	}
	e.exec(`INSERT INTO case_comments (id, org_id, project_id, case_id, author, author_name, body, created_at)
		VALUES ('cc1', ?, 'p1', 'c1', 'u1', 'U One', '![shot](attachment:shot.png)', 1)`, model.DefaultOrgID)
	e.exec(`INSERT INTO case_comment_attachments (comment_id, org_id, name, mime, size, hash, ref)
		VALUES ('cc1', ?, 'shot.png', 'image/png', ?, ?, ?)`,
		model.DefaultOrgID, len(content), hash, storage.BlobKey(model.DefaultOrgID, hash))
	e.exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
		VALUES (?, ?, ?, 0, 1, 1)`, model.DefaultOrgID, hash, len(content))

	// the blob is live and counted
	if !e.blobExists(hash) {
		t.Fatal("blob missing before purge")
	}
	if n := e.countWhere(`SELECT refcount FROM blobs WHERE hash = ?`, hash); n != 1 {
		t.Fatalf("refcount before purge: %d", n)
	}

	// DELETE = hide + purge intent on the case AND its carrier run+result
	e.hideMarked("test_results", rid, 10)
	e.hideMarked("testruns", "L1", 10)
	e.hideMarked("test_cases", "c1", 10)

	// GC pass 1: the results die (past grace), the run cascades, the
	// CASE row hard-deletes once no results remain — the cascade takes
	// the comment + its attachment refs. The same run's sweep already
	// sees the ref gone: the blob is unmarked and reaped, and the
	// reconcile (which the quota/GC jobs pair with the sweep) drops the
	// now-unreferenced ledger row.
	s := e.runGC()
	if s.CasesDeleted != 1 {
		t.Fatalf("case not purged: %+v", s)
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM case_comments WHERE case_id = 'c1'`); n != 0 {
		t.Fatal("comment survived the case purge (cascade broken)")
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM case_comment_attachments WHERE comment_id = 'cc1'`); n != 0 {
		t.Fatal("attachment ref survived the case purge (cascade broken)")
	}
	if _, _, err := ReconcileLedger(context.Background(), e.d, nil); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM blobs WHERE hash = ?`, hash); n != 0 {
		t.Fatal("ledger row survived reconcile after the last ref died")
	}
	s2 := e.runGC()
	if s2.Errors != 0 {
		t.Fatalf("second gc errored: %+v", s2)
	}
	if e.blobExists(hash) {
		t.Fatal("the commented image's bytes survived the purge sweep (not reaped)")
	}

	// the SECOND pass is a no-op: the lifecycle is converged, stable
	s3 := e.runGC()
	if s3.BlobsDeleted != 0 || s3.CasesDeleted != 0 {
		t.Fatalf("post-purge world not stable: %+v", s3)
	}
}
