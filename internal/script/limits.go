package script

// limits.go — the budgets. Every zero field takes its default; the
// defaults are the numbers the oracles in engine_test.go and
// worker_test.go are written against (change one, change its test).

import "time"

// Limits is the budget set one detector runs under.
type Limits struct {
	// Steps is the deterministic per-result budget: loop iterations +
	// function entries counted by the AST step oracle. A result that
	// spends it is a step_budget breach.
	Steps int64
	// MaxCallStack is goja's function call depth; past it the VM throws
	// the uncatchable StackOverflowError (stack_overflow breach).
	MaxCallStack int
	// MatchTimeout is regexp2's per-match timeout, the catastrophic-
	// regex oracle. PROCESS-WIDE: it is read when a pattern compiles
	// (regex literals compile at script compile, new RegExp at run).
	MatchTimeout time.Duration
	// ResultWall caps one result's wall time: past it the VM is
	// interrupted at its next instruction (result_wall breach).
	ResultWall time.Duration
	// JobBudget is the CPU-pool SLOT budget: the whole job's deadline,
	// measured from the moment its slot's worker has greeted (the spawn
	// of a cold worker is not script time — like a queue wait, it never
	// counts against a script).
	JobBudget time.Duration
	// KillGrace is how long past the slot deadline the parent waits
	// for the child's `done` frame before SIGKILL.
	KillGrace time.Duration
	// MaxKeyBytes is the output cap (the Key-cap law: ≤512B).
	MaxKeyBytes int
	// MaxInputBytes is the input cap per result.
	MaxInputBytes int
	// MaxCodeBytes is the detector code cap.
	MaxCodeBytes int
	// ConsoleBytes caps the console capture kept per result.
	ConsoleBytes int
}

const (
	// DefaultSteps: the reference detector spends ~1,000 steps on a
	// ~900B result; a char-level pass over the 16KB input cap stays
	// under ~100k. One step costs ~50-100ns, so the budget bounds a
	// pure-JS spinner at well under the slot budget.
	DefaultSteps = 1_000_000
	// DefaultMaxCallStack: recursive-descent detectors need a few
	// thousand frames; native-mediated recursion (map/sort/getters)
	// costs ~0.5KB of Go stack and ~4µs per frame, so 5,000 keeps the
	// worst case near 3MB and ~20ms.
	DefaultMaxCallStack = 5000
	// DefaultMatchTimeout: a catastrophic pattern stops in ~20ms; a
	// lawful match over the 16KB input cap takes microseconds.
	DefaultMatchTimeout = 20 * time.Millisecond
	// DefaultResultWall bounds one slow result's share of the slot so
	// the healthy majority still gets the remainder.
	DefaultResultWall = 100 * time.Millisecond
	// DefaultJobBudget is the budget law's 250ms per batch, from the
	// pool slot.
	DefaultJobBudget = 250 * time.Millisecond
	// DefaultKillGrace: the child's own interrupt answers a slot
	// deadline within microseconds; a native call that never returns
	// does not — the parent's SIGKILL follows the grace.
	DefaultKillGrace = 750 * time.Millisecond
	// DefaultMaxKeyBytes mirrors the Key-cap law (triage's
	// ValidProducerKey: ≤512B, valid UTF-8, non-empty).
	DefaultMaxKeyBytes = 512
	// DefaultMaxInputBytes is the 16KB result-JSON input cap the spike
	// corpus was generated toward.
	DefaultMaxInputBytes = 16 << 10
	// DefaultMaxCodeBytes is the 64KB code cap.
	DefaultMaxCodeBytes = 64 << 10
	// DefaultConsoleBytes caps what the sandbox keeps of a script's
	// console output (an author's aid, returned with the result).
	DefaultConsoleBytes = 4096
	// MaxBatchSize bounds one job's results (500 is the consumer's
	// batch, 200 the preview's window).
	MaxBatchSize = 2000

	// WorkerAddressSpace is the child's RLIMIT_AS. THE MEASURED
	// CORRECTION to the design's 512MB: no Go runtime starts under
	// it (go1.27: `fatal error: failed to reserve page summary
	// memory` — the runtime reserves 0.7-1.2GB of address space at
	// start). 1GiB is the tightest value that hosts it: measured on
	// linux/amd64, 300MB of heap allocates and 500MB dies with the
	// runtime's out-of-memory — an effective ceiling UNDER the design's
	// number, kernel-enforced. Larger values are worse, not better:
	// at 1.3-1.5GiB the runtime's full reservation fits and leaves less
	// room than at 1GiB.
	WorkerAddressSpace uint64 = 1 << 30
	// WorkerHeapSoft is the child's GOMEMLIMIT: the GC defends this
	// line before the kernel refuses at WorkerAddressSpace.
	WorkerHeapSoft = 256 << 20
	// WorkerCPUSoft / WorkerCPUHard are the child's RLIMIT_CPU (the
	// design's 2s): at the soft limit the child exits on SIGXCPU with
	// its own exit code; the hard limit is the kernel's SIGKILL.
	WorkerCPUSoft = 2 * time.Second
	WorkerCPUHard = 3 * time.Second
	// WorkerOpenFiles is the child's RLIMIT_NOFILE: the three standard
	// descriptors and the runtime's own. Reported in the ready frame and
	// checked by the parent (validateReady).
	WorkerOpenFiles int64 = 64
	// WorkerFileSize is the child's RLIMIT_FSIZE in bytes: no file may be
	// written. Reported in the ready frame and checked by the parent.
	WorkerFileSize int64 = 0
	// WorkerRetireCPUShare: a WARM child reports its CPU time with every
	// tally and retires once it has spent this share of its soft CPU
	// limit. RLIMIT_CPU counts a process's whole life, so a long-lived
	// child would otherwise meet it mid-job — at half, one more lawful
	// job (at most the slot budget wide, on two procs) still fits under
	// the soft limit, and no healthy job is ever reported as a CPU breach.
	WorkerRetireCPUShare = 2
)

// kernelLimits is what the kernel holds in force for the worker, as its
// ready frame reports it (protocol.go). Every "unlimited" is a negative
// value in the fields that have one: a field left at zero did not come
// from a worker that read its limits, and validateReady refuses it.
type kernelLimits struct {
	AddressSpace uint64 // RLIMIT_AS soft; 0 = unlimited
	CPUSoftMS    int64  // 0 = unlimited
	CPUHardMS    int64  // 0 = unlimited
	NoFile       int64  // RLIMIT_NOFILE soft; -1 = unlimited
	FileSize     int64  // RLIMIT_FSIZE soft in bytes; -1 = unlimited, 0 = nothing may be written
}

// WithDefaults answers l with every unset (zero) field defaulted.
func (l Limits) WithDefaults() Limits {
	d := l
	if d.Steps <= 0 {
		d.Steps = DefaultSteps
	}
	if d.MaxCallStack <= 0 {
		d.MaxCallStack = DefaultMaxCallStack
	}
	if d.MatchTimeout <= 0 {
		d.MatchTimeout = DefaultMatchTimeout
	}
	if d.ResultWall <= 0 {
		d.ResultWall = DefaultResultWall
	}
	if d.JobBudget <= 0 {
		d.JobBudget = DefaultJobBudget
	}
	if d.KillGrace <= 0 {
		d.KillGrace = DefaultKillGrace
	}
	if d.MaxKeyBytes <= 0 {
		d.MaxKeyBytes = DefaultMaxKeyBytes
	}
	if d.MaxInputBytes <= 0 {
		d.MaxInputBytes = DefaultMaxInputBytes
	}
	if d.MaxCodeBytes <= 0 {
		d.MaxCodeBytes = DefaultMaxCodeBytes
	}
	if d.ConsoleBytes <= 0 {
		d.ConsoleBytes = DefaultConsoleBytes
	}
	return d
}
