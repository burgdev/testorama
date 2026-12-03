package main

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// harness owns the scratch world: binaries, the server process, the
// probe client, and the RSS monitors. Everything it writes lives under
// dir (default $TMPDIR/testorama-audit) — the demo's state (.demo/,
// port 8670) is never touched.
type harness struct {
	dir     string // scratch root
	repo    string
	project string
	baseURL string
	client  *http.Client

	binServer string // <dir>/bin/testorama
	binGen    string // <dir>/bin/gen
	dbPath    string // <dir>/testorama.db

	serverCmd  *exec.Cmd
	serverDone chan error
	serverLog  *os.File
	serverRSS  *procRSS
	serverMon  *phaseMon
	ingestWait time.Duration
	reps       int
}

func newHarness(ctx context.Context, repo, dir, project string, port int, reps int, ingestWait time.Duration) (*harness, error) {
	if dir == "" {
		tmp := os.Getenv("TMPDIR")
		if tmp == "" {
			return nil, errors.New("TMPDIR is not set — run via `just` recipes or export TMPDIR (the repo convention keeps scratch off the capped root filesystem)")
		}
		dir = filepath.Join(tmp, "testorama-audit")
	}
	repoAbs, err := filepath.Abs(repo)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(repoAbs, "go.mod")); err != nil {
		return nil, fmt.Errorf("%s has no go.mod — pass -repo <the testorama checkout>", repoAbs)
	}
	if port == 0 {
		port, err = freePort(ctx)
		if err != nil {
			return nil, err
		}
	}
	h := &harness{
		dir:        dir,
		repo:       repoAbs,
		project:    project,
		baseURL:    fmt.Sprintf("http://127.0.0.1:%d", port),
		binServer:  filepath.Join(dir, "bin", "testorama"),
		binGen:     filepath.Join(dir, "bin", "gen"),
		dbPath:     filepath.Join(dir, "testorama.db"),
		reps:       reps,
		ingestWait: ingestWait,
	}
	for _, sub := range []string{"bin", "data", "gen", "logs"} {
		if err := os.MkdirAll(filepath.Join(dir, sub), 0o700); err != nil { //nolint:gosec // G703: dir is the harness's own scratch root (the user's -dir flag, else $TMPDIR/testorama-audit) and sub a constant of the literal list (fix-lint-gosec, R-LG-4)
			return nil, err
		}
	}
	// Wire fidelity: browsers always offer gzip; DisableCompression keeps
	// the transport from stripping it so the probe measures the true wire
	// (compressed) size and TTFB the way a real client sees them.
	h.client = &http.Client{
		Transport: &http.Transport{DisableCompression: true, MaxIdleConnsPerHost: 4},
		Timeout:   2 * time.Minute,
	}
	return h, nil
}

// freePort asks the kernel for a port that is free right now on the
// loopback the scratch server binds, and releases it before returning
// (the server binds it again). The context is the run's: the
// context-carrying bind consults it in the address resolution alone,
// and the numeric loopback address resolves without it.
func freePort(ctx context.Context) (int, error) {
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

func (h *harness) built() bool {
	st, err1 := os.Stat(h.binServer)
	st2, err2 := os.Stat(h.binGen)
	return err1 == nil && err2 == nil && st != nil && !st.IsDir() && st2 != nil && !st2.IsDir()
}

// build compiles the server + generator into the scratch bin dir (same
// shape as `just build`, plus the journey recipe's version ldflag).
func (h *harness) build(ctx context.Context) error {
	sha, _ := h.gitSHA(ctx)
	ver := "audit-" + sha
	build := func(out, pkg string, ldflags string) error {
		c := exec.CommandContext(ctx, "go", "build", "-ldflags", ldflags, "-o", out, pkg) //nolint:gosec // G204: the harness's own build: go build of two constant package paths of the -repo checkout into the scratch bin dir (fix-lint-gosec, R-LG-6)
		c.Dir = h.repo
		c.Env = os.Environ()
		var buf strings.Builder
		c.Stdout, c.Stderr = &buf, &buf
		if err := c.Run(); err != nil {
			return fmt.Errorf("go build %s: %w\n%s", pkg, err, buf.String())
		}
		return nil
	}
	if err := build(h.binServer, "./cmd/testorama", "-X github.com/burgdev/testorama/internal/version.Version="+ver); err != nil {
		return err
	}
	return build(h.binGen, "./examples/synthetic/gen", "")
}

// gitSHA reads the checkout's short sha for the build's version string.
// The command is the harness's own and belongs to the run: it takes the
// run's context.
func (h *harness) gitSHA(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "git", "-C", h.repo, "rev-parse", "--short", "HEAD").Output() //nolint:gosec // G204: the harness's own git rev-parse on the -repo checkout, a constant argv (fix-lint-gosec, R-LG-6)
	if err != nil {
		return "unknown", err
	}
	return strings.TrimSpace(string(out)), nil
}

// startServer boots the scratch server (auth=none on loopback, sqlite +
// fs storage under the scratch dir — the journey recipe's shape) and
// waits for /healthz.
func (h *harness) startServer(ctx context.Context) error {
	// 0600: the scratch server's log, the harness's own file under its
	// 0700 scratch root (the child inherits the descriptor, never the
	// path); the operator who ran the audit reads it (fix-lint-gosec,
	// R-LG-3).
	logf, err := os.OpenFile(filepath.Join(h.dir, "logs", "serve.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	// The scratch server belongs to the run and runs on its context (where
	// that is ever cancelled, the context's kill ends it); the graceful
	// stop is stopServer's Interrupt.
	cmd := exec.CommandContext(ctx, h.binServer, "serve") //nolint:gosec // G204: the harness's own server, the binary it built into the scratch bin dir (build above), a constant argv (fix-lint-gosec, R-LG-6)
	cmd.Env = append(os.Environ(),
		"TESTORAMA_ADDR="+strings.TrimPrefix(h.baseURL, "http://"),
		"TESTORAMA_DB=sqlite://"+h.dbPath,
		"TESTORAMA_STORAGE=fs://"+filepath.Join(h.dir, "data"),
		"TESTORAMA_AUTH=none",
		"TESTORAMA_RATE_READ=6000",
		"TESTORAMA_IP_RATE_PER_MIN=-1",
	)
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		return err
	}
	h.serverCmd, h.serverLog = cmd, logf
	h.serverDone = make(chan error, 1)
	go func() { h.serverDone <- cmd.Wait() }()
	h.serverRSS = startProcRSS(cmd.Process.Pid, 150*time.Millisecond)
	h.serverMon = newPhaseMon(h.serverRSS)

	deadline := time.Now().Add(60 * time.Second)
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.baseURL+"/healthz", nil)
		if err != nil {
			return err
		}
		resp, err := h.client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case err := <-h.serverDone:
			return fmt.Errorf("server exited during boot: %w (see %s)", err, logf.Name())
		case <-time.After(250 * time.Millisecond):
		}
	}
	return fmt.Errorf("server did not become ready at %s/healthz (see %s)", h.baseURL, logf.Name())
}

func (h *harness) stopServer() {
	if h.serverMon != nil {
		h.serverMon.stop()
	}
	if h.serverRSS != nil {
		h.serverRSS.stop()
	}
	if h.serverCmd != nil && h.serverCmd.Process != nil {
		_ = h.serverCmd.Process.Signal(os.Interrupt)
		select {
		case err := <-h.serverDone:
			// A graceful stop answers nil; a crash before it is the probes'
			// and serve.log's to report, not the stop's.
			_ = err
		case <-time.After(10 * time.Second):
			_ = h.serverCmd.Process.Kill()
			// A server that ignored Interrupt is killed: the audit's log
			// names it, with the kill's own exit answer read once.
			if err := <-h.serverDone; err != nil {
				fmt.Printf("  server: no stop on Interrupt within 10s; killed: %v\n", err)
			}
		}
	}
	if h.serverLog != nil {
		_ = h.serverLog.Close()
	}
}

func (h *harness) cleanup() {
	h.stopServer()
	_ = os.RemoveAll(h.dir)
}

// phaseMon attributes the server's RSS to named phases (ingest shapes,
// probe groups): Begin resets a window, End records the window's peak.
type phaseMon struct {
	rss    *procRSS
	stopCh chan struct{}
	mu     sync.Mutex
	label  string
	winMax int64 // max VmRSS bytes in the current window
	peaks  map[string]int64
	hwm    int64
}

func newPhaseMon(rss *procRSS) *phaseMon {
	m := &phaseMon{rss: rss, stopCh: make(chan struct{}), peaks: map[string]int64{}}
	go m.loop()
	return m
}

func (m *phaseMon) loop() {
	t := time.NewTicker(150 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-m.stopCh:
			return
		case <-t.C:
			cur, hwm := m.rss.peek()
			m.mu.Lock()
			if cur > m.winMax {
				m.winMax = cur
			}
			if hwm > m.hwm {
				m.hwm = hwm
			}
			m.mu.Unlock()
		}
	}
}

func (m *phaseMon) Begin(label string) {
	m.mu.Lock()
	m.label, m.winMax = label, 0
	m.mu.Unlock()
}

// End closes the window and returns (window peak, process high-water).
func (m *phaseMon) End() (int64, int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.peaks[m.label] = m.winMax
	return m.winMax, m.hwm
}

// PeakOf returns a finished phase's window peak (0 when unknown).
func (m *phaseMon) PeakOf(label string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.peaks[label]
}

func (m *phaseMon) stop() {
	select {
	case <-m.stopCh:
	default:
		close(m.stopCh)
	}
}

// procRSS samples /proc/<pid>/status for VmRSS and the kernel's
// high-water mark (VmHWM, bytes). VmHWM is monotonic for the process
// lifetime, so the last sample before exit is the true peak.
type procRSS struct {
	pid    int
	stopCh chan struct{}
	doneCh chan struct{}
	mu     sync.Mutex
	rss    int64
	hwm    int64
}

func startProcRSS(pid int, every time.Duration) *procRSS {
	p := &procRSS{pid: pid, stopCh: make(chan struct{}), doneCh: make(chan struct{})}
	go p.loop(every)
	return p
}

func (p *procRSS) loop(every time.Duration) {
	defer close(p.doneCh)
	// Prime immediately: short-lived children (a sub-second upload) must
	// still yield at least one sample.
	if rss, hwm := readProcRSS(p.pid); rss >= 0 {
		p.mu.Lock()
		p.rss, p.hwm = rss, hwm
		p.mu.Unlock()
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-p.stopCh:
			return
		case <-t.C:
			rss, hwm := readProcRSS(p.pid)
			if rss < 0 {
				return // process gone
			}
			p.mu.Lock()
			p.rss, p.hwm = rss, hwm
			p.mu.Unlock()
		}
	}
}

// peek returns the latest (VmRSS, VmHWM) sample in bytes.
func (p *procRSS) peek() (int64, int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rss, p.hwm
}

func (p *procRSS) stop() {
	select {
	case <-p.stopCh:
	default:
		close(p.stopCh)
	}
	<-p.doneCh
}

// readProcRSS reads VmRSS and VmHWM (kB in /proc) as bytes; (-1,-1) on
// any miss.
func readProcRSS(pid int) (int64, int64) {
	f, err := os.Open(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return -1, -1
	}
	defer f.Close()
	var rss, hwm int64 = -1, -1
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "VmRSS:"):
			rss = parseKB(line)
		case strings.HasPrefix(line, "VmHWM:"):
			hwm = parseKB(line)
		}
		if rss >= 0 && hwm >= 0 {
			break
		}
	}
	return rss, hwm
}

func parseKB(line string) int64 {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return -1
	}
	var kb int64
	if _, err := fmt.Sscanf(fields[1], "%d", &kb); err != nil {
		return -1
	}
	return kb * 1024
}

// runTimed executes a child command with wall-time + peak-RSS capture;
// stdout/stderr tee to a per-name log under <dir>/logs/.
func (h *harness) runTimed(ctx context.Context, name string, env []string, arg ...string) (time.Duration, int64, error) {
	logPath := filepath.Join(h.dir, "logs", sanitize(name)+".log")
	lf, err := os.Create(logPath) //nolint:gosec // G304: h.dir is the harness's own scratch root (the -dir flag, else $TMPDIR/testorama-audit) and the name a sanitized literal of the harness (fix-lint-gosec, R-LG-4)
	if err != nil {
		return 0, 0, err
	}
	defer lf.Close()
	w := bufio.NewWriter(lf)
	defer w.Flush()

	ctx, cancel := context.WithTimeout(ctx, h.ingestWait)
	defer cancel()
	cmd := exec.CommandContext(ctx, arg[0], arg[1:]...) //nolint:gosec // G204: the harness's own children: every caller's arg[0] is a binary the harness built (binServer, binGen), the argv the harness's own literals and scratch paths (gen, ingest, probeGC) (fix-lint-gosec, R-LG-6)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdout, cmd.Stderr = w, w
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return 0, 0, err
	}
	rss := startProcRSS(cmd.Process.Pid, 100*time.Millisecond)
	werr := cmd.Wait()
	wall := time.Since(start)
	rss.stop()
	_, hwm := rss.peek()
	if werr != nil {
		return wall, hwm, fmt.Errorf("%s failed: %w (log: %s)", name, werr, logPath)
	}
	return wall, hwm, nil
}

func sanitize(name string) string {
	r := strings.NewReplacer("/", "_", "#", "-", " ", "_")
	return r.Replace(name)
}

// gen runs the generator into <dir>/gen/<name> with the given extra
// flags and returns the output directory.
func (h *harness) gen(ctx context.Context, name string, args ...string) (string, error) {
	out := filepath.Join(h.dir, "gen", sanitize(name))
	_ = os.RemoveAll(out)
	full := append([]string{h.binGen, "-out", out}, args...)
	wall, _, err := h.runTimed(ctx, "gen-"+name, nil, full...)
	if err != nil {
		return "", err
	}
	fmt.Printf("  gen %-22s %6.1fs\n", name, wall.Seconds())
	return out, nil
}

// openDB opens the scratch sqlite database read-only for the direct-SQL
// probes (EXPLAIN + timing). WAL allows this while the server is live.
func (h *harness) openDB() (*sqlDB, error) {
	return openSQLite("file:" + h.dbPath + "?mode=ro")
}

// randSuffix returns 6 hex chars (scratch-safe unique refs on re-seeds).
func randSuffix() string {
	var b [3]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "re-seed"
	}
	return hex.EncodeToString(b[:])
}

var _ io.Writer = (*strings.Builder)(nil)
