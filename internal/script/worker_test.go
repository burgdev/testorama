package script

// worker_test.go — THE CHILD AND POOL ORACLES. The child oracles run
// the real thing: a worker process built from testdata/workerd WITHOUT
// -race (a race-instrumented runtime reserves terabytes of address
// space and cannot live under RLIMIT_AS), exec'd by the pool, under
// its kernel limits. The wire's logic is also exercised in process
// (serve on pipes), where it can be driven frame by frame.
//
// The fixture is built with the scripttest build tag: it alone compiles
// the fault-injection seam (a hold between a job's records and its
// budget — the window a parent's slot deadline can fire inside). A
// shipped binary never carries it.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// --- the fixture ---

var (
	fixtureOnce sync.Once
	fixtureArgv []string
	fixtureErr  error
	fixtureDir  string
)

// fixtureWorker builds, once, the worker fixture and answers its argv.
func fixtureWorker(t testing.TB) []string {
	t.Helper()
	fixtureOnce.Do(func() {
		fixtureDir, fixtureErr = os.MkdirTemp("", "testorama-script-worker-")
		if fixtureErr != nil {
			return
		}
		bin := filepath.Join(fixtureDir, "workerd")
		// The audit question for any exec: this is the toolchain building
		// the package's own checked-in fixture — no test input reaches it.
		cmd := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-tags", "scripttest", "-ldflags=-s -w", "-o", bin, "./testdata/workerd") //nolint:gosec // audited — the comment above: the toolchain builds this package's own fixture
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			fixtureErr = fmt.Errorf("building the worker fixture: %w: %s", err, out)
			return
		}
		fixtureArgv = []string{bin, WorkerSubcommand}
	})
	if fixtureErr != nil {
		t.Fatal(fixtureErr)
	}
	return fixtureArgv
}

func TestMain(m *testing.M) {
	code := m.Run()
	if fixtureDir != "" {
		_ = os.RemoveAll(fixtureDir)
	}
	os.Exit(code)
}

// testPool starts a pool over the fixture; customize tweaks its options
// first (the child's command or environment, the startup timeout).
func testPool(t *testing.T, workers int, lim Limits, customize func(*Options)) *Pool {
	t.Helper()
	o := Options{Workers: workers, Limits: lim, WorkerCommand: fixtureWorker(t), WorkerEnv: WorkerEnv()}
	if customize != nil {
		customize(&o)
	}
	p, err := NewPool(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Close() })
	return p
}

func newTestPool(t *testing.T, workers int, lim Limits) *Pool {
	t.Helper()
	return testPool(t, workers, lim, nil)
}

// newHeldPool is a one-slot pool whose worker holds every job `hold`
// before its budget starts (the scripttest seam). A slot budget shorter
// than the hold fires inside it: the parent ALWAYS wins the race
// against the child's own clock.
func newHeldPool(t *testing.T, lim Limits, hold time.Duration) *Pool {
	t.Helper()
	return testPool(t, 1, lim, func(o *Options) {
		o.WorkerEnv = append(WorkerEnv(), fmt.Sprintf("WORKERD_JOB_START_DELAY_MS=%d", hold.Milliseconds()))
	})
}

func runJob(t *testing.T, ctx context.Context, p *Pool, class Class, code string, inputs ...string) (*Batch, error) {
	t.Helper()
	return p.Run(ctx, Job{Code: code, Inputs: inputs, Class: class})
}

const quickCode = `function key(r) { return 'k:' + r.length; }`

// THE NATIVE SPINNER: the measured case vm.Interrupt cannot reach —
// [].reduce.call over an absent-element array-like loops in native Go
// for the whole length without ever calling the callback (78s at 1e9).
const nativeSpin = `function key(r) { return [].reduce.call({ length: 1e9 }, function (a) { return 1; }); }`

// A char-arithmetic loop: ~0.5ms per result on a quiet host at 6,000
// iterations (the reviewer's probe shape — 500 of them sit near the
// 250ms slot), ~1.7ms at 20,000.
const workCode = `function key(r) { var n = 0; for (var i = 0; i < %d; i++) { n += (r.charCodeAt(i %% r.length) * i) %% 7; } return 'k:' + n; }`

const halfMillisecondCode = `function key(r) { var n = 0; for (var i = 0; i < 6000; i++) { n += (r.charCodeAt(i % r.length) * i) % 7; } return 'k:' + n; }`

func probeInputs(n int) []string {
	inputs := make([]string, n)
	for i := range inputs {
		inputs[i] = fmt.Sprintf(`{"status":"failed","message":"case %d","trace":"at t (a.test:1:1)"}`, i)
	}
	return inputs
}

// shape renders a batch's tally for a failure message (a job that never
// ran answers no batch at all).
func shape(b *Batch) string {
	if b == nil {
		return "<no batch>"
	}
	return fmt.Sprintf("%+v", b.Stats)
}

// kinds tallies a batch's outcomes by kind.
func kinds(b *Batch) map[Kind]int {
	out := map[Kind]int{}
	for _, r := range b.Results {
		var breach *Breach
		var script *ScriptError
		switch {
		case r.Err == nil:
			out["key"]++
		case errors.As(r.Err, &breach):
			out[breach.Kind]++
		case errors.As(r.Err, &script):
			out[script.Kind]++
		case errors.Is(r.Err, ErrCancelled):
			out[KindCancelled]++
		default:
			out[Kind("unknown:"+fmt.Sprintf("%T", r.Err))]++
		}
	}
	return out
}

// --- THE CHILD ---

// A worker started WITHOUT limits lowers its own, re-execs, and
// greets with every one of them in force; the parent keeps the
// greeting.
func TestChildGreetsWithItsLimitsInForce(t *testing.T) {
	c, err := startChild(context.Background(), workerSpec{Argv: fixtureWorker(t), Env: WorkerEnv()})
	if err != nil {
		t.Fatal(err)
	}
	g := c.greeting
	if g.Pid == os.Getpid() {
		t.Fatal("the worker is not a separate process")
	}
	if g.Engine != EngineVersion || g.Proto != protoVersion {
		t.Errorf("greeting: engine %q proto %d", g.Engine, g.Proto)
	}
	if g.AddressSpace != WorkerAddressSpace {
		t.Errorf("address-space limit in force: %d, want %d", g.AddressSpace, WorkerAddressSpace)
	}
	if g.CPUSoftMS != WorkerCPUSoft.Milliseconds() || g.CPUHardMS != WorkerCPUHard.Milliseconds() {
		t.Errorf("cpu limits in force: %d/%dms, want %d/%dms", g.CPUSoftMS, g.CPUHardMS, WorkerCPUSoft.Milliseconds(), WorkerCPUHard.Milliseconds())
	}
	if g.NoFile != WorkerOpenFiles {
		t.Errorf("open-files limit in force: %d, want %d", g.NoFile, WorkerOpenFiles)
	}
	if g.FileSize != WorkerFileSize {
		t.Errorf("file-size limit in force: %d, want %d", g.FileSize, WorkerFileSize)
	}
	if g.CPUms < 0 {
		t.Errorf("the greeting's cpu time: %dms", g.CPUms)
	}
	// a worker with nothing to do exits cleanly on its parent's EOF
	if x := c.finish(); !x.clean() {
		t.Errorf("a worker with nothing to do must exit cleanly: %+v %s", x, x.head())
	}
}

// LOW-7: a worker started under an address-space ceiling an operator
// already set (`ulimit -v`, here util-linux's prlimit) must still put
// its OTHER limits in force — it used to skip the whole handoff, losing
// CPU, NOFILE, FSIZE and CORE while greeting as if all were well.
func TestChildUnderAnOperatorCeilingStillAppliesItsLimits(t *testing.T) {
	argv := fixtureWorker(t)
	if _, err := exec.LookPath("prlimit"); err != nil {
		t.Skip("no prlimit(1) on this host to pre-set the ceiling")
	}
	// The audit question for any exec: the checked-in fixture under a
	// pre-set RLIMIT_AS — prlimit sets the limit and execs it; no shell,
	// no composed string, no test input.
	cmd := exec.CommandContext(t.Context(), "prlimit", "--as="+strconv.FormatUint(WorkerAddressSpace, 10), "--", argv[0], argv[1]) //nolint:gosec // audited — the comment above
	cmd.Env = WorkerEnv()
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	hb := &headBuffer{max: 64 << 10}
	cmd.Stderr = hb
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	f, err := newFrameReader(out).frame()
	_ = in.Close()
	_ = cmd.Wait()
	if err != nil {
		t.Fatalf("the fixture under a pre-set ceiling did not greet: %v (%s)", err, hb.String())
	}
	// the ceiling was already in force, so the worker did not re-exec;
	// every other limit must be there anyway
	if f.CPUSoftMS != WorkerCPUSoft.Milliseconds() || f.NoFile != WorkerOpenFiles || f.FileSize != WorkerFileSize {
		t.Errorf("a worker under an operator's ceiling lost its other limits: cpu %dms, open files %d, file size %d", f.CPUSoftMS, f.NoFile, f.FileSize)
	}
	if err := validateReady(f); err != nil {
		t.Errorf("the greeting must pass the parent's checks: %v", err)
	}
}

// A command that is not a worker greets with garbage or exits: nothing
// runs, and the refusal carries the child's last words.
func TestChildThatIsNotAWorkerIsRefused(t *testing.T) {
	argv := fixtureWorker(t)
	_, err := startChild(context.Background(), workerSpec{Argv: []string{argv[0], "not-the-subcommand"}, Env: WorkerEnv()})
	var se *SandboxError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "did not greet") {
		t.Fatalf("want a sandbox refusal naming the missing greeting, got %v", err)
	}
	if !strings.Contains(se.Detail, "usage:") {
		t.Errorf("the refusal must carry the child's stderr: %q", se.Detail)
	}
}

// The greeting's checks fail closed, each on its own.
func TestValidateReadyFailsClosed(t *testing.T) {
	good := &frame{Op: opReady, Proto: protoVersion, Engine: EngineVersion,
		AddressSpace: WorkerAddressSpace, CPUSoftMS: WorkerCPUSoft.Milliseconds(), CPUHardMS: WorkerCPUHard.Milliseconds(),
		NoFile: WorkerOpenFiles, FileSize: WorkerFileSize}
	if err := validateReady(good); err != nil {
		t.Fatalf("a good greeting must pass: %v", err)
	}
	cases := map[string]func(*frame){
		"first frame is a result":  func(f *frame) { f.Op = opResult },
		"protocol":                 func(f *frame) { f.Proto = protoVersion + 1 },
		"engine":                   func(f *frame) { f.Engine = "goja-something-else" },
		"no address-space limit":   func(f *frame) { f.AddressSpace = 0 },
		"address-space limit high": func(f *frame) { f.AddressSpace = 8 << 30 },
		"no cpu limit":             func(f *frame) { f.CPUSoftMS = 0 },
		"cpu limit high":           func(f *frame) { f.CPUSoftMS = 3600_000 },
		"open files unlimited":     func(f *frame) { f.NoFile = -1 },
		"open files not reported":  func(f *frame) { f.NoFile = 0 },
		"open files high":          func(f *frame) { f.NoFile = 4096 },
		"file size unlimited":      func(f *frame) { f.FileSize = -1 },
		"files may be written":     func(f *frame) { f.FileSize = 1 << 20 },
		// THE FAIL-CLOSED PINS (the security re-review's LOW-7): the
		// kernelLimits reader starts FileSize at -1 so a FAILED getrlimit
		// refuses (never reads as 0 = in force); the wire field is never
		// omitempty so the greeting always carries the truth. (A frame
		// that literally omits the field decodes as Go's zero — the
		// JSON decoder's nature — so the refusal lives at the READER:
		// pinned in TestKernelLimitsFailsClosedOnGetSize below.)
	}
	for name, mutate := range cases {
		f := *good
		mutate(&f)
		err := validateReady(&f)
		var se *SandboxError
		if !errors.As(err, &se) {
			t.Errorf("%s: want a sandbox refusal, got %v", name, err)
		}
	}
}

func TestStartHintNamesTheStaticBuild(t *testing.T) {
	if h := startHint(exitInfo{stderr: "fatal error: runtime: out of memory\n"}); !strings.Contains(h, "CGO_ENABLED=0") {
		t.Errorf("an out-of-memory start must name the static build: %q", h)
	}
	if h := startHint(exitInfo{stderr: "runtime/cgo: pthread_create failed"}); !strings.Contains(h, "static") {
		t.Errorf("a cgo thread failure must name the static build: %q", h)
	}
	if h := startHint(exitInfo{stderr: "something else"}); h != "" {
		t.Errorf("no hint without the cause: %q", h)
	}
}

// --- THE WIRE, IN PROCESS ---

// served is serve() running over pipes so a test can drive it frame by
// frame. Its writer is the parent's side of the worker's stdin; the
// reader collects everything the worker writes.
//
// stdin's end CANCELS a running job (a server that dies must not leave
// a worker spinning for a ghost) — so a test keeps stdin open until
// the job's `done` frame, exactly as the parent does.
type served struct {
	t      *testing.T
	in     io.WriteCloser
	outW   *io.PipeWriter
	mu     sync.Mutex
	buf    bytes.Buffer
	done   chan error
	copied chan struct{}
}

func serveOn(t *testing.T) *served {
	t.Helper()
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	s := &served{t: t, in: inW, outW: outW, done: make(chan error, 1), copied: make(chan struct{})}
	go func() { s.done <- serve(inR, outW, io.Discard) }()
	go func() {
		_, _ = io.Copy(writerFunc(s.collect), outR)
		close(s.copied)
	}()
	return s
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func (s *served) collect(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

// frames answers everything the worker has written so far (a frame
// still being written is not answered yet).
func (s *served) frames() []*frame {
	s.mu.Lock()
	b := s.buf.Bytes()
	s.mu.Unlock()
	fr := newFrameReader(bytes.NewReader(b))
	var out []*frame
	for {
		f, err := fr.frame()
		if err != nil {
			return out
		}
		out = append(out, f)
	}
}

// waitForN blocks until the worker wrote n frames of the op, or fails
// after a bound.
func (s *served) waitForN(op string, n int) {
	s.t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if len(framesOf(s.frames(), op)) >= n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	s.t.Fatalf("the worker never wrote %d %q frame(s); it wrote %+v", n, op, s.frames())
}

func (s *served) waitFor(op string) { s.waitForN(op, 1) }

// finish ends stdin and answers serve's own result.
func (s *served) finish() error {
	s.t.Helper()
	_ = s.in.Close()
	err := <-s.done
	_ = s.outW.Close()
	<-s.copied
	return err
}

func parseFrames(t *testing.T, b []byte) []*frame {
	t.Helper()
	fr := newFrameReader(bytes.NewReader(b))
	var out []*frame
	for {
		f, err := fr.frame()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatalf("parsing the worker's output: %v", err)
		}
		out = append(out, f)
	}
}

func framesOf(fs []*frame, op string) []*frame {
	var out []*frame
	for _, f := range fs {
		if f.Op == op {
			out = append(out, f)
		}
	}
	return out
}

func sendJob(w io.Writer, id uint64, code string, lim Limits, inputs ...string) {
	_ = writeFrame(w, jobFrame(id, code, len(inputs), lim, 10*time.Second))
	for _, in := range inputs {
		_ = writeRecord(w, []byte(in))
	}
}

// blockerLimits: a spinner no STEP budget stops, so the per-result
// wall cap is what ends it — with these a one-result job holds its slot
// for about `wall`. (The default step budget ends a spinner in ~40ms,
// which no queue test can lean on.)
func blockerLimits(wall, budget time.Duration) Limits {
	return Limits{Steps: 1 << 40, ResultWall: wall, JobBudget: budget}
}

// waitForRunning blocks until n job(s) occupy slots — the blocker
// pattern the queue tests rest on — or fails after a bound.
func waitForRunning(t *testing.T, p *Pool, n int32) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if p.running.Load() == n {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("want %d job(s) in a slot, have %d", n, p.running.Load())
}

func TestServeStreamsEveryAnswer(t *testing.T) {
	s := serveOn(t)
	sendJob(s.in, 7, `function key(r) { if (r === 'SPIN') { for (;;) {} } return 'k:' + r.length; }`, Limits{Steps: 1000}, "a", "bb", "SPIN")
	s.waitFor(opDone)
	fs := parseFrames(t, s.mustBytes(s.finish()))
	got := framesOf(fs, opReady)
	if len(got) != 1 || got[0].Engine != EngineVersion || got[0].Proto != protoVersion {
		t.Fatalf("want one greeting naming the engine and the protocol, got %+v", got)
	}
	// in process there are no kernel limits: any parent must refuse
	// such a greeting (fail closed) — unlike the exec'd worker's
	if err := validateReady(got[0]); err == nil {
		t.Fatalf("a greeting without limits in force must be refused: %+v", got[0])
	}
	res := framesOf(fs, opResult)
	if len(res) != 3 {
		t.Fatalf("want 3 results, got %d (%+v)", len(res), res)
	}
	for i, f := range res {
		if f.ID != 7 || f.Seq != i {
			t.Errorf("result %d: id %d seq %d", i, f.ID, f.Seq)
		}
	}
	if r := res[0].resultOf(); r.Err != nil || r.Key != "k:1" {
		t.Errorf("result 0: %+v", r)
	}
	if r := res[1].resultOf(); r.Err != nil || r.Key != "k:2" {
		t.Errorf("result 1: %+v", r)
	}
	var b *Breach
	if r := res[2].resultOf(); !errors.As(r.Err, &b) || b.Kind != KindStep || r.Steps < 1000 {
		t.Errorf("result 2: want a step breach, got %+v", r)
	}
	if d := framesOf(fs, opDone); len(d) != 1 || d[0].OK != 2 || d[0].Breaches != 1 {
		t.Errorf("the tally: %+v", d)
	}
}

// Code that does not compile answers every result identically, without
// a single step run.
func TestServeAnswersACompileErrorForEveryResult(t *testing.T) {
	s := serveOn(t)
	sendJob(s.in, 1, `function key(r) { return 1 +; }`, Limits{}, "x", "x", "x")
	s.waitFor(opDone)
	res := framesOf(parseFrames(t, s.mustBytes(s.finish())), opResult)
	if len(res) != 3 {
		t.Fatalf("want 3 results, got %d", len(res))
	}
	for i, f := range res {
		r := f.resultOf()
		var se *ScriptError
		if !errors.As(r.Err, &se) || se.Kind != KindCompile || f.Steps != 0 || f.Repeat != (i > 0) {
			t.Errorf("result %d: %+v %v", i, f, r.Err)
		}
	}
}

// A caller's cancel reaches the running VM: the spinner answers
// cancelled (nobody's breach), the rest never start, and the worker
// lives on to the tally.
func TestServeCallerCancelIsNotABreach(t *testing.T) {
	s := serveOn(t)
	sendJob(s.in, 9, `function key(r) { for (;;) {} }`, Limits{Steps: 1 << 40, ResultWall: 10 * time.Second}, "r0", "r1", "r2", "r3", "r4")
	time.Sleep(150 * time.Millisecond) // the first result is spinning
	_ = writeFrame(s.in, &frame{Op: opCancel, ID: 9, Reason: cancelReasonCaller})
	start := time.Now()
	s.waitFor(opDone)
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("the cancel took %v to land", d)
	}
	res := framesOf(parseFrames(t, s.mustBytes(s.finish())), opResult)
	if len(res) != 5 {
		t.Fatalf("want every result answered (cancelled counts), got %d", len(res))
	}
	for i, f := range res {
		if f.Kind != string(KindCancelled) || f.Breach {
			t.Errorf("result %d: want cancelled and not a breach, got %s breach=%v (%s)", i, f.Kind, f.Breach, f.Msg)
		}
	}
}

// THE TWO CLOCKS, ON THE WIRE (HIGH-2): the child's own budget is wide
// open (ten seconds) and the parent's cancel names the slot deadline —
// the parent always wins this race by construction. The result in
// flight is a slot_deadline breach and the rest never ran: the breaker
// counts them; a cancel is nobody's breach.
func TestServeSlotDeadlineCancelIsABreach(t *testing.T) {
	s := serveOn(t)
	sendJob(s.in, 11, `function key(r) { for (;;) {} }`, Limits{Steps: 1 << 40, ResultWall: 10 * time.Second}, "r0", "r1", "r2", "r3", "r4")
	time.Sleep(150 * time.Millisecond) // the first result is spinning
	_ = writeFrame(s.in, &frame{Op: opCancel, ID: 11, Reason: cancelReasonSlot})
	s.waitFor(opDone)
	fs := parseFrames(t, s.mustBytes(s.finish()))
	res := framesOf(fs, opResult)
	if len(res) != 5 {
		t.Fatalf("want every result answered, got %d", len(res))
	}
	for i, f := range res {
		r := f.resultOf()
		want, msg := KindNotRun, "not run: the CPU-pool slot budget is spent"
		if i == 0 {
			want, msg = KindDeadline, "the CPU-pool slot budget is spent"
		}
		var b *Breach
		if !errors.As(r.Err, &b) || b.Kind != want || !errors.Is(r.Err, ErrDetectorBudget) {
			t.Errorf("result %d: want a %s breach, got %v", i, want, r.Err)
		} else if b.Msg != msg {
			t.Errorf("result %d: message %q, want %q", i, b.Msg, msg)
		}
	}
	if d := framesOf(fs, opDone); len(d) != 1 || d[0].Breaches != 5 || d[0].Cancelled != 0 {
		t.Errorf("the tally must count breaches and no cancel: %+v", d)
	}
	// a cancel that names no reason is a caller's
	s2 := serveOn(t)
	sendJob(s2.in, 12, `function key(r) { for (;;) {} }`, Limits{Steps: 1 << 40, ResultWall: 10 * time.Second}, "r0")
	time.Sleep(150 * time.Millisecond)
	_ = writeFrame(s2.in, &frame{Op: opCancel, ID: 12})
	s2.waitFor(opDone)
	if f := framesOf(parseFrames(t, s2.mustBytes(s2.finish())), opResult)[0]; f.Kind != string(KindCancelled) || f.Breach {
		t.Errorf("a reasonless cancel is a caller's: %+v", f)
	}
}

// A worker whose stdin ends under a running job stops the job (no
// orphan spins for a ghost parent) and exits cleanly.
func TestServeStopsTheJobWhenStdinEnds(t *testing.T) {
	s := serveOn(t)
	sendJob(s.in, 5, `function key(r) { for (;;) {} }`, Limits{Steps: 1 << 40, ResultWall: 10 * time.Second}, "a", "b")
	time.Sleep(100 * time.Millisecond)
	start := time.Now()
	fs := parseFrames(t, s.mustBytes(s.finish())) // finish ends stdin
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("the job kept running %v after stdin ended", d)
	}
	res := framesOf(fs, opResult)
	if len(res) != 2 {
		t.Fatalf("want the running job answered before the exit, got %+v", res)
	}
	for i, f := range res {
		if f.Kind != string(KindCancelled) {
			t.Errorf("result %d: want cancelled, got %s", i, f.Kind)
		}
	}
	if len(framesOf(fs, opDone)) != 1 {
		t.Errorf("the tally must still be written: %+v", res)
	}
}

// THE WARM CHILD, ON THE WIRE: one worker serves job after job over the
// same pipe, each answered in full and tallied, and exits cleanly when
// the pipe ends.
func TestServeRunsJobAfterJobOnOneWorker(t *testing.T) {
	s := serveOn(t)
	const n = 3
	for id := 1; id <= n; id++ {
		// the wire's law: one job at a time — the next goes in only after
		// the previous tally, exactly as the pool sends them
		sendJob(s.in, uint64(id), fmt.Sprintf("function key(r) { return 'k:' + r + '#%d'; }", id), Limits{}, "a", "bb")
		s.waitForN(opDone, id)
	}
	fs := parseFrames(t, s.mustBytes(s.finish()))
	if got := framesOf(fs, opReady); len(got) != 1 {
		t.Fatalf("one greeting for %d jobs, got %d", n, len(got))
	}
	for id := 1; id <= n; id++ {
		res := framesOf(fs, opResult)
		var mine []*frame
		for _, f := range res {
			if f.ID == uint64(id) {
				mine = append(mine, f)
			}
		}
		if len(mine) != 2 {
			t.Fatalf("job %d: want 2 results, got %+v", id, mine)
		}
		want := []string{"k:a", "k:bb"}
		for i, f := range mine {
			if r := f.resultOf(); r.Err != nil || r.Key != fmt.Sprintf("%s#%d", want[i], id) || f.Seq != i {
				t.Errorf("job %d, result %d: %+v", id, i, r)
			}
		}
	}
	tallies := framesOf(fs, opDone)
	if len(tallies) != n {
		t.Fatalf("want %d tallies, got %d", n, len(tallies))
	}
	for i, d := range tallies {
		if d.ID != uint64(i+1) || d.OK != 2 || d.CPUms < tallies[0].CPUms {
			t.Errorf("tally %d: %+v (the worker's cpu time never runs backwards)", i, d)
		}
	}
}

// An unknown op and a second concurrent job are protocol errors: the
// worker answers and stops.
func TestServeRefusesABrokenWire(t *testing.T) {
	s := serveOn(t)
	_ = writeFrame(s.in, &frame{Op: "nonsense"})
	if err := s.finish(); !errors.Is(err, errProtocol) {
		t.Fatalf("an unknown op is a protocol error, got %v", err)
	}
	if fs := parseFrames(t, s.bytes()); len(framesOf(fs, opReady)) != 1 {
		t.Fatal("the greeting must precede the refusal")
	}

	s2 := serveOn(t)
	sendJob(s2.in, 1, `function key(r) { for (;;) {} }`, Limits{Steps: 1 << 40, ResultWall: 10 * time.Second}, "spin")
	time.Sleep(100 * time.Millisecond)
	sendJob(s2.in, 2, `function key(r) { return 'k'; }`, Limits{})
	s2.waitFor(opFatal)
	if err := s2.finish(); !errors.Is(err, errProtocol) {
		t.Fatalf("a second concurrent job is a protocol error, got %v", err)
	}
	f := framesOf(parseFrames(t, s2.bytes()), opFatal)
	if len(f) != 1 || !strings.Contains(f[0].Msg, "already running") {
		t.Errorf("want a fatal naming the second job, got %+v", f)
	}
}

// bytes answers everything the worker wrote.
func (s *served) bytes() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]byte(nil), s.buf.Bytes()...)
}

// mustBytes answers everything written and requires a clean exit.
func (s *served) mustBytes(err error) []byte {
	s.t.Helper()
	if err != nil {
		s.t.Fatalf("serve: %v", err)
	}
	return s.bytes()
}

func TestJobFrameCarriesTheCode(t *testing.T) {
	jf := jobFrame(3, "function key(r) {}", 2, Limits{Steps: 9}, 1500*time.Millisecond)
	if jf.Op != opJob || jf.ID != 3 || jf.Code != "function key(r) {}" || jf.N != 2 || jf.BudgetMS != 1500 || jf.Limits == nil || jf.Limits.Steps != 9 {
		t.Errorf("the job header: %+v", jf)
	}
}

// The cancel frame names the budget that ended the job, and the child
// reads the name back as the cause the engine classifies by.
func TestCancelFrameCarriesItsReason(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	if f := cancelFrame(1, ctx); f.Op != opCancel || f.ID != 1 || f.Reason != cancelReasonCaller {
		t.Errorf("a live context is no cancel yet: %+v", f)
	}
	cancel(context.Canceled)
	if f := cancelFrame(1, ctx); f.Reason != cancelReasonCaller {
		t.Errorf("a caller's cancel: %+v", f)
	}
	sctx, expiry := context.WithDeadlineCause(context.Background(), time.Now().Add(-time.Second), ErrSlotDeadline)
	defer expiry()
	<-sctx.Done()
	if f := cancelFrame(2, sctx); f.Reason != cancelReasonSlot {
		t.Errorf("the slot deadline: %+v", f)
	}
	if err := (&frame{Reason: cancelReasonSlot}).cancelCause(); !errors.Is(err, ErrSlotDeadline) {
		t.Errorf("a slot-deadline cancel must carry ErrSlotDeadline: %v", err)
	}
	if err := (&frame{Reason: cancelReasonCaller}).cancelCause(); !errors.Is(err, ErrCancelled) || errors.Is(err, ErrDetectorBudget) {
		t.Errorf("a caller's cancel must be a plain cancel: %v", err)
	}
	if err := (&frame{}).cancelCause(); !errors.Is(err, ErrCancelled) || errors.Is(err, ErrDetectorBudget) {
		t.Errorf("a reasonless cancel is a caller's: %v", err)
	}
}

func TestFrameRoundTrip(t *testing.T) {
	cases := []Result{
		{Key: "k", Steps: 3, Wall: time.Millisecond, Console: "hi\n"},
		{},
		{Err: &Breach{Kind: KindStep, Msg: "spent", Steps: 9}},
		{Err: &Breach{Kind: KindDeadline, Msg: "the CPU-pool slot budget is spent", Steps: 9}},
		{Err: &ScriptError{Kind: KindScript, Msg: "TypeError: x at key (detector:1:1)", Repeat: true}},
		{Err: &Cancelled{Cause: context.Canceled}},
		{Err: &Cancelled{Cause: errParentCancel}},
	}
	for i, r := range cases {
		back := resultFrame(1, i, r).resultOf()
		if back.Key != r.Key || back.Steps != r.Steps || back.Wall != r.Wall || back.Console != r.Console {
			t.Errorf("case %d: key/steps/wall/console do not round-trip: %+v vs %+v", i, back, r)
		}
		switch {
		case r.Err == nil:
			if back.Err != nil {
				t.Errorf("case %d: want no error, got %v", i, back.Err)
			}
		case IsBreach(r.Err) != IsBreach(back.Err), errors.Is(r.Err, ErrCancelled) != errors.Is(back.Err, ErrCancelled):
			t.Errorf("case %d: the error's family does not round-trip: %v vs %v", i, back.Err, r.Err)
		}
	}
}

// --- THE PARENT'S SETTLEMENT AND THE RETIRE LINE ---

// A child that answered `cancelled` while the parent's own cause is the
// slot deadline: those answers ARE the budget being spent.
func TestSettleDeadlineCancelsTurnsCancelsIntoBreaches(t *testing.T) {
	spin := func() Result { return Result{Err: &Cancelled{Cause: errParentCancel}} }
	b := &Batch{Results: []Result{
		{Key: "k0"}, spin(), spin(), spin(),
		{Key: "k1"}, // an answer between cancels is not touched
		spin(),
	}}
	settleDeadlineCancels(b, len(b.Results))
	want := []Kind{"", KindDeadline, KindNotRun, KindNotRun, "", KindNotRun}
	var breach *Breach
	for i, r := range b.Results {
		if want[i] == "" {
			if r.Err != nil {
				t.Errorf("result %d: an answered result must not be touched: %v", i, r.Err)
			}
			continue
		}
		if !errors.As(r.Err, &breach) || breach.Kind != want[i] || !errors.Is(r.Err, ErrDetectorBudget) {
			t.Errorf("result %d: want a %s breach, got %v", i, want[i], r.Err)
		}
	}
	// only what the child answered is settled
	b = &Batch{Results: []Result{spin(), spin()}}
	settleDeadlineCancels(b, 1)
	if !errors.Is(b.Results[1].Err, ErrCancelled) {
		t.Errorf("a result the child never answered is the caller's: %v", b.Results[1].Err)
	}
}

// The retire line is half the soft CPU limit the greeting reported.
func TestChildRetiresAtHalfItsCPUAllowance(t *testing.T) {
	c := &child{greeting: &frame{CPUSoftMS: 2000}}
	for cpu, want := range map[int64]bool{0: false, 999: false, 1000: true, 1999: true} {
		if got := c.retiring(cpu); got != want {
			t.Errorf("retiring(%dms) = %v, want %v", cpu, got, want)
		}
	}
	// no soft limit in force (the in-process shape): never
	c.greeting.CPUSoftMS = 0
	if c.retiring(1 << 40) {
		t.Error("without a CPU limit there is no line to cross")
	}
}

// --- THE POOL ---

// The full path, parent → child → wire → engine: the spike's golden
// answers byte-for-byte through two 500-result jobs, each inside the
// slot budget — with the spawn off the clock, a clean batch is script
// time alone.
func TestPoolAnswersTheSpikeGoldenThroughChildren(t *testing.T) {
	inputs, keys := readGolden(t)
	p := newTestPool(t, 2, Limits{})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	for _, part := range []struct {
		base int
		in   []string
	}{{0, inputs[:500]}, {500, inputs[500:]}} {
		b, err := runJob(t, ctx, p, ClassConsumer, referenceJS(t), part.in...)
		if err != nil {
			t.Fatalf("job %d: %v", part.base, err)
		}
		for i, r := range b.Results {
			if r.Err != nil || r.Key != keys[part.base+i] {
				t.Fatalf("result %d: want %q, got %q (%v)", part.base+i, keys[part.base+i], r.Key, r.Err)
			}
		}
		t.Logf("a cold 500-result job: queued %v, spawned %v, in the slot %v (%.0f µs/result), cpu %v", b.QueueWait, b.Spawn, b.Slot,
			float64(b.Slot.Microseconds())/500, b.CPU)
		if b.Warm {
			t.Errorf("the first job on a slot spawns: %+v", b)
		}
	}
	if s := p.Stats(); s.Jobs != 2 || s.Kills != 0 || s.Deaths != 0 || s.Spawns != 2 || s.Reused != 0 {
		t.Errorf("stats: %+v", s)
	}
}

// THE KILL: a native call the interrupt cannot reach is SIGKILLed
// after the grace; the result in flight is the breach, the rest never
// ran — and the next job runs on a fresh child.
func TestPoolKillsAStuckChildAndServesTheNextJob(t *testing.T) {
	p := newTestPool(t, 1, Limits{JobBudget: 300 * time.Millisecond, KillGrace: 300 * time.Millisecond})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	inputs := []string{"a", "b", "c", "d", "e"}
	start := time.Now()
	b, err := runJob(t, ctx, p, ClassConsumer, nativeSpin, inputs...)
	if d := time.Since(start); d > 4*time.Second {
		t.Fatalf("the kill took %v: budget 300ms + grace 300ms", d)
	}
	if !errors.Is(err, ErrDetectorBudget) || b == nil {
		t.Fatalf("want the budget breach with the batch, got %v / %v", b, err)
	}
	wantKind(t, b.Results[0], KindKilled, true)
	for i, r := range b.Results[1:] {
		wantKind(t, r, KindNotRun, true)
		_ = i
	}
	if s := p.Stats(); s.Kills != 1 || s.BreachJobs != 1 {
		t.Errorf("stats: %+v", s)
	}
	next, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a", "b")
	if err != nil || next.Stats.OK != 2 || next.Results[0].Key != "k:1" {
		t.Fatalf("the job after the kill must run on a fresh child: %+v %v", next, err)
	}
	if s := p.Stats(); s.Jobs != 2 || s.Spawns != 2 {
		t.Errorf("stats: %+v (the killed child's replacement is the second spawn)", s)
	}
}

// THE MEMORY LIMIT: repeat(1e9) needs more than the address-space
// ceiling; the runtime dies inside it and the death is the breach.
func TestPoolMemoryLimitEndsTheAllocatingChild(t *testing.T) {
	p := newTestPool(t, 1, Limits{JobBudget: 10 * time.Second, KillGrace: 10 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	start := time.Now()
	b, err := runJob(t, ctx, p, ClassConsumer, `function key(r) { return 'x'.repeat(1e9); }`, "a", "b")
	d := time.Since(start)
	if d > 9*time.Second {
		t.Fatalf("the memory limit took %v to end the child", d)
	}
	t.Logf("repeat(1e9): the worker died in %v", d)
	if b == nil || !errors.Is(err, ErrDetectorBudget) {
		t.Fatalf("want the budget breach with the batch, got %v / %v", b, err)
	}
	wantKind(t, b.Results[0], KindMemory, true)
	wantKind(t, b.Results[1], KindNotRun, true)
	if s := p.Stats(); s.Deaths != 1 || s.Kills != 0 {
		t.Errorf("stats: %+v", s)
	}
}

// THE CPU LIMIT: with the slot budget wide open, the kernel's own
// limit ends a child that spins in native code — a classified exit,
// not a hang.
func TestPoolCPULimitEndsASpinningChild(t *testing.T) {
	p := newTestPool(t, 1, Limits{JobBudget: 30 * time.Second, KillGrace: 30 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	start := time.Now()
	b, err := runJob(t, ctx, p, ClassConsumer, nativeSpin, "a")
	d := time.Since(start)
	// the soft limit is 2s of PROCESS cpu time: with two procs that can
	// elapse in less than 2s of wall time — never in an instant
	if d < WorkerCPUSoft/2 || d > 12*time.Second {
		t.Fatalf("the CPU limit must end the child near %v, took %v", WorkerCPUSoft, d)
	}
	t.Logf("the kernel ended the spinning worker after %v", d)
	if b == nil || !errors.Is(err, ErrDetectorBudget) {
		t.Fatalf("want the budget breach with the batch, got %v / %v", b, err)
	}
	wantKind(t, b.Results[0], KindCPU, true)
	if s := p.Stats(); s.Deaths != 1 || s.Kills != 0 {
		t.Errorf("stats: %+v", s)
	}
}

// THE WARM CHILD (MEDIUM-3): the second job on a slot reuses the child
// that greeted for the first — no spawn, no handshake; a clean batch is
// script time alone.
func TestPoolKeepsAWarmChildPerSlot(t *testing.T) {
	p := newTestPool(t, 1, Limits{})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	inputs := probeInputs(200)
	var cold, warm *Batch
	for i := 0; i < 4; i++ {
		b, err := runJob(t, ctx, p, ClassConsumer, quickCode, inputs...)
		if err != nil || b.Stats.OK != 200 {
			t.Fatalf("job %d: %+v %v", i, shape(b), err)
		}
		if i == 0 {
			cold = b
		} else {
			warm = b
		}
	}
	if cold.Spawn <= 0 || cold.Warm {
		t.Errorf("the first job on a slot spawns: %+v", cold)
	}
	if warm == nil || !warm.Warm || warm.Spawn != 0 {
		t.Errorf("a job after the first runs on the warm child: warm=%v spawn=%v", warm != nil && warm.Warm, warm.Spawn)
	}
	t.Logf("cold 200-result job: spawn %v, slot %v; warm: queued %v, slot %v (%.0f µs/result)", cold.Spawn, cold.Slot, warm.QueueWait, warm.Slot,
		float64(warm.Slot.Microseconds())/200)
	if s := p.Stats(); s.Spawns != 1 || s.Reused != 3 || s.Jobs != 4 || s.Retired != 0 || s.Deaths != 0 {
		t.Errorf("stats: %+v (one spawn, three warm jobs)", s)
	}
	if c := p.warmChild(0); c == nil || c.jobs != 4 {
		t.Errorf("the slot's warm child tallied every job: %+v", c)
	}
}

// A warm child that went away between jobs is replaced, and its death
// is nobody's breach: the job after it answers as if nothing happened.
func TestPoolReplacesAWarmChildThatDiedBetweenJobs(t *testing.T) {
	p := newTestPool(t, 1, Limits{})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if b, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a"); err != nil || b.Stats.OK != 1 {
		t.Fatalf("the warm-up job: %+v %v", shape(b), err)
	}
	warm := p.warmChild(0)
	if warm == nil {
		t.Fatal("the slot holds no warm child")
	}
	// killed behind the pool's back; the reader queues the end-of-stream
	// within the kernel's wakeup latency
	if err := warm.cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) && !warm.deadWhileIdle() {
		time.Sleep(2 * time.Millisecond)
	}
	b, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a")
	if err != nil || b.Stats.OK != 1 || b.Warm || b.Spawn <= 0 {
		t.Fatalf("the job after an idle death must run, on a fresh child: %+v %v", shape(b), err)
	}
	if c := p.warmChild(0); c == warm {
		t.Fatal("the dead child is still the slot's warm one")
	}
	if s := p.Stats(); s.Spawns != 2 || s.Deaths != 1 || s.Kills != 0 || s.BreachJobs != 0 {
		t.Errorf("stats: %+v (a replacement spawn, one death, no breach)", s)
	}
}

// A job the caller withdrew leaves its child warm: it answered the
// cancel and the tally.
func TestPoolKeepsTheChildAfterACallerCancel(t *testing.T) {
	p := newTestPool(t, 1, blockerLimits(10*time.Second, 10*time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	qctx, qcancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer qcancel()
	b, err := runJob(t, qctx, p, ClassConsumer, `function key(r) { for (;;) {} }`, "a", "b")
	if b == nil || !errors.Is(err, ErrCancelled) || IsBreach(err) || b.Stats.Cancelled != 2 {
		t.Fatalf("a withdrawn job answers cancels: %+v %v", shape(b), err)
	}
	next, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a")
	if err != nil || next.Stats.OK != 1 || !next.Warm {
		t.Fatalf("the child that answered the cancel is warm: warm=%v %v", next.Warm, err)
	}
	if s := p.Stats(); s.Spawns != 1 || s.Deaths != 0 || s.Kills != 0 || s.BreachJobs != 0 {
		t.Errorf("stats: %+v", s)
	}
}

// A warm child retires at half its CPU allowance: RLIMIT_CPU is a
// process-lifetime counter, so the job that crosses the line is
// answered in full and the next job spawns a fresh child — no healthy
// job ever meets the limit.
func TestPoolRetiresAWarmChildAtItsCPUAllowance(t *testing.T) {
	lim := Limits{Steps: 1 << 40, ResultWall: 500 * time.Millisecond, JobBudget: 10 * time.Second}
	p := newTestPool(t, 1, lim)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	// three results spinning to their wall cap: ~1.5s of CPU, past the
	// 1s line and under the 2s limit
	b, err := runJob(t, ctx, p, ClassConsumer, `function key(r) { for (;;) {} }`, "a", "b", "c")
	if b == nil || b.Stats.Breaches != 3 {
		t.Fatalf("the burning job answers in full: %+v %v", shape(b), err)
	}
	if b.CPU < WorkerCPUSoft/2 {
		t.Fatalf("the burning job: %s %v — under the retire line, the oracle cannot see a retirement", shape(b), b.CPU)
	}
	if c := p.warmChild(0); c != nil {
		t.Fatal("a child past its CPU allowance must not stay warm")
	}
	next, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a")
	if err != nil || next.Stats.OK != 1 || next.Warm {
		t.Fatalf("the job after a retirement runs on a fresh child: warm=%v %v", next.Warm, err)
	}
	if s := p.Stats(); s.Retired != 1 || s.Spawns != 2 || s.Deaths != 0 || s.Kills != 0 {
		t.Errorf("stats: %+v (one retirement, two spawns, no death)", s)
	}
	t.Logf("the burning job: cpu %v (retire line %v), slot %v; the next job spawned in %v", b.CPU, WorkerCPUSoft/2, b.Slot, next.Spawn)
}

// THE REVIEWER'S PROBE (HIGH-2): a 500-result job that overruns its
// slot, five times over. Whichever clock notices first — the parent's
// or the child's — the overrun is the breaker's: a breach that unwraps
// to ErrDetectorBudget, never a cancel. One run in five used to answer
// CANCELLED:407 ok:93.
func TestPoolSlotOverrunIsNeverACancel(t *testing.T) {
	p := newTestPool(t, 1, Limits{}) // the 250ms law
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// More work than any host finishes inside the slot. The reviewer's shape
	// (500 results at ~0.5ms) sits NEAR the budget and legitimately fits it
	// on a quiet, fast host; an oracle must not depend on the host's speed.
	inputs := probeInputs(MaxBatchSize)
	heavy := fmt.Sprintf(workCode, 20000) // ~1.7ms a result quiet
	for run := 0; run < 5; run++ {
		b, err := runJob(t, ctx, p, ClassConsumer, heavy, inputs...)
		if b == nil {
			t.Fatalf("run %d: no batch (%v)", run, err)
		}
		if !errors.Is(err, ErrDetectorBudget) {
			t.Fatalf("run %d: the breaker never counts this slot overrun: %v (stats %+v)", run, err, b.Stats)
		}
		if b.Stats.Cancelled != 0 || b.Stats.Breaches == 0 {
			t.Fatalf("run %d: cancels are not breaches: %+v", run, b.Stats)
		}
		// the shape: keys, then ONE result cut by the deadline (or, if the
		// clock fired between results, not started), then not_run
		k := kinds(b)
		if k[KindDeadline]+k[KindNotRun] != b.Stats.Breaches || k[KindDeadline] > 1 {
			t.Fatalf("run %d: unexpected breach kinds %v", run, k)
		}
		seenBreach := false
		for i, r := range b.Results {
			var breach *Breach
			switch {
			case r.Err == nil:
				if seenBreach {
					t.Fatalf("run %d, result %d: a key after the slot deadline %v", run, i, k)
				}
			case errors.As(r.Err, &breach) && breach.Kind == KindDeadline:
				if seenBreach {
					t.Fatalf("run %d, result %d: a second deadline breach", run, i)
				}
				seenBreach = true
			default:
				seenBreach = true
			}
		}
		t.Logf("run %d: ok %d, deadline %d, not run %d, cancelled %d; warm %v, slot %v, cpu %v", run,
			b.Stats.OK, k[KindDeadline], k[KindNotRun], b.Stats.Cancelled, b.Warm, b.Slot.Round(time.Millisecond), b.CPU.Round(time.Millisecond))
	}
	if s := p.Stats(); s.BreachJobs != 5 || s.Deaths != 0 || s.Kills != 0 {
		t.Errorf("stats: %+v (the worker is not to blame)", s)
	}
}

// THE PARENT WINS THE RACE (HIGH-2), deterministically: the fixture
// holds every job before its budget starts, so the parent's slot
// deadline fires while the child's own clock still has time — or has
// not started. Those jobs answered CANCELLED; the breaker never
// counted them.
func TestPoolParentWinsTheDeadlineRace(t *testing.T) {
	cases := []struct {
		name         string
		hold, budget time.Duration
		inputs       int
		code         string // heavy enough that no host finishes it in the window before the parent's deadline
	}{
		{"before the child's clock starts", 400 * time.Millisecond, 150 * time.Millisecond, 100, halfMillisecondCode},
		{"mid-run, the child's clock still ahead", 100 * time.Millisecond, 150 * time.Millisecond, 400, fmt.Sprintf(workCode, 20000)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := newHeldPool(t, Limits{JobBudget: c.budget}, c.hold)
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			inputs := probeInputs(c.inputs)
			b, err := runJob(t, ctx, p, ClassConsumer, c.code, inputs...)
			if b == nil {
				t.Fatalf("no batch (%v)", err)
			}
			if !errors.Is(err, ErrDetectorBudget) {
				t.Fatalf("the breaker never counts this overrun: %v (stats %s)", err, shape(b))
			}
			k := kinds(b)
			if b.Stats.Cancelled != 0 || k[KindNotRun]+k[KindDeadline]+k["key"] != c.inputs {
				t.Fatalf("cancels are not breaches: %v", k)
			}
			if c.hold > c.budget {
				// nothing ran: the child started on an already-spent slot
				if k[KindNotRun] != c.inputs {
					t.Fatalf("every result never started: %v", k)
				}
			} else {
				// keys, then the rest never finished: ONE deadline breach when a
				// result was in flight at the cancel — or none, when the cancel
				// landed in the gap between two results (the next never started)
				if k[KindDeadline] > 1 || k["key"] == 0 || k[KindNotRun] != c.inputs-k["key"]-k[KindDeadline] {
					t.Fatalf("keys, then at most ONE deadline breach, then not_run: %v", k)
				}
			}
			if s := p.Stats(); s.BreachJobs != 1 || s.Deaths != 0 || s.Kills != 0 {
				t.Errorf("stats: %+v (the worker answered the cancel: not its death)", s)
			}
			t.Logf("held %v under a %v budget: %v; in the slot %v", c.hold, c.budget, k, b.Slot.Round(time.Millisecond))
		})
	}
}

// THE SLOT CLOCK starts at the greeting: a cold slot whose spawn takes
// longer than the whole slot budget still answers a clean batch in
// full. The budget used to start before the spawn, and this job came
// back `cancelled: the slot budget spent` with no batch at all.
func TestPoolSlotBudgetExcludesTheSpawn(t *testing.T) {
	// the fixture delays its own start (the scripttest seam): both images
	// of the re-exec, so the greeting lands ~600ms in — well past the
	// whole 250ms slot budget
	p := testPool(t, 1, Limits{}, func(o *Options) {
		o.WorkerEnv = append(WorkerEnv(), "WORKERD_START_DELAY_MS=300")
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	b, err := runJob(t, ctx, p, ClassConsumer, quickCode, probeInputs(100)...)
	if err != nil || b.Stats.OK != 100 {
		t.Fatalf("a 600ms spawn must not eat the 250ms slot budget: %+v %v", shape(b), err)
	}
	if b.Spawn < 500*time.Millisecond || b.Slot < b.Spawn {
		t.Errorf("the spawn is measured apart from the budget: spawn %v, slot %v", b.Spawn, b.Slot)
	}
	if s := p.Stats(); s.Spawns != 1 || s.Deaths != 0 || s.BreachJobs != 0 {
		t.Errorf("stats: %+v", s)
	}
	t.Logf("spawned %v, then 100 results in %v", b.Spawn, b.Slot-b.Spawn)
}

// A spawn that does not greet in time is a SandboxError: the sandbox
// could not run at all — never a breach (the script is not at fault),
// never a cancel, and no batch (nothing ran).
func TestPoolReportsASpawnTimeoutAsASandboxError(t *testing.T) {
	p := testPool(t, 1, Limits{}, func(o *Options) {
		// The audit question for any exec: a system utility that never greets.
		o.WorkerCommand = []string{"sleep", "5"}
		o.StartupTimeout = 300 * time.Millisecond
	})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	start := time.Now()
	b, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a")
	d := time.Since(start)
	var se *SandboxError
	if b != nil || !errors.As(err, &se) || !strings.Contains(se.Msg, "did not greet in time") {
		t.Fatalf("want the sandbox refusal and no batch, got %v / %v", b, err)
	}
	if IsBreach(err) || errors.Is(err, ErrCancelled) {
		t.Fatalf("a spawn timeout is neither a breach nor a cancel: %v", err)
	}
	if d > 3*time.Second {
		t.Fatalf("the spawn timeout took %v", d)
	}
	if s := p.Stats(); s.Jobs != 1 || s.Spawns != 0 || s.Deaths != 0 || s.Kills != 0 || s.BreachJobs != 0 {
		t.Errorf("stats: %+v (nothing ran)", s)
	}
}

// A caller's withdraw DURING the spawn is the caller's cancel: nothing
// ran, so there is no batch and no breach.
func TestPoolCallerWithdrawDuringTheSpawnIsACancel(t *testing.T) {
	p := testPool(t, 1, Limits{}, func(o *Options) {
		// The audit question for any exec: a system utility that never greets.
		o.WorkerCommand = []string{"sleep", "5"}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	b, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a")
	var c *Cancelled
	if b != nil || !errors.As(err, &c) || IsBreach(err) {
		t.Fatalf("want the caller's cancel and no batch, got %v / %v", b, err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("the withdraw took %v: the spawn was not abandoned", d)
	}
}

// THE PRIORITY: consumer > seed > preview. With one slot held, the
// three lanes are entered in that order once it frees.
func TestPoolPriorityConsumerAboveSeedAbovePreview(t *testing.T) {
	p := newTestPool(t, 1, blockerLimits(300*time.Millisecond, time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	blocker := `function key(r) { for (;;) {} }`
	var order []string
	var mu sync.Mutex
	note := func(name string) { mu.Lock(); order = append(order, name); mu.Unlock() }
	var wg sync.WaitGroup
	wg.Add(4)
	go func() { defer wg.Done(); _, _ = runJob(t, ctx, p, ClassConsumer, blocker, "x"); note("blocker") }()
	waitForRunning(t, p, 1) // the blocker holds the slot
	for _, j := range []struct {
		name  string
		class Class
	}{{"preview", ClassPreview}, {"seed", ClassSeed}, {"consumer", ClassConsumer}} {
		go func(name string, class Class) {
			defer wg.Done()
			b, err := runJob(t, ctx, p, class, quickCode, "x")
			if err != nil || b.Stats.OK != 1 {
				t.Errorf("%s: %v %v", name, b, err)
			}
			note(name)
		}(j.name, j.class)
	}
	wg.Wait()
	if strings.Join(order, ",") != "blocker,consumer,seed,preview" {
		t.Fatalf("completion order: %v (want blocker, consumer, seed, preview)", order)
	}
}

// THE RATE LIMIT: one preview per org at a time; the overflow is the
// 429's error with a Retry-After; other lanes and other orgs pass.
func TestPreviewRateLimitIsOnePerOrg(t *testing.T) {
	p := newTestPool(t, 1, blockerLimits(300*time.Millisecond, time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	blocker := `function key(r) { for (;;) {} }`
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = p.Run(ctx, Job{Code: blocker, Inputs: []string{"x"}, Class: ClassPreview, Org: "org-a"})
	}()
	waitForRunning(t, p, 1)

	_, err := p.Run(ctx, Job{Code: quickCode, Inputs: []string{"x"}, Class: ClassPreview, Org: "org-a"})
	var rl *RateLimitedError
	if !errors.As(err, &rl) {
		t.Fatalf("a second preview for org-a must be rate-limited, got %v", err)
	}
	if rl.Org != "org-a" || rl.RetryAfterSeconds() < 1 || !strings.Contains(err.Error(), CodePreviewRateLimited) {
		t.Errorf("the 429's shape: %+v (%v)", rl, err)
	}
	if b, err := p.Run(ctx, Job{Code: quickCode, Inputs: []string{"x"}, Class: ClassPreview, Org: "org-b"}); err != nil || b.Stats.OK != 1 {
		t.Errorf("another org's preview must pass: %v", err)
	}
	if b, err := p.Run(ctx, Job{Code: quickCode, Inputs: []string{"x"}, Class: ClassConsumer, Org: "org-a"}); err != nil || b.Stats.OK != 1 {
		t.Errorf("the consumer lane is not rate-limited: %v", err)
	}
	<-done
	// the reservation is released: the org's next preview is admitted
	if b, err := p.Run(ctx, Job{Code: quickCode, Inputs: []string{"x"}, Class: ClassPreview, Org: "org-a"}); err != nil || b.Stats.OK != 1 {
		t.Errorf("the preview reservation must be released: %v", err)
	}
	if s := p.Stats(); s.Rejected != 1 {
		t.Errorf("stats: %+v", s)
	}
}

// THE SLOT BUDGET starts when the slot is entered: a job that waited
// behind a long one is not charged for the wait.
func TestSlotBudgetStartsWhenTheSlotIsEntered(t *testing.T) {
	p := newTestPool(t, 1, blockerLimits(400*time.Millisecond, 600*time.Millisecond))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	blocker := `function key(r) { for (;;) {} }`
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = runJob(t, ctx, p, ClassConsumer, blocker, "x")
	}()
	waitForRunning(t, p, 1) // the blocker is in its slot
	inputs := make([]string, 50)
	for i := range inputs {
		inputs[i] = "r"
	}
	b, err := runJob(t, ctx, p, ClassConsumer, quickCode, inputs...)
	<-done
	if err != nil || b.Stats.OK != 50 || b.Stats.Breaches != 0 {
		t.Fatalf("the job waited longer than the 600ms budget and must still answer: %+v %v", shape(b), err)
	}
	if b.QueueWait < 300*time.Millisecond {
		t.Errorf("queue wait %v: the test meant to make the job wait", b.QueueWait)
	}
	t.Logf("waited %v for the slot, then %v in it", b.QueueWait, b.Slot)
}

// A caller's withdraw takes a queued job straight back.
func TestRunWithdrawsAQueuedJob(t *testing.T) {
	p := newTestPool(t, 1, blockerLimits(300*time.Millisecond, time.Second))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	blocker := `function key(r) { for (;;) {} }`
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = runJob(t, ctx, p, ClassConsumer, blocker, "x")
	}()
	waitForRunning(t, p, 1)

	qctx, qcancel := context.WithCancel(ctx)
	go func() { time.Sleep(50 * time.Millisecond); qcancel() }()
	start := time.Now()
	b, err := p.Run(qctx, Job{Code: quickCode, Inputs: []string{"x"}, Class: ClassConsumer})
	if d := time.Since(start); d > 250*time.Millisecond {
		t.Fatalf("the withdraw took %v: the job should not have run", d)
	}
	var c *Cancelled
	if b != nil || !errors.As(err, &c) {
		t.Fatalf("want a cancel and no batch, got %v / %v", b, err)
	}
	<-done
	if s := p.Stats(); s.Jobs != 1 {
		t.Errorf("the withdrawn job must never enter a slot: %+v", s)
	}
}

// Close refuses new jobs and ends the running ones.
func TestPoolCloseEndsARunningJob(t *testing.T) {
	p := newTestPool(t, 1, Limits{Steps: 1 << 40, ResultWall: 10 * time.Second, JobBudget: 10 * time.Second, KillGrace: 200 * time.Millisecond})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	type res struct {
		b   *Batch
		err error
	}
	ch := make(chan res, 1)
	go func() {
		b, err := runJob(t, ctx, p, ClassConsumer, `function key(r) { for (;;) {} }`, "a", "b")
		ch <- res{b, err}
	}()
	waitForRunning(t, p, 1)
	start := time.Now()
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}
	r := <-ch
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("Close took %v to end the running job", d)
	}
	if !errors.Is(r.err, ErrCancelled) || IsBreach(r.err) {
		t.Errorf("the ended job must answer cancelled, not a breach: %v", r.err)
	}
	if _, err := runJob(t, ctx, p, ClassConsumer, quickCode, "x"); !errors.Is(err, ErrCancelled) {
		t.Errorf("a closed pool must refuse jobs: %v", err)
	}
	// the slot's warm child left with the pool
	if c := p.warmChild(0); c != nil {
		t.Errorf("Close must retire the warm child: %+v", c.cmd.ProcessState)
	}
	if s := p.Stats(); s.Deaths != 0 || s.Kills != 0 {
		t.Errorf("a retired child is no death: %+v", s)
	}
}

// Job-shape errors answer before any worker starts.
func TestPoolRejectsMalformedJobs(t *testing.T) {
	p := newTestPool(t, 1, Limits{})
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	var je *JobError
	if _, err := p.Run(ctx, Job{Code: quickCode, Inputs: make([]string, MaxBatchSize+1), Class: ClassConsumer}); !errors.As(err, &je) {
		t.Errorf("an oversized job: %v", err)
	}
	if _, err := p.Run(ctx, Job{Code: quickCode, Inputs: []string{"x"}, Class: Class(9)}); !errors.As(err, &je) {
		t.Errorf("an unknown class: %v", err)
	}
	// code over the cap: every result answers the compile error, no child
	b, err := runJob(t, ctx, p, ClassConsumer, "//"+strings.Repeat("x", 70<<10), "a", "b")
	if err != nil || b.Stats.ScriptErrors != 2 {
		t.Fatalf("oversized code: %+v %v", b, err)
	}
	wantKind(t, b.Results[0], KindCompile, false)
	// an empty job answers an empty batch
	if b, err := runJob(t, ctx, p, ClassConsumer, quickCode); err != nil || len(b.Results) != 0 {
		t.Errorf("an empty job: %+v %v", b, err)
	}
	// the two shape errors never reached a slot; the two real jobs did,
	// and no child was started for either (the parent answers alone)
	if s := p.Stats(); s.Jobs != 2 || s.Deaths != 0 || s.Spawns != 0 {
		t.Errorf("stats: %+v", s)
	}
}

// TestKernelLimitsFailsClosedOnGetSize (the security re-review's LOW-7
// pin): kernelLimits reports FileSize = -1 (unknown) — never 0 — when
// the RLIMIT_FSIZE read fails, so a child whose limit did not apply is
// refused by validateReady rather than read as "in force". The reader
// is exercised on the live kernel: a successful read reports the real
// soft limit (bytes, not 512-byte blocks — prlimit-verified).
func TestKernelLimitsFailsClosedOnGetSize(t *testing.T) {
	k := currentLimits()
	var fsize syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &fsize); err == nil {
		want := int64(fsize.Cur)
		if fsize.Cur == rlimInfinity {
			want = -1
		}
		if k.FileSize != want {
			t.Fatalf("FileSize reported %d, want the kernel's soft limit in BYTES %d (the 512x unit bug)", k.FileSize, want)
		}
	} else if k.FileSize != -1 {
		t.Fatalf("a failed getrlimit must report -1 (unknown), got %d", k.FileSize)
	}
	// the wire field is never omitted: a greeting always carries it
	raw, err := json.Marshal(frame{Op: opReady, FileSize: 0})
	if err != nil || !strings.Contains(string(raw), `"fileSize":0`) {
		t.Fatalf("the ready frame must always carry fileSize (never omitempty): %s err=%v", raw, err)
	}
}
