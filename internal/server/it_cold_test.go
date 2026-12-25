package server_test

// it_cold_test.go — the server over two roots (openspec
// add-cold-storage-tier): every byte reader serves a cold object, a member
// by one ranged read; a cold hash uploaded again reports no dedup; the
// manual delete covers both roots; the setting does not move while objects
// are cold; a cold root that is gone answers an error and the boot says so.

import (
	"bytes"
	"context"
	"encoding/json"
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
	cfg       *config.Config
	pair      storage.Storage
	hot, cold *serverTally
	coldDir   string
}

func newColdIT(t *testing.T) *coldIT {
	t.Helper()
	dir := envTempDir(t)
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	open := func(name string) (*storage.FS, *serverTally) {
		fs, ferr := storage.NewFS(filepath.Join(dir, name))
		if ferr != nil {
			t.Fatalf("open storage: %v", ferr)
		}
		return fs, &serverTally{Storage: fs}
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
		cfg: cfg, pair: pair, hot: hot, cold: cold, coldDir: filepath.Join(dir, "cold")}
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

// K18 (the manual delete, the cold root unset) — a run with a cold pack is
// refused: an OK would leave the pack behind unseen.
func TestColdK18ManualDeleteRootUnsetIT(t *testing.T) {
	e := newColdIT(t)
	runID, _, _ := e.coldRun(t, "ci#unset")
	e.sweep(t, 20)
	e.sql(t, `UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ?`, runID)
	cfg := *e.cfg
	cfg.StorageColdURL = ""
	srv := server.New(&cfg, e.dbh, e.hot, ingest.NewService(e.dbh, e.hot, ingest.Options{}), nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
	})
	resp, err := ts.Client().Do(mustRequest(t, http.MethodDelete, ts.URL+"/api/v1/projects/p1/testruns/"+runID+"/storage", nil))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	left, err := e.cold.List(context.Background(), "p/p1/l/"+runID)
	if err != nil || len(left) == 0 {
		t.Fatalf("the cold pack: %v %v", left, err)
	}
	if resp.StatusCode < 500 {
		t.Errorf("delete = %d with %d cold objects left, want an error", resp.StatusCode, len(left))
	}
}

// C19 — a cold root that is gone: an error, never a miss; the boot says so;
// the manual delete of a run with a cold pack deletes nothing.
func TestColdUnavailableIT(t *testing.T) {
	e := newColdIT(t)
	runID, small, _ := e.coldRun(t, "ci#away")
	ref := attachmentRef(t, e.env, runID, hashHex(small))
	e.sweep(t, 20)
	if err := os.RemoveAll(e.coldDir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(e.coldDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if status, _, _ := getRaw(t, e.env, "/files/"+ref); status == 200 || status == 404 {
		t.Errorf("a cold read without its root = %d, want a storage error", status)
	}
	var flagged int
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT (SELECT COUNT(*) FROM raw_packs WHERE missing_at > 0) + (SELECT COUNT(*) FROM blobs WHERE missing_at > 0)`).Scan(&flagged); err != nil || flagged != 0 {
		t.Errorf("flagged = %d, %v", flagged, err)
	}
	resp, _ := e.do(t, mustRequest(t, http.MethodDelete, e.ts.URL+"/api/v1/projects/p1/testruns/"+runID+"/storage", nil))
	if resp.StatusCode == http.StatusOK {
		t.Error("the manual delete answered OK with the cold root away")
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
