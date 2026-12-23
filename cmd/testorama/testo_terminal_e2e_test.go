//go:build linux || darwin

// testo_terminal_e2e_test.go — `testo run` on a TERMINAL (openspec
// fix-run-wrapper-terminal-and-status): the wrapped command keeps its
// terminal (its colour stays), the upload status is a fixed footer row
// on the terminal's last row, and the pipe mode keeps the base commit's
// bytes (a golden). The pty cells run the REAL binary against the REAL
// server inside a pseudo-terminal from internal/testutil/term (a pty
// opener on golang.org/x/sys/unix and a screen model that reads the
// pane's bytes into rows and refuses any sequence it cannot interpret);
// the file is absent by build tag where the helper has no implementation
// (Windows: the feature it pins is out of scope there, named in the
// change's Impact). The pipe golden rides the same file (its cell needs
// the stand-in command, which the terminal cells share) and is absent
// there with it: named in the change's handoff.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/testutil/term"
	"github.com/burgdev/testorama/internal/testutil/wait"
)

// The stand-in command the terminal cells and the evidence recipe wrap
// (scripts/run-terminal-standin.py): pytest's classic output, slowly,
// result files landing while it runs.
const standinRel = "../../scripts/run-terminal-standin.py"

// goldenRel is the pipe mode's golden: the wrapper's whole stdout and
// stderr for the stand-in under pipes at the BASE commit (89e45fd4),
// the duration normalised.
const goldenRel = "testdata/run-pipe.golden"

// seedFlags are the e2e seed flags every `testo run` cell of this file
// shares (the fast watcher windows the other e2e cells use).
var seedFlags = []string{"--debounce", "150ms", "--settle", "100ms", "--poll", "250ms", "--batch-wait", "800ms"}

func standinPath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(standinRel)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("the stand-in command %s: %v", p, err)
	}
	return p
}

// python3 returns the interpreter's path: the stand-in is Python, and a
// box without it FAILS these cells naming it (never a skip: a silent
// skip would read as green on a toolchain that has the rest).
func python3(t *testing.T) string {
	t.Helper()
	for _, c := range []string{"python3", "/usr/bin/python3"} {
		if p, err := exec.LookPath(c); err == nil {
			return p
		}
	}
	t.Fatal("python3 not found on PATH: the stand-in command (scripts/run-terminal-standin.py) needs it")
	return ""
}

// withoutVar drops one variable from a child environment (the e2e env
// law: the base env comes through e2eBaseEnv, and a knob this file pins
// by default must not ride in from the ambient shell).
func withoutVar(env []string, name string) []string {
	out := env[:0:0]
	for _, kv := range env {
		if !strings.HasPrefix(kv, name+"=") {
			out = append(out, kv)
		}
	}
	return out
}

// goldenNormaliser rewrites what varies between two runs of the pipe
// cell: the port, the testrun id, the results dir, the stand-in's path
// and the durations.
func goldenNormaliser(dir, standin string) func(string) string {
	subs := []struct {
		re   *regexp.Regexp
		repl string
	}{
		{regexp.MustCompile(`http://127\.0\.0\.1:\d+`), `http://127.0.0.1:<PORT>`},
		{regexp.MustCompile(`testrunId=run_[A-Z0-9]+`), `testrunId=<TESTRUN>`},
		{regexp.MustCompile(regexp.QuoteMeta(dir)), `<DIR>`},
		{regexp.MustCompile(regexp.QuoteMeta(standin)), `<STANDIN>`},
		{regexp.MustCompile(`after [0-9.]+(?:ms|µs|ns|s|m[0-9.]*s?)`), `after <DURATION>`},
		{regexp.MustCompile(`durationMs=[0-9]+`), `durationMs=<MS>`},
	}
	return func(s string) string {
		for _, sub := range subs {
			s = sub.re.ReplaceAllString(s, sub.repl)
		}
		return s
	}
}

// TestE2ETestoRunPipeGolden pins the pipe mode's bytes: the wrapper's
// stdout and stderr for the stand-in under pipes with --format text and
// the seed flags equal the base commit's (cli, "Nothing off a
// terminal": the whole output equals the base commit's for the same
// command, the duration in the contract line aside). TESTORAMA_UPDATE_GOLDEN=1
// re-captures the golden (the capture at the base is the record).
func TestE2ETestoRunPipeGolden(t *testing.T) {
	base := startE2EServer(t)
	bin := testoramaBin(t)
	dir := t.TempDir()
	standin := standinPath(t)
	py := python3(t)
	outF, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer outF.Close()
	errF, err := os.CreateTemp(t.TempDir(), "stderr")
	if err != nil {
		t.Fatal(err)
	}
	defer errF.Close()
	args := []string{"run", "--api-url", base, "--project", "e2e-pipe", "--testrun-ref", "pipe#golden",
		"--results-dir", dir, "--format", "text"}
	args = append(args, seedFlags...)
	args = append(args, "--", py, standin, dir, "--lines", "8", "--delay", "0", "--results-every", "2")
	p := newE2EProc(bin, args...)
	p.cmd.Env = withoutVar(p.cmd.Env, "TESTORAMA_PROGRESS")
	p.cmd.Stdout, p.cmd.Stderr = outF, errF
	p.start(t)
	var exitErr error
	select {
	case exitErr = <-p.exited:
	case <-time.After(30 * time.Second):
		t.Fatalf("testo run under pipes did not exit within 30s")
	}
	if exitErr != nil {
		t.Fatalf("testo run under pipes: want exit 0, got %v", exitErr)
	}
	stdout, err := os.ReadFile(outF.Name())
	if err != nil {
		t.Fatal(err)
	}
	stderr, err := os.ReadFile(errF.Name())
	if err != nil {
		t.Fatal(err)
	}
	norm := goldenNormaliser(dir, standin)
	got := "## stdout\n" + norm(string(stdout)) + "## stderr\n" + norm(string(stderr))

	goldenPath := goldenRel // the package's working directory is cmd/testorama
	if update, _ := os.LookupEnv("TESTORAMA_UPDATE_GOLDEN"); update == "1" {
		header := "# run-pipe.golden — `testo run -- python3 scripts/run-terminal-standin.py <dir> --lines 8 --delay 0 --results-every 2`\n" +
			"# under pipes (stdout and stderr files), --format text, the e2e seed flags; captured by\n" +
			"# TestE2ETestoRunPipeGolden at the base commit 89e45fd4 (fix-run-wrapper-terminal-and-status):\n" +
			"# the port, the testrun id, the results dir, the stand-in's path and the durations normalised.\n"
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenPath, []byte(header+got), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Logf("golden updated: %s", goldenPath)
		return
	}
	raw, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("the golden %s: %v", goldenPath, err)
	}
	want := string(raw)
	// The provenance header (the lines opening with "# ") is not the pin.
	for strings.HasPrefix(want, "# ") {
		i := strings.Index(want, "\n")
		want = want[i+1:]
	}
	if got != want {
		t.Fatalf("the pipe mode's bytes drifted from the base commit's golden (%s):\n--- golden\n%s--- got\n%s",
			goldenPath, want, got)
	}
	if !bytes.Contains(stdout, []byte(">>> stand-in end")) {
		t.Fatalf("the command's bytes did not stream through the tail tee:\n%s", stdout)
	}
	for _, banned := range []string{"batch files=", "\x1b", "\r"} {
		if strings.Contains(string(stderr), banned) {
			t.Fatalf("the pipe mode leaks %q:\n%s", banned, stderr)
		}
	}
}

// ─── the terminal harness ────────────────────────────────────────────────

// termRows and termCols are the pane every terminal cell shoots: 83 by
// 24, the lane's reproduction's shape (design.md, Evidence).
const (
	termRows = 24
	termCols = 83
)

// termTerm is the TERM the terminal cells give the wrapper: a colour
// terminal, so the styled UI and the footer's own checks see one.
const termTerm = "xterm-256color"

// runBound bounds one `testo run` from its start to its exit. quiet
// box: the slowest stand-in of the cells (16 lines at 50 ms a
// character, a pause in the middle) runs about 7 s on a quiet box and
// the wrapper's tail flush adds about half a second (the seed flags'
// settle and debounce windows); declared at 10 s, times 6: 60 s. A hung
// footer (a lift that never lands) holds the process past it.
var runBound = wait.Bound{
	What:     "testo run exits",
	Quiet:    10 * time.Second,
	Multiple: 6,
}

// pauseBound bounds the stand-in's walk to its pause.
var pauseBound = wait.Bound{What: "the stand-in reaches its pause", Quiet: 10 * time.Second, Multiple: 6}

// runOpts is one `testo run` on a terminal.
type runOpts struct {
	project string
	ref     string
	dir     string   // the results dir (default: a temp dir)
	flags   []string // extra wrapper flags (e.g. --progress off)
	env     []string // extra wrapper env, each NAME=value (e.g. TERM=dumb, CI=true): they win over the defaults
	rows,
	cols int // the pty's size (both -1: a pty of unknown size; both 0: the default 24×83)
	stdout string   // "pty" or "" (the slave), "file" (a file the test reads), "devnull"
	filler int      // lines written to the slave BEFORE the wrapper starts (a used terminal)
	args   []string // the wrapped command (default: python3 + the stand-in over the results dir)
	bin    string   // the wrapper's binary (default: the package's build; the evidence pair's recipe hands a side's)
}

// terminalRun is a started `testo run` on a pty.
type terminalRun struct {
	pty    *term.Pty
	proc   *e2eProc
	stdout *os.File // the wrapper's stdout when opts.stdout was "file" (else nil)
	dir    string   // the results dir
}

// startTerminalRun builds the pty, fills it when asked, starts the
// wrapper IN ITS OWN SESSION with the slave as its controlling terminal
// (so the kernel's SIGWINCH reaches it on a resize), and returns the
// handles. The wrapped command defaults to the stand-in over the results
// dir.
func startTerminalRun(t *testing.T, base string, opts runOpts) *terminalRun {
	t.Helper()
	if opts.project == "" {
		opts.project = "e2e-term"
	}
	if opts.ref == "" {
		opts.ref = "term#" + filepath.Base(t.TempDir())
	}
	if opts.dir == "" {
		opts.dir = t.TempDir()
	}
	unknown := opts.rows < 0 && opts.cols < 0
	if opts.rows == 0 && opts.cols == 0 {
		opts.rows, opts.cols = termRows, termCols
	} else if (opts.rows < 0) != (opts.cols < 0) || opts.rows < -1 || opts.cols < -1 {
		t.Fatalf("a pty size is rows×cols, both -1 for the unknown size: %d×%d", opts.rows, opts.cols)
	}
	if unknown {
		opts.rows, opts.cols = 0, 0 // TIOCGWINSZ answers 0×0 on the slave
	}
	p := term.Open(t, opts.rows, opts.cols)
	if opts.filler > 0 {
		var b strings.Builder
		for i := 0; i < opts.filler; i++ {
			fmt.Fprintf(&b, "old screen line %d\r\n", i)
		}
		p.WriteToSlave(t, b.String())
	}
	r := &terminalRun{pty: p, dir: opts.dir}
	args := []string{"run", "--api-url", base, "--project", opts.project, "--testrun-ref", opts.ref,
		"--results-dir", opts.dir, "--format", "text"}
	args = append(args, seedFlags...)
	args = append(args, opts.flags...)
	args = append(args, "--")
	if opts.args != nil {
		args = append(args, opts.args...)
	} else {
		args = append(args, python3(t), standinPath(t), opts.dir)
	}
	bin := opts.bin
	if bin == "" {
		bin = testoramaBin(t)
	}
	proc := newE2EProc(bin, args...)
	env := withoutVar(e2eBaseEnv(), "TESTORAMA_PROGRESS")
	env = append(env, "TERM="+termTerm)
	for _, kv := range opts.env { // the cell's own TERM/CI/TESTORAMA_PROGRESS win over the defaults
		env = append(withoutVar(env, strings.SplitN(kv, "=", 2)[0]), kv)
	}
	proc.cmd.Env = env
	proc.cmd.Stdin = p.Slave
	proc.cmd.Stderr = p.Slave
	switch opts.stdout {
	case "", "pty":
		proc.cmd.Stdout = p.Slave
	case "file":
		f, err := os.CreateTemp(t.TempDir(), "stdout")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = f.Close() })
		proc.cmd.Stdout = f
		r.stdout = f
	case "devnull":
		devnull, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = devnull.Close() })
		proc.cmd.Stdout = devnull
	default:
		t.Fatalf("stdout mode %q", opts.stdout)
	}
	// The wrapper leads a new session with the pty as its controlling
	// terminal (fd 0, the slave): SIGWINCH on a resize is the kernel's.
	proc.cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 0}
	proc.start(t)
	r.proc = proc
	return r
}

// waitExit waits for the wrapper's exit within runBound and returns it.
func (r *terminalRun) waitExit(t *testing.T) error {
	t.Helper()
	return waitExit(t, r.proc)
}

func waitExit(t *testing.T, proc *e2eProc) error {
	t.Helper()
	var exitErr error
	wait.For(t, runBound, func() bool {
		select {
		case exitErr = <-proc.exited:
			return true
		default:
			return false
		}
	})
	return exitErr
}

// exitCodeOf returns the process's exit code (-1 when it did not exit
// normally).
func exitCodeOf(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// pause is the stand-in's pause point: the marker file it writes when
// it pauses and the file it waits for (goOn).
type pause struct {
	dir    string
	marker string
	goOn   string
}

func newPause(t *testing.T) *pause {
	t.Helper()
	d := t.TempDir()
	return &pause{dir: d, marker: filepath.Join(d, "paused"), goOn: filepath.Join(d, "continue")}
}

// waitPaused waits for the stand-in to reach its pause.
func (pz *pause) waitPaused(t *testing.T) {
	t.Helper()
	wait.For(t, pauseBound, func() bool {
		_, err := os.Stat(pz.marker)
		return err == nil
	})
}

func (pz *pause) release(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(pz.goOn, []byte("go on\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// standinArgs is the stand-in's arguments for a cell.
type standinArgs struct {
	lines, resultsEvery, resultsFrom, pauseAfter int
	delay                                        string
	noFinalNewline, ignoreSignals                bool
	exit                                         int
	stderrText                                   string
}

// build renders the arguments after the results dir; pz is the pause
// the stand-in waits at (nil: no pause).
func (a standinArgs) build(pz *pause) []string {
	out := []string{"--lines", fmt.Sprint(a.lines), "--delay", a.delay, "--results-every", fmt.Sprint(a.resultsEvery)}
	if a.resultsFrom > 0 {
		out = append(out, "--results-from", fmt.Sprint(a.resultsFrom))
	}
	if a.pauseAfter > 0 && pz != nil {
		out = append(out, "--pause-after", fmt.Sprint(a.pauseAfter), "--marker-dir", pz.dir, "--until", pz.goOn)
	}
	if a.noFinalNewline {
		out = append(out, "--no-final-newline")
	}
	if a.ignoreSignals {
		out = append(out, "--ignore-signals")
	}
	if a.exit != 0 {
		out = append(out, "--exit", fmt.Sprint(a.exit))
	}
	if a.stderrText != "" {
		out = append(out, "--stderr-text", a.stderrText)
	}
	return out
}

// escWrites splits a stream into the cursor-save/restore writes (each
// the bytes between ESC 7 and ESC 8) and the bytes outside them.
func escWrites(out []byte) (writes []string, plain string) {
	s := string(out)
	for {
		i := strings.Index(s, "\x1b7")
		if i < 0 {
			return writes, plain + s
		}
		j := strings.Index(s[i:], "\x1b8")
		if j < 0 {
			return writes, plain + s
		}
		plain += s[:i]
		writes = append(writes, s[i+2:i+j])
		s = s[i+j+2:]
	}
}

// armBytes is the footer's arm for a pane of h rows: IND, DECSC,
// DECSTBM 1..h-1, CUP h, EL 2 (the frame and DECRC, CUU follow).
func armBytes(h int) string {
	return fmt.Sprintf("\x1bD\x1b7\x1b[1;%dr\x1b[%d;1H\x1b[2K", h-1, h)
}

// liftBytes is the footer's lift for a pane of h rows: DECSC, the
// region reset, CUP h, EL 2, DECRC.
func liftBytes(h int) string {
	return fmt.Sprintf("\x1b7\x1b[r\x1b[%d;1H\x1b[2K\x1b8", h)
}

const (
	sentinelStart = ">>> stand-in start"
	sentinelEnd   = ">>> stand-in end"
)

// between returns the stream between the two sentinels (the command's
// own window) and from the end sentinel on.
func between(t *testing.T, raw []byte) (during, after string) {
	t.Helper()
	i := bytes.Index(raw, []byte(sentinelStart))
	j := bytes.Index(raw, []byte(sentinelEnd))
	if i < 0 || j < 0 || j < i {
		t.Fatalf("the sentinels are not both in the pane's bytes (start %d, end %d):\n%s", i, j, term.ShowEscapes(raw))
	}
	return string(raw[i+len(sentinelStart) : j]), string(raw[j:])
}

// sinceStart returns the stream from the start sentinel on (the
// command's window, the end sentinel present or not).
func sinceStart(t *testing.T, raw []byte) string {
	t.Helper()
	i := bytes.Index(raw, []byte(sentinelStart))
	if i < 0 {
		t.Fatalf("the start sentinel is not in the pane's bytes:\n%s", term.ShowEscapes(raw))
	}
	return string(raw[i+len(sentinelStart):])
}

// rowOf finds the first row with the prefix (1-based; 0 when absent).
func rowOf(rows []string, prefix string) int {
	for i, r := range rows {
		if strings.HasPrefix(r, prefix) {
			return i + 1
		}
	}
	return 0
}

// rowsWith lists the rows containing s.
func rowsWith(rows []string, s string) []int {
	var out []int
	for i, r := range rows {
		if strings.Contains(r, s) {
			out = append(out, i+1)
		}
	}
	return out
}

// assertFooterWrites checks the lane's writes in a pane of h rows: the
// arm once, every other write addressing row h between DECSC and
// DECRC, no carriage-return frame, nothing nested; withLift also wants
// the lift present (the end of a run).
func assertFooterWrites(t *testing.T, raw []byte, h int, withLift bool) {
	t.Helper()
	s := string(raw)
	if n := strings.Count(s, armBytes(h)); n != 1 {
		t.Fatalf("the arm for %d rows appears %d times, want 1:\n%s", h, n, term.ShowEscapes(raw))
	}
	writes, plain := escWrites(raw)
	for i, w := range writes {
		if strings.HasPrefix(w, fmt.Sprintf("\x1b[1;%dr\x1b[%d;1H\x1b[2K", h-1, h)) {
			continue // the arm's own
		}
		if !strings.HasPrefix(w, fmt.Sprintf("\x1b[%d;1H\x1b[2K", h)) && !strings.HasPrefix(w, fmt.Sprintf("\x1b[r\x1b[%d;1H\x1b[2K", h)) {
			t.Fatalf("write %d does not address row %d: %q", i, h, term.ShowEscapes([]byte(w)))
		}
		if strings.Contains(w, "\x1b7") || strings.Contains(w, "\x1b8") {
			t.Fatalf("write %d nests a cursor save/restore: %q", i, term.ShowEscapes([]byte(w)))
		}
	}
	if strings.Contains(plain, "\r↷") {
		t.Fatalf("a carriage-return frame survived: %q", term.ShowEscapes([]byte(plain)))
	}
	if withLift && !strings.Contains(s, liftBytes(h)) {
		t.Fatalf("the lift for %d rows is missing:\n%s", h, term.ShowEscapes(raw))
	}
}

// assertNoFooter checks a stream for any footer sequence (a cursor
// save or restore, a scroll region), frame or narration line of the
// wrapper. SGR is not banned: the styled start lines carry it.
func assertNoFooter(t *testing.T, what string, raw []byte) {
	t.Helper()
	s := string(raw)
	for _, banned := range []string{"\x1b7", "\x1b8", "\x1b[r", "↷", "testorama run:"} {
		if strings.Contains(s, banned) {
			t.Fatalf("%s carries %q:\n%s", what, banned, term.ShowEscapes(raw))
		}
	}
	if r := regionRe.FindString(s); r != "" {
		t.Fatalf("%s carries a scroll region %q:\n%s", what, r, term.ShowEscapes(raw))
	}
}

// regionRe matches a DECSTBM with parameters (ESC [ t ; b r).
var regionRe = regexp.MustCompile(`\x1b\[[0-9]+;[0-9]+r`)

// plainBytes returns the bytes outside the cursor save/restore writes.
func plainBytes(raw []byte) []byte {
	_, plain := escWrites(raw)
	return []byte(plain)
}

// firstOutsideWrites is the offset of the first occurrence of marker
// that is not inside a cursor save/restore write (-1 when none).
func firstOutsideWrites(raw []byte, marker string) int {
	s := string(raw)
	from := 0
	for {
		i := strings.Index(s[from:], marker)
		if i < 0 {
			return -1
		}
		i += from
		if !insideWrite(s, i) {
			return i
		}
		from = i + 1
	}
}

// insideWrite reports whether offset off sits inside a cursor
// save/restore write of the stream s.
func insideWrite(s string, off int) bool {
	pos := 0
	for {
		i := strings.Index(s[pos:], "\x1b7")
		if i < 0 {
			return false
		}
		j := strings.Index(s[pos+i:], "\x1b8")
		if j < 0 {
			return false
		}
		if off >= pos+i && off < pos+i+j+2 {
			return true
		}
		pos += i + j + 2
	}
}

// upTo returns raw up to (not including) its first marker.
func upTo(raw []byte, marker string) []byte {
	if i := bytes.Index(raw, []byte(marker)); i >= 0 {
		return raw[:i]
	}
	return raw
}

// assertEndState checks the pane's end: the region is the full screen
// of h rows, the cursor stands on the row after the contract line at
// column 1, and the model met no sequence it could not read.
func assertEndState(t *testing.T, final term.Snapshot, h int, exitCode int) {
	t.Helper()
	if final.Err != nil {
		t.Fatalf("the model refused a sequence: %v", final.Err)
	}
	if top, bot := final.Top, final.Bottom; top != 1 || bot != h {
		t.Fatalf("the region at the end = %d..%d, want the full %d rows", top, bot, h)
	}
	rContract := rowOf(final.Rows, fmt.Sprintf("exit code %d after", exitCode))
	if rContract == 0 {
		t.Fatalf("the contract line is not on screen:\n%s", strings.Join(final.Rows, "\n"))
	}
	// The row after the contract line's: on a pane wide enough for the
	// line that is the next row; a narrow pane wraps it and the cursor
	// lands further down, still at column 1.
	if final.Row <= rContract || final.Col != 1 {
		t.Fatalf("the cursor at the end = %d,%d, want a row below %d at column 1 (after the contract line)", final.Row, final.Col, rContract)
	}
	for _, r := range final.Rows {
		if strings.HasPrefix(r, "↷ uploading") || strings.HasPrefix(r, "↷ waiting") {
			t.Fatalf("a live frame survived the lift: %q", r)
		}
	}
}

// footerRun is the shape every footer cell shares: the stand-in over
// the pane with a pause mid-run.
type footerRun struct {
	*terminalRun
	pz   *pause
	snap term.Snapshot // mid-run, at the pause, a frame on the footer row
}

func startFooterRun(t *testing.T, base string, opts runOpts, sa standinArgs) *footerRun {
	t.Helper()
	pz := newPause(t)
	if opts.dir == "" {
		opts.dir = t.TempDir()
	}
	opts.args = append([]string{python3(t), standinPath(t), opts.dir}, sa.build(pz)...)
	r := startTerminalRun(t, base, opts)
	return &footerRun{terminalRun: r, pz: pz}
}

// atPause waits for the stand-in's pause and for testo on row h (the
// waiting words or a frame).
func (f *footerRun) atPause(t *testing.T, h int) term.Snapshot {
	t.Helper()
	f.pz.waitPaused(t)
	f.snap = f.pty.WaitFor(t, fmt.Sprintf("the footer on row %d", h), 15*time.Second, func(s term.Snapshot) bool {
		return len(s.Rows) >= h && strings.HasPrefix(s.Rows[h-1], "↷")
	})
	return f.snap
}

// finish releases the pause, waits for the exit and returns the final
// snapshot once the contract line landed.
func (f *footerRun) finish(t *testing.T) (final term.Snapshot, exitErr error) {
	t.Helper()
	return f.finishFor(t, "exit code ")
}

// finishFor is finish for a run that ends without the contract line (an
// error path): the snapshot once lastLine landed after the exit.
func (f *footerRun) finishFor(t *testing.T, lastLine string) (final term.Snapshot, exitErr error) {
	t.Helper()
	f.pz.release(t)
	exitErr = f.waitExit(t)
	final = f.pty.WaitFor(t, "the last line "+lastLine, 10*time.Second, func(s term.Snapshot) bool {
		return bytes.Contains(s.Raw, []byte(lastLine))
	})
	return final, exitErr
}

var fastStandin = standinArgs{lines: 6, delay: "0.02", resultsEvery: 2}

// ─── 1.3 the wiring: the wrapped command keeps its terminal ───────────────

// TestE2ETestoRunKeepsTheTerminal (cli, "The wrapped command keeps its
// terminal"): `test -t 1 && test -t 2` holds on a pty and fails under
// pipes (the code propagates, the bytes stream through the tee); a
// redirect of the wrapper's stdout to /dev/null reads as a pipe to the
// command AND keeps the tail tee (the failed run's row carries the
// stdout tail: the wiring on cliTTY alone reds it, /dev/null being a
// character device); a mixed wiring keeps the piped stream's tail and
// hands the command its terminal on stderr.
func TestE2ETestoRunKeepsTheTerminal(t *testing.T) {
	base := startE2EServer(t)

	// On a pty: both streams are the terminal itself.
	r := startTerminalRun(t, base, runOpts{ref: "tty#1", args: []string{"sh", "-c", "test -t 1 && test -t 2"}})
	if code := exitCodeOf(r.waitExit(t)); code != 0 {
		t.Fatalf("test -t 1 && test -t 2 on a pty: exit %d, want 0", code)
	}
	snap := r.pty.WaitFor(t, "the contract line", 10*time.Second, func(s term.Snapshot) bool {
		return bytes.Contains(s.Raw, []byte("exit code "))
	})
	assertEndState(t, snap, termRows, 0)

	// Under pipes: the command sees pipes; its bytes stream through.
	dir := t.TempDir()
	outF := tempFile(t)
	defer outF.Close()
	p := newE2EProc(testoramaBin(t), "run", "--api-url", base, "--project", "e2e-term", "--testrun-ref", "pipe#1",
		"--results-dir", dir, "--format", "text", "--", "sh", "-c", "if test -t 1 && test -t 2; then echo tty; else echo pipe; exit 1; fi")
	p.cmd.Stdout, p.cmd.Stderr = outF, outF
	p.start(t)
	if code := exitCodeOf(waitExit(t, p)); code != 1 {
		t.Fatalf("under pipes the command's exit 1 must propagate, got %d", code)
	}
	out, _ := os.ReadFile(outF.Name())
	if !strings.Contains(string(out), "\npipe\n") {
		t.Fatalf("the command's bytes did not stream through the tail tee: %q", out)
	}

	// The wrapper's stdout on /dev/null: the command sees a pipe (test -t
	// 1 fails), the tail tee stays, and the failed run's row carries the
	// stdout tail.
	r = startTerminalRun(t, base, runOpts{ref: "null#1", stdout: "devnull",
		args: []string{"sh", "-c", "test -t 1 && echo tty || { echo not-a-tty-on-stdout; exit 3; }"}})
	if code := exitCodeOf(r.waitExit(t)); code != 3 {
		t.Fatalf("with stdout on /dev/null the command must read a pipe and exit 3, got %d", code)
	}
	g := runGlobals(t, base, "e2e-term", "null#1")
	if k := kinds(g); k["error"] != 1 || k["stdout"] != 1 {
		t.Fatalf("the failed run's globals with stdout on /dev/null: error=1 stdout=1 wanted, got %v", k)
	}
	if !strings.Contains(bodyOf(g, "stdout"), "not-a-tty-on-stdout") {
		t.Fatalf("the stdout tail does not carry the command's bytes: %q", bodyOf(g, "stdout"))
	}

	// A mixed wiring: stdout a pipe (through the tee), stderr the pty.
	r = startTerminalRun(t, base, runOpts{ref: "mixed#1", stdout: "file",
		args: []string{"sh", "-c", "echo out-line; if test -t 2; then echo stderr-is-a-tty >&2; fi"}})
	if code := exitCodeOf(r.waitExit(t)); code != 0 {
		t.Fatalf("the mixed wiring run: exit %d", code)
	}
	out, _ = os.ReadFile(r.stdout.Name())
	if strings.TrimSpace(string(out)) != "out-line" {
		t.Fatalf("the piped stream's bytes: %q", out)
	}
	snap = r.pty.Snapshot()
	if len(rowsWith(snap.Rows, "stderr-is-a-tty")) == 0 {
		t.Fatalf("the command's stderr did not see the terminal:\n%s", strings.Join(snap.Rows, "\n"))
	}
}

func tempFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "sink")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// ─── the footer cells ─────────────────────────────────────────────────────

// TestE2ETestoRunTerminalFooter (cli, "The footer on an interactive
// terminal", "No frame lands on a row the command wrote", "The last row
// carries the status, the rows above the command's lines" — the first
// stage, "The colour reaches the terminal byte-identical"): the default
// on a fresh pane, the cursor on the first row; both streams the
// terminal itself.
func TestE2ETestoRunTerminalFooter(t *testing.T) {
	base := startE2EServer(t)
	f := startFooterRun(t, base, runOpts{ref: "footer#1"},
		standinArgs{lines: 16, delay: "0.05", resultsEvery: 2, pauseAfter: 8})
	snap := f.atPause(t, termRows)
	raw := snap.Raw
	if !bytes.Contains(raw, []byte(armBytes(termRows))) {
		t.Fatalf("the arm is missing:\n%s", term.ShowEscapes(raw))
	}
	assertFooterWrites(t, raw, termRows, false)
	if !bytes.Contains(raw, []byte("\x1b[31mred\x1b[0m")) || !bytes.Contains(raw, []byte("\x1b[32m")) {
		t.Fatalf("the stand-in's colour did not reach the pane (the command turned it off: a pipe?):\n%s", term.ShowEscapes(raw))
	}
	during := sinceStart(t, raw)
	if strings.Contains(during, "testorama run:") {
		t.Fatalf("a narration line landed while the command ran: %s", term.ShowEscapes([]byte(during)))
	}
	// Mid-run: row 24 alone carries testo; the rows above carry the
	// start lines and the command's lines.
	rows := snap.Rows
	if !strings.HasPrefix(rows[termRows-1], "↷ uploading") {
		t.Fatalf("row 24 mid-run = %q, want a frame", rows[termRows-1])
	}
	for i, r := range rows[:termRows-1] {
		if strings.Contains(r, "↷") {
			t.Fatalf("row %d carries a frame outside the last row: %q", i+1, r)
		}
	}
	for _, want := range []string{"testorama run ", "watching ", "testorama run: project ", "testorama run: testrun "} {
		if rowOf(rows, want) == 0 {
			t.Fatalf("the start line %q is not on screen:\n%s", want, strings.Join(rows, "\n"))
		}
	}
	if rowOf(rows, ">>> stand-in start") == 0 || rowOf(rows, "tests/system/test_filesystem.py") == 0 {
		t.Fatalf("the command's lines are not on screen:\n%s", strings.Join(rows, "\n"))
	}
	if snap.Err != nil {
		t.Fatalf("the model refused a sequence: %v", snap.Err)
	}
	if top, bot := snap.Top, snap.Bottom; top != 1 || bot != termRows-1 {
		t.Fatalf("the region mid-run = %d..%d, want 1..%d", top, bot, termRows-1)
	}
	// The end: the lift before the first end line, the region full, the
	// end lines in order on the fresh row, the cursor after the contract.
	final, exitErr := f.finish(t)
	if code := exitCodeOf(exitErr); code != 0 {
		t.Fatalf("exit %d, want 0: %s", code, term.ShowEscapes(final.Raw))
	}
	rawStr := string(final.Raw)
	lift, summary := strings.Index(rawStr, liftBytes(termRows)), strings.Index(rawStr, "↷ uploaded ")
	if lift < 0 || summary < lift {
		t.Fatalf("the lift must precede the summary: lift %d, summary %d", lift, summary)
	}
	assertFooterWrites(t, final.Raw, termRows, true)
	rows = final.Rows
	rSum, rFin, rExit := rowOf(rows, "↷ uploaded"), rowOf(rows, "testorama run: finish "), rowOf(rows, "testorama run: exit ")
	// The finish line is long and wraps on the pane: the exit line
	// follows it wherever it ends.
	if rSum < 2 || rFin != rSum+1 || rExit <= rFin {
		t.Fatalf("the end lines are not in order (summary %d, finish %d, exit %d):\n%s", rSum, rFin, rExit, strings.Join(rows, "\n"))
	}
	if rows[rSum-2] != "" {
		t.Fatalf("the row above the summary must be the fresh row (empty), got %q", rows[rSum-2])
	}
	assertEndState(t, final, termRows, 0)
}

// TestE2ETestoRunTerminalFooterFromBottomRow: the second stage of D9 —
// the cursor on the LAST row when the wrapper starts (a used terminal:
// the pane filled first). The arm's index and cursor-up keep every
// command line inside the region; without them each lands on the
// footer row and nothing scrolls (the mutant).
func TestE2ETestoRunTerminalFooterFromBottomRow(t *testing.T) {
	base := startE2EServer(t)
	f := startFooterRun(t, base, runOpts{ref: "bottom#1", filler: 40},
		standinArgs{lines: 16, delay: "0.05", resultsEvery: 2, pauseAfter: 8})
	snap := f.atPause(t, termRows)
	rows := snap.Rows
	if !strings.HasPrefix(rows[termRows-1], "↷ uploading") {
		t.Fatalf("row 24 mid-run = %q, want a frame", rows[termRows-1])
	}
	// The arm scrolled the full screen one row (the index) and opened the
	// command inside the region: the filler rows sit above the start
	// lines (what the index left of them), the start lines above the
	// command's first row, the command's lines in order, all above the
	// footer. Nothing of the command landed on row 24.
	rFiller := rowOf(rows, "old screen line")
	rHeader := rowOf(rows, "testorama run ")
	rFirst := rowOf(rows, ">>> stand-in start")
	if rFiller == 0 || rHeader <= rFiller || rFirst <= rHeader || rFirst >= termRows {
		t.Fatalf("the screen must read filler, start lines, command, footer (filler %d, header %d, sentinel %d):\n%s",
			rFiller, rHeader, rFirst, strings.Join(rows, "\n"))
	}
	last := rFirst
	for _, name := range []string{"tests/system/test_filesystem.py", "tests/system/test_system_tasks.py", "tests/HSAvantgardeAppHeadDetection"} {
		r := rowOf(rows, name)
		if r <= last || r >= termRows {
			t.Fatalf("the command's line %s is not in order above the footer (row %d, after %d):\n%s", name, r, last, strings.Join(rows, "\n"))
		}
		last = r
	}
	final, exitErr := f.finish(t)
	if code := exitCodeOf(exitErr); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	assertFooterWrites(t, final.Raw, termRows, true)
	assertEndState(t, final, termRows, 0)
}

// TestE2ETestoRunTerminalStdoutUntouched (cli, "The footer never touches
// stdout"): with the wrapper's stdout on its own file, the file carries
// the command's bytes alone — the same bytes the stand-in writes under a
// pipe — and no footer byte; the footer draws on stderr's terminal.
func TestE2ETestoRunTerminalStdoutUntouched(t *testing.T) {
	base := startE2EServer(t)
	f := startFooterRun(t, base, runOpts{ref: "stdout#1", stdout: "file"}, fastStandin)
	final, exitErr := f.finish(t)
	if code := exitCodeOf(exitErr); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	if !bytes.Contains(final.Raw, []byte(armBytes(termRows))) {
		t.Fatalf("the footer was not drawn on stderr:\n%s", term.ShowEscapes(final.Raw))
	}
	got, err := os.ReadFile(f.stdout.Name())
	if err != nil {
		t.Fatal(err)
	}
	// The reference: the stand-in alone under a pipe, the same arguments.
	ref := e2eCommand(python3(t), standinPath(t), f.dir)
	ref.Args = append(ref.Args, fastStandin.build(nil)...)
	refOut := &bytes.Buffer{}
	ref.Stdout = refOut
	if err := ref.Run(); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, refOut.Bytes()) {
		t.Fatalf("stdout differs from the command's own bytes under a pipe:\n got %q\nwant %q", got, refOut.Bytes())
	}
	for _, banned := range []string{"\x1b7", "↷", "testorama run"} {
		if bytes.Contains(got, []byte(banned)) {
			t.Fatalf("stdout carries %q", banned)
		}
	}
}

// TestE2ETestoRunTerminalSilenceByFlagAndEnv (cli, "Silence on a
// terminal"): --progress off and TESTORAMA_PROGRESS=off: between the
// sentinels the pane carries only the command's bytes; the signal
// notice (SIGTERM, ignored by the stand-in) is held and prints after
// the end sentinel, before the summary, on the fresh row. A held line
// printed while the command runs reds it (the mutant).
func TestE2ETestoRunTerminalSilenceByFlagAndEnv(t *testing.T) {
	base := startE2EServer(t)
	for _, tc := range []struct {
		name  string
		flags []string
		env   []string
	}{
		{"flag", []string{"--progress", "off"}, nil},
		{"env", nil, []string{"TESTORAMA_PROGRESS=off"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := startFooterRun(t, base, runOpts{ref: "off-" + tc.name, flags: tc.flags, env: tc.env},
				standinArgs{lines: 12, delay: "0.05", resultsEvery: 2, pauseAfter: 6, ignoreSignals: true})
			f.pz.waitPaused(t)
			_ = f.proc.cmd.Process.Signal(syscall.SIGTERM)
			time.Sleep(500 * time.Millisecond) // long enough for a wrongly printed notice to land
			snap := f.pty.Snapshot()
			assertNoFooter(t, "the pane while the command runs under silence", []byte(sinceStart(t, snap.Raw)))
			final, exitErr := f.finish(t)
			if code := exitCodeOf(exitErr); code != 0 {
				t.Fatalf("exit %d, want 0 (the stand-in ignored the signal)", code)
			}
			_, after := between(t, final.Raw)
			assertNoFooter(t, "the scrolling rows after the command under silence, before the held line",
				plainBytes(upTo([]byte(after), "testorama run: signal")))
			iSig, iSum, iFin := strings.Index(after, "testorama run: signal message=forwarding terminated"),
				strings.Index(after, "↷ uploaded "), strings.Index(after, "testorama run: finish ")
			if iSig < 0 || iSum < 0 || iFin < 0 || iSig >= iSum || iSum >= iFin {
				t.Fatalf("the held line must print after the end sentinel and before the summary (signal %d, summary %d, finish %d):\n%s",
					iSig, iSum, iFin, term.ShowEscapes(final.Raw))
			}
			rows := final.Rows
			rEnd := rowOf(rows, sentinelEnd)
			if rEnd == 0 || rows[rEnd] != "" || !strings.HasPrefix(rows[rEnd+1], "testorama run: signal") {
				t.Fatalf("the end lines must open on a fresh row after the sentinel (row %d = %q, row %d = %q):\n%s",
					rEnd+1, rows[rEnd], rEnd+2, rows[rEnd+1], strings.Join(rows, "\n"))
			}
			assertEndState(t, final, termRows, 0)
		})
	}
}

// TestE2ETestoRunTerminalNarrationUnderFooter (cli, "Narration during
// the run"): under the footer the signal notice takes row 24 until the
// next frame, nothing lands in the scrolling rows, and the line prints
// after the end sentinel, before the summary.
func TestE2ETestoRunTerminalNarrationUnderFooter(t *testing.T) {
	base := startE2EServer(t)
	// No results before the pause: no frame can repaint over the notice.
	f := startFooterRun(t, base, runOpts{ref: "narr#1"},
		standinArgs{lines: 14, delay: "0.05", resultsEvery: 2, resultsFrom: 7, pauseAfter: 6, ignoreSignals: true})
	f.pz.waitPaused(t)
	_ = f.pty.WaitFor(t, "the waiting frame on row 24", 10*time.Second, func(s term.Snapshot) bool {
		return len(s.Rows) >= termRows && strings.HasPrefix(s.Rows[termRows-1], "↷ waiting")
	})
	_ = f.proc.cmd.Process.Signal(syscall.SIGTERM)
	snap := f.pty.WaitFor(t, "the notice on row 24", 10*time.Second, func(s term.Snapshot) bool {
		return len(s.Rows) >= termRows && strings.HasPrefix(s.Rows[termRows-1], "testorama run: signal")
	})
	for i, r := range snap.Rows[:termRows-1] {
		if strings.Contains(r, "forwarding") {
			t.Fatalf("the notice landed in the scrolling rows (row %d): %q", i+1, r)
		}
	}
	if !strings.Contains(snap.Rows[termRows-1], "forwarding terminated to the command") {
		t.Fatalf("row 24 = %q, want the notice", snap.Rows[termRows-1])
	}
	// The next frame repaints over the notice.
	f.pz.release(t)
	snap = f.pty.WaitFor(t, "a frame over the notice", 15*time.Second, func(s term.Snapshot) bool {
		return len(s.Rows) >= termRows && strings.HasPrefix(s.Rows[termRows-1], "↷ uploading")
	})
	final, exitErr := f.finish(t)
	if code := exitCodeOf(exitErr); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	_, after := between(t, final.Raw)
	assertNoFooter(t, "the scrolling rows after the command under the footer, before the held line",
		plainBytes(upTo([]byte(after), "testorama run: signal")))
	iSig, iSum := strings.Index(after, "testorama run: signal message=forwarding terminated"), strings.Index(after, "↷ uploaded ")
	if iSig < 0 || iSum < 0 || iSig > iSum {
		t.Fatalf("the notice must print after the end sentinel and before the summary (signal %d, summary %d)", iSig, iSum)
	}
	assertEndState(t, final, termRows, 0)
}

// TestE2ETestoRunTerminalFreshRow (cli, "The end lines open on a fresh
// row"): with the command's last byte a newline, one empty row separates
// the sentinel's row from the summary; without it, the summary opens on
// the row right below the sentinel's.
func TestE2ETestoRunTerminalFreshRow(t *testing.T) {
	base := startE2EServer(t)
	for _, tc := range []struct {
		name     string
		newline  bool
		emptyRow bool
	}{
		{"last-byte-newline", true, true},
		{"no-final-newline", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sa := fastStandin
			sa.noFinalNewline = !tc.newline
			f := startFooterRun(t, base, runOpts{ref: "fresh-" + tc.name}, sa)
			final, exitErr := f.finish(t)
			if code := exitCodeOf(exitErr); code != 0 {
				t.Fatalf("exit %d, want 0", code)
			}
			rows := final.Rows
			rEnd := rowOf(rows, sentinelEnd)
			rSum := rowOf(rows, "↷ uploaded")
			if rEnd == 0 || rSum == 0 {
				t.Fatalf("the sentinel (%d) or the summary (%d) row is missing:\n%s", rEnd, rSum, strings.Join(rows, "\n"))
			}
			want := rEnd + 1
			if tc.emptyRow {
				want = rEnd + 2
			}
			if rSum != want {
				t.Fatalf("the summary row = %d, want %d:\n%s", rSum, want, strings.Join(rows, "\n"))
			}
		})
	}
}

// TestE2ETestoRunTerminalFallbacks (cli, "The footer falls back to
// nothing where it cannot be drawn"): a dumb or unset TERM, a pane
// under the floor (9 rows, 19 columns), an unknown size, CI without
// --progress on, and --progress off over all of them: no footer
// sequence anywhere, the end lines still print (the run reads as
// silence on a terminal); --progress on under CI on a terminal draws
// the footer. The fallback check dropped (CI, or dumb) reds it.
func TestE2ETestoRunTerminalFallbacks(t *testing.T) {
	base := startE2EServer(t)
	t.Run("dumb", func(t *testing.T) { fallbackCell(t, base, runOpts{ref: "fb-dumb", env: []string{"TERM=dumb"}}, false) })
	t.Run("term-unset", func(t *testing.T) { fallbackCell(t, base, runOpts{ref: "fb-unset", env: []string{"TERM="}}, false) })
	t.Run("short", func(t *testing.T) { fallbackCell(t, base, runOpts{ref: "fb-short", rows: 9, cols: 83}, false) })
	t.Run("narrow", func(t *testing.T) { fallbackCell(t, base, runOpts{ref: "fb-narrow", rows: 24, cols: 19}, false) })
	t.Run("unknown-size", func(t *testing.T) { fallbackCell(t, base, runOpts{ref: "fb-unknown", rows: -1, cols: -1}, false) })
	t.Run("ci", func(t *testing.T) { fallbackCell(t, base, runOpts{ref: "fb-ci", env: []string{"CI=true"}}, false) })
	t.Run("off", func(t *testing.T) {
		fallbackCell(t, base, runOpts{ref: "fb-off", flags: []string{"--progress", "off"}}, false)
	})
	t.Run("ci-on", func(t *testing.T) {
		fallbackCell(t, base, runOpts{ref: "fb-ci-on", env: []string{"CI=true"}, flags: []string{"--progress", "on"}}, true)
	})

	// --progress on with stderr on a FILE: nothing drawn, today's line
	// mode byte for byte (never a scroll region in a file).
	t.Run("file-on", func(t *testing.T) {
		errF := tempFile(t)
		defer errF.Close()
		dir := t.TempDir()
		args := []string{"run", "--api-url", base, "--project", "e2e-term", "--testrun-ref", "fb-file-on",
			"--results-dir", dir, "--format", "text", "--progress", "on", "--", python3(t), standinPath(t), dir}
		p := newE2EProc(testoramaBin(t), append(args, fastStandin.build(nil)...)...)
		p.cmd.Stdout, p.cmd.Stderr = tempFile(t), errF
		p.start(t)
		if code := exitCodeOf(waitExit(t, p)); code != 0 {
			errOut, _ := os.ReadFile(errF.Name())
			t.Fatalf("exit %d, want 0; stderr:\n%s", code, errOut)
		}
		errOut, _ := os.ReadFile(errF.Name())
		for _, banned := range []string{"\x1b", "\r", "↷ uploading", "batch files="} {
			if strings.Contains(string(errOut), banned) {
				t.Fatalf("--progress on with stderr on a file carries %q:\n%s", banned, errOut)
			}
		}
		if !strings.Contains(string(errOut), "testorama run: uploaded ") {
			t.Fatalf("the off-terminal summary is missing:\n%s", errOut)
		}
	})
}

// fallbackCell runs the stand-in under the given options and asserts
// the footer's presence (want) or its absence: in its absence no footer
// sequence lands anywhere and the end lines still print.
func fallbackCell(t *testing.T, base string, opts runOpts, want bool) {
	t.Helper()
	h := opts.rows
	if h <= 0 {
		h = termRows
	}
	f := startFooterRun(t, base, opts, fastStandin)
	final, exitErr := f.finish(t)
	if code := exitCodeOf(exitErr); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	raw := final.Raw
	if want {
		if !bytes.Contains(raw, []byte(armBytes(h))) {
			t.Fatalf("the footer was not drawn:\n%s", term.ShowEscapes(raw))
		}
		assertEndState(t, final, h, 0)
		return
	}
	// Between the sentinels: only the command's bytes (a line of the tail
	// flush after the end sentinel is an end line, printing at once).
	during, _ := between(t, raw)
	assertNoFooter(t, "the command's window under a fallback", []byte(during))
	// The styled contract line carries SGR around the code: the modelled
	// rows read plain.
	if !bytes.Contains(raw, []byte("↷ uploaded ")) || rowOf(final.Rows, "exit code 0 after") == 0 {
		t.Fatalf("the end lines must still print under a fallback:\n%s", term.ShowEscapes(raw))
	}
	if opts.rows < 0 {
		return // the unsized pty's model is nominal: no row is claimed
	}
	assertEndState(t, final, h, 0)
}

// TestE2ETestoRunTerminalResize (cli, "The footer follows a resize"):
// the pane grows from 24 to 30 rows while the command runs; the kernel's
// SIGWINCH reaches the wrapper (the pty is its controlling terminal),
// the footer is lifted with 24 and armed again with 30, the frame lands
// on row 30 and the final lift addresses row 30. A height read once
// reds it (the mutant).
func TestE2ETestoRunTerminalResize(t *testing.T) {
	base := startE2EServer(t)
	f := startFooterRun(t, base, runOpts{ref: "resize#1"},
		standinArgs{lines: 16, delay: "0.05", resultsEvery: 2, pauseAfter: 8})
	_ = f.atPause(t, termRows)
	f.pty.Resize(t, 30, termCols)
	snap := f.pty.WaitFor(t, "the re-arm for 30 rows", 10*time.Second, func(s term.Snapshot) bool {
		return bytes.Contains(s.Raw, []byte(armBytes(30)))
	})
	iLift, iRearm := bytes.Index(snap.Raw, []byte(liftBytes(termRows))), bytes.Index(snap.Raw, []byte(armBytes(30)))
	if iLift < 0 || iRearm < 0 || iLift > iRearm {
		t.Fatalf("the resize must lift with the height the footer was armed with (24), then arm with 30 (lift %d, re-arm %d):\n%s",
			iLift, iRearm, term.ShowEscapes(snap.Raw))
	}
	if !strings.HasPrefix(snap.Rows[29], "↷") || snap.Top != 1 || snap.Bottom != 29 {
		t.Fatalf("after the resize: row 30 = %q, region %d..%d", snap.Rows[29], snap.Top, snap.Bottom)
	}
	final, exitErr := f.finish(t)
	if code := exitCodeOf(exitErr); code != 0 {
		t.Fatalf("exit %d, want 0", code)
	}
	writes, _ := escWrites(final.Raw)
	if !strings.HasPrefix(writes[len(writes)-1], "\x1b[r\x1b[30;1H\x1b[2K") {
		t.Fatalf("the final lift must address row 30: %q", term.ShowEscapes([]byte(writes[len(writes)-1])))
	}
	assertEndState(t, final, 30, 0)
}

// TestE2ETestoRunTerminalSignalRestoration (cli, "The terminal is
// restored after a signal"): SIGINT and SIGTERM reach the command (it
// dies with 128+signal), and after it exits the stream carries the
// region reset before the first end line; the model ends with the full
// screen as its region and the cursor on the row after the last end
// line. The restoration on the happy path alone reds it.
func TestE2ETestoRunTerminalSignalRestoration(t *testing.T) {
	base := startE2EServer(t)
	for _, tc := range []struct {
		name string
		sig  syscall.Signal
		code int
	}{
		{"sigint", syscall.SIGINT, 130},
		{"sigterm", syscall.SIGTERM, 143},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := startFooterRun(t, base, runOpts{ref: "sig-" + tc.name},
				standinArgs{lines: 16, delay: "0.05", resultsEvery: 2, pauseAfter: 8})
			_ = f.atPause(t, termRows)
			_ = f.proc.cmd.Process.Signal(tc.sig)
			final, exitErr := f.finish(t)
			if code := exitCodeOf(exitErr); code != tc.code {
				t.Fatalf("the forwarded signal must end the command with %d, got %d:\n%s", tc.code, code, term.ShowEscapes(final.Raw))
			}
			raw := string(final.Raw)
			lift, firstEnd := strings.Index(raw, liftBytes(termRows)), firstOutsideWrites(final.Raw, "testorama run: signal message=forwarding")
			if lift < 0 || firstEnd < 0 || lift > firstEnd {
				t.Fatalf("the region reset must precede the first end line (lift %d, first end line %d):\n%s", lift, firstEnd, term.ShowEscapes(final.Raw))
			}
			assertEndState(t, final, termRows, tc.code)
		})
	}
}

// TestE2ETestoRunTerminalRestoredWhenTheFinishFails: the error path
// after the command ran (the finish answers 400 through a proxy that
// fronts the real server): the deferred settle lifts the footer before
// the error line main prints, the fresh row and the held lines land,
// and the terminal ends with the full screen as its region. The
// restoration on the happy path alone reds it (the mutant: the region
// stays set at the end).
func TestE2ETestoRunTerminalRestoredWhenTheFinishFails(t *testing.T) {
	base := startE2EServer(t)
	target, err := url.Parse(base)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = stripForwardedTransport{http.DefaultTransport}
	finFailing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/finish") {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"status":400,"error":"test-injected","message":"server gone"}`))
			return
		}
		proxy.ServeHTTP(w, r)
	}))
	t.Cleanup(finFailing.Close)
	f := startFooterRun(t, finFailing.URL, runOpts{ref: "finfail#1", project: "e2e-finfail"},
		standinArgs{lines: 10, delay: "0.03", resultsEvery: 2, pauseAfter: 5})
	_ = f.atPause(t, termRows)
	final, exitErr := f.finishFor(t, "testo run: finish:")
	if code := exitCodeOf(exitErr); code != 1 {
		t.Fatalf("a failed finish must exit 1, got %d:\n%s", code, term.ShowEscapes(final.Raw))
	}
	raw := string(final.Raw)
	lift := strings.Index(raw, liftBytes(termRows))
	errLine := strings.Index(raw, "testo run: finish:")
	if lift < 0 || errLine < 0 || lift > errLine {
		t.Fatalf("the lift must precede the error line (lift %d, error line %d):\n%s", lift, errLine, term.ShowEscapes(final.Raw))
	}
	assertFooterWrites(t, final.Raw, termRows, true)
	if final.Err != nil {
		t.Fatalf("the model refused a sequence: %v", final.Err)
	}
	if top, bot := final.Top, final.Bottom; top != 1 || bot != termRows {
		t.Fatalf("the region at the end = %d..%d, want the full screen (the error path must lift the footer)", top, bot)
	}
	// main's error line (styled: the program's name carries SGR).
	errRows := rowsWith(final.Rows, "testo run: finish:")
	if len(errRows) == 0 || final.Row <= errRows[0] || final.Col != 1 {
		t.Fatalf("the cursor at the end = %d,%d; the error line's rows %v", final.Row, final.Col, errRows)
	}
	for _, r := range final.Rows {
		if strings.HasPrefix(r, "↷") {
			t.Fatalf("a frame survived the lift: %q", r)
		}
	}
}

// ─── 5.4 the capture under each wiring ────────────────────────────────────

// runGlobals fetches a run's globals section.
func runGlobals(t *testing.T, base, project, ref string) model.RunGlobalsSection {
	t.Helper()
	run := e2eTestRunByRef(t, base, project, ref)
	resp, err := http.Get(base + "/api/v1/projects/" + project + "/testruns/" + run.ID + "/artifacts")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var out struct {
		Data model.RunGlobalsSection `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("the globals section: %v: %s", err, body)
	}
	return out.Data
}

func kinds(g model.RunGlobalsSection) map[string]int {
	out := map[string]int{}
	for _, a := range g.Artifacts {
		out[string(a.Kind)]++
	}
	return out
}

func bodyOf(g model.RunGlobalsSection, kind string) string {
	for _, a := range g.Artifacts {
		if string(a.Kind) == kind {
			return a.Body
		}
	}
	return ""
}

// TestE2ETestoRunCaptureUnderEachWiring (cli, "The failure capture under
// each wiring"; storage, "The capture under a pipe is unchanged"): a
// failing command's globals — both tails under pipes, the error alone on
// a terminal on both streams, the piped stream's tail under a mixed
// wiring.
func TestE2ETestoRunCaptureUnderEachWiring(t *testing.T) {
	base := startE2EServer(t)
	failing := standinArgs{lines: 4, delay: "0", resultsEvery: 0, exit: 3, stderrText: "stand-in stderr line"}

	// Both streams on the terminal: the error alone.
	ttyDir := t.TempDir()
	r := startTerminalRun(t, base, runOpts{ref: "cap-tty", dir: ttyDir, args: append([]string{python3(t), standinPath(t), ttyDir}, failing.build(nil)...)})
	if code := exitCodeOf(r.waitExit(t)); code != 3 {
		t.Fatalf("exit %d, want 3", code)
	}
	g := runGlobals(t, base, "e2e-term", "cap-tty")
	if k := kinds(g); k["error"] != 1 || k["stdout"] != 0 || k["stderr"] != 0 {
		t.Fatalf("on a terminal on both streams the error alone is captured, got %v", k)
	}
	if !strings.Contains(bodyOf(g, "error"), "command exited with code 3") {
		t.Fatalf("the error global = %q", bodyOf(g, "error"))
	}

	// Under pipes: both tails, exactly the command's bytes.
	dir := t.TempDir()
	outF := tempFile(t)
	defer outF.Close()
	errF := tempFile(t)
	defer errF.Close()
	p := newE2EProc(testoramaBin(t), append([]string{"run", "--api-url", base, "--project", "e2e-term", "--testrun-ref", "cap-pipe",
		"--results-dir", dir, "--format", "text", "--", python3(t), standinPath(t), dir}, failing.build(nil)...)...)
	p.cmd.Stdout, p.cmd.Stderr = outF, errF
	p.start(t)
	if code := exitCodeOf(waitExit(t, p)); code != 3 {
		t.Fatalf("exit %d, want 3", code)
	}
	g = runGlobals(t, base, "e2e-term", "cap-pipe")
	if k := kinds(g); k["error"] != 1 || k["stdout"] != 1 || k["stderr"] != 1 {
		t.Fatalf("under pipes both tails and the error are captured, got %v", k)
	}
	stdoutTail, stderrTail := bodyOf(g, "stdout"), bodyOf(g, "stderr")
	if !strings.Contains(stdoutTail, ">>> stand-in end") || !strings.Contains(stderrTail, "stand-in stderr line") {
		t.Fatalf("the tails do not carry the command's bytes: stdout %q, stderr %q", stdoutTail, stderrTail)
	}

	// A mixed wiring: stdout a pipe (its tail kept), stderr the terminal.
	mixDir := t.TempDir()
	r = startTerminalRun(t, base, runOpts{ref: "cap-mixed", stdout: "file", dir: mixDir,
		args: append([]string{python3(t), standinPath(t), mixDir}, failing.build(nil)...)})
	if code := exitCodeOf(r.waitExit(t)); code != 3 {
		t.Fatalf("exit %d, want 3", code)
	}
	g = runGlobals(t, base, "e2e-term", "cap-mixed")
	if k := kinds(g); k["error"] != 1 || k["stdout"] != 1 || k["stderr"] != 0 {
		t.Fatalf("a mixed wiring keeps the piped stream's tail alone, got %v", k)
	}
}
