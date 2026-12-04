package main

// compile_slot_test.go — THE PIN of the compile slot (openspec
// add-compile-slot, design R-C4; the owner's ruling of 2026-12-03). The
// test runs scripts/compile-slot.sh DIRECTLY and never through just:
// the justfile exports TMPDIR unconditionally, and the real ~/.tmp-ci
// slots belong to real lanes. The slot directory is a private one
// (TESTORAMA_COMPILE_SLOT_DIR=t.TempDir()), the holders hold on a fact
// (each waits for its release file; never a bare sleep), the waiter's
// wait is read from its own output line, and the slot it takes is the
// one the test released: B, not A. The pin sets TESTORAMA_COMPILE_SLOTS=1
// itself: run through `just testf`, this test process sits INSIDE a
// compile slot and inherited the script's exported 0 (the never-nests
// guard), which would make every taker here exec at once.
//
// The cap's half of R-C4 (the exports, the dry run's env line, the
// wrappers' recipes) lives in cap_test.go.

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// compileSlotScript is the slot script, relative to this package's
// directory (go test's working directory).
const compileSlotScript = "../../scripts/compile-slot.sh"

// slotHolderBody is a holder's command: it holds on a FACT (its release
// file), then writes what the slot script exported into its marker.
const slotHolderBody = `while [ ! -e "$1" ]; do sleep 0.02; done; echo "${TESTORAMA_COMPILE_SLOTS:-unset}" >"$2"`

// slotTakerBody is a taker's command: one marker file, written the
// moment it runs.
const slotTakerBody = `: >"$1"`

// slotGuestBody is the command of a run that must start AT ONCE and
// then keep its slot: its marker first (the proof it started), then the
// wait for its release file.
const slotGuestBody = `: >"$2"; while [ ! -e "$1" ]; do sleep 0.02; done`

// The bounds: generous against a loaded box, never a timing assertion
// of their own (the facts are the lines and the markers).
const (
	slotTakeWithin  = 15 * time.Second
	slotPollBound   = 15 * time.Second // one poll round of the script is a second
	slotExitWithin  = 15 * time.Second
	slotTick        = 20 * time.Millisecond
	slotAtOnceBound = 5 * time.Second
)

// slotBash skips, naming the reason, without bash or flock.
func slotBash(t *testing.T) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("compile slot pin: bash is not on PATH (%v)", err)
	}
	if _, err := exec.LookPath("flock"); err != nil {
		t.Skipf("compile slot pin: flock is not on PATH (%v); the slot script runs unslotted there", err)
	}
	return bash
}

// slotEnv is the child's environment: the private slot directory and
// the mode, both AFTER the inherited environment (os/exec keeps the
// last entry of a name, so these win over a TESTORAMA_COMPILE_SLOTS=0
// this test inherited from the slot it runs inside).
func slotEnv(mode, dir string) []string {
	return append(os.Environ(), "TESTORAMA_COMPILE_SLOT_DIR="+dir, "TESTORAMA_COMPILE_SLOTS="+mode)
}

// slotProc is one started compile-slot.sh run with its output captured.
type slotProc struct {
	name    string
	cmd     *exec.Cmd
	mu      sync.Mutex
	out     []string
	exitErr error // written under mu before done is closed
	done    chan struct{}
}

// startSlotProc starts `bash <script> [argv...]`: the argv is what the
// slot ends up exec'ing (argv[0] is looked up by the caller).
func startSlotProc(t *testing.T, name string, env []string, argv ...string) *slotProc {
	t.Helper()
	bash := slotBash(t)
	full := append([]string{bash, compileSlotScript}, argv...)
	cmd := exec.Command(full[0], full[1:]...) //nolint:gosec // G204: the pin starts the repository's own slot script on a fixed argv; no untrusted input
	cmd.Env = env
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("%s: stdout pipe: %v", name, err)
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("%s: start: %v", name, err)
	}
	p := &slotProc{name: name, cmd: cmd, done: make(chan struct{})}
	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			p.addLine(sc.Text())
		}
		err := cmd.Wait() // after the pipe's EOF: Wait closes it
		p.mu.Lock()
		for _, ln := range strings.Split(strings.TrimSpace(stderr.String()), "\n") {
			if ln != "" {
				p.out = append(p.out, ln)
			}
		}
		p.exitErr = err
		p.mu.Unlock()
		close(p.done)
	}()
	t.Cleanup(func() {
		select {
		case <-p.done:
		default:
			_ = p.cmd.Process.Kill()
			select {
			case <-p.done:
			case <-time.After(slotExitWithin):
				t.Errorf("%s: did not end after Kill", name)
			}
		}
	})
	return p
}

func (p *slotProc) addLine(ln string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.out = append(p.out, ln)
}

// lines is a snapshot of the output so far.
func (p *slotProc) lines() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.out...)
}

// waitLine returns the first output line holding sub, failing when the
// process ends without it or the bound passes.
func (p *slotProc) waitLine(t *testing.T, sub string, within time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(within)
	for {
		for _, ln := range p.lines() {
			if strings.Contains(ln, sub) {
				return ln
			}
		}
		select {
		case <-p.done:
			p.mu.Lock()
			err := p.exitErr
			p.mu.Unlock()
			t.Fatalf("%s: ended (%v) without a line holding %q; output:\n  %s", p.name, err, sub, strings.Join(p.lines(), "\n  "))
		default:
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: no line holding %q within %v; output:\n  %s", p.name, sub, within, strings.Join(p.lines(), "\n  "))
		}
		time.Sleep(slotTick)
	}
}

// waitExit waits for the end and returns the exit error (nil = 0).
func (p *slotProc) waitExit(t *testing.T, within time.Duration) error {
	t.Helper()
	select {
	case <-p.done:
		p.mu.Lock()
		defer p.mu.Unlock()
		return p.exitErr
	case <-time.After(within):
		t.Fatalf("%s: still running after %v; output:\n  %s", p.name, within, strings.Join(p.lines(), "\n  "))
		return nil
	}
}

// pid is the script's pid, the pid the holder wrote into its slot file
// (the script execs its command, so the number is the command's own).
func (p *slotProc) pid() int { return p.cmd.Process.Pid }

// exitCode is an ended process's exit code (-1 when err is no exit).
func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// tookSlot reads the slot number off a take line.
func tookSlot(t *testing.T, line string) int {
	t.Helper()
	f := strings.Fields(line)
	if len(f) < 5 || f[1] != "took" || f[2] != "slot" || f[4] != "of" {
		t.Fatalf("not a take line: %q", line)
	}
	n, err := strconv.Atoi(f[3])
	if err != nil || n < 1 || n > 2 {
		t.Fatalf("take line names no slot 1 or 2: %q", line)
	}
	return n
}

// slotHolder is a holder the test started: its process, its release
// file (written to let it end), its marker (written when it holds no
// more) and the slot it took.
type slotHolder struct {
	*slotProc
	release, marker string
	slot            int
}

// startSlotHolder starts a holder: it takes a slot, then holds until
// its release file appears.
func startSlotHolder(t *testing.T, name string, env []string, bash, dir string) slotHolder {
	t.Helper()
	h := slotHolder{
		release: filepath.Join(dir, "release-"+name),
		marker:  filepath.Join(dir, "marker-"+name),
	}
	h.slotProc = startSlotProc(t, name, env, bash, "-c", slotHolderBody, name, h.release, h.marker)
	h.slot = tookSlot(t, h.waitLine(t, "compile-slot: took slot ", slotTakeWithin))
	return h
}

// free lets a holder end (writes its release file).
func (h slotHolder) free(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(h.release, []byte("go\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// startSlotTaker starts a taker: the slot script around a command that
// writes one marker the moment it runs.
func startSlotTaker(t *testing.T, name string, env []string, bash, dir string) (*slotProc, string) {
	t.Helper()
	marker := filepath.Join(dir, "marker-"+name)
	return startSlotProc(t, name, env, bash, "-c", slotTakerBody, name, marker), marker
}

// waitLineNamesHolders pins the waiter's one wait line: both slots
// taken, each named with its holder's pid, in slot order.
func waitLineNamesHolders(t *testing.T, p *slotProc, holderOf map[int]int) {
	t.Helper()
	got := p.waitLine(t, "compile-slot: waiting: both slots taken (", slotTakeWithin)
	want := fmt.Sprintf("compile-slot: waiting: both slots taken (slot 1: holder %d; slot 2: holder %d); taking whichever is released first",
		holderOf[1], holderOf[2])
	if got != want {
		t.Fatalf("wait line:\n  got  %q\n  want %q", got, want)
	}
}

// waitMarker polls for a marker file and returns how long it took.
func waitMarker(t *testing.T, path string, within time.Duration) time.Duration {
	t.Helper()
	start := time.Now()
	deadline := start.Add(within)
	for {
		if _, err := os.Stat(path); err == nil {
			return time.Since(start)
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s absent within %v", path, within)
		}
		time.Sleep(slotTick)
	}
}

// assertNoMarker fails when the marker exists.
func assertNoMarker(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); err == nil {
		t.Fatalf("%s exists: the command ran", path)
	}
}

// markerText is the marker's content, trimmed.
func markerText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // G304: the pin's own marker under t.TempDir()
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return strings.TrimSpace(string(b))
}

// TestCompileSlotThirdTakerWaitsAndTakesReleasedFirst is R-C4's list:
// holders A and B on a fact; the third taker waits, on its wait line
// naming both pids, with its marker absent; a fourth run with
// TESTORAMA_COMPILE_SLOTS=0 starts at once; B (not A) is released and
// the waiter takes B's slot within the poll bound.
func TestCompileSlotThirdTakerWaitsAndTakesReleasedFirst(t *testing.T) {
	bash := slotBash(t)
	dir := t.TempDir()
	env := slotEnv("1", dir)

	// Holders A and B: two slots, two distinct numbers.
	a := startSlotHolder(t, "A", env, bash, dir)
	t.Logf("A (pid %d) took slot %d", a.pid(), a.slot)
	b := startSlotHolder(t, "B", env, bash, dir)
	t.Logf("B (pid %d) took slot %d", b.pid(), b.slot)
	if a.slot == b.slot {
		t.Fatalf("A and B share slot %d", a.slot)
	}

	// The third taker waits: its line names each holder's pid, and its
	// command has not run.
	c, markerC := startSlotTaker(t, "C", env, bash, dir)
	waitLineNamesHolders(t, c, map[int]int{a.slot: a.pid(), b.slot: b.pid()})
	assertNoMarker(t, markerC)

	// The fourth run, with the slot off, starts at once while both
	// slots are held: no wait line, no take line.
	d, markerD := startSlotTaker(t, "D", slotEnv("0", dir), bash, dir)
	waitMarker(t, markerD, slotAtOnceBound)
	if err := d.waitExit(t, slotExitWithin); err != nil {
		t.Fatalf("D: %v; output:\n  %s", err, strings.Join(d.lines(), "\n  "))
	}
	for _, ln := range d.lines() {
		if strings.Contains(ln, "compile-slot:") {
			t.Fatalf("the opt-out must print nothing; D printed %q", ln)
		}
	}
	assertNoMarker(t, markerC)

	// B is released, not A: the waiter takes B's slot within the bound.
	// A keeps its slot throughout.
	b.free(t)
	if err := b.waitExit(t, slotExitWithin); err != nil {
		t.Fatalf("B: %v", err)
	}
	took := waitMarker(t, markerC, slotPollBound)
	t.Logf("C took slot %d %v after B's release", b.slot, took)
	assertNoMarker(t, a.marker)
	if got := tookSlot(t, c.waitLine(t, "compile-slot: took slot ", slotTakeWithin)); got != b.slot {
		t.Fatalf("C took slot %d, want B's slot %d", got, b.slot)
	}
	if err := c.waitExit(t, slotExitWithin); err != nil {
		t.Fatalf("C: %v", err)
	}

	// A is released last: what it saw is the never-nests export.
	a.free(t)
	if err := a.waitExit(t, slotExitWithin); err != nil {
		t.Fatalf("A: %v", err)
	}
	if got := markerText(t, a.marker); got != "0" {
		t.Fatalf("A saw TESTORAMA_COMPILE_SLOTS=%q, want the exported 0", got)
	}
}

// TestCompileSlotNeverNests pins the scenario "A gate inside the slot":
// a command the slot runs starts the script again; the inner take is
// none (one take line, no wait line, the inner command runs while the
// other slot is held too), and a third taker's wait line names the
// OUTER pid as its slot's holder.
func TestCompileSlotNeverNests(t *testing.T) {
	bash := slotBash(t)
	dir := t.TempDir()
	env := slotEnv("1", dir)

	a := startSlotHolder(t, "A", env, bash, dir)

	// E: the outer take is the script's; the inner script (a child the
	// slot runs) must exec at once and hold the release itself.
	releaseE := filepath.Join(dir, "release-E")
	markerE := filepath.Join(dir, "marker-E")
	e := startSlotProc(t, "E", env, bash, compileSlotScript, bash, "-c", slotGuestBody, "E", releaseE, markerE)
	slotE := tookSlot(t, e.waitLine(t, "compile-slot: took slot ", slotTakeWithin))
	waitMarker(t, markerE, slotAtOnceBound)
	if lines := e.lines(); len(lines) != 1 {
		t.Fatalf("E must print one line (the outer take); got:\n  %s", strings.Join(lines, "\n  "))
	}

	// G waits on both: the second slot's holder is E's pid, the outer
	// script's (the inner took nothing).
	g, markerG := startSlotTaker(t, "G", env, bash, dir)
	waitLineNamesHolders(t, g, map[int]int{a.slot: a.pid(), slotE: e.pid()})
	assertNoMarker(t, markerG)

	for _, f := range []string{releaseE, a.release} {
		if err := os.WriteFile(f, []byte("go\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []*slotProc{a.slotProc, e} {
		if err := p.waitExit(t, slotExitWithin); err != nil {
			t.Fatalf("%s: %v", p.name, err)
		}
	}
	waitMarker(t, markerG, slotPollBound)
	if err := g.waitExit(t, slotExitWithin); err != nil {
		t.Fatalf("G: %v", err)
	}
}

// TestCompileSlotWithoutFlockRunsUnslotted: with flock off PATH the
// script prints one line and runs its command at once, both slots held.
func TestCompileSlotWithoutFlockRunsUnslotted(t *testing.T) {
	bash := slotBash(t)
	dir := t.TempDir()
	env := slotEnv("1", dir)

	a := startSlotHolder(t, "A", env, bash, dir)
	b := startSlotHolder(t, "B", env, bash, dir)

	// PATH without flock; the command is the absolute bash, so it needs
	// no lookup either.
	noBin := filepath.Join(dir, "no-bin")
	if err := os.MkdirAll(noBin, 0o700); err != nil {
		t.Fatal(err)
	}
	noFlock := append(os.Environ(), "PATH="+noBin, "TESTORAMA_COMPILE_SLOT_DIR="+dir, "TESTORAMA_COMPILE_SLOTS=1")
	u, markerU := startSlotTaker(t, "U", noFlock, bash, dir)
	waitMarker(t, markerU, slotAtOnceBound)
	if err := u.waitExit(t, slotExitWithin); err != nil {
		t.Fatalf("U: %v", err)
	}
	want := "compile-slot: flock is not on PATH; running unslotted: " + bash
	if lines := u.lines(); len(lines) != 1 || lines[0] != want {
		t.Fatalf("the fallback prints one line; got:\n  %s", strings.Join(lines, "\n  "))
	}
	a.free(t)
	b.free(t)
	for _, h := range []slotHolder{a, b} {
		if err := h.waitExit(t, slotExitWithin); err != nil {
			t.Fatalf("%s: %v", h.name, err)
		}
	}
}

// TestCompileSlotRefusals: no command, and a value that is neither 0
// nor 1, are usage errors (exit 2) before any slot is touched.
func TestCompileSlotRefusals(t *testing.T) {
	bash := slotBash(t)
	dir := t.TempDir()

	none := startSlotProc(t, "none", slotEnv("1", dir))
	if err := none.waitExit(t, slotExitWithin); err == nil || exitCode(err) != 2 {
		t.Fatalf("no command: exit = %v (%d), want 2", err, exitCode(err))
	}
	none.waitLine(t, "compile-slot: usage: bash scripts/compile-slot.sh <cmd> [args...]", time.Second)

	bad := startSlotProc(t, "bad", slotEnv("maybe", dir), bash, "-c", "true")
	if err := bad.waitExit(t, slotExitWithin); err == nil || exitCode(err) != 2 {
		t.Fatalf("a value that is neither 0 nor 1: exit = %v (%d), want 2", err, exitCode(err))
	}
	bad.waitLine(t, "compile-slot: TESTORAMA_COMPILE_SLOTS must be 0 (off) or 1 (on); got 'maybe'", time.Second)

	// No slot file was opened for a refused run.
	if _, err := os.Stat(filepath.Join(dir, "testorama-compile-slot.1")); err == nil {
		t.Fatal("a refused run opened a slot file")
	}
}
