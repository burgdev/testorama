package ingest

// busy_attachment_test.go — B5-04 (the Block 5 judgment's must): under 8
// parallel 2k uploads, SQLITE_BUSY leaked to clients as a 500 through the
// post-commit attachment lane (block-5-evidence §2.3, PROBE-FINDING 5-4),
// and background jobs failed BUSY. The two laws here:
//
//   - a busy-class error that survives bounded retry maps to 503 +
//     Retry-After (the honest, retryable shape), never an opaque 500;
//   - the attachment lane itself gets the same bounded busy-retry the
//     batch seam has (retryOnBusy) before any error surfaces.

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// TestInternalErrBusyMapsTo503: the busy class surfaces as 503 with a
// Retry-After hint — "database is locked" is a normal retryable state
// under write contention, not an internal error. (RED against the
// pre-fix opaque-500 mapping.)
func TestInternalErrBusyMapsTo503(t *testing.T) {
	d, foreign := busyRetryDBs(t)
	busyErr := captureBusy517(t, d.Read, foreign)
	s := newBareService(t)
	ae := s.internalErr(busyErr)
	if ae.Status != 503 {
		t.Fatalf("internalErr(busy) status = %d, want 503 (the honest retryable shape)", ae.Status)
	}
	if ae.Code != "storage-busy" {
		t.Fatalf("code = %q, want storage-busy", ae.Code)
	}
	if ae.RetryAfterSeconds <= 0 {
		t.Fatalf("RetryAfterSeconds = %d, want a positive hint", ae.RetryAfterSeconds)
	}
}

// TestAttachmentLaneRetriesBusyThrough: the post-commit attachment pass
// (storeAttachments — the exact surface that leaked the 8-parallel 500)
// restarts on busy-class failures instead of failing the batch: one
// transient BUSY, then convergence, and the upload answers 200.
func TestAttachmentLaneRetriesBusyThrough(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "busy.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	foreign, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "busy.db")+
		"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(2000)&_pragma=foreign_keys(ON)")
	if err != nil {
		t.Fatalf("foreign open: %v", err)
	}
	t.Cleanup(func() { _ = foreign.Close() })
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("storage: %v", err)
	}
	s := NewService(d, st, Options{AutoCreateProjects: true})

	busyErr := captureBusy517(t, d.Read, foreign)
	calls := 0
	storeAttachmentsFault = func() error {
		calls++
		if calls == 1 {
			return busyErr // the 8-parallel incident's shape: one BUSY
		}
		return nil
	}
	t.Cleanup(func() { storeAttachmentsFault = nil })

	res, aerr := s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{
		Project: "proj", ExternalRef: "att-busy#1", Live: true,
		Files: fixtureFilesWithAttachment(t),
	})
	if aerr != nil {
		t.Fatalf("IngestBatch with one transient attachment-lane BUSY = %d %s (%s) — the lane must retry, not 500",
			aerr.Status, aerr.Message, aerr.Code)
	}
	if calls < 2 {
		t.Fatalf("storeAttachments calls = %d, want ≥2 (one busy restart)", calls)
	}
	if res == nil || len(res.Files) == 0 {
		t.Fatal("empty batch result")
	}
}
