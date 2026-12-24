package reports_test

// registry_test.go — the report's pins under the ledger-aware door (openspec
// fix-storage-trust-registered-blobs, design §8): P7 (synthesis makes no
// storage call), P8 (the truth table, all five rows), P9 (the memo follows
// the flag) and P10's reports-level legs (the live read through the
// server's store flags once; a tampered object flags at EOF; a frame the
// decoder rejects flags; a read stopped early flags nothing).

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
)

// countingStore counts every storage method (P7: none may run).
type countingStore struct {
	storage.Storage
	calls atomic.Int64
}

func (c *countingStore) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	c.calls.Add(1)
	return c.Storage.Put(ctx, key, r)
}
func (c *countingStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	c.calls.Add(1)
	return c.Storage.Get(ctx, key)
}
func (c *countingStore) Exists(ctx context.Context, key string) (bool, error) {
	c.calls.Add(1)
	return c.Storage.Exists(ctx, key)
}
func (c *countingStore) Delete(ctx context.Context, key string) error {
	c.calls.Add(1)
	return c.Storage.Delete(ctx, key)
}
func (c *countingStore) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	c.calls.Add(1)
	return c.Storage.List(ctx, prefix)
}
func (c *countingStore) Unwrap() storage.Storage { return c.Storage }

// oneAttachment returns the run's single attachment row (the fixture's
// screenshot, linked to both results).
func oneAttachment(t *testing.T, snap *reports.Snapshot) (reports.AttachmentRow, string) {
	t.Helper()
	for i := range snap.Results {
		for _, a := range snap.Results[i].Attachments {
			return a, snap.Results[i].ID
		}
	}
	t.Fatal("fixture attachment not found")
	return reports.AttachmentRow{}, ""
}

// execSQL runs one fixture statement on the write pool.
func execSQL(t *testing.T, e *rEnv, q string, args ...any) {
	t.Helper()
	if _, err := e.db.Write.ExecContext(context.Background(), e.db.Rebind(q), args...); err != nil {
		t.Fatalf("fixture %q: %v", q, err)
	}
}

func ledgerFlags(t *testing.T, e *rEnv, hash string) (refcount, missingAt int64, ok bool) {
	t.Helper()
	err := e.db.Read.QueryRowContext(context.Background(), e.db.Rebind(
		`SELECT refcount, missing_at FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, hash).
		Scan(&refcount, &missingAt)
	if err == sql.ErrNoRows {
		return 0, 0, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return refcount, missingAt, true
}

// blobPath is the fs store's sharded on-disk path of a blob ref.
func blobPath(e *rEnv, ref string) string {
	orgID, hash, _ := storage.BlobKeyParts(ref)
	return filepath.Join(e.st.Root(), orgID, "blobs", hash[:2], hash)
}

// TestP7SynthesisMakesNoStorageCall: a fresh build and a memoized fetch
// over a run with attachments issue ZERO storage calls of any kind.
func TestP7SynthesisMakesNoStorageCall(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("p7", "run-1", "main", false)
	cs := &countingStore{Storage: e.st}
	syn := reports.NewSynthesizer(e.db, cs)
	snap, err := syn.Build(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := oneAttachment(t, snap)
	if a.Missing || snap.Partial() {
		t.Fatalf("a healthy attachment reads missing: %+v partial=%v", a, snap.Partial())
	}
	if n := len(snap.Results[0].Attachments) + len(snap.Results[1].Attachments); n < 1 {
		t.Fatalf("the fixture carries %d attachment links", n)
	}
	// Memoized, then a fresh synthesizer: still nothing.
	for i := 0; i < 3; i++ {
		if _, err := syn.SnapshotFor(e.ctx, "", testRun); err != nil {
			t.Fatal(err)
		}
	}
	syn2 := reports.NewSynthesizer(e.db, cs)
	if _, err := syn2.Build(e.ctx, "", testRun); err != nil {
		t.Fatal(err)
	}
	if got := cs.calls.Load(); got != 0 {
		t.Fatalf("synthesis issued %d storage calls, want 0", got)
	}
}

// TestP8TruthTable: Missing follows the ledger, all five rows of design
// §6's table; Partial() is true on a missed row and only then.
func TestP8TruthTable(t *testing.T) {
	t.Parallel()
	truthTablePin(t, newReportEnv(t))
}

// TestP8TruthTablePostgres is P8's Postgres leg: the attachments query's
// left join on the ledger (the truth table) through the real query
// builder on a disposable Postgres (the code review's D1: a hand-written
// statement that reaches both engines gets a test on each).
func TestP8TruthTablePostgres(t *testing.T) {
	truthTablePin(t, newPGReportEnv(t))
}

// truthTablePin is P8's body over either engine.
func truthTablePin(t *testing.T, e *rEnv) {
	t.Helper()
	testRun := e.seed("p8", "run-1", "main", false)
	snap := e.build(testRun)
	a, _ := oneAttachment(t, snap)
	hash := a.Hash

	missed := func() bool {
		s := e.build(testRun)
		for i := range s.Results {
			for _, att := range s.Results[i].Attachments {
				if att.Hash == hash {
					return att.Missing
				}
			}
		}
		t.Fatal("attachment row vanished")
		return false
	}
	// Row 2: live, unflagged → not missed.
	if missed() {
		t.Fatal("a live attachment with an unflagged row reads missed")
	}
	// Row 1: live, flagged → missed (and partial).
	if wrote, err := blobledger.FlagMissing(context.Background(), e.db.Write, e.db.Rebind, model.DefaultOrgID, hash, 11); err != nil || !wrote {
		t.Fatalf("flag: wrote=%v err=%v", wrote, err)
	}
	if !missed() {
		t.Fatal("a live attachment whose row is flagged must read missed")
	}
	if s := e.build(testRun); !s.Partial() || reports.StatusOf(s).SynthesisOK != "partial" {
		t.Fatalf("a missed row must make the snapshot partial: %+v", s)
	}
	if _, err := blobledger.Landed(context.Background(), e.db.Write, e.db.Rebind, model.DefaultOrgID, hash, 0, 12); err != nil {
		t.Fatal(err)
	}
	if missed() {
		t.Fatal("a cleared flag still reads missed")
	}
	// Row 4: tombstoned, its row standing → not missed (the bytes are
	// alive: kept by another ref or awaiting the sweep).
	execSQL(t, e, `UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ? AND hash = ?`, testRun, hash)
	if missed() {
		t.Fatal("a tombstoned reference whose row stands must not read missed")
	}
	// Row 3: tombstoned, its row dropped (the sweep dropped it with the
	// object) → missed.
	execSQL(t, e, `DELETE FROM blobs WHERE org_id = ? AND hash = ?`, model.DefaultOrgID, hash)
	if !missed() {
		t.Fatal("a tombstoned reference whose row was dropped must read missed")
	}
	// Row 5: tombstoned, flagged → missed.
	execSQL(t, e, `INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at, missing_at) VALUES (?, ?, 1, 1, 0, 1, 13)`, model.DefaultOrgID, hash)
	if !missed() {
		t.Fatal("a tombstoned reference whose row is flagged must read missed")
	}
	// Back to row 4's shape, with the flag cleared: not missed again.
	execSQL(t, e, `UPDATE blobs SET missing_at = 0 WHERE org_id = ? AND hash = ?`, model.DefaultOrgID, hash)
	if missed() {
		t.Fatal("a tombstoned reference with a standing, unflagged row must not read missed")
	}
}

// TestP9MemoFollowsTheFlag: a flag set after a cached build moves the
// stamp and the next SnapshotFor rebuilds missed; a clear moves it back.
func TestP9MemoFollowsTheFlag(t *testing.T) {
	t.Parallel()
	memoFollowsFlagPin(t, newReportEnv(t))
}

// TestP9MemoFollowsTheFlagPostgres is P9's Postgres leg: attStamp's two
// statements (the partial-index probe and the flagged-set join) through
// the real query builder on a disposable Postgres.
func TestP9MemoFollowsTheFlagPostgres(t *testing.T) {
	memoFollowsFlagPin(t, newPGReportEnv(t))
}

// memoFollowsFlagPin is P9's body over either engine.
func memoFollowsFlagPin(t *testing.T, e *rEnv) {
	t.Helper()
	testRun := e.seed("p9", "run-1", "main", false)
	syn := reports.NewSynthesizer(e.db, e.st)
	snap1, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := oneAttachment(t, snap1)
	// The memo holds: the same stamp answers the cached snapshot.
	snap1b, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil || snap1b.ETag() != snap1.ETag() {
		t.Fatalf("an unchanged run moved its stamp: %v", err)
	}
	if _, err := blobledger.FlagMissing(context.Background(), e.db.Write, e.db.Rebind, model.DefaultOrgID, a.Hash, 21); err != nil {
		t.Fatal(err)
	}
	snap2, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if snap2.ETag() == snap1.ETag() {
		t.Fatal("a flag set after a cached build did not move the stamp")
	}
	if !snapshotMisses(snap2, a.Hash) || !snap2.Partial() {
		t.Fatal("the rebuilt snapshot does not report the flagged attachment missed")
	}
	// The same memoized state is stable while the flag stands.
	snap2b, _ := syn.SnapshotFor(e.ctx, "", testRun)
	if snap2b.ETag() != snap2.ETag() {
		t.Fatal("an unchanged flag moved the stamp")
	}
	// A clear moves it back, and the attachment is present again.
	if _, err := blobledger.Landed(context.Background(), e.db.Write, e.db.Rebind, model.DefaultOrgID, a.Hash, 0, 22); err != nil {
		t.Fatal(err)
	}
	snap3, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if snap3.ETag() == snap2.ETag() || snapshotMisses(snap3, a.Hash) || snap3.Partial() {
		t.Fatalf("a cleared flag did not move the stamp back to a present attachment (etag %s vs %s)", snap3.ETag(), snap2.ETag())
	}
}

func snapshotMisses(snap *reports.Snapshot, hash string) bool {
	for i := range snap.Results {
		for _, att := range snap.Results[i].Attachments {
			if att.Hash == hash {
				return att.Missing
			}
		}
	}
	return false
}

// TestP10LiveReadFlagsOnceAndTheNextBuildMisses: AttachmentLive on a
// registered-but-absent blob, through the server's store (the verifying
// reader), answers not-streamed and flags the row ONCE (a second read
// writes nothing); the next build misses it; a tampered object flags at
// EOF while a read stopped early flags nothing; a frame the store's
// decoder rejects flags at the open.
func TestP10LiveReadFlagsOnceAndTheNextBuildMisses(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("p10", "run-1", "main", false)
	snap := e.build(testRun)
	a, _ := oneAttachment(t, snap)
	live := reports.NewSynthesizer(e.db, blobstore.NewReader(e.st, e.db))

	// A read stopped before the end flags nothing (the bytes are intact).
	rc, row, err := live.AttachmentLive(e.ctx, testRun, a.Hash)
	if err != nil || row == nil {
		t.Fatalf("a present attachment must stream: %v", err)
	}
	if _, err := rc.Read(make([]byte, 4)); err != nil {
		t.Fatal(err)
	}
	_ = rc.Close()
	if _, missingAt, _ := ledgerFlags(t, e, a.Hash); missingAt != 0 {
		t.Fatalf("a short read flagged the row (missing_at=%d)", missingAt)
	}

	// The object is gone behind the ledger's back: the first read answers
	// not-streamed and flags; a second read writes nothing (the stamp
	// stays at the hand-set value); the next build misses.
	if err := os.Remove(blobPath(e, a.Ref)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := live.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a removed attachment answered %v, want storage.ErrNotFound whole", err)
	}
	if _, missingAt, ok := ledgerFlags(t, e, a.Hash); !ok || missingAt == 0 {
		t.Fatalf("the not-found read did not flag the row (ok=%v missing_at=%d)", ok, missingAt)
	}
	execSQL(t, e, `UPDATE blobs SET missing_at = 5 WHERE org_id = ? AND hash = ?`, model.DefaultOrgID, a.Hash)
	if _, _, err := live.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a removed attachment answered %v on the second read, want storage.ErrNotFound whole", err)
	}
	if _, missingAt, _ := ledgerFlags(t, e, a.Hash); missingAt != 5 {
		t.Fatalf("the second miss wrote again (missing_at=%d, want the standing 5)", missingAt)
	}
	if s := e.build(testRun); !s.Partial() || !snapshotMisses(s, a.Hash) {
		t.Fatal("the build after the flagging read must report the attachment missed")
	}

	// A tampered object: it streams (the store opens it), and read to its
	// end the hash verdict flags the row.
	if _, err := blobledger.Landed(context.Background(), e.db.Write, e.db.Rebind, model.DefaultOrgID, a.Hash, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blobPath(e, a.Ref), []byte("TAMPERED"), 0o600); err != nil {
		t.Fatal(err)
	}
	rc, _, err = live.AttachmentLive(e.ctx, testRun, a.Hash)
	if err != nil {
		t.Fatalf("a tampered object still opens (the hash is checked at EOF): %v", err)
	}
	if got, err := io.ReadAll(rc); err != nil || string(got) != "TAMPERED" {
		_ = rc.Close()
		t.Fatalf("the stream's own answer changed: %q %v", got, err)
	}
	_ = rc.Close()
	if _, missingAt, _ := ledgerFlags(t, e, a.Hash); missingAt == 0 {
		t.Fatal("a tampered object read to its end did not flag the row")
	}

	// A frame the store's decoder rejects (the compressed wrapper): the
	// open itself answers ErrCorrupt and the read flags.
	cz, err := storage.NewCompressed(e.st, storage.DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	liveZ := reports.NewSynthesizer(e.db, blobstore.NewReader(cz, e.db))
	if _, err := blobledger.Landed(context.Background(), e.db.Write, e.db.Rebind, model.DefaultOrgID, a.Hash, 0, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := cz.Put(e.ctx, a.Ref, bytes.NewReader([]byte("a framed object that will be corrupted"))); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(blobPath(e, a.Ref))
	if err != nil {
		t.Fatal(err)
	}
	raw[9] |= 1 << 3                                                     // the frame header's reserved bit: the decoder rejects it at the open
	if err := os.WriteFile(blobPath(e, a.Ref), raw, 0o600); err != nil { //nolint:gosec // G703: the test's own storage root (the env's temp objects dir) joined with the attachment's sharded path (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	if _, _, err := liveZ.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, storage.ErrCorrupt) {
		t.Fatalf("a frame the decoder rejects answered %v, want storage.ErrCorrupt whole", err)
	}
	if _, missingAt, _ := ledgerFlags(t, e, a.Hash); missingAt == 0 {
		t.Fatal("a frame the decoder rejected did not flag the row")
	}
}

// fixedErrorStore answers Get with one fixed error (blobstore's
// erroringStorage pattern): the shape a store's verdict, a cancelled caller
// or an unknown pack format reaches the verifying reader in.
type fixedErrorStore struct {
	storage.Storage
	err error
}

func (s *fixedErrorStore) Get(context.Context, string) (io.ReadCloser, error) { return nil, s.err }

// TestAttachmentLiveAnswersTheStoreErrorsWhole (openspec
// fix-attachment-read-failure-distinction, C6): the live read answers the
// store's error WHOLE and its own typed not-found — never a fold. Through
// the verifying reader: a verdict the store answers reaches the caller as
// itself (errors.Is storage.ErrSlow; errors.As the *storage.SlowError with
// its op and class) and flags nothing; the caller's context error and a
// pack of an unknown format reach it whole too; a registered-but-absent
// object answers storage.ErrNotFound (and the reader flags the row); a
// frame the decoder rejects at the open answers storage.ErrCorrupt; a hash
// the testrun carries no attachment of answers reports.ErrAttachmentNotFound,
// as a synthesizer built without a store does. A row that exists is never
// answered not-found for a failing store. Mutant: the `ok` fold restored in
// AttachmentLive (every error a not-found) reds the store's answers.
func TestAttachmentLiveAnswersTheStoreErrorsWhole(t *testing.T) {
	t.Parallel()
	e := newReportEnv(t)
	testRun := e.seed("live-errors", "run-1", "main", false)
	snap := e.build(testRun)
	a, _ := oneAttachment(t, snap)
	live := reports.NewSynthesizer(e.db, blobstore.NewReader(e.st, e.db))

	// A present attachment: no error, the row.
	rc, row, err := live.AttachmentLive(e.ctx, testRun, a.Hash)
	if err != nil || row == nil || row.Hash != a.Hash {
		t.Fatalf("a present attachment answered row=%v err=%v, want the row and no error", row, err)
	}
	_ = rc.Close()

	// A row that exists is never not-found for a failing store: the S3's
	// own shape of a read's slow verdict reaches the caller whole, and the
	// reader flags nothing for it.
	verdict := fmt.Errorf("storage: s3 get %q: %w", a.Ref, &storage.SlowError{Op: "get", Class: storage.ClassServer, Err: context.DeadlineExceeded})
	slow := reports.NewSynthesizer(e.db, blobstore.NewReader(&fixedErrorStore{Storage: e.st, err: verdict}, e.db))
	_, _, err = slow.AttachmentLive(e.ctx, testRun, a.Hash)
	var se *storage.SlowError
	if !errors.Is(err, storage.ErrSlow) || !errors.As(err, &se) || se.Op != "get" || se.Class != storage.ClassServer || !storage.IsVerdict(err) {
		t.Fatalf("a verdict answered %v, want the SlowError whole (op get, class server)", err)
	}
	if errors.Is(err, reports.ErrAttachmentNotFound) || errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a failing store answered not-found for a row that exists: %v", err)
	}
	if _, missingAt, ok := ledgerFlags(t, e, a.Hash); !ok || missingAt != 0 {
		t.Fatalf("the verdict flagged the row (ok=%v missing_at=%d)", ok, missingAt)
	}

	// The caller's own context error: whole, the storage letter's NEVER
	// RETRIED rule (never a verdict, never a miss).
	cancelled := reports.NewSynthesizer(e.db, blobstore.NewReader(&fixedErrorStore{Storage: e.st, err: context.Canceled}, e.db))
	if _, _, err = cancelled.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, context.Canceled) || errors.Is(err, reports.ErrAttachmentNotFound) || storage.IsVerdict(err) {
		t.Fatalf("a cancelled caller answered %v, want its context error whole", err)
	}

	// A pack of a format this build does not read: the sentinel whole, an
	// error never a miss.
	version := fmt.Errorf("storage: pack %s is TPK9, this build reads TPK%d: %w", a.Ref, storage.PackFormatVersion, storage.ErrPackVersion)
	packVer := reports.NewSynthesizer(e.db, blobstore.NewReader(&fixedErrorStore{Storage: e.st, err: version}, e.db))
	if _, _, err = packVer.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, storage.ErrPackVersion) || errors.Is(err, storage.ErrNotFound) || errors.Is(err, reports.ErrAttachmentNotFound) {
		t.Fatalf("an unknown pack format answered %v, want storage.ErrPackVersion whole", err)
	}

	// The object gone behind the ledger's back: the storage's not-found
	// whole (the reader flags the row), never the synthesizer's own verdict.
	if err := os.Remove(blobPath(e, a.Ref)); err != nil {
		t.Fatal(err)
	}
	if _, _, err = live.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, storage.ErrNotFound) || errors.Is(err, reports.ErrAttachmentNotFound) {
		t.Fatalf("a removed object answered %v, want storage.ErrNotFound whole", err)
	}
	if _, missingAt, ok := ledgerFlags(t, e, a.Hash); !ok || missingAt == 0 {
		t.Fatalf("the not-found read did not flag the row (ok=%v missing_at=%d)", ok, missingAt)
	}

	// A hash the testrun carries no attachment of: the typed not-found.
	if _, _, err = live.AttachmentLive(e.ctx, testRun, "deadbeef"); !errors.Is(err, reports.ErrAttachmentNotFound) || errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("an unknown hash answered %v, want reports.ErrAttachmentNotFound", err)
	}

	// A synthesizer built without a store: the not-found verdict.
	bare := reports.NewSynthesizer(e.db, nil)
	if _, _, err = bare.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, reports.ErrAttachmentNotFound) {
		t.Fatalf("a synthesizer without a store answered %v, want reports.ErrAttachmentNotFound", err)
	}

	// A frame the decoder rejects at the open (the P10 staging): the
	// storage's corrupt verdict whole, never a not-found.
	cz, err := storage.NewCompressed(e.st, storage.DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	liveZ := reports.NewSynthesizer(e.db, blobstore.NewReader(cz, e.db))
	if _, err := blobledger.Landed(context.Background(), e.db.Write, e.db.Rebind, model.DefaultOrgID, a.Hash, 0, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := cz.Put(e.ctx, a.Ref, bytes.NewReader([]byte("a framed object that will be corrupted"))); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(blobPath(e, a.Ref))
	if err != nil {
		t.Fatal(err)
	}
	raw[9] |= 1 << 3                                                     // the frame header's reserved bit: the decoder rejects it at the open
	if err := os.WriteFile(blobPath(e, a.Ref), raw, 0o600); err != nil { //nolint:gosec // G703: the test's own storage root (the env's temp objects dir) joined with the attachment's sharded path (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
	if _, _, err = liveZ.AttachmentLive(e.ctx, testRun, a.Hash); !errors.Is(err, storage.ErrCorrupt) || errors.Is(err, storage.ErrNotFound) || errors.Is(err, reports.ErrAttachmentNotFound) {
		t.Fatalf("a frame the decoder rejects answered %v, want storage.ErrCorrupt whole", err)
	}
}
