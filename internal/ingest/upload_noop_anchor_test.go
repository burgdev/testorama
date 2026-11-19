// upload_noop_anchor_test.go — the noop-anchor invariant pin
// (openspec optimize-db-schema): every status='noop' registry row carries
// its ANCHOR row's version and storage key — for a same-filename
// idempotent re-upload the anchor is the filename's own latest stored row;
// for a cross-filename content dedupe (the same bytes landed under another
// name) it is the row that landed those bytes, found by content hash
// (landedVersionTx), so the anchor's FILENAME may differ. The law the
// reshaped consumers lean on (the artifact ownership probe reads non-noop
// rows only; the remote-import version ceiling reads non-noop rows only;
// ix_upload_files_latest was dropped as redundant): a noop row's
// (testrun_id, storage_key) is ALWAYS witnessed by a non-noop row of the
// same testrun, and its version never exceeds the non-noop ceiling of its
// lineage. This test seeds both noop shapes through the REAL batch path
// and asserts the anti-join is empty.
package ingest

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

func TestUploadNoopAnchorInvariant(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := parityFiles(t)

	res1, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "p", ExternalRef: "ci#42", Files: files})
	if aerr != nil {
		t.Fatalf("first upload: %d %s", aerr.Status, aerr.Message)
	}
	// Same bytes, DIFFERENT filenames → cross-filename dedupe noops.
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#42", Files: renamedFiles("cross/", files),
	}); aerr != nil {
		t.Fatalf("cross-name re-upload: %d %s", aerr.Status, aerr.Message)
	}
	// Same bytes, SAME filenames → idempotent noops.
	if _, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "p", ExternalRef: "ci#42", Files: files,
	}); aerr != nil {
		t.Fatalf("same-name re-upload: %d %s", aerr.Status, aerr.Message)
	}

	// The invariant, as one anti-join per run: no noop row may lack a
	// non-noop witness of the same testrun carrying its exact
	// (version, storage_key) pair.
	var orphans int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT COUNT(*) FROM upload_files n
		WHERE n.status = 'noop' AND NOT EXISTS (
			SELECT 1 FROM upload_files t
			WHERE t.status != 'noop' AND t.testrun_id = n.testrun_id
			  AND t.version = n.version AND t.storage_key = n.storage_key)`),
	).Scan(&orphans); err != nil {
		t.Fatal(err)
	}
	if orphans != 0 {
		t.Fatalf("noop-anchor invariant broken: %d noop row(s) without a non-noop (version, storage_key) twin in their testrun", orphans)
	}

	// And noop rows must EXIST in this fixture (a test that seeds nothing
	// pins nothing): both shapes landed above.
	var noops, crossNoops int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files WHERE status = 'noop' AND testrun_id = ?`), res1.TestRunID).Scan(&noops); err != nil {
		t.Fatal(err)
	}
	if noops < 2*len(files) {
		t.Fatalf("fixture seeded %d noop rows, want >= %d (both the cross-name and same-name passes)", noops, 2*len(files))
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT COUNT(*) FROM upload_files n WHERE n.status = 'noop' AND NOT EXISTS (
			SELECT 1 FROM upload_files t
			WHERE t.status != 'noop' AND t.testrun_id = n.testrun_id
			  AND t.filename = n.filename)`)).Scan(&crossNoops); err != nil {
		t.Fatal(err)
	}
	if crossNoops == 0 {
		t.Fatalf("fixture seeded no cross-filename noop (the anchor-filename-differs shape the invariant's wording covers)")
	}
}
