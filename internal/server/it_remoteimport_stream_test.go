package server_test

// it_remoteimport_stream_test.go — the streaming import lane's server
// slice (openspec add-streaming-import): transport-honest preflight
// refusal BEFORE any body fetch, and multi-batch imports landing live
// (one import.progress batch frame per landed batch, the run growing
// in the UI, lifecycle=finished after the last batch).

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/server"
)

// genImportResultsDir writes n minimal allure2 result files (shared
// with the importfmt package's own generator by content shape).
func genImportResultsDir(t *testing.T, dir string, n int) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < n; i++ {
		body := fmt.Sprintf(`{"uuid":"uid-%04d","name":"case %d","status":"passed","start":%d,"stop":%d,"labels":[{"name":"suite","value":"gen"}]}`,
			i, i, 1700000000000+i, 1700000001000+i)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("uid-%04d-result.json", i)), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// listingSource serves dir as an apache-style listing tree and counts
// RESULT-FILE body fetches (listing pages are metadata — the preflight
// may fetch those; the refusal promise is about report bodies).
func listingSource(t *testing.T, dir string) (*httptest.Server, *int64) {
	t.Helper()
	var bodyFetches int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := filepath.Join(dir, filepath.Clean("/"+r.URL.Path))
		if st, err := os.Stat(p); err == nil && !st.IsDir() { //nolint:gosec // G703: the test's own fixture server: r.URL.Path is confined under the fixture dir by the leading-slash Clean join, and its only client is the server under test fetching the fixture's own listing (fix-lint-gosec, R-LG-4)
			if strings.HasSuffix(p, "-result.json") {
				atomic.AddInt64(&bodyFetches, 1)
			}
			http.ServeFile(w, r, p) //nolint:gosec // G703: the test's own fixture server: r.URL.Path is confined under the fixture dir by the leading-slash Clean join, and its only client is the server under test fetching the fixture's own listing (fix-lint-gosec, R-LG-4)
			return
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		var b strings.Builder
		b.WriteString("<html><body>")
		for _, e := range entries {
			href := e.Name()
			if e.IsDir() {
				href += "/"
			}
			fmt.Fprintf(&b, `<a href="%s">%s</a> `, href, e.Name())
		}
		b.WriteString("</body></html>")
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(b.String()))
	}))
	t.Cleanup(srv.Close)
	return srv, &bodyFetches
}

// streamingEnv boots a second server over newEnv's DB/storage with
// the pre-auth per-IP rate limiter OFF (the streaming tests are busy
// pollers — the 120/min default would throttle them mid-import).
// Returns the env (for DB/run-detail asserts) plus an importClient
// bound to the unthrottled server.
func streamingEnv(t *testing.T, cfgFn func(*config.Config)) (*env, importClient) {
	t.Helper()
	e := newEnv(t, nil)
	cfg := importEnvConfig()
	cfgFn(cfg)
	srv := server.NewWithOptions(cfg, e.dbh, e.store, e.svc, nil, server.Options{IPRatePerMin: -1})
	ts := serveEnv(t, srv)
	return e, importClient{t: t, base: ts.URL, client: e.client}
}

// TestRemoteImportPreflightRefuses pins the spec scenario: a source
// projecting over the file-count cap refuses with the projected
// numbers BEFORE any report body is fetched — via the DEPLOYMENT
// cap AND via a per-job override that differs from it (folded from
// the deleted TestRemoteImportMaxFilesOverrideLowersCap: the refusal
// must carry the REQUEST's cap, not the deployment's).
func TestRemoteImportPreflightRefuses(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) {
		cfg.Imports.AllowPrivateHosts = true
		cfg.Imports.MaxFiles = 3
	})
	dir := t.TempDir()
	genImportResultsDir(t, dir, 8)
	src, bodyFetches := listingSource(t, dir)
	createImportRun(t, c, "imp", "preflight#1")

	status, parsed := c.post("/api/v1/projects/imp/testruns/preflight#1/remote-import",
		`{"url":"`+src.URL+`/"}`)
	if status != http.StatusAccepted {
		t.Fatalf("POST = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)

	final := importStatus(t, c, "imp", "preflight#1", jobID, "error", 15*time.Second)
	errObj, _ := final["error"].(map[string]any)
	if code, _ := errObj["code"].(string); code != "cap-exceeded" {
		t.Fatalf("error code = %v, want cap-exceeded (%v)", errObj, final)
	}
	if status, _ := errObj["status"].(float64); status != 413 {
		t.Fatalf("error status = %v, want 413", errObj)
	}
	msg, _ := errObj["message"].(string)
	if !strings.Contains(msg, "4") || !strings.Contains(msg, "3") {
		t.Fatalf("refusal must carry the projected numbers (4 files > cap 3): %q", msg)
	}
	if n := atomic.LoadInt64(bodyFetches); n != 0 {
		t.Fatalf("preflight refusal fetched %d result-file bodies, want 0", n)
	}
	// The run never finished — nothing landed (a fresh run is live).
	assertRunLifecycle(t, e, "imp", final["testrunId"].(string), "live", "")

	// The per-job override leg (folded): a request max_files that
	// DIFFERS from the deployment cap (2 vs the env's 3) must refuse
	// with the REQUEST's cap in the message — "4 files > cap 2", never
	// the deployment cap 3. A regression that ignores the override
	// would print "cap 3" and fail this check — the distinction the
	// deleted test existed to pin.
	createImportRun(t, c, "imp", "maxfiles-lower#1")
	status, parsed = c.post("/api/v1/projects/imp/testruns/maxfiles-lower#1/remote-import",
		`{"url":"`+src.URL+`/","max_files":2}`)
	if status != http.StatusAccepted {
		t.Fatalf("lower-cap POST = %d: %v", status, parsed)
	}
	data, _ = parsed["data"].(map[string]any)
	jobID2, _ := data["jobId"].(string)
	final2 := importStatus(t, c, "imp", "maxfiles-lower#1", jobID2, "error", 15*time.Second)
	errObj2, _ := final2["error"].(map[string]any)
	if code, _ := errObj2["code"].(string); code != "cap-exceeded" {
		t.Fatalf("lower-cap error code = %v, want cap-exceeded (%v)", errObj2, final2)
	}
	msg2, _ := errObj2["message"].(string)
	// cap 2 projects ~3 (the listing walk aborts at cap+1 entries, one
	// past the limit) — the REQUEST's cap, never the deployment's 3.
	if !strings.Contains(msg2, "3") || !strings.Contains(msg2, "cap 2") {
		t.Fatalf("refusal must carry the REQUEST's cap (~3 files > cap 2), not the deployment cap 3: %q", msg2)
	}
	// Still zero result-file bodies across BOTH legs.
	if n := atomic.LoadInt64(bodyFetches); n != 0 {
		t.Fatalf("cap refusals fetched %d result-file bodies, want 0", n)
	}
}

// TestRemoteImportStreamingBatches pins the batched landing: 300 files
// over the default 256-file batches → ≥2 batches, one import.progress
// batch frame each with cumulative counts, everything imported once,
// and the run finished (implicit-batch) after the last batch.
func TestRemoteImportStreamingBatches(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) {
		cfg.Imports.AllowPrivateHosts = true
	})
	dir := t.TempDir()
	genImportResultsDir(t, dir, 300)
	src, _ := listingSource(t, dir)
	runID := createImportRun(t, c, "imp", "stream#1")

	// The window is 180 s (openspec fix-server-red-set-2, R10): the job
	// lands 300 results and then finishes the run (RefreshVerdict and the
	// case maintenance over every case) on the write pool's one connection,
	// interleaved with the consumer's per-event transactions over the 300
	// new events — bounded work, but a 60 s window the battery's load
	// outlived (green alone in 11 s). The finish phase's budget under
	// contention is a ledger item; the window here only stops being one.
	final := waitForImportDone(t, c, "imp", "stream#1", src.URL+"/", "", 180*time.Second)
	counts, _ := final["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported != 300 {
		t.Fatalf("imported = %v, want 300 (%v)", counts, final)
	}

	// One batch frame per landed batch, cumulative counts growing.
	rows, qerr := e.dbh.Read.Query(
		`SELECT payload FROM event_outbox WHERE event_type = 'import.progress' ORDER BY created_at, id`)
	if qerr != nil {
		t.Fatal(qerr)
	}
	defer rows.Close()
	var batchFrames int
	var lastImported float64
	for rows.Next() {
		var raw string
		if serr := rows.Scan(&raw); serr != nil {
			t.Fatal(serr)
		}
		var payload struct {
			Phase  string         `json:"phase"`
			Batch  int            `json:"batch"`
			Counts map[string]int `json:"counts"`
		}
		if json.Unmarshal([]byte(raw), &payload) != nil {
			continue
		}
		if payload.Phase != "batch" {
			continue
		}
		batchFrames++
		lastImported = float64(payload.Counts["imported"])
	}
	if rerr := rows.Err(); rerr != nil && !errors.Is(rerr, sql.ErrNoRows) {
		t.Fatal(rerr)
	}
	if batchFrames < 2 {
		t.Fatalf("expected ≥2 batch frames (256-file default batches over 300 files), got %d", batchFrames)
	}
	if lastImported != 300 {
		t.Fatalf("last batch frame counts imported = %v, want 300", lastImported)
	}
	assertRunLifecycle(t, e, "imp", runID, "finished", "implicit-batch")
}

// TestRemoteImportStreamingZipBoundedDisk pins the zip path end to
// end: a zip on a range-serving host imports through the Range
// transport — the ARCHIVE itself is never pulled whole (bounded
// classification prefix + ranged member reads + HEAD probes only).
func TestRemoteImportStreamingZipBoundedDisk(t *testing.T) {
	t.Parallel()
	e, c := streamingEnv(t, func(cfg *config.Config) {
		cfg.Imports.AllowPrivateHosts = true
	})
	dir := t.TempDir()
	genImportResultsDir(t, dir, 6)

	// Build the zip archive of the generated results.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i < 6; i++ {
		name := fmt.Sprintf("allure-results/uid-%04d-result.json", i)
		body, _ := os.ReadFile(filepath.Join(dir, fmt.Sprintf("uid-%04d-result.json", i))) //nolint:gosec // G304: the test's own generated fixture, a file genImportResultsDir wrote under t.TempDir() (fix-lint-gosec, R-LG-4)
		w, cerr := zw.Create(name)
		if cerr != nil {
			t.Fatal(cerr)
		}
		if _, cerr = w.Write(body); cerr != nil {
			t.Fatal(cerr)
		}
	}
	if cerr := zw.Close(); cerr != nil {
		t.Fatal(cerr)
	}
	raw := buf.Bytes()

	var unranged int64
	zipSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Range") == "" {
			atomic.AddInt64(&unranged, 1)
		}
		w.Header().Set("Content-Type", "application/zip")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(raw))
	}))
	t.Cleanup(zipSrv.Close)

	createImportRun(t, c, "imp", "zip#1")
	final := waitForImportDone(t, c, "imp", "zip#1", zipSrv.URL, "", 30*time.Second)
	counts, _ := final["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported != 6 {
		t.Fatalf("imported = %v, want 6 (%v)", counts, final)
	}
	// Unranged requests: one classification prefix probe plus HEAD/
	// range-total probes — never the whole archive body.
	if n := atomic.LoadInt64(&unranged); n > 4 {
		t.Fatalf("unranged requests = %d — the whole zip was fetched", n)
	}
	assertRunLifecycle(t, e, "imp", final["testrunId"].(string), "finished", "implicit-batch")
}
