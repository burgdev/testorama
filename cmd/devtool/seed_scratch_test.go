//go:build unix

package main

// seed_scratch_test.go — THE PIN of the seed scripts' private scratch
// (openspec fix-seed-scripts-private-tmp, design 5; journey-battery "The
// seed scripts keep their scratch private to the run"). The two seeds run
// DIRECTLY through bash, as compile_slot_test.go runs the slot script:
// never through just, whose file exports TMPDIR over the real ~/.tmp-ci
// (every lane's). Each run gets a t.TempDir() as its TMPDIR — ONE for the
// two runs of a pair, the production shape — a scratch SQLite file as
// DEMO_DB (the demo seed's repair step updates testruns), a scratch working
// directory (no .demo there: the guard passes) and a stub server
// (net/http/httptest): the demo seed's DEMO_BASE, the journey seed's base
// ARGUMENT (it reads no DEMO_BASE, and its default is a lane's journey
// server, never left to it). THE ORACLE IS THE STUBS' RECORD: every id a
// server minted and every id it was addressed with. FOUR LEGS:
//
//	L1  TestSeedScratchTwoRunsAtOnceShareNoFile — two runs of each seed at
//	    once, two servers, ONE TMPDIR; each create is answered to both runs
//	    together (the rendezvous per create index, bounded): each run exits
//	    0, every id a server is addressed with is its own and none is
//	    empty, no id reaches both servers, the journey seed's said ids are
//	    its own server's, and the TMPDIR is empty afterwards.
//	L2  TestSeedScratchInterruptedRunLeavesNoDirectory — a run sent INT,
//	    TERM or HUP to its process GROUP while a results upload is held:
//	    the scratch was a directory of the run's own at that moment, and
//	    the TMPDIR is empty once the run has ended.
//	L3  TestSeedScratchFailedRunLeavesNoDirectory — a closed port (the
//	    health check's explicit exit), a DEMO_DB without testruns (the
//	    repair step's python) and a 500 on journey-hide#1's upload (the
//	    first through post_results): each exits non-zero, the TMPDIR empty.
//	L4  TestSeedScratchScriptsNameNoTmpPath — the three scripts as text:
//	    no line names a path under /tmp; a script it cannot read is a red.
//	P8  fix-test-mechanics-batch-2 item 8 (the journey seed's settled tail):
//	    P8-a sits in L1 (seedStub answers GET .../triage/queue with a fixed
//	    non-negative integer page.total = 0; each journey leg reads the
//	    queue three times and finishes green);
//	    P8-b TestSeedScratchJourneyTailMovingTotalFails — a moving total
//	    paced through SETTLE_GAP=0 exhausts all eight rounds (24 reads) and
//	    reds within seedFailedEndBound naming the totals read;
//	    P8-c TestSeedScratchJourneyTailUnreadableReplyFailsAtOnce — an
//	    unreadable reply (empty data, null/bool/string/negative total, bad
//	    JSON, non-2xx) reds AT ONCE on read 1 within seedFailedEndBound
//	    naming the route and bad reply, never "never settled".
//
// THE NAMED MUTANTS (design 5's table, each restored and red; the record is
// task 4.7's log): M1, demo-seed.sh's capture back on its fixed
// machine-wide name: L1's demo pair reads a foreign id on a server's
// record, L4 names the lines. M2, the same in seed-journey.sh: a run dies
// early on the shared file (a foreign id's upload answers 404, and
// curl -sf under set -e ends it). M3, one fixed name under the shared
// TMPDIR ($TMPDIR/resp.json, which L4's literal cannot see): L1's journey
// pair reds, and with it L2's three journey runs and L3's 500 shape (the
// file left under the TMPDIR); L4 stays green. M4, the EXIT trap dropped:
// L1, L2 and L3 find the directory, named. M5, a /tmp/ literal written
// back: L4 names the file
// and the line. M6, the health check placed between the mktemp and the
// trap: L3's closed port leaves the directory. Two more of L4's own
// guards: M7, a script the pin cannot read: L4 reds, never an empty walk.
// M8, python3 off PATH: L1 to L3 skip naming it and L4 passes — a skip is
// reported, never silent.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/testutil/wait"
)

// The three scripts, relative to this package's directory (go test's
// working directory). The pin runs the two seeds; the triage repair runs
// the built DEMO_BIN, so L4 reads it as text alone.
const (
	demoSeedScript     = "../../web/scripts/demo-seed.sh"
	journeySeedScript  = "../../web/tests/journey/seed-journey.sh"
	triageRepairScript = "../../scripts/demo-triage-repair.sh"
)

// seedScript is one of the two seed scripts the legs run: name is its run
// directory's prefix under TMPDIR (demo-seed.XXXXXX, journey-seed.XXXXXX).
type seedScript struct {
	name    string
	path    string
	journey bool // the journey seed: its base is an ARGUMENT and it says its ids
}

var seedScripts = []seedScript{
	{name: "demo-seed", path: demoSeedScript},
	{name: "journey-seed", path: journeySeedScript, journey: true},
}

// seedCreatesFloor is how many testruns each seed creates on a fresh
// server (nine each at this change): a server that minted fewer was
// served by a run that stopped early, and a record with nothing in it is
// a red, never a pass.
const seedCreatesFloor = 9

// The bounds. Every wait goes through the one wait helper: its quiet time
// was measured by this test's own record lines on the quiet box
// (2026-12-08; the numbers in each comment), its multiple covers a loaded
// box, and each clock bounds the wait for a FACT — it is never the thing
// asserted.
var (
	// quiet box: the demo seed reaches its first results upload 0.12 s
	// after its start, the journey seed 0.05 s (this test's "arrives at the
	// stub" record lines, TestSeedScratchInterrupted…, 2026-12-08). Thirty
	// times that covers a saturated box. Proves the run reached its upload
	// and the stub holds it: the interrupt lands while a request is in
	// flight.
	seedHeldBound = wait.Bound{What: "the held upload arrives at the stub", Quiet: 200 * time.Millisecond, Multiple: 30}

	// quiet box: a whole seed run against the stub takes 0.9 to 1.2 s
	// (demo) and 4.8 to 5.0 s (journey: ~0.8 s seeding plus one settled-tail
	// round of three triage-queue reads across two 2 s gaps; measured
	// 2026-12-11 in TestSeedScratchTwoRunsAtOnceShareNoFile: 4.80 s). Twenty
	// times that covers a saturated box (100 s bound, ~20x margin on a quiet
	// box, no margin<10x). Proves the run ended — a hung curl would be a red
	// here — and never how long a seed takes.
	seedEndBound = wait.Bound{What: "the seed run ends", Quiet: 5 * time.Second, Multiple: 20}

	// quiet box: a failed run ends 0.02 s (the closed port), 0.08 s (the
	// database without testruns), 0.14 s (the refused upload) and 0.59 to
	// 0.76 s (the journey settled tail's moving-total or unreadable-reply
	// exit, P8-b/P8-c, 12.7x to 16.2x margin; measured 2026-12-11) after its
	// start. Sixty times the 0.16 s base (9.6 s) covers a saturated box for
	// all failure shapes. Proves the failure ended the run and the EXIT trap
	// ran.
	seedFailedEndBound = wait.Bound{What: "the failed run ends", Quiet: 160 * time.Millisecond, Multiple: 60}

	// quiet box: the signalled run ends inside the wait's first 10 ms poll
	// (every record line reads 2 checks: the EXIT trap's rm of one
	// directory; TestSeedScratchInterrupted…, 2026-12-08). Fifty times that
	// covers a saturated box. Proves the interrupt ended the run through
	// its trap — a run still alive here took the signal and kept going.
	seedInterruptedEndBound = wait.Bound{What: "the interrupted run ends", Quiet: 20 * time.Millisecond, Multiple: 50}

	// quiet box: a killed group is reaped and the one Wait returns inside
	// the wait's first 10 ms poll. Fifty times that covers a saturated box.
	// Proves the cleanup left no process behind.
	seedCleanupBound = wait.Bound{What: "the killed group is reaped and the one Wait returns", Quiet: 20 * time.Millisecond, Multiple: 50}
)

// seedRendezvousBound is a NON-wait bound (law L3's comment form): the
// longest a create waits for its twin's create of the same index. Quiet
// box: the twins reach the same create within 7 ms of each other (this
// test's rendezvous record, 2026-12-08); thirty seconds is more than four
// thousand times that spread and covers a saturated box's scheduling. It
// proves only liveness — a twin that never comes never hangs the run that
// came — and a wait that spends it is a red by name, never a pass: the
// pair then ran unpaired for that create.
const seedRendezvousBound = 30 * time.Second

// seedHoldBound is a non-wait bound: the longest the stub holds an upload
// when the test released nothing (it failed between the hold and its
// cleanup, and the client is still connected). Two minutes: every wait of
// this test ends long before; it proves no handler outlives the binary.
const seedHoldBound = 2 * time.Minute

// seedWaitDelay bounds the one Wait when the script has ended but a
// process outside the group still holds its pipes (none can: the group
// takes the signals and the cleanup's KILL). Half the cleanup's bound, so
// a held pipe surfaces as the Wait's own ErrWaitDelay. A non-wait bound.
const seedWaitDelay = 500 * time.Millisecond

// seedTools skips, naming the first missing one: the seeds are bash, curl
// and python3 (the id read, the PNG, the trace, the repair step).
func seedTools(t *testing.T) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skipf("seed scratch pin: bash is not on PATH (%v)", err)
	}
	for _, tool := range []string{"curl", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("seed scratch pin: %s is not on PATH (%v)", tool, err)
		}
	}
	return bash
}

// seedEnv is a seed's environment: the inherited one without every
// DEMO_* variable, TOR_JOURNEY_BASE and SETTLE_GAP (a lane's own or a
// caller's override, never the pin's default), then TMPDIR — the parent
// of the run's scratch — and the case's own. Appended last: os/exec
// keeps the last entry of a name.
func seedEnv(tmpdir string, kv ...string) []string {
	env := make([]string, 0, len(os.Environ())+len(kv)+1)
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		if strings.HasPrefix(name, "DEMO_") || name == "TOR_JOURNEY_BASE" || name == "SETTLE_GAP" {
			continue
		}
		env = append(env, e)
	}
	env = append(env, "TMPDIR="+tmpdir)
	return append(env, kv...)
}

// seedLines is a process's output, line by line, written by os/exec's
// copying goroutine and read by the test.
type seedLines struct {
	mu      sync.Mutex
	lines   []string
	partial []byte
}

func (l *seedLines) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.partial = append(l.partial, p...)
	for {
		i := bytes.IndexByte(l.partial, '\n')
		if i < 0 {
			break
		}
		l.lines = append(l.lines, strings.TrimSuffix(string(l.partial[:i]), "\r"))
		l.partial = l.partial[i+1:]
	}
	return len(p), nil
}

// snapshot is every line so far, the unfinished last one included.
func (l *seedLines) snapshot() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := append([]string(nil), l.lines...)
	if len(l.partial) > 0 {
		out = append(out, string(l.partial))
	}
	return out
}

// seedRun is one started seed run: in its own process group (Setpgid: the
// script's pid is the group's id; its curls and subshells are members),
// its output captured, and the ONE Wait's result behind done.
type seedRun struct {
	name    string
	cmd     *exec.Cmd
	stdout  seedLines
	stderr  seedLines
	started time.Time
	// exitErr is the one Wait's result, written before done closes; nil =
	// exit 0, an *exec.ExitError for a non-zero exit or a signal.
	exitErr error
	done    chan struct{}
}

// startSeedRun starts `bash <argv...>` in its own process group, with a
// bounded cleanup: a run still alive when its test ends has its WHOLE
// group killed by the id this test made (never a pid or a pattern read off
// anything else), and the one Wait observed.
func startSeedRun(t *testing.T, name, bash string, env []string, dir string, argv ...string) *seedRun {
	t.Helper()
	cmd := exec.Command(bash, argv...) //nolint:gosec // G204: the repository's own seed script on a fixed argv; the URLs and paths are the test's own; no untrusted input
	cmd.Dir = dir
	cmd.Env = env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = seedWaitDelay
	r := &seedRun{name: name, cmd: cmd, started: time.Now(), done: make(chan struct{})}
	cmd.Stdout, cmd.Stderr = &r.stdout, &r.stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("%s: start: %v", name, err)
	}
	pgid := cmd.Process.Pid // Setpgid: the child leads the new group, its pgid is its pid
	go func() {
		r.exitErr = cmd.Wait() // THE one Wait
		close(r.done)
	}()
	t.Cleanup(func() {
		if seedClosed(r.done) {
			return // the run ended on the test's own path: nothing to end
		}
		// Only a group not yet reaped is signalled: once the one Wait
		// returned the pid is free, and the kernel may hand it to another
		// process. A group already gone answers ESRCH: not an error.
		if err := syscall.Kill(-pgid, syscall.SIGKILL); err != nil && err != syscall.ESRCH {
			t.Logf("%s: cleanup: killing group %d: %v", name, pgid, err)
		}
		wait.For(t, seedCleanupBound, func() bool { return seedClosed(r.done) })
	})
	return r
}

// start runs the script: the journey seed takes its base as its argument;
// the demo seed reads DEMO_BASE and DEMO_DB. The run's working directory
// is a scratch one, so the script is named by its absolute path (the
// package directory's, go test's working directory). extraEnv carries
// per-case overrides (e.g. SETTLE_GAP=0 for the moving-total pin).
func (s seedScript) start(t *testing.T, bash, tmpdir, work, base, db string, extraEnv ...string) *seedRun {
	t.Helper()
	script, err := filepath.Abs(s.path)
	if err != nil {
		t.Fatalf("%s: resolve %s: %v", s.name, s.path, err)
	}
	argv := []string{script}
	env := seedEnv(tmpdir, extraEnv...)
	if s.journey {
		argv = append(argv, base)
	} else {
		env = append(env, "DEMO_BASE="+base, "DEMO_DB="+db)
	}
	return startSeedRun(t, s.name, bash, env, work, argv...)
}

// signalGroup sends sig to the run's whole process group — the group this
// test made, never anything else. The curl in flight and the subshell
// running it are members and end with the script; nothing is orphaned.
func (r *seedRun) signalGroup(t *testing.T, sig syscall.Signal) {
	t.Helper()
	if err := syscall.Kill(-r.cmd.Process.Pid, sig); err != nil && err != syscall.ESRCH {
		t.Fatalf("%s: signalling group %d with %v: %v", r.name, r.cmd.Process.Pid, sig, err)
	}
}

// ended reports whether the one Wait returned.
func (r *seedRun) ended() bool { return seedClosed(r.done) }

// endedBy is how the run ended: its status line and its exit code (-1 for
// a signal). Read after done.
func (r *seedRun) endedBy() (string, int) {
	if r.exitErr == nil {
		return "exit 0", 0
	}
	var ee *exec.ExitError
	if errors.As(r.exitErr, &ee) {
		return ee.String(), ee.ExitCode()
	}
	return r.exitErr.Error(), -1
}

// waitEnd waits for the one Wait to return within b, then returns how the
// run ended.
func (r *seedRun) waitEnd(t *testing.T, b wait.Bound) string {
	t.Helper()
	wait.For(t, b, r.ended)
	status, _ := r.endedBy()
	return status
}

// output is the run's stdout and stderr, for a failure's message.
func (r *seedRun) output() string {
	return "stdout:\n  " + strings.Join(r.stdout.snapshot(), "\n  ") + "\nstderr:\n  " + strings.Join(r.stderr.snapshot(), "\n  ")
}

// seedTail is the last n lines of a run's output, for the log.
func seedTail(lines []string, n int) string {
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	if len(lines) == 0 {
		return "nothing said"
	}
	return strings.Join(lines, " | ")
}

// seedClosed reports whether ch is closed, without waiting.
func seedClosed(ch chan struct{}) bool {
	select {
	case <-ch:
		return true
	default:
		return false
	}
}

// seedMakeDB makes the demo seed's DEMO_DB. With testruns: the scratch
// SQLite file its repair step's UPDATE needs (the table with the columns
// it sets; python3 makes it, the tool the seed itself needs). Without: an
// empty file, a valid SQLite database that has no testruns table — the
// repair step's python dies on it under set -e.
func seedMakeDB(t *testing.T, path string, testruns bool) {
	t.Helper()
	if !testruns {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	const mk = `import sqlite3, sys
db = sqlite3.connect(sys.argv[1], timeout=5)
db.execute("CREATE TABLE testruns (id TEXT PRIMARY KEY, external_ref TEXT, title TEXT, lifecycle TEXT, finish_reason TEXT, ended_at INTEGER)")
db.commit()`
	if out, err := exec.Command("python3", "-c", mk, path).CombinedOutput(); err != nil { //nolint:gosec // G204: python3 on a fixed program and the test's own temp path; no untrusted input
		t.Fatalf("make %s: %v\n%s", path, err, out)
	}
}

// seedEntries lists what is under dir, each entry with its kind.
func seedEntries(t *testing.T, dir string) []string {
	t.Helper()
	des, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	out := make([]string, 0, len(des))
	for _, de := range des {
		kind := "file"
		if de.IsDir() {
			kind = "directory"
		}
		out = append(out, kind+" "+de.Name())
	}
	return out
}

// seedAssertEmpty fails naming every entry left under a run's TMPDIR: the
// TMPDIR was empty when the run was given it, and nothing of the run may
// remain.
func seedAssertEmpty(t *testing.T, dir, what string) {
	t.Helper()
	if left := seedEntries(t, dir); len(left) > 0 {
		t.Errorf("%s: under the TMPDIR the run was given (%s) remain: %s", what, dir, strings.Join(left, ", "))
	}
}

// seedAssertRunDirectory fails unless the run's TMPDIR holds exactly one
// entry: a directory named `<name>.<random>`, the run's own.
func seedAssertRunDirectory(t *testing.T, dir, name, when string) {
	t.Helper()
	ents := seedEntries(t, dir)
	if len(ents) != 1 || !strings.HasPrefix(ents[0], "directory "+name+".") {
		t.Fatalf("%s the run's TMPDIR (%s) must hold its one run directory %s.XXXXXX, and holds: %v — the scratch is not private to the run (fix-seed-scripts-private-tmp, design 2)", when, dir, name, ents)
	}
}

// seedClosedPort returns a base URL on a port that just stopped
// listening: closed to the next opener.
func seedClosedPort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base := "http://" + l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	return base
}

// --- the stub -------------------------------------------------------------

// seedMint is one id a server minted: a testrun (with its external_ref) or
// a milestone (with its name).
type seedMint struct {
	id   string
	name string
}

// seedAddress is one request that named an id: the action asked of it and
// whether the server had minted it.
type seedAddress struct {
	method string
	action string
	id     string
	own    bool
}

// seedRecord is a server's state, read by the assertions.
type seedRecord struct {
	runs       []seedMint
	milestones []seedMint
	addressed  []seedAddress
	queueReads int      // GET .../triage/queue reads answered by the stub
	unknown    []string // method + path of the requests the stub has no route for
}

// minted reports whether the server minted id (a testrun or a milestone).
func (r seedRecord) minted(id string) bool {
	for _, m := range r.runs {
		if m.id == id {
			return true
		}
	}
	for _, m := range r.milestones {
		if m.id == id {
			return true
		}
	}
	return false
}

// addressedWith reports whether the server was addressed with id at all.
func (r seedRecord) addressedWith(id string) bool {
	for _, a := range r.addressed {
		if a.id == id {
			return true
		}
	}
	return false
}

// String is the record, one line per fact, for a failure's message.
func (r seedRecord) String() string {
	var b strings.Builder
	for _, m := range r.runs {
		fmt.Fprintf(&b, "minted %s (%s)\n", m.id, m.name)
	}
	for _, m := range r.milestones {
		fmt.Fprintf(&b, "minted %s (%s)\n", m.id, m.name)
	}
	for _, a := range r.addressed {
		whose := "own"
		if a.id == "" {
			whose = "EMPTY"
		} else if !a.own {
			whose = "FOREIGN"
		}
		fmt.Fprintf(&b, "addressed %s .../%s/%s (%s)\n", a.method, a.id, a.action, whose)
	}
	if r.queueReads > 0 {
		fmt.Fprintf(&b, "triage queue reads: %d\n", r.queueReads)
	}
	return b.String()
}

// seedStubOpts configures a stub before it starts (read by its handlers,
// never written after).
type seedStubOpts struct {
	// hold: hold the first results upload until released (L2).
	hold bool
	// failRef: answer 500 to the results upload of this external_ref (L3).
	failRef string
	// queueReply, when non-nil, overrides the default GET .../triage/queue
	// reply (200 with a fixed non-negative integer page.total of 0). Called
	// with the 1-based read count; returns the HTTP status and raw body.
	queueReply func(read int) (status int, body string)
}

// seedStub is one stub server with its tag (its id space: run-a-1,
// ms-b-2) and its record. Every route the two seeds read is answered;
// multipart bodies are drained, their file names listed in the answer the
// real server gives (the demo seed greps the screenshot's name off it).
// An id the server never minted is a 404, as the real server answers.
type seedStub struct {
	tag string
	// side is the run's index in its pair (0, 1) and rdv the pair's
	// rendezvous; nil when the run is alone.
	side int
	rdv  *seedRendezvous
	seedStubOpts

	held        chan struct{}
	release     chan struct{}
	releaseOnce sync.Once

	srv *httptest.Server

	mu          sync.Mutex
	creates     int
	msCreates   int
	rec         seedRecord
	heldAlready bool
}

// startSeedStub starts the server and registers its end: the hold is
// released first, so no handler keeps Close waiting.
func startSeedStub(t *testing.T, tag string, side int, rdv *seedRendezvous, opts seedStubOpts) *seedStub {
	t.Helper()
	s := &seedStub{
		tag:          tag,
		side:         side,
		rdv:          rdv,
		seedStubOpts: opts,
		held:         make(chan struct{}),
		release:      make(chan struct{}),
	}
	s.srv = httptest.NewServer(s)
	t.Cleanup(func() {
		s.letGo()
		s.srv.Close()
	})
	return s
}

// URL is the server's base.
func (s *seedStub) URL() string { return s.srv.URL }

// letGo ends the hold, once.
func (s *seedStub) letGo() { s.releaseOnce.Do(func() { close(s.release) }) }

// record is a snapshot of the server's state, its slices copied.
func (s *seedStub) record() seedRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec := s.rec
	rec.runs = append([]seedMint(nil), s.rec.runs...)
	rec.milestones = append([]seedMint(nil), s.rec.milestones...)
	rec.addressed = append([]seedAddress(nil), s.rec.addressed...)
	rec.unknown = append([]string(nil), s.rec.unknown...)
	return rec
}

// seedReply writes a JSON body with its status.
func seedReply(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body) //nolint:gosec // G705: the stub's own JSON, served as application/json by the test's own httptest server to the seed under test, never a browser; every part the seed varies freely (an external ref, a title, a file name) goes through %q, and an id — a path segment the seed read from this stub's own %q replies — is printed raw in two places, the 404's message and batchId (the importfmt round-trip stub's class)
}

// ServeHTTP is the stub.
func (s *seedStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" {
		seedReply(w, http.StatusOK, `{"status":"ok"}`)
		return
	}
	rest, ok := strings.CutPrefix(r.URL.Path, "/api/v1/projects/")
	if !ok {
		s.unknownRoute(w, r)
		return
	}
	seg := strings.Split(rest, "/") // <project>/<resource>[/<id>[/<action>]]; an EMPTY id is its own empty segment
	switch {
	case len(seg) == 2 && seg[1] == "testruns" && r.Method == http.MethodPost:
		s.create(w, r)
	case len(seg) == 2 && seg[1] == "testruns" && r.Method == http.MethodGet:
		s.list(w)
	case len(seg) == 4 && seg[1] == "testruns":
		s.ofRun(w, r, seg[2], seg[3])
	case len(seg) == 2 && seg[1] == "milestones" && r.Method == http.MethodPost:
		s.createMilestone(w, r)
	case len(seg) == 2 && seg[1] == "milestones" && r.Method == http.MethodGet:
		s.listMilestones(w)
	case len(seg) == 3 && seg[1] == "milestones" && r.Method == http.MethodPatch:
		s.patchMilestone(w, r, seg[2])
	case len(seg) == 2 && seg[1] == "settings" && r.Method == http.MethodPut:
		seedReadBody(r)
		seedReply(w, http.StatusOK, `{"data":{}}`)
	case len(seg) == 2 && seg[1] == "defects" && r.Method == http.MethodGet:
		seedReply(w, http.StatusOK, `{"data":[]}`)
	case len(seg) == 2 && seg[1] == "defects" && r.Method == http.MethodPost:
		seedReadBody(r)
		seedReply(w, http.StatusCreated, `{"data":{"id":"dfc-`+s.tag+`-1"}}`)
	case len(seg) == 3 && seg[1] == "triage" && seg[2] == "queue" && r.Method == http.MethodGet:
		s.triageQueue(w, r)
	default:
		s.unknownRoute(w, r)
	}
}

// triageQueue serves GET /api/v1/projects/<p>/triage/queue (the journey
// seed's settled tail). Default: 200 with a fixed non-negative integer
// page.total of 0 (passes the three-reads-stable law in one round).
func (s *seedStub) triageQueue(w http.ResponseWriter, r *http.Request) {
	seedReadBody(r)
	s.mu.Lock()
	s.rec.queueReads++
	read := s.rec.queueReads
	s.mu.Unlock()
	if s.queueReply != nil {
		status, body := s.queueReply(read)
		seedReply(w, status, body)
		return
	}
	seedReply(w, http.StatusOK, `{"data":[],"page":{"limit":1,"offset":0,"total":0}}`)
}

// unknownRoute records a request the stub has no route for (including its
// User-Agent so a stray cross-package client identifies itself at once) and
// answers 404 Not Found — never 200 OK, so a neighbour's health poll cannot
// false-green against this stub; the leg still fails naming it.
func (s *seedStub) unknownRoute(w http.ResponseWriter, r *http.Request) {
	seedReadBody(r)
	s.mu.Lock()
	s.rec.unknown = append(s.rec.unknown, fmt.Sprintf("%s %s (ua=%q)", r.Method, r.URL.Path, r.UserAgent()))
	s.mu.Unlock()
	seedReply(w, http.StatusNotFound, `{"status":404,"error":"not-found","message":"stub: unknown route"}`)
}

// create mints a testrun, pairs it with the twin's create of the same
// index, and answers the raw testrun view (201).
func (s *seedStub) create(w http.ResponseWriter, r *http.Request) {
	body, _ := seedReadBody(r)
	var in struct {
		ExternalRef string `json:"external_ref"`
		Title       string `json:"title"`
	}
	_ = json.Unmarshal(body, &in)
	s.mu.Lock()
	s.creates++
	n := s.creates
	id := fmt.Sprintf("run-%s-%d", s.tag, n)
	s.rec.runs = append(s.rec.runs, seedMint{id: id, name: in.ExternalRef})
	s.mu.Unlock()
	if s.rdv != nil {
		s.rdv.meet(s.side, n)
	}
	seedReply(w, http.StatusCreated, fmt.Sprintf(`{"id":%q,"externalRef":%q,"title":%q,"lifecycle":"live"}`, id, in.ExternalRef, in.Title))
}

// list answers the testrun list the seeds read the id of a ref from.
func (s *seedStub) list(w http.ResponseWriter) {
	rec := s.record()
	var b strings.Builder
	b.WriteString(`{"data":[`)
	for i, m := range rec.runs {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%q,"externalRef":%q}`, m.id, m.name)
	}
	b.WriteString(`]}`)
	seedReply(w, http.StatusOK, b.String())
}

// ofRun serves every request that names a testrun: results, finish and
// the milestone assignment.
func (s *seedStub) ofRun(w http.ResponseWriter, r *http.Request, id, action string) {
	if !s.address(r.Method, action, id) {
		seedReadBody(r)
		seedReply(w, http.StatusNotFound, fmt.Sprintf(`{"status":404,"error":"not-found","message":"stub: %s is not a testrun of this server"}`, id))
		return
	}
	switch action {
	case "results":
		files, _ := seedReadBody(r)
		if s.failRef != "" && s.refOf(id) == s.failRef {
			seedReply(w, http.StatusInternalServerError, `{"status":500,"error":"internal","message":"stub: 500 by design"}`)
			return
		}
		if s.hold {
			s.holdUpload(r)
		}
		var b strings.Builder
		fmt.Fprintf(&b, `{"batchId":"batch-%s","testrunId":%q,"lifecycle":"live","files":[`, id, id)
		for i, f := range files {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `{"filename":%q,"status":"stored"}`, f)
		}
		b.WriteString(`]}`)
		seedReply(w, http.StatusOK, b.String())
	case "milestone":
		body, _ := seedReadBody(r)
		var in struct {
			MilestoneID string `json:"milestoneId"`
		}
		_ = json.Unmarshal(body, &in)
		s.address(r.Method, "milestone-assignment", in.MilestoneID)
		seedReply(w, http.StatusOK, `{"data":{}}`)
	default:
		seedReadBody(r)
		seedReply(w, http.StatusOK, fmt.Sprintf(`{"data":{"id":%q,"lifecycle":"finished"}}`, id))
	}
}

// address records that the server was asked action of id, and reports
// whether it minted id.
func (s *seedStub) address(method, action, id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	own := s.rec.minted(id)
	s.rec.addressed = append(s.rec.addressed, seedAddress{method: method, action: action, id: id, own: own})
	return own
}

// refOf is the external_ref of the testrun id, empty for none.
func (s *seedStub) refOf(id string) string {
	for _, m := range s.record().runs {
		if m.id == id {
			return m.name
		}
	}
	return ""
}

// holdUpload says the upload is held (the first one only), then waits
// for the test's release, the client's going, or the bound — whichever
// comes first.
func (s *seedStub) holdUpload(r *http.Request) {
	s.mu.Lock()
	first := !s.heldAlready
	s.heldAlready = true
	s.mu.Unlock()
	if !first {
		return
	}
	close(s.held) // the first and only holder closes it
	timer := time.NewTimer(seedHoldBound)
	defer timer.Stop()
	select {
	case <-s.release:
	case <-r.Context().Done(): // the client is gone: the group took its signal; nothing is left to answer
	case <-timer.C:
	}
}

// createMilestone mints a milestone and answers the envelope the demo
// seed reads the id from.
func (s *seedStub) createMilestone(w http.ResponseWriter, r *http.Request) {
	body, _ := seedReadBody(r)
	var in struct {
		Name string `json:"name"`
	}
	_ = json.Unmarshal(body, &in)
	s.mu.Lock()
	defer s.mu.Unlock()
	s.msCreates++
	id := fmt.Sprintf("ms-%s-%d", s.tag, s.msCreates)
	s.rec.milestones = append(s.rec.milestones, seedMint{id: id, name: in.Name})
	seedReply(w, http.StatusCreated, fmt.Sprintf(`{"data":{"id":%q,"status":"open"}}`, id))
}

// listMilestones answers the milestone list (empty until one is minted).
func (s *seedStub) listMilestones(w http.ResponseWriter) {
	rec := s.record()
	var b strings.Builder
	b.WriteString(`{"data":[`)
	for i, m := range rec.milestones {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"id":%q,"name":%q,"status":"open"}`, m.id, m.name)
	}
	b.WriteString(`]}`)
	seedReply(w, http.StatusOK, b.String())
}

// patchMilestone records the milestone the PATCH names and answers it.
func (s *seedStub) patchMilestone(w http.ResponseWriter, r *http.Request, id string) {
	seedReadBody(r)
	if !s.address(r.Method, "patch", id) {
		seedReply(w, http.StatusNotFound, `{"status":404,"error":"not-found"}`)
		return
	}
	seedReply(w, http.StatusOK, fmt.Sprintf(`{"data":{"id":%q,"status":"released"}}`, id))
}

// seedReadBody reads a whole request body: a multipart body through its
// parts (the file names are returned, the fields drained), any other as
// bytes.
func seedReadBody(r *http.Request) ([]byte, []string) {
	ct := r.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "multipart/") {
		body, _ := io.ReadAll(r.Body)
		return body, nil
	}
	var files []string
	if mr, err := r.MultipartReader(); err == nil {
		for {
			part, perr := mr.NextPart()
			if perr != nil { // io.EOF ends a whole body, anything else a cut one: drained either way
				break
			}
			if name := part.FileName(); name != "" {
				files = append(files, name)
			}
			_, _ = io.Copy(io.Discard, part)
			_ = part.Close()
		}
	}
	_, _ = io.Copy(io.Discard, r.Body)
	return nil, files
}

// --- the rendezvous -------------------------------------------------------

// seedRendezvous pairs the two runs' creates by index: a create is
// answered once BOTH runs' create of that index has arrived. On a shared
// capture file the two curls then write it within milliseconds and both
// reads follow, so the collision is certain — never a race the test hopes
// to win. A run that DIED is answered at once (its end is a fact, and a
// red run costs nothing); a twin that merely lags is waited for within
// seedRendezvousBound.
type seedRendezvous struct {
	mu      sync.Mutex
	arrived [2]map[int]bool
	bump    chan struct{} // closed and replaced at every arrival: a waiter re-reads the state
	ended   [2]chan struct{}
	meets   []seedMeet
}

// seedMeet is one create's wait.
type seedMeet struct {
	side      int
	n         int
	met       bool // the twin's create of this index had arrived
	twinEnded bool // ... or the twin had ended first
	expired   bool // ... or the bound passed with the twin alive: the pair ran unpaired
	waited    time.Duration
}

func newSeedRendezvous() *seedRendezvous {
	return &seedRendezvous{
		bump:  make(chan struct{}),
		ended: [2]chan struct{}{make(chan struct{}), make(chan struct{})},
	}
}

// end records that the run of side ended (its one Wait returned).
func (z *seedRendezvous) end(side int) { close(z.ended[side]) }

// meet is called by the stub of side when its create number n arrived; it
// returns when the twin's create n arrived, the twin ended, or the bound
// passed.
func (z *seedRendezvous) meet(side, n int) {
	start := time.Now()
	z.mu.Lock()
	if z.arrived[side] == nil {
		z.arrived[side] = map[int]bool{}
	}
	z.arrived[side][n] = true
	close(z.bump)
	z.bump = make(chan struct{})
	z.mu.Unlock()

	timer := time.NewTimer(seedRendezvousBound)
	defer timer.Stop()
	expired := false
	for {
		z.mu.Lock()
		met := z.arrived[1-side][n]
		twinEnded := seedClosed(z.ended[1-side])
		bump := z.bump
		z.mu.Unlock()
		if met || twinEnded || expired {
			z.mu.Lock()
			z.meets = append(z.meets, seedMeet{side: side, n: n, met: met, twinEnded: twinEnded, expired: expired, waited: time.Since(start)})
			z.mu.Unlock()
			return
		}
		select {
		case <-bump:
		case <-z.ended[1-side]:
		case <-timer.C:
			expired = true
		}
	}
}

// assertEveryCreatePaired fails naming each meet that spent the bound with
// both runs alive — the pair ran unpaired there — and logs the record.
func (z *seedRendezvous) assertEveryCreatePaired(t *testing.T, names [2]string) {
	t.Helper()
	z.mu.Lock()
	meets := append([]seedMeet(nil), z.meets...)
	z.mu.Unlock()
	longest, byEnd := time.Duration(0), 0
	for _, m := range meets {
		if m.waited > longest {
			longest = m.waited
		}
		if m.twinEnded {
			byEnd++
		}
		if m.expired {
			t.Errorf("%s: create #%d waited the whole %v for %s's create #%d while both runs were alive: the box is loaded beyond the bound's margin, and the pair ran unpaired for that create", names[m.side], m.n, seedRendezvousBound, names[1-m.side], m.n)
		}
	}
	t.Logf("rendezvous: %d meets, the longest wait %v, %d answered at once behind an ended twin", len(meets), longest, byEnd)
}

// --- L1 -------------------------------------------------------------------

// seededID matches a said id: `seeded (<id>)`, the id a space-free token.
var seededID = regexp.MustCompile(`seeded \(([^)\s]+)\)`)

// TestSeedScratchTwoRunsAtOnceShareNoFile is L1: the scenario "Two seeds
// run at once", per script (a lane collides with its own script's twin).
func TestSeedScratchTwoRunsAtOnceShareNoFile(t *testing.T) {
	bash := seedTools(t)
	for _, s := range seedScripts {
		t.Run(s.name, func(t *testing.T) { seedTwoAtOnce(t, bash, s) })
	}
}

func seedTwoAtOnce(t *testing.T, bash string, s seedScript) {
	t.Helper()
	tmpdir := t.TempDir() // ONE for the pair: every lane's TMPDIR under the justfile's one export
	work := t.TempDir()   // the cwd (no .demo: the guard passes) and the database
	db := filepath.Join(work, "testorama.db")
	seedMakeDB(t, db, true)

	z := newSeedRendezvous()
	stubs := [2]*seedStub{startSeedStub(t, "a", 0, z, seedStubOpts{}), startSeedStub(t, "b", 1, z, seedStubOpts{})}
	var runs [2]*seedRun
	for i, stub := range stubs {
		runs[i] = s.start(t, bash, tmpdir, work, stub.URL(), db)
		side := i
		go func() {
			<-runs[side].done
			z.end(side)
		}()
	}
	names := [2]string{s.name + " a", s.name + " b"}
	for i, r := range runs {
		status := r.waitEnd(t, seedEndBound)
		t.Logf("%s: %s %v after its start; said last: %s", names[i], status, time.Since(r.started), seedTail(r.stdout.snapshot(), 2))
		if r.exitErr != nil {
			t.Errorf("%s: ended %s, want exit 0 (two runs at once must each finish their own seed); output:\n%s", names[i], status, r.output())
		}
	}
	z.assertEveryCreatePaired(t, names)

	recs := [2]seedRecord{stubs[0].record(), stubs[1].record()}
	for i, rec := range recs {
		seedAssertOwnIds(t, names[i], rec, recs[1-i])
	}
	if s.journey {
		seedAssertSaidIds(t, names[0], runs[0], recs[0])
		seedAssertSaidIds(t, names[1], runs[1], recs[1])
		for i, rec := range recs {
			if rec.queueReads != 3 {
				t.Errorf("%s: triage queue read %d times, want 3 (one settled-tail round of three stable reads)", names[i], rec.queueReads)
			}
		}
	}
	seedAssertEmpty(t, tmpdir, "after both runs of the pair ended (the normal end's removal)")
}

// seedAssertOwnIds is L1's oracle on one server's record: it minted the
// floor, every id it was addressed with is its own and none is empty,
// every testrun it minted was given its results, no id reached the other
// server too, and the stub met no route it does not know.
func seedAssertOwnIds(t *testing.T, name string, rec, twin seedRecord) {
	t.Helper()
	if len(rec.runs) < seedCreatesFloor {
		t.Errorf("%s: minted %d testruns, fewer than the %d a whole seed creates — the run stopped early", name, len(rec.runs), seedCreatesFloor)
	}
	resultsFor := map[string]int{}
	for _, a := range rec.addressed {
		if a.id == "" {
			t.Errorf("%s: addressed with an EMPTY id: %s .../testruns//%s — the run read no id where it expected one", name, a.method, a.action)
		} else if !a.own {
			t.Errorf("%s: addressed with an id it never minted: %s .../%s/%s", name, a.method, a.id, a.action)
		}
		if a.action == "results" {
			resultsFor[a.id]++
		}
		if a.id != "" && twin.addressedWith(a.id) {
			t.Errorf("%s: id %s is addressed on BOTH servers (%s .../%s/%s)", name, a.id, a.method, a.id, a.action)
		}
	}
	for _, m := range rec.runs {
		if resultsFor[m.id] == 0 {
			t.Errorf("%s: minted %s (%s) and was never addressed with its results upload", name, m.id, m.name)
		}
	}
	for _, u := range rec.unknown {
		t.Errorf("%s: the stub met a request it has no route for: %s — extend seedStub (the leg refuses to pass over it)", name, u)
	}
	if t.Failed() {
		t.Logf("%s's record:\n%s", name, rec)
	}
}

// seedAssertSaidIds pins that every id the journey seed SAID (`seeded
// (<id>)`) is its own server's: the id a seed says is the id it read.
func seedAssertSaidIds(t *testing.T, name string, r *seedRun, rec seedRecord) {
	t.Helper()
	said := 0
	for _, ln := range r.stdout.snapshot() {
		for _, m := range seededID.FindAllStringSubmatch(ln, -1) {
			said++
			if !rec.minted(m[1]) {
				t.Errorf("%s: said %q for an id its own server never minted", name, ln)
			}
		}
	}
	if said == 0 {
		t.Errorf("%s: the journey seed said no `seeded (<id>)` line — the walk has nothing to check; stdout:\n  %s", name, strings.Join(r.stdout.snapshot(), "\n  "))
	}
}

// --- L2 -------------------------------------------------------------------

// TestSeedScratchInterruptedRunLeavesNoDirectory is L2: the scenario "The
// run is interrupted", per seed and per signal. The signal goes to the
// process GROUP, as a terminal's would: the curl in flight and the
// subshell running it end with the script, and nothing is orphaned.
func TestSeedScratchInterruptedRunLeavesNoDirectory(t *testing.T) {
	bash := seedTools(t)
	signals := []struct {
		name string
		sig  syscall.Signal
	}{{"INT", syscall.SIGINT}, {"TERM", syscall.SIGTERM}, {"HUP", syscall.SIGHUP}}
	for _, s := range seedScripts {
		for _, sg := range signals {
			t.Run(s.name+"/"+sg.name, func(t *testing.T) { seedInterrupted(t, bash, s, sg.sig) })
		}
	}
}

func seedInterrupted(t *testing.T, bash string, s seedScript, sig syscall.Signal) {
	t.Helper()
	tmpdir := t.TempDir()
	work := t.TempDir()
	db := filepath.Join(work, "testorama.db")
	seedMakeDB(t, db, true)

	stub := startSeedStub(t, "a", 0, nil, seedStubOpts{hold: true})
	run := s.start(t, bash, tmpdir, work, stub.URL(), db)
	if run.ended() {
		t.Fatalf("%s: ended before its upload was held; output:\n%s", s.name, run.output())
	}
	wait.For(t, seedHeldBound, func() bool { return seedClosed(stub.held) })

	// The fact before the signal: the run's scratch IS a directory of its
	// own, there to be removed.
	seedAssertRunDirectory(t, tmpdir, s.name, "at the held upload,")

	signalled := time.Now()
	run.signalGroup(t, sig)
	status := run.waitEnd(t, seedInterruptedEndBound)
	t.Logf("%s: signalled %v to the group: %s %v after the signal; said: %s", s.name, sig, status, time.Since(signalled), seedTail(run.stdout.snapshot(), 3))
	if run.exitErr == nil {
		t.Errorf("%s: an interrupted run must not end with exit 0", s.name)
	}
	seedAssertEmpty(t, tmpdir, "after the interrupted run ended (the interrupt's removal)")
}

// --- L3 -------------------------------------------------------------------

// TestSeedScratchFailedRunLeavesNoDirectory is L3: the scenario's failed
// run, in its three shapes — a closed port for each seed, a DEMO_DB
// without testruns for the demo seed, a 500 on journey-hide#1's results
// upload for the journey seed (the first upload through post_results and
// its curl -sf; the two multipart uploads before it check their status
// and say FAILED, they do not die).
func TestSeedScratchFailedRunLeavesNoDirectory(t *testing.T) {
	bash := seedTools(t)
	for _, s := range seedScripts {
		t.Run(s.name+"/closed port", func(t *testing.T) {
			seedFailedRun(t, bash, s, seedClosedPort(t), "unused.db", "the health check's explicit exit 1,")
		})
	}
	demo, journey := seedScripts[0], seedScripts[1]
	t.Run(demo.name+"/DEMO_DB without testruns", func(t *testing.T) {
		db := filepath.Join(t.TempDir(), "testorama.db")
		seedMakeDB(t, db, false)
		stub := startSeedStub(t, "a", 0, nil, seedStubOpts{})
		seedFailedRun(t, bash, demo, stub.URL(), db, "the repair step's python dying under set -e,")
	})
	t.Run(journey.name+"/500 on journey-hide#1's upload", func(t *testing.T) {
		stub := startSeedStub(t, "a", 0, nil, seedStubOpts{failRef: "journey-hide#1"})
		seedFailedRun(t, bash, journey, stub.URL(), "unused.db", "curl -sf's non-zero on the refused upload, under set -e,")
	})
}

// seedFailedRun starts one run that must fail — against base, with db as
// its DEMO_DB — and pins L3's two facts: it ends non-zero, and the TMPDIR
// it was given is empty afterwards.
func seedFailedRun(t *testing.T, bash string, s seedScript, base, db, when string) {
	t.Helper()
	tmpdir := t.TempDir()
	run := s.start(t, bash, tmpdir, t.TempDir(), base, db)
	status := run.waitEnd(t, seedFailedEndBound)
	t.Logf("%s: %s %v after its start; said: %s; stderr: %s", s.name, status, time.Since(run.started), seedTail(run.stdout.snapshot(), 3), seedTail(run.stderr.snapshot(), 2))
	if run.exitErr == nil {
		t.Errorf("%s: ended with exit 0, want a failed run", s.name)
	}
	seedAssertEmpty(t, tmpdir, "after the failed run ended ("+when+" the failed command's removal)")
}

// --- L4 -------------------------------------------------------------------

// TestSeedScratchScriptsNameNoTmpPath is L4: the scenario "A fixed path is
// written back". It needs no tool, so it skips on none; a script it cannot
// read is a red, never an empty walk.
func TestSeedScratchScriptsNameNoTmpPath(t *testing.T) {
	for _, path := range []string{demoSeedScript, journeySeedScript, triageRepairScript} {
		raw, err := os.ReadFile(path) //nolint:gosec // G304: the pin's own repository scripts, read as text; no untrusted input
		if err != nil {
			t.Errorf("%s: cannot read it — an unread script is a red, never an empty walk: %v", path, err)
			continue
		}
		if len(raw) == 0 {
			t.Errorf("%s: empty — not the script; an empty walk is a red", path)
			continue
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if strings.Contains(line, "/tmp/") {
				t.Errorf("%s:%d names a path under /tmp: %q — the seed scripts write every file under the run directory (fix-seed-scripts-private-tmp, L4)", path, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// --- P8 (the journey seed's settled tail) ---------------------------------

// TestSeedScratchJourneyTailMovingTotalFails is P8-b (openspec
// fix-test-mechanics-batch-2 item 8): when GET .../triage/queue answers a
// valid non-negative integer page.total that rises on every read, the
// settled tail exhausts all eight rounds (24 reads), exits non-zero naming
// the totals read, and leaves the TMPDIR empty. Paced through SETTLE_GAP=0
// so the pin runs within seedFailedEndBound instead of spinning ~32 s.
func TestSeedScratchJourneyTailMovingTotalFails(t *testing.T) {
	bash := seedTools(t)
	journey := seedScripts[1]
	tmpdir := t.TempDir()

	stub := startSeedStub(t, "a", 0, nil, seedStubOpts{
		queueReply: func(read int) (int, string) {
			return http.StatusOK, fmt.Sprintf(`{"data":[],"page":{"limit":1,"offset":0,"total":%d}}`, read)
		},
	})
	run := journey.start(t, bash, tmpdir, t.TempDir(), stub.URL(), "unused.db", "SETTLE_GAP=0")
	status := run.waitEnd(t, seedFailedEndBound)
	rec := stub.record()
	stderr := strings.Join(run.stderr.snapshot(), "\n")
	t.Logf("P8-b moving total: %s %v after start; queueReads=%d; stderr=%s", status, time.Since(run.started), rec.queueReads, seedTail(run.stderr.snapshot(), 2))

	if run.exitErr == nil {
		t.Errorf("moving triage queue: ended with exit 0, want a failed run; output:\n%s", run.output())
	}
	if rec.queueReads != 24 {
		t.Errorf("moving triage queue: read %d times, want 24 (8 rounds x 3 reads)", rec.queueReads)
	}
	for _, u := range rec.unknown {
		t.Errorf("moving triage queue: unexpected unknown route: %s", u)
	}
	if !strings.Contains(stderr, "never settled") {
		t.Errorf("moving triage queue: stderr must state that the queue never settled; got:\n%s", stderr)
	}
	wantTotals := "1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24"
	if !strings.Contains(stderr, wantTotals) {
		t.Errorf("moving triage queue: stderr must name all totals read (%s); got:\n%s", wantTotals, stderr)
	}
	seedAssertEmpty(t, tmpdir, "after the moving-total settled tail failed")
}

// TestSeedScratchJourneyTailUnreadableReplyFailsAtOnce is P8-c (openspec
// fix-test-mechanics-batch-2 item 8): an unreadable triage-queue reply
// (missing page.total, null, boolean, string, negative, bad JSON, non-2xx)
// reds AT ONCE on the FIRST read within seedFailedEndBound (without
// SETTLE_GAP pacing — proves it never sleeps a 2 s gap), naming the route
// and what it read, never "never settled", and leaves TMPDIR empty.
func TestSeedScratchJourneyTailUnreadableReplyFailsAtOnce(t *testing.T) {
	bash := seedTools(t)
	journey := seedScripts[1]

	cases := []struct {
		name      string
		status    int
		body      string
		wantParts []string
	}{
		{
			name:      "200 empty data object",
			status:    http.StatusOK,
			body:      `{"data":{}}`,
			wantParts: []string{"HTTP 200", "missing page.total"},
		},
		{
			name:      "200 null total",
			status:    http.StatusOK,
			body:      `{"data":[],"page":{"limit":1,"offset":0,"total":null}}`,
			wantParts: []string{"HTTP 200", "page.total=None"},
		},
		{
			name:      "200 bool total",
			status:    http.StatusOK,
			body:      `{"data":[],"page":{"limit":1,"offset":0,"total":true}}`,
			wantParts: []string{"HTTP 200", "page.total=True"},
		},
		{
			name:      "200 string total",
			status:    http.StatusOK,
			body:      `{"data":[],"page":{"limit":1,"offset":0,"total":"0"}}`,
			wantParts: []string{"HTTP 200", "page.total='0'"},
		},
		{
			name:      "200 negative total",
			status:    http.StatusOK,
			body:      `{"data":[],"page":{"limit":1,"offset":0,"total":-1}}`,
			wantParts: []string{"HTTP 200", "page.total=-1"},
		},
		{
			name:      "200 bad JSON",
			status:    http.StatusOK,
			body:      `not-json`,
			wantParts: []string{"HTTP 200", "bad JSON"},
		},
		{
			name:      "500 server error",
			status:    http.StatusInternalServerError,
			body:      `{"status":500,"error":"internal","message":"stub: queue 500"}`,
			wantParts: []string{"HTTP 500", "stub: queue 500"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tmpdir := t.TempDir()
			stub := startSeedStub(t, "a", 0, nil, seedStubOpts{
				queueReply: func(_ int) (int, string) {
					return tc.status, tc.body
				},
			})
			t.Cleanup(func() {
				if t.Failed() {
					t.Logf("P8-c %s on failure: queueReads=%d", tc.name, stub.record().queueReads)
				}
			})
			// No SETTLE_GAP override: fail-fast must exit on read 1 before any 2 s sleep.
			run := journey.start(t, bash, tmpdir, t.TempDir(), stub.URL(), "unused.db")
			status := run.waitEnd(t, seedFailedEndBound)
			rec := stub.record()
			stderr := strings.Join(run.stderr.snapshot(), "\n")
			t.Logf("P8-c %s: %s %v after start; queueReads=%d; stderr=%s", tc.name, status, time.Since(run.started), rec.queueReads, seedTail(run.stderr.snapshot(), 2))

			if run.exitErr == nil {
				t.Errorf("%s: ended with exit 0, want fail-fast exit 1; output:\n%s", tc.name, run.output())
			}
			if rec.queueReads != 1 {
				t.Errorf("%s: triage queue read %d times, want 1 (must fail fast on the first unreadable reply)", tc.name, rec.queueReads)
			}
			if !strings.Contains(stderr, "/api/v1/projects/demo/triage/queue") {
				t.Errorf("%s: stderr must name the triage queue route; got:\n%s", tc.name, stderr)
			}
			for _, part := range tc.wantParts {
				if !strings.Contains(stderr, part) {
					t.Errorf("%s: stderr must describe what it read (%q); got:\n%s", tc.name, part, stderr)
				}
			}
			if strings.Contains(stderr, "never settled") {
				t.Errorf("%s: an unreadable reply must not report 'never settled'; got:\n%s", tc.name, stderr)
			}
			seedAssertEmpty(t, tmpdir, "after unreadable triage-queue reply ("+tc.name+")")
		})
	}
}

// TestSeedStubUnknownRouteRefusesWith404AndNamesUA pins fix-test-mechanics-batch-4
// Item 2: an unknown route such as GET /api/v1/health answers 404 (never 200,
// preventing any stray probe from false-greening) and records the sender's
// User-Agent alongside method and path in rec.unknown.
func TestSeedStubUnknownRouteRefusesWith404AndNamesUA(t *testing.T) {
	stub := startSeedStub(t, "a", 0, nil, seedStubOpts{})
	req, err := http.NewRequest(http.MethodGet, stub.URL()+"/api/v1/health", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("User-Agent", "stray-probe-client/1.0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknownRoute GET /api/v1/health status = %d, want 404 Not Found", resp.StatusCode)
	}
	rec := stub.record()
	if len(rec.unknown) != 1 {
		t.Fatalf("rec.unknown = %v, want 1 entry", rec.unknown)
	}
	if !strings.Contains(rec.unknown[0], "GET /api/v1/health") || !strings.Contains(rec.unknown[0], "stray-probe-client/1.0") {
		t.Fatalf("rec.unknown[0] = %q, want method, path, and User-Agent", rec.unknown[0])
	}
}
