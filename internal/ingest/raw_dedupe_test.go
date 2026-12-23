package ingest

// Blob-plane dedupe + registry-skip law tests (openspec
// fix-db-bloat-and-storage-view, add-storage-v3): attachment-class
// files referenced by a same-batch result stop doubling their bytes onto
// the raw plane AND stop mirroring themselves into upload_files — the
// blob plane's refcount plus the attachments table are the record.
// /files serving, legacy blob-keyed registry reads and cross-batch
// linking keep working, and everything that is NOT a same-batch-
// referenced attachment (unreferenced binaries, context files,
// unparsable results, late arrivals) keeps its raw copy AND registry
// row exactly as before.

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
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

// sha256Hex is the test-side content hash for deriving blob keys.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return fmt.Sprintf("%x", sum)
}

// TestAttachmentBytesSingleCopy is the size law: a referenced attachment
// file's bytes live ONCE (the blob plane), never twice (raw + blob) —
// and since add-storage-v3 its RECORD lives once too (no upload_files
// row: the attachments row + the blobs refcount are the tracking).
func TestAttachmentBytesSingleCopy(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	shot, err := os.ReadFile(filepath.Join("testdata", "allure2", "screenshot-1-attachment.png"))
	if err != nil {
		t.Fatalf("read screenshot fixture: %v", err)
	}
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#1", Files: fixtureFilesWithAttachment(t)})
	if aerr != nil {
		t.Fatalf("batch: %v", aerr)
	}

	// The screenshot attachment (referenced by the failed checkout result)
	// gets NO upload_files row — the registry-skip law. No raw object may
	// exist either: one copy of the bytes, one record of them.
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files WHERE filename = ?`), "screenshot-1-attachment.png").Scan(&n); err != nil {
		t.Fatalf("registry count: %v", err)
	}
	if n != 0 {
		t.Fatalf("referenced attachment has %d upload_files rows, want 0 (the blob plane + attachments table are the record)", n)
	}
	if _, gerr := s.st.Get(ctx, rawKey("proj", res.TestRunID, "screenshot-1-attachment.png", 1)); gerr == nil {
		t.Fatal("raw object for a referenced attachment must NOT exist (single-copy law)")
	}
	// The blob itself must exist at the content-addressed key, and the
	// attachments row must link it to the failed checkout result — this
	// pair IS the record now.
	attKey := blobKey(model.DefaultOrgID, sha256Hex(shot))
	if rc, gerr := s.st.Get(ctx, attKey); gerr != nil {
		t.Fatalf("blob copy must exist at %s: %v", attKey, gerr)
	} else {
		_ = rc.Close() // a read-side close of a store object the test only checked the presence of: no reader for its error (fix-lint-gosec, R-LG-2)
	}
	var attName string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT name FROM attachments WHERE testrun_id = ? AND hash = ?`),
		res.TestRunID, sha256Hex(shot)).Scan(&attName); err != nil {
		t.Fatalf("attachments row (the record): %v", err)
	}
	if attName != "screenshot" {
		t.Fatalf("attachments row name = %q, want the declared name %q", attName, "screenshot")
	}

	// The result JSONs keep their raw copies AND registry rows (they are
	// not attachment-class): re-parse and /files raw serving rely on them.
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
		_ = rc.Close() // a read-side close of a store object the test only checked the presence of: no reader for its error (fix-lint-gosec, R-LG-2)
	}

	// The unparsable file quarantines with its raw staging AND registry
	// row untouched (parse errors never classify as attachment-class).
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

// TestRegistrySkipClassification pins the writer's classification law
// end-to-end: ONLY same-batch-referenced attachment-class files skip the
// registry row. Context files (executor.json), globals, orphans and late
// arrivals keep theirs — a wrong classification would strand a report
// that can no longer re-parse.
func TestRegistrySkipClassification(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := fixtureFiles(t) // 2 result JSONs + bad-result.json (quarantine)
	exec, err := os.ReadFile(filepath.Join("testdata", "allure2", "executor.json"))
	if err != nil {
		t.Fatalf("read executor fixture: %v", err)
	}
	files = append(files,
		FileInput{Name: "executor.json", Content: exec}, // context file
		FileInput{Name: "orphan-attachment.png", Content: []byte("orphan bytes")},
		FileInput{Name: "screenshot-1-attachment.png", // referenced → skips
			Content: []byte("shot-bytes-v3")},
	)
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#cls", Files: files})
	if aerr != nil {
		t.Fatalf("batch: %v", aerr)
	}
	rows := func() map[string]string {
		t.Helper()
		out := map[string]string{}
		rows, qerr := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT filename, storage_key FROM upload_files WHERE testrun_id = ?`), res.TestRunID)
		if qerr != nil {
			t.Fatalf("registry scan: %v", qerr)
		}
		defer rows.Close()
		for rows.Next() {
			var fn, key string
			if err := rows.Scan(&fn, &key); err != nil {
				t.Fatal(err)
			}
			out[fn] = key
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return out
	}()
	for _, keep := range []string{
		"00-login-passed-result.json", // result JSON: re-parse
		"01-checkout-failed-result.json",
		"bad-result.json",       // parse error: quarantine flow
		"executor.json",         // context file
		"orphan-attachment.png", // orphan: no same-batch ref
	} {
		if _, ok := rows[keep]; !ok {
			t.Errorf("%s lost its upload_files row — only same-batch-referenced attachment-class files skip the registry", keep)
		}
	}
	if _, ok := rows["screenshot-1-attachment.png"]; ok {
		t.Error("same-batch-referenced attachment still has an upload_files row (registry-skip law broken)")
	}

	// Late arrival: the attachment arrives AFTER the result that declares
	// it (no results parsed in its batch → not same-batch-referenced): raw
	// copy + registry row, exactly as before — the cross-batch linker
	// reads THESE rows.
	late, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#cls", Live: true,
		Files: []FileInput{{Name: "late-log.txt", Content: []byte("late bytes")}}})
	if aerr != nil {
		t.Fatalf("late batch: %v", aerr)
	}
	_ = late
	var lateKey string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = 'late-log.txt'`),
		res.TestRunID).Scan(&lateKey); err != nil {
		t.Fatal("late arrival must keep its registry row")
	}
	if IsBlobKey(lateKey) {
		t.Fatalf("late arrival key = %q, must be raw", lateKey)
	}
}

// TestBlobPlaneReuploadIdempotent: re-sending the same batch (the
// network-retry / uncleaned-dir pattern) converges on the blob plane:
// result JSONs report noop against their registry rows, the attachment
// reports stored (no row to noop against — a fresh v1 each time), the
// blob dedupes, the attachments row does not duplicate and the blobs
// refcount does not inflate.
func TestBlobPlaneReuploadIdempotent(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	files := fixtureFilesWithAttachment(t)
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#re", Files: files}); aerr != nil {
		t.Fatalf("first upload: %v", aerr)
	}
	res2, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#re", Files: files})
	if aerr != nil {
		t.Fatalf("re-upload: %v", aerr)
	}
	if oc := outcomeForBatch(res2, "00-login-passed-result.json"); oc == nil || oc.Status != OutcomeNoop {
		t.Errorf("result JSON re-upload = %+v, want noop (registry row kept)", oc)
	}
	// The attachment has no registry row — the ATTACHMENTS plane is its
	// noop anchor (add-storage-v3): the probe sees the run's live ref for
	// this hash and the re-send reports noop exactly like registry-tracked
	// files.
	if oc := outcomeForBatch(res2, "screenshot-1-attachment.png"); oc == nil || oc.Status != OutcomeNoop {
		t.Errorf("blob-plane attachment re-upload = %+v, want noop (the attachments-plane anchor)", oc)
	}
	var attRows, refcount int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM attachments`)).Scan(&attRows); err != nil {
		t.Fatal(err)
	}
	// BOTH fixtures declare the screenshot (00-login and 01-checkout):
	// one row per declaring result — the re-upload must not add a third.
	if attRows != 2 {
		t.Fatalf("attachments rows after re-upload = %d, want 2 (deduped on (result, name, hash))", attRows)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COALESCE(MAX(refcount), 0) FROM blobs`)).Scan(&refcount); err != nil {
		t.Fatal(err)
	}
	if refcount != 2 {
		t.Fatalf("blob refcount after re-upload = %d, want 2 (one per live ref row; no re-upload increment)", refcount)
	}
	var regRows int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files`)).Scan(&regRows); err != nil {
		t.Fatal(err)
	}
	// 2 result JSONs + 1 quarantined file on the first attempt; the
	// re-upload adds one noop shadow per file that KEEPS rows (the
	// quarantined file's identical re-upload is a noop by the registry
	// compare) — the attachment never mints one.
	if regRows != 6 {
		t.Fatalf("upload_files rows after re-upload = %d, want 6 (3 stored + 3 noop shadows; the attachment never mints one)", regRows)
	}
}

// TestAttachmentRegistryReadServesBlob: the cross-batch linker reads an
// earlier batch's attachment bytes through the registry. Since the
// registry-skip, same-batch-referenced attachments have no row — their
// bytes resolve from the BLOB plane (the attachments row), while legacy
// blob-keyed registry rows (seeded by pre-v3 builds at the owner shape:
// ~43k of them) keep serving through the registry on upgrade.
func TestAttachmentRegistryReadServesBlob(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	shot := []byte("legacy-upgrade-shot")
	files := []FileInput{
		{Name: "00-login-passed-result.json", Content: loginResultWithAttachment(t)},
		{Name: "legacy-shot.png", Content: shot},
	}
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#2", Files: files})
	if aerr != nil {
		t.Fatalf("batch: %v", aerr)
	}
	var runID string
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id FROM testruns LIMIT 1`)).Scan(&runID); err != nil {
		t.Fatal(err)
	}
	_ = res
	// The v3 shape: no registry row for the same-batch-referenced
	// attachment; the blob plane holds the bytes and the attachments row
	// is the record. attachmentFromRegistry honestly reports a miss —
	// the registry no longer mirrors blob-plane files.
	if content, _, _, ok := s.attachmentFromRegistry(ctx, runID, "legacy-shot.png"); ok {
		t.Fatalf("registry read resolved %d bytes for a row-less blob-plane file; want miss", len(content))
	}
	attKey := blobKey(model.DefaultOrgID, sha256Hex(shot))
	if rc, gerr := s.st.Get(ctx, attKey); gerr != nil {
		t.Fatalf("blob copy must exist: %v", gerr)
	} else {
		_ = rc.Close() // a read-side close of a store object the test only checked the presence of: no reader for its error (fix-lint-gosec, R-LG-2)
	}

	// The upgrade path: a LEGACY blob-keyed row (pre-v3 build) still
	// serves through the registry — later batches linking by source name
	// resolve the bytes from the blob plane via the row's storage key.
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO upload_files (id, batch_id, testrun_id, project_id, filename, version,
			content_hash, size, storage_key, status, created_at)
		VALUES ('legacyrow', ?, ?, 'proj', 'legacy-shot.png', 1, ?, ?, ?, 'stored', 0)`),
		res.BatchID, runID, sha256Hex(shot), len(shot), attKey); err != nil {
		t.Fatalf("seed legacy row: %v", err)
	}
	content, hash, _, ok := s.attachmentFromRegistry(ctx, runID, "legacy-shot.png")
	if !ok {
		t.Fatal("registry read must resolve bytes through a legacy blob-keyed row")
	}
	if string(content) != string(shot) || hash != sha256Hex(shot) {
		t.Fatalf("registry read = %d bytes hash %s, want the legacy bytes", len(content), hash)
	}
}

// loginResultWithAttachment renders the login result fixture with its
// declared attachment source repointed (the raw-dedupe/classification
// fixture shape — the fixture already declares a screenshot source).
func loginResultWithAttachment(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "allure2", "00-login-passed-result.json"))
	if err != nil {
		t.Fatal(err)
	}
	out := strings.Replace(string(data),
		`"screenshot-1-attachment.png"`,
		`"legacy-shot.png"`, 1)
	if !strings.Contains(out, "legacy-shot.png") {
		t.Fatal("fixture re-point failed: the source swap found no anchor")
	}
	return []byte(out)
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
		_ = rc.Close() // a read-side close of a store object the test only checked the presence of: no reader for its error (fix-lint-gosec, R-LG-2)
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

// failOnceStorage fails the first BLOB-key Put with a transient error,
// then delegates — the transient blob-store failure the single-copy risk
// fix must surface as a batch error (never a silent loss). Raw-file puts
// pass: the failure is the blob plane's.
type failOnceStorage struct {
	storage.Storage
	failed bool
}

func (f *failOnceStorage) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	if !f.failed && IsBlobKey(key) {
		f.failed = true
		return storage.Object{}, errors.New("transient disk blip")
	}
	return f.Storage.Put(ctx, key, r)
}

// TestBlobStoreTransientFailureFailsBatch pins the risk fix: the blob
// plane is the ONLY copy for deduped attachment files, so a transient
// store failure MUST fail the batch — the client retries and the
// idempotent re-run heals (the ledger decides the write; the ref rows
// are ON CONFLICT DO NOTHING).
func TestBlobStoreTransientFailureFailsBatch(t *testing.T) {
	s := newBareServiceOver(t, func(st storage.Storage) storage.Storage {
		return &failOnceStorage{Storage: st}
	})
	ctx := context.Background()
	files := fixtureFilesWithAttachment(t)

	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#fail", Files: files}); aerr == nil {
		t.Fatal("transient blob-store failure must fail the batch (bytes would be lost silently)")
	}

	// The retry on healthy storage heals the same batch idempotently.
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "dedupe#fail", Files: files}); aerr != nil {
		t.Fatalf("retry batch: %v", aerr)
	}
	shot, rerr := os.ReadFile(filepath.Join("testdata", "allure2", "screenshot-1-attachment.png"))
	if rerr != nil {
		t.Fatal(rerr)
	}
	// The record after healing: NO registry row (registry-skip), the blob
	// at the content-addressed key, and the attachments row linking it.
	var n int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files WHERE filename = ?`), "screenshot-1-attachment.png").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("healed blob-plane attachment has %d registry rows, want 0", n)
	}
	attKey := blobKey(model.DefaultOrgID, sha256Hex(shot))
	if _, gerr := s.st.Get(ctx, attKey); gerr != nil {
		t.Fatalf("blob object after retry: %v", gerr)
	}
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM attachments WHERE hash = ?`), sha256Hex(shot)).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("attachments rows after retry = %d, want 2 (both declaring results linked)", n)
	}
}
