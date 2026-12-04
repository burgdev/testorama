package ingest

// resume_attachment_test.go — fix-chunk-resume-attachments (the
// chunking review's should: resume re-sends attachment bytes). The
// landed-hash probe answered only upload_files hashes, but a
// same-batch attachment keeps NO upload_files row (add-storage-v3's
// registry skip): on a chunked-upload resume the CLI skipped the
// landed results and re-POSTed their attachment files — lone, without
// a same-batch result, they took the raw-Put path and minted the raw
// upload_files mirror rows the blob plane was built to avoid.
//
// The laws pinned here:
//
//   - the probe answers a blob-plane-landed attachment hash (the
//     attachments plane is the record), tombstoned refs excepted;
//   - a LONE re-send of bytes the run already links is a blob-plane
//     noop: no raw copy, no mirror row, the heal path stays reachable;
//   - orphans (never-linked bytes) keep the raw path exactly as before.

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// blobPlaneLanded seeds one run with a result + its attachment (the
// chunk-one shape: same-batch declared ref → blob plane, no registry
// row) and returns the service, the run id and the attachment's
// content hash.
func blobPlaneLanded(t *testing.T, ref string) (*Service, string, string) {
	t.Helper()
	s := newBareService(t)
	shot, err := os.ReadFile(filepath.Join("testdata", "allure2", "screenshot-1-attachment.png"))
	if err != nil {
		t.Fatalf("read screenshot fixture: %v", err)
	}
	res, aerr := s.IngestBatch(context.Background(), "", BatchRequest{
		Project: "proj", ExternalRef: ref, Files: fixtureFilesWithAttachment(t),
	})
	if aerr != nil {
		t.Fatalf("seed batch: %v", aerr)
	}
	return s, res.TestRunID, sha256Hex(shot)
}

// TestLandedHashesAnswersBlobPlaneAttachments is the resume seam's
// red: a committed chunk's attachment landed on the blob plane (live
// attachments row, no upload_files row) — the probe MUST answer its
// hash so a resuming uploader skips the file instead of re-POSTing
// its bytes. Tombstoned refs must NOT answer (their bytes may be
// GC'd; a re-send is a legitimate re-store).
func TestLandedHashesAnswersBlobPlaneAttachments(t *testing.T) {
	s, runID, attHash := blobPlaneLanded(t, "resume#probe")
	ctx := context.Background()

	// Sanity: the attachment truly is a blob-plane landing (no registry
	// row — this is the gap the review found).
	var regRows int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND filename = 'screenshot-1-attachment.png'`),
		runID).Scan(&regRows); err != nil {
		t.Fatal(err)
	}
	if regRows != 0 {
		t.Fatalf("fixture: attachment has %d registry rows, want 0 (blob plane)", regRows)
	}

	landed, aerr := s.LandedHashes(ctx, "", "proj", runID, []string{attHash})
	if aerr != nil {
		t.Fatalf("LandedHashes: %v", aerr)
	}
	if len(landed) != 1 || landed[0] != attHash {
		t.Fatalf("probe must answer the blob-plane-landed attachment hash %s (the attachments plane is its record), got %v — a resuming uploader re-POSTs these bytes", attHash, landed)
	}

	// Tombstone every live ref (retention delete): the hash stops
	// answering — the bytes may be gone, a re-send is legitimate.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ?`), runID); err != nil {
		t.Fatalf("tombstone: %v", err)
	}
	landed, aerr = s.LandedHashes(ctx, "", "proj", runID, []string{attHash})
	if aerr != nil {
		t.Fatalf("LandedHashes (tombstoned): %v", aerr)
	}
	for _, h := range landed {
		if h == attHash {
			t.Fatal("tombstoned attachment bytes must not answer the probe (a re-send is a legitimate re-store)")
		}
	}
}

// TestLoneAttachmentResendIsBlobPlaneNoop is the stale-client red:
// after chunk one committed (result + attachment), a resume that did
// NOT get the probe answer re-sends the attachment ALONE. The lone
// bytes are already linked in the run — the raw-Put path and its
// upload_files mirror row are exactly what add-storage-v3 exists to
// avoid: the re-send must be a blob-plane noop. The heal stays
// reachable: a pending declared ref (a second result that landed in
// chunk one WITHOUT its attachment, whose ref is still unlinked)
// links from the re-sent bytes.
func TestLoneAttachmentResendIsBlobPlaneNoop(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	shot, err := os.ReadFile(filepath.Join("testdata", "allure2", "screenshot-1-attachment.png"))
	if err != nil {
		t.Fatalf("read screenshot fixture: %v", err)
	}

	// Chunk one: result + attachment (blob plane).
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "proj", ExternalRef: "resume#lone", Files: fixtureFilesWithAttachment(t),
	})
	if aerr != nil {
		t.Fatalf("seed batch: %v", aerr)
	}
	runID := res.TestRunID

	// The resume re-send: ONLY the attachment file (chunk one's result
	// landed and was skipped by the probe).
	res2, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "proj", ExternalRef: "resume#lone", Live: true,
		Files: []FileInput{{Name: "screenshot-1-attachment.png", Content: shot}},
	})
	if aerr != nil {
		t.Fatalf("lone re-send: %v", aerr)
	}
	if oc := outcomeForBatch(res2, "screenshot-1-attachment.png"); oc == nil || oc.Status != OutcomeNoop {
		t.Errorf("lone re-send of linked bytes = %+v, want noop (the attachments-plane anchor, no registry row to noop against)", oc)
	}
	var mirror int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND filename = 'screenshot-1-attachment.png'`),
		runID).Scan(&mirror); err != nil {
		t.Fatal(err)
	}
	if mirror != 0 {
		t.Errorf("lone re-send minted %d upload_files mirror rows, want 0 (the blob plane + attachments table are the record)", mirror)
	}
	// The raw copy must not exist either: one copy of the bytes.
	if rc, gerr := s.st.Get(ctx, rawKey("proj", runID, "screenshot-1-attachment.png", 1)); gerr == nil {
		_ = rc.Close() // a read-side close of a store object the test only checked the presence of: no reader for its error (fix-lint-gosec, R-LG-2)
		t.Error("lone re-send wrote a raw object (single-copy law broken)")
	}

	// The heal: a result that landed WITHOUT its attachment (an
	// unlinked declared ref) links from a lone re-send of the bytes.
	// Seed that shape: a batch with a result declaring a DIFFERENT
	// attachment source that never arrived.
	pending := `{"historyId":"pending-1","name":"pending","fullName":"Suite.pending","status":"failed","start":1000,"stop":1500,"attachments":[{"name":"shot","source":"pending-shot.png","type":"image/png"}]}`
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "proj", ExternalRef: "resume#lone", Live: true,
		Files: []FileInput{{Name: "pending-result.json", Content: []byte(pending)}},
	}); aerr != nil {
		t.Fatalf("pending-ref batch: %v", aerr)
	}
	// ...and then the attachment bytes arrive under the declared source
	// name, linked to nothing yet (fresh bytes → not the guard's path),
	// proving the late-arrival lane still works for never-linked bytes.
	fresh := append([]byte(nil), shot...)
	fresh = append(fresh, []byte("-fresh")...)
	res3, aerr := s.IngestBatch(ctx, "", BatchRequest{
		Project: "proj", ExternalRef: "resume#lone", Live: true,
		Files: []FileInput{{Name: "pending-shot.png", Content: fresh}},
	})
	if aerr != nil {
		t.Fatalf("late-arrival batch: %v", aerr)
	}
	if oc := outcomeForBatch(res3, "pending-shot.png"); oc == nil || oc.Status != OutcomeStored {
		t.Errorf("never-linked late arrival = %+v, want stored (raw path kept for orphans)", oc)
	}
	var linked int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM attachments a JOIN test_results r ON r.id = a.result_id
		 WHERE r.testrun_id = ? AND a.hash = ?`), runID, sha256Hex(fresh)).Scan(&linked); err != nil {
		t.Fatal(err)
	}
	if linked != 1 {
		t.Errorf("late-arrival link rows = %d, want 1 (the heal path)", linked)
	}
}
