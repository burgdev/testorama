package ingest

// Blob-plane dedupe law tests (openspec fix-db-bloat-and-storage-view):
// attachment-class files referenced by a same-batch result stop doubling
// their bytes onto the raw plane — the registry row points at the
// content-addressed blob, /files serving and cross-batch registry reads
// keep working, and everything that is NOT a referenced attachment
// (unreferenced binaries, context files, unparsable results) keeps its
// raw copy exactly as before.

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// fixtureFilesWithAttachment loads the committed fixtures PLUS the
// screenshot bytes the failed result references — the same-batch
// attachment pattern the dedupe law exercises.
func fixtureFilesWithAttachment(t *testing.T) []FileInput {
	t.Helper()
	files := fixtureFiles(t)
	data, err := os.ReadFile(filepath.Join("testdata", "allure2", "screenshot-1-attachment.png"))
	if err != nil {
		t.Fatalf("read screenshot fixture: %v", err)
	}
	return append(files, FileInput{Name: "screenshot-1-attachment.png", Content: data})
}

// TestAttachmentBytesSingleCopy is the size law: a referenced attachment
// file's bytes live ONCE (the blob plane), never twice (raw + blob).
func TestAttachmentBytesSingleCopy(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#1", Files: fixtureFilesWithAttachment(t)})
	if aerr != nil {
		t.Fatalf("batch: %v", aerr)
	}

	// The screenshot attachment (referenced by the failed checkout result)
	// must carry a BLOB key in the registry, and no raw object may exist.
	var attKey string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE filename = ?`), "screenshot-1-attachment.png").
		Scan(&attKey)
	if err != nil {
		t.Fatalf("registry row: %v", err)
	}
	if !IsBlobKey(attKey) {
		t.Fatalf("referenced attachment storage_key = %q, want the blob key (raw copy skipped)", attKey)
	}
	if _, gerr := s.st.Get(ctx, rawKey("proj", res.TestRunID, "screenshot-1-attachment.png", 1)); gerr == nil {
		t.Fatal("raw object for a referenced attachment must NOT exist (single-copy law)")
	}
	// The blob itself must exist and match the registry key.
	if rc, gerr := s.st.Get(ctx, attKey); gerr != nil {
		t.Fatalf("blob copy must exist at the registry key: %v", gerr)
	} else {
		rc.Close()
	}

	// The result JSONs keep their raw copies (they are not
	// attachment-class): re-parse and /files raw serving rely on them.
	var resultKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE filename = ?`), "00-login-passed-result.json").
		Scan(&resultKey); err != nil {
		t.Fatalf("result registry row: %v", err)
	}
	if IsBlobKey(resultKey) {
		t.Fatalf("result JSON storage_key = %q, must keep the raw copy", resultKey)
	}
	if rc, gerr := s.st.Get(ctx, resultKey); gerr != nil {
		t.Fatalf("result raw copy must exist: %v", gerr)
	} else {
		rc.Close()
	}

	// The unparsable file quarantines with its raw staging untouched.
	var badKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE filename = ?`), "bad-result.json").
		Scan(&badKey); err != nil {
		t.Fatalf("bad registry row: %v", err)
	}
	if IsBlobKey(badKey) {
		t.Fatalf("parse-error file storage_key = %q, must keep raw (quarantine flow)", badKey)
	}
}

// TestAttachmentRegistryReadServesBlob: the cross-batch linker reads an
// earlier batch's attachment bytes through the registry — with the
// blob-keyed row it must resolve from the blob plane.
func TestAttachmentRegistryReadServesBlob(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	_, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#2", Files: fixtureFilesWithAttachment(t)})
	if aerr != nil {
		t.Fatalf("batch: %v", aerr)
	}
	var runID string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM testruns LIMIT 1`)).Scan(&runID); err != nil {
		t.Fatal(err)
	}
	content, hash, ok := s.attachmentFromRegistry(ctx, runID, "screenshot-1-attachment.png")
	if !ok {
		t.Fatal("registry read must resolve the attachment bytes")
	}
	if len(content) == 0 || hash == "" {
		t.Fatalf("registry read = %d bytes, hash %q", len(content), hash)
	}
	if key := blobKey(model.DefaultOrgID, hash); !IsBlobKey(key) {
		t.Fatal("sanity: derived key must be a blob key")
	}
}

// TestUnreferencedBinaryKeepsRaw: a binary nobody references is NOT
// blob-deduped — its bytes keep the raw copy (append-only upload surface
// unchanged for orphans and late arrivals).
func TestUnreferencedBinaryKeepsRaw(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := fixtureFilesWithAttachment(t)
	files = append(files, FileInput{Name: "orphan-attachment.png", Content: []byte("orphan bytes")})
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#3", Files: files})
	if aerr != nil {
		t.Fatalf("batch: %v", aerr)
	}
	_ = res
	var key string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE filename = ?`), "orphan-attachment.png").
		Scan(&key); err != nil {
		t.Fatal(err)
	}
	if IsBlobKey(key) {
		t.Fatalf("unreferenced binary storage_key = %q, must keep raw (no same-batch link)", key)
	}
	if rc, gerr := s.st.Get(ctx, key); gerr != nil {
		t.Fatalf("orphan raw copy must exist: %v", gerr)
	} else {
		rc.Close()
	}
}

// A crafted client filename containing "/blobs/" must not read as a blob
// key (purgeRaw would skip its delete forever).
func TestIsBlobKeyRejectsCraftedRawNames(t *testing.T) {
	h := strings.Repeat("a", 64)
	for _, k := range []string{
		rawKey("proj", "run", "x/blobs/"+h, 1),
		rawKey("proj", "run", "x/blobs/"+h, 2),
		"p/blobs/" + h,
		"org/blobs/" + h + "/more",
		"org/blobs/short",
		"org/blobs/" + strings.Repeat("A", 64),
	} {
		if IsBlobKey(k) {
			t.Errorf("IsBlobKey(%q) = true, want false", k)
		}
	}
	if !IsBlobKey("org1/blobs/" + h) {
		t.Error("real blob key rejected")
	}
}

// failOnceStorage fails the first PutIfAbsent with a transient error, then
// delegates — the transient blob-store failure the single-copy risk fix
// must surface as a batch error (never a silent loss).
type failOnceStorage struct {
	storage.Storage
	failed bool
}

func (f *failOnceStorage) PutIfAbsent(ctx context.Context, key string, r io.Reader) (storage.Object, bool, error) {
	if !f.failed {
		f.failed = true
		return storage.Object{}, false, errors.New("transient disk blip")
	}
	return f.Storage.PutIfAbsent(ctx, key, r)
}

// TestBlobStoreTransientFailureFailsBatch pins the risk fix: the blob
// plane is the ONLY copy for deduped attachment files, so a transient
// store failure MUST fail the batch — the client retries and the
// idempotent re-run heals (PutIfAbsent + ON CONFLICT DO NOTHING).
func TestBlobStoreTransientFailureFailsBatch(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := fixtureFilesWithAttachment(t)

	s.st = &failOnceStorage{Storage: s.st}
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#fail", Files: files}); aerr == nil {
		t.Fatal("transient blob-store failure must fail the batch (bytes would be lost silently)")
	}

	// The retry on healthy storage heals the same batch idempotently.
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#fail", Files: files}); aerr != nil {
		t.Fatalf("retry batch: %v", aerr)
	}
	var attKey string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE filename = ?`), "screenshot-1-attachment.png").Scan(&attKey)
	if err != nil || !IsBlobKey(attKey) {
		t.Fatalf("retry registry key = %q err=%v, want the blob key", attKey, err)
	}
	if _, gerr := s.st.Get(ctx, attKey); gerr != nil {
		t.Fatalf("blob object after retry: %v", gerr)
	}
}
