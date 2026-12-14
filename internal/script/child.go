package script

// child.go — the PARENT's side of the wire: it spawns the worker (the
// same binary, re-exec'd, in its own session), takes its greeting,
// sends a job, streams the answers, and SIGKILLs a child that misses
// its slot deadline and grace — the real kill the design pins, for the
// native call vm.Interrupt cannot reach (the measured 78s spinner).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// WorkerSubcommand is the subcommand the parent re-execs.
const WorkerSubcommand = "sandbox-worker"

// DefaultWorkerCommand answers the default worker argv: this process's
// own executable, with the sandbox-worker subcommand.
func DefaultWorkerCommand() ([]string, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	return []string{exe, WorkerSubcommand}, nil
}

// WorkerEnv answers the child's environment: a minimal, deterministic
// one — two procs (the script and the GC), a soft heap line under the
// address-space ceiling, at most two of glibc's malloc arenas, and
// nothing of the parent's configuration.
//
// MALLOC_ARENA_MAX matters only to a cgo-linked binary (the static
// recipe links no glibc malloc), and there it is the difference
// between a lottery and a floor: glibc hands every thread that calls
// malloc its own 64MB RESERVED arena, up to 8 per core, and the runtime's
// cgo thread start is call enough — the worker greeted between 1668 and
// 1732MiB start by start with the default (limits.go). Two arenas
// measure 1412-1476MiB over 12 starts. The worker's own C allocations
// are a handful of bytes at thread start; two arenas are plenty.
func WorkerEnv() []string {
	return []string{
		"PATH=" + os.Getenv("PATH"),
		"GOMAXPROCS=2",
		fmt.Sprintf("GOMEMLIMIT=%d", WorkerHeapSoft),
		"GOGC=100",
		"MALLOC_ARENA_MAX=2",
	}
}

// workerSpec is how the parent starts a worker.
type workerSpec struct {
	Argv           []string // the binary and its fixed arguments
	Env            []string
	StartupTimeout time.Duration
	Grace          time.Duration // how long a finishing worker may take to exit
}

const defaultStartupTimeout = 10 * time.Second

// validateReady checks the child's greeting: the protocol, the engine
// (a binary replaced under a running server must not silently change
// keys), and — fail closed — EVERY limit actually in force. The two
// file limits ride the greeting since the protocol's second version: a
// child that started under an operator's address-space ceiling once
// skipped the whole handoff, and nothing on the wire said so.
func validateReady(f *frame) error {
	if f.Op != opReady {
		return &SandboxError{Msg: fmt.Sprintf("the worker's first frame is %q, not %q", f.Op, opReady)}
	}
	if f.Proto != protoVersion {
		return &SandboxError{Msg: fmt.Sprintf("the worker speaks protocol %d; this parent speaks %d (a deploy in flight?)", f.Proto, protoVersion)}
	}
	if f.Engine != EngineVersion {
		return &SandboxError{Msg: fmt.Sprintf("the worker runs engine %q; this parent compiled against %q (a deploy in flight?)", f.Engine, EngineVersion)}
	}
	if f.AddressSpace == 0 || f.AddressSpace > WorkerAddressSpace {
		return &SandboxError{Msg: fmt.Sprintf("the worker's address-space limit is not in force (%d bytes; want at most %d) — refusing to run a script in it", f.AddressSpace, WorkerAddressSpace)}
	}
	if f.CPUSoftMS <= 0 || f.CPUSoftMS > WorkerCPUSoft.Milliseconds() {
		return &SandboxError{Msg: fmt.Sprintf("the worker's CPU limit is not in force (%dms; want at most %dms) — refusing to run a script in it", f.CPUSoftMS, WorkerCPUSoft.Milliseconds())}
	}
	if f.NoFile <= 0 || f.NoFile > WorkerOpenFiles {
		return &SandboxError{Msg: fmt.Sprintf("the worker's open-files limit is not in force (%d; want at most %d) — refusing to run a script in it", f.NoFile, WorkerOpenFiles)}
	}
	if f.FileSize != WorkerFileSize {
		return &SandboxError{Msg: fmt.Sprintf("the worker's file-size limit is not in force (%d bytes; want %d) — refusing to run a script in it", f.FileSize, WorkerFileSize)}
	}
	return nil
}

type frameOrErr struct {
	f   *frame
	err error
}

type child struct {
	spec     workerSpec
	greeting *frame // the ready frame the parent validated
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	frames   chan frameOrErr
	stderr   *headBuffer
	mu       sync.Mutex
	killed   bool
	once     sync.Once
	exitCh   chan exitInfo

	used    bool        // served a job before (the pool's warm child)
	jobs    int         // jobs it has tallied
	cpuBase int64       // its CPU time (ms) when its last tally arrived — the next job's baseline
	dead    atomic.Bool // its stdout ended, or it spoke, while idle
}

// startChild spawns a worker and takes its greeting. A worker that
// does not greet, greets wrong, or runs without its limits is killed:
// nothing executes.
func startChild(ctx context.Context, spec workerSpec) (*child, error) {
	if !sandboxSupported {
		return nil, &SandboxError{Msg: ErrSandboxUnsupported.Error()}
	}
	if spec.StartupTimeout <= 0 {
		spec.StartupTimeout = defaultStartupTimeout
	}
	if len(spec.Argv) == 0 {
		return nil, &SandboxError{Msg: "no worker command"}
	}
	// The audit question for any exec — can untrusted data reach the
	// command? — answers itself here: argv is the operator's
	// configuration (the default: this executable and the constant
	// subcommand); detector code and results cross the wire as DATA,
	// never as arguments.
	// ... and the child's life is this pool's to end (cancel, grace,
	// SIGKILL — child.go): a context ending must not kill it out from under
	// the protocol, so its command context never cancels.
	cmd := exec.CommandContext(context.WithoutCancel(ctx), spec.Argv[0], spec.Argv[1:]...) //nolint:gosec // audited — the comment above: argv is operator configuration
	cmd.Env = spec.Env
	cmd.SysProcAttr = workerSysProcAttr()
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, &SandboxError{Msg: "the worker's stdin", Cause: err}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, &SandboxError{Msg: "the worker's stdout", Cause: err}
	}
	hb := &headBuffer{max: 64 << 10}
	cmd.Stderr = hb
	if err := cmd.Start(); err != nil {
		return nil, &SandboxError{Msg: fmt.Sprintf("the worker did not start (%s): see the worker command", spec.Argv[0]), Cause: err}
	}
	c := &child{spec: spec, cmd: cmd, stdin: stdin, frames: make(chan frameOrErr, 256), stderr: hb, exitCh: make(chan exitInfo, 1)}
	go c.readLoop(stdout)

	timer := time.NewTimer(spec.StartupTimeout)
	defer timer.Stop()
	select {
	case rec := <-c.frames:
		if rec.err != nil {
			x := c.killAndWait()
			return nil, &SandboxError{Msg: "the worker did not greet" + startHint(x), Cause: rec.err, Detail: x.head()}
		}
		if err := validateReady(rec.f); err != nil {
			x := c.killAndWait()
			var se *SandboxError
			if errors.As(err, &se) {
				se.Msg += startHint(x)
				se.Detail = x.head()
			}
			return nil, err
		}
		c.greeting = rec.f
		c.cpuBase = rec.f.CPUms
		return c, nil
	case <-timer.C:
		x := c.killAndWait()
		return nil, &SandboxError{Msg: "the worker did not greet in time", Detail: x.head()}
	case <-ctx.Done():
		_ = c.killAndWait()
		return nil, &Cancelled{Cause: context.Cause(ctx)}
	}
}

// memoryRefused reports a worker whose own runtime could not get memory
// from the kernel — the death the address-space ceiling (or an
// operator's stricter rlimit) causes. The runtime spells it several
// ways: the common `out of memory` (a block or arena it could not
// reserve) and `cannot allocate memory` when the refusal lands on a
// METADATA arena — the sweeper's mark bits, persistent metadata, a
// profile bucket. Every spelling means the kernel said no. (Measured
// while the bound was being sized: a giant allocation met the refusal
// in the sweeper about one run in six, and was reported as a worker
// crash.)
func memoryRefused(stderr string) bool {
	return strings.Contains(stderr, "out of memory") || strings.Contains(stderr, "cannot allocate memory")
}

// startHint names the ways a worker fails to start under its ceiling
// that an operator can act on. The bound (limits.go) hosts a Go
// runtime's reservation and a cgo-linked build's thread stacks with
// room to spare in either link mode, so a start that runs out is
// inheriting a ceiling stricter than the sandbox's own, or sharing an
// exhausted account: a pre-set RLIMIT_AS (`ulimit -v`, systemd's
// LimitAS=, a container's --ulimit as=…), or the user's process count
// (RLIMIT_NPROC — deliberately not set, limits_unix.go — is per real
// user across the whole machine, and glibc reports a refused
// pthread_create as EAGAIN too).
func startHint(x exitInfo) string {
	if memoryRefused(x.stderr) || strings.Contains(x.stderr, "pthread_create") || strings.Contains(x.stderr, "failed to reserve page summary memory") {
		return " — it ran out of room at start: this process inherits a limit stricter than the sandbox's own (a pre-set address-space rlimit: `ulimit -v`, LimitAS=, a container's --ulimit as=…), or the account has reached its process limit (`ulimit -u`). The worker needs " +
			fmt.Sprintf("%dMB of address space", WorkerAddressSpace>>20)
	}
	return ""
}

func (c *child) readLoop(r io.Reader) {
	defer close(c.frames)
	fr := newFrameReader(r)
	for {
		f, err := fr.frame()
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrClosedPipe) {
				c.frames <- frameOrErr{err: io.EOF}
			} else {
				c.frames <- frameOrErr{err: err}
			}
			return
		}
		c.frames <- frameOrErr{f: f}
	}
}

// sendJob writes the job header and its raw records.
func (c *child) sendJob(id uint64, job *Job, lim Limits, remaining time.Duration) error {
	if err := writeFrame(c.stdin, jobFrame(id, job.Code, len(job.Inputs), lim, remaining)); err != nil {
		return err
	}
	for _, in := range job.Inputs {
		if err := writeRecord(c.stdin, []byte(in)); err != nil {
			return err
		}
	}
	return nil
}

// cancel asks the child to stop the job, naming the budget that ended
// it: its own interrupt answers in microseconds for anything the VM can
// reach, and the reason tells it whether to answer a breach (the slot
// deadline) or a cancel (the caller's withdraw).
func (c *child) cancel(id uint64, ctx context.Context) {
	_ = writeFrame(c.stdin, cancelFrame(id, ctx))
}

// deadWhileIdle reports a child that cannot serve another job: its
// stdout ended while it was idle (it died between jobs), or it wrote a
// frame no job asked for. The observation is sticky — the reader closes
// the channel right after its last item, so the pool's check and a
// test's poll may both look. The window it cannot see is the kernel's
// own wakeup latency: a child dying within microseconds of a job's
// arrival is that job's crash to report.
func (c *child) deadWhileIdle() bool {
	if c.dead.Load() {
		return true
	}
	select {
	case <-c.frames:
		c.dead.Store(true)
		return true
	default:
		return false
	}
}

// retiring reports whether a child that just tallied a job has spent
// enough of its CPU allowance to be retired (limits.go:
// WorkerRetireCPUShare) — before RLIMIT_CPU, a process-lifetime counter,
// can end a healthy job.
func (c *child) retiring(cpuMS int64) bool {
	soft := c.greeting.CPUSoftMS
	return soft > 0 && cpuMS*WorkerRetireCPUShare >= soft
}

// kill is the real SIGKILL.
func (c *child) kill() {
	c.mu.Lock()
	c.killed = true
	c.mu.Unlock()
	if c.cmd.Process != nil {
		_ = c.cmd.Process.Kill()
	}
}

// finish closes the protocol and waits for the exit. A worker that
// cannot reach EOF (stuck in a native call) is killed once the grace
// passes — the parent's reap is never held hostage by a child.
func (c *child) finish() exitInfo {
	_ = c.stdin.Close()
	grace := c.spec.Grace
	if grace <= 0 {
		grace = DefaultKillGrace
	}
	timer := time.AfterFunc(grace, c.kill)
	defer timer.Stop()
	return c.wait()
}

// killAndWait kills and waits.
func (c *child) killAndWait() exitInfo {
	c.kill()
	return c.wait()
}

// wait drains the frames, waits for the process, and classifies its
// exit. Safe to call more than once.
func (c *child) wait() exitInfo {
	c.once.Do(func() {
		for range c.frames { // the reader closes it at EOF or on an error
		}
		err := c.cmd.Wait() // also waits for the stderr copy
		c.exitCh <- newExitInfo(err, c.stderr.String(), c.wasKilled())
	})
	return <-c.exitCh
}

func (c *child) wasKilled() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.killed
}

// exitInfo is how a worker ended.
type exitInfo struct {
	err      error // *exec.ExitError, or nil for exit 0
	code     int
	signaled bool
	killed   bool // by the parent
	stderr   string
}

func newExitInfo(err error, stderr string, killed bool) exitInfo {
	x := exitInfo{err: err, stderr: stderr, killed: killed}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		x.code = ee.ExitCode()
		if ps := ee.ProcessState; ps != nil {
			if ws, ok := ps.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				x.signaled = true
			}
		}
	}
	return x
}

func (x exitInfo) clean() bool { return x.err == nil }

// head is the start of the child's stderr, for an error message.
func (x exitInfo) head() string {
	s := strings.TrimSpace(x.stderr)
	if i := strings.Index(s, "\ngoroutine "); i > 0 { // the runtime's dump follows the message
		s = s[:i]
	}
	if len(s) > 400 {
		s = s[:400] + "…"
	}
	return s
}

// breach names the budget the worker's death charged: which limit
// ended it.
func (x exitInfo) breach() (Kind, string) {
	switch {
	case x.code == workerExitCPU:
		return KindCPU, "RLIMIT_CPU: the worker spent its CPU time"
	case memoryRefused(x.stderr):
		return KindMemory, "RLIMIT_AS: an allocation was refused and the worker died"
	case x.killed:
		return KindKilled, "SIGKILL: the worker missed its slot deadline and grace (a native call the interrupt cannot reach)"
	case x.signaled:
		return KindCPU, "killed by the kernel: the CPU hard limit"
	default:
		return KindCrash, fmt.Sprintf("the worker exited before answering (exit code %d): %s", x.code, x.head())
	}
}

// headBuffer keeps the first max bytes written to it.
type headBuffer struct {
	max int
	buf []byte
	mu  sync.Mutex
}

func (h *headBuffer) Write(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room := h.max - len(h.buf); room > 0 {
		if len(p) > room {
			h.buf = append(h.buf, p[:room]...)
		} else {
			h.buf = append(h.buf, p...)
		}
	}
	return len(p), nil
}

func (h *headBuffer) String() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return string(h.buf)
}
