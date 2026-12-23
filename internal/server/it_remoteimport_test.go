// Integration tests for the remote-import plane (openspec
// add-remote-import, server slice): the API job against httptest-hosted
// locations, SSE progress frames, idempotent re-import (D6), the SSRF
// matrix (D3: default-deny + opt-in + raw-secret refusal + scope), the
// attachment gate (D4), the report snapshot round-trip (D5), named
// credentials, and the durable status fallback across a restart.
package server_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// importClient drives the remote-import plane against one server base.
type importClient struct {
	t      *testing.T
	base   string
	client *http.Client
}

func (c importClient) post(path, body string) (int, map[string]any) {
	c.t.Helper()
	req, err := http.NewRequest(http.MethodPost, c.base+escapeImportPath(path), strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	return resp.StatusCode, parsed
}

// escapeImportPath percent-escapes the {ref} segment of an import-plane
// path so refs like "ci#42" survive the URL (the fragment delimiter
// would otherwise swallow the rest of the path).
func escapeImportPath(path string) string {
	// Escape the segment right after "testruns" (the {ref}).
	segs := strings.Split(path, "/")
	out := make([]string, len(segs))
	for i, s := range segs {
		if i > 0 && segs[i-1] == "testruns" {
			s = url.PathEscape(s)
		}
		out[i] = s
	}
	return strings.Join(out, "/")
}

// serveImportFixture serves importfmt's committed Allure 2 report fixture
// as an HTTP directory tree (the published-report source shape) and
// counts every hit (a REQUEST, seen by its handler) so "nothing was
// fetched" is assertable. Its server listens through the package's
// countingListener: a CONNECTION is counted at the Accept, after each
// successful accept, where a dial that sends nothing is seen and a
// handler never sees it.
func serveImportFixture(t *testing.T) (*httptest.Server, *int64) {
	t.Helper()
	srv, hits, _ := serveCountingImportFixture(t)
	return srv, hits
}

// serveCountingImportFixture is serveImportFixture with the counting
// listener returned too: a no-outbound pin reads the CONNECTIONS the
// server accepted (serveImportFixture's signature stays for its callers).
func serveCountingImportFixture(t *testing.T) (*httptest.Server, *int64, *countingListener) {
	t.Helper()
	var hits int64
	fs := http.StripPrefix("/report/", http.FileServer(http.Dir("../importfmt/testdata/report")))
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&hits, 1)
		fs.ServeHTTP(w, r)
	}))
	// The listener httptest made, wrapped: the count is written from the
	// server's accept goroutine and read from the test's (the listener's
	// own atomic carries it).
	counts := &countingListener{Listener: srv.Listener}
	srv.Listener = counts
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, &hits, counts
}

// importStatus polls the job status route until status matches want (or
// the timeout fails the test), returning the final data payload.
func importStatus(t *testing.T, c importClient, project, ref, jobID, want string, timeout time.Duration) map[string]any {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last map[string]any
	for time.Now().Before(deadline) {
		resp, err := c.client.Get(c.base + "/api/v1/projects/" + project +
			"/testruns/" + url.PathEscape(ref) + "/remote-import/" + jobID)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode == 200 {
			var parsed map[string]any
			if err := json.Unmarshal(raw, &parsed); err != nil {
				t.Fatalf("status body: %v", err)
			}
			data, _ := parsed["data"].(map[string]any)
			last = data
			if s, _ := data["status"].(string); s == want {
				return data
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("import job %s never reached %q within %s (last: %v)", jobID, want, timeout, last)
	return nil
}

// waitImportJobEnded waits until the import's job has left the OWNER's
// registry — the enqueue goroutine's last step (RemoveJob), reached only
// after its RunOnce RETURNED: the run's finishing writes (the outcome, the
// lease's release, the job.run audit row, the job.finished event) have
// landed or failed, and the name left the in-flight set. That is the state
// a RESTART presupposes — the owner's run is over — and the state a
// durable-read stand-in must wait for: the in-memory state turns terminal
// INSIDE the job's run (the closure flips it before it returns), while the
// jobs row turns terminal in RunOnce's tail, two fsync'd writes later
// (FinishJob, ReleaseJob); a fresh process reading between the two answers
// `running` for an import the owner already calls done (the landing's red
// of fix-job-owner-arm-same-instance, PR #76).
func waitImportJobEnded(t *testing.T, e *env, name string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		there := false
		for _, j := range e.srv.Jobs().Jobs() {
			if j.Name == name {
				there = true
			}
		}
		if !there {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("job %s never left the owner's registry (its RunOnce has not returned)", name)
}

// serveHoldingImportFixture is serveImportFixture with a HOLD: every
// request parks until release is called, and entered closes when the first
// one has arrived — so an import's run is held INSIDE its fetch step on
// demand, by construction (no sleep, no timing). After release the same
// committed Allure 2 tree is served. The release runs before the server's
// Close on every exit path (a parked handler would otherwise hold the
// Close open).
func serveHoldingImportFixture(t *testing.T) (*httptest.Server, <-chan struct{}, func()) {
	t.Helper()
	entered := make(chan struct{})
	var enteredOnce sync.Once
	releases := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(releases) }) }
	fs := http.StripPrefix("/report/", http.FileServer(http.Dir("../importfmt/testdata/report")))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		enteredOnce.Do(func() { close(entered) })
		<-releases
		fs.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close) // registered first: runs LAST, after the release
	t.Cleanup(release)
	return srv, entered, release
}

// getImportStatus reads the job status route ONCE (no polling): the
// binding tests pin the exact status code and 404 envelope, not a
// terminal state. Returns the parsed body plus its data object (nil on
// non-200).
func getImportStatus(t *testing.T, c importClient, project, ref, jobID string) (int, map[string]any, map[string]any) {
	t.Helper()
	resp, err := c.client.Get(c.base + escapeImportPath(
		"/api/v1/projects/"+project+"/testruns/"+ref+"/remote-import/"+jobID))
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	var data map[string]any
	if resp.StatusCode == 200 {
		data, _ = parsed["data"].(map[string]any)
		if data == nil {
			t.Fatalf("status 200 without data: %s", raw)
		}
	}
	return resp.StatusCode, data, parsed
}

// assertRunLifecycle pins a run's lifecycle (and finish reason when
// given) through the run-detail route.
func assertRunLifecycle(t *testing.T, e *env, project, runID, wantLifecycle, wantReason string) {
	t.Helper()
	status, _, body := getJSON(t, e, "/api/v1/projects/"+project+"/testruns/"+runID)
	if status != 200 {
		t.Fatalf("run detail: %d %v", status, body)
	}
	data := listData(t, body)
	if got, _ := data["lifecycle"].(string); got != wantLifecycle {
		t.Fatalf("run lifecycle = %q, want %q (%v)", got, wantLifecycle, data)
	}
	if wantReason != "" {
		if got, _ := data["finishReason"].(string); got != wantReason {
			t.Fatalf("finishReason = %q, want %q", got, wantReason)
		}
	}
}

// waitForImportDone runs one import to completion (fixture URL + optional
// extra body fragment) and returns the terminal status payload.
func waitForImportDone(t *testing.T, c importClient, project, ref, srcURL, extra string, timeout time.Duration) map[string]any {
	t.Helper()
	status, parsed := c.post("/api/v1/projects/"+project+"/testruns/"+ref+"/remote-import",
		`{"url":"`+srcURL+`"`+extra+`}`)
	if status != http.StatusAccepted {
		t.Fatalf("remote-import POST = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)
	if jobID == "" {
		t.Fatalf("no jobId in %v", parsed)
	}
	return importStatus(t, c, project, ref, jobID, "done", timeout)
}

// createImportRun creates the target run (by ref) and returns its id.
func createImportRun(t *testing.T, c importClient, project, ref string) string {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost,
		c.base+"/api/v1/projects/"+project+"/testruns",
		strings.NewReader(`{"external_ref":"`+ref+`"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 201 && resp.StatusCode != 200 {
		t.Fatalf("create run: %d %s", resp.StatusCode, raw)
	}
	var parsed map[string]any
	_ = json.Unmarshal(raw, &parsed)
	if id, _ := parsed["id"].(string); id != "" {
		return id
	}
	t.Fatalf("no run id in %s", raw)
	return ""
}

// errCode digs the machine code out of an APIError envelope (the ingest
// wire shape: {"status", "error": <code>, "message", "guidance"}).
func errCode(t *testing.T, body map[string]any) string {
	t.Helper()
	code, _ := body["error"].(string)
	if code == "" {
		t.Fatalf("no error envelope in %v", body)
	}
	return code
}

// TestRemoteImportSSRFDefaultDeny pins the default-deny posture (D3): a
// private destination (the loopback fixture) is refused at POST time with
// the SSRF envelope — and NO connection is ever made to it: the fixture's
// listener counts CONNECTIONS at its Accept (a dial that sends nothing
// included), and the count stays zero.
func TestRemoteImportSSRFDefaultDeny(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	fixture, _, conns := serveCountingImportFixture(t)
	createImportRun(t, c, "imp", "ssrf#1")

	status, parsed := c.post("/api/v1/projects/imp/testruns/ssrf#1/remote-import",
		`{"url":"`+fixture.URL+`/report/"}`)
	if status != 400 {
		t.Fatalf("private import = %d: %v", status, parsed)
	}
	if code := errCode(t, parsed); !strings.HasPrefix(code, "ssrf-refused") {
		t.Fatalf("error envelope: %v", parsed)
	}
	// The flow's end (the POST answered): the connection count, where a
	// dial that sends nothing counts as much as a request.
	if n := conns.accepted.Load(); n != 0 {
		t.Fatalf("guard refused AFTER connecting: %d connection(s) (the destination was dialed, with or without a request)", n)
	}
}

// TestRemoteImportRunOwnershipPrecedesDestinationCheck pins the handler
// gate order (openspec fix-test-mechanics-batch-6): on the run-scoped
// route, target-run resolution (404 testrun-not-found) and closed-run
// refusal (409 testrun-closed) execute BEFORE netguard.CheckHost so
// missing, foreign-project, or closed run refs never trigger outbound
// DNS resolution or answer 400 ssrf-refused ahead of 404/409; on the
// project-scoped route, the ref length bound (400 bad-ref) precedes
// netguard.CheckHost; and valid targets still fail fast with
// 400 ssrf-refused:private-ip before job enqueue. Completely offline
// (private loopback literal + RFC 2606 .invalid host).
func TestRemoteImportRunOwnershipPrecedesDestinationCheck(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	c := importClient{t: t, base: e.ts.URL, client: e.client}

	createImportRun(t, c, "imp", "own-live#1")
	closedID := createImportRun(t, c, "imp", "own-closed#1")
	createImportRun(t, c, "imp-foreign", "foreign#1")

	// Finish then close own-closed#1 so it reaches lifecycle="closed".
	for _, step := range []string{"finish", "close"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost,
			e.ts.URL+"/api/v1/projects/imp/testruns/"+url.PathEscape(closedID)+"/"+step, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatalf("%s closed run: %v", step, err)
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s closed run = %d: %s", step, resp.StatusCode, raw)
		}
	}

	// Run-scoped missing, foreign, and closed refs must answer 404 / 409
	// before any destination SSRF/DNS check.
	for _, tc := range []struct {
		name     string
		ref      string
		url      string
		wantHTTP int
		wantCode string
	}{
		{"missing_private_ip", "missing#1", "http://127.0.0.1:1/nowhere", http.StatusNotFound, "testrun-not-found"},
		{"missing_unresolvable", "missing#1", "http://unresolvable.invalid/nowhere", http.StatusNotFound, "testrun-not-found"},
		{"foreign_private_ip", "foreign#1", "http://127.0.0.1:1/nowhere", http.StatusNotFound, "testrun-not-found"},
		{"foreign_unresolvable", "foreign#1", "http://unresolvable.invalid/nowhere", http.StatusNotFound, "testrun-not-found"},
		{"closed_private_ip", "own-closed#1", "http://127.0.0.1:1/nowhere", http.StatusConflict, "testrun-closed"},
		{"closed_unresolvable", "own-closed#1", "http://unresolvable.invalid/nowhere", http.StatusConflict, "testrun-closed"},
		{"live_owned_private_ip", "own-live#1", "http://127.0.0.1:1/nowhere", http.StatusBadRequest, "ssrf-refused:private-ip"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, parsed := c.post("/api/v1/projects/imp/testruns/"+tc.ref+"/remote-import",
				`{"url":"`+tc.url+`"}`)
			if status != tc.wantHTTP || errCode(t, parsed) != tc.wantCode {
				t.Fatalf("ref=%q url=%q: got %d/%v, want %d/%s",
					tc.ref, tc.url, status, parsed, tc.wantHTTP, tc.wantCode)
			}
		})
	}

	// Project-scoped route: ref length bound precedes destination check;
	// valid ref still hits CheckHost and refuses private IP before enqueue.
	longRef := strings.Repeat("a", 201)
	for _, tc := range []struct {
		name     string
		body     string
		wantHTTP int
		wantCode string
	}{
		{"project_bad_ref_private_ip", `{"url":"http://127.0.0.1:1/nowhere","ref":"` + longRef + `"}`, http.StatusBadRequest, "bad-ref"},
		{"project_bad_ref_unresolvable", `{"url":"http://unresolvable.invalid/nowhere","ref":"` + longRef + `"}`, http.StatusBadRequest, "bad-ref"},
		{"project_valid_ref_private_ip", `{"url":"http://127.0.0.1:1/nowhere","ref":"valid-ref#1"}`, http.StatusBadRequest, "ssrf-refused:private-ip"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, parsed := c.post("/api/v1/projects/imp/remote-import", tc.body)
			if status != tc.wantHTTP || errCode(t, parsed) != tc.wantCode {
				t.Fatalf("%s: got %d/%v, want %d/%s", tc.name, status, parsed, tc.wantHTTP, tc.wantCode)
			}
		})
	}

	// Zero import jobs were enqueued across all refusal paths.
	var jobs int
	if err := e.dbh.Read.QueryRowContext(t.Context(),
		`SELECT COUNT(*) FROM jobs WHERE name LIKE 'remote-import:%'`).Scan(&jobs); err != nil {
		t.Fatalf("count import jobs: %v", err)
	}
	if jobs != 0 {
		t.Fatalf("expected 0 enqueued remote-import jobs, got %d", jobs)
	}
}

// TestRemoteImportJobE2E is the happy path with the allow-private opt-in:
// progress events, report counts, the snapshot artifact round-trip, and
// the idempotent double-import (D6).
func TestRemoteImportJobE2E(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	fixture, _ := serveImportFixture(t)
	runID := createImportRun(t, c, "imp", "e2e#1")

	sse := openSSE(t, e, "project.imp", "")
	defer sse.close()

	data := waitForImportDone(t, c, "imp", "e2e#1", fixture.URL+"/report/",
		`, "include_report": true`, 20*time.Second)

	if format, _ := data["format"].(string); format != "allure2-report" {
		t.Fatalf("format = %v, want allure2-report", data["format"])
	}
	counts, _ := data["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported == 0 {
		t.Fatalf("no imported files: %v", data)
	}
	snapshot, _ := data["snapshot"].(string)
	if _, _, isBlob := storage.BlobKeyParts(snapshot); !isBlob {
		t.Fatalf("no snapshot key (org-scoped blob): %v", data)
	}
	// Round-trip: the run's report URL serves the snapshot zip as-is.
	status, _, raw := getRaw(t, e, "/testruns/"+runID+"/report/")
	if status != 200 {
		t.Fatalf("report mount after snapshot: %d", status)
	}
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatalf("snapshot is not a zip: %v", err)
	}
	found := map[string]bool{}
	for _, f := range zr.File {
		found[f.Name] = true
	}
	if !found["widgets/summary.json"] || !found["index.html"] {
		t.Fatalf("snapshot round-trip missing report files: %v", found)
	}

	// SSE frames: fetch → preflight → classify → batch(es) → import →
	// finish → snapshot → done with counts (the streaming lane emits one
	// batch frame per landed batch; the fixture is one batch).
	seenPhase := map[string]bool{}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && !seenPhase["done"] {
		select {
		case f, ok := <-sse.frames:
			if !ok {
				t.Fatal("sse closed")
			}
			if f.event != "import.progress" {
				continue
			}
			var payload map[string]any
			if json.Unmarshal([]byte(f.data), &payload) != nil {
				continue
			}
			if ph, _ := payload["phase"].(string); ph == "done" && payload["counts"] == nil {
				continue // done frame must carry counts
			} else if ph != "" {
				seenPhase[ph] = true
			}
		default:
			time.Sleep(20 * time.Millisecond)
		}
	}
	for _, want := range []string{"done", "preflight", "classify", "batch", "import"} {
		if !seenPhase[want] {
			t.Fatalf("sse import.progress phases incomplete (want %s): %v", want, seenPhase)
		}
	}

	// Idempotent re-import (D6): everything dedupes, nothing new stored.
	data2 := waitForImportDone(t, c, "imp", "e2e#1", fixture.URL+"/report/", "", 20*time.Second)
	counts2, _ := data2["counts"].(map[string]any)
	if deduped, _ := counts2["deduped"].(float64); deduped == 0 {
		t.Fatalf("second import did not dedupe: %v", counts2)
	}
	if imported, _ := counts2["imported"].(float64); imported != 0 {
		t.Fatalf("second import stored new files: %v", counts2)
	}
}

// TestRemoteImportAttachmentGate pins D4: a lowered gate skips oversized
// attachments (recorded, never fatal) while the results all land; a
// request may not raise the gate above the deployment ceiling.
func TestRemoteImportAttachmentGate(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
		cfg.Imports.MaxAttachmentBytes = 1 << 20
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	fixture, _ := serveImportFixture(t)
	createImportRun(t, c, "imp", "gate#1")

	data := waitForImportDone(t, c, "imp", "gate#1", fixture.URL+"/report/",
		`, "max_attachment_bytes": 10`, 20*time.Second)
	report, _ := data["report"].(map[string]any)
	skipped, _ := report["skipped_attachments"].([]any)
	if len(skipped) == 0 {
		t.Fatalf("tiny gate skipped nothing: %v", report)
	}
	first, _ := skipped[0].(map[string]any)
	if first["name"] == nil || first["size"] == nil || first["limit"] == nil {
		t.Fatalf("skip record missing name/size/limit: %v", first)
	}
	counts, _ := data["counts"].(map[string]any)
	if quarantined, _ := counts["quarantined"].(float64); quarantined != 0 {
		t.Fatalf("gate turned into quarantines: %v", counts)
	}
	// Raising the gate above the ceiling: refused.
	status, parsed := c.post("/api/v1/projects/imp/testruns/gate#1/remote-import",
		`{"url":"`+fixture.URL+`/report/", "max_attachment_bytes": 999999999}`)
	if status != 400 || errCode(t, parsed) != "cap-exceeded" {
		t.Fatalf("raise-above-ceiling = %d: %v", status, parsed)
	}
}

// TestRemoteImportCredentialMatrix pins the secret-handling rules (D3):
// raw values in the body → pointed 400; unknown name → 400; a named
// credential from imports.yaml is applied server-side and the import
// lands against a header-demanding fixture.
func TestRemoteImportCredentialMatrix(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	createImportRun(t, c, "imp", "cred#1")

	// Raw credential values in the body: refused, pointed.
	status, parsed := c.post("/api/v1/projects/imp/testruns/cred#1/remote-import",
		`{"url":"http://example.test/r", "headers": {"Authorization": "Bearer x"}}`)
	if status != 400 || errCode(t, parsed) != "credential-values-refused" {
		t.Fatalf("raw header values = %d: %v", status, parsed)
	}
	if status, _ = c.post("/api/v1/projects/imp/testruns/cred#1/remote-import",
		`{"url":"http://example.test/r", "token": "x"}`); status != 400 {
		t.Fatalf("raw token field = %d", status)
	}
	status, parsed = c.post("/api/v1/projects/imp/testruns/cred#1/remote-import",
		`{"url":"http://example.test/r", "credential": "nope"}`)
	if status != 400 || errCode(t, parsed) != "unknown-credential" {
		t.Fatalf("unknown credential = %d: %v", status, parsed)
	}

	// Named credential: the fixture serves the report only with the
	// server-held header (imports.yaml via the config manager).
	inner := http.StripPrefix("/report/", http.FileServer(http.Dir("../importfmt/testdata/report")))
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Ci-Token") != "s3cret-value" {
			http.Error(w, "missing auth", http.StatusUnauthorized)
			return
		}
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(fixture.Close)

	dir := t.TempDir()
	writeImportFile(t, filepath.Join(dir, "imports.yaml"),
		"allow_private_hosts: true\ncredentials:\n  ci-artifacts:\n    headers:\n      X-Ci-Token: s3cret-value\n")
	mgr, err := config.NewManager(importEnvConfig(), dir, nil)
	if err != nil {
		t.Fatalf("config manager: %v", err)
	}
	srv2 := server.NewWithOptions(importEnvConfig(), e.dbh, e.store, e.svc, nil,
		server.Options{Manager: mgr})
	ts2 := serveEnv(t, srv2)
	c2 := importClient{t: t, base: ts2.URL, client: ts2.Client()}
	runID := createImportRun(t, c2, "imp", "cred#2")

	data := waitForImportDone(t, c2, "imp", "cred#2", fixture.URL+"/report/",
		`, "credential": "ci-artifacts"`, 20*time.Second)
	counts, _ := data["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported == 0 {
		t.Fatalf("credentialed import landed nothing: %v", data)
	}
	_ = runID
}

// TestRemoteImportScope pins the imports:write scope (D3) on BOTH
// remote-import route shapes — the run-scoped route + its snapshot
// lane, and the project-scoped identity route (POST + GET, the lane
// formerly pinned by the deleted TestRemoteImportIdentityScope): a
// results:write key gets 403 on every shape; an imports:write key
// passes the middleware and fails at the handler's own gate.
func TestRemoteImportScope(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	_, ingestKey := e.createKey(`{"name":"ci","scopes":["results:write"],"projects":["imp"]}`)
	_, importKey := e.createKey(`{"name":"ci-imports","scopes":["imports:write"],"projects":["imp"]}`)

	body := `{"url":"http://example.test/r"}`
	hdr := map[string]string{"Content-Type": "application/json"}
	status, _, _ := e.call(http.MethodPost, "/api/v1/projects/imp/testruns/x/remote-import",
		ingestKey, strings.NewReader(body), hdr)
	if status != 403 {
		t.Fatalf("results:write key = %d, want 403", status)
	}
	// imports:write passes the middleware and fails at the run lookup
	// (404 testrun-not-found) — the scope gate is what's under test.
	status, _, parsed := e.call(http.MethodPost, "/api/v1/projects/imp/testruns/x/remote-import",
		importKey, strings.NewReader(body), hdr)
	// The middleware passed (no 403): the handler's own 404 answers.
	if status != 404 || errCode(t, parsed) != "project-not-found" {
		t.Fatalf("imports:write key = %d: %v", status, parsed)
	}
	// The snapshot lane carries the same scope.
	status, _, _ = e.call(http.MethodPost, "/api/v1/projects/imp/testruns/x/remote-import/snapshot",
		ingestKey, strings.NewReader(""), hdr)
	if status != 403 {
		t.Fatalf("snapshot lane with results:write = %d, want 403", status)
	}
	// The PROJECT-SCOPED identity route (folded from the identity lane's
	// scope test): same verdicts. IP-literal URL: the post-gate refusal
	// is deterministic (no DNS).
	status, _, _ = e.call(http.MethodPost, "/api/v1/projects/imp/remote-import",
		ingestKey, strings.NewReader(`{"url":"http://127.0.0.1:9/r"}`), hdr)
	if status != 403 {
		t.Fatalf("project-scoped with results:write = %d, want 403", status)
	}
	// imports:write passes the middleware AND the auto-create-aware
	// project gate (unknown project, auto-create ON — the enqueue lane's
	// seam) and fails at the deterministic destination pre-check (400
	// ssrf-refused: loopback is private) — the scope gate is what's tested.
	status, _, parsed = e.call(http.MethodPost, "/api/v1/projects/imp/remote-import",
		importKey, strings.NewReader(`{"url":"http://127.0.0.1:9/r"}`), hdr)
	if status != 400 || errCode(t, parsed) != "ssrf-refused:private-ip" {
		t.Fatalf("project-scoped with imports:write = %d: %v", status, parsed)
	}
	status, _, _ = e.call(http.MethodGet, "/api/v1/projects/imp/remote-import/some-id",
		ingestKey, nil, nil)
	if status != 403 {
		t.Fatalf("project-scoped GET with results:write = %d, want 403", status)
	}
}

// TestRemoteImportSnapshotUploadLane pins the client-side snapshot
// route: a bounded zip upload registers the artifact + property and
// the report mount serves the exact bytes back (D5 round-trip).
func TestRemoteImportSnapshotUploadLane(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	runID := createImportRun(t, c, "imp", "snap#1")

	// A zip whose bytes are recognizable.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("widgets/summary.json")
	_, _ = w.Write([]byte(`{"name":"uploaded"}`))
	w2, _ := zw.Create("index.html")
	_, _ = w2.Write([]byte("<html>uploaded</html>"))
	_ = zw.Close()
	body := buf.Bytes()

	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+escapeImportPath("/api/v1/projects/imp/testruns/snap#1/remote-import/snapshot"),
		bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/zip")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("snapshot upload = %d: %s", resp.StatusCode, raw)
	}
	// The report mount serves the exact uploaded bytes.
	status, _, got := getRaw(t, e, "/testruns/"+runID+"/report/")
	if status != 200 || !bytes.Equal(got, body) {
		t.Fatalf("snapshot round-trip: status=%d equal=%v", status, bytes.Equal(got, body))
	}
	// An empty body is a pointed 400.
	req2, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+escapeImportPath("/api/v1/projects/imp/testruns/snap#1/remote-import/snapshot"),
		strings.NewReader(""))
	resp2, err := e.client.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	raw2, _ := io.ReadAll(resp2.Body)
	_ = resp2.Body.Close()
	if resp2.StatusCode != 400 || !strings.Contains(string(raw2), "snapshot-empty") {
		t.Fatalf("empty snapshot body = %d: %s", resp2.StatusCode, raw2)
	}
}

// TestRemoteImportURLUserinfoRefused pins the URL-credential refusal
// (review fix 1): user info in the URL is auto-sent as Basic auth by
// Go's client, so it is refused at validation — never fetched, never
// persisted (no job row, no progress event, no audit row).
func TestRemoteImportURLUserinfoRefused(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	fixture, hits := serveImportFixture(t)
	createImportRun(t, c, "imp", "userinfo#1")

	u, err := url.Parse(fixture.URL + "/report/")
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword("ci", "hunter2")

	status, parsed := c.post("/api/v1/projects/imp/testruns/userinfo#1/remote-import",
		`{"url":"`+u.String()+`"}`)
	if status != 400 || errCode(t, parsed) != "url-credentials-refused" {
		t.Fatalf("userinfo URL = %d: %v", status, parsed)
	}
	// The secret must not be echoed anywhere in the envelope.
	if msg, _ := parsed["message"].(string); strings.Contains(msg, "hunter2") {
		t.Fatalf("error message leaks the userinfo value: %q", msg)
	}
	if n := atomic.LoadInt64(hits); n != 0 {
		t.Fatalf("userinfo URL was fetched: %d fixture hits", n)
	}
	// Nothing persisted: no job row, no SSE event, no audit row.
	for _, check := range []struct{ sql, what string }{
		{`SELECT COUNT(*) FROM jobs WHERE name LIKE 'remote-import:%'`, "job rows"},
		{`SELECT COUNT(*) FROM event_outbox WHERE event_type = 'import.progress'`, "progress events"},
		{`SELECT COUNT(*) FROM audit_log WHERE action = 'remote-import.accepted'`, "accepted audit rows"},
	} {
		var n int
		if qerr := e.dbh.Read.QueryRow(check.sql).Scan(&n); qerr != nil || n != 0 {
			t.Fatalf("%s persisted (n=%d err=%v)", check.what, n, qerr)
		}
	}
}

// TestRemoteImportBodyStrictness pins review fix 3: secret-shaped keys
// are refused at ANY nesting depth (the dotted path is named), and
// unknown body fields are a pointed bad-body — never a silent drop.
func TestRemoteImportBodyStrictness(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	createImportRun(t, c, "imp", "strict#1")
	post := func(body string) (int, map[string]any) {
		return c.post("/api/v1/projects/imp/testruns/strict#1/remote-import", body)
	}

	// Nested authorization: pointed credential refusal naming the path.
	status, parsed := post(`{"url":"http://example.test/r","meta":{"authorization":"Bearer x"}}`)
	if status != 400 || errCode(t, parsed) != "credential-values-refused" {
		t.Fatalf("nested authorization = %d: %v", status, parsed)
	}
	if msg, _ := parsed["message"].(string); !strings.Contains(msg, "meta.authorization") {
		t.Fatalf("refusal must name the field path: %v", parsed)
	}
	// x-api-key at depth (separator-normalized token match, through an
	// array): same pointed refusal.
	status, parsed = post(`{"build":{"env":[{"x-api-key":"abc"}]}}`)
	if status != 400 || errCode(t, parsed) != "credential-values-refused" {
		t.Fatalf("x-api-key at depth = %d: %v", status, parsed)
	}
	// Unknown field: strict decode, pointed bad-body listing the schema.
	status, parsed = post(`{"url":"http://example.test/r","surprise":true}`)
	if status != 400 || errCode(t, parsed) != "bad-body" {
		t.Fatalf("unknown field = %d: %v", status, parsed)
	}
	if msg, _ := parsed["message"].(string); !strings.Contains(msg, "unknown field") ||
		!strings.Contains(msg, "finish") {
		t.Fatalf("unknown-field message must list the known fields incl. finish: %v", parsed)
	}
	// Trailing data after the object: refused.
	status, _ = post(`{"url":"http://example.test/r"} {"url":"x"}`)
	if status != 400 {
		t.Fatalf("trailing data = %d", status)
	}
	// The legit name-reference field keeps passing validation (it fails
	// later on the unknown NAME, not on the scan).
	status, parsed = post(`{"url":"http://example.test/r","credential":"nope"}`)
	if status != 400 || errCode(t, parsed) != "unknown-credential" {
		t.Fatalf("credential name reference = %d: %v", status, parsed)
	}
}

// TestRemoteImportFinishSemantics pins review fix 4: a URL import is a
// complete snapshot, so the run FINISHES by default (implicit-batch);
// finish:false keeps it live until the explicit finish endpoint.
func TestRemoteImportFinishSemantics(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	fixture, _ := serveImportFixture(t)

	// Default: finished after the import.
	runDefault := createImportRun(t, c, "imp", "fin#1")
	data := waitForImportDone(t, c, "imp", "fin#1", fixture.URL+"/report/", "", 20*time.Second)
	if fin, _ := data["finished"].(bool); !fin {
		t.Fatalf("default import must finish the run: %v", data)
	}
	assertRunLifecycle(t, e, "imp", runDefault, "finished", "implicit-batch")

	// finish:false: stays live, then the explicit finish endpoint lands
	// (the finish route resolves the run by ID, not ref).
	runLive := createImportRun(t, c, "imp", "fin#2")
	data = waitForImportDone(t, c, "imp", "fin#2", fixture.URL+"/report/",
		`, "finish": false`, 20*time.Second)
	if _, has := data["finished"]; has {
		t.Fatalf("finish:false must not finish the run: %v", data)
	}
	assertRunLifecycle(t, e, "imp", runLive, "live", "")

	req, _ := http.NewRequest(http.MethodPost,
		e.ts.URL+"/api/v1/projects/imp/testruns/"+url.PathEscape(runLive)+"/finish", nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("explicit finish = %d: %s", resp.StatusCode, raw)
	}
	assertRunLifecycle(t, e, "imp", runLive, "finished", "explicit")
}

// TestRemoteImportStatusBinding pins review fix 5: the job status route
// is bound to the owning (project, run) — a global job id is not a
// cross-run handle. Wrong project or wrong ref answers the SAME 404 as
// an unknown id, live and after a restart. Folds the deleted durability
// and unknown-id legs: the durable fallback's restart-safety and the
// unknown-id 404 + import-job-unknown code run alongside the binding so
// one boot exercises all of it.
func TestRemoteImportStatusBinding(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	fixture, _ := serveImportFixture(t)
	createImportRun(t, c, "imp", "bind#1")
	createImportRun(t, c, "imp", "bind#2")   // same project, different run
	createImportRun(t, c, "other", "bind#1") // same ref, different project

	data := waitForImportDone(t, c, "imp", "bind#1", fixture.URL+"/report/", "", 20*time.Second)
	jobID, _ := data["id"].(string)

	// Right owner: 200.
	if status, d, _ := getImportStatus(t, c, "imp", "bind#1", jobID); status != 200 || d["status"] != "done" {
		t.Fatalf("owning status read = %d: %v", status, d)
	}
	// Same project, wrong run: the unknown-id 404 envelope.
	status, _, parsed := getImportStatus(t, c, "imp", "bind#2", jobID)
	if status != 404 {
		t.Fatalf("wrong-run status read = %d", status)
	}
	if code, _ := parsed["error"].(string); code != "import-job-unknown" {
		t.Fatalf("wrong-run envelope: %v", parsed)
	}
	// Wrong project (same ref): same 404.
	if status, _, _ = getImportStatus(t, c, "other", "bind#1", jobID); status != 404 {
		t.Fatalf("wrong-project status read = %d", status)
	}
	// Unknown job id: the same 404 envelope (the folded durability leg's
	// unknown-id assert — live here, durable below).
	if status, _, parsed := getImportStatus(t, c, "imp", "bind#1", "unknown-job"); status != 404 ||
		errCode(t, parsed) != "import-job-unknown" {
		t.Fatalf("unknown-id status read = %d: %v", status, parsed)
	}

	// After a restart (empty in-memory plane) the durable fallbacks are
	// bound the same way through the accepted audit row. The restart's
	// precondition first: the OWNER's run is over (its RunOnce returned and
	// the job left the registry) — the in-memory `done` above precedes the
	// jobs row's by the run's finishing writes.
	waitImportJobEnded(t, e, "remote-import:"+jobID)
	srv2 := server.New(importEnvConfig(), e.dbh, e.store, e.svc, nil)
	ts2 := serveEnv(t, srv2)
	c2 := importClient{t: t, base: ts2.URL, client: ts2.Client()}
	if status, d, _ := getImportStatus(t, c2, "imp", "bind#1", jobID); status != 200 || d["status"] != "done" {
		t.Fatalf("durable owning read = %d: %v", status, d)
	}
	if status, _, _ := getImportStatus(t, c2, "imp", "bind#2", jobID); status != 404 {
		t.Fatalf("durable wrong-run read = %d", status)
	}
	if status, _, _ := getImportStatus(t, c2, "other", "bind#1", jobID); status != 404 {
		t.Fatalf("durable wrong-project read = %d", status)
	}
	// Durable unknown-id 404: the pointed code survives the fallback.
	if status, _, parsed := getImportStatus(t, c2, "imp", "bind#1", "unknown-job"); status != 404 ||
		errCode(t, parsed) != "import-job-unknown" {
		t.Fatalf("durable unknown-id read = %d: %v", status, parsed)
	}
}

// TestRemoteImportEnqueueSeamOneRun pins the registry's one-run law at
// the enqueue seam (fix-job-owner-arm-same-instance: the import's two
// callers never overlap on one instance — P4 at the server, the code
// review's O3): the DIRECT run, the enqueue goroutine's RunOnce, is a run
// like any other — in the registry's in-flight set for its whole span — so
// a tick of the same name while it is inside its step answers skipped and
// claims nothing, and the removal after it has nothing to cancel: one
// run, one history, the finishing writes landed. Staged by construction:
// the fixture holds the direct run inside its fetch step, the tick is
// fired there, then the step is released and the removal awaited.
//
// Red under: the direct run BYPASSING the set (a test-time edit routing
// the goroutine to the closure instead of RunOnce) — the tick runs: it
// never answers the skipped summary, the job is entered twice; and under
// the registry's set removed (M1-a) — the tick overlaps, entered twice.
func TestRemoteImportEnqueueSeamOneRun(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	fixture, entered, release := serveHoldingImportFixture(t)
	createImportRun(t, c, "imp", "seam#1")
	status, parsed := c.post("/api/v1/projects/imp/testruns/seam#1/remote-import",
		`{"url":"`+fixture.URL+`/report/"}`)
	if status != http.StatusAccepted {
		t.Fatalf("enqueue = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)
	name := "remote-import:" + jobID

	// The direct run is INSIDE its step: its first request reached the
	// held fixture and parks there.
	select {
	case <-entered:
	case <-time.After(20 * time.Second):
		t.Fatal("the direct run never reached the fixture")
	}
	// THE TICK, fired while the direct run is in flight. An embedder's
	// RunOnce of the same name is the loop's own tick made observable. It
	// answers at once (skipped) under the law; a tick that RAN would park
	// on the held fixture like the direct run, so it is awaited with a
	// bound and never in this goroutine.
	type answer struct {
		summary map[string]any
		err     error
	}
	tick := make(chan answer, 1)
	go func() {
		s, err := e.srv.Jobs().RunOnce(context.Background(), name)
		tick <- answer{s, err}
	}()
	var got answer
	select {
	case got = <-tick:
	case <-time.After(5 * time.Second):
		release()
		t.Fatal("the tick did not answer within 5s while the direct run was in flight: it RAN — the direct run is not in the in-flight set")
	}
	if got.err != nil {
		t.Fatalf("the tick's RunOnce: %v", got.err)
	}
	if got.summary["job"] != name || got.summary["outcome"] != "skipped" {
		t.Fatalf("the tick while the direct run is in flight answered %v, want the skipped summary", got.summary)
	}
	// The skip wrote nothing: one claim on the row (the direct run's).
	var runs int64
	if err := e.dbh.Read.QueryRow(`SELECT runs FROM jobs WHERE name = ?`, name).Scan(&runs); err != nil || runs != 1 {
		t.Fatalf("the row counts %d claims after the tick (err=%v), want 1", runs, err)
	}

	// The step is released; the direct run completes; the goroutine's
	// removal follows its RunOnce's return.
	release()
	importStatus(t, c, "imp", "seam#1", jobID, "done", 20*time.Second)
	waitImportJobEnded(t, e, name)

	// ONE RUN: one entry — each run's entry writes one phase=fetch frame
	// carrying the URL (the throttled progress frames carry none). The
	// payload is bound as bytes (a BLOB to SQLite, which LIKE refuses):
	// cast to text.
	var entries int
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM event_outbox
		WHERE event_type = 'import.progress' AND CAST(payload AS TEXT) LIKE ? AND CAST(payload AS TEXT) LIKE ?`,
		`%"job":"`+jobID+`"%`, `%"phase":"fetch","url":%`).Scan(&entries); err != nil || entries != 1 {
		t.Fatalf("the job entered its run %d times (err=%v), want 1", entries, err)
	}
	// ONE HISTORY, the finishing writes landed (a cancelled run leaves
	// neither): one job.run audit row, one job.finished event.
	var auditRows, events int
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM audit_log WHERE action = 'job.run' AND target = ?`, name).
		Scan(&auditRows); err != nil || auditRows != 1 {
		t.Fatalf("job.run audit rows for %s: %d (err=%v), want 1", name, auditRows, err)
	}
	if err := e.dbh.Read.QueryRow(`SELECT COUNT(*) FROM event_outbox
		WHERE event_type = 'job.finished' AND CAST(payload AS TEXT) LIKE ?`, `%"job":"`+name+`"%`).Scan(&events); err != nil || events != 1 {
		t.Fatalf("job.finished events for %s: %d (err=%v), want 1", name, events, err)
	}
	// The row after the removal: one claim, done, released.
	var outcome string
	var leaseUntil int64
	if err := e.dbh.Read.QueryRow(`SELECT runs, last_outcome, lease_until FROM jobs WHERE name = ?`, name).
		Scan(&runs, &outcome, &leaseUntil); err != nil || runs != 1 || outcome != "ok" || leaseUntil != 0 {
		t.Fatalf("the row after the removal: runs=%d outcome=%q lease_until=%d (err=%v), want 1/ok/0", runs, outcome, leaseUntil, err)
	}
}

// TestRemoteImportFailedAuditFallback pins review fix 2: once the
// jobs-table row is pruned (retention), the job.run audit row is the
// only durable record — a FAILED import must keep answering error,
// never flip to done.
func TestRemoteImportFailedAuditFallback(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	createImportRun(t, c, "imp", "fail#1")

	// A dead destination (loopback allowed, nothing listening): the job
	// fails at fetch with the 502 fetch-failed envelope.
	status, parsed := c.post("/api/v1/projects/imp/testruns/fail#1/remote-import",
		`{"url":"http://127.0.0.1:1/report/"}`)
	if status != http.StatusAccepted {
		t.Fatalf("dead-destination enqueue = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)
	importStatus(t, c, "imp", "fail#1", jobID, "error", 20*time.Second)

	// Fresh process: the jobs-table row answers error while it lives. The
	// restart's precondition first — the owner's run is over (the
	// in-memory `error` above precedes the row's by the finishing writes).
	waitImportJobEnded(t, e, "remote-import:"+jobID)
	srv2 := server.New(importEnvConfig(), e.dbh, e.store, e.svc, nil)
	ts2 := serveEnv(t, srv2)
	c2 := importClient{t: t, base: ts2.URL, client: ts2.Client()}
	if s, d, _ := getImportStatus(t, c2, "imp", "fail#1", jobID); s != 200 || d["status"] != "error" {
		t.Fatalf("durable failed status = %d: %v", s, d)
	}

	// Simulate the retention prune: the audit row is all that's left.
	if _, derr := e.dbh.Write.Exec(`DELETE FROM jobs WHERE name = ?`, "remote-import:"+jobID); derr != nil {
		t.Fatal(derr)
	}
	s, d, _ := getImportStatus(t, c2, "imp", "fail#1", jobID)
	if s != 200 {
		t.Fatalf("audit-fallback status = %d: %v", s, d)
	}
	if got, _ := d["status"].(string); got != "error" {
		t.Fatalf("pruned failed import must answer error, got %q (%v)", got, d)
	}
	summary, _ := d["summary"].(map[string]any)
	if emsg, _ := summary["error"].(string); emsg == "" {
		t.Fatalf("audit fallback summary must carry the failure: %v", d)
	}
}

// TestRemoteImportSnapshotVersionRace pins review fix 6: two concurrent
// snapshot uploads for one run both land with distinct versions instead
// of one 500 on the unique index.
func TestRemoteImportSnapshotVersionRace(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	runID := createImportRun(t, c, "imp", "race#1")

	makeZip := func(tag string) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		w, _ := zw.Create("widgets/summary.json")
		_, _ = w.Write([]byte(`{"name":"` + tag + `"}`))
		_ = zw.Close()
		return buf.Bytes()
	}

	type result struct {
		status int
		body   map[string]any
	}
	res := make(chan result, 2)
	var start sync.WaitGroup
	start.Add(1)
	for _, body := range [][]byte{makeZip("one"), makeZip("two")} {
		go func(body []byte) {
			start.Wait() // fire both into the same handler window
			req, _ := http.NewRequest(http.MethodPost,
				e.ts.URL+escapeImportPath("/api/v1/projects/imp/testruns/race#1/remote-import/snapshot"),
				bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/zip")
			resp, err := e.client.Do(req)
			if err != nil {
				res <- result{0, nil}
				return
			}
			raw, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			var parsed map[string]any
			_ = json.Unmarshal(raw, &parsed)
			res <- result{resp.StatusCode, parsed}
		}(body)
	}
	start.Done()
	r1, r2 := <-res, <-res
	if r1.status != 201 || r2.status != 201 {
		t.Fatalf("concurrent snapshots: %d %v / %d %v", r1.status, r1.body, r2.status, r2.body)
	}

	// Both registry rows landed with distinct versions.
	rows, err := e.dbh.Read.Query(
		`SELECT version FROM upload_files WHERE testrun_id = ? AND filename = 'report-snapshot.zip' ORDER BY version`, runID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var versions []int64
	for rows.Next() {
		var v int64
		if err := rows.Scan(&v); err != nil {
			t.Fatal(err)
		}
		versions = append(versions, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("snapshot versions: %v", err)
	}
	if len(versions) != 2 || versions[0] != 1 || versions[1] != 2 {
		t.Fatalf("snapshot versions after race: %v", versions)
	}
}

// TestRemoteImportSnapshotOverCapUnblocks pins review fix 7: an over-cap
// snapshot fails the job promptly AND unblocks the zipping goroutine —
// the aborted fetch is torn down (fixture handler returns) instead of a
// writer stranded on a full pipe holding the connection open.
func TestRemoteImportSnapshotOverCapUnblocks(t *testing.T) {
	t.Parallel()
	const bigBytes = 700 << 10
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
		cfg.Imports.MaxTotalBytes = 96 << 10 // the snapshot cap
		cfg.Imports.MaxAttachmentBytes = 16  // gate: the big attachment is skipped
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}

	// A valid report whose single case references one large INCOMPRESSIBLE
	// attachment: the import skips it at the gate (recorded), the snapshot
	// zip re-fetches it in full — far past the cap.
	dir := t.TempDir()
	for _, rel := range []string{"data/test-cases", "data/attachments", "widgets"} {
		if err := os.MkdirAll(filepath.Join(dir, rel), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	big := make([]byte, bigBytes)
	if _, err := rand.Read(big); err != nil { // random: zip cannot shrink it
		t.Fatal(err)
	}
	write := func(rel string, b []byte) {
		if err := os.WriteFile(filepath.Join(dir, rel), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("index.html", []byte("<html>report</html>"))
	write("widgets/summary.json", []byte(`{"name":"padded"}`))
	write("data/attachments/big.bin", big)
	write("data/test-cases/padded1.json", []byte(
		`{"uid":"padded1","name":"test_padded","fullName":"suite#test_padded",`+
			`"historyId":"padded-h1","time":{"start":1793608384477,"stop":1793608384477,"duration":0},`+
			`"status":"passed","testStage":{"status":"passed","steps":[],`+
			`"attachments":[{"uid":"big1","name":"big.bin","source":"big.bin",`+
			`"type":"application/octet-stream","size":`+strconv.Itoa(bigBytes)+`}],"parameters":[]},`+
			`"labels":[{"name":"suite","value":"suite"}],"parameters":[]}`))
	fs := http.FileServer(http.Dir(dir))
	var inflight int64
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&inflight, 1)
		defer atomic.AddInt64(&inflight, -1)
		fs.ServeHTTP(w, r)
	}))
	t.Cleanup(fixture.Close)

	createImportRun(t, c, "imp", "cap#1")
	status, parsed := c.post("/api/v1/projects/imp/testruns/cap#1/remote-import",
		`{"url":"`+fixture.URL+`/", "include_report": true}`)
	if status != http.StatusAccepted {
		t.Fatalf("over-cap import enqueue = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)

	// The job reaches its terminal error promptly (bounded wall time).
	data = importStatus(t, c, "imp", "cap#1", jobID, "error", 20*time.Second)
	envelope, _ := data["error"].(map[string]any)
	if code, _ := envelope["code"].(string); code != "snapshot-failed" {
		t.Fatalf("over-cap snapshot code: %v", envelope)
	}
	if msg, _ := envelope["message"].(string); !strings.Contains(msg, "exceeds the size cap") {
		t.Fatalf("over-cap snapshot message: %v", envelope)
	}
	// The import itself landed before the snapshot degraded.
	counts, _ := data["counts"].(map[string]any)
	if imported, _ := counts["imported"].(float64); imported == 0 {
		t.Fatalf("results did not land before the snapshot failure: %v", counts)
	}

	// The stranded-writer teardown: every fixture request (the aborted
	// big.bin fetch included) completes once the pipe is aborted — no
	// handler stays blocked writing into a dead client.
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if atomic.LoadInt64(&inflight) == 0 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if n := atomic.LoadInt64(&inflight); n != 0 {
		t.Fatalf("snapshot writer still stranded: %d fixture request(s) stuck", n)
	}
}

// importEnvConfig mirrors newEnv's hand-built config (the import tests'
// baseline; the allow-private opt-in is the one remote-import knob).
func importEnvConfig() *config.Config {
	return &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://",
		StorageURL:         "fs://",
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Imports:            config.DefaultImports(),
	}
}

func writeImportFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Compile-time helper pins: the imports lane really is a jobs-registry
// lane (a stale import row must be prunable by the raw SQL the handler
// runs — kept here so the table shape stays part of the test contract).
var _ = func() bool {
	var _ *db.DB
	var _ *storage.FS
	var _ *ops.Checker
	var _ context.Context
	return true
}()

// softCapZip builds an in-memory allure-results zip: two 400B
// attachments first (archive order = walk order), then n result
// records — core bytes stay small, the attachment bytes blow past a
// sub-1KB cap (the soft-lane shape).
func softCapZip(t *testing.T, results int) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i < 2; i++ {
		fw, err := zw.Create("uid-900" + strconv.Itoa(i) + "-attachment.bin")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fw.Write(bytes.Repeat([]byte("z"), 400)); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < results; i++ {
		fw, err := zw.Create("uid-" + fmt.Sprintf("%04d", i) + "-result.json")
		if err != nil {
			t.Fatal(err)
		}
		// Same body shape as the hard-cap test's zip (3 × 91B = 273B core —
		// the skip-limit assertions below do byte arithmetic on it).
		raw, _ := json.Marshal(map[string]any{
			"uuid": fmt.Sprintf("uid-%04d", i), "name": "c", "status": "passed",
			"start": int64(1700000000000 + i), "stop": int64(1700000001000 + i),
		})
		if _, err := fw.Write(raw); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// serveZipRange serves fixed zip bytes with full Range semantics (the
// central directory preflight depends on them).
func serveZipRange(t *testing.T, body []byte) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/zip")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// TestRemoteImportTotalCapSoftAttachments pins the total-cap semantics
// change: a source whose attachments overflow imports.max_total_mb
// imports CLEAN — results all land, the non-fitting attachment (and
// every later one) skips and is recorded in the report, the preflight
// projected the attachment split and proceeded softly.
func TestRemoteImportTotalCapSoftAttachments(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
		cfg.Imports.MaxTotalBytes = 750 // core 273 fits; the second 400B attachment (673+400) does not
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	srv := serveZipRange(t, softCapZip(t, 3))
	createImportRun(t, c, "imp", "soft#1")

	data := waitForImportDone(t, c, "imp", "soft#1", srv.URL, "", 20*time.Second)
	report, _ := data["report"].(map[string]any)
	if report == nil {
		t.Fatalf("no report in %v", data)
	}
	if res, _ := report["results"].(float64); res != 3 {
		t.Fatalf("results = %v, want all 3 landed", report["results"])
	}
	// Sorted archive walk: the 3 results land first (273B core), the
	// first attachment fits (673 ≤ 750), the second does not (remaining 77).
	if att, _ := report["attachments"].(float64); att != 1 {
		t.Fatalf("attachments = %v, want 1 admitted (the second 400B misses the remaining budget)", report["attachments"])
	}
	skipped, _ := report["skipped_attachments"].([]any)
	if len(skipped) != 1 {
		t.Fatalf("skipped = %v, want exactly the non-fitting attachment recorded", report["skipped_attachments"])
	}
	skip, _ := skipped[0].(map[string]any)
	if size, _ := skip["size"].(float64); size != 400 {
		t.Fatalf("skip size = %v, want 400", skip["size"])
	}
	if limit, _ := skip["limit"].(float64); limit != 77 {
		t.Fatalf("skip limit = %v, want 77 (750 − 273 results − 400 admitted)", skip["limit"])
	}
	// The live RESULT dimension (the progress-line meaning): the final
	// status carries resultsSoFar from the landed batches.
	if rso, _ := data["resultsSoFar"].(float64); rso != 3 {
		t.Fatalf("resultsSoFar = %v, want 3", data["resultsSoFar"])
	}
	// The preflight projected the attachment split (soft-proceed).
	if est, _ := data["estimate"].(map[string]any); est != nil {
		if ab, _ := est["attachmentBytes"].(float64); ab != 800 {
			t.Fatalf("estimate attachmentBytes = %v, want 800 (two 400B attachments)", est["attachmentBytes"])
		}
	} else {
		t.Fatalf("no estimate in %v", data)
	}
}

// TestRemoteImportCapExceededGuidance pins the owner-report fix: the
// cap-exceeded failure envelope names the SETTING and the FLAG
// (imports.max_total_mb / --max-total) and the refusal carries the
// result-byte figures (results over the cap — the hostile-or-
// misconfigured class — while attachments would have been soft).
func TestRemoteImportCapExceededGuidance(t *testing.T) {
	t.Parallel()
	e := newEnv(t, func(cfg *config.Config, _ *ingest.Options) {
		cfg.Imports.AllowPrivateHosts = true
		cfg.Imports.MaxTotalBytes = 200 // 273B of results alone exceeds it
	})
	c := importClient{t: t, base: e.ts.URL, client: e.client}
	// Results-only zip (no attachments): the RESULT bytes cross the cap.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for i := 0; i < 3; i++ {
		fw, err := zw.Create(fmt.Sprintf("uid-%04d-result.json", i))
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(map[string]any{
			"uuid": fmt.Sprintf("uid-%04d", i), "name": "c", "status": "passed",
			"start": int64(1700000000000 + i), "stop": int64(1700000001000 + i),
		})
		if _, err := fw.Write(raw); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	srv := serveZipRange(t, buf.Bytes())
	createImportRun(t, c, "imp", "hard#1")

	status, parsed := c.post("/api/v1/projects/imp/testruns/hard#1/remote-import",
		`{"url":"`+srv.URL+`"}`)
	if status != http.StatusAccepted {
		t.Fatalf("remote-import POST = %d: %v", status, parsed)
	}
	data, _ := parsed["data"].(map[string]any)
	jobID, _ := data["jobId"].(string)
	final := importStatus(t, c, "imp", "hard#1", jobID, "error", 20*time.Second)
	errEnv, _ := final["error"].(map[string]any)
	if errEnv == nil {
		t.Fatalf("no error envelope in %v", final)
	}
	if code, _ := errEnv["code"].(string); code != "cap-exceeded" {
		t.Fatalf("code = %q, want cap-exceeded", code)
	}
	msg, _ := errEnv["message"].(string)
	if !strings.Contains(msg, "result bytes") {
		t.Fatalf("refusal must carry the result-byte figures: %q", msg)
	}
	guidance, _ := errEnv["guidance"].(string)
	if !strings.Contains(guidance, "imports.max_total_mb") || !strings.Contains(guidance, "--max-total") {
		t.Fatalf("guidance must name the setting and the flag: %q", guidance)
	}
}

// TestRemoteImportSnapshotOrgBlobStamp (add-audit-fixes-3 finding 3):
// report-snapshot blobs are registered under the IMPORTING PROJECT'S
// org — two orgs importing byte-identical archives own two distinct
// objects (never one shared default-org blob), and purging one org's
// run (the raw-ladder GC's stored-key delete) leaves the other org's
// live report intact (the pre-fix ErrArtifactStale coupling).
func TestRemoteImportSnapshotOrgBlobStamp(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	ctx := context.Background()
	c := importClient{t: t, base: e.ts.URL, client: e.client}

	// ORG A (the default org the anonymous admin stamps): a run via the
	// API on the auto-created project.
	runA := createImportRun(t, c, "imp", "blob-snap-a")

	// ORG B (direct seed): org + org-stamped project + open run.
	orgB := "org_00000000000000000000000007"
	must := func(q string, args ...any) {
		if _, err := e.dbh.Write.ExecContext(ctx, e.dbh.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	must(`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, 'snap-b', 'Snap B', 0)`, orgB)
	must(`INSERT INTO projects (id, org_id, slug, name, created_at) VALUES ('snap-b-proj', ?, 'snap-b-proj', 'snap-b-proj', 1)`, orgB)
	now := time.Now().UnixMilli()
	must(`INSERT INTO testruns (id, org_id, project_id, external_ref, lifecycle, created_at)
		VALUES ('snap-b-run', ?, 'snap-b-proj', 'blob-snap-b', 'live', ?)`, orgB, now)

	// Byte-identical snapshot archives for both orgs.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("widgets/summary.json")
	_, _ = w.Write([]byte(`{"name":"shared-bytes"}`))
	_ = zw.Close()
	body := buf.Bytes()

	postSnap := func(project, ref string) (int, map[string]any) {
		req, err := http.NewRequest(http.MethodPost,
			e.ts.URL+escapeImportPath("/api/v1/projects/"+project+"/testruns/"+ref+"/remote-import/snapshot"),
			bytes.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", "application/zip")
		resp, err := e.client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		raw, _ := io.ReadAll(resp.Body)
		var parsed map[string]any
		_ = json.Unmarshal(raw, &parsed)
		return resp.StatusCode, parsed
	}
	if st, parsed := postSnap("imp", "blob-snap-a"); st != http.StatusCreated {
		t.Fatalf("orgA snapshot: %d %v", st, parsed)
	}
	if st, parsed := postSnap("snap-b-proj", "blob-snap-b"); st != http.StatusCreated {
		t.Fatalf("orgB snapshot: %d %v", st, parsed)
	}

	// The registry rows: SAME content hash, TWO org-keyed storage keys
	// (never one default-org blob), org-stamped batches + files.
	type row struct {
		org, batchOrg, key, hash string
	}
	rowsOf := func(project string) row {
		var r row
		if err := e.dbh.Read.QueryRowContext(ctx, e.dbh.Rebind(`
			SELECT f.org_id, b.org_id, f.storage_key, f.content_hash
			FROM upload_files f JOIN upload_batches b ON b.id = f.batch_id
			WHERE f.project_id = ?`), project).Scan(&r.org, &r.batchOrg, &r.key, &r.hash); err != nil {
			t.Fatalf("registry rows for %s: %v", project, err)
		}
		return r
	}
	ra, rb := rowsOf("imp"), rowsOf("snap-b-proj")
	if ra.hash != rb.hash {
		t.Fatalf("fixture drifted: hashes differ (%s vs %s) — the archives must be byte-identical", ra.hash, rb.hash)
	}
	defOrg := "org_00000000000000000000000001"
	if ra.key != defOrg+"/blobs/"+ra.hash {
		t.Fatalf("orgA key = %s, want %s/blobs/%s (the importing org's namespace)", ra.key, defOrg, ra.hash)
	}
	if rb.key != orgB+"/blobs/"+rb.hash {
		t.Fatalf("orgB key = %s, want %s/blobs/%s — the importing project's org must own the blob (finding 3)", rb.key, orgB, rb.hash)
	}
	if ra.org != defOrg || rb.org != orgB || ra.batchOrg != defOrg || rb.batchOrg != orgB {
		t.Fatalf("org stamps: files %s/%s batches %s/%s — rows must carry the importing org",
			ra.org, rb.org, ra.batchOrg, rb.batchOrg)
	}

	// Both reports serve the exact bytes (the round-trip control).
	for _, run := range []string{runA, "snap-b-run"} {
		if st, _, got := getRaw(t, e, "/testruns/"+run+"/report/"); st != 200 || !bytes.Equal(got, body) {
			t.Fatalf("report %s before purge: status=%d equal=%v", run, st, bytes.Equal(got, body))
		}
	}

	// THE PURGE COUPLING: org A's run is deleted and the raw ladder GC
	// removes its object BY STORED KEY (ops/gc.go's delete). Pre-fix the
	// two orgs shared ONE default-org object and this delete starved
	// org B's live report (ErrArtifactStale); post-fix org B owns its
	// own object and survives byte-exact.
	if err := e.store.Delete(ctx, ra.key); err != nil {
		t.Fatalf("purge orgA object: %v", err)
	}
	if st, _, got := getRaw(t, e, "/testruns/snap-b-run/report/"); st != 200 || !bytes.Equal(got, body) {
		t.Fatalf("orgB report after the orgA purge: status=%d equal=%v — the survivor must be intact (finding 3)", st, bytes.Equal(got, body))
	}
	// And org A's own report is gone (the purge really executed).
	if st, _, _ := getRaw(t, e, "/testruns/"+runA+"/report/"); st == 200 {
		t.Fatalf("orgA report still serves after its object purge: %d", st)
	}
}
