package main

// sandbox_worker_test.go — the JS detector runtime's child in THIS
// flavor: the pool re-execs the real testo-server binary with the
// sandbox-worker subcommand. The pool validates the greeting (protocol,
// engine, and the kernel limits in force — it refuses a child without
// them), so a job that answers here is proof that this very binary
// started under its ceiling. The adversarial oracles run on it too: the
// kill, the memory ceiling, and the fresh child after.

import (
	"compress/gzip"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/script"
)

var (
	srvBinOnce sync.Once
	srvBin     string
	srvBinDir  string
)

// TestMain removes the binaries the tests build: the sandbox's static one
// and the flavor's (buildSrv; its directory was once left behind on
// every build).
func TestMain(m *testing.M) {
	code := m.Run()
	if srvBinDir != "" {
		_ = os.RemoveAll(srvBinDir)
	}
	if srvBuildDir != "" {
		_ = os.RemoveAll(srvBuildDir)
	}
	os.Exit(code)
}

// sandboxBinary builds this flavor THE WAY THE RECIPE SHIPS IT: static
// (CGO_ENABLED=0), the justfile's _build-srv. (The bound used to need
// it — under the 1GiB address-space ceiling a cgo-linked build's thread
// stacks did not fit; internal/script/limits.go has the measurement —
// and the soak below now pins the headroom on the shipped artifact.)
func sandboxBinary(t *testing.T) string {
	t.Helper()
	srvBinOnce.Do(func() {
		var err error
		if srvBinDir, err = os.MkdirTemp("", "testo-server-static-"); err != nil {
			t.Fatal(err)
		}
		bin := filepath.Join(srvBinDir, "testo-server")
		// The audit question for any exec: the toolchain building this
		// package's own sources under the package's own overlay — no
		// test input reaches it.
		cmd := exec.CommandContext(t.Context(), "go", "build", "-overlay", overlayJSON(t), "-trimpath", "-tags", srvTags, //nolint:gosec // audited — the comment above: this package's own sources and overlay
			"-ldflags=-s -w", "-o", bin, ".")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("build the static srv binary: %v: %s", err, out)
		}
		srvBin = bin
	})
	return srvBin
}

func srvPool(t *testing.T, lim script.Limits) *script.Pool {
	t.Helper()
	p, err := script.NewPool(script.Options{Workers: 1, Limits: lim,
		WorkerCommand: []string{sandboxBinary(t), script.WorkerSubcommand}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Close() })
	return p
}

// golden reads the first n recorded results and keys of the spike's
// goja golden (the file the runtime's own cross-engine oracle reads).
func golden(t *testing.T, n int) (inputs, keys []string) {
	t.Helper()
	f, err := os.Open(filepath.Join("..", "..", "internal", "script", "testdata", "goja_golden.bin.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(zr)
	if err != nil {
		t.Fatal(err)
	}
	const magic = "TJSG0001"
	if !strings.HasPrefix(string(b), magic) || int(binary.BigEndian.Uint32(b[len(magic):])) < n {
		t.Fatal("the golden is malformed or short")
	}
	b = b[len(magic)+4:]
	for i := 0; i < n; i++ {
		var rec [2]string
		for j := 0; j < 2; j++ {
			l := int(binary.BigEndian.Uint32(b))
			b = b[4:]
			if len(b) < l {
				t.Fatal("the golden is truncated")
			}
			rec[j] = string(b[:l])
			b = b[l:]
		}
		inputs = append(inputs, rec[0])
		keys = append(keys, rec[1])
	}
	return inputs, keys
}

func wantBreach(t *testing.T, r script.Result, kind script.Kind) {
	t.Helper()
	var b *script.Breach
	if !errors.As(r.Err, &b) || b.Kind != kind {
		t.Fatalf("want a %s breach, got %v", kind, r.Err)
	}
}

// soakClock is the WIDE clock the two sandbox soaks of this file sit on
// (law L3, openspec add-test-strategy design 3: every figure states what
// it proves beside the time it is a multiple of). The slot budget at
// 30 s and the per-result wall cap and the grace at 10 s each, against
// the budget law's 250/100/750 ms (internal/script's soakLimits has the
// same three with the same why): TestSrvSandboxWorkerWarmSoak asks about
// the CEILING, a worker that keeps its headroom job over job, and
// TestSrvSandboxWorkerIsTheReExecdChild about THIS binary having started
// under its ceiling and served. Neither oracle is a clock, and at the
// defaults both read a CLOCK failure as their own: the soak in 4 of 4
// runs under a host load of 3.7 (fix-sandbox-soak-pins), and the
// re-exec'd child in the saturated tier's sweep, `185 of 200 results
// (not_run: the CPU-pool slot budget is spent)`
// ($TMPDIR/ats-saturated-before.log, 2026-11-28), where the test meant
// to see the greeting this binary gave under its limits.
//
// quiet box: 2026-11-28, the shared box at a one-minute load of 3.7:
// the re-exec'd child's 200-result job took 81 ms in the slot (405 µs a
// result; the spawn, 25 ms, is off the clock; $TMPDIR/ats-p-srv-quiet-
// before-shape.log). rig
// (scripts/stress-run.sh, one hog per core, 2026-11-28): 1.08 to 2.63 s
// in the slot over forty runs, with another lane's race build of this
// package's e2e tests beside it at the start (the box the sweep makes).
// The sweep's own cut was 250 ms with 185 of 200 answered, about 270 ms
// for the 200 at that instant. The slot budget at 30 s is 370x the
// quiet reading (30,000 / 81), 11x the rig's worst reading and 111x the
// sweep's cut; the wall cap and the grace at 10 s stand in the same
// proportion to a single result's and a reap's readings (a result is a
// two-hundredth of the job).
//
// THE REGEX MATCH TIMEOUT too (2 s): it is a WALL clock, and at a host
// load of 50+ a lawful pattern in reference.js was refused mid-match
// (fix-sandbox-soak-pins); the soak proves no regex oracle, the
// adversarial list pins it at its default (internal/script's
// TestRegexTimeoutOracle).
func soakClock() script.Limits {
	return script.Limits{JobBudget: 30 * time.Second, ResultWall: 10 * time.Second, KillGrace: 10 * time.Second, MatchTimeout: 2 * time.Second}
}

// THE RE-EXEC'D CHILD in this flavor: one job over the golden on the
// pool that re-execs the binary just built, under the wide clock its
// sibling soak uses (soakClock). What it observes is the greeting this
// very binary gave under its ceiling (the pool refuses one without the
// limits in force, so a job that answers here is proof it started under
// them) and the golden answers, key for key; the slot's numbers are the
// percentiles test's (on demand), never this test's oracle.
func TestSrvSandboxWorkerIsTheReExecdChild(t *testing.T) {
	inputs, keys := golden(t, 200)
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "bench", "reference.js"))
	if err != nil {
		t.Fatal(err)
	}
	p := srvPool(t, soakClock())
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	start := time.Now()
	b, err := p.Run(ctx, script.Job{Code: string(src), Inputs: inputs, Class: script.ClassConsumer})
	if err != nil {
		t.Fatalf("the job: %v", err)
	}
	for i, r := range b.Results {
		if r.Err != nil || r.Key != keys[i] {
			t.Fatalf("result %d: want %q, got %q (%v)", i, keys[i], r.Key, r.Err)
		}
	}
	if s := p.Stats(); s.Jobs != 1 || s.Deaths != 0 || s.Kills != 0 {
		t.Errorf("stats: %+v", s)
	}
	t.Logf("the srv binary as the worker: 200 results in %v (queued %v, spawned %v, in the slot %v)", time.Since(start), b.QueueWait, b.Spawn, b.Slot)
	if b.Warm || b.Spawn <= 0 {
		t.Errorf("the first job on a slot spawns: warm=%v spawn=%v", b.Warm, b.Spawn)
	}
}

// workerFootprint is the pool's warm worker as /proc shows it.
type workerFootprint struct {
	VmSizeKB uint64
	Threads  int
}

// workerFootprintNow finds the pool's ONE warm worker and answers its
// footprint. The pool's children are not exported, so the worker is
// found as this process's own child running the sandbox-worker
// subcommand of `bin`. (Linux; elsewhere there is no /proc, the answer
// is !ok, and the soak's other assertions stand alone.)
func workerFootprintNow(bin string) (workerFootprint, int, bool) {
	me := strconv.Itoa(os.Getpid())
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return workerFootprint{}, 0, false
	}
	for _, e := range entries {
		if _, err := strconv.Atoi(e.Name()); err != nil {
			continue
		}
		// audited — kernel pseudo-files of this process's own children,
		// named by their pids; no test input reaches the paths
		stat, err := os.ReadFile("/proc/" + e.Name() + "/stat")
		if err != nil {
			continue
		}
		// pid (comm) state ppid …: the parent follows the comm's ')'
		i := strings.LastIndexByte(string(stat), ')')
		if i < 0 {
			continue
		}
		fields := strings.Fields(string(stat)[i+1:])
		if len(fields) < 2 || fields[1] != me {
			continue
		}
		cmdline, err := os.ReadFile("/proc/" + e.Name() + "/cmdline")
		if err != nil || strings.Join(strings.Split(string(cmdline), "\x00"), " ") != bin+" "+script.WorkerSubcommand+" " {
			continue
		}
		status, err := os.ReadFile("/proc/" + e.Name() + "/status")
		if err != nil {
			continue
		}
		pid, _ := strconv.Atoi(e.Name())
		var s workerFootprint
		for _, line := range strings.Split(string(status), "\n") {
			f := strings.Fields(line)
			if len(f) < 2 {
				continue
			}
			switch f[0] {
			case "VmSize:":
				s.VmSizeKB, _ = strconv.ParseUint(f[1], 10, 64)
			case "Threads:":
				s.Threads, _ = strconv.Atoi(f[1])
			}
		}
		return s, pid, s.VmSizeKB > 0
	}
	return workerFootprint{}, 0, false
}

// haveProc says whether this host has the /proc the headroom oracle
// reads: this process's own status file answers (Linux). Where it does
// not, the soak's other assertions stand alone and the soak says so;
// where it does, a soak that sampled no life with two samples skips with
// its reading instead of passing (TestSrvSandboxWorkerWarmSoak).
func haveProc() bool {
	// audited: a kernel pseudo-file of this process; no test input
	// reaches the path
	b, err := os.ReadFile("/proc/self/status")
	return err == nil && len(b) > 0
}

// THE WARM SOAK on the real binary: the headroom oracle (internal/script's
// limits.go carries the measurement this pins). The reference detector
// over 40 alternating 100-result golden batches on ONE slot — the child
// is replaced only by its CPU retirement (the line at 1s), so the soak
// crosses several cold starts of THIS binary too. Not one worker may be
// lost and every key must be golden; and after every job /proc must show
// a warm worker that keeps the GC's soft heap line of its address-space
// bound FREE, grows by less than one heap arena within a life, and runs
// a fixed set of threads. (Before the fix, under the 1GiB bound, `just
// build`'s cgo-linked server binary lost 26 workers in 40 jobs to
// `runtime/cgo: pthread_create failed`, and greeted with 3MiB to spare.)
//
// THE JOB SIZE (fix-sandbox-soak-pins, ruling 4): a job's quiet-host CPU
// times sixteen must stay under half the retire line — the child enters
// a job under the 1s line, and 1s + the job must stay under the 2s hard
// CPU limit, so that no job a gate can see is killed by RLIMIT_CPU
// mid-job. The quiet-host figure is the recorded one (internal/script's
// soakLimits: ~0.3ms a key): a 100-result job ~30ms → ×16 = ~480ms <
// 500ms. (Measured on this host today, which had no quiet window:
// 0.7–0.9ms a key at a load of 17–19, 3.9–4.2 at 42–45 — up to
// fourteen times quiet.) The 500-result job it replaces cost ~150ms →
// 2.4s at sixteen: under fourteen burners (a host load of 20) job 2
// died to cpu_limit before it could retire.
//
// THE QUIET PRECONDITION of the creep oracle (openspec add-test-strategy,
// design 7.5 and 17.3 (c): ruling R6's shape; law L4's vacuous-pass
// class): the oracle reads ONE life job over job, so it needs a life with
// two samples. Under load every child may lawfully retire after its job
// (Spawns == Retired, Reused 0: the accounting invariant holds), and then
// there is no life to read: the soak SKIPS with its reading and never
// passes on that box. It used to log "no /proc on this host" there and
// pass: the retire-every-child mutant in internal/script's pool.go (runJob's
// `c.retiring` made always true) ran this soak green with no sample at
// all ($TMPDIR/ats-p-fix-flag-srv-soak-mutant.log, 2026-11-28); under the
// guard it skips (the fix round of 2026-11-28). The "no /proc" line is
// kept for a host that really has no /proc, probed on this process's own
// status file (haveProc).
func TestSrvSandboxWorkerWarmSoak(t *testing.T) {
	inputs, keys := golden(t, 1000)
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "bench", "reference.js"))
	if err != nil {
		t.Fatal(err)
	}
	bin := sandboxBinary(t)
	// the clock WIDE open (soakClock has the why): this soak asks about
	// the CEILING, not the slot, and at the defaults it read a clock
	// failure under host load as a ceiling one, a flake in the gate
	p := srvPool(t, soakClock())
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	type life struct {
		firstThreads int
		minVS, maxVS uint64
		maxThreads   int
		samples      int
	}
	lives := map[int]*life{}
	const jobs = 40
	const slice = 100 // one job's size (the job size paragraph above)
	proc := haveProc()
	for i := 0; i < jobs; i++ {
		part := (i % 2) * 500
		b, err := p.Run(ctx, script.Job{Code: string(src), Inputs: inputs[part : part+slice], Class: script.ClassConsumer})
		if err != nil {
			t.Fatalf("job %d: %v", i, err)
		}
		for j, r := range b.Results {
			if r.Err != nil || r.Key != keys[part+j] {
				t.Fatalf("job %d, result %d: want %q, got %q (%v)", i, j, keys[part+j], r.Key, r.Err)
			}
		}
		s, pid, ok := workerFootprintNow(bin)
		if !ok {
			continue // no worker (the job crossed the retire line) or no /proc
		}
		l := lives[pid]
		if l == nil {
			l = &life{firstThreads: s.Threads, minVS: s.VmSizeKB}
			lives[pid] = l
		}
		l.minVS = min(l.minVS, s.VmSizeKB)
		l.maxVS = max(l.maxVS, s.VmSizeKB)
		l.maxThreads = max(l.maxThreads, s.Threads)
		l.samples++
	}
	st := p.Stats()
	slots := uint64(p.Workers()) //nolint:gosec // G115: a pool's worker count is positive — NewPool floors a non-positive one at DefaultWorkers (pool.go)
	// THE ACCOUNTING INVARIANT (fix-sandbox-soak-pins, ruling 1 — the
	// reuse count it replaces was a quiet host's; the headroom law
	// below is untouched, that is the headroom fix's pin): every job ran
	// on a warm child or on a fresh one (Reused + Spawns == Jobs —
	// pool.go acquire, the only two ways into a slot); every fresh one is
	// a slot's one cold start or the replacement for a child the CPU
	// tally lawfully retired (Retired ≤ Spawns ≤ Retired + slots: a child
	// leaves the warm set only by that retirement, pool.go runJob, or by
	// a death — which the next acquire tallies, pool.go tallyDeath — so
	// a spawn nothing explains is a child that left untallied); nobody
	// died, nobody was killed. The warm path that ends a child after one
	// job cannot hide: the parent finds it dead while idle (acquire →
	// deadWhileIdle → tallyDeath → Deaths) and its replacement is a
	// spawn no retirement explains. Every key golden, above. Under load
	// every child may lawfully retire after its job (Spawns == Retired,
	// Reused 0) and the soak still holds.
	if st.Deaths != 0 || st.Kills != 0 ||
		st.Reused+st.Spawns != st.Jobs ||
		st.Retired > st.Spawns || st.Spawns > st.Retired+slots {
		t.Fatalf("the warm pool on the real binary: %+v, %d slots (every spawn explained by a lawful retirement; none lost)", st, slots)
	}
	// the host's load average beside the counts (the retirements scale
	// with it): /proc's, "?" where there is no /proc. Audited — a
	// kernel pseudo-file; no test input reaches the path.
	load := "?"
	if b, err := os.ReadFile("/proc/loadavg"); err == nil && len(strings.Fields(string(b))) > 0 {
		load = strings.Fields(string(b))[0]
	}
	t.Logf("the soak on the real binary: %d jobs, %d spawns, %d reused, %d retired (CPU), deaths %d, kills %d; load %s", st.Jobs, st.Spawns, st.Reused, st.Retired, st.Deaths, st.Kills, load)
	// a host without /proc (not Linux): the golden, death and accounting
	// assertions above ran; the address-space ones cannot
	if !proc {
		t.Log("no /proc on this host: the headroom assertions did not run")
		return
	}
	// THE QUIET PRECONDITION (the doc comment's): a life with two samples
	// for the creep oracle to read, or the soak skips with its reading.
	// The skip is the oracle's own (law L4): the retire-every-child
	// mutant in internal/script's pool.go lands here, where it used to
	// pass behind the "no /proc" line above.
	var mostSamples int
	for _, l := range lives {
		mostSamples = max(mostSamples, l.samples)
	}
	if mostSamples < 2 {
		t.Skipf("under load, not measurable here: no warm life with two samples, so the creep oracle cannot read; %d jobs of %d results, %d spawns, %d retired, %d reused, deaths %d, kills %d; %d worker lives sampled, at most %d job(s) on one (a child retiring after every job is lawful: the accounting above holds); the headroom assertions did not run", jobs, slice, st.Spawns, st.Retired, st.Reused, st.Deaths, st.Kills, len(lives), mostSamples)
	}
	// the headroom law and the growth bound: internal/script's warmSoak
	// states them with their numbers (one 64MiB heap arena and its
	// summaries may be reserved within a life)
	const arena = 80 << 10                          // kB
	const needFree = script.WorkerHeapSoft >> 10    // kB
	const boundKB = script.WorkerAddressSpace >> 10 // kB
	var tightest uint64
	for pid, l := range lives {
		// a worker cannot hold more than the kernel allows it: no wrap
		free := boundKB - min(l.maxVS, boundKB)
		if free < needFree {
			t.Errorf("worker %d reached %dMB of its %dMB address-space bound: %dMB left, under the GC's soft heap line (%dMB)", pid, l.maxVS>>10, boundKB>>10, free>>10, needFree>>10)
		}
		if grew := l.maxVS - l.minVS; grew > arena {
			t.Errorf("worker %d's address space grew %dMB job over job: the warm child is accumulating", pid, grew>>10)
		}
		if l.maxThreads > l.firstThreads+4 || l.maxThreads > 48 {
			t.Errorf("worker %d's thread count is not the runtime's fixed set: %d at first, %d at most", pid, l.firstThreads, l.maxThreads)
		}
		tightest = max(tightest, l.maxVS)
	}
	t.Logf("the soak on the real binary: %d jobs, %d spawns (retirements), deaths %d; warm worker address space at most %dMB of the %dMB bound (%dMB free); %d worker lives sampled, at most %d jobs on one", jobs, st.Spawns, st.Deaths, tightest>>10, boundKB>>10, (boundKB-tightest)>>10, len(lives), mostSamples)
}

// THE SLOT'S NUMBERS, on demand (TESTORAMA_SCRIPT_PERF=1 go test -run
// TestSrvSandboxWorkerSlotPercentiles ./cmd/testorama-srv): the reference
// detector over the spike's corpus in 500-result batches on the REAL
// binary — a cold slot, then the warm child — as quiet as the host gets,
// then under a load of five busy cores. Every key is checked against the
// golden, or the batch is not a clean one. Reports the spawn, the slot's
// p50/p99/max (the budget law's clock: it starts at the greeting), the
// batch's whole wall (spawn + slot: the consumer's latency), and
// results/s/core — one slot is one core's lane, as the spike measured.
// TESTORAMA_SCRIPT_PERF_REPORT=<file> also appends the report there (a
// passing test's log is not shown without -v).
func TestSrvSandboxWorkerSlotPercentiles(t *testing.T) {
	if os.Getenv("TESTORAMA_SCRIPT_PERF") == "" {
		t.Skip("on demand: TESTORAMA_SCRIPT_PERF=1")
	}
	var report io.Writer
	if path := os.Getenv("TESTORAMA_SCRIPT_PERF_REPORT"); path != "" {
		// audited — a harness writing its report where the operator who
		// opted in (TESTORAMA_SCRIPT_PERF_REPORT) points it; no test input
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // see the comment above
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = f.Close() }()
		report = f
	}
	say := func(format string, args ...any) {
		t.Logf(format, args...)
		if report != nil {
			_, _ = fmt.Fprintf(report, format+"\n", args...)
		}
	}
	inputs, keys := golden(t, 1000)
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "bench", "reference.js"))
	if err != nil {
		t.Fatal(err)
	}
	p := srvPool(t, script.Limits{})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	batches := [][]string{inputs[:500], inputs[500:]}
	run := func(i int) *script.Batch {
		part := i % 2
		b, err := p.Run(ctx, script.Job{Code: string(src), Inputs: batches[part], Class: script.ClassConsumer})
		if err != nil {
			t.Fatalf("batch %d: %v", i, err)
		}
		for j, r := range b.Results {
			if r.Err != nil || r.Key != keys[part*500+j] {
				t.Fatalf("batch %d, result %d: want %q, got %q (%v)", i, j, keys[part*500+j], r.Key, r.Err)
			}
		}
		return b
	}
	// scriptTime is the batch's time as the CHILD measured it (the sum of
	// its per-result walls, compile aside) — the script's own share of the
	// slot; the rest of the slot is the protocol and the parent's latency.
	scriptTime := func(b *script.Batch) time.Duration {
		var d time.Duration
		for _, r := range b.Results {
			d += r.Wall
		}
		return d
	}
	pct := func(ds []time.Duration, q float64) time.Duration {
		s := append([]time.Duration(nil), ds...)
		sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
		i := int(q * float64(len(s)))
		if i >= len(s) {
			i = len(s) - 1
		}
		return s[i]
	}
	const n = 30
	phase := func(name string) {
		var slot, whole, cpu, script_ []time.Duration
		spawns, rets := p.Stats().Spawns, p.Stats().Retired
		for i := 0; i < n; i++ {
			b := run(i)
			slot = append(slot, b.Slot)
			whole = append(whole, b.Spawn+b.Slot)
			cpu = append(cpu, b.CPU)
			script_ = append(script_, scriptTime(b))
		}
		st := p.Stats()
		load, _ := os.ReadFile("/proc/loadavg")
		say("%s — host load %s (as the phase ends) | script time (the child's own, Σ per-result) p50 %v p99 %v max %v | slot (parent-observed) p50 %v p99 %v max %v | whole (spawn+slot) p50 %v p99 %v max %v | cpu/batch p50 %v | %.0f results/s/core at p50 | spawns during the phase %d (retirements %d) | breaches %d kills %d deaths %d",
			name, strings.Fields(string(load))[0],
			pct(script_, .5).Round(time.Millisecond), pct(script_, .99).Round(time.Millisecond), pct(script_, 1).Round(time.Millisecond),
			pct(slot, .5).Round(time.Millisecond), pct(slot, .99).Round(time.Millisecond), pct(slot, 1).Round(time.Millisecond),
			pct(whole, .5).Round(time.Millisecond), pct(whole, .99).Round(time.Millisecond), pct(whole, 1).Round(time.Millisecond),
			pct(cpu, .5).Round(time.Millisecond),
			500/pct(slot, .5).Seconds(),
			st.Spawns-spawns, st.Retired-rets, st.BreachJobs, st.Kills, st.Deaths)
	}

	cold := run(0)
	say("COLD — the real binary's spawn (two execve) %v, then the 500-result batch in the slot %v (%.0f µs/result; the child's own script time %v)", cold.Spawn, cold.Slot, float64(cold.Slot.Microseconds())/500, scriptTime(cold))
	phase("WARM, as quiet as the host gets")

	// a load of five busy cores beside the slot: plain spins on pinned
	// threads, until `stop` flips
	var stop atomic.Bool
	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			runtime.LockOSThread()
			for !stop.Load() {
			}
		}()
	}
	time.Sleep(500 * time.Millisecond) // the burners take their cores
	phase("WARM, under a load of 5")
	stop.Store(true)
	wg.Wait()
}

func TestSrvSandboxWorkerEndsUnderItsLimits(t *testing.T) {
	p := srvPool(t, script.Limits{JobBudget: 300 * time.Millisecond, KillGrace: 300 * time.Millisecond})
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	// THE KILL: a native call no interrupt reaches; the parent's
	// SIGKILL follows the grace
	spin := `function key(r) { return [].reduce.call({ length: 1e9 }, function (a) { return 1; }); }`
	start := time.Now()
	b, err := p.Run(ctx, script.Job{Code: spin, Inputs: []string{"a", "b", "c"}, Class: script.ClassConsumer})
	if d := time.Since(start); d > 4*time.Second {
		t.Fatalf("the kill took %v: budget 300ms + grace 300ms", d)
	}
	if b == nil || !errors.Is(err, script.ErrDetectorBudget) {
		t.Fatalf("want the budget breach with the batch: %v / %v", b, err)
	}
	wantBreach(t, b.Results[0], script.KindKilled)
	wantBreach(t, b.Results[2], script.KindNotRun)

	// THE MEMORY CEILING: the runtime dies inside it
	b, err = p.Run(ctx, script.Job{Code: `function key(r) { return 'x'.repeat(1e9); }`, Inputs: []string{"a"}, Class: script.ClassConsumer})
	if b == nil || !errors.Is(err, script.ErrDetectorBudget) {
		t.Fatalf("want the budget breach with the batch: %v / %v", b, err)
	}
	wantBreach(t, b.Results[0], script.KindMemory)

	// a fresh child serves the next job
	b, err = p.Run(ctx, script.Job{Code: `function key(r) { return 'k:' + r; }`, Inputs: []string{"a"}, Class: script.ClassConsumer})
	if err != nil || b.Results[0].Key != "k:a" {
		t.Fatalf("the job after the deaths must run on a fresh child: %v / %v", b, err)
	}
	if s := p.Stats(); s.Jobs != 3 || s.Kills != 1 || s.Deaths != 1 {
		t.Errorf("stats: %+v", s)
	}
}

func TestSrvSandboxWorkerTakesNoArguments(t *testing.T) {
	_, stderr, code := runSrv(t, nil, "sandbox-worker", "extra")
	if code != 2 || !strings.Contains(stderr, "takes no arguments") {
		t.Errorf("exit %d, stderr:\n%s", code, stderr)
	}
}
