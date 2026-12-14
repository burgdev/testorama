// Put-path ledger maintenance (add-storage-quotas): storeAttachmentBlob
// must land the attachment ref and the blobs-ledger increment in ONE
// transaction — the increment fires only when a NEW ref row appears (the
// (result_id, name, hash) unique ref dedupes), so a re-put of the same ref
// never inflates refcount, while the same blob under a second project does.
package ingest

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

func ledgerRow(t *testing.T, s *Service, hash string) (size, compressed, refcount int64, ok bool) {
	t.Helper()
	err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT size, compressed_size, refcount FROM blobs WHERE hash = ?`), hash).
		Scan(&size, &compressed, &refcount)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, 0, 0, false
	}
	if err != nil {
		t.Fatalf("ledger read: %v", err)
	}
	return size, compressed, refcount, true
}

func countRows(t *testing.T, s *Service, q string, args ...any) int {
	t.Helper()
	var n int
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(q), args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", q, err)
	}
	return n
}

func TestStoreAttachmentBlobMaintainsLedger(t *testing.T) {
	s := newBareService(t)
	ctx := context.Background()
	now := int64(1730000000000)

	seed := func(project, testRun, result string) {
		t.Helper()
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
				t.Fatalf("seed %q: %v", q, err)
			}
		}
		exec(`INSERT INTO projects (id, name, description, created_at) VALUES (?, ?, '', ?)`, project, project, now)
		exec(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES (?, ?, 'l', 'finished', ?)`, testRun, project, now)
		exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
		      VALUES (?, ?, ?, 'full-name-hash', 'suite.x', 'x', ?)`, "c-"+result, project, "k-"+result, now)
		exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		      VALUES (abs(random()), ?, ?, ?, ?, 'f.json', 1, 'passed', ?)`, result, testRun, project, "c-"+result, now)
	}
	seed("p1", "L1", "r1")
	seed("p2", "L2", "r2")

	content := []byte("deterministic attachment payload for the ledger test")
	sum := sha256.Sum256(content)
	hash := hex.EncodeToString(sum[:])

	// New blob + new ref: ledger row appears with refcount 1.
	if err := s.storeAttachmentBlob(ctx, model.DefaultOrgID, "p1", "L1", content, hash, "log", "text/plain", "r1", "f.json", now); err != nil {
		t.Fatalf("store the first ref: %v", err)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM attachments`); n != 1 {
		t.Fatalf("attachment refs = %d, want 1", n)
	}
	size, compressed, rc, ok := ledgerRow(t, s, hash)
	if !ok || size != int64(len(content)) || rc != 1 {
		t.Fatalf("ledger = (size %d, refcount %d, ok %v), want (%d, 1, true)", size, rc, ok, len(content))
	}
	// fs backend, no compression wrapper in this world: stored size == raw.
	if compressed != int64(len(content)) {
		t.Errorf("compressed_size = %d, want %d (byte-identical through the raw fs backend)", compressed, len(content))
	}

	// Same (result, name, hash) ref again: the unique ref dedupes and the
	// refcount must NOT bump.
	if err := s.storeAttachmentBlob(ctx, model.DefaultOrgID, "p1", "L1", content, hash, "log", "text/plain", "r1", "f.json", now); err != nil {
		t.Fatalf("store the duplicate ref: %v", err)
	}
	if n := countRows(t, s, `SELECT COUNT(*) FROM attachments`); n != 1 {
		t.Fatalf("attachment refs after re-put = %d, want 1 (unique ref)", n)
	}
	if _, _, rc, _ := ledgerRow(t, s, hash); rc != 1 {
		t.Fatalf("refcount after duplicate ref = %d, want 1 (no new ref, no increment)", rc)
	}

	// Same blob under a second project: one blob on disk, refcount 2, and
	// the dedup-aware sums see it once globally / fully per project.
	if err := s.storeAttachmentBlob(ctx, model.DefaultOrgID, "p2", "L2", content, hash, "log", "text/plain", "r2", "f.json", now); err != nil {
		t.Fatalf("store the second project's ref: %v", err)
	}
	if _, _, rc, _ := ledgerRow(t, s, hash); rc != 2 {
		t.Fatalf("refcount after second project's ref = %d, want 2", rc)
	}
	var global int64
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM blobs WHERE refcount > 0`).Scan(&global); err != nil {
		t.Fatal(err)
	}
	if global != int64(len(content)) {
		t.Errorf("global sum = %d, want %d (dedup: counted once)", global, len(content))
	}
}
