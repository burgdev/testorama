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

	// WorkerAddressSpace is the child's RLIMIT_AS — THE memory ceiling
	// (the kernel's own), 1920MiB (1.875GiB). THE MEASURED CORRECTION, in
	// three steps. (Every number: linux/amd64, go1.27.4, kernel 6.8, read from
	// /proc/<pid>/smaps in the runtime's own mapping names.)
	//
	// 1. The design's 512MB killed every Go runtime (`fatal error:
	//    failed to reserve page summary memory`), and 1GiB — "the
	//    tightest value that hosts it" — was the worst value possible:
	//    RLIMIT_AS charges a Go runtime for what it RESERVES. At startup
	//    the runtime reserves ~585MB of `Go: page summary` (PROT_NONE:
	//    the page allocator's summaries over the heap's whole address
	//    range — never resident), a 32MB rw `Go: heap index` and 40-104MB
	//    of `Go: heap reservation` (arenas ahead of use); under a 1GiB
	//    cap it SHRINKS to 704MB to fit (skipping its 512MB `Go:
	//    scavenge index`) and the cap leaves the shipped static binary
	//    ~240MB of heap. Under ANY cap ≥1.5GiB it takes the scavenge
	//    index too and its reservation is a FLAT ~1.2GiB (1,228MB at
	//    1.5, 2, 3, 4 and 8GiB and at unlimited; the same in a static and
	//    a cgo-linked build) — a larger cap costs nothing in reservation
	//    and buys heap. The bound is that reservation plus the design's
	//    512MB: the shipped static binary greets at 1297MiB (flat over
	//    12 starts) and refuses a single allocation only from ~600MiB
	//    (measured, 30 cold workers a size: a 572MiB string lives, a
	//    954MiB one is refused — always a clean memory_limit).
	// 2. The cgo-linked build — `just build`, since CGO_ENABLED
	//    defaults to 1 wherever a C compiler is. There every runtime
	//    thread is a glibc pthread whose 8MB stack is charged to the
	//    cap. Under 1GiB the shipped binary's worker sat at 1021MiB
	//    BEFORE its first job (14 threads); the next pthread_create
	//    failed EAGAIN (glibc's spelling for a refused stack) and the
	//    runtime aborted — `runtime/cgo: pthread_create failed:
	//    Resource temporarily unavailable`, exit code 2 — a
	//    worker_crashed for the job in flight: 26 deaths in 40 warm-pool
	//    jobs and a coin flip at startup (0 in 40 on the static binary).
	//    The thread count is a fixed set (8-9 warm, 13-14 at greeting,
	//    no leak across 40 jobs); only its address-space cost differed.
	//    AND glibc's malloc arenas: a cgo-linked build's every thread
	//    that calls malloc gets its own 64MB RESERVED arena (up to 8 per
	//    core), so the worker greeted anywhere between 1668 and 1732MiB
	//    — 60MiB under a 1792MiB bound — start by start. WorkerEnv caps
	//    the arenas (MALLOC_ARENA_MAX=2, child.go): 1412-1476MiB.
	//    1920MiB leaves that build ~450MiB of heap beside its stacks
	//    (measured the same way: a 429MiB string lives, a 477MiB one is
	//    refused, 30 of 30 clean), ~400MiB at twice its threads.
	// 3. Why not RLIMIT_DATA for the heap (measured, and rejected): the
	//    runtime reserves heap arenas PROT_NONE and commits them in
	//    sysMapOS (runtime/mem_linux.go:173, go1.27.4) with a MAP_FIXED
	//    PROT_READ|PROT_WRITE mmap over its own reservation — and the
	//    kernel's data-limit check in mmap_region (via may_expand_vm)
	//    credits the pages the remap replaces as already accounted, so the
	//    commit escapes the limit: under DATA=512MB a 762MB string mapped
	//    768MB of heap, and the limit bit only on the NEXT fresh mmap: a
	//    page summary (a clean `out of memory`) or the collector's span
	//    ring — runtime.newSpanSPMC (runtime/mgcmark_greenteagc.go:724)
	//    stores sysAlloc's result without a nil check, and the ring's next
	//    access faults: a SIGSEGV, 23 runs in 30. That unchecked store is
	//    an upstream runtime bug (reportable as such); the same path is
	//    reachable under ANY memory refusal, this bound included, where it
	//    would surface as a worker_crashed rather than a memory_limit —
	//    unseen in 300+ boundary runs. The address-space bound refuses the
	//    RESERVATION instead, in the allocating goroutine, before a page is
	//    committed: 40/40 and 30/30 clean `memory_limit` deaths at 1GiB and
	//    2GiB.
	// 4. WHAT A HOST MUST SIZE FOR — the adversarial script (measured; the
	//    security re-check's shape: N live 100MB strings built on a WARM
	//    child, the slot widened so that only a ceiling can end it,
	//    /proc/<pid>/status sampled every 4ms). The address-space bound is
	//    the ONLY memory bound on the goja path — there is no JS heap cap
	//    — and it holds. Static build: N=2/4/6 are all kept alive, 202/393/
	//    583MB resident (VmSize 1465/1593/1849MB); N=8 and N=20 end the
	//    worker at 584-679MB resident, a clean memory_limit every time (the
	//    re-check's run ended N=8 as cpu_limit instead, 676MB: when a script
	//    overshoots, the collector spinning under the soft line and the
	//    heap meeting the bound RACE — either way a clean classified
	//    breach). cgo-linked: N=2/4 alive, 203/394MB (VmSize 1587/1715);
	//    N=6/8/20 memory_limit at 490-513MB. SO the live-hold ceiling is
	//    ~680MB resident per worker in the static build (~515 cgo-linked:
	//    its stacks and arenas take ~120MB of the cap), up from ~240-300
	//    at 1GiB; at DefaultWorkers()=4 a host's worst case is ≈2.7GB of
	//    script data. The static build is thus DELIBERATELY over the
	//    design's 512MB, for two reasons: the runtime's PROT_NONE
	//    reservations (~1.3GiB) are charged to the cap, so a cap that
	//    leaves 512MB of heap is a cap no runtime starts under (step 1);
	//    and the resident ceiling is the cost of not crashing. NO GOGC OR
	//    SOFT-LIMIT KNOB BOUNDS THE LIVE HOLD — measured: GOGC=50, GOGC=off
	//    and GOMEMLIMIT=64MiB (an eighth of the hold) each give the same
	//    table to within noise, because the collector cannot free what a
	//    script holds and its cycles over pointer-free strings cost ~nothing
	//    (those knobs only choose WHICH ceiling ends an overshoot). A JS-
	//    level heap cap would be the one lever, and goja has none: a
	//    follow-up if 2.7GB a host ever prices out.
	WorkerAddressSpace uint64 = 1920 << 20 // 1.875GiB
	// WorkerHeapSoft is the child's GOMEMLIMIT: the GC defends this
	// line before the kernel refuses at WorkerAddressSpace. A SOFT line,
	// and a lever over GARBAGE only — what a script holds LIVE is bounded
	// by the address-space bound alone (limits.go, step 4: measured with
	// the line at an eighth of the hold).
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
