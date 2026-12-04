package main

// startup_test.go — the fast-startup law pinned (openspec
// add-serverless-deploy tasks 6 + 4b): a cold binary against a live
// Postgres answers readyz 200 in < 500ms (listener binds first, heavy
// init lands behind it — see serve.go), and the `jobs` one-shot pass
// completes with exit 0 + JSON summaries, twice in a row (idempotent;
// the advisory lock is released by the first pass). Skips with a clear
// note when the docker socket is unavailable — the same posture as the
// ops PG parity suite. The budget itself is a time oracle: it keeps its
// assertion, skips under load while reporting its reading, and asserts
// on a quiet box (openspec add-test-strategy, task 3.8: the scale
// family's shape, design 7.5 and 17.3 (c), ruling R6).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/burgdev/testorama/internal/db"
)

// drainBody reads a probe response to its end and closes it: the copy
// is a drain (its error is the probe's, already read from the status)
// and the close follows a body read to its end.
func drainBody(resp *http.Response) {
	_, _ = io.Copy(io.Discard, resp.Body) // a drain: the status was the probe's answer
	_ = resp.Body.Close()                 // read to its end
}

// startPG boots one Postgres for the budget + jobs tests (migrated by
// the TEST process: serve boots with migrations OFF by default — the
// deploy step, exactly what `jobs` does in production, ran here).
func startPG(t *testing.T) (*db.DB, string) {
	t.Helper()
	ctx := context.Background()
	c, err := postgres.Run(ctx, "postgres:17-alpine",
		postgres.WithDatabase("testorama"),
		postgres.WithUsername("testorama"),
		postgres.WithPassword("testorama"),
	)
	if err != nil {
		t.Skipf("docker/Postgres unavailable — srv startup budget skipped (the sqlite-flavored surface tests cover the rest): %v", err)
	}
	t.Cleanup(func() {
		sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = c.Terminate(sctx)
	})
	dsn, err := c.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() }) // a read-side pool close at the test's end: no reader for its error (fix-lint-gosec, R-LG-2)
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return d, dsn
}

// freePort picks an unused TCP port (bind :0, read it, close).
func freePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close() // the port probe's listener, closed once its port was read: the error has no reader (fix-lint-gosec, R-LG-2)
	return p
}

// srvStartupBudget is the fast-startup law: a cold binary against a live
// Postgres answers readyz 200 in under it (the proposal's target; the
// listener binds first, heavy init lands behind it).
const srvStartupBudget = 500 * time.Millisecond

// srvStartupQuietBusy is the QUIET LINE of the budget's leg: the box's CPU
// busy percent over one window (cpuBusy) at or under which the box is
// quiet and a reading is the cold start's own. MEASURED on this box (20
// cores): the cold start 38 to 61 ms quiet (five runs; the budget's margin
// tenfold), 121 to 160 ms under ten hogs (half the cores busy, the budget
// still tripled), 510 ms in the before run of the saturated gate
// (2026-11-28, one hog per core, the rig's report line cpu-busy=99%: every
// wake-up of the poll, the exec and the database waited behind a busy
// loop, and the figure was the box's), 154 to 491 ms over the forty
// iterations of task 3.8's after run under the same rig. The busy reading
// itself: 6 percent on the quiet box, 95 to 100 under the rig, from its
// first iteration (the one-minute average beside it still read 0.28 per
// core there: it lags a rig by a minute). The line sits at half the CPUs
// busy: above it the leg skips naming its reading, never asserts (law L4:
// no silent pass), and the pin asserts wherever the box is quiet (a CI
// runner, an idle evening, a quiet gate). The kernel's load figures ride
// beside it as information.
const srvStartupQuietBusy = 50.0

// boxLoad is the kernel's own account of the box, information only.
type boxLoad struct {
	perCore  float64
	runnable int
	cores    int
	ok       bool
}

// readBoxLoad reads /proc/loadavg (audited: a kernel pseudo-file; no test
// input reaches the path): the one-minute load average over the core count
// (the figure the rig's report line prints at both ends of a run) and the
// runnable count at the instant, INFORMATION beside the busy reading in the
// log and skip lines (never the decision: a load average per core counts
// the test's own build against a small runner, and lags a rig by a
// minute). ok is false where there is no /proc.
func readBoxLoad() boxLoad {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return boxLoad{}
	}
	fields := strings.Fields(string(raw))
	if len(fields) < 4 {
		return boxLoad{}
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return boxLoad{}
	}
	running, _, _ := strings.Cut(fields[3], "/")
	runnable, err := strconv.Atoi(running)
	if err != nil {
		return boxLoad{}
	}
	return boxLoad{perCore: load / float64(runtime.NumCPU()), runnable: runnable, cores: runtime.NumCPU(), ok: true}
}

// String renders the kernel's figures for the log and the skip line.
func (b boxLoad) String() string {
	if !b.ok {
		return "no /proc"
	}
	return fmt.Sprintf("load %.2f per core, %d of %d runnable", b.perCore, b.runnable, b.cores)
}

// quietWindow is the window cpuBusy measures: long enough to average a
// scheduling period many times over, short enough to cost a fifth of a
// second per test run.
const quietWindow = 200 * time.Millisecond

// cpuBusy reads the box's CPU busy percent over quietWindow from
// /proc/stat's first line (user nice system idle iowait irq softirq steal:
// everything but idle and iowait is busy), the figure the rig's report line
// prints for a whole run (stress-run.sh's cpu-busy) taken here for the
// instant before the leg. It reads the BOX and nothing else: every CPU's
// time, so a two-core runner's own finished build and idle container do
// not count against it, and a rig's twenty hogs read 99. ok is false where
// there is no /proc/stat.
func cpuBusy() (percent float64, ok bool) {
	read := func() (busy, total float64, ok bool) {
		raw, err := os.ReadFile("/proc/stat")
		if err != nil {
			return 0, 0, false
		}
		line, _, _ := strings.Cut(string(raw), "\n")
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[0] != "cpu" {
			return 0, 0, false
		}
		var vals []float64
		for _, f := range fields[1:] {
			v, verr := strconv.ParseFloat(f, 64)
			if verr != nil {
				return 0, 0, false
			}
			vals = append(vals, v)
		}
		sum := 0.0
		for _, v := range vals {
			sum += v
		}
		return sum - vals[3] - vals[4], sum, true
	}
	b0, t0, ok0 := read()
	if !ok0 {
		return 0, false
	}
	time.Sleep(quietWindow)
	b1, t1, ok1 := read()
	if !ok1 || t1 <= t0 {
		return 0, false
	}
	return 100 * (b1 - b0) / (t1 - t0), true
}

// busyText renders the busy reading for the log line.
func busyText(percent float64, ok bool) string {
	if !ok {
		return "CPUs: no /proc/stat"
	}
	return fmt.Sprintf("CPUs %.0f%% busy over %s", percent, quietWindow)
}

// TestSrvStartupBudget: exec → first readyz 200 in < 500ms, healthz
// answering before it (liveness never waits on init — a platform probe
// during cold start gets answers, not refused connections). The facts
// that are not the clock (healthz during init, the shell-path notice)
// assert everywhere; the budget is the subtest at the end, behind its
// quiet precondition.
func TestSrvStartupBudget(t *testing.T) {
	_, dsn := startPG(t)
	bin := buildSrv(t)
	port := freePort(t)
	// the box, read BEFORE the leg it guards: the precondition is stated
	// before the measurement, not chosen after it
	busy, busyOK := cpuBusy()
	host := readBoxLoad()

	cmd := exec.Command(bin) //nolint:gosec // G204: the server binary the test built itself (buildSrv), no arguments (fix-lint-gosec, R-LG-6)
	cmd.Env = append(os.Environ(),
		"TESTORAMA_ADDR=127.0.0.1:"+fmt.Sprint(port),
		"TESTORAMA_DB="+dsn,
		"TESTORAMA_STORAGE=fs://"+t.TempDir(),
		"TESTORAMA_AUTH=none",
	)
	// Child output lands in a FILE, never a shared strings.Builder: the
	// exec package copies pipes from its own goroutine, and a Fatalf
	// reading the builder while that goroutine writes is a data race
	// (seen under -race on the first run of this test).
	logPath := filepath.Join(t.TempDir(), "boot.log")
	bootFile, ferr := os.Create(logPath) //nolint:gosec // G304: the test's own temp dir joined with the constant name boot.log (fix-lint-gosec, R-LG-4)
	if ferr != nil {
		t.Fatal(ferr)
	}
	cmd.Stdout, cmd.Stderr = bootFile, bootFile
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := &http.Client{Timeout: 2 * time.Second}

	start := time.Now()
	deadline := time.Now().Add(30 * time.Second)
	readyAt := time.Time{}
	healthzSeen := false
	for time.Now().Before(deadline) {
		if !healthzSeen {
			if resp, err := client.Get(base + "/healthz"); err == nil {
				drainBody(resp)
				if resp.StatusCode == http.StatusOK {
					healthzSeen = true
				}
			}
		}
		resp, err := client.Get(base + "/readyz")
		if err == nil {
			drainBody(resp)
			if resp.StatusCode == http.StatusOK {
				readyAt = time.Now()
				break
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
	if readyAt.IsZero() {
		log, _ := os.ReadFile(logPath) //nolint:gosec // G304: the test's own boot log, the file the test created in its temp dir (fix-lint-gosec, R-LG-4)
		t.Fatalf("server never became ready within 30s — boot log:\n%s", log)
	}
	elapsed := readyAt.Sub(start)
	if !healthzSeen {
		t.Errorf("healthz never answered 200 during boot (liveness must not wait on heavy init)")
	}
	t.Logf("srv cold start: exec → readyz 200 in %s (budget %s); healthz answered during init: %v; host before the leg: %s, %s",
		elapsed.Round(time.Millisecond), srvStartupBudget, healthzSeen, busyText(busy, busyOK), host)

	// The shell-path notice (task 2) rides the booted server: the flavor
	// serves no SPA, the notice + hosted-UI redirect answer instead.
	resp, err := client.Get(base + "/projects")
	if err != nil {
		t.Fatalf("notice probe: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), "API only") {
		t.Errorf("shell path did not answer the JSON notice: %d %s", resp.StatusCode, body)
	}

	// THE BUDGET, on a quiet box (the time oracle's shape, task 3.8):
	// the pin is the law above and asserts here; above the quiet line the
	// leg skips NAMING its reading, so a loaded box records what it saw
	// and never reads as a pass on an unmeasured pin. With no reading (no
	// /proc/stat) the leg asserts, as it did before the precondition.
	t.Run("the budget on a quiet box", func(t *testing.T) {
		if busyOK && busy > srvStartupQuietBusy {
			t.Skipf("under load, not measurable here: before the leg the box's CPUs read %.0f%% busy over %s (the quiet line is %.0f%%), the kernel %s; the cold start read %s against the %s budget; the budget assertion did not run",
				busy, quietWindow, srvStartupQuietBusy, host, elapsed.Round(time.Millisecond), srvStartupBudget)
		}
		if elapsed >= srvStartupBudget {
			log, _ := os.ReadFile(logPath) //nolint:gosec // G304: the test's own boot log, the file the test created in its temp dir (fix-lint-gosec, R-LG-4)
			t.Errorf("cold start to readyz took %s (budget %s); boot log:\n%s", elapsed.Round(time.Millisecond), srvStartupBudget, log)
		}
	})
}

// TestSrvJobsOneShotPG: the platform-scheduled pass against a live PG —
// exit 0, migrated, every job summarized; a second immediate pass also
// exits 0 (the advisory lock was released; the job leases expired or
// were released — idempotent maintenance).
func TestSrvJobsOneShotPG(t *testing.T) {
	_, dsn := startPG(t)
	bin := buildSrv(t)
	dir := t.TempDir()

	run := func() (string, string, int) {
		cmd := exec.Command(bin, "jobs")
		cmd.Env = append(os.Environ(),
			"TESTORAMA_DB="+dsn,
			"TESTORAMA_STORAGE=fs://"+dir,
		)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		code := 0
		var ee *exec.ExitError
		if errors.As(err, &ee) { // exec.Cmd.Wait answers the ExitError bare (exec.go)
			code = ee.ExitCode()
		} else if err != nil {
			t.Fatalf("run jobs: %v", err)
		}
		return stdout.String(), stderr.String(), code
	}
	stdout, stderr, code := run()
	if code != 0 {
		t.Fatalf("jobs pass 1: exit %d\nstderr:\n%s", code, stderr)
	}
	var summary map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &summary); err != nil {
		t.Fatalf("jobs stdout is not one JSON object: %v\n%s", err, stdout)
	}
	if m, _ := summary["migrated"].(bool); !m {
		t.Errorf("jobs pass 1: migrated flag false (summary %v)", summary)
	}
	jobs, _ := summary["jobs"].([]any)
	if len(jobs) < 3 {
		t.Errorf("jobs pass 1: expected gc+audit-prune+quota+analytics summaries, got %d (%v)", len(jobs), summary)
	}
	for _, j := range jobs {
		m, _ := j.(map[string]any)
		if outcome, _ := m["outcome"].(string); outcome == "error" {
			t.Errorf("jobs pass 1: job errored: %v", m)
		}
	}
	// Second pass: idempotent, lock released — still exit 0.
	stdout2, stderr2, code2 := run()
	if code2 != 0 {
		t.Fatalf("jobs pass 2: exit %d\nstdout:\n%s\nstderr:\n%s", code2, stdout2, stderr2)
	}
	if !strings.Contains(stdout2, `"migrated": true`) {
		t.Errorf("jobs pass 2: expected a full (migrated) pass again, got %s", stdout2)
	}
}

// TestSrvPortBinding: the platform contract — PORT binds 0.0.0.0:$PORT
// when no address is configured; an explicit TESTORAMA_ADDR wins over
// PORT. Uses an UNREACHABLE postgres DSN on purpose: the listener binds
// FIRST (the fast-startup law), healthz answers while db.Open retries —
// proving the ordering, no container needed.
func TestSrvPortBinding(t *testing.T) {
	bin := buildSrv(t)
	port := freePort(t)
	other := freePort(t)

	cmd := exec.Command(bin) //nolint:gosec // G204: the server binary the test built itself (buildSrv), no arguments (fix-lint-gosec, R-LG-6)
	cmd.Env = append(os.Environ(),
		"PORT="+fmt.Sprint(port),
		"TESTORAMA_DB=postgres://127.0.0.1:1/nope?sslmode=disable", // unreachable; openPostgres retries ~60s
		"TESTORAMA_STORAGE=fs://"+filepath.Join(t.TempDir(), "objects"),
		"TESTORAMA_AUTH_INSECURE_BIND=1", // 0.0.0.0:$PORT is not loopback; auth=none needs the opt-in
	)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	client := &http.Client{Timeout: 2 * time.Second}

	up := false
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := client.Get(base + "/healthz"); err == nil {
			drainBody(resp)
			up = resp.StatusCode == http.StatusOK
			if up {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !up {
		t.Fatalf("healthz never answered on 0.0.0.0:$PORT (PORT=%d)", port)
	}
	// readyz must be the honest "starting" 503 — the DB is unreachable.
	if resp, err := client.Get(base + "/readyz"); err == nil {
		drainBody(resp)
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("readyz during heavy init: %d, want 503 starting", resp.StatusCode)
		}
	}
	// The PORT phase is done: stop the first server BEFORE proving the
	// override — its listener would otherwise answer on `port` forever.
	_ = cmd.Process.Kill()
	_ = cmd.Wait()

	// TESTORAMA_ADDR wins over PORT: a second boot with both set binds
	// the explicit address only.
	cmd2 := exec.Command(bin) //nolint:gosec // G204: the server binary the test built itself (buildSrv), no arguments (fix-lint-gosec, R-LG-6)
	cmd2.Env = append(os.Environ(), "TESTORAMA_ADDR=127.0.0.1:"+fmt.Sprint(other),
		"PORT="+fmt.Sprint(port),
		"TESTORAMA_DB=postgres://127.0.0.1:1/nope?sslmode=disable",
		"TESTORAMA_STORAGE=fs://"+filepath.Join(t.TempDir(), "objects"),
	)
	if err := cmd2.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd2.Process.Kill() })
	base2 := fmt.Sprintf("http://127.0.0.1:%d", other)
	up2 := false
	deadline = time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if resp, err := client.Get(base2 + "/healthz"); err == nil {
			drainBody(resp)
			up2 = resp.StatusCode == http.StatusOK
			if up2 {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !up2 {
		t.Fatalf("TESTORAMA_ADDR did not win over PORT (nothing on %s)", base2)
	}
	if resp, err := client.Get(base + "/healthz"); err == nil {
		drainBody(resp)
		if resp.StatusCode == http.StatusOK {
			t.Errorf("the first server's port answered for the second boot — PORT overrode TESTORAMA_ADDR")
		}
	}
}
