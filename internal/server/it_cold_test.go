package server_test

// it_cold_test.go — the server over two roots (openspec
// add-cold-storage-tier): every byte reader serves a cold object, a member
// by one ranged read; a cold hash uploaded again reports no dedup; the
// manual delete covers both roots; the setting does not move while objects
// are cold; a cold root that is gone answers an error and the boot says so.
//
// THE COLD ROOT AWAY (openspec fix-cold-read-503, lot 1; the storage letter
// "A request the cold root cannot serve answers its own 503"): a request
// that needs the cold storage while it is away (unset, unmounted or
// refusing) answers the one error writer's 503 storage-cold-unavailable —
// no Retry-After, no-store, no ETag, nothing of the cause — flags nothing,
// loses nothing, and is served again once the root is back; a slow cold root
// keeps its 503 storage-slow with Retry-After; the condition is logged at
// ERROR once a minute with its cause, and a caller who left is not an
// outage; the manual delete gives the same answer while the root is away or
// refuses its listing, and deletes nothing then. The cells and the mutants
// each reds:
//
//	S1 TestColdUnavailableS1ReadsIT           M1 the writer's case removed (the 500); M2 absent answering ErrNotFound for an unavailable root (the 404 and a flag)
//	S2 TestColdUnavailableS2SlowColdRootIT    M3 the cold case placed before the verdicts
//	S3 TestColdUnavailableS3ManualDeleteIT, TestColdK18ManualDeleteRootUnsetIT (the unset leg)
//	                                          M4 the wrap of the marker's look removed; M4b the wrap of the cold listing removed (the 500 when refusing)
//	S4 TestColdUnavailableS4OneLineAMinuteIT  M5 a line per read; M6 no line; M7 one line for the life of the process
//	S5 the body: every S1 and S4 leg's exact envelope and its leak check   M8 the cause appended to the message
//	S6 TestColdUnavailableS6WhatIsNotColdIT   M9 the writer's default turned into the 503; M10 absent answering ErrColdUnavailable while the marker stands
//	S7 TestColdUnavailableS7CallerLeftIT      M19 the exclusion removed
//
// A RUN FILE AND A COMMENT'S FILE (lot 2; the storage letter "A run file and
// a comment's file answer their read by cause"): the two routes answered 404
// "pruned or missing" on ANY failed open; they answer by cause, by the law
// the report's attachment read has had: gone or corrupt keeps the route's own
// 404, a caller who left gets nothing, everything else is the one error
// writer's. The cells and the mutants each reds:
//
//	L1 TestColdUnavailableL1FilesAwayIT       M14 either route's fold restored (the 404)
//	L2 TestColdUnavailableL2FilesSlowIT       M14; M15 the run file's error passed through the ingest's internalErr (the 429)
//	L3 TestColdUnavailableL3FilesGoneIT       M16 the placeholder arm removed
//	L4 TestColdUnavailableL4FilesCallerLeftIT M17 the departure sent to the writer
//
// THE STAGING: each root below the pair is a hookedRoot (readFailureStore's
// shape over the tally): a cell's hook answers the ops it names — the S3's
// own shape of a slow verdict, a refusal of the cold listing, a park until
// the caller leaves — and everything else delegates. The three ways of being
// away are staged on the cold directory itself: moved aside with an empty
// one in its place (an unmounted disk: no marker, no object), mode 0 (a
// refusing root), the setting dropped (unset: a second server over the hot
// root alone). The log is read through readLogCapture, installed before the
// servers take slog.Default. Sequential cells only: slog's default is the
// process's.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

type coldIT struct {
	*env
	cfg     *config.Config
	pair    storage.Storage
	hot     *hookedRoot
	cold    *hookedRoot
	coldDir string
	logs    *readLogCapture // the cells that read the writer's lines; nil otherwise
}

// hookedRoot wraps one root below the pair: a read, a head or a listing a
// cell names answers what the cell's hook decides and everything else
// delegates (readFailureStore's shape over serverTally: the tally keeps
// counting, and the stored capability is carried so the Reader's pack read
// meets the hook and never walks past it to the backend).
type hookedRoot struct {
	*serverTally
	mu   sync.Mutex
	hook func(ctx context.Context, op, key string) error // nil: delegate
}

var _ storage.Stored = (*hookedRoot)(nil)

func newHookedRoot(fs *storage.FS) *hookedRoot {
	return &hookedRoot{serverTally: &serverTally{Storage: fs}}
}

func (h *hookedRoot) Unwrap() storage.Storage { return h.serverTally }

// setHook installs the hook (nil: every call delegates again).
func (h *hookedRoot) setHook(hook func(ctx context.Context, op, key string) error) {
	h.mu.Lock()
	h.hook = hook
	h.mu.Unlock()
}

func (h *hookedRoot) fail(ctx context.Context, op, key string) error {
	h.mu.Lock()
	hook := h.hook
	h.mu.Unlock()
	if hook == nil {
		return nil
	}
	return hook(ctx, op, key)
}

func (h *hookedRoot) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := h.fail(ctx, "get", key); err != nil {
		return nil, err
	}
	return h.serverTally.Get(ctx, key)
}

func (h *hookedRoot) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	if err := h.fail(ctx, "get range", key); err != nil {
		return nil, err
	}
	return h.serverTally.GetRange(ctx, key, offset, length)
}

func (h *hookedRoot) Exists(ctx context.Context, key string) (bool, error) {
	if err := h.fail(ctx, "head", key); err != nil {
		return false, err
	}
	return h.serverTally.Exists(ctx, key)
}

func (h *hookedRoot) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	if err := h.fail(ctx, "list", prefix); err != nil {
		return nil, err
	}
	return h.serverTally.List(ctx, prefix)
}

func newColdIT(t *testing.T) *coldIT {
	t.Helper()
	return newColdITLogged(t, nil)
}

// newColdITLogged is newColdIT with the server's logger captured: the
// capture is installed before anything takes slog.Default.
func newColdITLogged(t *testing.T, logs *readLogCapture) *coldIT {
	t.Helper()
	if logs != nil {
		prev := slog.Default()
		slog.SetDefault(slog.New(logs))
		t.Cleanup(func() { slog.SetDefault(prev) })
	}
	dir := envTempDir(t)
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	open := func(name string) (*storage.FS, *hookedRoot) {
		fs, ferr := storage.NewFS(filepath.Join(dir, name))
		if ferr != nil {
			t.Fatalf("open storage: %v", ferr)
		}
		return fs, newHookedRoot(fs)
	}
	hotFS, hot := open("objects")
	_, cold := open("cold")
	pair := storage.NewTiered(hot, cold, "fs")
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		StorageColdURL:     "fs://" + filepath.Join(dir, "cold"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits:             config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10},
	}
	svc := ingest.NewService(d, pair, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
		PackCeiling:        64 << 10,
	})
	srv := server.New(cfg, d, pair, svc, nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	return &coldIT{env: &env{ts: ts, srv: srv, dbh: d, store: hotFS, svc: svc, client: ts.Client()},
		cfg: cfg, pair: pair, hot: hot, cold: cold, coldDir: filepath.Join(dir, "cold"), logs: logs}
}

func (e *coldIT) sql(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(q), args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// sweep runs the gc job's sweep days from now.
func (e *coldIT) sweep(t *testing.T, days int) *ops.GCSummary {
	t.Helper()
	later := time.Now().Add(time.Duration(days) * 24 * time.Hour)
	view := ops.RetentionView{Global: ops.DefaultLadder(), Projects: map[string]ops.ProjectRetention{}, ColdAfterDays: 14}
	s, err := ops.RunGC(context.Background(), e.dbh, e.pair, view, ops.GCOptions{Now: func() time.Time { return later }})
	if err != nil {
		t.Fatalf("gc: %v", err)
	}
	return s
}

// coldRun uploads one failed result with a packed attachment and a blob
// one, and finishes the run.
func (e *coldIT) coldRun(t *testing.T, ref string) (runID string, small, large []byte) {
	t.Helper()
	small, large = packPNG(31, 6<<10), packPNG(32, 90<<10)
	result := bytes.Replace(packResultWith(7, [][3]string{{"small", "s.png", "image/png"}, {"large", "l.png", "image/png"}}),
		[]byte(`"status":"passed"`), []byte(`"status":"failed"`), 1)
	resp, body := e.postMultipart(t, "/api/v1/projects/p1/uploads",
		map[string][]byte{"07-result.json": result, "s.png": small, "l.png": large}, map[string]string{"X-Testrun-Ref": ref})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	runID = body["testrunId"].(string)
	e.sql(t, `UPDATE testruns SET lifecycle = 'finished' WHERE id = ?`, runID)
	return runID, small, large
}

func (e *coldIT) keys(t *testing.T, st storage.Storage) (n int) {
	t.Helper()
	objs, err := st.List(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range objs {
		if storage.IsPackKey(o.Key) || strings.Contains(o.Key, "/blobs/") {
			n++
		}
	}
	return n
}

// lockedLog is a log sink other servers' planes may write while it is read.
type lockedLog struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (l *lockedLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.Write(p)
}

func (l *lockedLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

func (l *lockedLog) Reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf.Reset()
}

// --- the cold root away (openspec fix-cold-read-503, lot 1) ---------------

// R3's envelope, exact: the two sentences the writer answers, and its ERROR
// line (R5).
const (
	coldMessage  = "the cold storage that holds older files is not available right now; the request was not served"
	coldGuidance = "try again once it is back; if this lasts, tell whoever runs this Testorama: the cold storage is unset, not mounted or wrong"
	coldBody     = `{"status":503,"error":"storage-cold-unavailable","message":"` + coldMessage + `","guidance":"` + coldGuidance + `"}` + "\n"
	coldLine     = "storage: the cold storage is away: a request that needed it was not served"
)

// assertColdAnswer reads R3's envelope off the wire: 503, the code, the two
// sentences byte for byte, no Retry-After, no-store, no ETag — and none of
// the secrets (the cold root's path, the storage's own text) in the body
// (S5).
func assertColdAnswer(t *testing.T, where string, status int, hdr http.Header, body []byte, secrets ...string) {
	t.Helper()
	t.Logf("%s: the answer on the wire: status=%d headers=%v body=%q", where, status, hdr, body)
	if status != http.StatusServiceUnavailable {
		t.Errorf("%s: status %d, want 503 (a cold root that is away is the writer's own answer, never the opaque 500)", where, status)
	}
	if string(body) != coldBody {
		t.Errorf("%s: the envelope's bytes moved:\n got %q\nwant %q", where, body, coldBody)
	}
	if ra := hdr.Get("Retry-After"); ra != "" {
		t.Errorf("%s: Retry-After = %q, want none (someone has to mount the disk: no seconds are invented)", where, ra)
	}
	if cc := hdr.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("%s: Cache-Control = %q, want no-store", where, cc)
	}
	if et := hdr.Get("ETag"); et != "" {
		t.Errorf("%s: ETag = %q, want none on an error answer", where, et)
	}
	for _, s := range secrets {
		if s != "" && strings.Contains(string(body), s) {
			t.Errorf("%s: the answer carries the cause %q (a path, a bucket, the storage's own text never reach it)", where, s)
		}
	}
}

// ledger is the cold-relevant ledger as one deterministic string: every
// blob's and every pack's place and flag.
func (e *coldIT) ledger(t *testing.T) string {
	t.Helper()
	return e.ledgerRows(t, `SELECT hash, place, missing_at FROM blobs ORDER BY hash`, "blob") +
		e.ledgerRows(t, `SELECT storage_key, place, missing_at FROM raw_packs ORDER BY storage_key`, "pack")
}

// ledgerRows answers the query's rows as "<kind> <key> <place> <flag>" lines.
func (e *coldIT) ledgerRows(t *testing.T, q, kind string) string {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var b strings.Builder
	for rows.Next() {
		var key, place string
		var missing int64
		if err := rows.Scan(&key, &place, &missing); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&b, "%s %s %s %d\n", kind, key, place, missing)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// coldFixture is one run whose pack and blobs the sweep moved to the cold
// root: the member (small, packed) and the blob (large), each readable on
// the three roads.
type coldFixture struct {
	runID, result        string
	smallRef, largeRef   string
	smallHash, largeHash string
	small, large         []byte
}

type coldRoad struct {
	name  string
	path  string
	bytes []byte
}

func (f coldFixture) roads() []coldRoad {
	member := attRow{hash: f.smallHash, ref: f.smallRef, result: f.result}
	blob := attRow{hash: f.largeHash, ref: f.largeRef, result: f.result}
	return []coldRoad{
		{"the mount, a pack member", fmt.Sprintf(mountPath, f.runID, f.smallHash), f.small},
		{"the mount, a blob", fmt.Sprintf(mountPath, f.runID, f.largeHash), f.large},
		{"the API's stream, a pack member", apiAttachmentPath("p1", f.runID, member), f.small},
		{"the API's stream, a blob", apiAttachmentPath("p1", f.runID, blob), f.large},
		{"/files, a pack member", "/files/" + f.smallRef, f.small},
		{"/files, a blob", "/files/" + f.largeRef, f.large},
	}
}

// coldFixture uploads the run and sweeps its pack and blobs to the cold
// root; every road answers 200 before anything is staged.
func (e *coldIT) coldFixture(t *testing.T, ref string) coldFixture {
	t.Helper()
	runID, small, large := e.coldRun(t, ref)
	f := coldFixture{runID: runID, result: firstResult(t, e.env, runID),
		small: small, large: large, smallHash: hashHex(small), largeHash: hashHex(large),
		smallRef: attachmentRef(t, e.env, runID, hashHex(small)), largeRef: attachmentRef(t, e.env, runID, hashHex(large))}
	if !storage.IsPackRef(f.smallRef) || storage.IsPackRef(f.largeRef) {
		t.Fatalf("shapes: %s, %s", f.smallRef, f.largeRef)
	}
	s := e.sweep(t, 20)
	if s.ColdErrors != 0 || s.ColdMovedPacks == 0 || s.ColdMovedBlobs < 1 {
		t.Fatalf("summary: %+v", s)
	}
	if hot, cold := e.keys(t, e.hot.Storage), e.keys(t, e.cold.Storage); hot != 0 || cold == 0 {
		t.Fatalf("after the move: %d hot objects, %d cold", hot, cold)
	}
	for _, r := range f.roads() {
		if status, _, body := getRaw(t, e.env, r.path); status != 200 || !bytes.Equal(body, r.bytes) {
			t.Fatalf("cold %s = %d, %d bytes; want 200 and the fixture's %d bytes", r.path, status, len(body), len(r.bytes))
		}
	}
	return f
}

// away makes the cold root away one of the three ways (design section 5:
// "away" is each of unset, unmounted and refusing); back undoes it. Unset
// is a second server (unsetServer), not a state of this one.
func (e *coldIT) away(t *testing.T, how string) {
	t.Helper()
	switch how {
	case "unmounted":
		if err := os.Rename(e.coldDir, e.coldDir+".aside"); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(e.coldDir, 0o700); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = e.back(t, how) })
	case "refusing":
		if err := os.Chmod(e.coldDir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = e.back(t, how) })
	default:
		t.Fatalf("away: %q", how)
	}
}

func (e *coldIT) back(t *testing.T, how string) error {
	t.Helper()
	switch how {
	case "unmounted":
		if err := os.RemoveAll(e.coldDir); err != nil {
			return err
		}
		return os.Rename(e.coldDir+".aside", e.coldDir)
	case "refusing":
		// 0700: the cold root's own directory, the mode storage.NewFS gave it
		// (a directory must be traversable for the test to read it back)
		return os.Chmod(e.coldDir, 0o700) //nolint:gosec // G302: the test's own temp storage root restored to its directory mode, never a file (fix-lint-gosec, R-LG-3)
	}
	return fmt.Errorf("back: %q", how)
}

// unsetServer boots a second server over the hot root alone (the setting
// gone), on the env's database.
func (e *coldIT) unsetServer(t *testing.T) *env {
	t.Helper()
	cfg := *e.cfg
	cfg.StorageColdURL = ""
	srv := server.New(&cfg, e.dbh, e.hot, ingest.NewService(e.dbh, e.hot, ingest.Options{}), nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
	})
	return &env{ts: ts, srv: srv, dbh: e.dbh, store: e.store, svc: e.svc, client: ts.Client()}
}

// deleteStorageRaw issues the manual delete and answers the wire whole.
func deleteStorageRaw(t *testing.T, e *env, runID string) (int, http.Header, []byte) {
	t.Helper()
	req := mustRequest(t, http.MethodDelete, e.ts.URL+"/api/v1/projects/p1/testruns/"+runID+"/storage", nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, raw
}

// objectsUnder counts the objects a root holds under a prefix.
func objectsUnder(t *testing.T, st storage.Storage, prefix string) int {
	t.Helper()
	objs, err := st.List(context.Background(), prefix)
	if err != nil {
		t.Fatalf("list %s: %v", prefix, err)
	}
	n := 0
	for _, o := range objs {
		if strings.HasPrefix(o.Key, prefix+"/") {
			n++
		}
	}
	return n
}

// release the holds on a run's attachments, so a manual delete that ran
// would take the pack too (K18's shape): a refusal then leaves the count
// visibly whole.
func (e *coldIT) releaseHolds(t *testing.T, runID string) {
	t.Helper()
	e.sql(t, `UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ?`, runID)
}

// movableClock is a cell's clock over the writer's minute: the bridge
// (server.SetColdLogClock) hands its Now to the server.
type movableClock struct {
	mu sync.Mutex
	at time.Time
}

func (c *movableClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *movableClock) advance(d time.Duration) {
	c.mu.Lock()
	c.at = c.at.Add(d)
	c.mu.Unlock()
}

// coldLines answers the captured records at level whose text carries the
// writer's cold storage line.
func coldLines(logs *readLogCapture, level slog.Level) []string {
	logs.mu.Lock()
	defer logs.mu.Unlock()
	var out []string
	for _, r := range logs.records {
		if r.Level == level && strings.Contains(r.Message, coldLine) {
			out = append(out, recordText(r))
		}
	}
	return out
}

// S1 — the reads: with the cold root away (unmounted, refusing, unset),
// every road the report's attachment read streams from — the mount, the
// API's result-scoped stream and /files — answers R3's envelope for a pack
// member and for a blob: 503 storage-cold-unavailable, the two sentences,
// no Retry-After, no-store, no ETag, nothing of the cause (S5); the ledger
// is unchanged (no flag, every place as before) and the same bytes are
// served with 200 once the root is back. BEFORE the cure every leg answered
// the opaque 500. Mutants: the writer's case removed (reds on the status);
// absent answering ErrNotFound for an unavailable root (reds on the 404 and
// on the flag).
func TestColdUnavailableS1ReadsIT(t *testing.T) {
	for _, how := range []string{"unmounted", "refusing", "unset"} {
		t.Run(how, func(t *testing.T) {
			e := newColdIT(t)
			f := e.coldFixture(t, "ci#s1-"+how)
			before := e.ledger(t)
			srv := e.env
			if how == "unset" {
				srv = e.unsetServer(t)
			} else {
				e.away(t, how)
			}
			for _, r := range f.roads() {
				status, hdr, body := getRaw(t, srv, r.path)
				assertColdAnswer(t, how+", "+r.name, status, hdr, body, e.coldDir, "permission denied")
			}
			if after := e.ledger(t); after != before {
				t.Errorf("%s: the ledger moved under the outage:\nbefore:\n%safter:\n%s", how, before, after)
			}
			// The root back: the same bytes, on every road.
			if how != "unset" {
				if err := e.back(t, how); err != nil {
					t.Fatal(err)
				}
			}
			for _, r := range f.roads() {
				status, _, body := getRaw(t, e.env, r.path)
				if status != 200 || !bytes.Equal(body, r.bytes) {
					t.Errorf("%s, the root back: %s = %d, %d bytes; want 200 and the fixture's %d bytes", how, r.path, status, len(body), len(r.bytes))
				}
			}
			if after := e.ledger(t); after != before {
				t.Errorf("%s: the ledger moved once the root was back:\nbefore:\n%safter:\n%s", how, before, after)
			}
		})
	}
}

// S2 — a slow cold root: the cold root answering the storage's slow verdict
// (the S3's own shape, on every op it is asked) keeps the one error writer's
// read answer, 503 storage-slow with Retry-After, on S1's roads and on the
// manual delete: waiting cures it. Green on the base too. Mutant: the cold
// case asked before the storage's verdicts (reds on the code).
func TestColdUnavailableS2SlowColdRootIT(t *testing.T) {
	e := newColdIT(t)
	f := e.coldFixture(t, "ci#s2")
	slow := func(_ context.Context, op, key string) error { return slowVerdict(op, key, storage.ClassServer) }
	e.cold.setHook(slow)
	for _, r := range f.roads() {
		status, hdr, body := getRaw(t, e.env, r.path)
		assertSlowAnswer(t, "the slow cold root, "+r.name, storage.ClassServer, status, hdr, body)
	}
	status, hdr, body := deleteStorageRaw(t, e.env, f.runID)
	assertSlowAnswer(t, "the slow cold root, the manual delete", storage.ClassServer, status, hdr, body)
	e.cold.setHook(nil)
	if status, _, _ := getRaw(t, e.env, "/files/"+f.largeRef); status != 200 {
		t.Fatalf("the root answering again: /files = %d, want 200", status)
	}
}

// S3 — the manual delete: one answer for one condition (R6). With the root
// away (unmounted, refusing; the unset leg is
// TestColdK18ManualDeleteRootUnsetIT) a run with a cold pack answers R3's
// envelope; with the marker standing and only the cold listing refused, a
// run with a cold pack and a run without one answer it too (the marker's
// look passes, the listing is the cold root refusing). No object leaves
// either root. BEFORE the cure the unmounted leg answered 500 (the bare
// sentinel at the writer's default), the refusing legs and both listing
// legs the opaque 500. Mutants: the wrap of the marker's look removed (reds
// on the refusing leg's 500); the wrap of the cold listing removed (reds
// on the listing legs' 500).
func TestColdUnavailableS3ManualDeleteIT(t *testing.T) {
	for _, how := range []string{"unmounted", "refusing"} {
		t.Run(how+", a run with a cold pack", func(t *testing.T) {
			e := newColdIT(t)
			f := e.coldFixture(t, "ci#s3-"+how)
			e.releaseHolds(t, f.runID)
			prefix := "p/p1/l/" + f.runID
			before := map[string]int{"hot": objectsUnder(t, e.hot.Storage, prefix), "cold": objectsUnder(t, e.cold.Storage, prefix)}
			e.away(t, how)
			status, hdr, body := deleteStorageRaw(t, e.env, f.runID)
			assertColdAnswer(t, how+", the manual delete", status, hdr, body, e.coldDir, "permission denied")
			if err := e.back(t, how); err != nil {
				t.Fatal(err)
			}
			after := map[string]int{"hot": objectsUnder(t, e.hot.Storage, prefix), "cold": objectsUnder(t, e.cold.Storage, prefix)}
			if after["hot"] != before["hot"] || after["cold"] != before["cold"] || before["cold"] == 0 {
				t.Errorf("%s: the objects under the run moved: before %v, after %v", how, before, after)
			}
		})
	}
	for _, with := range []bool{true, false} {
		name := "the cold listing refused, a run without a cold pack"
		if with {
			name = "the cold listing refused, a run with a cold pack"
		}
		t.Run(name, func(t *testing.T) {
			e := newColdIT(t)
			f := e.coldFixture(t, "ci#s3-list")
			runID := f.runID
			if !with {
				// A run uploaded after the sweep: its pack is hot, so the
				// marker is never looked at; only the listing can refuse.
				runID, _, _ = e.coldRun(t, "ci#s3-list-nopack")
				var place string
				if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
					`SELECT place FROM raw_packs WHERE testrun_id = ?`), runID).Scan(&place); err != nil || place != "hot" {
					t.Fatalf("the second run's pack: place %q, %v; want hot", place, err)
				}
			}
			e.releaseHolds(t, runID)
			prefix := "p/p1/l/" + runID
			before := map[string]int{"hot": objectsUnder(t, e.hot.Storage, prefix), "cold": objectsUnder(t, e.cold.Storage, prefix)}
			if with && before["cold"] == 0 {
				t.Fatalf("nothing cold under the run: %v", before)
			}
			// The marker stands; only the cold listing refuses.
			e.cold.setHook(func(_ context.Context, op, key string) error {
				if op == "list" {
					return fmt.Errorf("storage: list %q: %w", key, os.ErrPermission)
				}
				return nil
			})
			status, hdr, body := deleteStorageRaw(t, e.env, runID)
			assertColdAnswer(t, name, status, hdr, body, "permission denied")
			e.cold.setHook(nil)
			after := map[string]int{"hot": objectsUnder(t, e.hot.Storage, prefix), "cold": objectsUnder(t, e.cold.Storage, prefix)}
			if after["hot"] != before["hot"] || after["cold"] != before["cold"] {
				t.Errorf("%s: the objects under the run moved: before %v, after %v", name, before, after)
			}
		})
	}
}

// S4 — the log (R5): three cold reads inside a minute while the root
// refuses write ONE ERROR line, and it carries the cause; a read after the
// minute writes one more. No answer holds the cause (S5). BEFORE the cure
// every read wrote its own "internal error" line and no line named the cold
// storage. Mutants: a line per read (reds on the count after three reads);
// no line (reds on the first count); one line for the life of the process
// (reds on the count after the minute).
func TestColdUnavailableS4OneLineAMinuteIT(t *testing.T) {
	logs := &readLogCapture{}
	e := newColdITLogged(t, logs)
	f := e.coldFixture(t, "ci#s4")
	e.away(t, "refusing")
	clock := &movableClock{at: time.Now()}
	server.SetColdLogClock(e.srv, clock.Now)

	read := func(i int) {
		status, hdr, body := getRaw(t, e.env, "/files/"+f.largeRef)
		assertColdAnswer(t, fmt.Sprintf("read %d", i), status, hdr, body, e.coldDir, "permission denied")
	}
	for i := 1; i <= 3; i++ {
		read(i)
		clock.advance(10 * time.Second)
	}
	lines := coldLines(logs, slog.LevelError)
	if len(lines) != 1 {
		t.Errorf("%d cold storage line(s) for three reads inside a minute, want one:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	for _, line := range lines {
		if !strings.Contains(line, "permission denied") {
			t.Errorf("the line carries no cause: %q", line)
		}
	}
	// After the minute: one more.
	clock.advance(61 * time.Second)
	read(4)
	if lines := coldLines(logs, slog.LevelError); len(lines) != 2 {
		t.Errorf("%d cold storage line(s) after the read past the minute, want two:\n%s", len(lines), strings.Join(lines, "\n"))
	}
	// Inside the minute again: nothing more.
	clock.advance(5 * time.Second)
	read(5)
	if lines := coldLines(logs, slog.LevelError); len(lines) != 2 {
		t.Errorf("%d cold storage line(s) for a fifth read inside the new minute, want two", len(lines))
	}
}

// S6 — what is not cold (R7): an object in neither root while the cold
// root's marker stands is a miss as before: the placeholder 404, and the
// reader flags the row (a blob) or the pack (a member). An error of the hot
// root keeps its own answer: the opaque 500 with its correlation id and one
// ERROR line. Green on the base too. Mutants: the writer's default turned
// into the 503 (reds on the second leg); absent answering
// ErrColdUnavailable while the marker stands (reds on the first leg's 503).
func TestColdUnavailableS6WhatIsNotColdIT(t *testing.T) {
	t.Run("an object in neither root, the marker standing", func(t *testing.T) {
		e := newColdIT(t)
		f := e.coldFixture(t, "ci#s6-gone")
		packKey, _, ok := storage.PackRefParts(f.smallRef)
		if !ok {
			t.Fatalf("%s names no pack member", f.smallRef)
		}
		// Removed behind the ledger's back, through the storage API.
		for _, key := range []string{f.largeRef, packKey} {
			if err := e.cold.Delete(context.Background(), key); err != nil {
				t.Fatalf("remove %s: %v", key, err)
			}
		}
		for _, r := range []coldRoad{
			{"the mount, a pack member", fmt.Sprintf(mountPath, f.runID, f.smallHash), nil},
			{"the mount, a blob", fmt.Sprintf(mountPath, f.runID, f.largeHash), nil},
		} {
			status, hdr, body := getRaw(t, e.env, r.path)
			assertPlaceholder(t, "in neither root, "+r.name, status, hdr, body)
		}
		if status, _, _ := getRaw(t, e.env, "/files/"+f.largeRef); status != http.StatusNotFound {
			t.Errorf("/files of the blob in neither roots = %d, want the storage miss 404", status)
		}
		var blobFlag, packFlag int64
		if err := e.dbh.Read.QueryRowContext(context.Background(), `SELECT missing_at FROM blobs WHERE hash = ?`, f.largeHash).Scan(&blobFlag); err != nil {
			t.Fatal(err)
		}
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(`SELECT missing_at FROM raw_packs WHERE storage_key = ?`), packKey).Scan(&packFlag); err != nil {
			t.Fatal(err)
		}
		if blobFlag == 0 || packFlag == 0 {
			t.Errorf("a miss with the marker standing is flagged as before: blob missing_at %d, pack missing_at %d; want both set", blobFlag, packFlag)
		}
	})

	t.Run("an error of the hot root", func(t *testing.T) {
		e := newColdIT(t)
		e.coldFixture(t, "ci#s6-hot") // the pair with its cold root whole and marked
		runID, _, large := e.coldRun(t, "ci#s6-hot-run")
		ref := attachmentRef(t, e.env, runID, hashHex(large))
		if storage.IsPackRef(ref) {
			t.Fatalf("%s names a pack member, want a blob key", ref)
		}
		e.hot.setHook(func(_ context.Context, op, key string) error {
			if op == "get" && key == ref {
				return fmt.Errorf("storage: open %q: %w", ref, os.ErrPermission)
			}
			return nil
		})
		status, hdr, body := getRaw(t, e.env, "/files/"+ref)
		assertInternalAnswer(t, "the hot root's error, /files", status, hdr, body)
		status, hdr, body = getRaw(t, e.env, fmt.Sprintf(mountPath, runID, hashHex(large)))
		assertInternalAnswer(t, "the hot root's error, the mount", status, hdr, body)
		e.hot.setHook(nil)
	})
}

// S7 — the caller left (R2): a /files read and a manual delete whose
// request ends during the look at a HEALTHY cold root (the marker stands)
// write no cold storage line — a departure is not an outage, and it does
// not use the minute: a real outage right after writes its line. On the
// base the outage's half reds: no line names the cold storage. Mutant: the
// exclusion removed (reds on the departure's line, and on the outage's).
func TestColdUnavailableS7CallerLeftIT(t *testing.T) {
	logs := &readLogCapture{}
	e := newColdITLogged(t, logs)
	f := e.coldFixture(t, "ci#s7")

	// A hot blob removed from the hot root behind the ledger's back: its
	// row says hot, the hot read misses, and the second look asks the cold
	// root — where the request ends.
	runID, _, large := e.coldRun(t, "ci#s7-hot")
	ref := attachmentRef(t, e.env, runID, hashHex(large))
	if err := e.hot.Delete(context.Background(), ref); err != nil {
		t.Fatal(err)
	}
	// depart serves one request whose context ends while the store is still
	// answering: the handler itself (the middleware chain included), never
	// the network's own reading of a closed connection. entered is closed
	// by the hook that parks, one channel per departure.
	var entered chan struct{}
	depart := func(method, path string) {
		t.Helper()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		req := mustRequest(t, method, e.ts.URL+path, nil).WithContext(ctx)
		rec := &writeRecorder{hdr: http.Header{}}
		done := make(chan struct{})
		go func() {
			defer close(done)
			e.srv.Handler().ServeHTTP(rec, req)
		}()
		<-entered
		cancel()
		<-done
	}
	entered = make(chan struct{})
	e.cold.setHook(func(ctx context.Context, op, key string) error {
		if op == "get" && key == ref {
			close(entered)
			<-ctx.Done() // the cold root answers only once the caller is gone
			return ctx.Err()
		}
		return nil
	})
	depart(http.MethodGet, "/files/"+ref)
	if n := len(coldLines(logs, slog.LevelError)); n != 0 {
		t.Errorf("%d cold storage line(s) for a /files read whose caller left a healthy cold root, want none:\n%s", n, strings.Join(coldLines(logs, slog.LevelError), "\n"))
	}

	// The manual delete whose request ends during the cold listing (the
	// marker's look passed: the root is healthy).
	e.releaseHolds(t, f.runID)
	entered = make(chan struct{})
	e.cold.setHook(func(ctx context.Context, op, key string) error {
		if op == "list" {
			close(entered)
			<-ctx.Done()
			return ctx.Err()
		}
		return nil
	})
	depart(http.MethodDelete, "/api/v1/projects/p1/testruns/"+f.runID+"/storage")
	if n := len(coldLines(logs, slog.LevelError)); n != 0 {
		t.Errorf("%d cold storage line(s) for a manual delete whose caller left a healthy cold root, want none:\n%s", n, strings.Join(coldLines(logs, slog.LevelError), "\n"))
	}
	if n := objectsUnder(t, e.cold.Storage, "p/p1/l/"+f.runID); n == 0 {
		t.Fatalf("the departed delete emptied the cold root under the run")
	}
	// The departures' records dropped: the outage's line is counted alone.
	logs.mu.Lock()
	logs.records = nil
	logs.mu.Unlock()

	// A real outage right after: its line.
	e.cold.setHook(nil)
	e.away(t, "refusing")
	status, hdr, body := getRaw(t, e.env, "/files/"+f.largeRef)
	assertColdAnswer(t, "the real outage, /files", status, hdr, body, e.coldDir, "permission denied")
	if lines := coldLines(logs, slog.LevelError); len(lines) != 1 {
		t.Errorf("%d cold storage line(s) for the real outage right after the departures, want one (a departure never used the minute):\n%s", len(lines), strings.Join(lines, "\n"))
	}
}

// --- a run file and a comment's file (openspec fix-cold-read-503, lot 2) ---

// The two routes' own 404s, byte for byte as they stood before the cure
// (recorded on the base): a file that is gone keeps them.
const (
	runFileGoneBody = `{"status":404,"error":"run-artifact-unavailable","message":"the run attachment blob is pruned or missing from storage","guidance":"retention may have removed the underlying object"}` + "\n"
	commentGoneBody = `{"error":"comment-attachment-unavailable","guidance":"the comment's attachment list marks it missing (retention may have removed the object)","message":"the attachment blob is pruned or missing from storage","status":404}` + "\n"
)

// coldFile is one road of the two routes: its path, the bytes it serves, the
// object its open asks the root for (the pack for a member) and the 404 the
// route keeps for a file that is gone.
type coldFile struct {
	name, path, key, gone string
	bytes                 []byte
}

// coldFilesFixture is a run with two run files (a pack member and a blob) and
// a comment with a file, every object of them moved to the cold root by the
// sweep and each road answering 200 before anything is staged.
func (e *coldIT) coldFilesFixture(t *testing.T, ref string) []coldFile {
	t.Helper()
	runID, small, large := e.coldRun(t, ref)
	smallRef, largeRef := attachmentRef(t, e.env, runID, hashHex(small)), attachmentRef(t, e.env, runID, hashHex(large))
	packKey, _, ok := storage.PackRefParts(smallRef)
	if !ok || storage.IsPackRef(largeRef) {
		t.Fatalf("shapes: %s, %s", smallRef, largeRef)
	}
	org := "org_00000000000000000000000001"
	for i, f := range []struct {
		id, ref string
		content []byte
	}{{"art-member", smallRef, small}, {"art-blob", largeRef, large}} {
		e.sql(t, `INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime, size, content, hash, ref, source, created_at)
			VALUES (?, ?, ?, 'p1', ?, 'attachment', ?, 'image/png', ?, '', ?, ?, 'api', ?)`,
			i+1, f.id, org, runID, f.id+".png", len(f.content), hashHex(f.content), f.ref, time.Now().UnixMilli())
	}
	caseID := collabSeedCase(t, e.env, "p1", "r-"+ref, "Cold comment case")
	comment := packPNG(33, 2<<10)
	status, one := collabComment(t, e.env, "p1", caseID, "attached", map[string]any{"name": "c.png", "mime": "image/png", "data": b64(comment)})
	if status != http.StatusCreated {
		t.Fatalf("comment = %d: %v", status, one)
	}
	cmID, _ := one["data"].(map[string]any)["id"].(string)
	art := "/api/v1/projects/p1/testruns/" + runID + "/artifacts/"
	files := []coldFile{
		{"a run file, a pack member", art + "art-member", packKey, runFileGoneBody, small},
		{"a run file, a blob", art + "art-blob", largeRef, runFileGoneBody, large},
		{"a comment's file", "/api/v1/projects/p1/testcases/" + caseID + "/comments/" + cmID + "/attachments/" + hashHex(comment),
			storage.BlobKey(org, hashHex(comment)), commentGoneBody, comment},
	}
	s := e.sweep(t, 20)
	if s.ColdErrors != 0 || s.ColdMovedPacks == 0 || s.ColdMovedBlobs < 2 {
		t.Fatalf("summary: %+v", s)
	}
	for _, f := range files {
		if ok, err := e.cold.Storage.Exists(context.Background(), f.key); err != nil || !ok {
			t.Fatalf("%s: its object %s is not in the cold root (%v)", f.name, f.key, err)
		}
		if ok, err := e.hot.Storage.Exists(context.Background(), f.key); err != nil || ok {
			t.Fatalf("%s: its object %s stayed in the hot root (%v)", f.name, f.key, err)
		}
		e.assertServed(t, f)
	}
	return files
}

// assertServed reads the road and wants 200 and the file's bytes.
func (e *coldIT) assertServed(t *testing.T, f coldFile) {
	t.Helper()
	if status, _, body := getRaw(t, e.env, f.path); status != 200 || !bytes.Equal(body, f.bytes) {
		t.Errorf("%s: %s = %d, %d bytes; want 200 and the fixture's %d bytes", f.name, f.path, status, len(body), len(f.bytes))
	}
}

// L1 — away: with the cold root unmounted, refusing or unset, a run file (a
// pack member and a blob) and a comment's file answer R3's envelope, never
// the 404 that says the file was pruned; the ledger is unchanged and the same
// bytes are served once the root is back. BEFORE the cure every leg answered
// its route's 404. Mutant: either route's fold restored (reds on the 404).
func TestColdUnavailableL1FilesAwayIT(t *testing.T) {
	for _, how := range []string{"unmounted", "refusing", "unset"} {
		t.Run(how, func(t *testing.T) {
			e := newColdIT(t)
			files := e.coldFilesFixture(t, "ci#l1-"+how)
			before := e.ledger(t)
			srv := e.env
			if how == "unset" {
				srv = e.unsetServer(t)
			} else {
				e.away(t, how)
			}
			for _, f := range files {
				status, hdr, body := getRaw(t, srv, f.path)
				assertColdAnswer(t, how+", "+f.name, status, hdr, body, e.coldDir, "permission denied")
			}
			if after := e.ledger(t); after != before {
				t.Errorf("%s: the ledger moved under the outage:\nbefore:\n%safter:\n%s", how, before, after)
			}
			if how != "unset" {
				if err := e.back(t, how); err != nil {
					t.Fatal(err)
				}
			}
			for _, f := range files {
				e.assertServed(t, f)
			}
			if after := e.ledger(t); after != before {
				t.Errorf("%s: the ledger moved once the root was back:\nbefore:\n%safter:\n%s", how, before, after)
			}
		})
	}
}

// L2 — slow: a cold root answering the storage's slow verdict keeps the
// writer's READ answer on both routes, 503 storage-slow with Retry-After —
// never the 404, and never the 429 of a write (the run file's error must not
// pass through the ingest's own writer). Mutants: either fold restored (the
// 404); the run file's error answered by internalErr (the 429).
func TestColdUnavailableL2FilesSlowIT(t *testing.T) {
	e := newColdIT(t)
	files := e.coldFilesFixture(t, "ci#l2")
	before := e.ledger(t)
	e.cold.setHook(func(_ context.Context, op, key string) error { return slowVerdict(op, key, storage.ClassServer) })
	for _, f := range files {
		status, hdr, body := getRaw(t, e.env, f.path)
		assertSlowAnswer(t, "the slow cold root, "+f.name, storage.ClassServer, status, hdr, body)
	}
	e.cold.setHook(nil)
	if after := e.ledger(t); after != before {
		t.Errorf("the ledger moved under the slow root:\nbefore:\n%safter:\n%s", before, after)
	}
	for _, f := range files {
		e.assertServed(t, f)
	}
}

// L3 — gone or corrupt: an object absent from both roots while the cold
// root's marker stands, and a frame the decoder rejects at the open, keep
// each route's own 404, byte-identical to the standing one. Green on the base
// too. Mutant: the placeholder arm removed (reds on the 500).
func TestColdUnavailableL3FilesGoneIT(t *testing.T) {
	assertGone := func(t *testing.T, e *coldIT, how string, f coldFile) {
		t.Helper()
		status, hdr, body := getRaw(t, e.env, f.path)
		t.Logf("%s, %s: the answer on the wire: status=%d headers=%v body=%q", how, f.name, status, hdr, body)
		if status != http.StatusNotFound || string(body) != f.gone {
			t.Errorf("%s, %s: %d %q; want the route's own 404 %q", how, f.name, status, body, f.gone)
		}
		if cc := hdr.Get("Cache-Control"); cc != "no-store" {
			t.Errorf("%s, %s: Cache-Control = %q, want no-store", how, f.name, cc)
		}
		if ct := hdr.Get("Content-Type"); ct != "application/json; charset=utf-8" {
			t.Errorf("%s, %s: Content-Type = %q", how, f.name, ct)
		}
	}
	t.Run("gone, the marker standing", func(t *testing.T) {
		e := newColdIT(t)
		files := e.coldFilesFixture(t, "ci#l3-gone")
		// Removed behind the ledger's back, through the storage API.
		for _, f := range files {
			if err := e.cold.Delete(context.Background(), f.key); err != nil {
				t.Fatalf("remove %s: %v", f.key, err)
			}
		}
		for _, f := range files {
			assertGone(t, e, "gone", f)
		}
	})
	t.Run("corrupt at the open", func(t *testing.T) {
		e := newColdIT(t)
		files := e.coldFilesFixture(t, "ci#l3-corrupt")
		e.cold.setHook(func(_ context.Context, op, key string) error {
			if op == "get" || op == "get range" {
				return fmt.Errorf("storage: open %q: %w", key, storage.ErrCorrupt)
			}
			return nil
		})
		for _, f := range files {
			assertGone(t, e, "corrupt", f)
		}
	})
}

// L4 — the caller left: a request that ends while the cold root is still
// answering the open writes nothing and logs nothing at WARN or ERROR, on
// both routes. BEFORE the cure each wrote its 404. Mutant: the departure sent
// to the writer (reds on the 500 and on its ERROR line).
func TestColdUnavailableL4FilesCallerLeftIT(t *testing.T) {
	logs := &readLogCapture{}
	e := newColdITLogged(t, logs)
	files := e.coldFilesFixture(t, "ci#l4")
	for _, f := range files {
		entered := make(chan struct{})
		var once sync.Once
		parked := false
		e.cold.setHook(func(ctx context.Context, op, key string) error {
			if (op == "get" || op == "get range") && key == f.key {
				once.Do(func() { close(entered) })
				<-ctx.Done() // the cold root answers only once the caller is gone
				return ctx.Err()
			}
			return nil
		})
		logs.mu.Lock()
		logs.records = nil
		logs.mu.Unlock()
		ctx, cancel := context.WithCancel(context.Background())
		req := mustRequest(t, http.MethodGet, e.ts.URL+f.path, nil).WithContext(ctx)
		rec := &writeRecorder{hdr: http.Header{}}
		done := make(chan struct{})
		go func() {
			defer close(done)
			e.srv.Handler().ServeHTTP(rec, req)
		}()
		select {
		case <-entered:
			parked = true
		case <-done:
		}
		cancel()
		<-done
		if !parked {
			t.Fatalf("%s: the request ended before its open asked the cold root: status %d, body %q", f.name, rec.status, rec.body.String())
		}
		// The recorder sits outside the chain: a silent handler is finished
		// by the compress middleware's deferred close with the transport's
		// empty 200 (C5's own reading, it_reports_attachment_read_test.go).
		t.Logf("%s: the departure: the chain wrote status %d, body %q", f.name, rec.status, rec.body.String())
		if rec.status >= 400 || rec.body.Len() != 0 {
			t.Errorf("%s: the departure was answered: status %d, body %q; want nothing written", f.name, rec.status, rec.body.String())
		}
		logs.mu.Lock()
		for _, r := range logs.records {
			if r.Level >= slog.LevelWarn {
				t.Errorf("%s: a line at %s for a caller who left: %s", f.name, r.Level, recordText(r))
			}
		}
		logs.mu.Unlock()
	}
	e.cold.setHook(nil)
	for _, f := range files {
		e.assertServed(t, f)
	}
}

// K11 — every reader serves a cold object, in each shape it can have; a
// member by one ranged read on the cold root. Then K15's event and the
// admin setting's refusal.
func TestColdK11EveryReaderIT(t *testing.T) {
	e := newColdIT(t)
	runID, small, large := e.coldRun(t, "ci#cold")
	smallHash, largeHash := hashHex(small), hashHex(large)
	smallRef, largeRef := attachmentRef(t, e.env, runID, smallHash), attachmentRef(t, e.env, runID, largeHash)
	if !storage.IsPackRef(smallRef) || storage.IsPackRef(largeRef) {
		t.Fatalf("shapes: %s, %s", smallRef, largeRef)
	}
	res := firstResult(t, e.env, runID)
	org := "org_00000000000000000000000001"
	for i, ref := range []string{smallRef, largeRef} {
		hash := []string{smallHash, largeHash}[i]
		e.sql(t, `INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime, size, content, hash, ref, source, created_at)
			VALUES (?, ?, ?, 'p1', ?, 'attachment', ?, 'image/png', 1, '', ?, ?, 'api', ?)`,
			i+1, "art-"+hash[:8], org, runID, hash[:8]+".png", hash, ref, time.Now().UnixMilli())
	}
	caseID := collabSeedCase(t, e.env, "p1", "r-comment", "Cold comment case")
	comment := packPNG(33, 2<<10)
	_, one := collabComment(t, e.env, "p1", caseID, "attached", map[string]any{"name": "c.png", "mime": "image/png", "data": b64(comment)})
	cmID, _ := one["data"].(map[string]any)["id"].(string)

	paths := []string{
		"/testruns/" + runID + "/report/awesome/data/attachments/" + smallHash,
		"/testruns/" + runID + "/report/awesome/data/attachments/" + largeHash,
		"/files/" + smallRef,
		"/files/" + largeRef,
		"/api/v1/projects/p1/testruns/" + runID + "/artifacts/art-" + smallHash[:8],
		"/api/v1/projects/p1/testruns/" + runID + "/artifacts/art-" + largeHash[:8],
		"/api/v1/projects/p1/testruns/" + runID + "/results/" + res + "/document",
		"/api/v1/projects/p1/testcases/" + caseID + "/comments/" + cmID + "/attachments/" + hashHex(comment),
	}
	before := map[string][]byte{}
	for _, p := range paths {
		status, _, body := getRaw(t, e.env, p)
		if status != 200 {
			t.Fatalf("before the move %s = %d: %s", p, status, body)
		}
		before[p] = body
	}

	s := e.sweep(t, 20)
	if s.ColdErrors != 0 || s.ColdMovedPacks == 0 || s.ColdMovedBlobs < 2 {
		t.Fatalf("summary: %+v", s)
	}
	if hot, cold := e.keys(t, e.hot.Storage), e.keys(t, e.cold.Storage); hot != 0 || cold == 0 {
		t.Fatalf("after the move: %d hot objects, %d cold", hot, cold)
	}

	for _, p := range paths {
		status, _, body := getRaw(t, e.env, p)
		if status != 200 || !bytes.Equal(body, before[p]) {
			t.Errorf("cold %s = %d, %d bytes; want 200 and the %d bytes of before", p, status, len(body), len(before[p]))
		}
	}
	// The ingest's read-back seam, on the bare pair.
	for ref, want := range map[string][]byte{smallRef: small, largeRef: large} {
		rc, err := blobstore.OpenRef(context.Background(), e.pair, e.dbh, ref)
		if err != nil {
			t.Fatalf("OpenRef %s: %v", ref, err)
		}
		got, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("OpenRef %s: %d bytes, %v", ref, len(got), err)
		}
	}
	// One ranged read for a member, on the cold root alone.
	e.hot.gets.Store(0)
	e.hot.getRanges.Store(0)
	e.cold.gets.Store(0)
	e.cold.getRanges.Store(0)
	if status, _, _ := getRaw(t, e.env, "/files/"+smallRef); status != 200 {
		t.Fatalf("/files member = %d", status)
	}
	if hg, hr, cg, cr := e.hot.gets.Load(), e.hot.getRanges.Load(), e.cold.gets.Load(), e.cold.getRanges.Load(); hg != 0 || hr != 0 || cg != 0 || cr != 1 {
		t.Errorf("a cold member: hot gets=%d ranges=%d, cold gets=%d ranges=%d, want one cold range", hg, hr, cg, cr)
	}
	// The cold plane counts under its own backend label.
	if _, _, m := getRaw(t, e.env, "/metrics"); !bytes.Contains(m, []byte(`backend="cold-fs"`)) {
		t.Error("no cold-fs series on /metrics")
	}

	// The setting does not move while objects are cold.
	body, _ := json.Marshal(map[string]any{"name": "storage.cold_url", "value": "fs:///elsewhere"})
	resp, out := e.do(t, mustRequest(t, http.MethodPut, e.ts.URL+"/api/v1/settings", bytes.NewReader(body)))
	if resp.StatusCode != http.StatusConflict || out["error"] != "storage-move-refused" {
		t.Errorf("settings write = %d %v, want 409 storage-move-refused", resp.StatusCode, out)
	}

	// Uploaded again: one hot write, no dedup.
	runTwo, _, _ := e.coldRun(t, "ci#cold-again")
	var payload string
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT payload FROM event_outbox WHERE event_type = 'attachment.stored' AND testrun_id = ?
		 AND CAST(payload AS TEXT) LIKE ? ORDER BY id LIMIT 1`),
		runTwo, "%"+largeHash+"%").Scan(&payload); err != nil {
		t.Fatalf("event: %v", err)
	}
	if !strings.Contains(payload, `"dedup":false`) {
		t.Errorf("a cold hash reported a dedup: %s", payload)
	}
	var place string
	if err := e.dbh.Read.QueryRowContext(context.Background(), `SELECT place FROM blobs WHERE hash = ?`, largeHash).Scan(&place); err != nil || place != "hot" {
		t.Errorf("place = %q, %v", place, err)
	}
}

// K18 (the manual delete) — no object of the run stays in either root.
func TestColdK18ManualDeleteIT(t *testing.T) {
	e := newColdIT(t)
	runID, _, _ := e.coldRun(t, "ci#manual")
	e.sweep(t, 20)
	// The holds released: the manual delete takes the pack.
	e.sql(t, `UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ?`, runID)
	prefix := "p/p1/l/" + runID
	cold, err := e.cold.List(context.Background(), prefix)
	if err != nil || len(cold) == 0 {
		t.Fatalf("nothing cold under the run: %v %v", cold, err)
	}
	resp, out := e.do(t, mustRequest(t, http.MethodDelete, e.ts.URL+"/api/v1/projects/p1/testruns/"+runID+"/storage", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete = %d %v", resp.StatusCode, out)
	}
	for name, st := range map[string]storage.Storage{"hot": e.hot.Storage, "cold": e.cold.Storage} {
		objs, lerr := st.List(context.Background(), prefix)
		if lerr != nil || len(objs) != 0 {
			t.Errorf("%s root keeps %d objects of the run (%v)", name, len(objs), lerr)
		}
	}
}

// K18 (the manual delete, the cold root unset): S3's unset leg (openspec
// fix-cold-read-503, R6). A run with a cold pack is refused with the one
// answer for the condition, 503 storage-cold-unavailable — an OK would
// leave the pack behind unseen, and the 500 it answered before the cure
// told the operator nothing — and no object leaves either root.
func TestColdK18ManualDeleteRootUnsetIT(t *testing.T) {
	e := newColdIT(t)
	runID, _, _ := e.coldRun(t, "ci#unset")
	e.sweep(t, 20)
	e.sql(t, `UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ?`, runID)
	prefix := "p/p1/l/" + runID
	before := map[string]int{"hot": objectsUnder(t, e.hot.Storage, prefix), "cold": objectsUnder(t, e.cold.Storage, prefix)}
	if before["cold"] == 0 {
		t.Fatalf("nothing cold under the run: %v", before)
	}
	unset := e.unsetServer(t)
	status, hdr, body := deleteStorageRaw(t, unset, runID)
	assertColdAnswer(t, "unset, the manual delete", status, hdr, body, e.coldDir)
	after := map[string]int{"hot": objectsUnder(t, e.hot.Storage, prefix), "cold": objectsUnder(t, e.cold.Storage, prefix)}
	if after["hot"] != before["hot"] || after["cold"] != before["cold"] {
		t.Errorf("the objects under the run moved: before %v, after %v", before, after)
	}
}

// C19 — a cold root that is gone: the boot says so, once, per server, for
// the root without its marker and for the unset setting (the reads and the
// manual delete under the outage are S1 and S3).
func TestColdUnavailableBootLineIT(t *testing.T) {
	e := newColdIT(t)
	e.coldRun(t, "ci#away")
	e.sweep(t, 20)
	if err := os.RemoveAll(e.coldDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(e.coldDir, 0o700); err != nil {
		t.Fatal(err)
	}

	var log lockedLog
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(prev)
	for name, st := range map[string]storage.Storage{"the marker gone": e.pair, "unset": e.hot} {
		log.Reset()
		srv := server.New(e.cfg, e.dbh, st, ingest.NewService(e.dbh, st, ingest.Options{}), nil)
		t.Cleanup(srv.Close)
		if n := strings.Count(log.String(), "level=ERROR msg=\"storage: rows say cold"); n != 1 {
			t.Errorf("%s: %d boot error lines: %s", name, n, log.String())
		}
	}
}
