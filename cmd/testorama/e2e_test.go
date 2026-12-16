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
	"github.com/burgdev/testorama/internal/testutil/cienv"
	"github.com/burgdev/testorama/internal/testutil/wait"
	"go/ast"
	"go/parser"
	"go/token"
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
	"slices"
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
	dir  string // the build's temp dir, recorded before the build: TestMain removes it on every exit path
	bin  string
	err  error
}

// testoramaBin builds the real binary once per test run. The directory is
// recorded in e2eBuild.dir BEFORE the build (law L5: a fixture that creates
// a directory records it before the first fallible step past its creation):
// a failed build used to return with bin empty and the package TestMain
// skipped the removal, so one testorama-e2e-bin-* directory stayed under
// TMPDIR per failed run (openspec add-test-strategy, design 6.2).
func testoramaBin(t *testing.T) string {
	t.Helper()
	e2eBuild.once.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-e2e-bin-")
		if err != nil {
			e2eBuild.err = err
			return
		}
		e2eBuild.dir = dir
		bin := filepath.Join(dir, "testorama")
		out, err := e2eCommand("go", "build", "-o", bin, ".").CombinedOutput()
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

// --- the one-wait helper (openspec add-test-strategy, design 6.1, ruling R10) --

// The cleanup bound's two factors, law L3's form (a bound is the quiet time
// measured for its fact, times the multiple that covers a loaded box).
const (
	e2eCleanupQuiet    = 40 * time.Millisecond
	e2eCleanupMultiple = 50
)

// e2eCleanupBound bounds the cleanup's return after it ends the process:
// what it proves is that a killed group is reaped and the one Wait returns,
// its copier goroutines with it (the pipe closes because every process of
// the group died).
//
// quiet box: 1.0 to 31.1 ms over 42 record lines, mean 5.2 ms (the
// package's whole -race run at a load of 1.7 to 2.9 on 20 cores,
// 2026-11-28; 1 ms polls, so each kill itself is under its reading; the
// server's teardown is the slow fact, a script's kill reads 1 to 2 ms).
// Declared at 40 ms, above the worst reading, times 50: 2 s, the bound
// the task names; the record lines' smallest margin on that box was 64x.
// Polled every millisecond so the record line's number is the kill's and
// not the poll's.
var e2eCleanupBound = wait.Bound{
	What:     "the killed group is reaped and the one Wait returns",
	Quiet:    e2eCleanupQuiet,
	Multiple: e2eCleanupMultiple,
	Every:    time.Millisecond,
}

// e2eWaitDelay is Cmd.WaitDelay for every command the harness starts: the
// bound on the one Wait's patience with a pipe still open after the exit
// (design 6.1). DEFENCE IN DEPTH, not the remedy: the group SIGKILL closes
// every pipe the group holds, so only a process OUTSIDE the group, one that
// called setsid, can hold one past the kill, and no run has reached this
// delay. Half the cleanup's bound (1 s), so a held pipe surfaces as the
// one Wait's own ErrWaitDelay on the site's channel, and not as the
// cleanup's bound failing. A non-wait bound: law L3's comment form.
const e2eWaitDelay = e2eCleanupQuiet * e2eCleanupMultiple / 2

// e2eProc is a process the e2e harness owns from Start to the end of its
// cleanup: THE ONE-WAIT SHAPE (design 6.1; law L2: a process is waited on
// once).
//
// THE REMEDY. Exactly one goroutine ever calls cmd.Wait(): the one that
// start starts. A site receives exited, that call's result, and the cleanup
// ends the process and then only OBSERVES the call's return (done) within
// e2eCleanupBound. The hazard this replaces, at seven cleanup closures and
// the server's (task 4.1) and at fourteen sites in six more files (task
// 4.1b): a cleanup beside the waiting goroutine that called Wait() again.
// Two concurrent calls race os/exec's internals (a DATA RACE under -race;
// the note serveRun carried from 2026-11-01: a DATA RACE plus a 20-minute
// package hang under -race); both wait on the child, one reaps it and the
// other reads ECHILD, and both then wait on the copier goroutine's ONE
// result: a RACE between the two callers, never a settled outcome. Both
// must enter that wait while its error channel is still non-nil; the
// copier's one send then goes to one of them and the other parks for good
// (the caller that loses the reap reads ECHILD at once and overwrites the
// process state with nil: the second data race); a late second caller
// returns at once. Seen in ten of ten runs by the lane (the 2026-11-28
// isolated-copy record), in five of ten by the review without the wait
// delay and in two of twelve with it, this helper's configuration. The
// 2026-11-28 dump is the one that reached the battery: the cleanup, eight
// minutes, the package taken down by its timeout.
//
// DEFENCE IN DEPTH, not the remedy (the dump showed neither): the command
// starts in its own process group and the cleanup ends the GROUP, so a
// child of the script holding the output pipe dies with it; and
// cmd.WaitDelay (e2eWaitDelay) bounds the one Wait's patience with a pipe
// still open after the exit.
type e2eProc struct {
	cmd *exec.Cmd
	// exited is the one Wait's result, for the site. Buffered by ONE, and
	// that is load-bearing: the send never blocks, so close(done) always
	// follows it, even when no site reads the result (startE2EServer's never
	// does); a closed done therefore implies the value is in exited.
	exited <-chan error
	// pgid is the group this helper created (the child is its leader); the
	// cleanup kills by it and nothing else. The cleanup is registered only
	// after pgid is set, so the group kill can never run with pgid zero (a
	// kill of group 0 is the caller's own group).
	pgid int
	// done is closed once the one Wait has RETURNED: os/exec's internals
	// are at rest.
	done chan struct{}
}

// e2eBaseEnv returns os.Environ() with every CI-provider variable scrubbed
// through internal/testutil/cienv (openspec fix-runner-exposed-tests). This is
// the sole os.Environ() call permitted in cmd/testorama tests (enforced by
// TestE2EChildEnvIsolationGuard).
func e2eBaseEnv() []string {
	return cienv.CleanEnviron(os.Environ())
}

// e2eCommand creates an *exec.Cmd pre-initialized with e2eBaseEnv() so no
// child process inherits ambient runner CI variables.
func e2eCommand(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...) //nolint:gosec // G204: the harness's own command: every caller passes this package's built binary, bash/testo.sh, or toolchain with harness-owned arguments (fix-lint-gosec, R-LG-6)
	cmd.Env = e2eBaseEnv()
	return cmd
}

// e2eCommandContext creates a context-bound *exec.Cmd pre-initialized with
// e2eBaseEnv().
func e2eCommandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: the harness's own context-bound command: toolchain/binary with harness-owned arguments (fix-lint-gosec, R-LG-6)
	cmd.Env = e2eBaseEnv()
	return cmd
}

// newE2EProc builds a command the harness will wait on once: in its own
// process group, with WaitDelay set and cmd.Env initialized to e2eBaseEnv().
// The site configures cmd (Env, Stdout, Stderr), calls start, and reads exited.
func newE2EProc(name string, arg ...string) *e2eProc {
	cmd := exec.Command(name, arg...) //nolint:gosec // G204: the harness's own command, every site passes the harness's own arguments (temp dirs, ports, URLs it started; this package's freshly built binary, bash, a script of this repo), never input
	cmd.Env = e2eBaseEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = e2eWaitDelay
	return &e2eProc{cmd: cmd}
}

// start starts the process, starts the ONE waiting goroutine, and registers
// the bounded cleanup.
func (p *e2eProc) start(t *testing.T) {
	t.Helper()
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	p.pgid = p.cmd.Process.Pid    // Setpgid: the child leads the new group, its pgid is its pid
	exited := make(chan error, 1) // buffered by one, load-bearing: the exited field's comment says why
	done := make(chan struct{})
	p.exited, p.done = exited, done
	go func() {
		exited <- p.cmd.Wait() // THE one Wait: this file's only call (TestE2ECleanupWaitsOnce)
		close(done)
	}()
	t.Cleanup(func() {
		select {
		case <-done:
			return // the process ended on the site's own path: nothing to end
		default:
		}
		// DEFENCE IN DEPTH: end the whole group by the pgid this helper created,
		// never the child alone (a sleep or curl of the script would survive it
		// and hold the pipe). Only a group not yet reaped is signalled: once the
		// one Wait returned, the pid is free and the kernel may hand it to
		// another process. A group already gone answers ESRCH: not an error.
		if err := syscall.Kill(-p.pgid, syscall.SIGKILL); err != nil && err != syscall.ESRCH {
			t.Logf("e2e cleanup: killing group %d: %v", p.pgid, err)
		}
		// THE REMEDY: only OBSERVE the one Wait, never a second call.
		wait.For(t, e2eCleanupBound, func() bool {
			select {
			case <-done:
				return true
			default:
				return false
			}
		})
	})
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

// deadPort is the number of a loopback port nothing listens on: the
// shared bind-and-close of freePort, once, through the one door the port
// law leaves open for it (TestE2ENoFreePortServerBoot below: a freePort
// reference sits only in freePort, here and the dead-retry test; a
// net.Listen* only in freePort and throttleTUSProxy). A test that dials an
// address nobody serves takes its port from here — never from a second
// inline listen-and-close twin.
func deadPort(t *testing.T) string {
	t.Helper()
	return strconv.Itoa(freePort(t))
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

// e2eHealthBound bounds the post-banner /api/v1/health verification.
// quiet box: 0.66–0.85 ms (max 0.85 ms across 5 quiet :0 boots, 2026-12-13,
// before-item2-oracle.log; rounded to 1 ms). 15000x holds the existing 15 s
// ceiling without widening it, covering saturated -race / CI runners where
// the accept loop schedules behind startup work.
var e2eHealthBound = wait.Bound{
	What:     "the e2e server answers /api/v1/health with status ok after its banner",
	Quiet:    time.Millisecond,
	Multiple: 15000,
}

// e2eHealthProbeTimeout caps a single /api/v1/health HTTP round-trip inside
// waitE2EHealth so a stalled handler cannot hang past e2eHealthBound's 15 s
// ceiling or block child-exit peeks. Measured quiet probe latency is 0.66–0.85 ms
// (before-item2-oracle.log); 2 s is ~2000x that reading while still allowing
// multiple exit peeks inside the 15 s ceiling.
const e2eHealthProbeTimeout = 2 * time.Second

// e2eHealthProbe performs one non-blocking child-exit peek followed by a
// context-bounded GET /api/v1/health check expecting HTTP 200 and JSON
// "status":"ok".
func e2eHealthProbe(ctx context.Context, base, authHeader string, exited <-chan error) (healthy bool, exitedErr error, childExited bool, probeErr error) {
	select {
	case err := <-exited:
		return false, err, true, nil
	default:
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/api/v1/health", nil)
	if err != nil {
		return false, nil, false, err
	}
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, nil, false, err
	}
	body, rerr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if rerr != nil {
		return false, nil, false, rerr
	}
	if resp.StatusCode != http.StatusOK {
		return false, nil, false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var env struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(body, &env); err != nil {
		return false, nil, false, err
	}
	if env.Status != "ok" {
		return false, nil, false, fmt.Errorf("unexpected health status %q", env.Status)
	}
	return true, nil, false, nil
}

// e2eHealthTick executes one bounded tick of waitE2EHealth: peeks exited,
// clamps the single-probe context deadline to min(remaining, probeCap), and
// calls e2eHealthProbe so a stalled handler neither outruns the total
// ceiling nor starves child-exit peeks.
func e2eHealthTick(deadline time.Time, probeCap time.Duration, base, authHeader string, exited <-chan error) (healthy bool, exitedErr error, childExited bool, probeErr error) {
	select {
	case err := <-exited:
		return false, err, true, nil
	default:
	}
	rem := time.Until(deadline)
	if rem <= 0 {
		return false, nil, false, context.DeadlineExceeded
	}
	capDur := probeCap
	if capDur <= 0 || rem < capDur {
		capDur = rem
	}
	probeCtx, cancel := context.WithTimeout(context.Background(), capDur)
	defer cancel()
	return e2eHealthProbe(probeCtx, base, authHeader, exited)
}

// waitE2EHealth verifies that the child server announced at base answers
// /api/v1/health with HTTP 200 and JSON {"status":"ok"}, bounding every
// single probe to min(remaining, e2eHealthProbeTimeout) so a stalled
// endpoint cannot hang past e2eHealthBound's 15 s ceiling or block
// child-exit peeks (fix-test-mechanics-batch-4 Item 2).
func waitE2EHealth(t *testing.T, base, authHeader string, logs *syncBuf, exited <-chan error) {
	t.Helper()
	deadline := time.Now().Add(e2eHealthBound.Limit())
	var lastProbeErr error
	var okDone bool
	t.Cleanup(func() {
		if !okDone && t.Failed() && lastProbeErr != nil {
			t.Logf("waitE2EHealth(%s) last probe error before ceiling: %v", base, lastProbeErr)
		}
	})
	wait.For(t, e2eHealthBound, func() bool {
		ok, err, dead, pErr := e2eHealthTick(deadline, e2eHealthProbeTimeout, base, authHeader, exited)
		if dead {
			logText := ""
			if logs != nil {
				logText = logs.String()
			}
			t.Fatalf("server exited while awaiting /api/v1/health on %s: %v\nlogs:\n%s", base, err, logText)
		}
		if ok {
			okDone = true
			return true
		}
		lastProbeErr = pErr
		return false
	})
}

func startE2EServer(t *testing.T) string {
	t.Helper()
	return startE2EServerAddr(t, "127.0.0.1:0")
}

// startE2EServerAddr boots the real server on addr ("127.0.0.1:0" for an
// atomic kernel-assigned port, or a fixed address for dead-to-live retry
// tests), reads the bound URL from the child's own startup banner BEFORE
// issuing any HTTP probe (so a stolen port fails on EADDRINUSE with zero
// requests sent to a foreign listener), then verifies /api/v1/health.
func startE2EServerAddr(t *testing.T, addr string) string {
	t.Helper()
	bin := testoramaBin(t)
	tmp := t.TempDir()
	p := newE2EProc(bin, "serve", "--addr", addr)
	p.cmd.Env = append(e2eBaseEnv(),
		"TESTORAMA_AUTH=none",
		"TESTORAMA_DB=sqlite://"+filepath.Join(tmp, "db.sqlite"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(tmp, "store"),
		// The disk-cap alarm is host-state-dependent (a 91%-full dev disk
		// would 503 /health and fail every e2e boot); these tests exercise
		// the CI lanes against scratch storage, not disk-cap policy.
		"TESTORAMA_DISK_CAP=1",
	)
	var logs syncBuf
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	// The server's cleanup is the helper's (design 6.1): the group is ended
	// and the one Wait observed.
	p.start(t)
	base := waitForServeBanner(t, &logs, p.exited)
	waitE2EHealth(t, base, "", &logs, p.exited)
	return base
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
	resp, err := http.Get(base + "/api/v1/projects/" + project + "/testruns?limit=50")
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
		resp, err := http.Get(base + "/api/v1/projects/" + project + "/testruns?limit=50")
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

// e2eMarkerBound bounds the wait for testo.sh's marker stamp after an
// upload's narration: what it proves is that the script's iteration ENDED
// (its `touch` of the change marker, a fork and an exec, follows the echo
// in the same command list). quiet box: 1 to 3 ms (coreutils touch);
// declared at 40 ms, the cleanup bound's quiet figure for the same fork,
// times 50: 2 s. Polled every millisecond.
var e2eMarkerBound = wait.Bound{
	What:     "testo.sh stamps its change marker after an upload's narration",
	Quiet:    e2eCleanupQuiet,
	Multiple: e2eCleanupMultiple,
	Every:    time.Millisecond,
}

// e2eWaitMarkerTouched waits for testo.sh watch's change marker to be
// stamped after `after` (task 3.8, the lost-update window) and returns the
// stamp it saw (e2eWriteFixtureNewerThan writes the next fixture strictly
// past it). The script
// stamps its marker with `touch` at the END of an upload's command list
// (`upload 1 && echo ... && touch "$MARKER"`), and its poll is `find
// -newer "$MARKER"`: a result written while an upload is in flight, after
// the zip and before the stamp, is OLDER than the marker, so the next poll
// never sees it and it waits for a later change or the final upload. The
// window is the product's (scripts/testo.sh: the stamp belongs before the
// zip; routed to its owner with the before run's log, where the run sat at
// one result for the whole 20 s wait under the rig). THIS test is about
// two batches streaming, so the second fixture is written only once the
// first iteration has ended: the narration waited for, then the stamp.
// The marker is the script's `mktemp` (no suffix) under the script's own
// TMPDIR; the upload's zip (`--suffix=.zip`) is the only other file there.
func e2eWaitMarkerTouched(t *testing.T, scriptTmp string, after time.Time) time.Time {
	t.Helper()
	marker := ""
	entries, err := os.ReadDir(scriptTmp)
	if err != nil {
		t.Fatalf("testo.sh's TMPDIR %s: %v", scriptTmp, err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".zip") {
			marker = filepath.Join(scriptTmp, e.Name())
		}
	}
	if marker == "" {
		t.Fatalf("testo.sh's change marker (its mktemp) not found under %s", scriptTmp)
	}
	var stamp time.Time
	wait.For(t, e2eMarkerBound, func() bool {
		st, serr := os.Stat(marker)
		if serr != nil || !st.ModTime().After(after) {
			return false
		}
		stamp = st.ModTime()
		return true
	})
	return stamp
}

// e2eWriteFixtureNewerThan writes one ingest fixture with its mtime set
// strictly past `stamp` (task 3.8, the fix round's same-tick hole). The
// script's poll is `find "$DIR" -type f -newer "$MARKER"`, and -newer is
// STRICT: a file whose mtime EQUALS the marker's is not seen. The kernel
// stamps both the script's `touch` and a new file from its coarse clock,
// one tick wide (measured here: 999 us, CONFIG_HZ=1000, lagging the fine
// clock by 0.2 to 1.2 ms), so a file written in the tick of the touch
// carries the marker's own mtime and is never seen: the second batch
// waits for a later change or the final upload. The marker wait returns
// within a millisecond of the stamp (its poll), and the fixture written
// at once lands in that tick or the next, a race with the tick. MEASURED:
// the mechanism alone (touch, poll every millisecond, write at once;
// 300 trials) reads EQUAL in 293 to 296. The review's mutant (a `sleep
// 0.7` before the script's `touch`, so that the marker wait WAITS instead
// of seeing a stamp long done) on this test as it was: red at the second
// batch's wait in 3 of 10 quiet runs plain and 4 of 10 under -race (the
// review saw 3 of 3), green with a 20 ms sleep after the marker wait:
// the hole is the equality, not the stamp. Quiet runs without the mutant
// hide it because waitOutput's 100 ms polls see the narration long after
// the touch. With the mtime set, 10 of 10 green either way. One second
// past the stamp, not a sleep: a sleep is a wall-clock wait (law L1), and
// the script's NEXT stamp (a poll sleep and the quiet sleep after this
// one) is later than this file, so no third upload reads it as new again.
// The directory's own stamp is not compared (the find is -type f).
func e2eWriteFixtureNewerThan(t *testing.T, dir, name string, stamp time.Time) {
	t.Helper()
	e2eWriteFixture(t, dir, name)
	newer := stamp.Add(time.Second)
	if err := os.Chtimes(filepath.Join(dir, name), newer, newer); err != nil {
		t.Fatal(err)
	}
}

// e2eWriteFixture copies one ingest testdata file into dir.
func e2eWriteFixture(t *testing.T, dir, name string) {
	t.Helper()
	src := filepath.Join("..", "..", "internal", "ingest", "testdata", "allure2", name)
	data, err := os.ReadFile(src) //nolint:gosec // G304: a committed fixture of the repository, internal/ingest/testdata/allure2, named by the caller (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil { //nolint:gosec // G703: the test's own path: that fixture copied into a child of the caller's temp dir (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
}

func e2eRun(t *testing.T, name string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	return e2eRunEnv(t, e2eBaseEnv(), name, args...)
}

func e2eRunEnv(t *testing.T, env []string, name string, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := exec.Command(name, args...) //nolint:gosec // G204: the harness's own command: e2eRun's callers pass this package's built binary with the harness's own arguments (temp dirs, ports, URLs it started), never input (fix-lint-gosec, R-LG-6)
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
	// The body travels as an argument, never as a capture: a goroutine
	// capturing the response hides it from bodyclose, whatever closes it.
	go func(body io.Reader) {
		sc := bufio.NewScanner(body)
		for sc.Scan() {
			if line := sc.Text(); strings.HasPrefix(line, "event: "+want) {
				seen <- line
				return
			}
		}
	}(resp.Body)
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
	stdout, stderr, err := e2eRunEnv(t, append(e2eBaseEnv(),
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
	// the script's own TMPDIR: its change marker lands here, where the test
	// can read its stamp (e2eWaitMarkerTouched); an inherited TMPDIR would
	// do, but two definitions of one variable in an environment disagree
	// between readers, so the inherited one is dropped
	scriptTmp := t.TempDir()
	baseEnv := e2eBaseEnv()
	env := make([]string, 0, len(baseEnv)+6)
	for _, kv := range baseEnv {
		if !strings.HasPrefix(kv, "TMPDIR=") {
			env = append(env, kv)
		}
	}
	p := newE2EProc("bash", "../../scripts/testo.sh", "watch", dir)
	p.cmd.Env = append(env, "TMPDIR="+scriptTmp,
		"TESTORAMA_API_URL="+base,
		"TESTORAMA_PROJECT=e2e-live",
		"TESTORAMA_TESTRUN_REF=ci-live#1",
		"POLL=1", "QUIET=1")
	var logs syncBuf
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	p.start(t)

	// The watching banner prints only after the change marker exists — a
	// fixture written before it would never count as "new" to the marker.
	waitOutput(t, &logs, "testo.sh: watching", 10*time.Second)
	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	// after the write and before any stamp: the first upload's stamp will be later
	firstWritten := time.Now()
	e2eWaitTestRun(t, base, "e2e-live", "ci-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)
	// The server's fact, then the script's iteration ended: its word for
	// the batch (law L1: the stable fact that the echo ran) and the marker
	// stamp that follows it (the lost-update window, e2eWaitMarkerTouched:
	// a second result written before the stamp would wait for a later
	// change). Only then the second batch.
	waitOutput(t, &logs, "testo.sh: incremental upload", 10*time.Second)
	stamp := e2eWaitMarkerTouched(t, scriptTmp, firstWritten)

	// strictly newer than the stamp (e2eWriteFixtureNewerThan: `find
	// -newer` is strict, and a file written in the touch's own tick carries
	// the marker's mtime and is never seen)
	e2eWriteFixtureNewerThan(t, dir, "01-checkout-failed-result.json", stamp)
	e2eWaitTestRun(t, base, "e2e-live", "ci-live#1",
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 2 },
		20*time.Second)
	// The second batch's narration too before the signal (the shape
	// TestE2ECIUploadWatchRetriesDeadServer states in full: a SIGTERM that
	// lands inside an upload runs the EXIT trap from the upload's own wait
	// and neither echo reaches the pipe; the after run of 2026-11-28 under
	// the rig read one incremental line and no final one). With both
	// narrations in, the signal lands in a poll sleep and the trap's upload
	// is the only one in flight.
	waitOutputCount(t, &logs, "testo.sh: incremental upload", 2, 10*time.Second)

	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-p.exited:
		// The kill is the contract test here: SIGTERM must be a death by signal
		// (the EXIT trap runs, but the process still reports the signal, 143).
		if !signalDeath(err) {
			t.Fatalf("script exit: want death by signal (SIGTERM → 143), got %v\noutput:\n%s", err, logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	// The two incremental narrations were waited for above; what the kill
	// must still show is the EXIT trap's own upload.
	if !strings.Contains(logs.String(), "testo.sh: final upload") {
		t.Fatalf("stdout must show the EXIT-trap final upload after SIGTERM:\n%s", logs.String())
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
	p := newE2EProc(bin, "watch",
		"--api-url", base, "--project", "e2e-agent", "--testrun-ref", "agent-live#1",
		"--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms",
		"--batch-wait", "800ms", "--heartbeat", "1s")
	var out bytes.Buffer
	p.cmd.Stdout = &out
	p.cmd.Stderr = &out
	p.start(t)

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

	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-p.exited:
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
	p := newE2EProc(bin, "watch", "--api-url", stall.URL, "--project", "e2e-sig",
		"--testrun-ref", ref, "--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms")
	p.cmd.Stdout, p.cmd.Stderr = out, out
	p.start(t)

	e2eWriteFixture(t, dir, "00-login-passed-result.json")
	<-inflight                                // the batch upload is genuinely in flight…
	_ = p.cmd.Process.Signal(syscall.SIGTERM) // …signal mid-request
	release()

	select {
	case err := <-p.exited:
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
	resp, err := http.Get(base + "/api/v1/projects/e2e-pub/properties")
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
	p := newE2EProc("bash", "../../scripts/testo.sh", "watch", dir)
	p.cmd.Env = append(e2eBaseEnv(),
		"TESTORAMA_API_URL="+deadURL,
		"TESTORAMA_PROJECT=e2e-retry",
		"TESTORAMA_TESTRUN_REF=ci-retry#1",
		"POLL=1", "QUIET=1")
	var logs syncBuf
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	p.start(t)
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
	// THE SERVER'S FACT, THEN THE SCRIPT'S OWN WORD FOR IT (law L1; the
	// before run under the rig, a load of 25: three refused connects and
	// neither upload line, while the run had gone live). The server commits
	// the batch before it answers curl, so this poll can see the run live
	// while the script is still inside its upload; a SIGTERM that lands
	// there runs the EXIT trap at once, from the upload's own wait (bash
	// runs an EXIT trap in the signal's context, the interrupted command
	// list never resumes), and the loop's echo never runs. The narration
	// is the stable fact that the iteration ENDED: waited for before the
	// signal, the signal lands in the next poll's sleep, and the trap's
	// own upload is the only one in flight.
	waitOutput(t, &logs, "testo.sh: incremental upload", 10*time.Second)

	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-p.exited:
		if !signalDeath(err) {
			t.Fatalf("script exit: want death by signal (SIGTERM → 143), got %v\noutput:\n%s", err, logs.String())
		}
	case <-time.After(30 * time.Second):
		t.Fatal("script did not exit within 30s of SIGTERM")
	}
	// The recovered batch is proven twice over by now: the server's state
	// above and the line waited for before the signal. What the kill must
	// still show is the EXIT trap's own upload, narrated after it returned.
	if !strings.Contains(logs.String(), "testo.sh: final upload") {
		t.Fatalf("output must show the EXIT trap's final upload after SIGTERM:\n%s", logs.String())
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
			stdout, stderr, err := e2eRunEnv(t, append(e2eBaseEnv(),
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
	p1 := newE2EProc(bin, "watch", "--api-url", failing.URL, "--project", "e2e-jr",
		"--testrun-ref", ref, "--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms")
	p1.cmd.Stdout, p1.cmd.Stderr = out1, out1
	p1.start(t)
	waitOutput(t, out1, `"event":"queue"`, 20*time.Second)
	_ = p1.cmd.Process.Kill() // the runner died abruptly; the journal persists
	// The body observes the helper's one Wait under a bound (task 4.1b, whose
	// widened oracle named this bare receive beside the tus kill). Law L3: 30 s
	// proves the killed run's one Wait returned, so the run is reaped and its
	// journal at rest before run 2 reads it. The kill's quiet time is 1 to
	// 2 ms (a kill's own reading among e2eCleanupBound's record lines), a
	// multiple of 15,000; the number is this file's other exit selects' (run 2
	// below), for uniformity, and not a time oracle: the kill cannot be
	// ignored, and a pipe held past the exit is the wait delay's to bound (1 s).
	select {
	case err := <-p1.exited:
		t.Logf("watch run 1 after the kill: %v", err)
	case <-time.After(30 * time.Second):
		t.Fatalf("watch run 1 did not return from the kill within 30s; output:\n%s", out1.String())
	}

	// Run 2: same ref, no new files — the journal must drain on eval ticks.
	out2 := &syncBuf{}
	p2 := newE2EProc(bin, "watch", "--api-url", base, "--project", "e2e-jr",
		"--testrun-ref", ref, "--results-dir", dir, "--format", "json",
		"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms")
	p2.cmd.Stdout, p2.cmd.Stderr = out2, out2
	p2.start(t)

	e2eWaitTestRun(t, base, "e2e-jr", ref,
		func(l e2eTestRunItem) bool { return l.Lifecycle == "live" && l.Counts.Total == 1 },
		20*time.Second)
	waitOutput(t, out2, `"source":"journal"`, 5*time.Second)

	_ = p2.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-p2.exited:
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
	if err := os.WriteFile(filepath.Join(dir, "executor.json"), []byte(exec), 0o600); err != nil {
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
	resp, err := http.Get(base + "/api/v1/projects/e2e-merge/properties")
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
	p := newE2EProc("bash", "../../scripts/testo.sh", "watch", dir)
	p.cmd.Env = append(e2eBaseEnv(),
		"TESTORAMA_API_URL="+base,
		"TESTORAMA_PROJECT=e2e-hb",
		"TESTORAMA_TESTRUN_REF=ci-hb#1",
		"POLL=1", "QUIET=1")
	var logs syncBuf
	p.cmd.Stdout = &logs
	p.cmd.Stderr = &logs
	p.start(t)
	waitOutput(t, &logs, "testo.sh: watching", 10*time.Second)

	// Continuous writes, then the result lands mid-churn.
	stopCh := make(chan struct{})
	var stopOnce sync.Once
	stop := func() { stopOnce.Do(func() { close(stopCh) }) }
	defer stop()
	go func() {
		f, err := os.OpenFile(filepath.Join(dir, "churn-progress.txt"), //nolint:gosec // G304: the test's own path, a child of t.TempDir() (fix-lint-gosec, R-LG-4)
			os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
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
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-p.exited:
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
	for _, kv := range e2eBaseEnv() {
		if strings.HasPrefix(kv, "TESTORAMA_AUTH=") || strings.HasPrefix(kv, "TESTORAMA_ADDR=") ||
			strings.HasPrefix(kv, "TESTORAMA_AUTH_INSECURE_BIND=") {
			continue // scrub: the case under test owns these knobs
		}
		base = append(base, kv)
	}
	p := newE2EProc(bin, append([]string{"serve"}, args...)...)
	p.cmd.Env = append(base,
		"TESTORAMA_DB=sqlite://"+filepath.Join(tmp, "db.sqlite"),
		"TESTORAMA_STORAGE=fs://"+filepath.Join(tmp, "store"),
		"TESTORAMA_DISK_CAP=1")
	for k, v := range env {
		p.cmd.Env = append(p.cmd.Env, k+"="+v)
	}
	out := &syncBuf{}
	p.cmd.Stdout, p.cmd.Stderr = out, out
	p.start(t) // the one-wait shape this helper is: the site reads p.exited
	return out, p.exited
}

// serveBannerURL extracts the FULL bound URL from serve's non-TTY boot
// banner ("testorama: serving on http://127.0.0.1:PORT (db=… …)\n") —
// empty while no complete newline-terminated banner line has landed yet.
// Only complete '\n'-terminated lines anchored at line start on
// "testorama: serving on " are accepted, so partial pipe reads never yield
// a truncated URL and earlier log lines mentioning "serving on " are
// ignored. When multiple complete banner lines exist, the LAST wins
// (a normal single boot emits the banner once; if an earlier notice ever
// appeared, the latest live announcement wins).
func serveBannerURL(out string) string {
	const prefix = "testorama: serving on "
	nl := strings.LastIndexByte(out, '\n')
	if nl < 0 {
		return ""
	}
	found := ""
	for _, rawLine := range strings.Split(out[:nl], "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		rest, ok := strings.CutPrefix(line, prefix)
		if !ok {
			continue
		}
		tok := rest
		if sp := strings.IndexByte(tok, ' '); sp >= 0 {
			tok = tok[:sp]
		}
		tok = strings.TrimSpace(tok)
		if strings.HasPrefix(tok, "http://") || strings.HasPrefix(tok, "https://") {
			found = tok
		}
	}
	return found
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
	resp, err := http.Get(base + "/api/v1/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("health on the banner URL: %v %v", err, resp)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	// auth-free by default on loopback: an anonymous list call passes.
	resp2, err := http.Get(base + "/api/v1/projects")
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
	_ = base // bound (wildcard) URL proven by the banner; loopback probe below is enough
	resp, err := http.Get("http://127.0.0.1:" + portOfURL(base) + "/api/v1/health")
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

// --- the one-wait shape: its oracles (design 6.1; law L4) ------------------------

// e2eOneWaitFiles is the LIST of files the one-wait shape's static oracle
// reads: every file of this package that starts a process through e2eProc,
// named relative to the package. A list and not one constant, because the
// oracle's scope widened by task 4.1b (tasks.md 4.1b; design 6.1): that task
// converted the fourteen sites beyond the fixture to the helper (sixteen
// Wait() calls and the blocking receives beside them: the double-wait
// hazard, the unbounded observes, the server's single unbounded waits, a
// kill in a body, a kill then Process.Wait() through pipes), and each of
// the six files joined WITH its conversion, never before: at their HEAD's
// shape each named its own lines.
var e2eOneWaitFiles = []string{
	"e2e_test.go",
	"testo_e2e_test.go",
	"tus_e2e_test.go",
	"autodiscovery_e2e_test.go",
	"configfile_e2e_test.go",
	"upload_url_e2e_test.go",
	"mcp_e2e_test.go",
}

// ORACLE (law L4) of the one-wait shape, over every file in
// e2eOneWaitFiles. Structural, because the remedy is structural: one
// goroutine calls cmd.Wait(), and a cleanup only observes its return under a
// bound. Three facts, each failed naming its line:
//
//   - THE ONE WAIT (law L2): every zero-argument call of a method named Wait
//     stands inside e2eProc.start, which holds exactly one.
//   - THE BOUND (law L3): e2eProc.start holds exactly one wait.For call whose
//     bound is e2eCleanupBound, and its condition is what observes done.
//     Without that call the cleanup still ends the process and the package
//     stays green; only the linter notices the unused bound.
//   - NO PARKING RECEIVE (law L2): a channel NAMED done or exited is received
//     from inside a closure passed to t.Cleanup only as a case of a select
//     with a default, a peek that never parks. A bare <-done, a select without
//     a default or a range over it parks the cleanup for the package's whole
//     timeout; under the bound the same wait is the bound's own two-second
//     message. The rule binds by NAME (task 4.1b widened it from done alone
//     to both names): any local or field so named takes it, the helper's own
//     or a site's, and it does not know which channel is the helper's. In a
//     test body the same receive is bounded by the clock or named: a case of
//     a select with a timer case (time.After, time.Tick, a timer's .C) is
//     allowed, and a
//     bare receive or a timer-less select parks the test until the package's
//     timeout just the same, so it is named with the cleanup's. A closure
//     seen is one passed DIRECTLY to a Cleanup call; one routed through a
//     variable or a named function is not.
//
// THE NAMED MUTANTS, each recorded in the change from an isolated copy of
// the tree: a second Wait() beside the waiting goroutine (HEAD's shape at
// the seven closures) fails the first naming the line, and run against
// HEAD's file, where no helper exists, it names all sixteen; the cleanup's
// bounded wait replaced by a bare <-done fails the second and the third,
// the third naming the receive's line. Task 4.1b's: run against the six
// files at HEAD's shape (bdc7d816) the oracle names the eighteen lines of
// its inventory, the tus cleanup's bare receive beside them, and in this
// file the bare receive after the kill in TestE2EWatchJournalRestart (the
// class (d) shape, in the fixture since 2026-11-01; converted with the tus
// one); a Wait() planted at any converted site is named; the tus cleanup's
// old shape planted after its conversion, a kill and then a bare receive
// from exited, is named. The dynamic red of the first is the isolated
// copy's scratch test: the concurrent second Wait() is a race between the
// two callers, seen in ten of ten runs by the lane, in five of ten by the
// review without the wait delay and in two of twelve with it.
func TestE2ECleanupWaitsOnce(t *testing.T) {
	fset := token.NewFileSet()
	var files []*ast.File
	var helper *ast.BlockStmt
	helperAt := ""
	// cleanupLits[f] holds every function literal passed DIRECTLY to a Cleanup
	// call in f: a receive inside one is a cleanup's, wherever the closure was
	// registered (a helper's, a nested closure's).
	cleanupLits := map[*ast.File][]*ast.FuncLit{}
	for _, name := range e2eOneWaitFiles {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil && fn.Name.Name == "start" {
				helper, helperAt = fn.Body, name
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Cleanup" {
				if lit, ok := call.Args[0].(*ast.FuncLit); ok {
					cleanupLits[f] = append(cleanupLits[f], lit)
				}
			}
			return true
		})
	}
	if helper == nil {
		helperAt = strings.Join(e2eOneWaitFiles, ", ")
		t.Errorf("%s: e2eProc.start not found: the one-wait helper moved or was renamed, and every Wait() below is unowned", helperAt)
	}
	owned := func(pos token.Pos) bool {
		return helper != nil && pos >= helper.Lbrace && pos <= helper.Rbrace
	}
	// inCleanup reports whether pos sits inside a closure passed to t.Cleanup.
	inCleanup := func(f *ast.File, pos token.Pos) bool {
		for _, lit := range cleanupLits[f] {
			if pos >= lit.Pos() && pos <= lit.End() {
				return true
			}
		}
		return false
	}
	// isExitChannel reports whether e is a channel NAMED done or exited. THE
	// RULE BINDS BY NAME: any local or field so named takes it, the helper's
	// own or a site's; it does not know which channel is the helper's.
	isExitChannel := func(e ast.Expr) bool {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name == "done" || x.Name == "exited"
		case *ast.SelectorExpr:
			return x.Sel.Name == "done" || x.Sel.Name == "exited"
		}
		return false
	}
	// receivesExit reports whether n receives from such a channel: a <-done,
	// or a range over the channel (a receive until it closes).
	receivesExit := func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.UnaryExpr:
			return x.Op == token.ARROW && isExitChannel(x.X)
		case *ast.RangeStmt:
			return isExitChannel(x.X)
		}
		return false
	}
	// receiveIn returns the first receive from done or exited inside n, or
	// nil. A select case's communication is a STATEMENT that wraps the receive
	// (an ExprStmt for a bare receive, an AssignStmt for a valued one), so the
	// receive is looked for inside it.
	receiveIn := func(n ast.Node) ast.Node {
		var found ast.Node
		ast.Inspect(n, func(m ast.Node) bool {
			if receivesExit(m) {
				found = m
			}
			return found == nil
		})
		return found
	}
	// receiveOf returns the channel a select case's communication receives
	// from, or nil (a send, or no receive): looked for inside the statement
	// that wraps it, as receiveIn does.
	receiveOf := func(comm ast.Stmt) ast.Expr {
		if comm == nil {
			return nil
		}
		var ch ast.Expr
		ast.Inspect(comm, func(m ast.Node) bool {
			if u, ok := m.(*ast.UnaryExpr); ok && u.Op == token.ARROW {
				ch = u.X
			}
			return ch == nil
		})
		return ch
	}
	// isTimer reports whether e is a timer's channel: time.After or time.Tick
	// called, or a timer's channel field (<expr>.C). A case that receives from
	// one is the clock bounding its select (law L2).
	isTimer := func(e ast.Expr) bool {
		switch x := e.(type) {
		case *ast.CallExpr:
			if sel, ok := x.Fun.(*ast.SelectorExpr); ok {
				if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "time" {
					switch sel.Sel.Name {
					case "After", "Tick":
						return true
					}
				}
			}
		case *ast.SelectorExpr:
			return x.Sel.Name == "C"
		}
		return false
	}
	// boundedByCleanup reports whether call is wait.For(t, e2eCleanupBound, cond).
	boundedByCleanup := func(call *ast.CallExpr) bool {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "For" || len(call.Args) != 3 {
			return false
		}
		fn, fnOK := sel.X.(*ast.Ident)
		bound, boundOK := call.Args[1].(*ast.Ident)
		return fnOK && fn.Name == "wait" && boundOK && bound.Name == "e2eCleanupBound"
	}
	// How one receive from done or exited is met in a select: a peek never
	// parks; a timed case is bounded by the clock, allowed outside a cleanup
	// only; one unmet can park, and is named where it sits.
	const (
		unmet = iota
		peek
		timed
	)
	var outside, blind, parkInCleanup, parkElsewhere []string
	inside, bounded, peeks, timedCases := 0, 0, 0, 0
	for _, f := range files {
		file := fset.Position(f.Pos()).Filename
		met := map[token.Pos]int{}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectStmt:
				// Visited before its cases: a select WITH a default never parks, so
				// each receive case in it is a peek; one WITHOUT a default and WITH a
				// timer case is bounded by the clock in a body, and in a cleanup only
				// the peek is allowed (the wait.For under e2eCleanupBound does a
				// cleanup's waiting).
				hasDefault, hasTimer := false, false
				var exitCases []ast.Node
				for _, c := range x.Body.List {
					comm, ok := c.(*ast.CommClause)
					if !ok {
						continue
					}
					if comm.Comm == nil {
						hasDefault = true
						continue
					}
					if isTimer(receiveOf(comm.Comm)) {
						hasTimer = true
					}
					if r := receiveIn(comm.Comm); r != nil {
						exitCases = append(exitCases, r)
					}
				}
				for _, r := range exitCases {
					switch {
					case hasDefault:
						met[r.Pos()] = peek
					case hasTimer && !inCleanup(f, r.Pos()):
						met[r.Pos()] = timed
					}
				}
			case *ast.CallExpr:
				if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Wait" && len(x.Args) == 0 {
					if owned(sel.Pos()) {
						inside++
					} else {
						outside = append(outside, fmt.Sprintf("%s:%d", file, fset.Position(sel.Pos()).Line))
					}
				}
				if owned(x.Pos()) && boundedByCleanup(x) {
					bounded++
					if receiveIn(x.Args[2]) == nil {
						blind = append(blind, fmt.Sprintf("%s:%d", file, fset.Position(x.Pos()).Line))
					}
				}
			case *ast.ExprStmt, *ast.UnaryExpr:
				// A receive statement is one receive with its wrapped expression:
				// counted here, and its subtree is not walked again.
				if receivesExit(n) {
					switch {
					case met[n.Pos()] == peek:
						peeks++
					case met[n.Pos()] == timed:
						timedCases++
					case inCleanup(f, n.Pos()):
						parkInCleanup = append(parkInCleanup, fmt.Sprintf("%s:%d", file, fset.Position(n.Pos()).Line))
					default:
						parkElsewhere = append(parkElsewhere, fmt.Sprintf("%s:%d", file, fset.Position(n.Pos()).Line))
					}
					return false
				}
			case *ast.RangeStmt:
				// A range is no select case, so it is never a peek.
				if receivesExit(n) {
					at := fmt.Sprintf("%s:%d", file, fset.Position(n.Pos()).Line)
					if inCleanup(f, n.Pos()) {
						parkInCleanup = append(parkInCleanup, at)
					} else {
						parkElsewhere = append(parkElsewhere, at)
					}
				}
			}
			return true
		})
	}
	for _, at := range outside {
		t.Errorf("%s: a Wait() outside e2eProc.start (law L2: a process is waited on once; a cleanup OBSERVES the helper's one Wait, it never calls its own)", at)
	}
	for _, at := range blind {
		t.Errorf("%s: the wait.For bounded by e2eCleanupBound observes nothing of done in its condition (it would return at once and leave the one Wait in flight)", at)
	}
	for _, at := range parkInCleanup {
		t.Errorf("%s: a receive from done or exited inside a closure passed to t.Cleanup that can park (law L2: the clock only bounds how long the one Wait's return is awaited; receive from it there only as a case of a select with a default, and let the wait.For under e2eCleanupBound do the waiting)", at)
	}
	for _, at := range parkElsewhere {
		t.Errorf("%s: a receive from done or exited outside a cleanup that can park (law L2: the clock only bounds how long the exit is awaited; receive from it as a case of a select with a timer case, as the other bodies do, or as a case of a select with a default)", at)
	}
	if inside != 1 {
		t.Errorf("%s: e2eProc.start holds %d Wait() calls, want exactly one", helperAt, inside)
	}
	if bounded != 1 {
		t.Errorf("%s: e2eProc.start holds %d wait.For call(s) bounded by e2eCleanupBound, want exactly one (law L3: the cleanup's wait states its bound; without it the cleanup parks until the package's timeout)", helperAt, bounded)
	}
	t.Logf("%s: %d Wait() call(s) outside e2eProc.start and %d inside; %d wait.For call(s) bounded by e2eCleanupBound inside it, %d of them blind to done; %d receive(s) from done or exited: %d peeks, %d bounded by a timer case, %d parking in cleanups, %d parking elsewhere (want 0, 1; 1, 0; 0, 0, 0)",
		strings.Join(e2eOneWaitFiles, ", "), len(outside), inside, bounded, len(blind), peeks+timedCases+len(parkInCleanup)+len(parkElsewhere), peeks, timedCases, len(parkInCleanup), len(parkElsewhere))
}

// procState names a pid's state as /proc/<pid>/stat shows it: "gone" when
// the pid is, "zombie" (Z) or "dead" (X) once it has exited and only its
// reap is pending, else "live" with the letter itself (R, S, D, ...).
func procState(pid int) string {
	data, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return "gone"
	}
	s := string(data)
	// The comm field may hold spaces and parentheses: the state is the
	// letter after the LAST closing one.
	i := strings.LastIndexByte(s, ')')
	if i < 0 || i+2 >= len(s) {
		return "unreadable: " + s
	}
	switch s[i+2] {
	case 'Z':
		return "zombie"
	case 'X':
		return "dead"
	}
	return "live (" + s[i+2:i+3] + ")"
}

// procLive reports whether pid is a live process (neither gone, a zombie
// nor dead), with the state procState named for the log.
func procLive(pid int) (live bool, state string) {
	state = procState(pid)
	switch state {
	case "gone", "zombie", "dead":
		return false, state
	}
	return true, state
}

// ORACLE (law L4), the DEFENCE IN DEPTH of the one-wait helper (design
// 6.1): a script that ignores the terminate signal and leaves a sleep
// holding its output pipe; the cleanup returns within e2eCleanupBound and
// no live process of the group remains. The sleep inherits the pipe, so
// without the group kill the one Wait would sit on the copier's pending
// read: the group ends, the pipe closes, the Wait returns. The test
// records the sleep's pid from the script's own line, proves it alive and
// in the group the helper created, shows the group living through a
// SIGTERM, and ends with both alive. The helper's cleanup then ends the
// group, and this test's check, registered BEFORE the helper's cleanup so
// it runs AFTER it (cleanups are last in, first out), finds both pids gone.
// The bound's record line (wait.For, in the cleanup) is the measured time:
// it is where e2eCleanupBound's quiet time was measured. Processes are
// signalled only by the pids recorded here, and only while in the group
// the helper created.
func TestE2ECleanupEndsTheGroupHoldingThePipe(t *testing.T) {
	const script = `trap 'echo "e2e-holder: term ignored"' TERM
( trap '' TERM; exec sleep 300 ) &
echo "e2e-holder: sleep $!"
while true; do wait; done
`
	var (
		p        *e2eProc
		sleepPID int // recorded from the script's own line
	)
	t.Cleanup(func() {
		if sleepPID == 0 {
			return // the script never announced its sleep: the test failed above; nothing to check
		}
		for _, pid := range []int{p.cmd.Process.Pid, sleepPID} {
			live, state := procLive(pid)
			if !live {
				t.Logf("pid %d of group %d: %s", pid, p.pgid, state)
				continue
			}
			if pgid, _ := syscall.Getpgid(pid); pgid == p.pgid {
				_ = syscall.Kill(pid, syscall.SIGKILL) // the test's own leftover, by its recorded pid, in its own group
			}
			t.Errorf("pid %d (%s) of group %d survived the cleanup", pid, state, p.pgid)
		}
	})
	p = newE2EProc("bash", "-c", script)
	var out syncBuf
	p.cmd.Stdout, p.cmd.Stderr = &out, &out
	p.start(t)
	waitOutput(t, &out, "e2e-holder: sleep ", 10*time.Second)
	m := regexp.MustCompile(`e2e-holder: sleep (\d+)`).FindStringSubmatch(out.String())
	if m == nil {
		t.Fatalf("no sleep pid in the script's line:\n%s", out.String())
	}
	sleepPID, _ = strconv.Atoi(m[1])
	if pgid, err := syscall.Getpgid(sleepPID); err != nil || pgid != p.pgid {
		t.Fatalf("the sleep %d must be in the group %d the helper created (pgid %d, %v)", sleepPID, p.pgid, pgid, err)
	}
	if live, state := procLive(sleepPID); !live {
		t.Fatalf("the sleep %d must be alive: %s", sleepPID, state)
	}
	// The script keeps its word: the group takes a SIGTERM and both live on.
	_ = syscall.Kill(-p.pgid, syscall.SIGTERM)
	waitOutput(t, &out, "e2e-holder: term ignored", 10*time.Second)
	live, state := procLive(sleepPID)
	if !live {
		t.Fatalf("the sleep %d must ignore the terminate signal: %s", sleepPID, state)
	}
	t.Logf("recorded: the script %d leads group %d; the sleep %d holds the pipe and lived through the group's SIGTERM (%s)",
		p.cmd.Process.Pid, p.pgid, sleepPID, state)
	// The test ends with both alive: the helper's cleanup ends the group and
	// observes the one Wait within e2eCleanupBound.
}

// TestWaitE2EHealthRejectsNonHealth200AndFastFailsOnExit pins the defence-in-depth
// guarantees of e2eHealthProbe / waitE2EHealth (fix-test-mechanics-batch-4 Item 2):
// a 200 OK {"data":{}} stub is rejected (never mistaken for Testorama health),
// an exited child is detected immediately, and a 200 {"status":"ok"} envelope passes.
func TestWaitE2EHealthRejectsNonHealth200AndFastFailsOnExit(t *testing.T) {
	fakeStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"data":{}}`)
	}))
	defer fakeStub.Close()

	live := make(chan error, 1)
	ctx, cancel := context.WithTimeout(t.Context(), e2eHealthProbeTimeout)
	defer cancel()
	if ok, _, dead, _ := e2eHealthProbe(ctx, fakeStub.URL, "", live); ok || dead {
		t.Fatalf("200 {\"data\":{}} stub must be rejected as unhealthy, got ok=%v dead=%v", ok, dead)
	}

	deadCh := make(chan error, 1)
	deadCh <- errors.New("exit status 1: address already in use")
	if ok, err, dead, _ := e2eHealthProbe(ctx, fakeStub.URL, "", deadCh); ok || !dead || err == nil {
		t.Fatalf("exited child must fast-fail immediately, got ok=%v dead=%v err=%v", ok, dead, err)
	}

	goodStub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"status":"ok"}`)
	}))
	defer goodStub.Close()

	waitE2EHealth(t, goodStub.URL, "", nil, live)
}

// TestWaitE2EHealthStalledEndpointBounded pins that a stalled /api/v1/health
// handler cannot hang e2eHealthProbe or e2eHealthTick past either the per-probe
// cap or the remaining total ceiling, and still lets child-exit peeks fire
// between probes (code review Defect 2).
func TestWaitE2EHealthStalledEndpointBounded(t *testing.T) {
	release := make(chan struct{})
	stalled := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		stalled.Close()
	})

	// 1. Single probe honours its context deadline (never hangs on a stalled handler).
	live := make(chan error, 1)
	pStart := time.Now()
	pCtx, pCancel := context.WithTimeout(t.Context(), 120*time.Millisecond)
	ok, _, dead, pErr := e2eHealthProbe(pCtx, stalled.URL, "", live)
	pCancel()
	pElapsed := time.Since(pStart)
	if ok || dead || !errors.Is(pErr, context.DeadlineExceeded) {
		t.Fatalf("stalled single probe: got ok=%v dead=%v err=%v, want context.DeadlineExceeded", ok, dead, pErr)
	}
	if pElapsed > 2*time.Second {
		t.Fatalf("stalled single probe took %v, exceeded bound", pElapsed)
	}

	// 2. Remaining ceiling clamps a larger per-probe cap (rem < probeCap).
	rStart := time.Now()
	rok, _, rdead, rErr := e2eHealthTick(time.Now().Add(150*time.Millisecond), e2eHealthProbeTimeout, stalled.URL, "", live)
	rElapsed := time.Since(rStart)
	if rok || rdead || !errors.Is(rErr, context.DeadlineExceeded) {
		t.Fatalf("remaining-clamped tick: got ok=%v dead=%v err=%v, want context.DeadlineExceeded", rok, rdead, rErr)
	}
	if rElapsed >= e2eHealthProbeTimeout {
		t.Fatalf("remaining-clamped tick took %v (>= probeCap %v): remaining ceiling was ignored", rElapsed, e2eHealthProbeTimeout)
	}

	// 3. Per-probe cap bounds a stalled tick inside a longer ceiling and lets
	// the next tick immediately observe a child exit.
	cStart := time.Now()
	cok, _, cdead, cErr := e2eHealthTick(time.Now().Add(5*time.Second), 100*time.Millisecond, stalled.URL, "", live)
	cElapsed := time.Since(cStart)
	if cok || cdead || !errors.Is(cErr, context.DeadlineExceeded) {
		t.Fatalf("probe-capped tick: got ok=%v dead=%v err=%v, want context.DeadlineExceeded", cok, cdead, cErr)
	}
	if cElapsed > 2*time.Second {
		t.Fatalf("probe-capped tick took %v, exceeded per-probe cap", cElapsed)
	}
	live <- errors.New("exit status 1: child died during stall")
	dok, dErr, ddead, _ := e2eHealthTick(time.Now().Add(5*time.Second), 100*time.Millisecond, stalled.URL, "", live)
	if dok || !ddead || dErr == nil {
		t.Fatalf("post-stall exit peek: got ok=%v dead=%v err=%v, want childExited=true", dok, ddead, dErr)
	}
}

// TestServeBannerURLParsing pins line-oriented, prefix-anchored parsing of
// serveBannerURL (code review Defect 3): partial reads return "", earlier
// unanchored log lines are ignored, LAST complete banner wins, and valid
// http/https banners extract cleanly.
func TestServeBannerURLParsing(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want string
	}{
		{
			name: "partial truncated line without newline returns empty",
			out:  "testorama: serving on http://127.0.0.1:42",
			want: "",
		},
		{
			name: "earlier unanchored log line with serving on is ignored",
			out: "level=INFO msg=\"not serving on old-addr\"\n" +
				"testorama: serving on http://127.0.0.1:42123 (db=sqlite storage=fs auth=none)\n",
			want: "http://127.0.0.1:42123",
		},
		{
			name: "unanchored log line alone returns empty",
			out:  "level=INFO msg=\"not serving on http://127.0.0.1:9999\"\n",
			want: "",
		},
		{
			name: "multiple complete banner lines pick the LAST complete one",
			out: "testorama: serving on http://127.0.0.1:11111 (db=sqlite storage=fs auth=none)\n" +
				"testorama: serving on http://127.0.0.1:22222 (db=sqlite storage=fs auth=none)\n" +
				"testorama: serving on http://127.0.0.1:33", // trailing incomplete line ignored
			want: "http://127.0.0.1:22222",
		},
		{
			name: "happy path https banner with CRLF",
			out:  "testorama: serving on https://127.0.0.1:8443 (db=sqlite storage=fs auth=keys)\r\n",
			want: "https://127.0.0.1:8443",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := serveBannerURL(tc.out); got != tc.want {
				t.Fatalf("serveBannerURL(%q) = %q, want %q", tc.out, got, tc.want)
			}
		})
	}
}

// TestE2ENoFreePortServerBoot enforces statically across every
// cmd/testorama/*_test.go file (fix-test-mechanics-batch-4 Item 2) that:
//
//  1. Every *ast.Ident reference to freePort (both direct calls and value
//     aliases) sits ONLY in func freePort itself (its declaration), in
//     func deadPort (the shared dead-port helper — one reference) and
//     TestE2ECIUploadWatchRetriesDeadServer (exact floor = 1 reference
//     outside func freePort);
//  2. Every import-resolved net.Listen / net.ListenConfig / net.ListenTCP /
//     net.ListenPacket use sits ONLY in freePort (floor = 1) and
//     throttleTUSProxy (floor = 1) — deadPort adds none: it goes through
//     freePort.
//
// Static reach (honest boundary): scans cmd/testorama/*_test.go only; it does
// not trace helper functions imported from external packages.
func TestE2ENoFreePortServerBoot(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read cmd/testorama dir: %v", err)
	}
	var testFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), "_test.go") {
			testFiles = append(testFiles, e.Name())
		}
	}
	slices.Sort(testFiles)
	if len(testFiles) == 0 {
		t.Fatal("guard walked 0 *_test.go files under cmd/testorama; refusing to pass")
	}

	const freePortName = "freePort"
	const allowedDeadRetry = "TestE2ECIUploadWatchRetriesDeadServer"
	const allowedProxy = "throttleTUSProxy"
	const allowedDeadPort = "deadPort"

	freePortRefsInDeadRetry := 0
	freePortRefsInDeadPort := 0
	netListenInFreePort := 0
	netListenInProxy := 0

	fset := token.NewFileSet()
	for _, name := range testFiles {
		f, perr := parser.ParseFile(fset, name, nil, 0)
		if perr != nil {
			t.Fatalf("parse %s: %v", name, perr)
		}
		importPathByAlias := map[string]string{}
		for _, imp := range f.Imports {
			p, uerr := strconv.Unquote(imp.Path.Value)
			if uerr != nil {
				continue
			}
			alias := p
			if i := strings.LastIndex(p, "/"); i >= 0 {
				alias = p[i+1:]
			}
			if imp.Name != nil {
				alias = imp.Name.Name
			}
			importPathByAlias[alias] = p
		}

		for _, decl := range f.Decls {
			enclosing := "<top-level>"
			var walkNode ast.Node = decl
			if fd, ok := decl.(*ast.FuncDecl); ok {
				enclosing = fd.Name.Name
				if fd.Body != nil {
					walkNode = fd.Body
				} else {
					continue
				}
			}
			ast.Inspect(walkNode, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.Ident:
					if x.Name == freePortName {
						if enclosing == allowedDeadRetry {
							freePortRefsInDeadRetry++
						} else if enclosing == allowedDeadPort {
							freePortRefsInDeadPort++
						} else if enclosing != freePortName {
							t.Errorf("%s:%d (%s): forbidden %s reference (server boots must bind 127.0.0.1:0 + waitForServeBanner, never bind-and-close)",
								name, fset.Position(x.Pos()).Line, enclosing, freePortName)
						}
					}
				case *ast.SelectorExpr:
					pkgIdent, ok := x.X.(*ast.Ident)
					if !ok || importPathByAlias[pkgIdent.Name] != "net" {
						return true
					}
					switch x.Sel.Name {
					case "Listen", "ListenConfig", "ListenTCP", "ListenPacket":
						switch enclosing {
						case freePortName:
							netListenInFreePort++
						case allowedProxy:
							netListenInProxy++
						default:
							t.Errorf("%s:%d (%s): forbidden net.%s use (inline bind-and-close twin outside %s/%s)",
								name, fset.Position(x.Pos()).Line, enclosing, x.Sel.Name, freePortName, allowedProxy)
						}
					}
				}
				return true
			})
		}
	}

	if freePortRefsInDeadRetry != 1 {
		t.Errorf("%s references in %s = %d, want exact floor 1", freePortName, allowedDeadRetry, freePortRefsInDeadRetry)
	}
	if freePortRefsInDeadPort != 1 {
		t.Errorf("%s references in %s = %d, want exact floor 1 (the shared dead-port helper goes through freePort, never its own net.Listen)", freePortName, allowedDeadPort, freePortRefsInDeadPort)
	}
	if netListenInFreePort != 1 {
		t.Errorf("net.Listen* uses in %s = %d, want exact floor 1", freePortName, netListenInFreePort)
	}
	if netListenInProxy != 1 {
		t.Errorf("net.Listen* uses in %s = %d, want exact floor 1", allowedProxy, netListenInProxy)
	}
}
