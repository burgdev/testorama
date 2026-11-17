// e2e_test.go — real-HTTP integration tests for the watch/upload lanes
// (change add-agent-publishing): spawn the REAL server binary (auth mode
// none, sqlite + fs storage in temp dirs), then drive the REAL artifacts —
// `testorama watch`, `testorama upload` and scripts/testo.sh (the minimal
// bash client; env-config, `upload DIR` one-shot / `watch DIR` live) —
// against it and verify through the public query API. The server under test is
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
	"reflect"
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
			e2eBuild.err = fmt.Errorf("go build: %w: %s", err, out)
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
// stripForwardedTransport deletes the forwarding headers from every
// proxied request at RoundTrip time (fix-b4-musts B4-04: auth mode none
// refuses them outright, and httputil.ReverseProxy APPENDS
// X-Forwarded-For after the director runs — a director-level delete is
// too early). The e2e proxies below front a none-mode server purely to
// stall or fail requests; the forwarded shape is not what they test.
type stripForwardedTransport struct{ base http.RoundTripper }

func (s stripForwardedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r.Header.Del("X-Forwarded-For")
	r.Header.Del("Forwarded")
	return s.base.RoundTrip(r)
}

func startE2EServer(t *testing.T) string {
	t.Helper()
	return startE2EServerAddr(t, "127.0.0.1:"+strconv.Itoa(freePort(t)))
}

// startE2EServerAddr boots the real server bound to one fixed address —
// retry-lane tests need the URL to stay stable across a dead phase (the
// watch points at the address, then the server materializes on it).
func startE2EServerAddr(t *testing.T, addr string) string {
	t.Helper()
	bin := testoramaBin(t)
	tmp := t.TempDir()
	base := "http://" + addr
	cmd := exec.Command(bin, "serve", "--addr", addr)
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
	ID           string          `json:"id"`
	ExternalRef  string          `json:"externalRef"`
	Title        string          `json:"title"`
	Lifecycle    string          `json:"lifecycle"`
	Verdict      string          `json:"verdict"`
	FinishReason string          `json:"finishReason"`
	Counts       commands.Counts `json:"counters"`
	// Uploading is the lease-handshake wire flag (add-upload-lease):
	// true while a live run's lease is warm.
	Uploading bool `json:"uploading"`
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

// The default CI lane: one batch of a full results dir via testo.sh upload
// (one-shot, the run finishes server-side), verified through the query
// API. The old ci-upload.sh lane also exercised --report-dir; testo.sh has
// no report-dir support — that aspect is covered by the report-snapshot
// lane and dropped here with the flag.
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
	stdout, stderr, err := e2eRunEnv(t, append(os.Environ(),
		"TESTORAMA_API_URL="+base,
		"TESTORAMA_PROJECT=e2e-ci",
		"TESTORAMA_TESTRUN_REF=ci-once#1",
		"TITLE=CI once",
	), "bash", "../../scripts/testo.sh", "upload", dir)
	if err != nil {
		t.Fatalf("testo.sh upload: %v\nstdout:\n%s\nstderr:\n%s", err, stdout, stderr)
	}
	// testo.sh discards the HTTP response; its success line is the stdout
	// contract (the batch itself is asserted through the query API below).
	if !strings.Contains(stdout, "testo.sh: uploaded") {
		t.Fatalf("script did not print its success line:\n%s", stdout)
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

// The live CI lane: batches stream while testo.sh watch observes the dir,
// the testrun stays live between them, and SIGTERM fires the script's EXIT
// trap whose final upload (no live=1) finishes the run. The kill is a
// signal death (exit 143) — the landed final state is the contract, not a
// clean exit status.
func TestE2ECIUploadLive(t *testing.T) {
	base := startE2EServer(t)
	dir := t.TempDir()
	cmd := exec.Command("bash", "../../scripts/testo.sh", "watch", dir)
	cmd.Env = append(os.Environ(),
		"TESTORAMA_API_URL="+base,
		"TESTORAMA_PROJECT=e2e-live",
		"TESTORAMA_TESTRUN_REF=ci-live#1",
		"POLL=1", "QUIET=1")
	var logs syncBuf
	cmd.Stdout = &logs
	cmd.Stderr = &logs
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

	// The watching banner prints only after the change marker exists — a
	// fixture written before it would never count as "new" to the marker.
	waitOutput(t, &logs, "testo.sh: watching", 10*time.Second)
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
		// The kill is the contract test here: SIGTERM must be a death by signal
		// (the EXIT trap runs, but the process still reports the signal, 143).
		if !signalDeath(err) {
			t.Fatalf("script exit: want death by signal (SIGTERM → 143), got %v\noutput:\n%s", err, logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	if !strings.Contains(logs.String(), "incremental upload") ||
		!strings.Contains(logs.String(), "final upload") {
		t.Fatalf("stdout must show the incremental batches and the EXIT-trap final upload:\n%s", logs.String())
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

	// The second batch must surface on the testrun's SSE topic (the
	// coalesced wire: ONE batch.ingested summary per committed batch —
	// result.ingested never rides the wire, fix-b5-tier3/B5-06).
	e2eSSEWait(t, base, "testrun."+l.ID, "batch.ingested",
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

	// The stall proxy forwards with X-Forwarded-For stripped: mode none
	// refuses forwarded headers outright (fix-b4-musts B4-04 — a proxy
	// in front of the anonymous-admin mode is the mode being misused).
	// The strip must live in the TRANSPORT: ReverseProxy.ServeHTTP appends
	// the client IP to X-Forwarded-For AFTER the director runs, so a
	// director-level delete is too early. This test's purpose is the
	// WATCH SIGTERM semantics, not the proxy posture.
	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = stripForwardedTransport{http.DefaultTransport}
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

// TestE2EUploadLeaseHandshake (openspec add-upload-lease): `testo
// upload` speaks the handshake — begin on the resolved run, refresh
// riding the batch header, explicit finish at the end. The observable
// contract on this lane: the finished run carries finishReason=explicit
// (the implicit-batch finish the one-shot lane used before is
// suppressed by the lease), and the outcome line's counters still match
// the finished view. A second run of the SAME command (the --resume-ish
// shape) converges on the same ref idempotently.
func TestE2EUploadLeaseHandshake(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	for _, f := range []string{
		"00-login-passed-result.json",
		"01-checkout-failed-result.json",
	} {
		e2eWriteFixture(t, dir, f)
	}
	for i := 0; i < 2; i++ {
		stdout, stderr, err := e2eRun(t, bin, "upload",
			"--api-url", base, "--project", "e2e-lease", "--testrun-ref", "lease#1",
			"--results-dir", dir, "--format", "json")
		if err != nil {
			t.Fatalf("upload %d: %v\nstderr:\n%s", i, err, stderr)
		}
		var res commands.BatchResult
		if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &res); err != nil {
			t.Fatalf("upload %d stdout is not one JSON object: %v\n%s", i, err, stdout)
		}
		if res.Lifecycle != "finished" {
			t.Fatalf("upload %d response lifecycle = %s, want finished (explicit close)", i, res.Lifecycle)
		}
	}
	l := e2eWaitTestRun(t, base, "e2e-lease", "lease#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if l.FinishReason != "explicit" {
		t.Fatalf("finishReason = %q, want explicit (the lease suppressed the implicit finish; the CLI closed the session)", l.FinishReason)
	}
	if l.Uploading {
		t.Fatal("a finished run must not read uploading")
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

// waitOutputCount polls a syncBuf until substr appears at least n times
// (the same marker repeating — retry attempts, repeated batches).
func waitOutputCount(t *testing.T, b *syncBuf, substr string, n int, timeout time.Duration) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if strings.Count(b.String(), substr) >= n {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("output never contained %q x%d within %s:\n%s", substr, n, timeout, b.String())
}

// signalDeath reports whether a cmd.Wait error is a death by signal:
// testo.sh watch on SIGTERM runs its EXIT trap (final upload) and then
// still reports the killing signal — exit status 143, not a clean exit.
func signalDeath(err error) bool {
	var ee *exec.ExitError
	if !errors.As(err, &ee) {
		return false
	}
	ws, ok := ee.Sys().(syscall.WaitStatus)
	return ok && ws.Signaled()
}

// --- tests: dead-server recovery & fail-fast policy --------------------------------

// Dead-server recovery: watch starts against a URL nothing answers. The
// change marker is only touched after a SUCCESSFUL upload, so a batch that
// cannot land keeps retrying on every poll cycle (curl's connect errors
// on stderr are the retry signal) — never dropped. When the server comes
// up on the SAME URL, the next cycle lands the batch live and SIGTERM's
// EXIT trap finishes the run. (The retired ci-upload.sh parked batches in
// a queue dir and drained them on a rerun; testo.sh's in-loop retry is the
// replacement contract — same never-lose-data end state once the endpoint
// answers, no queue dir.)
func TestE2ECIUploadWatchRetriesDeadServer(t *testing.T) {
	dir := t.TempDir()
	deadURL := "http://127.0.0.1:" + strconv.Itoa(freePort(t)) // nothing listens here… yet

	// Phase 1 — server down: the watch loop parks the batch and retries
	// per poll instead of dropping it.
	cmd := exec.Command("bash", "../../scripts/testo.sh", "watch", dir)
	cmd.Env = append(os.Environ(),
		"TESTORAMA_API_URL="+deadURL,
		"TESTORAMA_PROJECT=e2e-retry",
		"TESTORAMA_TESTRUN_REF=ci-retry#1",
		"POLL=1", "QUIET=1")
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
	waitOutput(t, &logs, "testo.sh: watching", 10*time.Second)
	e2eWriteFixture(t, dir, "00-login-passed-result.json") // change while dead
	// First failed attempt, then a SECOND one: the batch stays pending
	// (curl's connect error is the only failure signal testo.sh emits).
	waitOutputCount(t, &logs, "Failed to connect", 2, 15*time.Second)

	// Phase 2 — server up on the SAME URL: the next retry lands live.
	base := startE2EServerAddr(t, strings.TrimPrefix(deadURL, "http://"))
	e2eWaitTestRun(t, base, "e2e-retry", "ci-retry#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)

	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exited:
		if !signalDeath(err) {
			t.Fatalf("script exit: want death by signal (SIGTERM → 143), got %v\noutput:\n%s", err, logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	if !strings.Contains(logs.String(), "incremental upload") ||
		!strings.Contains(logs.String(), "final upload") {
		t.Fatalf("output must show the recovered incremental batch and the final upload:\n%s", logs.String())
	}
	final := e2eWaitTestRun(t, base, "e2e-retry", "ci-retry#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "finished" }, 10*time.Second)
	if final.Counts.Total != 1 || final.Verdict != "passed" {
		t.Fatalf("final state: %+v", final)
	}
}

// Fail-fast upload policy: `upload` makes exactly ONE attempt per
// invocation — any HTTP error, permanent 4xx or retriable-looking
// 5xx/409/429, exits non-zero with the success line absent. (The retired
// ci-upload.sh retried 5xx and parked the batch in an offline queue;
// testo.sh has neither — watch mode's poll loop is its retry story — so
// the regression guard is "no accidental retry storm": every code, one
// hit, data preserved in the results dir itself.)
func TestE2ECIUploadFailFast(t *testing.T) {
	for _, tc := range []struct{ code int }{
		{400}, {401}, {403}, {404}, {409}, {429}, {500}, {503},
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
			e2eWriteFixture(t, dir, "00-login-passed-result.json")
			stdout, stderr, err := e2eRunEnv(t, append(os.Environ(),
				"TESTORAMA_API_URL="+srv.URL,
				"TESTORAMA_PROJECT=e2e-failfast",
				"TESTORAMA_TESTRUN_REF=ci-ff#1"),
				"bash", "../../scripts/testo.sh", "upload", dir)
			if err == nil {
				t.Fatalf("upload must exit non-zero on http %d", tc.code)
			}
			if got := atomic.LoadInt32(&hits); got != 1 {
				t.Fatalf("http %d: server saw %d upload attempts, want exactly 1 (no retry storm)\nstderr:\n%s",
					tc.code, got, stderr)
			}
			if strings.Contains(stdout, "uploaded") {
				t.Fatalf("http %d: success line printed for a failed upload:\n%s", tc.code, stdout)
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
	// The failing proxy forwards with X-Forwarded-For stripped too (the
	// fix-b4-musts B4-04 forwarded-header tripwire — see the stall proxy
	// above; the strip must be transport-level).
	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = stripForwardedTransport{http.DefaultTransport}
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

// --- tests: publish executor merge --------------------------------------------------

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

// Action parity: every input of .github/actions/upload must reach
// scripts/testo.sh, which 9844e5b made the action's only client — the
// script is env-config (TESTORAMA_API_URL / PROJECT / TESTRUN_REF /
// API_KEY, TITLE, POLL), `upload DIR` / `watch DIR` positional modes,
// no CLI flags. The action's input names are a frozen public interface;
// the run block translates them to that env contract (live -> watch,
// otherwise upload; poll-ms converted to whole seconds). This guard is
// static on purpose: a composite action only runs under the GitHub
// runner, but drift between the YAML and the script is exactly what
// 9844e5b left behind, and it is fully detectable from the sources.
func TestActionInputsMapToScriptFlags(t *testing.T) {
	actionBytes, err := os.ReadFile(filepath.Join("..", "..", ".github", "actions", "upload", "action.yml"))
	if err != nil {
		t.Fatal(err)
	}
	scriptBytes, err := os.ReadFile(filepath.Join("..", "..", "scripts", "testo.sh"))
	if err != nil {
		t.Fatal(err)
	}
	action, script := string(actionBytes), string(scriptBytes)

	runAt := strings.Index(action, "run: |")
	if runAt < 0 {
		t.Fatal("action.yml has no run block")
	}
	runBlock := action[runAt:]
	if strings.Contains(runBlock, "ci-upload") {
		t.Error("run block still invokes the retired scripts/ci-upload.sh (9844e5b) — it must wrap scripts/testo.sh")
	}

	// The action's public interface is frozen: existing callers pin these
	// input names, so removals AND additions are breaking here.
	wantInputs := []string{
		"api-url", "project", "testrun-ref", "results-dir", "report-dir",
		"live", "title", "api-key", "poll-ms",
	}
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
	if !reflect.DeepEqual(inputs, wantInputs) {
		t.Fatalf("action.yml input set drifted — public interface is frozen:\nparsed %v\nwant    %v", inputs, wantInputs)
	}

	runsAt := strings.Index(action, "runs:")
	if runsAt < 0 {
		t.Fatal("action.yml has no runs section")
	}
	runs := action[runsAt:] // step env block + run block: both are valid mapping targets
	// Action -> script: every declared input must be consumed somewhere in
	// the runs section — a dropped mapping is how the ci-upload retirement
	// went unnoticed. report-dir counts (consumed by its deprecation guard).
	for _, in := range inputs {
		if !strings.Contains(runs, "${{ inputs."+in+" }}") {
			t.Errorf("action input %q is declared but never consumed by the runs section — map it to a testo.sh env var or the DIR argument", in)
		}
	}

	// The runs section must invoke the script with its real shape:
	// positional mode word + positional results dir, no flag soup.
	for _, want := range []string{
		"scripts/testo.sh",   // the wrapped client
		"\"$mode\"",          // upload | watch rides the first positional
		"inputs.results-dir", // DIR rides the second positional
		"inputs.live",        // mode selection still keyed on live
		"'watch'",
		"'upload'",
	} {
		if !strings.Contains(runs, want) {
			t.Errorf("runs section does not contain %q — the testo.sh invocation/mode mapping changed shape", want)
		}
	}

	// Script -> action: everything testo.sh REQUIRES (the ${VAR:?set …}
	// expansions) must be provided by the action, so a renamed env var on
	// either side fails here instead of at 3am in someone's pipeline.
	requiredEnv := map[string]bool{}
	for _, m := range regexp.MustCompile(`\$\{([A-Z_]+):\?`).FindAllStringSubmatch(script, -1) {
		requiredEnv[m[1]] = true
	}
	if len(requiredEnv) == 0 {
		t.Fatal("parsed no required env vars from testo.sh — parser drift? script:\n" + script)
	}
	for name := range requiredEnv {
		if !strings.Contains(runs, name) {
			t.Errorf("testo.sh requires env %s but the action never sets it", name)
		}
	}
	// The optional env contract (set when the corresponding input is).
	for _, name := range []string{"TESTORAMA_API_KEY", "TITLE", "POLL"} {
		if !strings.Contains(runs, name) {
			t.Errorf("testo.sh optional env %s has no action mapping", name)
		}
	}
	// poll-ms is milliseconds; testo.sh's POLL is whole seconds — without
	// the division the default 1000ms becomes a 1000s poll interval.
	if !strings.Contains(runs, "/ 1000") {
		t.Error("runs section never divides poll-ms by 1000 — POLL is in seconds")
	}
}

// --- tests: watch under continuous writes -------------------------------------------

// Watch under continuous writes: a churn file changes every 120ms, so the
// change marker always sees "new" data — a result landing mid-churn must
// still be detected and uploaded live, and the quiet-debounce uploads
// keep landing while writes stream (the busy path must not starve).
// SIGTERM's final upload finishes the run. (The retired ci-upload.sh kept
// the run alive with server heartbeats; testo.sh has no heartbeat — its
// liveness story IS the steady stream of live uploads.)
func TestE2ECIUploadWatchDuringContinuousWrites(t *testing.T) {
	base := startE2EServer(t)
	dir := t.TempDir()
	cmd := exec.Command("bash", "../../scripts/testo.sh", "watch", dir)
	cmd.Env = append(os.Environ(),
		"TESTORAMA_API_URL="+base,
		"TESTORAMA_PROJECT=e2e-hb",
		"TESTORAMA_TESTRUN_REF=ci-hb#1",
		"POLL=1", "QUIET=1")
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
	waitOutput(t, &logs, "testo.sh: watching", 10*time.Second)

	// Continuous writes, then the result lands mid-churn.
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
	e2eWriteFixture(t, dir, "00-login-passed-result.json")

	// The result is detected and uploaded live despite the churn.
	e2eWaitTestRun(t, base, "e2e-hb", "ci-hb#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)
	// …and the busy path keeps making progress: churn alone re-triggers
	// another incremental upload — writes must not starve the loop.
	waitOutputCount(t, &logs, "incremental upload", 2, 15*time.Second)

	stop()
	_ = cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-exited:
		if !signalDeath(err) {
			t.Fatalf("script exit: want death by signal (SIGTERM → 143), got %v\noutput:\n%s", err, logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	if !strings.Contains(logs.String(), "final upload") {
		t.Fatalf("EXIT trap's final upload missing from output:\n%s", logs.String())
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
