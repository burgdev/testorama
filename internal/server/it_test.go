// Integration tests: real uploads of PoC-shaped allure2 directories and JUnit
// XML through the HTTP API against a real SQLite database and fs storage
// (spec 02 "API", spec 03 "Storage"). Postgres parity runs in
// postgres_test.go via testcontainers.
package server_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// fakeDisk is an injectable disk-cap probe for the 507 path.
type fakeDisk struct{ ratio float64 }

func (f fakeDisk) CheckDisk(context.Context) (ingest.DiskUsage, error) {
	return ingest.DiskUsage{UsedRatio: f.ratio, UsedBytes: 1, Total: 1}, nil
}

type env struct {
	ts     *httptest.Server
	srv    *server.Server // stopped (Close) before dbh closes — planes die with the server
	dbh    *db.DB
	store  *storage.FS
	svc    *ingest.Service
	client *http.Client
}

// envTempDir is newEnv's root (openspec fix-server-red-set-2, R11): a
// private directory whose cleanup is registered BEFORE the env's own, so
// LIFO runs it LAST — after the listener, srv.Close and the pool's Close.
// t.TempDir() removed the directory while a plane's late request could
// still start the pool's OPENER, whose Connect re-created a header-only
// test.db after the RemoveAll had unlinked the real one: "directory not
// empty" (the 12-05 battery, TestCSVExportStreamAndJob). The removal
// retries five times 50 ms apart — a late writer's file goes with the next
// pass — then names the leftover. newEnv alone takes it: the other env
// roots' t.TempDir() are a ledger item.
func envTempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "testorama-env-")
	if err != nil {
		t.Fatalf("env temp dir: %v", err)
	}
	t.Cleanup(func() {
		var leftover []string
		var last error
		for i := 0; i < 5; i++ {
			last = os.RemoveAll(dir)
			if last == nil {
				return
			}
			if i < 4 {
				time.Sleep(50 * time.Millisecond)
			}
		}
		if entries, rerr := os.ReadDir(dir); rerr == nil {
			for _, en := range entries {
				leftover = append(leftover, en.Name())
			}
		}
		t.Errorf("env dir %s was left behind after five removal retries: %v (%v)", dir, leftover, last)
	})
	return dir
}

// newEnv boots a full server on a temp SQLite DB + fs storage. The DB is
// a copy of the per-binary migrated template (server.OpenEnvDB,
// baseline_db_test.go): the from-empty-schema semantics every IT relies
// on are byte-for-byte preserved, and the per-test migration churn is gone.
func newEnv(t *testing.T, opts func(*config.Config, *ingest.Options)) *env {
	t.Helper()
	dir := envTempDir(t)
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	svcOpts := ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	}
	if opts != nil {
		opts(cfg, &svcOpts)
	}
	svc := ingest.NewService(d, st, svcOpts)
	srv := server.New(cfg, d, st, svc, nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		// Stop the background planes (live tailer, triage consumer,
		// tracker plane, jobs) BEFORE the DB goes away — otherwise the
		// pollers hammer a closed pool for the rest of the binary's run
		// (add-review-hygiene task 1).
		srv.Close()
		_ = d.Close()
	})
	return &env{ts: ts, srv: srv, dbh: d, store: st, svc: svc, client: ts.Client()}
}

// allureFixture loads the committed PoC-shaped allure2 results directory.
func allureFixture(t *testing.T) map[string][]byte {
	t.Helper()
	return loadDir(t, filepath.Join("..", "ingest", "testdata", "allure2"))
}

func junitFixture(t *testing.T, name string) map[string][]byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "ingest", "testdata", "junit", name)) //nolint:gosec // G304: the test's own committed junit fixture, a file name the caller passes under internal/ingest/testdata (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatalf("read junit fixture: %v", err)
	}
	return map[string][]byte{name: data}
}

func loadDir(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	files := map[string][]byte{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // G304: the test's own fixture directory the caller names, a child name from ReadDir (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		files[e.Name()] = data
	}
	return files
}

// TestServerCloseLifecycle (add-review-hygiene task 1): Close stops the
// background planes the server started on its default context — the
// lifecycle the harness cleanup now rides so planes never outlive their
// DB. Close is idempotent and is NOT an HTTP shutdown: the handler keeps
// serving (tests and the harness own the http transport separately).
func TestServerCloseLifecycle(t *testing.T) {
	e := newEnv(t, nil)
	e.srv.Close()
	e.srv.Close() // idempotent
	res, err := e.client.Get(e.ts.URL + "/api/v1/health")
	if err != nil {
		t.Fatalf("health after Close: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("handler must keep serving after Close: %d", res.StatusCode)
	}
}

// postMultipart uploads files as a curl-style directory batch. It returns
// e.do's response, whose body e.do read to its end and closed; the
// directive tells bodyclose, which skips a helper that returns
// *http.Response and would otherwise hold every caller to the close.
//
//bodyclose:handled
func (e *env) postMultipart(t *testing.T, url string, files map[string][]byte, hdr map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	payload, contentType := multipartBody(t, files)
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+url, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", contentType)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return e.do(t, req)
}

// multipartBody builds a deterministic (name-sorted) multipart payload —
// safe to pre-build once and POST from several goroutines.
func multipartBody(t *testing.T, files map[string][]byte) ([]byte, string) {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fw, err := mw.CreateFormFile("file", n)
		if err != nil {
			t.Fatalf("form file: %v", err)
		}
		if _, err := fw.Write(files[n]); err != nil {
			t.Fatalf("write part: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}
	return body.Bytes(), mw.FormDataContentType()
}

// doQuiet is the goroutine-safe variant of do: it never calls t.Fatal.
func (e *env) doQuiet(req *http.Request) (int, map[string]any) {
	resp, err := e.client.Do(req)
	if err != nil {
		return 0, map[string]any{"error": err.Error()}
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var body map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	return resp.StatusCode, body
}

func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// assertRegistryBytesMatch pins the version-allocation invariant: every
// stored (non-noop) registry row's bytes hash to its recorded content_hash.
// assertQuarantineRowsMatch opens every quarantined registry row of the
// batch by its own shape (a member's ref, or a raw key at or above the
// pack ceiling) and checks the uploaded bytes come back byte-exact.
func assertQuarantineRowsMatch(t *testing.T, e *env, batchID string, files map[string][]byte) {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
		`SELECT filename, storage_key FROM upload_files WHERE batch_id = ? AND status = 'quarantined'`), batchID)
	if err != nil {
		t.Fatalf("query quarantine rows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	checked := 0
	for rows.Next() {
		var filename, key string
		if err := rows.Scan(&filename, &key); err != nil {
			t.Fatalf("scan quarantine row: %v", err)
		}
		rc, err := e.store.Get(context.Background(), key)
		if err != nil {
			t.Errorf("quarantined %s: stored bytes missing at %s: %v", filename, key, err)
			continue
		}
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		if !bytes.Equal(b, files[filename]) {
			t.Errorf("quarantined %s: the bytes at %s are not the uploaded ones", filename, key)
		}
		checked++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if checked != len(files) {
		t.Fatalf("%d quarantined rows read back for %d files", checked, len(files))
	}
}

func assertRegistryBytesMatch(t *testing.T, e *env, testRunID string) {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(
		`SELECT filename, version, content_hash, storage_key FROM upload_files
		 WHERE testrun_id = ? AND status != 'noop'`), testRunID)
	if err != nil {
		t.Fatalf("query registry: %v", err)
	}
	defer func() { _ = rows.Close() }()
	checked := 0
	for rows.Next() {
		var filename, wantHash, key string
		var version int
		if err := rows.Scan(&filename, &version, &wantHash, &key); err != nil {
			t.Fatalf("scan registry: %v", err)
		}
		rc, err := e.store.Get(context.Background(), key)
		if err != nil {
			t.Errorf("v%d of %s: stored object missing (%s): %v", version, filename, key, err)
			continue
		}
		b, _ := io.ReadAll(rc)
		_ = rc.Close()
		if got := sha256Hex(b); got != wantHash {
			t.Errorf("v%d of %s: stored bytes hash %s != registry hash %s", version, filename, got, wantHash)
		}
		checked++
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if checked == 0 {
		t.Fatalf("no registry rows to verify for testRun %s", testRunID)
	}
}

// do sends the request, reads the body to its end and closes it, and
// returns the response (status, headers) with the body decoded as JSON.
// The directive tells bodyclose the helper is the one that closes: it
// skips a function that returns *http.Response and would otherwise hold
// every caller to a close of the already-closed body.
//
//bodyclose:handled
func (e *env) do(t *testing.T, req *http.Request) (*http.Response, map[string]any) {
	t.Helper()
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", req.Method, req.URL, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var body map[string]any
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &body)
	}
	return resp, body
}

func counters(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	c, ok := body["counters"].(map[string]any)
	if !ok {
		t.Fatalf("no counters in response: %v", body)
	}
	return c
}

func f64(t *testing.T, m map[string]any, key string) float64 {
	t.Helper()
	v, ok := m[key].(float64)
	if !ok {
		t.Fatalf("key %q missing/not numeric in %v", key, m)
	}
	return v
}

func queryStrings(t *testing.T, e *env, q string, args ...any) []string {
	t.Helper()
	rows, err := e.dbh.Read.QueryContext(context.Background(), e.dbh.Rebind(q), args...)
	if err != nil {
		t.Fatalf("query %q: %v", q, err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var s sql.NullString
		if err := rows.Scan(&s); err != nil {
			t.Fatalf("scan: %v", err)
		}
		out = append(out, s.String)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return out
}

// outboxEvents returns event_type rows in insertion (time-ordered id) order.
func outboxEvents(t *testing.T, e *env, testRunID string) []string {
	t.Helper()
	return queryStrings(t, e,
		`SELECT event_type FROM event_outbox WHERE testrun_id = ? ORDER BY id`, testRunID)
}

// wantRunID asserts the run_ id grammar (add-orgs-tenancy rule 1/2: the
// deterministic mint is run_ + 26-char Crockford ULID body — the mint-time
// timestamp inside it is internal to ingest, so tests assert the grammar
// plus the cross-response equality that IS the idempotency property).
func wantRunID(t *testing.T, id string) {
	t.Helper()
	if !model.ValidID(id) || model.IDKind(id) != model.PrefixRun {
		t.Fatalf("testRunId = %q, want a grammar-conforming run_ id", id)
	}
}

// --- Scenario: Re-upload identical batch (spec delta, ingest) -----------

func TestBatchUploadIdempotencyAndImplicitFinish(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)

	// First upload: executor.json in the batch resolves the testRun
	// (ci-tests#42) — out-of-order tolerance, no header needed.
	resp, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first upload = %d: %v", resp.StatusCode, body)
	}
	if body["lifecycle"] != "finished" {
		t.Fatalf("lifecycle = %v, want finished (implicit batch finish)", body["lifecycle"])
	}
	testRunID, _ := body["testrunId"].(string)
	if testRunID == "" {
		t.Fatal("testRunId missing from the upload response")
	}
	wantRunID(t, testRunID)
	c1 := counters(t, body)
	if f64(t, c1, "total") != 2 || f64(t, c1, "passed") != 2 || f64(t, c1, "flaky") != 1 {
		t.Fatalf("counters after first upload = %v (want 2 dedup'd cases: 2 passed, 1 flaky)", c1)
	}
	if body["verdict"] != "passed" {
		t.Fatalf("verdict = %v, want passed (latest retry won)", body["verdict"])
	}

	// Second, identical upload → 200, no-op per file, counters unchanged.
	resp2, body2 := e.postMultipart(t, "/api/v1/projects/demo/uploads", files, nil)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("re-upload = %d: %v", resp2.StatusCode, body2)
	}
	c2 := counters(t, body2)
	for _, k := range []string{"total", "passed", "failed", "broken", "skipped", "unknown", "flaky"} {
		if c1[k] != c2[k] {
			t.Fatalf("counters changed on identical re-upload: %v → %v", c1, c2)
		}
	}
	fileList, _ := body2["files"].([]any)
	if len(fileList) != len(files) {
		t.Fatalf("per-file outcomes = %d, want %d", len(fileList), len(files))
	}
	for _, f := range fileList {
		fm, _ := f.(map[string]any)
		// add-storage-v3 registry-skip: the screenshot is a same-batch-
		// referenced attachment-class file — no upload_files row, but the
		// ATTACHMENTS plane is its noop anchor: the identical re-send
		// reports noop exactly like registry-tracked files (one blob,
		// unchanged attachments row + refcount).
		if fm["status"] != "noop" {
			t.Errorf("file %v status = %v, want noop", fm["filename"], fm["status"])
		}
	}

	// An all-noop batch still lists its per-file rows (bound to the new
	// batch id) in GET /api/v1/uploads/{id} — fix: noop rows are per
	// upload attempt, not shadows of the first batch.
	noopBatch, _ := body2["batchId"].(string)
	if noopBatch == "" {
		t.Fatalf("re-upload response carries no batchId: %v", body2)
	}
	respStatus, sbody := e.do(t, mustRequest(t, http.MethodGet,
		e.ts.URL+"/api/v1/uploads/"+noopBatch, nil))
	if respStatus.StatusCode != http.StatusOK {
		t.Fatalf("noop batch status = %d: %v", respStatus.StatusCode, sbody)
	}
	noopFiles, _ := sbody["files"].([]any)
	// Registry-skip (add-storage-v3): the blob-plane attachment mints NO
	// row, so the registry-backed listing carries the row-keepers only.
	if len(noopFiles) != len(files)-1 {
		t.Fatalf("noop batch files = %d, want %d (rows bound to the new batch; the blob-plane attachment has no row)", len(noopFiles), len(files)-1)
	}
	for _, f := range noopFiles {
		fm, _ := f.(map[string]any)
		if fm["status"] != "noop" {
			t.Errorf("noop batch file %v status = %v", fm["filename"], fm["status"])
		}
	}

	// TestRun identity + finish state in the DB.
	lifecycle := queryStrings(t, e, `SELECT lifecycle FROM testruns WHERE id = ?`, testRunID)
	if len(lifecycle) != 1 || lifecycle[0] != "finished" {
		t.Fatalf("testRun lifecycle = %v", lifecycle)
	}
	reason := queryStrings(t, e, `SELECT finish_reason FROM testruns WHERE id = ?`, testRunID)
	if len(reason) != 1 || reason[0] != "implicit-batch" {
		t.Fatalf("finish_reason = %v, want implicit-batch", reason)
	}

	// Event outbox: started, per-result ingested, first-seen, finished.
	evs := outboxEvents(t, e, testRunID)
	joined := strings.Join(evs, ",")
	for _, want := range []string{"testrun.started", "result.ingested", "testcase.first_seen", "testrun.finished", "attachment.stored"} {
		if !strings.Contains(joined, want) {
			t.Errorf("outbox missing %q: %v", want, evs)
		}
	}
	finishes := 0
	for _, ev := range evs {
		if ev == "testrun.finished" {
			finishes++
		}
	}
	if finishes != 1 {
		t.Errorf("testrun.finished events = %d, want exactly 1 (idempotent re-upload)", finishes)
	}
}

// --- Scenario: changed content → new immutable raw version ---------------

func TestReuploadChangedContentVersionsNotDoubleCounted(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)

	_, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files,
		map[string]string{"X-Testrun-Ref": "job#1"})
	testRunID := body["testrunId"].(string)
	c1 := counters(t, body)
	if f64(t, c1, "total") != 2 {
		t.Fatalf("initial counters = %v", c1)
	}

	// Same filename, changed content: the failed retry flips to failed.
	changed := make(map[string][]byte, len(files))
	for k, v := range files {
		changed[k] = v
	}
	var patched map[string]any
	if err := json.Unmarshal(files["02-checkout-passed-retry-result.json"], &patched); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	patched["status"] = "failed"
	raw, _ := json.Marshal(patched)
	changed["02-checkout-passed-retry-result.json"] = raw

	resp, body2 := e.postMultipart(t, "/api/v1/projects/demo/uploads", changed,
		map[string]string{"X-Testrun-Ref": "job#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("re-upload = %d: %v", resp.StatusCode, body2)
	}
	c2 := counters(t, body2)
	if f64(t, c2, "total") != 2 {
		t.Fatalf("total = %v, want still 2 (never double-counted)", c2["total"])
	}
	// Dedup view after the flip: login passed, checkout latest attempt failed.
	if f64(t, c2, "passed") != 1 || f64(t, c2, "failed") != 1 {
		t.Fatalf("counters = %v, want 1 passed + 1 failed (recount replaced v1)", c2)
	}
	if f64(t, c2, "flaky") != 0 {
		t.Fatalf("flaky = %v, want 0 (attempts now agree)", c2["flaky"])
	}
	// Snapshot law (add-run-verdict-known-fails): this re-upload lands on
	// the run the FIRST upload's implicit batch finish already finished —
	// a straggler batch. The plain counters recount (1 passed + 1 failed
	// above) but the stored verdict is the finish-time snapshot and never
	// rewrites: still passed, frozen at upload #1's all-passed state.
	if body2["verdict"] != "passed" {
		t.Fatalf("verdict = %v, want passed (finish-time snapshot frozen; only the counters flip)", body2["verdict"])
	}

	// Both immutable raw versions exist under the testRun prefix.
	keys := queryStrings(t, e,
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND filename = ? AND status != 'noop' ORDER BY version`,
		testRunID, "02-checkout-passed-retry-result.json")
	if len(keys) != 2 || !strings.HasSuffix(keys[1], "-v2") {
		t.Fatalf("raw versions = %v, want v1 + v2 (-v2 suffix)", keys)
	}
	for _, k := range keys {
		ok, err := e.store.Exists(context.Background(), k)
		if err != nil || !ok {
			t.Errorf("raw version %q missing from storage", k)
		}
	}
	// Raw bytes unchanged: v1 content still the original passed result.
	rc, err := e.store.Get(context.Background(), keys[0])
	if err != nil {
		t.Fatalf("get v1: %v", err)
	}
	orig, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(orig, files["02-checkout-passed-retry-result.json"]) {
		t.Errorf("v1 raw bytes mutated")
	}
}

// --- Scenario: results for a closed testRun → 409 + quarantine -----------

func TestClosedTestRunQuarantineCarriesBatchID(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	_, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files,
		map[string]string{"X-Testrun-Ref": "job#9"})
	testRunID := body["testrunId"].(string)
	firstBatch, _ := body["batchId"].(string)

	// Close via the API action (testrun.closed is a canonical registry event).
	resp, _ := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/demo/testruns/"+testRunID+"/close", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("close = %d", resp.StatusCode)
	}
	for _, ev := range outboxEvents(t, e, testRunID) {
		if ev == "testrun.closed" {
			goto closedEmitted
		}
	}
	t.Fatalf("testrun.closed event missing after close")
closedEmitted:

	resp2, body2 := e.postMultipart(t, "/api/v1/projects/demo/uploads", files,
		map[string]string{"X-Testrun-Ref": "job#9"})
	if resp2.StatusCode != http.StatusConflict {
		t.Fatalf("closed-testRun upload = %d, want 409: %v", resp2.StatusCode, body2)
	}
	if body2["error"] != "testrun-closed" {
		t.Fatalf("error code = %v", body2["error"])
	}
	// The 409 body carries the quarantine batchId so agents can ack it.
	qBatch, _ := body2["batchId"].(string)
	if qBatch == "" {
		t.Fatalf("409 body carries no quarantine batchId: %v", body2)
	}
	if qBatch == firstBatch {
		t.Fatalf("quarantine batchId reuses the first batch id")
	}
	// GET /uploads/{quarantine batch} lists every file as quarantined —
	// and the PRIOR batch keeps its own rows (nothing hidden).
	respQ, qbody := e.do(t, mustRequest(t, http.MethodGet,
		e.ts.URL+"/api/v1/uploads/"+qBatch, nil))
	if respQ.StatusCode != http.StatusOK {
		t.Fatalf("quarantine batch status = %d: %v", respQ.StatusCode, qbody)
	}
	qFiles, _ := qbody["files"].([]any)
	if len(qFiles) != len(files) {
		t.Fatalf("quarantine batch files = %d, want %d", len(qFiles), len(files))
	}
	for _, f := range qFiles {
		fm, _ := f.(map[string]any)
		if fm["status"] != "quarantined" {
			t.Errorf("quarantine file %v status = %v", fm["filename"], fm["status"])
		}
	}
	respF, fbody := e.do(t, mustRequest(t, http.MethodGet,
		e.ts.URL+"/api/v1/uploads/"+firstBatch, nil))
	if respF.StatusCode != http.StatusOK {
		t.Fatalf("first batch status = %d", respF.StatusCode)
	}
	fFiles, _ := fbody["files"].([]any)
	// Registry-skip (add-storage-v3): the blob-plane attachment minted no
	// row in the first batch — the listing keeps the row-keepers only
	// (the quarantine batch above carries every file: quarantines keep
	// rows).
	if len(fFiles) != len(files)-1 {
		t.Fatalf("prior batch files = %d, want %d (prior versions stay listed)", len(fFiles), len(files)-1)
	}
	// The rejected batch's bytes are stored — ONE pack below the ceiling,
	// no object under the quarantine prefix (openspec add-ingest-batch-
	// packs, design §4): every quarantined registry row's ref serves the
	// uploaded bytes byte-exact through the server's store (the row's own
	// shape dispatches the read). Plus the event.
	assertQuarantineRowsMatch(t, e, qBatch, files)
	evs := outboxEvents(t, e, testRunID)
	found := false
	for _, ev := range evs {
		if ev == "ingest.quarantine" {
			found = true
		}
	}
	if !found {
		t.Errorf("no ingest.quarantine event: %v", evs)
	}
}

// --- Scenario: unresolvable external_ref → 400 with guidance ------------

func TestExternalRefRequired400WithGuidance(t *testing.T) {
	e := newEnv(t, nil)
	files := junitFixture(t, "junit-basic.xml") // JUnit carries no CI metadata
	resp, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files, nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %v", resp.StatusCode, body)
	}
	if body["error"] != "external-ref-required" {
		t.Fatalf("error = %v", body["error"])
	}
	if g, _ := body["guidance"].(string); g == "" {
		t.Fatalf("guidance missing: %v", body)
	}
}

// --- JUnit dialect upload with header-provided ref ----------------------

func TestJUnitUploadPropertiesAndStatuses(t *testing.T) {
	e := newEnv(t, nil)
	files := junitFixture(t, "junit-basic.xml")
	resp, body := e.postMultipart(t, "/api/v1/projects/junitlab/uploads", files,
		map[string]string{"X-Testrun-Ref": "pytest#7"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	c := counters(t, body)
	if f64(t, c, "total") != 4 || f64(t, c, "passed") != 1 ||
		f64(t, c, "failed") != 1 || f64(t, c, "broken") != 1 || f64(t, c, "skipped") != 1 {
		t.Fatalf("counters = %v, want 1/1/1/1 dialect mapping", c)
	}
	if body["verdict"] != "failed" {
		t.Fatalf("verdict = %v, want failed", body["verdict"])
	}
	testRunID := body["testrunId"].(string)
	props := queryStrings(t, e,
		`SELECT key || '=' || value FROM testrun_properties WHERE testrun_id = ? ORDER BY key`, testRunID)
	joined := strings.Join(props, ",")
	if !strings.Contains(joined, "branch=feature/login") || !strings.Contains(joined, "env=staging") {
		t.Fatalf("testRun properties = %v", props)
	}
	// Suite timestamp (offset-less → UTC) landed as the testRun start.
	started := queryStrings(t, e, `SELECT started_at FROM testruns WHERE id = ?`, testRunID)
	if len(started) != 1 || started[0] == "" {
		t.Fatalf("started_at = %v", started)
	}
}

// --- Surefire flaky dialect → passed+flaky --------------------------------

func TestJUnitSurefireFlakyFlag(t *testing.T) {
	e := newEnv(t, nil)
	files := junitFixture(t, "junit-surefire.xml")
	resp, body := e.postMultipart(t, "/api/v1/projects/surefire/uploads", files,
		map[string]string{"X-Testrun-Ref": "mvn#3"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	c := counters(t, body)
	if f64(t, c, "flaky") != 1 {
		t.Fatalf("flaky = %v, want 1 (surefire flakyFailure)", c["flaky"])
	}
	if body["verdict"] != "passed" {
		t.Fatalf("verdict = %v", body["verdict"])
	}
}

// --- Live transports: explicit testRun, per-result POST, finish ----------

func TestLivePerResultAndExplicitFinish(t *testing.T) {
	e := newEnv(t, nil)
	// Explicit testRun create (external_ref normative).
	resp, lbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/liveproj/testruns",
		strings.NewReader(`{"external_ref":"agent#5","title":"nightly"}`)))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create testRun = %d: %v", resp.StatusCode, lbody)
	}
	testRunID := lbody["id"].(string)
	if lbody["lifecycle"] != "live" {
		t.Fatalf("new testRun lifecycle = %v", lbody["lifecycle"])
	}

	// Per-result POST stays live (no implicit finish on the explicit path).
	result := allureFixture(t)["00-login-passed-result.json"]
	resp2, rbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/liveproj/testruns/"+testRunID+"/results",
		bytes.NewReader(result)))
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("per-result = %d: %v", resp2.StatusCode, rbody)
	}
	if rbody["lifecycle"] != "live" {
		t.Fatalf("per-result lifecycle = %v, want live", rbody["lifecycle"])
	}

	// Explicit finish flips to finished with reason explicit.
	resp3, fbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/liveproj/testruns/"+testRunID+"/finish",
		strings.NewReader(`{}`)))
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("finish = %d: %v", resp3.StatusCode, fbody)
	}
	if fbody["lifecycle"] != "finished" || fbody["finishReason"] != "explicit" {
		t.Fatalf("finished testRun = %v", fbody)
	}
}

// --- Attachments content-addressed, deduplicated -------------------------

func TestAttachmentContentAddressingAndDedup(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	_, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files,
		map[string]string{"X-Testrun-Ref": "attach#1"})
	if body["testrunId"] == nil {
		t.Fatalf("upload failed: %v", body)
	}
	// Exactly one blob object exists (two results referenced the same png).
	blobs, err := e.store.List(context.Background(), model.DefaultOrgID+"/blobs/")
	if err != nil {
		t.Fatalf("list blobs: %v", err)
	}
	if len(blobs) != 1 {
		t.Fatalf("blobs = %d objects, want 1 (identical attachments share one blob)", len(blobs))
	}
	// Raw files exist under the testRun prefix (upload-then-inspect
	// scenario). Registry-skip (add-storage-v3): the fixture's screenshot
	// is the one same-batch-referenced attachment-class file — its bytes
	// live ONLY in the blob plane (counted above), so the raw prefix
	// carries the row-keepers: len(files)-1.
	testRunID := body["testrunId"].(string)
	raw, err := e.store.List(context.Background(), fmt.Sprintf("p/demo/l/%s/raw", testRunID))
	if err != nil || len(raw) != len(files)-1 {
		t.Fatalf("raw objects = %d (want %d) err=%v", len(raw), len(files)-1, err)
	}
	// attachment.stored events fired for new blob AND dedup hit.
	evs := outboxEvents(t, e, testRunID)
	stored := 0
	for _, ev := range evs {
		if ev == "attachment.stored" {
			stored++
		}
	}
	if stored < 2 {
		t.Errorf("attachment.stored events = %d, want ≥2 (new + dedup hit)", stored)
	}
	// Two attachment rows: one per referring result.
	atts := queryStrings(t, e, `SELECT id FROM attachments WHERE testrun_id = ?`, testRunID)
	if len(atts) != 2 {
		t.Fatalf("attachment rows = %d, want 2 (one ref per result)", len(atts))
	}
}

// --- Zip transport with sanitization -------------------------------------

func TestZipUploadAndZipSlipSanitized(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	zipBody := buildZip(t, files)
	resp, body := e.postZip(t, "/api/v1/projects/ziplab/uploads", zipBody,
		map[string]string{"X-Testrun-Ref": "zip#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("zip upload = %d: %v", resp.StatusCode, body)
	}
	if f64(t, counters(t, body), "total") != 2 {
		t.Fatalf("zip counters = %v", body["counters"])
	}

	// A zip-slip entry (../evil-result.json) is SANITIZED to a safe relative
	// name: the file lands under the testRun raw prefix as evil-result.json
	// and nothing outside the storage layout is touched.
	evil := map[string][]byte{"../evil-result.json": files["00-login-passed-result.json"]}
	resp2, body2 := e.postZip(t, "/api/v1/projects/ziplab/uploads", buildZip(t, evil),
		map[string]string{"X-Testrun-Ref": "zip#2"})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("zip-slip upload = %d: %v", resp2.StatusCode, body2)
	}
	if body2["testrunId"] == nil {
		t.Fatalf("zip-slip upload failed: %v", body2)
	}
	fileList, _ := body2["files"].([]any)
	if len(fileList) != 1 {
		t.Fatalf("zip-slip outcomes = %v", body2["files"])
	}
	fm, _ := fileList[0].(map[string]any)
	if fm["filename"] != "evil-result.json" {
		t.Errorf("sanitized filename = %v, want evil-result.json (no traversal)", fm["filename"])
	}
	testRun2 := body2["testrunId"].(string)
	landed := fmt.Sprintf("p/ziplab/l/%s/raw/evil-result.json", testRun2)
	ok, err := e.store.Exists(context.Background(), landed)
	if err != nil || !ok {
		t.Fatalf("sanitized object missing at %s (exists=%v err=%v)", landed, ok, err)
	}
	// Nothing escaped: no ".." segment anywhere under the storage root.
	err = filepath.WalkDir(e.store.Root(), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(filepath.ToSlash(p), "..") {
			t.Errorf("traversal path on disk: %s", p)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk storage root: %v", err)
	}
}

// --- Batch status endpoint ------------------------------------------------

func TestUploadBatchStatusPerFile(t *testing.T) {
	e := newEnv(t, nil)
	files := junitFixture(t, "junit-basic.xml")
	_, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files,
		map[string]string{"X-Testrun-Ref": "status#1"})
	batchID, _ := body["batchId"].(string)
	if batchID == "" {
		t.Fatalf("no batchId: %v", body)
	}
	resp, sbody := e.do(t, mustRequest(t, http.MethodGet,
		e.ts.URL+"/api/v1/uploads/"+batchID, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("batch status = %d: %v", resp.StatusCode, sbody)
	}
	if sbody["id"] != batchID {
		t.Fatalf("batch status id = %v", sbody["id"])
	}
	fileList, _ := sbody["files"].([]any)
	if len(fileList) != 1 {
		t.Fatalf("batch files = %v", sbody["files"])
	}
}

// --- Disk pressure → 507 + alarm event (storage delta scenario) ----------

func TestDiskCapAlarmRejectsIngest(t *testing.T) {
	e := newEnv(t, func(cfg *config.Config, opts *ingest.Options) {
		opts.Disk = fakeDisk{ratio: 0.99}
		opts.DiskCapRatio = 0.90
	})
	files := allureFixture(t)
	resp, body := e.postMultipart(t, "/api/v1/projects/full/uploads", files,
		map[string]string{"X-Testrun-Ref": "disk#1"})
	if resp.StatusCode != http.StatusInsufficientStorage {
		t.Fatalf("status = %d, want 507: %v", resp.StatusCode, body)
	}
	alarms := queryStrings(t, e, `SELECT event_type FROM event_outbox WHERE event_type = 'storage.disk_alarm'`)
	if len(alarms) == 0 {
		t.Fatalf("no storage.disk_alarm event in outbox")
	}
}

// --- Manual storage delete (disk hygiene floor) --------------------------

func TestManualStorageDelete(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	_, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files,
		map[string]string{"X-Testrun-Ref": "del#1"})
	testRunID := body["testrunId"].(string)

	resp, dbody := e.do(t, mustRequest(t, http.MethodDelete,
		e.ts.URL+"/api/v1/projects/demo/testruns/"+testRunID+"/storage", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete = %d: %v", resp.StatusCode, dbody)
	}
	left, err := e.store.List(context.Background(), fmt.Sprintf("p/demo/l/%s", testRunID))
	if err != nil || len(left) != 0 {
		t.Fatalf("testRun storage = %v objects (want 0) err=%v", left, err)
	}
	// DB index keeps the history; the testRun is still queryable.
	lvs := queryStrings(t, e, `SELECT lifecycle FROM testruns WHERE id = ?`, testRunID)
	if len(lvs) != 1 {
		t.Fatalf("testRun row dropped by manual delete")
	}
}

// --- /files/{ref} serving contract ----------------------------------------

func TestFilesServingDisposition(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	_, body := e.postMultipart(t, "/api/v1/projects/demo/uploads", files,
		map[string]string{"X-Testrun-Ref": "files#1"})
	testRunID := body["testrunId"].(string)

	rawJSON := fmt.Sprintf("/files/p/demo/l/%s/raw/00-login-passed-result.json", testRunID)
	resp, _ := e.do(t, mustRequest(t, http.MethodGet, e.ts.URL+rawJSON, nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get json = %d", resp.StatusCode)
	}
	if cd := resp.Header.Get("Content-Disposition"); cd != "attachment" {
		t.Errorf("json disposition = %q, want attachment", cd)
	}

	blobs, err := e.store.List(context.Background(), model.DefaultOrgID+"/blobs/")
	if err != nil || len(blobs) != 1 {
		t.Fatalf("blobs = %v", blobs)
	}
	// Blob refs carry no extension: the declared mime (?type=) unlocks inline
	// from the strict allowlist; without the hint it stays a download.
	resp2, _ := e.do(t, mustRequest(t, http.MethodGet,
		e.ts.URL+"/files/"+blobs[0].Key+"?type=image/png", nil))
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("get png = %d", resp2.StatusCode)
	}
	if ct := resp2.Header.Get("Content-Type"); ct != "image/png" {
		t.Errorf("png content-type = %q", ct)
	}
	if cd := resp2.Header.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("png disposition = %q, want inline (image allowlist)", cd)
	}
	// A non-allowlisted hint can never unlock inline.
	resp3, _ := e.do(t, mustRequest(t, http.MethodGet,
		e.ts.URL+"/files/"+blobs[0].Key+"?type=text/html", nil))
	if cd := resp3.Header.Get("Content-Disposition"); cd != "attachment" {
		t.Errorf("text/html hint disposition = %q, want attachment (strict allowlist)", cd)
	}

	// Traversal ref rejected.
	resp4, _ := e.do(t, mustRequest(t, http.MethodGet, e.ts.URL+"/files/../etc/passwd", nil))
	if resp4.StatusCode != http.StatusBadRequest && resp4.StatusCode != http.StatusNotFound {
		t.Errorf("traversal ref = %d, want 400/404", resp4.StatusCode)
	}
}

// --- Health endpoint ------------------------------------------------------

func TestHealth(t *testing.T) {
	e := newEnv(t, nil)
	resp, body := e.do(t, mustRequest(t, http.MethodGet, e.ts.URL+"/api/v1/health", nil))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health = %d: %v", resp.StatusCode, body)
	}
	if body["status"] != "ok" {
		t.Fatalf("health status = %v", body["status"])
	}
}

// --- Explicit-testRun upload stays live (live transports) ------------------

func TestExplicitTestRunUploadStaysLive(t *testing.T) {
	e := newEnv(t, nil)
	_, lbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/live2/testruns",
		strings.NewReader(`{"external_ref":"watch#1"}`)))
	testRunID := lbody["id"].(string)

	files := junitFixture(t, "junit-basic.xml")
	// Upload via the explicit-testRun endpoint: no implicit finish.
	resp, ubody := e.postMultipart(t,
		"/api/v1/projects/live2/testruns/"+testRunID+"/uploads", files, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, ubody)
	}
	if ubody["lifecycle"] != "live" {
		t.Fatalf("lifecycle = %v, want live (explicit testRun uploads serve live transports)", ubody["lifecycle"])
	}
}

// --- ?live=1 keeps a project-level batch open ------------------------------

func TestProjectUploadLiveParam(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	resp, body := e.postMultipart(t, "/api/v1/projects/live3/uploads?live=1", files,
		map[string]string{"X-Testrun-Ref": "live#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	if body["lifecycle"] != "live" {
		t.Fatalf("lifecycle = %v, want live (?live=1 suppresses auto-finish)", body["lifecycle"])
	}
}

// --- Racing uploads: version allocation is transactional (fix 1) ----------

// TestConcurrentIdenticalUploadsIdempotent races two identical uploads that
// auto-create the same testRun: both land 200, the counters are unchanged
// (single upload's counts), and only ONE version per file exists.
func TestConcurrentIdenticalUploadsIdempotent(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	payload, contentType := multipartBody(t, files)

	const racers = 4
	statusCodes := make([]int, racers)
	bodies := make([]map[string]any, racers)
	// Racers hand their result to a single collector over a buffered
	// channel — goroutines own their in-flight result, the collector owns
	// the slices (no shared-collection writes from goroutines).
	type racerRes struct {
		i    int
		code int
		body map[string]any
	}
	resCh := make(chan racerRes, racers)
	var wg sync.WaitGroup
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			req, err := http.NewRequest(http.MethodPost,
				e.ts.URL+"/api/v1/projects/race1/uploads", bytes.NewReader(payload))
			if err != nil {
				resCh <- racerRes{i, 0, map[string]any{"error": err.Error()}}
				return
			}
			req.Header.Set("Content-Type", contentType)
			req.Header.Set("X-Testrun-Ref", "same#1")
			code, body := e.doQuiet(req)
			resCh <- racerRes{i, code, body}
		}(i)
	}
	wg.Wait()
	close(resCh)
	for r := range resCh {
		statusCodes[r.i], bodies[r.i] = r.code, r.body
	}

	// Determinism under concurrency: every racer lands on the SAME run id
	// (the deterministic mint's whole point — first body wins the compare).
	var testRunID any
	for i := 0; i < racers; i++ {
		if statusCodes[i] != http.StatusOK {
			t.Fatalf("racer %d = %d: %v", i, statusCodes[i], bodies[i])
		}
		if testRunID == nil {
			testRunID = bodies[i]["testrunId"]
			if s, ok := testRunID.(string); ok {
				wantRunID(t, s)
			}
		}
		if got := bodies[i]["testrunId"]; got != testRunID {
			t.Errorf("racer %d testRunId = %v, want %s", i, got, testRunID)
		}
	}
	// Counters identical across all responses and equal to a single upload.
	for i := 1; i < racers; i++ {
		c0, ci := counters(t, bodies[0]), counters(t, bodies[i])
		for _, k := range []string{"total", "passed", "failed", "broken", "skipped", "unknown", "flaky"} {
			if c0[k] != ci[k] {
				t.Fatalf("racer %d counters diverged: %v vs %v", i, c0, ci)
			}
		}
	}
	if f64(t, counters(t, bodies[0]), "total") != 2 || f64(t, counters(t, bodies[0]), "flaky") != 1 {
		t.Fatalf("counters = %v, want the single-upload values (2 total / 1 flaky)", counters(t, bodies[0]))
	}
	// Exactly one testRun row and one stored version per file; no -v2 keys.
	testRuns := queryStrings(t, e, `SELECT id FROM testruns WHERE external_ref = 'same#1'`)
	if len(testRuns) != 1 {
		t.Fatalf("testRun rows = %d, want 1", len(testRuns))
	}
	versions := queryStrings(t, e,
		`SELECT DISTINCT version || '' FROM upload_files WHERE testrun_id = ?`, testRunID)
	if len(versions) != 1 || versions[0] != "1" {
		t.Fatalf("distinct versions = %v, want [1] only (no second version)", versions)
	}
	runID, _ := testRunID.(string)
	suffixed := queryStrings(t, e,
		`SELECT storage_key FROM upload_files WHERE testrun_id = ? AND storage_key LIKE '%-v2'`, runID)
	if len(suffixed) != 0 {
		t.Fatalf("versioned keys appeared for identical uploads: %v", suffixed)
	}
	assertRegistryBytesMatch(t, e, runID)
}

// TestConcurrentChangedContentUploadsVersioned races two uploads of the SAME
// file with DIFFERENT content: both land 200 with sequential versions (no
// silent overwrite) and every stored version's bytes match its registry
// hash.
func TestConcurrentChangedContentUploadsVersioned(t *testing.T) {
	e := newEnv(t, nil)
	files := allureFixture(t)
	name := "00-login-passed-result.json"

	// Warm-up: version 1 committed serially.
	resp, body := e.postMultipart(t, "/api/v1/projects/race2/uploads?live=1",
		map[string][]byte{name: files[name]}, map[string]string{"X-Testrun-Ref": "chg#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("warm-up = %d: %v", resp.StatusCode, body)
	}
	testRunID := body["testrunId"].(string)

	// Two variants of the same result file.
	variants := make([]map[string][]byte, 2)
	for i, status := range []string{"failed", "broken"} {
		var m map[string]any
		if err := json.Unmarshal(files[name], &m); err != nil {
			t.Fatalf("unmarshal fixture: %v", err)
		}
		m["status"] = status
		m["statusMessage"] = fmt.Sprintf("variant %d", i)
		raw, _ := json.Marshal(m)
		variants[i] = map[string][]byte{name: raw}
	}
	payloads := make([][]byte, 2)
	contentTypes := make([]string, 2)
	for i := range variants {
		payloads[i], contentTypes[i] = multipartBody(t, variants[i])
	}

	var wg sync.WaitGroup
	statusCodes := make([]int, 2)
	bodies := make([]map[string]any, 2)
	// Same collector idiom as the identical-racers test above: goroutines
	// transfer their result over a buffered channel, the single collector
	// owns the slices (no shared-collection writes from goroutines).
	type variantRes struct {
		i    int
		code int
		body map[string]any
	}
	resCh := make(chan variantRes, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			req, err := http.NewRequest(http.MethodPost,
				e.ts.URL+"/api/v1/projects/race2/uploads?live=1", bytes.NewReader(payloads[i]))
			if err != nil {
				resCh <- variantRes{i, 0, map[string]any{"error": err.Error()}}
				return
			}
			req.Header.Set("Content-Type", contentTypes[i])
			req.Header.Set("X-Testrun-Ref", "chg#1")
			code, body := e.doQuiet(req)
			resCh <- variantRes{i, code, body}
		}(i)
	}
	wg.Wait()
	close(resCh)
	for r := range resCh {
		statusCodes[r.i], bodies[r.i] = r.code, r.body
	}
	for i := 0; i < 2; i++ {
		if statusCodes[i] != http.StatusOK {
			t.Fatalf("variant %d = %d: %v", i, statusCodes[i], bodies[i])
		}
	}

	// Sequential immutable versions 1, 2, 3 — never a silent overwrite.
	versions := queryStrings(t, e,
		`SELECT version || '' FROM upload_files WHERE testrun_id = ? AND filename = ? AND status != 'noop' ORDER BY version`,
		testRunID, name)
	if len(versions) != 3 || versions[0] != "1" || versions[1] != "2" || versions[2] != "3" {
		t.Fatalf("versions = %v, want 1,2,3 (sequential)", versions)
	}
	assertRegistryBytesMatch(t, e, testRunID)
	// Never double-counted: one result for the file's case.
	results := queryStrings(t, e,
		`SELECT status FROM test_results WHERE testrun_id = ? AND filename = ?`, testRunID, name)
	if len(results) != 1 {
		t.Fatalf("result rows = %d, want 1 (replaced, not accumulated): %v", len(results), results)
	}
	if results[0] != "failed" && results[0] != "broken" {
		t.Fatalf("surviving status = %q, want one of the variants", results[0])
	}
}

// --- Per-result live lane: retries across requests (fix 3) ----------------

func TestPerResultLaneRetryAcrossRequests(t *testing.T) {
	e := newEnv(t, nil)
	_, lbody := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/lanelab/testruns",
		strings.NewReader(`{"external_ref":"agent#9"}`)))
	testRunID := lbody["id"].(string)

	post := func(payload string) map[string]any {
		req := mustRequest(t, http.MethodPost,
			e.ts.URL+"/api/v1/projects/lanelab/testruns/"+testRunID+"/results",
			strings.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		resp, body := e.do(t, req)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("per-result POST = %d: %v", resp.StatusCode, body)
		}
		return body
	}

	first := post(`{"uuid":"uuid-a","historyId":"hist-1","name":"login","fullName":"suite.login","status":"passed"}`)
	_ = first
	post(`{"uuid":"uuid-b","historyId":"hist-1","name":"login","fullName":"suite.login","status":"failed"}`)

	// The second attempt retries the FIRST across the request boundary:
	// retry_of points at uuid-a's result and the latest flag flips.
	ids := queryStrings(t, e,
		`SELECT id FROM test_results WHERE testrun_id = ? AND filename = 'uuid-a-result.json'`, testRunID)
	if len(ids) != 1 {
		t.Fatalf("first attempt rows = %d", len(ids))
	}
	retryRows := queryStrings(t, e,
		`SELECT retry_of FROM test_results WHERE testrun_id = ? AND filename = 'uuid-b-result.json'`, testRunID)
	if len(retryRows) != 1 || retryRows[0] != ids[0] {
		t.Fatalf("retry_of = %v, want %s (cross-batch retry chain)", retryRows, ids[0])
	}
	flags := queryStrings(t, e,
		`SELECT is_latest || '' FROM test_results WHERE testrun_id = ? ORDER BY seq`, testRunID)
	if len(flags) != 2 || flags[0] != "0" || flags[1] != "1" {
		t.Fatalf("is_latest flags = %v, want [0 1] (latest seq wins)", flags)
	}
	// Verdict follows the latest attempt; the case counts once and is flaky.
	vs := queryStrings(t, e, `SELECT verdict FROM testruns WHERE id = ?`, testRunID)
	if len(vs) != 1 || vs[0] != "failed" {
		t.Fatalf("verdict = %v, want failed (latest attempt)", vs)
	}
	fl := queryStrings(t, e, `SELECT cnt_flaky || '' FROM testruns WHERE id = ?`, testRunID)
	if len(fl) != 1 || fl[0] != "1" {
		t.Fatalf("flaky = %v, want 1 (attempts disagreed)", fl)
	}
}

// --- Late attachments across batches (fix 8) --------------------------------

func TestLateAttachmentBatchLinkedAndEventEmitted(t *testing.T) {
	e := newEnv(t, nil)
	const attName = "8f2c1e55-attachment.txt"
	result := fmt.Sprintf(`{"uuid":"uuid-late","historyId":"hist-late","name":"attach", "fullName":"suite.attach","status":"failed",`+
		`"attachments":[{"name":"log","source":%q,"type":""}]}`, attName)

	// Batch 1: the result alone (attachment not yet uploaded) — live mode.
	resp, body := e.postMultipart(t, "/api/v1/projects/attlab/uploads?live=1",
		map[string][]byte{"00-late-result.json": []byte(result)},
		map[string]string{"X-Testrun-Ref": "att#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("result batch = %d: %v", resp.StatusCode, body)
	}
	testRunID := body["testrunId"].(string)
	if rows := queryStrings(t, e, `SELECT id FROM attachments WHERE testrun_id = ?`, testRunID); len(rows) != 0 {
		t.Fatalf("attachment rows before the file arrives = %v", rows)
	}

	// Batch 2: the attachment file, later and alone.
	content := []byte("plain log text — definitely not binary")
	resp2, body2 := e.postMultipart(t, "/api/v1/projects/attlab/uploads?live=1",
		map[string][]byte{attName: content}, map[string]string{"X-Testrun-Ref": "att#1"})
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("late attachment batch = %d: %v", resp2.StatusCode, body2)
	}

	rows := queryStrings(t, e,
		`SELECT name || '|' || mime || '|' || ref FROM attachments WHERE testrun_id = ?`, testRunID)
	if len(rows) != 1 {
		t.Fatalf("attachment rows = %v, want one link to the result", rows)
	}
	want := "log|text/plain; charset=utf-8|" + model.DefaultOrgID + "/blobs/" + sha256Hex(content)
	if rows[0] != want {
		t.Fatalf("attachment row = %q, want %q (sniffed mime, content-addressed ref)", rows[0], want)
	}
	if evs := outboxEvents(t, e, testRunID); !containsStr(evs, "attachment.stored") {
		t.Fatalf("attachment.stored event missing: %v", evs)
	}
	if ok, err := e.store.Exists(context.Background(), model.DefaultOrgID+"/blobs/"+sha256Hex(content)); err != nil || !ok {
		t.Fatalf("blob object exists = %v err=%v", ok, err)
	}

	// Reverse order on a fresh testRun: attachment first, result second.
	resp3, body3 := e.postMultipart(t, "/api/v1/projects/attlab/uploads?live=1",
		map[string][]byte{"9d41-attachment.txt": []byte("early bytes")},
		map[string]string{"X-Testrun-Ref": "att#2"})
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("early attachment batch = %d: %v", resp3.StatusCode, body3)
	}
	testRun2 := body3["testrunId"].(string)
	result2 := `{"uuid":"uuid-early","historyId":"hist-early","name":"attach2","fullName":"suite.attach2","status":"passed",` +
		`"attachments":[{"name":"early","source":"9d41-attachment.txt","type":"text/plain"}]}`
	resp4, body4 := e.postMultipart(t, "/api/v1/projects/attlab/uploads?live=1",
		map[string][]byte{"00-early-result.json": []byte(result2)},
		map[string]string{"X-Testrun-Ref": "att#2"})
	if resp4.StatusCode != http.StatusOK {
		t.Fatalf("result-after-attachment batch = %d: %v", resp4.StatusCode, body4)
	}
	if rows2 := queryStrings(t, e, `SELECT name FROM attachments WHERE testrun_id = ?`, testRun2); len(rows2) != 1 {
		t.Fatalf("reverse-order attachment rows = %v, want one", rows2)
	}
}

func containsStr(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}

// --- Finish endpoint body semantics (fix 2) ---------------------------------

func TestFinishEndpointBodySemantics(t *testing.T) {
	e := newEnv(t, nil)
	mk := func(ref string) string {
		resp, lbody := e.do(t, mustRequest(t, http.MethodPost,
			e.ts.URL+"/api/v1/projects/finlab/testruns",
			strings.NewReader(fmt.Sprintf(`{"external_ref":%q}`, ref))))
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("create %s = %d: %v", ref, resp.StatusCode, lbody)
		}
		return lbody["id"].(string)
	}

	// {status:"passed"} is an informational hint, NOT finish_reason: 200 with
	// finish_reason explicit, and the executor context from the body lands.
	id1 := mk("fin#1")
	resp, fbody := e.finishTestRun(t, "finlab", id1, `{"status":"passed","executor":{"name":"gha","type":"ci","buildName":"main","buildOrder":7}}`)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("finish with status hint = %d: %v", resp.StatusCode, fbody)
	}
	if fbody["finishReason"] != "explicit" {
		t.Fatalf("finishReason = %v, want explicit (status is not finish_reason)", fbody["finishReason"])
	}
	props := queryStrings(t, e,
		`SELECT key || '=' || value FROM testrun_properties WHERE testrun_id = ? ORDER BY key`, id1)
	joined := strings.Join(props, ",")
	if !strings.Contains(joined, "executor.name=gha") || !strings.Contains(joined, "build.order=7") {
		t.Fatalf("executor context not stored: %v", props)
	}

	// finish_reason outside the normative enum → 400.
	id2 := mk("fin#2")
	resp2, b2 := e.finishTestRun(t, "finlab", id2, `{"finish_reason":"all-done"}`)
	if resp2.StatusCode != http.StatusBadRequest {
		t.Fatalf("invalid finish_reason = %d, want 400: %v", resp2.StatusCode, b2)
	}
	if b2["error"] != "invalid-finish-reason" {
		t.Fatalf("error code = %v", b2["error"])
	}
	if lc := queryStrings(t, e, `SELECT lifecycle FROM testruns WHERE id = ?`, id2); lc[0] != "live" {
		t.Fatalf("lifecycle after rejected finish = %v, want live", lc)
	}

	// Valid enum values pass through.
	id3 := mk("fin#3")
	resp3, b3 := e.finishTestRun(t, "finlab", id3, `{"finish_reason":"timeout"}`)
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("timeout finish = %d: %v", resp3.StatusCode, b3)
	}
	if b3["finishReason"] != "timeout" {
		t.Fatalf("finishReason = %v, want timeout", b3["finishReason"])
	}
}

// --- Idempotent testRun create: second call is 200, not 201 (fix 14) --------

func TestCreateTestRunIdempotentSecondCall200(t *testing.T) {
	e := newEnv(t, nil)
	resp, body := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/idem/testruns",
		strings.NewReader(`{"external_ref":"idem#1","title":"once"}`)))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("first create = %d: %v", resp.StatusCode, body)
	}
	firstID := body["id"].(string)
	resp2, body2 := e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/idem/testruns",
		strings.NewReader(`{"external_ref":"idem#1","title":"again"}`)))
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("idempotent re-create = %d, want 200: %v", resp2.StatusCode, body2)
	}
	if body2["id"] != firstID {
		t.Fatalf("re-create id = %v, want %s", body2["id"], firstID)
	}
	if testRuns := queryStrings(t, e, `SELECT id FROM testruns WHERE external_ref = 'idem#1'`); len(testRuns) != 1 {
		t.Fatalf("testRun rows = %d, want 1", len(testRuns))
	}
}

// --- Upload limits: 413 semantics (fix 11) -----------------------------------

func TestUploadBodyCap413(t *testing.T) {
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Limits.MaxBodyBytes = 8 << 10
	})
	big := make([]byte, 32<<10)
	for i := range big {
		big[i] = 'x'
	}
	resp, body := e.postMultipart(t, "/api/v1/projects/caps/uploads",
		map[string][]byte{"big.bin": big}, map[string]string{"X-Testrun-Ref": "cap#1"})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("over-cap multipart = %d, want 413: %v", resp.StatusCode, body)
	}
	if body["error"] != "body-too-large" {
		t.Fatalf("error code = %v, want body-too-large", body["error"])
	}
}

func TestMultipartPartsCap413(t *testing.T) {
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Limits.MaxMultipartParts = 3
	})
	files := map[string][]byte{
		"a.json": []byte("{}"), "b.json": []byte("{}"), "c.json": []byte("{}"), "d.json": []byte("{}"),
	}
	resp, body := e.postMultipart(t, "/api/v1/projects/caps/uploads", files,
		map[string]string{"X-Testrun-Ref": "cap#2"})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("over-parts multipart = %d, want 413: %v", resp.StatusCode, body)
	}
	if body["error"] != "too-many-parts" {
		t.Fatalf("error code = %v, want too-many-parts", body["error"])
	}
}

func TestPerFileCap413(t *testing.T) {
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Limits.MaxFileBytes = 1024
	})
	resp, body := e.postMultipart(t, "/api/v1/projects/caps/uploads",
		map[string][]byte{"big.bin": bytes.Repeat([]byte("y"), 4096)},
		map[string]string{"X-Testrun-Ref": "cap#3"})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("per-file over-cap = %d, want 413: %v", resp.StatusCode, body)
	}
	if body["error"] != "file-too-large" {
		t.Fatalf("error code = %v, want file-too-large", body["error"])
	}
}

func TestZipBombGuard413(t *testing.T) {
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Limits.MaxBodyBytes = 64 << 10
		cfg.Limits.ZipBombFactor = 1
	})
	// Each entry is under the body cap; the uncompressed TOTAL exceeds it.
	entries := map[string][]byte{
		"e1.bin": bytes.Repeat([]byte("a"), 48<<10),
		"e2.bin": bytes.Repeat([]byte("b"), 48<<10),
		"e3.bin": bytes.Repeat([]byte("c"), 48<<10),
	}
	resp, body := e.postZip(t, "/api/v1/projects/caps/uploads", buildZip(t, entries),
		map[string]string{"X-Testrun-Ref": "cap#4"})
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("zip bomb = %d, want 413: %v", resp.StatusCode, body)
	}
	if body["error"] != "zip-bomb" {
		t.Fatalf("error code = %v, want zip-bomb", body["error"])
	}
}

// --- /files zip-report disposition (fix 14) ---------------------------------

func TestFilesZipReportInlineDisposition(t *testing.T) {
	e := newEnv(t, nil)
	resp, body := e.postMultipart(t, "/api/v1/projects/zipserv/uploads?live=1",
		map[string][]byte{"report.zip": []byte("PK\x03\x04not-really-a-zip")},
		map[string]string{"X-Testrun-Ref": "zipserv#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("upload = %d: %v", resp.StatusCode, body)
	}
	testRunID := body["testrunId"].(string)
	resp2, _ := e.do(t, mustRequest(t, http.MethodGet,
		e.ts.URL+fmt.Sprintf("/files/p/zipserv/l/%s/raw/report.zip", testRunID), nil))
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("get zip = %d", resp2.StatusCode)
	}
	if ct := resp2.Header.Get("Content-Type"); ct != "application/zip" {
		t.Errorf("zip content-type = %q", ct)
	}
	if cd := resp2.Header.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("zip disposition = %q, want inline (zip-report allowlist)", cd)
	}
}

// --- Transform policies end-to-end (fix 5) ----------------------------------

// failingSidecar is a transform hook that always fails, under either policy.
type failingSidecar struct{ policy ingest.Policy }

func (failingSidecar) Kind() string            { return "sidecar" }
func (failingSidecar) ID() string              { return "flaky-sidecar" }
func (failingSidecar) Version() string         { return "1" }
func (f failingSidecar) Policy() ingest.Policy { return f.policy }
func (failingSidecar) Apply(context.Context, []model.Result) error {
	return fmt.Errorf("plugin down")
}

func TestTransformFailOpenRecordsSkipFlag(t *testing.T) {
	e := newEnv(t, func(_ *config.Config, opts *ingest.Options) {
		opts.Transforms = []ingest.Transform{failingSidecar{policy: ingest.FailOpen}}
	})
	files := junitFixture(t, "junit-basic.xml")
	resp, body := e.postMultipart(t, "/api/v1/projects/tf/uploads", files,
		map[string]string{"X-Testrun-Ref": "tf#1"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("fail-open upload = %d: %v", resp.StatusCode, body)
	}
	batchID, _ := body["batchId"].(string)
	if batchID == "" {
		t.Fatalf("no batchId: %v", body)
	}
	flags := queryStrings(t, e,
		`SELECT transform_skipped || '' FROM upload_batches WHERE id = ?`, batchID)
	if len(flags) != 1 || flags[0] != "1" {
		t.Fatalf("transform_skipped = %v, want 1 (fail-open flag recorded)", flags)
	}
	if f64(t, counters(t, body), "total") != 4 {
		t.Fatalf("fail-open counters = %v (results pass through)", body["counters"])
	}
}

func TestTransformFailClosedAbortsIndexing(t *testing.T) {
	e := newEnv(t, func(_ *config.Config, opts *ingest.Options) {
		opts.Transforms = []ingest.Transform{failingSidecar{policy: ingest.FailClosed}}
	})
	files := junitFixture(t, "junit-basic.xml")
	resp, body := e.postMultipart(t, "/api/v1/projects/tf2/uploads", files,
		map[string]string{"X-Testrun-Ref": "tf#2"})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("fail-closed upload = %d, want 409: %v", resp.StatusCode, body)
	}
	if body["error"] != "transform-fail-closed" {
		t.Fatalf("error code = %v", body["error"])
	}
	// Nothing indexed: no testRun/batch/registry/result rows survive (the
	// mint-time id is internal to ingest — assert the project lane is empty).
	if n := queryStrings(t, e, `SELECT id FROM testruns WHERE project_id = 'tf2'`); len(n) != 0 {
		t.Fatalf("testRun row indexed despite fail-closed abort")
	}
	if n := queryStrings(t, e, `SELECT id FROM upload_batches WHERE project_id = 'tf2'`); len(n) != 0 {
		t.Fatalf("batch rows indexed despite fail-closed abort")
	}
	// NOTHING is stored (fable B3-03: the abort happens BEFORE the
	// transaction — not even the raw object is parked; the 409's
	// "retry as a unit" is the whole contract). The pre-B3-03 behavior
	// parked raw bytes first (append-only) — the decided law moved the
	// abort ahead of staging.
	objs, lerr := e.store.List(context.Background(), "p/tf2/l/")
	if lerr != nil {
		t.Fatalf("list raw: %v", lerr)
	}
	for _, o := range objs {
		if strings.HasSuffix(o.Key, "/raw/junit-basic.xml") {
			t.Fatalf("raw bytes parked despite fail-closed abort (the abort precedes staging): %v", o.Key)
		}
	}
}

// --- helpers ---------------------------------------------------------------

func mustRequest(t *testing.T, method, url string, r io.Reader) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	return req
}

// postZip uploads a zip archive. It returns e.do's response, whose body
// e.do read to its end and closed (see postMultipart).
//
//bodyclose:handled
func (e *env) postZip(t *testing.T, url string, zipBytes []byte, hdr map[string]string) (*http.Response, map[string]any) {
	t.Helper()
	req := mustRequest(t, http.MethodPost, e.ts.URL+url, bytes.NewReader(zipBytes))
	req.Header.Set("Content-Type", "application/zip")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	return e.do(t, req)
}

// finishTestRun posts a finish payload for one of project's testruns. It
// returns e.do's response, whose body e.do read to its end and closed
// (see postMultipart).
//
//bodyclose:handled
func (e *env) finishTestRun(t *testing.T, project, testRunID, payload string) (*http.Response, map[string]any) {
	t.Helper()
	return e.do(t, mustRequest(t, http.MethodPost,
		e.ts.URL+"/api/v1/projects/"+project+"/testruns/"+testRunID+"/finish",
		strings.NewReader(payload)))
}

// buildZip packs files into an in-memory zip archive (entry order sorted
// for deterministic parse order).
func buildZip(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fw, err := zw.Create(n)
		if err != nil {
			t.Fatalf("zip entry %s: %v", n, err)
		}
		if _, err := fw.Write(files[n]); err != nil {
			t.Fatalf("zip write %s: %v", n, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}
