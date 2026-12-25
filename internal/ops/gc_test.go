package ops

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// gcEnv is a backdated-fixture world: fakeNow sits far in the future of the
// real clock, so DB timestamps backdated relative to fakeNow and fs mtimes
// (≈ real now) both age deterministically. Every test picks fixture ages
// relative to fakeNow.
type gcEnv struct {
	t       *testing.T
	d       *db.DB
	store   *storage.FS
	fakeNow time.Time
	view    RetentionView
	opts    GCOptions
	ridSeq  int64 // the fixture rows' storage-tier rids (rid)
}

// rid mints a fixture row's storage-tier rid: a per-env sequence, unique
// on both engines. (abs(random()) — the package's older idiom — is a
// 64-bit integer on SQLite and a double in [0, 1) on Postgres, where two
// rows collide on the primary key: the Postgres legs of the sweep's pins
// found it, openspec fix-storage-trust-registered-blobs.)
func (e *gcEnv) rid() int64 {
	e.ridSeq++
	return e.ridSeq
}

func newGCEnv(t *testing.T, ladder Ladder, rules []Rule) *gcEnv {
	t.Helper()
	d, store := openOpsDB(t)
	if ladder == (Ladder{}) {
		ladder = DefaultLadder()
	}
	e := &gcEnv{
		t:       t,
		d:       d,
		store:   store,
		fakeNow: time.Now().Add(400 * 24 * time.Hour),
		view:    RetentionView{Global: ladder, Projects: map[string]ProjectRetention{}},
	}
	if rules != nil {
		e.view.Projects["p1"] = ProjectRetention{Ladder: ladder, Rules: rules}
	}
	e.opts = GCOptions{Now: func() time.Time { return e.fakeNow }, MaxDeletesPerSec: 0}
	return e
}

func (e *gcEnv) ago(days int) int64 {
	return e.fakeNow.Add(-time.Duration(days) * 24 * time.Hour).UnixMilli()
}

func (e *gcEnv) exec(q string, args ...any) {
	e.t.Helper()
	if _, err := e.d.Write.ExecContext(context.Background(), e.d.Rebind(q), args...); err != nil {
		e.t.Fatalf("seed %q: %v", q, err)
	}
}

// seedTestRun creates a finished testRun with its case/results/attachments and
// matching raw + blob objects in storage. Results: status → age days.
// Attachments: name → (mime, sizeBytes, ageDays); attached to the given
// result status (first matching result).
type seedSpec struct {
	testRunAgeDays int
	results        []struct {
		file   string
		status string
		age    int
	}
	attachments []struct {
		name   string
		mime   string
		size   int
		age    int
		onFile string
	}
	largeSizeBytes int64 // ladder override for this world
}

func (e *gcEnv) seed(s seedSpec) (testRunID string, resultIDs map[string]string) {
	e.t.Helper()
	large := s.largeSizeBytes
	if large == 0 {
		large = 128 // tiny world: everything over 128B is "large"
	}
	e.view.Global.LargeSizeBytes = large
	if p, ok := e.view.Projects["p1"]; ok {
		p.Ladder.LargeSizeBytes = large
		e.view.Projects["p1"] = p
	}

	e.exec(`INSERT INTO projects (id, name, description, created_at) VALUES ('p1', 'P1', '', ?)`, e.ago(s.testRunAgeDays+10))
	testRunID = "L1"
	e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
	        VALUES (?, 'p1', 'l', 'finished', 'explicit', ?, ?)`, testRunID, e.ago(s.testRunAgeDays), e.ago(s.testRunAgeDays+1))
	e.exec(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
	        VALUES ('c1', 'p1', 'k1', 'full-name-hash', 'suite.login', 'login', ?)`, e.ago(s.testRunAgeDays+10))
	e.exec(`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen, runs, updated_at)
	        VALUES ('c1', 'p1', 'passed', ?, 1, ?)`, e.ago(s.testRunAgeDays), e.ago(s.testRunAgeDays))
	e.exec(`INSERT INTO upload_batches (id, project_id, testrun_id, created_at) VALUES ('b1', 'p1', ?, ?)`, testRunID, e.ago(s.testRunAgeDays))

	resultIDs = map[string]string{}
	for i, r := range s.results {
		rid := fmt.Sprintf("r%d", i+1)
		resultIDs[r.file] = rid
		key := fmt.Sprintf("p/p1/l/%s/raw/%s-v1", testRunID, r.file)
		content := []byte(fmt.Sprintf(`{"name":"%s","status":"%s","start":1,"stop":2}`, r.file, r.status))
		if _, err := e.store.Put(context.Background(), key, bytesReader(content)); err != nil {
			e.t.Fatal(err)
		}
		e.exec(`INSERT INTO upload_files (id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
		        VALUES (?, 'b1', ?, 'p1', ?, 1, 'h', ?, ?, 'stored', ?)`,
			"f"+rid, testRunID, r.file, len(content), key, e.ago(r.age))
		e.exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, full_name, created_at)
		        VALUES (?, ?, ?, 'p1', 'c1', ?, ?, ?, 'suite.login', ?)`,
			e.rid(), rid, testRunID, r.file, i+1, r.status, e.ago(r.age))
	}
	for i, a := range s.attachments {
		content := namedBytes(a.name, a.size)
		sum := sha256.Sum256(content)
		hash := hex.EncodeToString(sum[:])
		if _, err := e.store.Put(context.Background(), storage.BlobKey(model.DefaultOrgID, hash), bytesReader(content)); err != nil {
			e.t.Fatal(err)
		}
		e.exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		        VALUES (?, ?, 'p1', ?, ?, ?, ?, ?, ?, ?, ?)`,
			e.rid(), fmt.Sprintf("a%d", i+1), testRunID, resultIDs[a.onFile], a.name, a.mime, a.size, hash, storage.BlobKey(model.DefaultOrgID, hash), e.ago(a.age))
	}
	return testRunID, resultIDs
}

func (e *gcEnv) runGC() *GCSummary {
	e.t.Helper()
	s, err := RunGC(context.Background(), e.d, e.store, e.view, e.opts)
	if err != nil {
		e.t.Fatalf("gc: %v", err)
	}
	return s
}

func (e *gcEnv) blobExists(hash string) bool {
	ok, err := e.store.Exists(context.Background(), storage.BlobKey(model.DefaultOrgID, hash))
	if err != nil {
		e.t.Fatal(err)
	}
	return ok
}

// attGone reports the tombstone view of one attachment row: tombstoned,
// or already hard-deleted by its result/testRun cascade (both mean "the ref
// no longer keeps the blob alive").
func (e *gcEnv) attGone(id string) bool {
	var n sql.NullInt64
	err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT deleted_at FROM attachments WHERE id = ?`), id).Scan(&n)
	if err == sql.ErrNoRows {
		return true
	}
	if err != nil {
		e.t.Fatalf("att %s: %v", id, err)
	}
	return n.Valid && n.Int64 > 0
}

func (e *gcEnv) attDeleted(id string) bool { return e.attGone(id) }

// rawPruned reports the raw-prune view of a result: tombstoned, or the row
// itself already expired (its raw is gone with it).
func (e *gcEnv) rawPruned(resultID string) bool {
	var n sql.NullInt64
	err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT raw_deleted_at FROM test_results WHERE id = ?`), resultID).Scan(&n)
	if err == sql.ErrNoRows {
		return true
	}
	if err != nil {
		e.t.Fatalf("result %s: %v", resultID, err)
	}
	return n.Valid && n.Int64 > 0
}

func (e *gcEnv) count(q string, args ...any) int {
	var n int
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(q), args...).Scan(&n); err != nil {
		e.t.Fatalf("count %q: %v", q, err)
	}
	return n
}

func attachmentHash(t *testing.T, content []byte) string {
	t.Helper()
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

// namedBytes is the seed's deterministic attachment content for (name, n)
// so tests can recompute the hash of a seeded blob.
// seedFloorFillers inserts two fresh finished runs (F1, F2) so the org
// keep-floor (add-storage-analytics-retention: the OrgKeepFloor newest
// runs org-wide are exempt from the TTL purge) no longer shields the
// seeded L1 — single-run worlds can never see a TTL run deletion anymore,
// which is the floor working as spec'd.
func (e *gcEnv) seedFloorFillers() {
	e.t.Helper()
	for _, id := range []string{"F1", "F2"} {
		e.exec(`INSERT INTO testruns (id, project_id, title, lifecycle, finish_reason, finished_at, created_at)
		        VALUES (?, 'p1', 'filler', 'finished', 'explicit', ?, ?)`, id, e.ago(1), e.ago(2))
	}
}

func namedBytes(name string, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = name[i%len(name)]
	}
	return out
}

// --- ladder end-to-end --------------------------------------------------------

// TestRetentionLadderEndToEnd walks every tier of the spec-03 ladder with
// fixtures aged on each boundary (age relative to the injected clock).
func TestRetentionLadderEndToEnd(t *testing.T) {
	cases := []struct {
		name string
		age  int // testRun/result/attachment age in days
	}{
		{"large attachments at 7d", 8},
		{"attachments floor at 30d", 31},
		{"raw passed at 14d", 15},
		{"raw failed at 180d", 181},
		{"passed result rows at 44d", 45},
		{"failed result rows at 210d", 211},
		{"testRun rows at 365d", 366},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newGCEnv(t, Ladder{}, nil)
			big := bytesOf(200)
			small := bytesOf(50)
			video := bytesOf(60)
			video[0] = 0x1A // webm-ish bytes; mime column drives type rules only
			e.seed(seedSpec{
				testRunAgeDays: c.age,
				results: []struct {
					file   string
					status string
					age    int
				}{
					{"passed.json", "passed", c.age},
					{"failed.json", "failed", c.age},
				},
				attachments: []struct {
					name   string
					mime   string
					size   int
					age    int
					onFile string
				}{
					{"big.bin", "application/octet-stream", len(big), c.age, "passed.json"},
					{"small.json", "application/json", len(small), c.age, "passed.json"},
					{"video.webm", "video/webm", len(video), c.age, "failed.json"},
				},
			})
			bigHash := attachmentHash(t, namedBytes("big.bin", len(big)))
			smallHash := attachmentHash(t, namedBytes("small.json", len(small)))
			// Keep-floor fillers (add-storage-analytics-retention): the 2
			// newest runs org-wide are exempt from the TTL purge, so the
			// seeded L1 needs two younger runs above it to ever fall.
			e.seedFloorFillers()
			e.runGC()

			att30 := c.age >= 30
			// add-access-aware-retention: a never-read object's effective
			// access is its own write, so a tier dies at max(TTL, the
			// access grace) — the large tier's 7d is under the 14d grace,
			// and the 8-day-old case is HELD (the design's BOTH law).
			att7 := c.age >= 7 && c.age >= e.view.Global.AccessGraceDays
			// large layer (7d): tombstones once expired.
			if got := e.attDeleted("a1"); got != att7 {
				t.Errorf("large attachment tombstoned=%v, want %v", got, att7)
			}
			// attachments floor (30d).
			if got := e.attDeleted("a2"); got != att30 {
				t.Errorf("small attachment tombstoned=%v, want %v", got, att30)
			}
			if got := e.attDeleted("a3"); got != att30 {
				t.Errorf("video attachment (failed result, unmatched) tombstoned=%v, want %v", got, att30)
			}
			// blobs die only when ALL referrers are tombstoned (a1..a3 all
			// separate hashes) and past sweep grace.
			if got := e.blobExists(bigHash); got == att7 {
				t.Errorf("large blob exists=%v, want %v", got, !att7)
			}
			if got := e.blobExists(smallHash); got == att30 {
				t.Errorf("small blob exists=%v, want %v", got, !att30)
			}

			// raw layer is status-aware.
			if got := e.rawPruned("r1"); got != (c.age >= 14) {
				t.Errorf("passed raw pruned=%v, want %v", got, c.age >= 14)
			}
			if got := e.rawPruned("r2"); got != (c.age >= 180) {
				t.Errorf("failed raw pruned=%v, want %v", got, c.age >= 180)
			}
			// raw object deleted once its file's results are all pruned.
			_, pErr := e.store.Get(context.Background(), "p/p1/l/L1/raw/passed.json-v1")
			pGone := pErr != nil
			if want := c.age >= 14; pGone != want {
				t.Errorf("passed raw object gone=%v, want %v (err=%v)", pGone, want, pErr)
			}

			// result rows: raw TTL + grace.
			passedRowGone := e.count(`SELECT COUNT(*) FROM test_results WHERE id = 'r1'`) == 0
			if want := c.age >= 14+30; passedRowGone != want {
				t.Errorf("passed result row gone=%v, want %v", passedRowGone, want)
			}
			failedRowGone := e.count(`SELECT COUNT(*) FROM test_results WHERE id = 'r2'`) == 0
			if want := c.age >= 180+30; failedRowGone != want {
				t.Errorf("failed result row gone=%v, want %v", failedRowGone, want)
			}

			// testRun rows last; aggregates always survive.
			testRunGone := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`) == 0
			if want := c.age >= 365; testRunGone != want {
				t.Errorf("testRun row gone=%v, want %v", testRunGone, want)
			}
			if n := e.count(`SELECT COUNT(*) FROM case_aggregates`); n != 1 {
				t.Fatalf("aggregates must live forever, left %d", n)
			}
			if n := e.count(`SELECT COUNT(*) FROM test_cases`); n != 1 {
				t.Fatalf("case rows must survive testRun deletion, left %d", n)
			}
		})
	}
}

// TestPatternRulesFirstMatch: keep exempts from attachment-layer pruning
// until the result row expires; purge_after prunes earlier than the ladder;
// unmatched follows the ladder; first match wins.
func TestPatternRulesFirstMatch(t *testing.T) {
	rules := []Rule{
		mustRule(t, "*.log", true, 0),
		mustRule(t, "type:video/*", false, 1),
		mustRule(t, "case:volatile.*", false, 2),
	}
	e := newGCEnv(t, Ladder{}, rules)
	logB := namedBytes("app.log", 40)
	vidB := namedBytes("cam.mp4", 40)
	othB := namedBytes("misc.json", 40)
	lid, rids := e.seed(seedSpec{
		testRunAgeDays: 40,
		results: []struct {
			file   string
			status string
			age    int
		}{
			{"res.json", "failed", 40}, // failed: result row lives 180+30d
		},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{
			{"app.log", "text/plain", len(logB), 40, "res.json"},
			{"cam.mp4", "video/mp4", len(vidB), 2, "res.json"},
			{"misc.json", "application/json", len(othB), 40, "res.json"},
		},
	})
	_ = lid
	s := e.runGC()
	if s.AttachmentsTombstoned != 2 { // video (1d) + unmatched ladder (30d)
		t.Fatalf("tombstoned=%d, want 2 (video + misc; log kept)", s.AttachmentsTombstoned)
	}
	if e.attDeleted("a1") {
		t.Error("keep rule must exempt *.log from attachment-layer pruning")
	}
	if !e.attDeleted("a2") {
		t.Error("type:video/* purge_after 1d must tombstone at 2d")
	}
	if !e.attDeleted("a3") {
		t.Error("unmatched attachment must follow the 30d ladder")
	}
	if !e.blobExists(attachmentHash(t, logB)) {
		t.Error("kept blob must survive")
	}
	if e.blobExists(attachmentHash(t, vidB)) {
		t.Error("purged video blob must be swept")
	}
	_ = rids

	// case: rule purges a result's attachments by case full-name (the
	// seeded case is "suite.login"): add a case-scoped rule world.
	rules2 := []Rule{mustRule(t, "case:suite.*", false, 2)}
	e2 := newGCEnv(t, Ladder{}, rules2)
	b := bytesOf(40)
	e2.seed(seedSpec{
		testRunAgeDays: 20,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "failed", 20}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"anything.bin", "application/octet-stream", len(b), 20, "res.json"}},
	})
	e2.runGC()
	if !e2.attDeleted("a1") {
		t.Error("case: purge_after 2d must tombstone the case's attachments at 20d")
	}

	// First-match precedence: a later keep must NOT rescue an earlier match.
	rules3 := []Rule{
		mustRule(t, "*.log", false, 1),
		mustRule(t, "*.log", true, 0),
	}
	// 20 days: past the 14-day access grace too (add-access-aware-
	// retention: a never-read run's effective access is its own write, so
	// a 10-day-old world would be HELD and the purge_after test would
	// conflate the grace with the precedence).
	e3 := newGCEnv(t, Ladder{}, rules3)
	e3.seed(seedSpec{
		testRunAgeDays: 20,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "failed", 20}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"x.log", "text/plain", 40, 20, "res.json"}},
	})
	e3.runGC()
	if !e3.attDeleted("a1") {
		t.Error("first match (purge_after 1d) must win over the later keep")
	}
}

// TestGCBlobSweepOrphansAndGrace: orphaned blobs (crashed ingest) are swept
// only after the grace window; referenced blobs survive.
func TestGCBlobSweepOrphansAndGrace(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	// orphan blob, no attachment row at all.
	orphan := bytesOf(30)
	if _, err := e.store.Put(context.Background(), storage.BlobKey(model.DefaultOrgID, attachmentHash(t, orphan)), bytesReader(orphan)); err != nil {
		t.Fatal(err)
	}
	e.seed(seedSpec{testRunAgeDays: 1,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 1}}})

	// Grace 500d: everything (fs mtimes ≈ fakeNow-400d) is inside grace.
	e.opts.GraceDays = 500
	s := e.runGC()
	if s.BlobsDeleted != 0 {
		t.Fatalf("grace must protect orphans, deleted %d", s.BlobsDeleted)
	}
	// Default grace 7d: orphan swept.
	e.opts.GraceDays = 0
	s = e.runGC()
	if s.BlobsDeleted != 1 || s.BlobsOrphanDeleted != 1 {
		t.Fatalf("orphan must be swept: %+v", s)
	}
	if e.blobExists(attachmentHash(t, orphan)) {
		t.Fatal("orphan blob must be gone")
	}
}

// TestGCBlobMaxRetentionOverReferrers: a blob shared by an expired referrer
// and a young one survives until the LAST referrer expires (spec 03).
func TestGCBlobMaxRetentionOverReferrers(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	shared := namedBytes("old.bin", 30)
	hash := attachmentHash(t, shared)
	e.seed(seedSpec{testRunAgeDays: 40,
		results: []struct {
			file   string
			status string
			age    int
		}{{"old.json", "failed", 40}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"old.bin", "application/octet-stream", len(shared), 40, "old.json"}},
	})
	// Same blob referenced by a young attachment (second testRun).
	e.exec(`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES ('L2', 'p1', 'finished', ?)`, e.ago(2))
	e.exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
	        VALUES (abs(random()), 'r9', 'L2', 'p1', 'c1', 'young.json', 9, 'failed', ?)`, e.ago(2))
	e.exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
	        VALUES (abs(random()), 'a9', 'p1', 'L2', 'r9', 'young.bin', 'application/octet-stream', ?, ?, ?, ?)`,
		len(shared), hash, storage.BlobKey(model.DefaultOrgID, hash), e.ago(2))

	s := e.runGC()
	if s.AttachmentsTombstoned != 1 {
		t.Fatalf("only the old referrer tombstones: %+v", s)
	}
	if !e.blobExists(hash) {
		t.Fatal("blob shared with a young referrer must survive (max retention over referrers)")
	}
	if !e.attDeleted("a1") {
		t.Error("old referrer row must be tombstoned")
	}
}

// TestGCNoLiveBlobDeletion: the spec-03 sweep race — GC lists an old
// unreferenced blob while a concurrent upload references it (its ref row
// lands between mark and delete). The pre-delete re-check keeps the blob.
func TestGCNoLiveBlobDeletion(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	content := bytesOf(30)
	hash := attachmentHash(t, content)
	if _, err := e.store.Put(context.Background(), storage.BlobKey(model.DefaultOrgID, hash), bytesReader(content)); err != nil {
		t.Fatal(err)
	}
	// The concurrent upload: result + ref row appear during GC's storage
	// listing (after the mark scan, before the delete re-check).
	e.seed(seedSpec{testRunAgeDays: 1,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 1}}})
	racing := &listHook{inner: e.store, onList: func() {
		e.exec(`INSERT INTO testruns (id, project_id, lifecycle, created_at) VALUES ('L2', 'p1', 'finished', ?)`, e.ago(0))
		e.exec(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		        VALUES (abs(random()), 'r9', 'L2', 'p1', 'c1', 'late.json', 1, 'failed', ?)`, e.ago(0))
		e.exec(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		        VALUES (abs(random()), 'a9', 'p1', 'L2', 'r9', 'late.bin', 'application/octet-stream', ?, ?, ?, ?)`,
			len(content), hash, storage.BlobKey(model.DefaultOrgID, hash), e.ago(0))
	}}
	s, err := RunGC(context.Background(), e.d, racing, e.view, e.opts)
	if err != nil {
		t.Fatal(err)
	}
	if s.BlobsDeleted != 0 {
		t.Fatalf("a blob referenced at delete time must survive: %+v", s)
	}
	if !e.blobExists(hash) {
		t.Fatal("live blob was deleted — pre-delete re-check failed")
	}
}

// listHook delegates to the wrapped store, invoking onList during List
// (simulates concurrent activity mid-sweep).
type listHook struct {
	inner  storage.Storage
	onList func()
}

func (l *listHook) Put(ctx context.Context, k string, r io.Reader) (storage.Object, error) {
	return l.inner.Put(ctx, k, r)
}
func (l *listHook) Get(ctx context.Context, k string) (io.ReadCloser, error) {
	return l.inner.Get(ctx, k)
}
func (l *listHook) Exists(ctx context.Context, k string) (bool, error) { return l.inner.Exists(ctx, k) }
func (l *listHook) Delete(ctx context.Context, k string) error         { return l.inner.Delete(ctx, k) }
func (l *listHook) List(ctx context.Context, p string) ([]storage.Object, error) {
	l.onList()
	return l.inner.List(ctx, p)
}

// deleteHook wraps a store and fails the FIRST Delete of each key in
// failOnce (transient storage failure injection); later deletes pass
// through (the next sweep retries).
type deleteHook struct {
	inner    storage.Storage
	failOnce map[string]bool
}

func (h *deleteHook) Put(ctx context.Context, k string, r io.Reader) (storage.Object, error) {
	return h.inner.Put(ctx, k, r)
}
func (h *deleteHook) Get(ctx context.Context, k string) (io.ReadCloser, error) {
	return h.inner.Get(ctx, k)
}
func (h *deleteHook) Exists(ctx context.Context, k string) (bool, error) {
	return h.inner.Exists(ctx, k)
}
func (h *deleteHook) Delete(ctx context.Context, k string) error {
	if h.failOnce[k] {
		delete(h.failOnce, k)
		return fmt.Errorf("injected transient delete failure")
	}
	return h.inner.Delete(ctx, k)
}
func (h *deleteHook) List(ctx context.Context, p string) ([]storage.Object, error) {
	return h.inner.List(ctx, p)
}

// TestGCDryRunMutatesNothing.
func TestGCDryRunMutatesNothing(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	b := namedBytes("big.bin", 200)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 400}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"big.bin", "application/octet-stream", len(b), 400, "res.json"}},
	})
	e.seedFloorFillers() // keep-floor: L1 must fall outside the 2 newest org-wide
	e.opts.DryRun = true
	s := e.runGC()
	// Dry-run reports the phases it can decide independently. The sweep and
	// raw-walk read tombstone state, which a dry run does not apply, so
	// those counters are lower bounds (documented dry-run semantics).
	if s.AttachmentsTombstoned != 1 || s.ResultsDeleted != 1 || s.TestRunsDeleted != 1 {
		t.Fatalf("dry run must still report: %+v", s)
	}
	if e.attDeleted("a1") || e.rawPruned("r1") {
		t.Fatal("dry run must not tombstone")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns`); n != 3 { // L1 + the two floor fillers
		t.Fatalf("dry run must not delete testRuns, left %d", n)
	}
	if !e.blobExists(attachmentHash(t, b)) {
		t.Fatal("dry run must not delete blobs")
	}
}

// TestGCOrphanQuarantineFiles: no-result raw files (quarantine/context)
// purge at raw.failed of testRun age, not raw.passed.
func TestGCOrphanQuarantineFiles(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 100,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 100}},
	})
	// quarantine file, no results reference it
	key := "p/p1/l/L1/quarantine/broken.json"
	if _, err := e.store.Put(context.Background(), key, bytesReader([]byte("garbage"))); err != nil {
		t.Fatal(err)
	}
	e.exec(`INSERT INTO upload_files (id, batch_id, testrun_id, project_id, filename, version, content_hash, size, storage_key, status, created_at)
	        VALUES ('fq', 'b1', 'L1', 'p1', 'broken.json', 1, 'hq', 7, ?, 'quarantined', ?)`, key, e.ago(100))
	e.runGC()
	if _, err := e.store.Get(context.Background(), key); err != nil {
		t.Fatal("quarantine object must survive before raw.failed age (100d < 180d)")
	}
	// Advance past raw.failed: now it purges.
	e.fakeNow = e.fakeNow.Add(100 * 24 * time.Hour)
	e.runGC()
	if _, err := e.store.Get(context.Background(), key); err == nil {
		t.Fatal("quarantine object must purge at raw.failed age (200d > 180d)")
	}
	if n := e.count(`SELECT COUNT(*) FROM upload_files WHERE id = 'fq'`); n != 0 {
		t.Fatal("quarantined upload_files row must be deleted with its object")
	}
}

// TestGCRawRowSurvivesTransientDeleteFailure (add-storage-ops review):
// when a raw version Delete fails transiently, the upload_files row MUST
// survive — the row-delete only runs after every version delete
// succeeded. Otherwise the row dies while the object leaks forever
// (raw/ paths are outside the blob sweep). The next sweep retries.
func TestGCRawRowSurvivesTransientDeleteFailure(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	key := "p/p1/l/L1/raw/res.json-v1"
	e.seed(seedSpec{testRunAgeDays: 200,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 200}},
	})
	if _, err := e.store.Get(context.Background(), key); err != nil {
		t.Fatalf("seed: raw object must exist: %v", err)
	}
	hook := &deleteHook{inner: e.store, failOnce: map[string]bool{key: true}}
	s, err := RunGC(context.Background(), e.d, hook, e.view, e.opts)
	if err != nil {
		t.Fatal(err)
	}
	if s.Errors != 1 {
		t.Fatalf("injected delete failure must be counted: %+v", s)
	}
	if s.RawRowsDeleted != 0 {
		t.Fatalf("upload_files row must not die with a failed version delete: %+v", s)
	}
	if n := e.count(`SELECT COUNT(*) FROM upload_files WHERE filename = 'res.json'`); n != 1 {
		t.Fatalf("upload_files row must survive for the next sweep, left %d", n)
	}
	if _, err := e.store.Get(context.Background(), key); err != nil {
		t.Fatalf("raw object must still exist (delete failed): %v", err)
	}
	// Next sweep: the retry succeeds, object and row both go.
	s2 := e.runGC()
	if s2.RawRowsDeleted != 1 || s2.Errors != 0 {
		t.Fatalf("retry sweep must clean up: %+v", s2)
	}
	if n := e.count(`SELECT COUNT(*) FROM upload_files WHERE filename = 'res.json'`); n != 0 {
		t.Fatal("upload_files row must be deleted once every version delete succeeded")
	}
	if _, err := e.store.Get(context.Background(), key); err == nil {
		t.Fatal("raw object must be deleted on the retry sweep")
	}
}

// TestGCResultRowsOfLiveTestRunSurvive (add-storage-ops review):
// purgeResultRows carries the same lifecycle != 'live' guard as purgeRaw
// and purgeTestRunRows — a live testRun is still ingesting; its result rows
// survive the ladder purge regardless of age, then purge once finished.
func TestGCResultRowsOfLiveTestRunSurvive(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 400}},
	})
	e.seedFloorFillers() // keep-floor: L1 must fall outside the 2 newest org-wide
	e.exec(`UPDATE testruns SET lifecycle = 'live', finished_at = NULL WHERE id = 'L1'`)
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM test_results WHERE id = 'r1'`); n != 1 {
		t.Fatal("result row of a live testRun must survive the purge")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("live testRun must survive (existing guard)")
	}
	if e.rawPruned("r1") {
		t.Fatal("raw of a live testRun must not be pruned (existing guard)")
	}
	// Finish the testRun: the ladder applies on the next sweep.
	e.exec(`UPDATE testruns SET lifecycle = 'finished' WHERE id = 'L1'`)
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM test_results WHERE id = 'r1'`); n != 0 {
		t.Fatal("finished testRun's expired result row must purge")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("expired testRun row must purge once finished")
	}
}

// TestGCMetricsCounter: deleted blobs land in testorama_gc_deleted_blobs_total.
func TestGCMetricsCounter(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	m := obs.NewMetrics(nil, 0)
	e.opts.Metrics = m
	orphan := bytesOf(10)
	if _, err := e.store.Put(context.Background(), storage.BlobKey(model.DefaultOrgID, attachmentHash(t, orphan)), bytesReader(orphan)); err != nil {
		t.Fatal(err)
	}
	e.seed(seedSpec{testRunAgeDays: 1,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 1}}})
	e.runGC()
	if v := readGCBlobsTotal(t, m); v != 1 {
		t.Fatalf("gc_deleted_blobs_total = %v, want 1", v)
	}
}

// purgeAttachments carries the same lifecycle != 'live' guard as purgeRaw,
// purgeResultRows and purgeTestRunRows: a live testRun is still ingesting —
// its attachment refs must not be tombstoned mid-run (and the blobs swept)
// once stored_at crosses the attachments.large gate, e.g. on a soak or
// long manual lane. The next sweep after it finishes takes them.
func TestGCAttachmentsOfLiveTestRunSurvive(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	// One large attachment (over the tiny-world 128B large gate), well
	// past attachments_large_days on a testRun that is still live.
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file   string
			status string
			age    int
		}{{"res.json", "passed", 400}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"video.webm", "video/webm", 300, 400, "res.json"}},
	})
	e.exec(`UPDATE testruns SET lifecycle = 'live', finished_at = NULL WHERE id = 'L1'`)
	s := e.runGC()
	if s.AttachmentsTombstoned != 0 {
		t.Fatalf("attachments tombstoned = %d, want 0 (live testRun)", s.AttachmentsTombstoned)
	}
	// The blob object must survive too: the tombstone never landed, so
	// the mark-and-sweep still sees the live ref (the gcEnv world has no
	// ledger rows — RunGC never reconciles; the tombstone's decrement is
	// a guarded no-op there).
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE deleted_at IS NULL`); n != 1 {
		t.Fatal("the live testRun's attachment ref must survive the sweep")
	}
	// Finish the testRun: the next sweep applies the ladder.
	e.exec(`UPDATE testruns SET lifecycle = 'finished', finish_reason = 'explicit',
	        finished_at = ? WHERE id = 'L1'`, e.ago(0))
	s = e.runGC()
	if s.AttachmentsTombstoned != 1 {
		t.Fatalf("attachments tombstoned after finish = %d, want 1", s.AttachmentsTombstoned)
	}
	if n := e.count(`SELECT COUNT(*) FROM attachments WHERE deleted_at IS NULL`); n != 0 {
		t.Fatal("the finished testRun's expired attachment must tombstone")
	}
}
