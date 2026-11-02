// e2e_test.go — real-HTTP integration tests for the watch/upload lanes
// (change add-agent-publishing): spawn the REAL server binary (auth mode
// none, sqlite + fs storage in temp dirs), then drive the REAL artifacts —
// `testorama watch`, `testorama upload` and scripts/ci-upload.sh — against
// it and verify through the public query API. The server under test is
// always the real binary; failure-injection tests (proxy/httptest endpoints
// standing in for a broken server or bad auth) fake only the failure mode.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/burgdev/testorama/internal/commands"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// --- harness -------------------------------------------------------------------

var e2eBuild struct {
	once sync.Once
	bin  string
	err  error
}

// testoramaBin builds the real binary once per test run.
func testoramaBin(t *testing.T) string {
	t.Helper()
	e2eBuild.once.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-e2e-bin-")
		if err != nil {
			e2eBuild.err = err
			return
		}
		bin := filepath.Join(dir, "testorama")
		out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput()
		if err != nil {
			e2eBuild.err = fmt.Errorf("go build: %v: %s", err, out)
			return
		}
		e2eBuild.bin = bin
	})
	if e2eBuild.err != nil {
		t.Fatalf("build binary: %v", e2eBuild.err)
	}
	return e2eBuild.bin
}

func freePort(t *testing.T) int {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// startE2EServer boots the real server on a scratch DB and waits for health.
// Returns the base URL.
func startE2EServer(t *testing.T) string {
	t.Helper()
	bin := testoramaBin(t)
	tmp := t.TempDir()
	port := freePort(t)
	base := "http://127.0.0.1:" + strconv.Itoa(port)
	cmd := exec.Command(bin, "serve", "--addr", "127.0.0.1:"+strconv.Itoa(port))
	cmd.Env = append(os.Environ(),
		"TESTORAMA_AUTH=none",
		"TESTORAMA_DB=sqlite://"+filepath.Join(tmp, "db.sqlite"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(tmp, "store"),
		// The disk-cap alarm is host-state-dependent (a 91%-full dev disk
		// would 503 /health and fail every e2e boot); these tests exercise
		// the CI lanes against scratch storage, not disk-cap policy.
		"TESTORAMA_DISK_CAP=1",
	)
	var logs bytes.Buffer
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	if err := cmd.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_ = cmd.Wait()
	})
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/api/v1/health") //nolint:noctx — probe loop
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return base
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("server never became healthy; logs:\n%s", logs.String())
	return ""
}

// e2eTestRunItem mirrors one item of the testruns list response.
type e2eTestRunItem struct {
	ID          string          `json:"id"`
	ExternalRef string          `json:"externalRef"`
	Title       string          `json:"title"`
	Lifecycle   string          `json:"lifecycle"`
	Verdict     string          `json:"verdict"`
	Counts      commands.Counts `json:"counters"`
}

// e2eTestRunByRef finds the testrun with this external ref (fails when absent).
func e2eTestRunByRef(t *testing.T, base, project, ref string) e2eTestRunItem {
	t.Helper()
	resp, err := http.Get(base + "/api/v1/projects/" + project + "/testruns?limit=50") //nolint:noctx — e2e probe
	if err != nil {
		t.Fatalf("list testruns: %v", err)
	}
	defer resp.Body.Close()
	var list struct {
		Data []e2eTestRunItem `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatalf("decode testruns: %v", err)
	}
	for _, l := range list.Data {
		if l.ExternalRef == ref {
			return l
		}
	}
	t.Fatalf("no testrun with external ref %q (have %d testruns)", ref, len(list.Data))
	return e2eTestRunItem{}
}

// e2eWaitTestRun polls until cond passes; fails on timeout.
func e2eWaitTestRun(t *testing.T, base, project, ref string, cond func(e2eTestRunItem) bool,
	timeout time.Duration) e2eTestRunItem {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last e2eTestRunItem
	var found bool
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/api/v1/projects/" + project + "/testruns?limit=50") //nolint:noctx — e2e poll
		if err == nil {
			var list struct {
				Data []e2eTestRunItem `json:"data"`
			}
			if json.NewDecoder(resp.Body).Decode(&list) == nil {
				_ = resp.Body.Close()
				for _, l := range list.Data {
					if l.ExternalRef == ref {
						last, found = l, true
						if cond(l) {
							return l
						}
					}
				}
			} else {
				_ = resp.Body.Close()
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	if !found {
		t.Fatalf("testrun %q never appeared within %s", ref, timeout)
	}
	t.Fatalf("condition never met within %s; last state: %+v", timeout, last)
	return e2eTestRunItem{}
}

// e2eWriteFixture copies one ingest testdata file into dir.
func e2eWriteFixture(t *testing.T, dir, name string) {
	t.Helper()
	src := filepath.Join("..", "..", "internal", "ingest", "testdata", "allure2", name)
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func e2eRun(t *testing.T, name string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	return e2eRunEnv(t, os.Environ(), name, args...)
}

func e2eRunEnv(t *testing.T, env []string, name string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Env = env
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err = cmd.Run()
	return out.String(), errb.String(), err
}

// e2eSSEWait connects the SSE stream, waits for it to be established, runs
// trigger, then fails unless an `event: <want>` frame arrives in time.
func e2eSSEWait(t *testing.T, base, topic, want string, trigger func()) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		base+"/api/v1/events?topics="+topic, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("SSE connect: %v", err)
	}
	defer resp.Body.Close()
	seen := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			if line := sc.Text(); strings.HasPrefix(line, "event: "+want) {
				seen <- line
				return
			}
		}
	}()
	time.Sleep(300 * time.Millisecond) // let the stream establish first
	trigger()
	select {
	case line := <-seen:
		t.Logf("SSE frame: %s", line)
	case <-ctx.Done():
		t.Fatalf("no %q SSE frame on topic %s within 20s", want, topic)
	}
}

// --- tests ---------------------------------------------------------------------

// The default CI lane: one batch of a full results dir, auto-finished
// server-side, verified through the query API. Exercises --report-dir too
// (pre-built report files zip under report/ without touching the counters).
func TestE2ECIUploadOnce(t *testing.T) {
	base := startE2EServer(t)
	dir := t.TempDir()
	for _, f := range []string{
		"00-login-passed-result.json",
		"01-checkout-failed-result.json",
		"02-checkout-passed-retry-result.json",
	} {
		e2eWriteFixture(t, dir, f)
	}
	reportDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(reportDir, "index.html"), []byte("<html>report</html>"), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := e2eRun(t, "bash", "../../scripts/ci-upload.sh",
		"--api-url", base, "--project", "e2e-ci", "--testrun-ref", "ci-once#1",
		"--results-dir", dir, "--report-dir", reportDir,
		"--once", "--title", "CI once")
	if err != nil {
		t.Fatalf("ci-upload.sh: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	if !strings.Contains(stdout, `"testrunId"`) {
		t.Fatalf("script did not print a batch response:\n%s", stdout)
	}
	l := e2eWaitTestRun(t, base, "e2e-ci", "ci-once#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	// Counters are case-based (last-write-wins per case): login passed,
	// checkout's passed retry wins over the failed run → flaky=1.
	if l.Counts.Total != 2 || l.Counts.Failed != 0 || l.Counts.Passed != 2 || l.Counts.Flaky != 1 {
		t.Fatalf("counters: got %+v, want total=2 failed=0 passed=2 flaky=1", l.Counts)
	}
	if l.Verdict != "passed" {
		t.Fatalf("verdict: got %q, want passed", l.Verdict)
	}
	if l.Title != "CI once" {
		t.Fatalf("title: got %q, want %q", l.Title, "CI once")
	}
}

// The live CI lane: batches stream while the script watches, the testrun
// stays live between them, SIGTERM uploads the tail and finishes.
func TestE2ECIUploadLive(t *testing.T) {
	base := startE2EServer(t)
	dir := t.TempDir()
	cmd := exec.Command("bash", "../../scripts/ci-upload.sh",
		"--api-url", base, "--project", "e2e-live", "--testrun-ref", "ci-live#1",
		"--results-dir", dir, "--live", "--poll-ms", "200")
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	t.Cleanup(func() {
		select {
		case <-exited: // already done
		default:
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	go func() { exited <- cmd.Wait() }()

	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	e2eWaitTestRun(t, base, "e2e-live", "ci-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)

	e2eWriteFixture(t, dir, "01-checkout-failed-result.json")
	e2eWaitTestRun(t, base, "e2e-live", "ci-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 2 },
		20*time.Second)

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("script exit: %v\nstdout:\n%s\nstderr:\n%s", err, out.String(), errb.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	final := e2eWaitTestRun(t, base, "e2e-live", "ci-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 2 || final.Verdict != "failed" {
		t.Fatalf("final state: %+v", final)
	}
}

// The advanced lane: the Go watch CLI observes, batches, heartbeats (visible in
// its JSON progress), live updates reach the SSE stream, and SIGTERM
// triggers the explicit finish.
func TestE2EWatchLive(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	cmd := exec.Command(bin, "watch",
		"--api-url", base, "--project", "e2e-agent", "--testrun-ref", "agent-live#1",
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms",
		"--batch-wait", "800ms", "--heartbeat", "1s")
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	t.Cleanup(func() {
		select {
		case <-exited:
		default:
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	go func() { exited <- cmd.Wait() }()

	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	l := e2eWaitTestRun(t, base, "e2e-agent", "agent-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)

	// The second batch must surface on the testrun's SSE topic.
	e2eSSEWait(t, base, "testrun."+l.ID, "result.ingested",
		func() { e2eWriteFixture(t, dir, "01-checkout-failed-result.json") })
	e2eWaitTestRun(t, base, "e2e-agent", "agent-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 2 },
		20*time.Second)

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("watch exit: %v\noutput:\n%s", err, out.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("watch did not exit within 30s of SIGTERM")
	}
	final := e2eWaitTestRun(t, base, "e2e-agent", "agent-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 2 || final.Verdict != "failed" {
		t.Fatalf("final state: %+v", final)
	}
	// Heartbeats ran (interval 1s during the ~3s watch) and the JSON
	// progress is machine-readable.
	if !strings.Contains(out.String(), `"event":"heartbeat"`) {
		t.Fatalf("no heartbeat events in watch output:\n%s", out.String())
	}
	if !strings.Contains(out.String(), `"event":"finish"`) {
		t.Fatalf("no finish event in watch output:\n%s", out.String())
	}
}

// journalPath mirrors commands.OpenJournal's on-disk path for ref (assertions).
func journalPath(ref string) string {
	key := ref
	if len(key) > 64 {
		key = key[:64]
	}
	enc := url.QueryEscape(key)
	if len(enc) > 96 {
		enc = enc[:96]
	}
	return filepath.Join(os.TempDir(), "testorama-agent-"+enc+".jsonl")
}

// SIGTERM mid-batch (shutdown race): the batch upload stalls at a proxy
// gate and the signal lands while the request is in flight. The aborted
// batch must not be lost in a "context canceled" journal detour: shutdown
// retries on a fresh context, the finish lands, and the on-disk journal
// ends empty. Companion to the run() select fix: eval/heartbeat ticks that
// fire together with the signal defer to shutdown instead of flushing
// with the already-canceled context.
func TestE2EWatchSIGTERMMidBatch(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	ref := fmt.Sprintf("agent-sig-%d#1", time.Now().UnixNano())

	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	gate := make(chan struct{})
	var releaseOnce sync.Once
	release := func() { releaseOnce.Do(func() { close(gate) }) }
	defer release()
	inflight := make(chan struct{}, 16) // upload requests seen at the gate
	stall := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/uploads") {
			select {
			case inflight <- struct{}{}:
			default:
			}
			select { // hold uploads in flight until released
			case <-gate:
			case <-r.Context().Done(): // the client gave up (signal abort)
			}
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(stall.Close)

	out := &syncBuf{}
	cmd := exec.Command(bin, "watch", "--api-url", stall.URL, "--project", "e2e-sig",
		"--testrun-ref", ref, "--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms")
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() {
		select {
		case <-exited:
		default:
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})

	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	<-inflight                              // the batch upload is genuinely in flight…
	_ = cmd.Process.Signal(syscall.SIGTERM) // …signal mid-request
	release()

	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("watch exit: %v\noutput:\n%s", err, out.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("watch did not exit within 30s of SIGTERM")
	}
	// The aborted batch still reached the server (shutdown flush on the
	// fresh context) and the explicit finish landed.
	final := e2eWaitTestRun(t, base, "e2e-sig", ref,
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 1 || final.Verdict != "passed" {
		t.Fatalf("final state: %+v", final)
	}
	if !strings.Contains(out.String(), `"event":"finish"`) {
		t.Fatalf("no finish event in watch output:\n%s", out.String())
	}
	// No context-canceled entries survive in the on-disk journal.
	if data, rerr := os.ReadFile(journalPath(ref)); rerr == nil &&
		strings.Contains(string(data), `"files"`) {
		t.Fatalf("journal has undrained entries after shutdown:\n%s\noutput:\n%s",
			data, out.String())
	}
}

// The batch lane: one upload command → finished testrun, printed counters,
// and --report-url stored as the testrun's report.url property (link mode).
func TestE2EUpload(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	for _, f := range []string{
		"00-login-passed-result.json",
		"01-checkout-failed-result.json",
		"02-checkout-passed-retry-result.json",
	} {
		e2eWriteFixture(t, dir, f)
	}
	stdout, stderr, err := e2eRun(t, bin, "upload",
		"--api-url", base, "--project", "e2e-pub", "--testrun-ref", "pub#1",
		"--results-dir", dir, "--title", "Publish e2e", "--format", "json",
		"--report-url", "https://reports.example.test/pub-1")
	if err != nil {
		t.Fatalf("upload: %v\nstderr:\n%s", err, stderr)
	}
	var res commands.BatchResult
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &res); err != nil {
		t.Fatalf("publish stdout is not one JSON object: %v\n%s", err, stdout)
	}
	if res.Lifecycle != "finished" || res.Verdict != "passed" ||
		res.Counts.Total != 2 || res.Counts.Failed != 0 || res.Counts.Passed != 2 ||
		res.Counts.Flaky != 1 {
		t.Fatalf("batch response: %+v", res)
	}
	l := e2eWaitTestRun(t, base, "e2e-pub", "pub#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if l.Title != "Publish e2e" {
		t.Fatalf("title: got %q, want %q", l.Title, "Publish e2e")
	}
	// Link mode: the report URL rides as executor context → report.url.
	resp, err := http.Get(base + "/api/v1/projects/e2e-pub/properties") //nolint:noctx — e2e probe
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "report.url") ||
		!strings.Contains(string(body), "https://reports.example.test/pub-1") {
		t.Fatalf("report.url property missing; properties: %s", body)
	}
}

// --- failure-injection harness ---------------------------------------------------

// syncBuf is a mutex-guarded buffer: safe to read (String) while the child
// process is still writing to it.
type syncBuf struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuf) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuf) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// waitOutput polls a syncBuf until substr appears (fails on timeout).
func waitOutput(t *testing.T, b *syncBuf, substr string, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Contains(b.String(), substr) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("output never contained %q within %s:\n%s", substr, timeout, b.String())
}

// parkedZips counts offline-queue batches in dir.
func parkedZips(t *testing.T, dir string) int {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(dir, "*.zip"))
	if err != nil {
		t.Fatal(err)
	}
	return len(matches)
}

// --- tests: offline queue & retry policy ------------------------------------------

// Offline queue: batches that cannot reach the server are parked in a
// PERSISTENT queue dir (never the wiped temp dir), the script exits
// non-zero while anything is parked, prints the queue location — and the
// next run (same ref) drains the parked data. Regression for the silent
// data-loss bug: green exit while the trap deleted the parked queue.
func TestE2ECIUploadOfflineQueue(t *testing.T) {
	dir := t.TempDir()
	queue := t.TempDir()
	for _, f := range []string{
		"00-login-passed-result.json",
		"01-checkout-failed-result.json",
	} {
		e2eWriteFixture(t, dir, f)
	}
	env := append(os.Environ(), "TESTORAMA_QUEUE_DIR="+queue)
	deadURL := "http://127.0.0.1:" + strconv.Itoa(freePort(t)) // nothing listens here

	// Phase 1 — server down: the live script parks every batch.
	cmd := exec.Command("bash", "../../scripts/ci-upload.sh",
		"--api-url", deadURL, "--project", "e2e-q", "--testrun-ref", "ci-q#1",
		"--results-dir", dir, "--live", "--poll-ms", "200", "--retries", "1")
	cmd.Env = env
	var logs syncBuf
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() {
		select {
		case <-exited:
		default:
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})
	waitOutput(t, &logs, "parked offline", 15*time.Second)

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exited:
		if err == nil {
			t.Fatalf("script exited 0 with a parked queue (silent data loss):\n%s", logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	if n := parkedZips(t, queue); n < 1 {
		t.Fatalf("queue has %d parked zips, want >=1 (queue was wiped?)", n)
	}
	if !strings.Contains(logs.String(), queue) {
		t.Fatalf("exit output does not print the queue location %q:\n%s", queue, logs.String())
	}

	// Phase 2 — server up: a rerun with the same ref drains the queue.
	base := startE2EServer(t)
	stdout, stderr, err := e2eRunEnv(t, env, "bash", "../../scripts/ci-upload.sh",
		"--api-url", base, "--project", "e2e-q", "--testrun-ref", "ci-q#1",
		"--results-dir", dir, "--once")
	if err != nil {
		t.Fatalf("drain rerun: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	if n := parkedZips(t, queue); n != 0 {
		t.Fatalf("queue still has %d parked zips after a successful rerun", n)
	}
	l := e2eWaitTestRun(t, base, "e2e-q", "ci-q#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	// The parked batch and the fresh once-mode batch carry the same files —
	// idempotent upserts must not double-count them.
	if l.Counts.Total != 2 || l.Counts.Passed != 1 || l.Counts.Failed != 1 {
		t.Fatalf("counters after drain: got %+v, want total=2 passed=1 failed=1", l.Counts)
	}
}

// Retry policy: 5xx/429/409 and network failures consume all --retries
// attempts; permanent 4xx (400/401/403/404) makes exactly ONE attempt and
// parks the batch — no burning retries on requests that cannot succeed.
func TestE2ECIUploadRetryPolicy(t *testing.T) {
	for _, tc := range []struct {
		code     int
		attempts int
	}{
		{400, 1}, {401, 1}, {403, 1}, {404, 1},
		{409, 2}, {429, 2}, {500, 2}, {503, 2},
	} {
		t.Run(fmt.Sprintf("http%d", tc.code), func(t *testing.T) {
			var hits int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				atomic.AddInt32(&hits, 1)
				w.WriteHeader(tc.code)
				_, _ = fmt.Fprintf(w, `{"status":%d,"error":"test","message":"injected"}`, tc.code)
			}))
			t.Cleanup(srv.Close)

			dir := t.TempDir()
			queue := t.TempDir()
			e2eWriteFixture(t, dir, "00-login-passed-result.json")
			env := append(os.Environ(), "TESTORAMA_QUEUE_DIR="+queue)
			_, stderr, err := e2eRunEnv(t, env, "bash", "../../scripts/ci-upload.sh",
				"--api-url", srv.URL, "--project", "e2e-retry",
				"--testrun-ref", "ci-retry#1", "--results-dir", dir,
				"--once", "--retries", "2")
			if err == nil {
				t.Fatalf("script must exit non-zero on http %d", tc.code)
			}
			if got := atomic.LoadInt32(&hits); got != int32(tc.attempts) {
				t.Fatalf("http %d: server saw %d upload attempts, want %d\nstderr:\n%s",
					tc.code, got, tc.attempts, stderr)
			}
			if n := parkedZips(t, queue); n != 1 {
				t.Fatalf("http %d: %d zips parked, want 1 (data must be preserved)\nstderr:\n%s",
					tc.code, n, stderr)
			}
		})
	}
}

// --- tests: watch journal & once mode ----------------------------------------------

// Journal replay across restarts: run 1 dies abruptly with a batch in the
// offline journal (uploads blocked at the proxy); run 2 — same testrun ref,
// NO new result files — must drain the journal on its own eval ticks.
// Regression for journal starvation: the drain used to run only after a
// pending-file flush, so a restart with no new files never replayed.
func TestE2EWatchJournalRestart(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	ref := fmt.Sprintf("agent-jr-%d#1", time.Now().UnixNano())

	// The proxy forwards testrun create/heartbeat but 400s uploads+finish —
	// a fast, deterministic stand-in for "the server broke after testrun
	// creation" (400 is permanent, so no retry backoff delays the park).
	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/uploads") || strings.HasSuffix(r.URL.Path, "/finish") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"status":400,"error":"test-injected","message":"blocked"}`))
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(failing.Close)

	// Run 1: the batch fails permanently → parked in the journal on disk.
	out1 := &syncBuf{}
	cmd1 := exec.Command(bin, "watch", "--api-url", failing.URL, "--project", "e2e-jr",
		"--testrun-ref", ref, "--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms")
	cmd1.Stdout, cmd1.Stderr = out1, out1
	if err := cmd1.Start(); err != nil {
		t.Fatal(err)
	}
	exited1 := make(chan error, 1)
	go func() { exited1 <- cmd1.Wait() }()
	t.Cleanup(func() {
		select {
		case <-exited1:
		default:
			_ = cmd1.Process.Kill()
			_ = cmd1.Wait()
		}
	})
	waitOutput(t, out1, `"event":"queue"`, 20*time.Second)
	_ = cmd1.Process.Kill() // the runner died abruptly; the journal persists
	<-exited1

	// Run 2: same ref, no new files — the journal must drain on eval ticks.
	out2 := &syncBuf{}
	cmd2 := exec.Command(bin, "watch", "--api-url", base, "--project", "e2e-jr",
		"--testrun-ref", ref, "--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms")
	cmd2.Stdout, cmd2.Stderr = out2, out2
	if err := cmd2.Start(); err != nil {
		t.Fatal(err)
	}
	exited2 := make(chan error, 1)
	go func() { exited2 <- cmd2.Wait() }()
	t.Cleanup(func() {
		select {
		case <-exited2:
		default:
			_ = cmd2.Process.Kill()
			_ = cmd2.Wait()
		}
	})

	e2eWaitTestRun(t, base, "e2e-jr", ref,
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)
	waitOutput(t, out2, `"source":"journal"`, 5*time.Second)

	_ = cmd2.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exited2:
		if err != nil {
			t.Fatalf("watch run 2 exit: %v\noutput:\n%s", err, out2.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("watch run 2 did not exit within 30s of SIGTERM")
	}
	final := e2eWaitTestRun(t, base, "e2e-jr", ref,
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 1 || final.Verdict != "passed" {
		t.Fatalf("final state: %+v", final)
	}
}

// watch --once: one batch of everything present, explicit finish, exit 0.
func TestE2EWatchOnce(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	e2eWriteFixture(t, dir, "01-checkout-failed-result.json")
	stdout, stderr, err := e2eRun(t, bin, "watch", "--api-url", base,
		"--project", "e2e-agent-once", "--testrun-ref", "agent-once#1",
		"--results-dir", dir, "--once", "--debounce", "100ms", "--settle", "100ms")
	if err != nil {
		t.Fatalf("watch --once: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	l := e2eWaitTestRun(t, base, "e2e-agent-once", "agent-once#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if l.Counts.Total != 2 || l.Verdict != "failed" {
		t.Fatalf("final state: %+v", l)
	}
}

// --- tests: publish executor merge & action parity ---------------------------------

// upload --report-url must MERGE into a pre-existing executor.json (not
// drop it, not keep the stale URL): the server stores the merged executor
// fields as testrun properties. Regression for the executor.json merge.
func TestE2EUploadExecutorMerge(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	exec := `{"name":"Jenkins","type":"jenkins","buildName":"merge-e2e-job","buildOrder":424242,` +
		`"buildUrl":"https://ci.example.test/job/merge/424242","reportUrl":"https://old.example.test/424242"}`
	if err := os.WriteFile(filepath.Join(dir, "executor.json"), []byte(exec), 0o644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, err := e2eRun(t, bin, "upload", "--api-url", base, "--project", "e2e-merge",
		"--testrun-ref", "merge#1", "--results-dir", dir, "--format", "json",
		"--report-url", "https://new.example.test/424242")
	if err != nil {
		t.Fatalf("upload: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	e2eWaitTestRun(t, base, "e2e-merge", "merge#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	resp, err := http.Get(base + "/api/v1/projects/e2e-merge/properties") //nolint:noctx — e2e probe
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	for _, want := range []string{
		"https://new.example.test/424242", // report.url merged to the NEW url
		"merge-e2e-job",                   // build.name preserved
		"424242",                          // build.order preserved
		"https://ci.example.test/job/merge/424242", // build.url preserved
	} {
		if !strings.Contains(string(body), want) {
			t.Errorf("testrun properties miss %q; properties: %s", want, body)
		}
	}
	if strings.Contains(string(body), "https://old.example.test/424242") {
		t.Errorf("stale reportUrl survived the merge; properties: %s", body)
	}
}

// Action parity: every input of .github/actions/upload that names a script
// flag must actually be passed to scripts/ci-upload.sh in the run block
// (regression for the dropped --report-dir input), and the script must
// accept the flag. live/api-key are handled via mode/env instead.
func TestActionInputsMapToScriptFlags(t *testing.T) {
	actionBytes, err := os.ReadFile(filepath.Join("..", "..", ".github", "actions", "upload", "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes, err := os.ReadFile(filepath.Join("..", "..", "scripts", "ci-upload.sh"))
	if err != nil {
		t.Fatal(err)
	}
	action, script := string(actionBytes), string(scriptBytes)

	runAt := strings.Index(action, "run: |")
	if runAt < 0 {
		t.Fatal("action.yml has no run block")
	}
	runBlock := action[runAt:]

	var inputs []string
	inInputs := false
	for _, ln := range strings.Split(action, "\n") {
		switch {
		case strings.HasPrefix(ln, "inputs:"):
			inInputs = true
		case inInputs && !strings.HasPrefix(ln, " "):
			inInputs = false // next top-level section (e.g. runs:)
		case inInputs:
			if m := regexp.MustCompile(`^  ([a-z][a-z0-9-]*):`).FindStringSubmatch(ln); m != nil {
				inputs = append(inputs, m[1])
			}
		}
	}
	if len(inputs) < 6 {
		t.Fatalf("parsed only %d inputs from action.yml — parser drift? action:\n%s", len(inputs), action)
	}

	special := map[string]bool{ // not a 1:1 flag: mode selection / env passthrough
		"live":    true,
		"api-key": true,
	}
	for _, in := range inputs {
		if special[in] {
			if in == "api-key" && !strings.Contains(action, "TESTORAMA_API_KEY") {
				t.Errorf("input %q must reach the script via TESTORAMA_API_KEY", in)
			}
			continue
		}
		if !strings.Contains(runBlock, "${{ inputs."+in+" }}") {
			t.Errorf("action input %q is declared but never passed to ci-upload.sh (add --%s to the run block)", in, in)
		}
		if !strings.Contains(script, "--"+in+")") {
			t.Errorf("ci-upload.sh does not accept the flag --%s used by the action", in)
		}
	}
}

// --- tests: heartbeat during continuous writes -------------------------------------

// Heartbeat starvation: while writes stream continuously (the size signature
// never settles, so batches cannot flush), the live script must still
// heartbeat on schedule — a stale testrun would be auto-finished server-side
// mid-suite. TESTORAMA_HEARTBEAT_SECS shortens the interval for the test.
func TestE2ECIUploadHeartbeatDuringWrites(t *testing.T) {
	base := startE2EServer(t)
	dir := t.TempDir()
	e2eWriteFixture(t, dir, "00-login-passed-result.json")

	cmd := exec.Command("bash", "../../scripts/ci-upload.sh",
		"--api-url", base, "--project", "e2e-hb", "--testrun-ref", "ci-hb#1",
		"--results-dir", dir, "--live", "--poll-ms", "200")
	cmd.Env = append(os.Environ(),
		"TESTORAMA_HEARTBEAT_SECS=2", "TESTORAMA_QUEUE_DIR="+t.TempDir())
	var logs syncBuf
	cmd.Stdout = &logs
	cmd.Stderr = &logs
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	t.Cleanup(func() {
		select {
		case <-exited:
		default:
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	})

	// First batch lands → the script knows its testrun id.
	e2eWaitTestRun(t, base, "e2e-hb", "ci-hb#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)

	// Continuous writes: the (name,size) signature changes every poll, so
	// the batch never settles — the busy path must still heartbeat.
	stopCh := make(chan struct{})
	var stopOnce sync.Once
	stop := func() { stopOnce.Do(func() { close(stopCh) }) }
	defer stop()
	go func() {
		f, err := os.OpenFile(filepath.Join(dir, "churn-progress.txt"),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return
		}
		defer f.Close()
		ticker := time.NewTicker(120 * time.Millisecond)
		defer ticker.Stop()
		for i := 0; ; i++ {
			select {
			case <-stopCh:
				return
			case <-ticker.C:
				_, _ = fmt.Fprintf(f, "line %d\n", i)
			}
		}
	}()
	waitOutput(t, &logs, "heartbeat ok", 15*time.Second)

	stop()
	time.Sleep(1500 * time.Millisecond) // let the churn file settle and upload
	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exited:
		if err != nil {
			t.Fatalf("script exit: %v\noutput:\n%s", err, logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	final := e2eWaitTestRun(t, base, "e2e-hb", "ci-hb#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total < 1 || final.Verdict != "passed" {
		t.Fatalf("final state: %+v", final)
	}
}

// --- serve boot contract (add-cli-logging follow-ups 4.1 + auth defaults) -------

// serveRun boots the real `serve` with a scrubbed auth/addr environment
// (each case controls its own), returning combined output. The returned
// channel delivers the process's exit for refused boots.
func serveRun(t *testing.T, env map[string]string, args ...string) (*syncBuf, <-chan error) {
	t.Helper()
	bin := testoramaBin(t)
	tmp := t.TempDir()
	base := []string{}
	for _, kv := range os.Environ() {
		if strings.HasPrefix(kv, "TESTORAMA_AUTH=") || strings.HasPrefix(kv, "TESTORAMA_ADDR=") ||
			strings.HasPrefix(kv, "TESTORAMA_AUTH_INSECURE_BIND=") {
			continue // scrub: the case under test owns these knobs
		}
		base = append(base, kv)
	}
	cmd := exec.Command(bin, append([]string{"serve"}, args...)...)
	cmd.Env = append(base,
		"TESTORAMA_DB=sqlite://"+filepath.Join(tmp, "db.sqlite"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(tmp, "store"),
		"TESTORAMA_DISK_CAP=1")
	for k, v := range env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out := &syncBuf{}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan error, 1)
	done := make(chan struct{})
	go func() {
		exited <- cmd.Wait()
		close(done)
	}()
	// ONE Wait, ever: a second concurrent cmd.Wait() races os/exec
	// internals and can deadlock in wait4 (observed as a DATA RACE plus a
	// 20-minute package hang under -race). Cleanup kills and then only
	// OBSERVES the single Wait via done — correct whether serve already
	// exited on its own or not.
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		<-done
	})
	return out, exited
}

// serveBannerURL extracts the FULL bound URL from serve's boot banner
// ("testorama: serving on http://127.0.0.1:PORT (db=… …)") — empty while
// the banner has not landed yet.
func serveBannerURL(out string) string {
	const marker = "serving on "
	i := strings.Index(out, marker)
	if i < 0 {
		return ""
	}
	rest := out[i+len(marker):]
	if j := strings.IndexAny(rest, " \n"); j >= 0 {
		rest = rest[:j]
	}
	return strings.TrimSpace(rest)
}

// waitForServeBanner polls output for the bound URL, failing on early
// exit or timeout.
func waitForServeBanner(t *testing.T, out *syncBuf, exited <-chan error) string {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-exited:
			t.Fatalf("serve exited before the banner: %v\noutput:\n%s", err, out.String())
		default:
		}
		if u := serveBannerURL(out.String()); u != "" {
			return u
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("serve never logged the bound URL\noutput:\n%s", out.String())
	return ""
}

// Default boot contract: ZERO auth/addr configuration → loopback bind on
// a kernel-picked port, the FULL bound URL on one banner line, and an
// auth-free API on localhost (default auth mode none + loopback guard).
func TestE2EServeDefaultLoopbackAuthFree(t *testing.T) {
	out, exited := serveRun(t, nil)
	base := waitForServeBanner(t, out, exited)
	if !strings.HasPrefix(base, "http://127.0.0.1:") {
		t.Fatalf("default bind must be loopback with a picked port, banner gave %q", base)
	}
	resp, err := http.Get(base + "/api/v1/health") //nolint:noctx — e2e probe
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health on the banner URL: %v %v", err, resp)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	// auth-free by default on loopback: an anonymous list call passes.
	resp2, err := http.Get(base + "/api/v1/projects") //nolint:noctx — e2e probe
	if err != nil || resp2.StatusCode != http.StatusOK {
		t.Fatalf("anonymous projects list under default auth: %v %v", err, resp2)
	}
	_, _ = io.Copy(io.Discard, resp2.Body)
	_ = resp2.Body.Close()
}

// The explicit opt-in lane: `serve --insecure` (the CLI spelling of
// auth.insecure_bind) boots auth=none on a WILDCARD bind — with the
// prominent WARN banner — while the same bind WITHOUT the opt-in is a
// boot error naming both the flag and the env var.
func TestE2EServeInsecureBindOptIn(t *testing.T) {
	// Opted in via the FLAG: boots, warns, serves.
	out, exited := serveRun(t, map[string]string{"TESTORAMA_AUTH": "none"},
		"--insecure", "--addr", "0.0.0.0:0")
	base := waitForServeBanner(t, out, exited)
	if !strings.Contains(out.String(), "auth=none on non-loopback") {
		t.Fatalf("insecure opt-in must log the WARN banner:\n%s", out.String())
	}
	_ = base                                                                        // bound (wildcard) URL proven by the banner; loopback probe below is enough
	resp, err := http.Get("http://127.0.0.1:" + portOfURL(base) + "/api/v1/health") //nolint:noctx — e2e probe
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health after --insecure boot: %v %v", err, resp)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()

	// Same wildcard bind, NO opt-in: refused at boot with the actionable
	// error (names the flag AND the env var).
	out2, exited2 := serveRun(t, map[string]string{"TESTORAMA_AUTH": "none"},
		"--addr", "0.0.0.0:0")
	select {
	case err := <-exited2:
		var ee *exec.ExitError
		if !errors.As(err, &ee) || ee.ExitCode() != 1 {
			t.Fatalf("refused boot must exit 1, got %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatalf("wildcard bind without opt-in kept serving\noutput:\n%s", out2.String())
	}
	for _, hint := range []string{"--insecure", "TESTORAMA_AUTH_INSECURE_BIND"} {
		if !strings.Contains(out2.String(), hint) {
			t.Fatalf("refusal must name %q:\n%s", hint, out2.String())
		}
	}

	// The env var spelling boots too (TESTORAMA_AUTH_INSECURE_BIND=1).
	out3, exited3 := serveRun(t, map[string]string{
		"TESTORAMA_AUTH": "none", "TESTORAMA_AUTH_INSECURE_BIND": "1"}, "--addr", "0.0.0.0:0")
	waitForServeBanner(t, out3, exited3)
	if !strings.Contains(out3.String(), "auth=none on non-loopback") {
		t.Fatalf("env opt-in must log the WARN banner:\n%s", out3.String())
	}
}

// portOfURL pulls the :port off an http://host:port base URL.
func portOfURL(base string) string {
	if i := strings.LastIndexByte(base, ':'); i >= 0 {
		return base[i+1:]
	}
	return ""
}
