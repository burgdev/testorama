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

var (
	cgoOnce  sync.Once
	cgoArgv  []string
	cgoSkip  error // this host has no C compiler: the soak has nothing to build with
	cgoFatal error // a C compiler IS here and the build is not the link mode under test: the gate lost its cgo coverage
	cgoDir   string
)

// withEnv answers the environment with key set to value, replacing any
// spelling of key already there (os.Getenv answers a duplicate's FIRST
// occurrence, so a plain append could not override).
func withEnv(key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(os.Environ())+1)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, prefix) {
			out = append(out, kv)
		}
	}
	return append(out, prefix+value)
}

// cgoFixtureWorker builds the fixture the way `just build` builds the
// server: CGO-LINKED (CGO_ENABLED=1, the default wherever a C compiler
// is), so every runtime thread is a glibc pthread with an 8MB stack.
// THE LINK MODE THE HEADROOM BUG LIVED IN (limits.go): under the old
// 1GiB address-space bound a cgo-linked worker sat 3MB under the cap
// before its first job and died on its next thread — 26 deaths in 40
// warm-pool jobs, a coin flip at startup — where the static fixture
// answered 40 of 40; no oracle on the static build alone could see it.
// Skips ONLY where the host has no C compiler to build it with. The link
// mode is the thing under test, and it is EARNED, not assumed: left to
// itself, CGO_ENABLED=1 builds this fixture STATIC (it imports nothing
// that needs cgo, and the runtime never imports runtime/cgo on its own)
// — which is how the soak once skipped itself on EVERY host, the
// ld-linux check below firing each time, while the gate read green and
// nothing in it exercised the link mode the bug lived in.
// testdata/workerd/cgo.go (a blank import of runtime/cgo under the cgo
// tag) is what makes the link dynamic; the ELF is checked for the
// dynamic loader, and on a host WITH a C compiler a build that fails or
// comes out static FAILS this gate — a skip there would be the same hole.
func cgoFixtureWorker(t testing.TB) []string {
	t.Helper()
	cgoOnce.Do(func() {
		if _, err := exec.LookPath("cc"); err != nil {
			if _, err := exec.LookPath("gcc"); err != nil {
				cgoSkip = errors.New("no C compiler on this host (cc or gcc): the cgo-linked soak has nothing to build with")
				return
			}
		}
		var err error
		if cgoDir, err = os.MkdirTemp("", "testorama-script-worker-cgo-"); err != nil {
			cgoFatal = err
			return
		}
		bin := filepath.Join(cgoDir, "workerd")
		// The audit question for any exec: this is the toolchain building
		// the package's own checked-in fixture — no test input reaches it.
		cmd := exec.CommandContext(t.Context(), "go", "build", "-trimpath", "-tags", "scripttest", "-ldflags=-s -w", "-o", bin, "./testdata/workerd") //nolint:gosec // audited — the comment above: the toolchain builds this package's own fixture
		cmd.Env = withEnv("CGO_ENABLED", "1")
		if out, err := cmd.CombinedOutput(); err != nil {
			cgoFatal = fmt.Errorf("building the cgo-linked worker fixture on a host that has a C compiler — the gate's cgo coverage is gone until this builds: %w: %s", err, out)
			return
		}
		// the proof of the link mode: a dynamic loader in the ELF (a
		// static Go binary names no ld-linux)
		elf, err := os.ReadFile(bin) //nolint:gosec // audited — the fixture this test just built, in its own temp dir
		if err != nil {
			cgoFatal = err
			return
		}
		if !bytes.Contains(elf, []byte("ld-linux")) {
			cgoFatal = errors.New("the fixture built with CGO_ENABLED=1 came out STATIC on a host that has a C compiler: the cgo-linked soak would test nothing, and the gate's cgo coverage is gone — testdata/workerd/cgo.go (the blank import of runtime/cgo under the cgo tag) is missing, mis-tagged, or the link no longer needs it")
			return
		}
		cgoArgv = []string{bin, WorkerSubcommand}
	})
	if cgoSkip != nil {
		t.Skip(cgoSkip)
	}
	if cgoFatal != nil {
		t.Fatal(cgoFatal)
	}
	return cgoArgv
}

func TestMain(m *testing.M) {
	code := m.Run()
	if fixtureDir != "" {
		_ = os.RemoveAll(fixtureDir)
	}
	if cgoDir != "" {
		_ = os.RemoveAll(cgoDir)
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

// kindOf names one result's outcome the way kinds tallies it.
func kindOf(r Result) Kind {
	var breach *Breach
	var script *ScriptError
	switch {
	case r.Err == nil:
		return "key"
	case errors.As(r.Err, &breach):
		return breach.Kind
	case errors.As(r.Err, &script):
		return script.Kind
	case errors.Is(r.Err, ErrCancelled):
		return KindCancelled
	default:
		return Kind("unknown:" + fmt.Sprintf("%T", r.Err))
	}
}

// kinds tallies a batch's outcomes by kind.
func kinds(b *Batch) map[Kind]int {
	out := map[Kind]int{}
	for _, r := range b.Results {
		out[kindOf(r)]++
	}
	return out
}

// wantAccounting asserts THE ACCOUNTING INVARIANT of a pool that ran
// real jobs (openspec add-test-strategy, design 5.1 (b); the shape
// cmd/testorama-srv's sandbox soak states): every job ran on a warm
// child or on a fresh one (Reused + Spawns == Jobs: pool.go acquire, the
// only two ways into a slot); every fresh one is a slot's one cold
// start or the replacement for a child the CPU tally lawfully retired
// (Retired <= Spawns <= Retired + slots: a child leaves the warm set
// only by that retirement, pool.go runJob, or by a death, which the
// next acquire tallies, so a spawn nothing explains is a child that
// left untallied); nobody died, nobody was killed.
//
// It holds on any host. The counts it does NOT assert, how many jobs a
// warm child served and how many it was retired after, are the host's
// speed: under load every child may lawfully retire after its job
// (Spawns == Retired, Reused 0) and the invariant still holds. A warm
// path that ends its child after one job cannot hide: the parent finds
// it dead while idle (acquire: deadWhileIdle, then tallyDeath), so
// Deaths counts it, and its replacement is a spawn no retirement
// explains.
func wantAccounting(t *testing.T, p *Pool) {
	t.Helper()
	st := p.Stats()
	slots := uint64(p.Workers()) //nolint:gosec // G115: a pool's worker count is positive (NewPool floors a non-positive one at DefaultWorkers, pool.go)
	if st.Deaths != 0 || st.Kills != 0 ||
		st.Reused+st.Spawns != st.Jobs ||
		st.Retired > st.Spawns || st.Spawns > st.Retired+slots {
		t.Fatalf("the pool's accounting: %+v, %d slot(s) (want every job on a warm child or a fresh one, every spawn a cold start or a lawful retirement's replacement, none dead, none killed)", st, slots)
	}
}

// wantOverrunShape checks a slot overrun's batch against THE BREAKER'S
// LAW (HIGH-2), the shape TestPoolSlotOverrunIsNeverACancel and
// TestPoolParentWinsTheDeadlineRace both pin: every result answered
// with a key, a wall breach, a slot-budget breach or the job budget's
// kill, never a cancel; at most ONE slot_deadline breach (the result in
// flight when the parent's clock fired; none when it fired in the gap
// between two results); and once the deadline is seen, as its breach or
// as the first result that never started, no key and no wall breach
// follows. A result cut by the PER-RESULT wall cap is lawful anywhere
// before the deadline (the default is a 100 ms clock: the saturated
// tier's sweep of 2026-11-28 read one among 2000,
// $TMPDIR/ats-saturated-before.log) and is a breach like the deadline's.
//
// So is at most ONE `killed` result, THE SAME LAW'S OTHER HAND (the lane
// gate's race battery read it at twenty-wide, 2026-11-29,
// $TMPDIR/ats-gates-check.log: `map[key:1 killed:1 not_run:1997
// slot_deadline:1]`). Past the slot deadline the child answers the rest
// of the job one not_run frame at a time; a parent that has not drained
// them within the kill grace (Limits.KillGrace, 750 ms by default; under
// the battery's load reproduced, the warm slots that survived it spent
// up to 710 ms of them draining) is ended by the JOB BUDGET's own
// kill, and pool.go closeBatch gives the first result left unanswered
// the `killed` breach. It is the breaker's end, never a
// cancel: a *Breach that unwraps to ErrDetectorBudget (a caller's
// withdraw answers every unanswered result a cancel instead, so a
// killed kind and a cancel never share a batch). It sits where the drain
// stopped, right after the deadline's breach or after any not_run frames
// that landed, and like the deadline it ends the run: no key and no
// wall breach follows it. Admitted, never required: a quiet box drains
// in time and reads the strict shape. The kinds are answered for the log.
func wantOverrunShape(t *testing.T, b *Batch) map[Kind]int {
	t.Helper()
	k := kinds(b)
	if b.Stats.Cancelled != 0 || k[KindDeadline] > 1 || k[KindKilled] > 1 ||
		k[KindDeadline]+k[KindKilled]+k[KindNotRun]+k[KindWall]+k["key"] != len(b.Results) {
		t.Fatalf("keys and wall-capped results, then at most ONE deadline breach, then at most ONE killed result, then not_run: %v (%+v)", k, b.Stats)
	}
	ended := false
	for i, r := range b.Results {
		switch kindOf(r) {
		case "key":
			if ended {
				t.Fatalf("result %d: a key after the slot deadline was spent %v", i, k)
			}
		case KindWall:
			if ended {
				t.Fatalf("result %d: a result ran after the slot deadline was spent %v", i, k)
			}
		case KindKilled:
			// the job budget's kill under load is the breaker's, never a
			// cancel: whatever its type, the result must unwrap to
			// ErrDetectorBudget (a *Breach; a non-breach labelled killed is
			// no breaker's end), and the drain stopped here, so nothing but
			// not_run may follow it (lawful after `ended` too: the kill can
			// land mid-drain)
			if !errors.Is(r.Err, ErrDetectorBudget) {
				t.Fatalf("result %d: a killed result that is not the breaker's breach: %v", i, r.Err)
			}
			ended = true
		default: // slot_deadline, or the first result that never started
			ended = true
		}
	}
	return k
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
	// A STRICTER ceiling than the worker's own — half the address space —
	// so what the greeting reports is setLimit's clamp (an operator's
	// lower hard limit is still a ceiling), and the parent must take it
	// as one. (Half the bound still hosts a Go runtime's reservation:
	// the fixture greets under it.)
	// The audit question for any exec: the checked-in fixture under a
	// pre-set RLIMIT_AS — prlimit sets the limit and execs it; no shell,
	// no composed string, no test input.
	cmd := exec.CommandContext(t.Context(), "prlimit", "--as="+strconv.FormatUint(WorkerAddressSpace/2, 10), "--", argv[0], argv[1]) //nolint:gosec // audited — the comment above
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
	// the operator's ceiling is what the kernel holds (the clamp), and it
	// is still a ceiling
	if f.AddressSpace != WorkerAddressSpace/2 {
		t.Errorf("the operator's address-space ceiling must be the one reported: %d, want %d", f.AddressSpace, WorkerAddressSpace/2)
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

// A worker the kernel refused memory is THE MEMORY BREACH whichever
// runtime path met the refusal: the heap's own `out of memory`, or the
// metadata arena the sweeper's mark bits needed — `cannot allocate
// memory`. (Measured while the bound was being sized, under an interim
// data limit that is NOT the shipped design — limits.go: repeat(1e9)
// met the refusal in the sweeper about one run in six, and was reported
// as a worker crash.)
func TestBreachClassifiesEveryMemoryRefusal(t *testing.T) {
	for _, stderr := range []string{
		"fatal error: runtime: out of memory\n",
		"fatal error: out of memory\n",
		"runtime: out of memory: cannot allocate 67108864-byte block (536870912 in use)\n",
		"fatal error: runtime: cannot allocate memory\n\nruntime stack:\nruntime.throw(...)\nruntime.newArenaMayUnlock()\n",
	} {
		if kind, _ := (exitInfo{code: 2, stderr: stderr}).breach(); kind != KindMemory {
			t.Errorf("%q: want a memory breach, got %s", stderr, kind)
		}
	}
	// a fatal that is neither a refusal nor a kill is still a worker crash
	if kind, _ := (exitInfo{code: 2, stderr: "fatal error: unexpected signal during runtime execution\n"}).breach(); kind != KindCrash {
		t.Errorf("an unrelated fatal is a worker crash, got %s", kind)
	}
	// and the start hint names the operator's levers for every refusal
	// at start — memory in either spelling, threads, or a too-small
	// address space for the runtime's reservations
	for _, stderr := range []string{
		"fatal error: runtime: out of memory\n",
		"fatal error: runtime: cannot allocate memory\n",
		"runtime/cgo: pthread_create failed: Resource temporarily unavailable\n",
		"fatal error: failed to reserve page summary memory\n",
	} {
		if h := startHint(exitInfo{stderr: stderr}); h == "" {
			t.Errorf("a start refused by memory or threads must carry the hint: %q", stderr)
		}
	}
}

// The hint names the levers an operator actually has when a worker runs
// out at start (the address-space bound no longer depends on the
// binary's link mode — limits.go): a pre-set memory rlimit, or the
// account's process limit.
func TestStartHintNamesTheOperatorsLevers(t *testing.T) {
	for _, stderr := range []string{"fatal error: runtime: out of memory\n", "runtime/cgo: pthread_create failed: Resource temporarily unavailable"} {
		h := startHint(exitInfo{stderr: stderr})
		for _, want := range []string{"ulimit -v", "ulimit -u", "1920MB of address space"} {
			if !strings.Contains(h, want) {
				t.Errorf("a start failure on %q must name %q: %q", stderr, want, h)
			}
		}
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

// The budget the golden jobs run under, law L3's form: the quiet time
// measured for the fact, times the multiple that covers a loaded box.
//
// THE FACT: one 500-result job of the reference detector answers inside
// its slot budget. The budget law's own figure is the default 250 ms
// (limits.go: DefaultJobBudget), and this test ran both its jobs under
// it, which made it a TIME oracle: the saturated tier's sweep read
// `job 0: detector cpu-pool budget breach: 479 of 500 results (not_run:
// the CPU-pool slot budget is spent)` ($TMPDIR/ats-saturated-before.log,
// 2026-11-28), a clock reading where the test meant to see the golden
// answers. RULED per test with a stated margin (design 5.2, open
// question 10): the correctness leg runs under the budget below, and
// the law's own figure keeps its assertion behind a quiet precondition
// (R6's shape, the subtest at the end of the test), so neither leg is
// a load-class red again and the law is still asserted on a quiet box.
//
// THE LEG'S JOBS ARE SLICED (shape (c), design 5.1): ten 100-result jobs
// over the whole golden, a fifth of the consumer's batch each, not two
// 500-result batches on one slot. RLIMIT_CPU is a process-lifetime
// counter, and the retire line (limits.go: half the soft limit) leaves
// room for one more lawful job on the assumption that a job costs at
// most the default slot budget on two procs, 500 ms of CPU. Under this
// leg's wide budget a 500-result job outgrows that room under load:
// 889 ms of CPU at a load of 8 under -race (2026-11-28), the child warm
// and under the line, and its NEXT job met RLIMIT_CPU mid-run
// (`cpu_limit: RLIMIT_CPU: the worker spent its CPU time`, one run in
// ten of the -race oracle). A 100-result job costs a fifth of that, so
// a job needs 24x its quiet CPU before the gap is in reach, and the CPU
// limit cannot be what ends one (the soak's slice below and the sibling
// soak's ruling 4 are the same arithmetic). The law's own figure, 500
// results inside the DEFAULT budget, is the subtest's, where the budget
// itself bounds a job's CPU.
//
// quiet box: 2026-11-28, the shared box without -race (just _fast, the
// Tier 1 sweep's mode) at a one-minute load of 1.4: the two cold jobs
// took 173 and 170 ms in the slot (346 and 340 µs a result), 207 and
// 203 ms of CPU; under -race at a load of 1.0, 118 to 222 ms cold and
// 101 to 195 ms warm over ten runs. rig (scripts/stress-run.sh, one hog
// per core, 2026-11-28): 723 and 656 ms cold, 577 and 470 ms warm (382
// to 438 ms of CPU); beside another lane's test binary (the box the
// sweep makes: its own twenty test binaries beside the twenty hogs)
// 646 ms to 2.9 s, median 2.1 s. The sweep itself cut the job at 250 ms
// with 479 of 500 answered, about 275 ms for the 500 at that instant:
// the lightest of the loaded readings, since the child's work is one
// core's and which core it got was luck. Declared at 250 ms, the law's
// own figure and above every quiet reading, times 100: 25 s, 35x the
// rig's worst reading alone and 8.6x its worst beside another lane's
// test binary.
const (
	goldenJobQuiet    = 250 * time.Millisecond
	goldenJobMultiple = 100
)

// goldenSlice is one job of the correctness leg: the golden's 1000
// results in ten slices, a fifth of the consumer's 500-result batch.
const goldenSlice = 100

// goldenJobLimits are the correctness leg's: the stated slot budget, and
// the regex match timeout at 2 s, a WALL clock (soakLimits below carries
// the why for the soaks; the reading reached this leg too: under the rig
// one of forty runs refused a lawful pattern of reference.js at the
// default 20 ms, `job 9: ... regex_timeout`, 2026-11-28). This leg proves
// no regex oracle: TestRegexTimeoutOracle (engine_test.go) pins the
// default with its own Limits.
func goldenJobLimits() Limits {
	return Limits{JobBudget: goldenJobQuiet * goldenJobMultiple, MatchTimeout: 2 * time.Second}
}

// The full path, parent → child → wire → engine: the spike's golden
// answers byte-for-byte through children, the whole 1000 in ten
// 100-result jobs on ONE slot inside the stated budget (a clean job is
// script time alone: the spawn is off the first job's clock, and every
// job after it rides the slot's child, warm, with no spawn and no
// handshake, or its lawful retirement's replacement), on a pool whose
// accounting balances on any host.
func TestPoolAnswersTheSpikeGoldenThroughChildren(t *testing.T) {
	inputs, keys := readGolden(t)
	ref := referenceJS(t)
	p := newTestPool(t, 1, goldenJobLimits())
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	batches := make([]*Batch, len(inputs)/goldenSlice)
	// Retired as each job starts: a retirement is tallied at the tally of
	// the job before, and the job after it is the one that spawns
	var startPrev, startThis uint64
	for i := range batches {
		startPrev, startThis = startThis, p.Stats().Retired
		part := inputs[i*goldenSlice : (i+1)*goldenSlice]
		b, err := runJob(t, ctx, p, ClassConsumer, ref, part...)
		if err != nil {
			t.Fatalf("job %d: %v", i, err)
		}
		for j, r := range b.Results {
			if r.Err != nil || r.Key != keys[i*goldenSlice+j] {
				t.Fatalf("result %d: want %q, got %q (%v)", i*goldenSlice+j, keys[i*goldenSlice+j], r.Key, r.Err)
			}
		}
		t.Logf("a %d-result job, %s: queued %v, spawned %v, in the slot %v (%.0f µs/result), cpu %v", len(part), servedBy(b), b.QueueWait, b.Spawn, b.Slot,
			float64(b.Slot.Microseconds())/float64(len(part)), b.CPU)
		// the first job spawns. Every job after it runs on the slot's child,
		// warm with no spawn; or, when a job before crossed the retire line
		// (1 s: a job's CPU reads 2.5x quiet under the rig and more beside
		// other lanes), on the replacement the retirement explains. Which
		// one is the host's speed, and either way warm and spawn agree and
		// the accounting balances (wantAccounting).
		if b.Warm != (b.Spawn == 0) || (i > 0 && (b.Spawn > 0) != (startThis > startPrev)) {
			t.Errorf("job %d: warm=%v spawn=%v after %d retirement(s) since the job before: a spawn nothing explains", i, b.Warm, b.Spawn, startThis-startPrev)
		}
		batches[i] = b
	}
	if cold := batches[0]; cold.Spawn <= 0 || cold.Warm {
		t.Errorf("the first job on a slot spawns: %+v", cold)
	}
	wantAccounting(t, p)
	// the law's own figure, on a quiet box only: the cold job's slot time
	// per result under the stated budget is this box's reading
	t.Run("the budget law, 500 results inside the default slot budget", func(t *testing.T) {
		theBudgetLawOnAQuietBox(t, ref, inputs, batches[0].Slot/goldenSlice)
	})
}

// servedBy names a batch's child for a log line: warm, or cold (spawned).
func servedBy(b *Batch) string {
	if b.Warm {
		return "warm"
	}
	return "cold"
}

// budgetQuietBusy is the SECOND fact of the budget law's leg (below): the
// box's CPU busy percent over one window (boxBusy) at or under which the
// box's CPUs read quiet. The line is the two precedents' (the triage
// ceiling's and the server's startup budget's: half the CPUs busy),
// measured on this box (20 threads): 1 to 7 percent at its ordinary load
// (the other lanes' bun and gopls sit on its E-cores), 20 percent under
// the rig's three hogs (scripts/stress-run.sh 3), 95 to 99 under the
// full rig. It is the second fact, not the first: the final review's red
// runs read 2 to 4 and 24 to 31 percent busy while the path ran 2 to 8
// times its quiet speed, so the CPUs' busy percent does not measure what
// slows a single thread (THE PROBE's comment says what does). It stays
// for the rig: twenty hogs read 99 percent whatever placement the
// probe's one thread had. Above it the leg skips naming the box's
// figures AND the path's (law L4: no silent pass).
const budgetQuietBusy = 50.0

// quietWindow is the window boxBusy measures (the precedents' figure):
// long enough to average a scheduling period many times over, short
// enough to cost a fifth of a second per reading.
const quietWindow = 200 * time.Millisecond

// boxBusy reads the box's CPU busy percent over quietWindow from
// /proc/stat's first line (user nice system idle iowait irq softirq steal:
// everything but idle and iowait is busy), the figure the rig's report
// line prints for a whole run (stress-run.sh's cpu-busy) taken here for
// the instant before the leg. It reads the BOX and nothing else: every
// CPU's time, so a two-core runner's own finished build and idle
// container do not count against it, and a rig's twenty hogs read 99.
// ok is false where there is no /proc/stat.
//
// A THIRD COPY, by the final review's instruction (F4): the same shape
// as internal/query/fts_test.go's cpuBusy, the second being
// cmd/testorama-srv/startup_test.go's. LEDGERED AS A DUPLICATION: the
// shared helper waits for zone H to open (task 3.8's ask, recorded in
// the change's tasks); a lane does not open another zone to share it.
func boxBusy() (percent float64, ok bool) {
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

// busyText renders a busy reading for the log and skip lines.
func busyText(percent float64, ok bool) string {
	if !ok {
		return "CPUs: no /proc/stat"
	}
	return fmt.Sprintf("CPUs %.0f%% busy over %s", percent, quietWindow)
}

// --- the budget law's probe -----------------------------------------------------

// THE PROBE (the final review's F4, ruled by the re-check: a probe of its
// own) is the budget law's quiet precondition, the FIRST fact of its leg
// (below). It is a fixed pure-Go compute kernel of ONE thread, timed in
// process: no allocation, no syscall, no file, and nothing of the
// product's (it never touches KeyBatch or the pool), so a change in the
// product cannot move its reading. That is what the path's own reading,
// the cold job's slot time, could not prove: under the F4 mutant (a
// millisecond a result in Engine.KeyBatch, engine.go:151) the path read
// 2.17 ms a result and the leg SKIPPED, naming the product's slowdown
// "the load". What it proves: the speed a single thread of this box gets
// NOW, the child's shape (one thread, arithmetic over a small working
// set), which the CPUs' busy percent does not measure: the path read 2
// to 8 times its quiet speed on a box reading 2 to 31 percent busy (the
// final review's red runs of 2026-11-29: 2,048 and 1,724 µs a result at
// a one-minute load of 3). This box is a hybrid (an i7-1280P: 6 P-cores
// with 2 threads each, 8 E-cores), so a thread's speed is also WHERE the
// scheduler put it: on a P-core's hyperthread sibling, at a lower
// frequency, on a flooded E-core.
//
//   - THE QUIET READING (law L3), measured on this box at a one-minute
//     load of 0.46 to 0.54, 2026-11-29 ($TMPDIR/ats-f4-quiet.log: three
//     passes in each build, 24 locked runs and 4 jobs each): the best of
//     three reads 11.4 to 11.8 ms, under -race and without alike (the
//     kernel touches only registers and its own stack array: the two
//     builds read the same), the law's cold job 108 to 128 ms.
//     The box's ORDINARY load (1.7 to 3.7: the other lanes' bun and
//     gopls, on its E-cores) reads 11.4 to 13.2 ms over 52 readings
//     ($TMPDIR/ats-f4-observe-a.log and -bo3-ordinary-a.log), the job
//     106 to 125 ms: the load of a quiet box, so the leg asserts there
//     (5 of 5 in each build, ats-f4-oracle-plain-fast.log and
//     -race.log, the probe 11.4 to 12.1 ms). Declared at 12 ms, above
//     every quiet reading.
//   - THE LINE is one and a half times the quiet reading (18 ms), the
//     precedent's factor (internal/triage's scanProbeQuiet, task 3.7).
//     What chose it, measured. THE RIG'S THREE HOGS with the lanes away
//     (cpu-busy 18 to 20 percent; $TMPDIR/ats-f4-bo3-rig3-a.log and the
//     leg's own -count=5 there, ats-f4-oracle-rig3-fast.log and
//     -race.log): the probe 14.8 to 17.7 ms (1.24 to 1.48x), the job 121
//     to 159 ms (1.0 to 1.33x its quiet 120 ms: inside the law with 1.6x
//     to spare), 5 of 5 asserting in each build, as a passing job
//     should; a line at 1.3x would skip it. THE SAME RIG with a lane's
//     load beside (cpu-busy 20 percent still, the load 1.3 to 1.8;
//     $TMPDIR/ats-f4-final-rig3-race.log and -fast.log): the probe 31
//     to 34 ms (2.6 to 2.8x), the path 488 to 918 µs a result (2.0 to
//     3.8x its quiet 239: a job of 244 to 459 ms, past the law), the
//     CPUs 16 to 17 percent busy, UNDER their line: the leg SKIPPED 7
//     of 7 such readings with every figure, where the busy line alone
//     let the job run and red (the final review's finding). The rig's
//     load reads higher on the probe than on the job; the ordinary
//     load's slowest job read the other way (a job at 1.25x beside a
//     probe at 1.15x, the observation's worst), so the job's breach
//     line (2.1x its quiet) is the probe's 1.93x at that worst ratio:
//     at 1.5x the leg skips with 1.29x of slack before the law is in
//     reach, at 1.75x with 1.10x, and at 2x not at all.
//   - THE READING is the best of three runs. The first run after an idle
//     window reads 13 to 25 ms on every reading taken (a thread woken on
//     a core at its idle floor or on an E-core, pulled to a P-core
//     inside the run), the next two 11 to 12: the best of three drops
//     that ramp and one unlucky preemption. The three runs sit on one
//     goroutine, not pinned (no LockOSThread: the runtime may move it),
//     so the reading is one placement's at best, as the child's job is
//     one placement's.
//   - THE DRIFT: the probe read again after a breach, against its
//     reading before the job: a quarter slower or more and the box
//     changed under the leg, whatever the absolute readings say (the
//     precedent's third fact). A quiet box drifts at most 1.16x (13.2 ms
//     after 11.4, load 1.7); the mutant drifted at most 1.4 percent (11.33
//     ms before the job, 11.49 after it, its four readings).
//   - THE RESIDUAL, named: a child the scheduler keeps on a flooded
//     E-core while the probe's thread holds a P-core is slowed where
//     neither fact reads it, and the leg fails there, naming every
//     figure, as the law's leg must when it cannot prove the box busy.
//     The placements of 2026-11-29 (90 jobs at a load of 0.4 to 1.2,
//     $TMPDIR/ats-f4-observe-child-a.log) recorded no slow child: 75 of
//     the 90 ran on an E-core at their quiet speed (the core's type is
//     not what slows a child; sharing it is), and the one job past 1.2x
//     had its probe reading 1.15x. THE LINE IS ABSOLUTE, a second
//     blindness named: a slow but idle runner, whose probe reads over
//     18 ms at rest, skips forever and is never judged by the law (HEAD's
//     leg had the same property with its 400 microsecond line); a box
//     that cannot deliver the law is not measured against it.
//
// budgetProbeWords is the kernel's working set: 8,192 words (64 KiB), an
// L1's width and an L2's floor (this box: L1d 32 to 48 KiB a core, L2 512
// KiB on an E-core and 1.25 MiB on a P-core), so the kernel reads a core's
// arithmetic and its nearest cache, not memory.
const budgetProbeWords = 8192

// budgetProbeRounds calibrates one run of the kernel to the quiet
// reading: 8,192 words over 1,536 rounds, 12.6 million steps, about
// 11.5 ms on a P-core of this box at its ordinary clock.
const budgetProbeRounds = 1536

// budgetProbeSum is what the kernel answers for the two figures above:
// every reading is checked against it, so a kernel that computed
// nothing, or was changed, cannot stand for a reading of the box.
const budgetProbeSum = 0x515d186fc061e967

// budgetProbeQuiet is the declared quiet reading of the probe (law L3:
// the measurement, its date and its box are in the comment above).
const budgetProbeQuiet = 12 * time.Millisecond

// budgetProbeLine is where the probe reads busy: one and a half times
// its quiet reading. At or past it the leg skips; under it the law
// asserts.
const budgetProbeLine = budgetProbeQuiet * 3 / 2

// budgetProbeKernel is the probe's kernel: a dependent chain of integer
// arithmetic (xor, add, shift, multiply) with a load and a store per
// step over a stack array, nothing else. Its sum is a constant of its
// two figures (budgetProbeSum); its time is the reading.
func budgetProbeKernel() uint64 {
	var buf [budgetProbeWords]uint64
	a, b, c, d := uint64(0x9E3779B97F4A7C15), uint64(0xC2B2AE3D27D4EB4F), uint64(0x165667B19E3779F9), uint64(0x27D4EB2F165667C5)
	for r := 0; r < budgetProbeRounds; r++ {
		for i := 0; i < budgetProbeWords; i++ {
			a ^= buf[i]
			b += a<<3 | a>>61
			c = b ^ (c >> 5)
			d = (d + c) * 0x100000001B3
			buf[i] = d ^ (a >> 17)
		}
	}
	return a ^ b ^ c ^ d
}

// budgetProbe reads the box's single-thread speed: one run of the
// kernel, timed, three times over, and answers the best. The sum of each
// run is checked (budgetProbeSum): any other answer is fatal, since the
// time would stand for nothing.
func budgetProbe(t *testing.T) time.Duration {
	t.Helper()
	best := time.Duration(1 << 62)
	for i := 0; i < 3; i++ {
		start := time.Now()
		sum := budgetProbeKernel()
		d := time.Since(start)
		if sum != budgetProbeSum {
			t.Fatalf("the probe's kernel answered %#x, not %#x: its time stands for no reading of the box", sum, budgetProbeSum)
		}
		if d < best {
			best = d
		}
	}
	return best
}

// theBudgetLawOnAQuietBox is the budget law's leg (the default 250 ms per
// 500-result batch, limits.go: DefaultJobBudget) behind its stated QUIET
// PRECONDITION, the scale family's shape (design 7.5, ruling R6, and
// 17.3 (c)): a time oracle keeps its assertion, skips under load while
// reporting its measurement, and asserts on a quiet box, so it never
// reds on a busy box and never passes silently.
//
// THE PRECONDITION IS INDEPENDENT OF THE PATH (the final review's F4):
// the probe (budgetProbe: the box's single-thread speed, the FIRST fact,
// read BEFORE the leg's job and AGAIN after a breach) and the box's CPU
// busy percent (boxBusy, the SECOND fact). Neither is the path's own
// reading: `before`, the cold job's slot time per result, is the
// PRODUCT's number, and until the final review's fix round (2026-11-29)
// it decided the skip, so a product slowdown read as "under load" and
// skipped (the review's mutant, a millisecond a result in
// Engine.KeyBatch: at HEAD's tree the leg FAILED, `358 of 500 results
// ... the CPU-pool slot budget is spent`; on the landed tree it SKIPPED,
// `the cold job read 2.171256ms a result`, and the package read ok).
// The busy percent alone was the next fault (the re-check's finding: the
// leg red three times in four at 6 to 31 percent busy, the path 2 to 8
// times its quiet speed). Now `before` is the MEASUREMENT the skip
// prints, with its own line (four fifths of the law a result) for the
// margin it leaves the leg's job. The verdict: the probe past its line,
// or the box past its busy line, BEFORE the job skips naming both
// readings and the path's; the job under the law; a breach with the
// probe under its line before AND after, the box under its line on both
// sides and the drift under a quarter FAILS, naming the law and every
// figure (a box quiet on every reading is a box where the law broke);
// any of the three reading busy after a breach skips naming them (the
// box changed under the leg). With no /proc/stat the busy fact reads
// quiet; the probe needs no file.
func theBudgetLawOnAQuietBox(t *testing.T, ref string, inputs []string, before time.Duration) {
	t.Helper()
	const quietLine = DefaultJobBudget * 4 / 5 / 500 // a result's share: the reading's line, printed beside the measurement (four fifths of the law leaves the leg's job a fifth as its margin)
	// the box, read BEFORE the job it guards: the busy window first, the
	// probe last so its reading is the one nearest the job; the
	// precondition is stated before the measurement, never chosen after
	// it
	busyBefore, okBefore := boxBusy()
	probeBefore := budgetProbe(t)
	if probeBefore >= budgetProbeLine {
		t.Skipf("under load, not measurable here: the probe read %v before the leg (past its line of %v, one and a half times its quiet %v); the box read %s (the quiet line is %.0f%%); the cold job read %v a result in the slot (the reading's own line %v, four fifths of the law's %v a result): the law was not asserted", probeBefore, budgetProbeLine, budgetProbeQuiet, busyText(busyBefore, okBefore), budgetQuietBusy, before, quietLine, DefaultJobBudget)
	}
	if okBefore && busyBefore > budgetQuietBusy {
		t.Skipf("under load, not measurable here: the box read %s before the leg (the quiet line is %.0f%%); the probe read %v (its line %v); the cold job read %v a result in the slot (the reading's own line %v, four fifths of the law's %v a result): the law was not asserted", busyText(busyBefore, okBefore), budgetQuietBusy, probeBefore, budgetProbeLine, before, quietLine, DefaultJobBudget)
	}
	law := newTestPool(t, 1, Limits{}) // the 250 ms law
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	b, err := runJob(t, ctx, law, ClassConsumer, ref, inputs[:500]...)
	// the box again, AFTER the job: the busy percent always (the log line
	// carries it), the probe after a breach (the ruling's second reading)
	busyAfter, okAfter := boxBusy()
	if err == nil {
		t.Logf("the budget law on a quiet box (the probe %v before the job, under its line of %v; the box %s before the job, %s after it): 500 results answered without a breach, cold, in the slot %v (%.0f µs/result; the slot includes the spawn, the budget's own clock starts at the greeting) under the default %v (the cold job before read %v a result): the law asserted", probeBefore, budgetProbeLine, busyText(busyBefore, okBefore), busyText(busyAfter, okAfter), b.Slot, float64(b.Slot.Microseconds())/500, DefaultJobBudget, before)
		wantAccounting(t, law)
		return
	}
	probeAfter := budgetProbe(t)
	if probeAfter >= budgetProbeLine || (okAfter && busyAfter > budgetQuietBusy) || probeAfter*4 >= probeBefore*5 {
		wantAccounting(t, law)
		t.Skipf("the box changed under the leg: the probe read %v before the job and %v after it (busy past %v; a quarter slower is the drift), the box %s before the job and %s after it (the quiet line is %.0f%%); the job breached the default %v (%v); the cold job before read %v a result: not measurable on this box now, the law was not judged", probeBefore, probeAfter, budgetProbeLine, busyText(busyBefore, okBefore), busyText(busyAfter, okAfter), budgetQuietBusy, DefaultJobBudget, err, before)
	}
	// A QUIET BOX, AND THE LAW BROKE: the path's reading once more on a
	// pool whose clock cannot be what ended it (the probe job), so the
	// failure names what the path cost after the breach; then the
	// verdict, never a skip
	first := err
	probe := newTestPool(t, 1, goldenJobLimits())
	pb, perr := runJob(t, ctx, probe, ClassConsumer, ref, inputs[500:]...)
	wantAccounting(t, law)
	wantAccounting(t, probe)
	t.Fatalf("on a quiet box (the probe %v before the job, %v after it, under the line of %v; the box %s before the job, %s after it, the quiet line %.0f%%): the budget LAW, 500 results inside the default slot budget of %v, broke: the cold job before read %v a result (the reading's line %v, four fifths of the law), the job under the law breached (%v), and the path after it, on a pool whose clock cannot be what ended it, read %v in the slot for 500 (%v)", probeBefore, probeAfter, budgetProbeLine, busyText(busyBefore, okBefore), busyText(busyAfter, okAfter), budgetQuietBusy, DefaultJobBudget, before, quietLine, first, pb.Slot, perr)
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

// THE MEMORY CEILING IS THE ADDRESS-SPACE BOUND, with two sides.
// repeat(1e9) needs more than it; the runtime dies inside it and the
// death is the breach. And it is roomy where the old 1GiB bound was
// not (limits.go): a lawful 128MiB string lives on a WARM child (in a
// cgo-linked build the old bound left ~3MB at that point), and the
// child stays warm for the job after.
//
// THE LAWFUL JOB IS BUILT BY DOUBLING, not by repeat (shape (c), design
// 5.1: the limit under test is the only one that may end a job). goja's
// repeat appends one byte at a time, 1.5e8 times for the 150MB string
// this test used to hold: 0.5 s of CPU on a quiet box (load 1.4,
// 2026-11-28), 0.84 s at a load of 2, and under the rig (one hog per
// core) 1.2 s, past the retire line of 1 s; the saturated tier's sweep
// read the LAWFUL job end as `cpu_limit: RLIMIT_CPU: the worker spent
// its CPU time` ($TMPDIR/ats-saturated-before.log, 2026-11-28). RLIMIT_CPU
// is a process-lifetime counter, so no size of repeat keeps a lawful
// job under it on every host. Twenty-seven doublings hold the same
// room: a 128MiB string through 28 allocations (a job costs its largest
// live moment, the last step's 192MiB: the string beside its double),
// measured 2026-11-28 at 1 to 8 ms in the slot and at most 4 ms of CPU
// under the rig, against a quiet 6 ms: 250x under the retire line, so
// the CPU limit cannot be what ends it and the ceiling is the only
// limit the lawful job can meet. (The headroom itself, the free room
// under the bound, is the soak's law below: 256MB free at every job.)
func TestPoolMemoryLimitEndsTheAllocatingChild(t *testing.T) {
	// The per-result wall cap is widened with the slot's, and the grace
	// too: the lawful job is twenty-seven native concatenations (6 ms
	// quiet, 1 to 8 ms under the rig) and the dying one a refused
	// allocation (12 ms quiet, 6 to 44 ms under the rig, 2026-11-28), and
	// what this test asks is the ceiling's, not the clock's. The three at
	// 10 s are 227x the dying job's worst reading: a clock reading here
	// would be a job that never met a limit. The grace is there so a
	// child that dies inside its allocation is reaped by its own exit (a
	// kill would be another breach's shape).
	p := newTestPool(t, 1, Limits{JobBudget: 10 * time.Second, ResultWall: 10 * time.Second, KillGrace: 10 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	// the warm child, then the lawful 128MiB string on it
	if b, err := runJob(t, ctx, p, ClassConsumer, quickCode, "a"); err != nil || b.Stats.OK != 1 {
		t.Fatalf("the warm-up job: %+v %v", shape(b), err)
	}
	big := `function key(r) { var s = 'x'; for (var i = 0; i < 27; i++) { s += s; } return 'len:' + s.length; }`
	start := time.Now()
	b, err := runJob(t, ctx, p, ClassConsumer, big, "a")
	if err != nil || b.Stats.OK != 1 || b.Results[0].Key != "len:134217728" || !b.Warm {
		t.Fatalf("a 128MiB string is lawful and under the ceiling, on the warm child: warm=%v %+v %v", b != nil && b.Warm, shape(b), err)
	}
	t.Logf("the 128MiB string: %v wall, %v in the slot, %v of CPU; the child holds it under its %dMB address-space ceiling", time.Since(start).Round(time.Millisecond), b.Slot.Round(time.Millisecond), b.CPU.Round(time.Millisecond), WorkerAddressSpace>>20)
	if c := p.warmChild(0); c == nil {
		t.Fatal("the child that held a 128MiB string must stay warm")
	}

	// repeat(1e9) needs more than the ceiling; the runtime dies inside it
	// and the death is the breach. On the warm child that held the
	// lawful string: the job after is what "stays warm" means.
	start = time.Now()
	b, err = runJob(t, ctx, p, ClassConsumer, `function key(r) { return 'x'.repeat(1e9); }`, "a", "b")
	d := time.Since(start)
	if d > 9*time.Second {
		t.Fatalf("the memory limit took %v to end the child", d)
	}
	t.Logf("repeat(1e9): the worker died in %v (warm: %v)", d, b != nil && b.Warm)
	if b == nil || !b.Warm || !errors.Is(err, ErrDetectorBudget) {
		t.Fatalf("want the budget breach with the batch, on the warm child, got %v / %v", b, err)
	}
	wantKind(t, b.Results[0], KindMemory, true)
	wantKind(t, b.Results[1], KindNotRun, true)
	if s := p.Stats(); s.Jobs != 3 || s.Kills != 0 || s.Deaths != 1 {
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

// warmJobQuiet is the time a 200-result quick job takes in its slot on a
// warm child, on a quiet box (law L3's form, as goldenJobQuiet's).
//
// quiet box: 2026-11-28, the shared box at a one-minute load of 1.4 to
// 1.9, without -race: 21 to 33 ms (29 to 40 ms of CPU). rig
// (scripts/stress-run.sh, one hog per core, 2026-11-28): 51 to 96 ms;
// beside another lane's test binary, 158 to 325 ms. The saturated
// tier's sweep cut the FIRST job at the default 250 ms with 45 of 200
// not run ($TMPDIR/ats-saturated-before.log), twenty times the quiet
// reading: the parent and the child hand a frame over per result, and
// under a five-times-oversubscribed box each hand-off waits for a core.
// Declared at 40 ms, above every quiet reading, times 250: 10 s, 104x
// the rig's worst reading alone and 31x its worst beside another lane's
// test binary.
const (
	warmJobQuiet    = 40 * time.Millisecond
	warmJobMultiple = 250
)

// THE WARM CHILD (MEDIUM-3): the job after the first on a slot reuses
// the child that greeted for the first: no spawn, no handshake; a clean
// batch is script time alone.
//
// THE CLOCK (shape (a), law L3): the slot budget is warmJobQuiet's, wide,
// because the oracle is the child, never the clock.
//
// THE COUNTS (shape (b), the accounting invariant in place of `Retired
// != 0` and the exact one-spawn-three-reuse): how many of the four jobs
// ONE child serves is the host's speed, since a child is retired at its
// CPU allowance (1 s; a job's CPU read 2.5x quiet under the rig and more
// in the sweep) and its replacement is a lawful spawn. What holds on
// any host: the first job spawns; the job after it runs on that child
// with no spawn (the retire line is 25x the job's quiet CPU away); every
// job after that runs on the warm child or on a lawful retirement's
// replacement, each spawn explained (wantAccounting); and the child in
// the slot at the end tallied every job since the last spawn.
func TestPoolKeepsAWarmChildPerSlot(t *testing.T) {
	p := newTestPool(t, 1, Limits{JobBudget: warmJobQuiet * warmJobMultiple})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	inputs := probeInputs(200)
	const jobs = 4
	batches := make([]*Batch, jobs)
	// Retired as each job starts: a retirement is tallied at the tally of
	// the job before, and the job after it is the one that spawns
	var startPrev, startThis uint64
	servedSince := 0 // the first job the child now in the slot served
	for i := range batches {
		startPrev, startThis = startThis, p.Stats().Retired
		b, err := runJob(t, ctx, p, ClassConsumer, quickCode, inputs...)
		if err != nil || b.Stats.OK != 200 {
			t.Fatalf("job %d: %+v %v", i, shape(b), err)
		}
		batches[i] = b
		if b.Spawn > 0 {
			servedSince = i
		}
		// a job runs on a warm child with no spawn, or on a fresh one it
		// spawned; and a spawn after the first job is the replacement for
		// a retirement tallied since the job before started
		if b.Warm != (b.Spawn == 0) {
			t.Errorf("job %d: warm and spawn disagree: warm=%v spawn=%v", i, b.Warm, b.Spawn)
		}
		if i > 0 && (b.Spawn > 0) != (startThis > startPrev) {
			t.Errorf("job %d: spawn %v after %d retirement(s) since the job before: a spawn nothing explains", i, b.Spawn, startThis-startPrev)
		}
	}
	cold, second := batches[0], batches[1]
	if cold.Spawn <= 0 || cold.Warm {
		t.Errorf("the first job on a slot spawns: %+v", cold)
	}
	if !second.Warm || second.Spawn != 0 {
		t.Errorf("the job after the first runs on the warm child: warm=%v spawn=%v", second.Warm, second.Spawn)
	}
	t.Logf("cold 200-result job: spawn %v, slot %v; the job after: queued %v, slot %v (%.0f µs/result); then %v, %v", cold.Spawn, cold.Slot, second.QueueWait, second.Slot,
		float64(second.Slot.Microseconds())/200, batches[2].Slot.Round(time.Millisecond), batches[3].Slot.Round(time.Millisecond))
	wantAccounting(t, p)
	// the child in the slot tallied every job since the last spawn
	if c := p.warmChild(0); c == nil || c.jobs != jobs-servedSince {
		t.Errorf("the slot's warm child tallied every job since the last spawn (job %d): %+v, stats %+v", servedSince, c, p.Stats())
	}
}

// --- THE WARM SOAK: THE HEADROOM ORACLE ---

// procSample is a warm worker's /proc/<pid>/status as the headroom
// oracle reads it (Linux; unreadable elsewhere, where the soak's other
// assertions stand alone).
type procSample struct {
	VmSizeKB uint64
	VmRSSKB  uint64
	Threads  int
}

func sampleProc(pid int) (procSample, bool) {
	// a kernel pseudo-file named by the pid of the pool's own child; no
	// test input reaches the path
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/status")
	if err != nil {
		return procSample{}, false
	}
	var s procSample
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "VmSize:":
			s.VmSizeKB, _ = strconv.ParseUint(f[1], 10, 64)
		case "VmRSS:":
			s.VmRSSKB, _ = strconv.ParseUint(f[1], 10, 64)
		case "Threads:":
			s.Threads, _ = strconv.Atoi(f[1])
		}
	}
	return s, s.VmSizeKB > 0
}

// haveProc says whether this host has the /proc the headroom oracle
// reads (this process's own status file answers). Where it does not, the
// soak's other assertions stand alone and the soak says so; where it
// does, a soak that sampled no life with two samples skips with its
// reading instead of passing (warmSoak).
func haveProc() bool {
	_, ok := sampleProc(os.Getpid())
	return ok
}

// soakSlice is one soak job's size: the golden's 1000 results in twenty
// slices, round after round.
const soakSlice = 50

// soakJobs is the warm soak's job count: 10,000 results, half the
// 500-result batches' 20,000 (cheaper under load, never weaker: more
// samples on every life, see warmSoak).
const soakJobs = 200

// warmSoak runs the reference detector over 50-result golden slices (the
// golden's 1000 results in twenty slices, round after round), `jobs` of
// them, on ONE slot's warm child, replaced only by its CPU retirement
// (the line at 1s), and pins the headroom the fix lane measured
// (limits.go): no death, no kill, every key golden, and a warm worker
// that keeps real room under its address-space bound and does not creep
// within a child's life, on a thread count that is the runtime's fixed
// set (8-9 warm).
//
// THE SLICE (shape (c), design 5.1; the sibling soak's ruling 4 in
// cmd/testorama-srv/sandbox_worker_test.go: a job's quiet CPU times
// sixteen stays under half the retire line). The soak ran 500-result
// jobs, ~150 to 200 ms of CPU a job quiet, every sixth job a life. A
// job's CPU reads 2x quiet on a merely shared box (load 2) and 2.5x+
// under the rig, and the saturated tier's sweep retired every child
// after its job: 40 jobs, 40 spawns, 40 retirements, no warm sample
// ($TMPDIR/ats-saturated-before.log, 2026-11-28), the creep oracle
// vacuous. A 50-result slice costs 13 to 15 ms of CPU on a quiet box
// (measured 2026-11-28 at a one-minute load of 1.5: a life ran 66 to 76
// slices) and 47 to 160 ms under the rig: at sixteen times the quiet
// figure, 240 ms, it stays under half the line. Quiet, 200 jobs cross
// the line two or three times, three or four lives with seventy samples
// on a life (the 500-result jobs crossed it six times in forty jobs, six
// samples on a life); under the rig, 100 jobs read 16 spawns and 84
// reuses (six slices a life, 2026-11-28): several jobs share one life
// on either box, and every life keeps its samples.
//
// THE QUIET PRECONDITION of the creep oracle (R6's shape, design 7.5 and
// 17.3 (c); the vacuous-pass class law L4 names): the oracle reads ONE
// life job over job, so it needs a life with two samples. Under load
// every child may lawfully retire after its job (Spawns == Retired,
// Reused 0; the accounting invariant holds, and the saturated tier's
// sweep read exactly that on the cgo soak: 40 jobs, 40 spawns, 40
// retirements), and then there is no life to read: the soak SKIPS with
// its reading and never passes on that box. It used to log "no /proc on
// this host" there and pass: the retire-every-child mutant in pool.go
// (runJob's `c.retiring` made always true) ran both soaks green with no
// sample at all (the fix round of 2026-11-28); under the guard it skips.
// warmLife holds the per-PID /proc/<pid>/status bounds sampled across
// one warm worker's life in warmSoak.
type warmLife struct {
	firstThreads   int
	maxThreads     int
	minVS, maxVS   uint64
	minRSS, maxRSS uint64
	samples        int
}

// THE HEADROOM & GROWTH ORACLE CONSTANTS (openspec fix-test-mechanics-batch-5,
// Item 4 — measured on linux/amd64 via /proc/<pid>/maps across 60+ cgo warm
// lives on 2 vCPUs and static warm lives):
//   - warmArenaKB (80 MiB = 81920 kB): one Go heap arena reservation
//     (65608 kB = 4096 kB [anon: Go: heap] + 61440 kB PROT_NONE [anon: Go:
//     heap reservation] + 72 kB [anon: Go: immortal metadata]) plus 256–512 kB
//     of immortal metadata and a 15.4 MiB margin; still rejects any 2-arena
//     (128+ MiB) virtual-memory leak.
//   - warmPthreadStackKB (8196 kB): each new OS thread in a cgo-linked build
//     maps one glibc pthread stack (8192 kB [anon:rw-p]) plus its guard page
//     (4 kB [anon:---p]). Clamped at warmMaxNewThreads (4) so allowVS runs
//     from 80 MiB (+0 threads) to 112 MiB (+4 threads), matching the thread
//     check right below it and still reporting both errors on a simultaneous
//     thread + VS leak.
//   - warmRSSGrowthKB (64 MiB): >25x the measured <= 2.5 MiB healthy resident
//     growth floor (17.0–19.6 MiB cgo, 16.0–17.9 MiB static), catching any
//     genuine resident heap accumulation even inside one 64 MiB virtual arena.
const (
	warmArenaKB        uint64 = 80 << 10
	warmPthreadStackKB uint64 = 8196
	warmMaxNewThreads         = 4
	warmRSSGrowthKB    uint64 = 64 << 10
)

// checkWarmLife evaluates the headroom, address-space growth, resident-memory
// growth, and thread-count invariants for one warm worker life.
func checkWarmLife(pid int, l warmLife) []string {
	const needFree = WorkerHeapSoft >> 10    // kB
	const boundKB = WorkerAddressSpace >> 10 // kB
	var errs []string
	// a worker cannot hold more than the kernel allows it: no wrap
	free := boundKB - min(l.maxVS, boundKB)
	if free < needFree {
		errs = append(errs, fmt.Sprintf("worker %d reached %dMB of its %dMB address-space bound: %dMB left, under the GC's soft heap line (%dMB) — the runtime's reservation or the thread stacks are eating the ceiling", pid, l.maxVS>>10, boundKB>>10, free>>10, needFree>>10))
	}
	newThreads := min(max(0, l.maxThreads-l.firstThreads), warmMaxNewThreads)
	allowVS := warmArenaKB + uint64(newThreads)*warmPthreadStackKB
	if grew := l.maxVS - l.minVS; grew > allowVS {
		errs = append(errs, fmt.Sprintf("worker %d's address space grew %dMB job over job (%d samples, +%d threads, allow %dMB): the warm child is accumulating", pid, grew>>10, l.samples, newThreads, allowVS>>10))
	}
	if rssGrew := l.maxRSS - l.minRSS; rssGrew > warmRSSGrowthKB {
		errs = append(errs, fmt.Sprintf("worker %d's resident memory grew %dMB job over job (%d samples, allow %dMB): the warm child is accumulating", pid, rssGrew>>10, l.samples, warmRSSGrowthKB>>10))
	}
	if l.maxThreads > l.firstThreads+warmMaxNewThreads || l.maxThreads > 48 {
		errs = append(errs, fmt.Sprintf("worker %d's thread count is not the runtime's fixed set: %d at first, %d at most", pid, l.firstThreads, l.maxThreads))
	}
	return errs
}

func warmSoak(t *testing.T, p *Pool, jobs int) {
	t.Helper()
	inputs, keys := readGolden(t)
	ref := referenceJS(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	lives := map[int]*warmLife{}
	proc := haveProc()
	for i := 0; i < jobs; i++ {
		part := (i % (1000 / soakSlice)) * soakSlice
		b, err := runJob(t, ctx, p, ClassConsumer, ref, inputs[part:part+soakSlice]...)
		if err != nil || b.Stats.OK != soakSlice {
			t.Fatalf("job %d: %s (%v)", i, shape(b), err)
		}
		for j, r := range b.Results {
			if r.Key != keys[part+j] {
				t.Fatalf("job %d, result %d: want %q, got %q", i, j, keys[part+j], r.Key)
			}
		}
		c := p.warmChild(0)
		if c == nil || c.cmd.Process == nil {
			continue // the job that crossed the retire line: the next one spawns
		}
		s, ok := sampleProc(c.cmd.Process.Pid)
		if !ok {
			continue // no /proc here: the death and golden assertions stand alone
		}
		pid := c.cmd.Process.Pid
		l := lives[pid]
		if l == nil {
			l = &warmLife{firstThreads: s.Threads, minVS: s.VmSizeKB, minRSS: s.VmRSSKB}
			lives[pid] = l
		}
		l.samples++
		l.minVS = min(l.minVS, s.VmSizeKB)
		l.maxVS = max(l.maxVS, s.VmSizeKB)
		l.minRSS = min(l.minRSS, s.VmRSSKB)
		l.maxRSS = max(l.maxRSS, s.VmRSSKB)
		l.maxThreads = max(l.maxThreads, s.Threads)
	}
	// THE ACCOUNTING INVARIANT (shape (b)) in place of the reuse floor
	// `Reused >= Jobs/2`, a quiet host's number: every job on a warm
	// child or a fresh one, every spawn explained by a lawful retirement,
	// none lost (wantAccounting has the law and the mutant that reds it).
	wantAccounting(t, p)
	st := p.Stats()
	// a host without /proc (not Linux): the golden, death and accounting
	// assertions above ran; the address-space ones cannot
	if !proc {
		t.Log("no /proc on this host: the address-space assertions did not run")
		return
	}
	// THE QUIET PRECONDITION (the doc comment's): a life with two samples
	// for the creep oracle to read, or the soak skips with its reading.
	// The skip is the oracle's own (law L4): the retire-every-child
	// mutant in pool.go lands here on both soaks, where it used to pass
	// behind the "no /proc" line above.
	var mostSamples int
	for _, l := range lives {
		mostSamples = max(mostSamples, l.samples)
	}
	if mostSamples < 2 {
		t.Skipf("under load, not measurable here: no warm life with two samples, so the creep oracle cannot read; %d jobs of %d results, %d spawns, %d retired, %d reused, deaths %d; %d worker lives sampled, at most %d job(s) on one (a child retiring after every job is lawful: the accounting above holds); the address-space assertions did not run", jobs, soakSlice, st.Spawns, st.Retired, st.Reused, st.Deaths, len(lives), mostSamples)
	}
	const boundKB = WorkerAddressSpace >> 10 // kB
	var tightest uint64
	var peakRSS uint64
	for pid, l := range lives {
		for _, msg := range checkWarmLife(pid, *l) {
			t.Error(msg)
		}
		tightest = max(tightest, l.maxVS)
		peakRSS = max(peakRSS, l.maxRSS)
	}
	t.Logf("the soak: %d jobs of %d results, %d spawns (retirements), %d reused, deaths %d; warm worker address space at most %dMB of the %dMB bound (%dMB free), peak RSS %dMB; %d worker lives sampled, at most %d jobs on one", jobs, soakSlice, st.Spawns, st.Reused, st.Deaths, tightest>>10, boundKB>>10, (boundKB-tightest)>>10, peakRSS>>10, len(lives), mostSamples)
}

// TestWarmSoakGrowthOracle deterministically pins checkWarmLife's lawful cgo
// and static trajectories (including the exact PR shard-5 1-arena + 2-thread
// trace) against virtual-memory, resident-memory, thread, and headroom leaks.
func TestWarmSoakGrowthOracle(t *testing.T) {
	const baseVS uint64 = 1364040 // measured cgo warm-child start (~1332 MiB)
	const baseRSS uint64 = 18000  // measured cgo warm-child RSS (~17.6 MiB)
	cases := []struct {
		name      string
		life      warmLife
		wantSub   []string // non-empty => every substring must match a reported error
		wantCount int      // exact number of errors expected
	}{
		{
			name: "healthy_static_flat_vs",
			life: warmLife{firstThreads: 8, maxThreads: 9, minVS: 1238520, maxVS: 1238520, minRSS: 16000, maxRSS: 17964, samples: 43},
		},
		{
			name: "pr_shard5_lawful_cgo_1arena_2threads",
			life: warmLife{firstThreads: 8, maxThreads: 10, minVS: baseVS, maxVS: baseVS + 65608 + 2*8196 + 512, minRSS: baseRSS, maxRSS: baseRSS + 2048, samples: 65},
		},
		{
			name: "worst_lawful_cgo_1arena_4threads",
			life: warmLife{firstThreads: 8, maxThreads: 12, minVS: baseVS, maxVS: baseVS + 65608 + 4*8196 + 512, minRSS: baseRSS, maxRSS: baseRSS + 2560, samples: 65},
		},
		{
			name:      "two_arena_virtual_leak",
			life:      warmLife{firstThreads: 8, maxThreads: 9, minVS: baseVS, maxVS: baseVS + 2*65608, minRSS: baseRSS, maxRSS: baseRSS + 2048, samples: 40},
			wantSub:   []string{"address space grew"},
			wantCount: 1,
		},
		{
			name:      "resident_heap_leak_inside_one_arena",
			life:      warmLife{firstThreads: 8, maxThreads: 8, minVS: baseVS, maxVS: baseVS + 65608, minRSS: baseRSS, maxRSS: baseRSS + (72 << 10), samples: 45},
			wantSub:   []string{"resident memory grew"},
			wantCount: 1,
		},
		{
			name:      "thread_leak",
			life:      warmLife{firstThreads: 8, maxThreads: 13, minVS: baseVS, maxVS: baseVS + 5*8196, minRSS: baseRSS, maxRSS: baseRSS + 1024, samples: 30},
			wantSub:   []string{"thread count"},
			wantCount: 1,
		},
		{
			name:      "simultaneous_thread_and_vs_leak_clamped",
			life:      warmLife{firstThreads: 8, maxThreads: 13, minVS: baseVS, maxVS: baseVS + (120 << 10), minRSS: baseRSS, maxRSS: baseRSS + 1024, samples: 30},
			wantSub:   []string{"address space grew", "thread count"},
			wantCount: 2,
		},
		{
			name:      "headroom_breach",
			life:      warmLife{firstThreads: 8, maxThreads: 8, minVS: (WorkerAddressSpace >> 10) - (200 << 10), maxVS: (WorkerAddressSpace >> 10) - (200 << 10), minRSS: baseRSS, maxRSS: baseRSS, samples: 10},
			wantSub:   []string{"under the GC's soft heap line"},
			wantCount: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := checkWarmLife(4242, tc.life)
			if len(errs) != tc.wantCount {
				t.Fatalf("checkWarmLife = %d errors %v, want %d", len(errs), errs, tc.wantCount)
			}
			joined := strings.Join(errs, "\n")
			for _, sub := range tc.wantSub {
				if !strings.Contains(joined, sub) {
					t.Errorf("errors %q missing expected %q", joined, sub)
				}
			}
		})
	}
}

// soakLimits is the warm soak's clock, WIDE open: the slot, the
// per-result wall and the grace at 30/10/10s against the budget law's
// 250/100/750ms. The soak asks about the CEILING — a worker that keeps
// its headroom job over job — not about the clock (the slot's numbers
// are TestSrvSandboxWorkerSlotPercentiles' and the budget oracles'),
// and the retirement it crosses is the CPU line's, untouched here. At
// the defaults it read a CLOCK failure as a ceiling one: 4 of 4 runs
// under a host load of 3.7 lost 31-221 of 500 results to `not run: the
// CPU-pool slot budget is spent` (0.5-0.9ms a result there, 0.3 quiet),
// then passed 6 of 6 on the quiet host — a flake in the always-on gate,
// in both link modes. TestPoolMemoryLimitEndsTheAllocatingChild widens
// the same three for the same reason.
//
// THE REGEX MATCH TIMEOUT too (2 s): it is a WALL clock, and the
// saturated tier's sweep refused a lawful pattern of reference.js
// mid-match at the default 20 ms (`job 7: ... regex_timeout`,
// $TMPDIR/ats-saturated-before.log, 2026-11-28), where the sibling soak
// in cmd/testorama-srv had widened it for the same reading
// (fix-sandbox-soak-pins). The soak proves no regex oracle:
// TestRegexTimeoutOracle (engine_test.go) pins the default with its own
// Limits.
func soakLimits() Limits {
	return Limits{JobBudget: 30 * time.Second, ResultWall: 10 * time.Second, KillGrace: 10 * time.Second, MatchTimeout: 2 * time.Second}
}

// THE WARM SOAK on the static fixture: the shipped recipe's link mode.
func TestPoolWarmSoakHoldsItsHeadroom(t *testing.T) {
	warmSoak(t, newTestPool(t, 1, soakLimits()), soakJobs)
}

// THE WARM SOAK in the link mode the bug lived in: the fixture built
// cgo-linked, as `just build` builds the server (CGO_ENABLED defaults
// to 1 wherever a C compiler is). Under the old 1GiB address-space
// bound this is the build that lost 26 workers in 40 jobs to
// `runtime/cgo: pthread_create failed` (limits.go, the measurement).
// The link mode is PROVEN on the built fixture before a job runs
// (cgoFixtureWorker); this soak FAILS at a 1GiB bound and passes at
// 1920MiB — the both-ways proof limits.go's ruling rests on.
func TestPoolWarmSoakHoldsItsHeadroomInACgoBuild(t *testing.T) {
	argv := cgoFixtureWorker(t)
	t.Logf("the cgo-linked soak runs on a dynamically linked fixture: %s", argv[0])
	p := testPool(t, 1, soakLimits(), func(o *Options) { o.WorkerCommand = argv })
	warmSoak(t, p, soakJobs)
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
//
// THE BURN IS SLICED (shape (c), design 5.1: the limit under test is
// the only one that can end the child's life). The burn was ONE job of
// three results spinning to a 500 ms wall cap, ~1.5 s of CPU on a quiet
// box; but a wall cap measures wall, not CPU. On a host where the child
// got half a core (the saturated tier's sweep, 2026-11-28) 1.5 s of
// wall read 757 ms of CPU: `under the retire line, the oracle cannot
// see a retirement` ($TMPDIR/ats-saturated-before.log). Now a job holds
// ONE such result, and the jobs repeat on the warm child until the pool
// retires it, whatever the host's share. A single-threaded spin spends
// no more CPU than wall, so a job adds at most its wall cap to the
// child's CPU, and a child enters every job under the line (1 s): no
// job can reach the kernel's soft limit (2 s), and the retirement is
// the only thing that can end the child's life. A quiet box crosses in
// four jobs (1.25 s of CPU over them, measured 2026-11-28); the bound
// leaves a host giving the child a twelfth of a core room to cross,
// far past the contract's one hog per core.
func TestPoolRetiresAWarmChildAtItsCPUAllowance(t *testing.T) {
	// The wall cap at 300 ms (was 500): three results a job were 1.5 s,
	// and one result a job at 300 ms keeps the line-to-limit gap (1 s)
	// three jobs wide under any load; the slot budget stays at 10 s
	// (soakLimits' shape): a job is one result at its wall cap, and the
	// oracle is the retire line, never the clock.
	lim := Limits{Steps: 1 << 40, ResultWall: 300 * time.Millisecond, JobBudget: 10 * time.Second}
	p := newTestPool(t, 1, lim)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	const spin = `function key(r) { for (;;) {} }`
	const most = 40
	var burning *Batch
	var cpu time.Duration
	jobs := 0
	for jobs = 1; jobs <= most; jobs++ {
		b, err := runJob(t, ctx, p, ClassConsumer, spin, "a")
		if b == nil || b.Stats.Breaches != 1 {
			t.Fatalf("job %d: the burning job answers in full: %+v %v", jobs, shape(b), err)
		}
		// the wall cap ended the result: had the CPU limit done it, the
		// child would be dead and the breach a cpu_limit one
		wantKind(t, b.Results[0], KindWall, true)
		burning = b
		cpu += b.CPU
		if p.Stats().Retired > 0 {
			break // the job whose tally crossed the line
		}
	}
	if jobs > most {
		t.Fatalf("the child was not retired after %d jobs at their wall cap, %v of CPU over them: the retire line is %v", most, cpu, WorkerCPUSoft/2)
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
	t.Logf("the retire line (%v) crossed after %d job(s) of one result at its wall cap: %v of CPU over them, the last in the slot %v; the next job spawned in %v", WorkerCPUSoft/2, jobs, cpu, burning.Slot, next.Spawn)
}

// THE REVIEWER'S PROBE (HIGH-2): a 500-result job that overruns its
// slot, five times over. Whichever clock notices first — the parent's
// or the child's — the overrun is the breaker's: a breach that unwraps
// to ErrDetectorBudget, never a cancel. One run in five used to answer
// CANCELLED:407 ok:93.
//
// THE KILL IS THE SAME LAW'S OTHER HAND (the lane gate's race battery,
// twenty-wide on twenty cores, 2026-11-29: `map[key:1 killed:1
// not_run:1997 slot_deadline:1]` at wantOverrunShape, where the strict
// shape summed without it; under the battery's load reproduced, 17 of
// 20 runs, $TMPDIR/ats-ovr-head-load4.log). Past the deadline the child
// answers the rest one not_run frame at a time, and a parent drained too
// slowly under that load is killed by the job budget: the first result
// left unanswered reads the `killed` breach, which unwraps to
// ErrDetectorBudget and is never a cancel. That end is lawful on ANY
// box, so the shape admits it (wantOverrunShape) and this stays an
// oracle everywhere instead of skipping under the very load that shows
// it; a kill is admitted, never required (a quiet box reads none). The
// pool's kill tally is exactly the killed results seen: the worker
// never died on its own.
func TestPoolSlotOverrunIsNeverACancel(t *testing.T) {
	p := newTestPool(t, 1, Limits{}) // the 250ms law
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	// More work than any host finishes inside the slot. The reviewer's shape
	// (500 results at ~0.5ms) sits NEAR the budget and legitimately fits it
	// on a quiet, fast host; an oracle must not depend on the host's speed.
	inputs := probeInputs(MaxBatchSize)
	heavy := fmt.Sprintf(workCode, 20000) // ~1.7ms a result quiet
	var killed uint64                     // the runs' killed results, as the pool counts them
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
		// the shape is the breaker's law (wantOverrunShape): keys and
		// wall-capped results, then ONE result cut by the deadline (or, if
		// the clock fired between results, not started), then at most ONE
		// result the job budget's kill ended, then not_run
		k := wantOverrunShape(t, b)
		killed += uint64(k[KindKilled]) //nolint:gosec // G115: a killed-result count the shape pinned at one
		t.Logf("run %d: ok %d, wall %d, deadline %d, killed %d, not run %d, cancelled %d; warm %v, slot %v, cpu %v", run,
			b.Stats.OK, k[KindWall], k[KindDeadline], k[KindKilled], k[KindNotRun], b.Stats.Cancelled, b.Warm, b.Slot.Round(time.Millisecond), b.CPU.Round(time.Millisecond))
	}
	// Kills: at least the killed results seen, at most the breached jobs. A
	// kill counted with no result left to carry its kind is lawful (the
	// reviewer's nit): the grace timer can fire after the last result was
	// answered and before the done frame lands.
	if s := p.Stats(); s.BreachJobs != 5 || s.Deaths != 0 || s.Kills < killed || s.Kills > 5 {
		t.Errorf("stats: %+v (five jobs breached, the worker never dead on its own, one kill per killed result and no more; %d seen)", s, killed)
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
			k := wantOverrunShape(t, b)
			if c.hold > c.budget {
				// nothing ran: the child started on an already-spent slot
				// (a killed result here never started either: the drain was
				// cut before that answer landed; the shape admits the kill)
				if k[KindNotRun]+k[KindKilled] != c.inputs {
					t.Fatalf("every result never started: %v", k)
				}
			}
			// else the shape is wantOverrunShape's: keys and wall-capped
			// results, then at most ONE deadline breach (the result in
			// flight at the cancel; none when it landed in the gap between
			// two results), then not_run. How many keys landed before the
			// parent's clock fired is the host's speed, not the oracle:
			// the saturated tier's sweep read none (`map[not_run:399
			// slot_deadline:1]`, 2026-11-28) where the old shape asked for
			// some ($TMPDIR/ats-saturated-before.log).
			// THE CLOCK ITSELF, host-independent: the parent's deadline may
			// fire LATE under load, never early, and the slot's clock starts
			// before the greeting while the deadline is set after it (pool.go
			// slotRun), so a slot the parent's clock ended spans at least the
			// whole budget on any host. This is what the dropped counts owed
			// (`k["key"] == 0`, the exact not_run tally: this host's speed): the
			// mutant with the parent's deadline at a fiftieth of the budget
			// read `map[not_run:400]` and passed; under this line the mid-run
			// case fails, `the slot ended at 133ms, before its own budget
			// 150ms` (the fix round of 2026-11-28, $TMPDIR/ats-p-fix-2-
			// red-mutant.log); the landed code read 172 to 190 ms there over
			// twenty runs under -race, late, never early.
			if b.Slot < c.budget {
				t.Errorf("the slot ended at %v, before its own budget %v: not the parent's deadline that ended it", b.Slot, c.budget)
			}
			// Kills within the same bound as the overrun test's (a kill with no
			// result to carry its kind is lawful).
			if s := p.Stats(); s.BreachJobs != 1 || s.Deaths != 0 || s.Kills < uint64(k[KindKilled]) || s.Kills > 1 { //nolint:gosec // G115: a killed-result count the shape pinned at one
				t.Errorf("stats: %+v (the worker answered the cancel: not its death; one kill per killed result)", s)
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
		want := int64(fsize.Cur) //nolint:gosec // G115: the kernel's RLIMIT_FSIZE soft limit, a non-negative rlim_t with the infinity sentinel replaced on the next line (fix-lint-gosec, R-LG-1)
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
