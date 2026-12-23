package ingest

// door_test.go — the ingest pins of the ledger-aware door (openspec
// fix-storage-trust-registered-blobs, design §8): P5 (the attachment
// pass through the service: a new attachment ONE blob write and no
// presence probe, the same bytes under a second result ZERO and ZERO,
// refcount 2, the events' dedup flags, the raw PUTs counted apart) and
// P6 (the resume seam and the lone re-send of linked-but-flagged bytes).
// The counting store wraps a real fs backend; on fs an Exists is a stat
// and stands for S3's HEAD.

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// tallyStorage counts storage requests by method, blob keys apart.
type tallyStorage struct {
	storage.Storage
	blobPuts, rawPuts, exists, gets atomic.Int64
}

func (t *tallyStorage) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	if IsBlobKey(key) {
		t.blobPuts.Add(1)
	} else {
		t.rawPuts.Add(1)
	}
	return t.Storage.Put(ctx, key, r)
}

func (t *tallyStorage) Exists(ctx context.Context, key string) (bool, error) {
	t.exists.Add(1)
	return t.Storage.Exists(ctx, key)
}

func (t *tallyStorage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	t.gets.Add(1)
	return t.Storage.Get(ctx, key)
}

// newTallyService builds a bare service over a counting fs store.
func newTallyService(t *testing.T) (*Service, *tallyStorage) {
	t.Helper()
	var ts *tallyStorage
	s := newBareServiceOver(t, func(st storage.Storage) storage.Storage {
		ts = &tallyStorage{Storage: st}
		return ts
	})
	return s, ts
}

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "allure2", name)) //nolint:gosec // G304: the test's own committed fixture: testdata/allure2 joined with a name from the test's own list (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func refcountOf(t *testing.T, s *Service, hash string) (ref, missing int64) {
	t.Helper()
	if err := s.db.Read.QueryRowContext(context.Background(), s.db.Rebind(
		`SELECT refcount, missing_at FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, hash).
		Scan(&ref, &missing); err != nil {
		t.Fatalf("ledger row for %s: %v", hash[:12], err)
	}
	return ref, missing
}

// TestP5AttachmentPassThroughTheDoor: batch A (a result and a NEW
// attachment) lands ONE blob write and no presence probe; batch B (the
// same bytes under a second result of the same run) lands ZERO blob
// writes and ZERO probes — the hash is registered; the refcount is 2;
// the events' dedup flag is false then true; the raw PUTs (the result
// JSONs' own copies) are counted apart.
func TestP5AttachmentPassThroughTheDoor(t *testing.T) {
	s, ts := newTallyService(t)
	ctx := context.Background()
	shot := readFixture(t, "screenshot-1-attachment.png")
	hash := sha256Hex(shot)

	resA, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "door#p5", Files: []FileInput{
		{Name: "00-login-passed-result.json", Content: readFixture(t, "00-login-passed-result.json")},
		{Name: "screenshot-1-attachment.png", Content: shot},
	}})
	if aerr != nil {
		t.Fatalf("batch A: %v", aerr)
	}
	if ts.blobPuts.Load() != 1 || ts.exists.Load() != 0 {
		t.Fatalf("batch A: blob puts=%d exists=%d, want 1 and 0", ts.blobPuts.Load(), ts.exists.Load())
	}
	if ref, _ := refcountOf(t, s, hash); ref != 1 {
		t.Fatalf("refcount after A = %d, want 1", ref)
	}
	rawA := ts.rawPuts.Load()
	if rawA != 1 {
		t.Fatalf("batch A raw puts = %d, want 1 (the result JSON's own copy)", rawA)
	}
	// The pass links a same-batch declared ref twice (pass 1's job and
	// pass 2's cached-index re-link of the same (result, name, hash): one
	// row, one event per job — the standing shape, pinned by
	// TestStoreAttachmentsDuplicateContentVerdicts). The first link's
	// event carries the ledger's verdict, the rest dedup.
	evA := storedEvents(t, s, resA.TestRunID)
	if len(evA) == 0 || evA[0]["dedup"] != false {
		t.Fatalf("batch A events = %v, want the first link's dedup=false", evA)
	}
	for i, e := range evA[1:] {
		if e["dedup"] != true {
			t.Fatalf("batch A event %d = %v, want dedup=true", i+1, e)
		}
	}

	resB, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", TestRunID: resA.TestRunID, ExternalRef: "door#p5", Live: true, Files: []FileInput{
		{Name: "01-checkout-failed-result.json", Content: readFixture(t, "01-checkout-failed-result.json")},
		{Name: "screenshot-1-attachment.png", Content: shot},
	}})
	if aerr != nil {
		t.Fatalf("batch B: %v", aerr)
	}
	if ts.blobPuts.Load() != 1 || ts.exists.Load() != 0 || ts.gets.Load() != 0 {
		t.Fatalf("batch B: blob puts=%d exists=%d gets=%d, want 1 (A's alone), 0, 0 — a registered hash lands no request", ts.blobPuts.Load(), ts.exists.Load(), ts.gets.Load())
	}
	if ref, _ := refcountOf(t, s, hash); ref != 2 {
		t.Fatalf("refcount after B = %d, want 2 (the second ref row)", ref)
	}
	if got := ts.rawPuts.Load() - rawA; got != 1 {
		t.Fatalf("batch B raw puts = %d, want 1 (its result JSON)", got)
	}
	evB := storedEvents(t, s, resB.TestRunID)
	if len(evB) <= len(evA) {
		t.Fatalf("batch B added no events: %v", evB)
	}
	for i, e := range evB[len(evA):] {
		if e["dedup"] != true {
			t.Fatalf("batch B event %d = %v, want dedup=true (the hash was registered)", i, e)
		}
	}
	// The object stands once, under the content-addressed key.
	if rc, err := ts.Get(ctx, blobKey(model.DefaultOrgID, hash)); err != nil {
		t.Fatalf("blob object: %v", err)
	} else {
		_ = rc.Close()
	}
}

// TestP6LandedHashesOmitsAFlaggedHash: a live attachments row whose
// ledger row is flagged is NOT a landing — the resume probe omits the
// hash, so a resuming client re-sends its chunk.
func TestP6LandedHashesOmitsAFlaggedHash(t *testing.T) {
	s, _ := newTallyService(t)
	landedHashesFlagPin(t, s)
}

// TestP6LandedHashesOmitsAFlaggedHashPostgres is the probe's Postgres leg:
// the blob-plane half's NOT EXISTS against the ledger's flag through the
// real query builder on a disposable Postgres (the code review's D1: a
// hand-written statement that reaches both engines gets a test on each).
func TestP6LandedHashesOmitsAFlaggedHashPostgres(t *testing.T) {
	landedHashesFlagPin(t, bootBadgePG(t))
}

// landedHashesFlagPin is TestP6LandedHashesOmitsAFlaggedHash's body over
// either engine.
func landedHashesFlagPin(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	shot := readFixture(t, "screenshot-1-attachment.png")
	hash := sha256Hex(shot)
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "door#p6-probe", Files: fixtureFilesWithAttachment(t)})
	if aerr != nil {
		t.Fatal(aerr)
	}
	landed, perr := s.LandedHashes(ctx, "", "proj", res.TestRunID, []string{hash})
	if perr != nil {
		t.Fatal(perr)
	}
	if len(landed) != 1 || landed[0] != hash {
		t.Fatalf("healthy: landed = %v, want [%s]", landed, hash[:12])
	}
	if wrote, err := blobledger.FlagMissing(ctx, s.db.Write, s.db.Rebind, model.DefaultOrgID, hash, 7); err != nil || !wrote {
		t.Fatalf("flag: wrote=%v err=%v", wrote, err)
	}
	landed, perr = s.LandedHashes(ctx, "", "proj", res.TestRunID, []string{hash})
	if perr != nil {
		t.Fatal(perr)
	}
	if len(landed) != 0 {
		t.Fatalf("flagged: landed = %v, want the hash omitted (a resuming client re-sends it)", landed)
	}
	// A cleared flag restores the answer.
	if _, err := blobledger.Landed(ctx, s.db.Write, s.db.Rebind, model.DefaultOrgID, hash, 0, 8); err != nil {
		t.Fatal(err)
	}
	landed, perr = s.LandedHashes(ctx, "", "proj", res.TestRunID, []string{hash})
	if perr != nil || len(landed) != 1 {
		t.Fatalf("cleared: landed = %v (%v), want the hash back", landed, perr)
	}
}

// TestP6LoneResendOfFlaggedBytesRepairs: the lone re-send of linked-but-
// flagged bytes reports noop, writes no raw copy and no registry row,
// re-lands the blob with exactly ONE write, clears the flag and emits no
// event; the chunk re-send (result + attachment together) repairs too,
// with its link event reporting no dedup.
func TestP6LoneResendOfFlaggedBytesRepairs(t *testing.T) {
	s, ts := newTallyService(t)
	loneResendPin(t, s, ts)
}

// TestP6LoneResendOfFlaggedBytesRepairsPostgres is the lone re-send's
// Postgres leg (the code review's D1: every hand-written statement that
// reaches both engines gets a test on each): the staging loop's registry
// probe ON the batch transaction (attachmentsLinkedTx → blobledger.Registered
// through *sql.Tx), the repair's door on the write pool and the landing's
// clear, on a disposable Postgres.
func TestP6LoneResendOfFlaggedBytesRepairsPostgres(t *testing.T) {
	var ts *tallyStorage
	s := bootBadgePGOver(t, func(st storage.Storage) storage.Storage {
		ts = &tallyStorage{Storage: st}
		return ts
	})
	loneResendPin(t, s, ts)
}

// loneResendPin is TestP6LoneResendOfFlaggedBytesRepairs' body over
// either engine; ts is the counting store under the service.
func loneResendPin(t *testing.T, s *Service, ts *tallyStorage) {
	t.Helper()
	ctx := context.Background()
	shot := readFixture(t, "screenshot-1-attachment.png")
	hash := sha256Hex(shot)
	res, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "door#p6", Files: fixtureFilesWithAttachment(t)})
	if aerr != nil {
		t.Fatal(aerr)
	}
	runID := res.TestRunID
	eventsBefore := len(storedEvents(t, s, runID))
	// The object is gone behind the ledger's back and the row is flagged
	// (what a read or the sweep would do).
	if err := s.st.Delete(ctx, blobKey(model.DefaultOrgID, hash)); err != nil {
		t.Fatal(err)
	}
	if wrote, err := blobledger.FlagMissing(ctx, s.db.Write, s.db.Rebind, model.DefaultOrgID, hash, 7); err != nil || !wrote {
		t.Fatalf("flag: wrote=%v err=%v", wrote, err)
	}
	puts := ts.blobPuts.Load()

	// The lone re-send: a noop that repairs.
	res2, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "door#p6", Live: true,
		Files: []FileInput{{Name: "screenshot-1-attachment.png", Content: shot}}})
	if aerr != nil {
		t.Fatalf("lone re-send: %v", aerr)
	}
	if oc := outcomeForBatch(res2, "screenshot-1-attachment.png"); oc == nil || oc.Status != OutcomeNoop {
		t.Fatalf("lone re-send of linked-but-flagged bytes = %+v, want noop (the attachments row is the record)", oc)
	}
	if got := ts.blobPuts.Load() - puts; got != 1 {
		t.Fatalf("the repair wrote %d blob objects, want exactly 1", got)
	}
	if ts.exists.Load() != 0 {
		t.Fatalf("presence probes = %d, want 0", ts.exists.Load())
	}
	if rc, err := s.st.Get(ctx, rawKey("proj", runID, "screenshot-1-attachment.png", 1)); err == nil {
		_ = rc.Close()
		t.Error("the re-send wrote a raw copy")
	}
	var mirror int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM upload_files WHERE testrun_id = ? AND filename = 'screenshot-1-attachment.png'`), runID).Scan(&mirror); err != nil {
		t.Fatal(err)
	}
	if mirror != 0 {
		t.Fatalf("mirror rows = %d, want 0", mirror)
	}
	if ref, missing := refcountOf(t, s, hash); ref != 2 || missing != 0 {
		t.Fatalf("after the repair: refcount=%d missing_at=%d, want 2 and 0 (the flag cleared, no ref row added)", ref, missing)
	}
	if n := len(storedEvents(t, s, runID)); n != eventsBefore {
		t.Fatalf("attachment.stored events = %d, want %d (a repair emits no event)", n, eventsBefore)
	}
	if rc, err := s.st.Get(ctx, blobKey(model.DefaultOrgID, hash)); err != nil {
		t.Fatalf("the blob is not back: %v", err)
	} else {
		_ = rc.Close()
	}

	// The chunk re-send (result + attachment together) in a SECOND run of
	// the same content, its row flagged again: the door writes once for
	// the flagged hash (not registered), the link event reports no dedup,
	// and the flag clears.
	if wrote, err := blobledger.FlagMissing(ctx, s.db.Write, s.db.Rebind, model.DefaultOrgID, hash, 9); err != nil || !wrote {
		t.Fatalf("flag again: wrote=%v err=%v", wrote, err)
	}
	puts = ts.blobPuts.Load()
	res3, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "door#p6-second-run",
		Files: []FileInput{{Name: "00-login-passed-result.json", Content: readFixture(t, "00-login-passed-result.json")},
			{Name: "screenshot-1-attachment.png", Content: shot}}})
	if aerr != nil {
		t.Fatalf("chunk re-send: %v", aerr)
	}
	if got := ts.blobPuts.Load() - puts; got != 1 {
		t.Fatalf("the chunk re-send wrote %d blob objects, want 1 (flagged: not registered)", got)
	}
	if ref, missing := refcountOf(t, s, hash); ref != 3 || missing != 0 {
		t.Fatalf("after the chunk re-send: refcount=%d missing_at=%d, want 3 and 0 (the new ref row; the flag cleared)", ref, missing)
	}
	evs := storedEvents(t, s, res3.TestRunID)
	if len(evs) == 0 || evs[0]["dedup"] != false {
		t.Fatalf("the repaired link's event = %v, want dedup=false (the hash was written)", evs)
	}
}

// TestRegistryRowWithoutObjectIsWrittenByTheNextLanding: a ledger row
// that stands with refcount 0 (every reference tombstoned) is not
// trusted — the next landing writes the object, as today (design §2).
func TestRegistryRowWithoutLiveRefIsWrittenByTheNextLanding(t *testing.T) {
	s, ts := newTallyService(t)
	ctx := context.Background()
	shot := readFixture(t, "screenshot-1-attachment.png")
	hash := sha256Hex(shot)
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "door#ref0", Files: fixtureFilesWithAttachment(t)}); aerr != nil {
		t.Fatal(aerr)
	}
	if err := blobledger.Unref(ctx, s.db.Write, s.db.Rebind, model.DefaultOrgID, hash); err != nil {
		t.Fatal(err)
	}
	if err := blobledger.Unref(ctx, s.db.Write, s.db.Rebind, model.DefaultOrgID, hash); err != nil {
		t.Fatal(err)
	}
	if ref, _ := refcountOf(t, s, hash); ref != 0 {
		t.Fatalf("refcount = %d, want 0", ref)
	}
	puts := ts.blobPuts.Load()
	// A fresh run carries the same content under a new result.
	if _, aerr := s.IngestBatch(ctx, "", BatchRequest{Project: "proj", ExternalRef: "door#ref0-b", Files: []FileInput{
		{Name: "00-login-passed-result.json", Content: readFixture(t, "00-login-passed-result.json")},
		{Name: "screenshot-1-attachment.png", Content: shot},
	}}); aerr != nil {
		t.Fatal(aerr)
	}
	if got := ts.blobPuts.Load() - puts; got != 1 {
		t.Fatalf("a refcount-0 row: the landing wrote %d objects, want 1 (not trusted)", got)
	}
	if ts.exists.Load() != 0 {
		t.Fatalf("presence probes = %d, want 0", ts.exists.Load())
	}
	if ref, _ := refcountOf(t, s, hash); ref != 1 {
		t.Fatalf("refcount after the new ref = %d, want 1", ref)
	}
}
