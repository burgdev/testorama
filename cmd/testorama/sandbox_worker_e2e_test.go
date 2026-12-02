package main

// THE SHIPPED BINARY OWNS THE WORKER ARM (add-js-detector-runtime): the
// JS detector runtime re-execs os.Executable() with `sandbox-worker`
// (internal/script/child.go DefaultWorkerCommand). cmd/testorama-srv
// carried the arm first; `bin/testorama serve` — the binary everyone
// runs — did not, so every preview was a 503 "unknown subcommand" (the
// S5 GUI lane found it live). This pin builds the SHIPPED binary the
// way the release ships it (static, CGO_ENABLED=0 — .goreleaser.yml and
// the Dockerfile) and runs the reference detector over the spike's
// golden keys THROUGH ITS OWN ARM, cold and then warm, pass after pass
// (the preview's shape): the arm is here, and the warm path through
// THIS binary's arm serves. The arm can never silently leave again.
//
// NOT THIS PIN'S — the address-space headroom: the static binary never
// lost a worker, not even under the old 1GiB bound (internal/script/
// limits.go's measurement: 0 in 40), so this soak was green before the
// headroom fix. The headroom is pinned where it can fail — cmd/
// testorama-srv's TestSrvSandboxWorkerWarmSoak (its free-headroom
// assertion fails at 1GiB) and internal/script's cgo-linked soak,
// TestPoolWarmSoakHoldsItsHeadroomInACgoBuild. A worker lost HERE is a
// broken warm path, not a tight ceiling.
//
// The build is the toolchain compiling this package's own sources —
// no test input reaches it.

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/script"
)

var staticBin struct {
	once sync.Once
	dir  string // the temp dir the binary is built in; TestMain removes it
	path string
	err  error
}

// TestMain removes the temp dirs the package's tests build their binaries
// in — tens of MB left in TMPDIR on every run otherwise: this file's
// static binary, and the e2e harness's own build (e2e_test.go
// testoramaBin, whose directory is recorded in e2eBuild.dir before its
// build, so a FAILED build is removed too: at HEAD it was recorded only
// as e2eBuild.bin, empty on that path, and the directory stayed).
// (cmd/testorama-srv's sandbox_worker_test.go does the same for its
// binary.)
//
// The plugin TestMain's shape (internal/plugin/host_test.go): the exit
// code is computed first and each directory removed before os.Exit (a
// deferred RemoveAll never runs past os.Exit), whenever it is non-empty;
// a failed removal is this run's own failure, not a warning, and fails
// it. Every exit path OF THIS FUNCTION is covered; a SIGKILL (the
// harness's test timeout) can run nothing, and that is the one exit no
// code can clean up after.
func TestMain(m *testing.M) {
	code := m.Run()
	for _, dir := range []string{staticBin.dir, e2eBuild.dir} {
		if dir == "" {
			continue
		}
		if err := os.RemoveAll(dir); err != nil {
			fmt.Fprintf(os.Stderr, "e2e TestMain: removing %s: %v\n", dir, err)
			if code == 0 {
				code = 1 // a leak of this main's own directories is its failure, not a warning
			}
		}
	}
	os.Exit(code)
}

// staticTestoramaBin builds the shipped flavor: static, the recipe's
// flags. (The plain e2e build, testoramaBin, is what `just build`
// makes — cgo-linked wherever a C compiler is. Under the old 1GiB
// address-space bound that link mode could not keep a worker alive;
// internal/script's cgo-linked warm soak pins it. This pin is the
// shipped flavor's.)
func staticTestoramaBin(t *testing.T) string {
	t.Helper()
	staticBin.once.Do(func() {
		dir, err := os.MkdirTemp("", "testorama-static-bin-")
		if err != nil {
			staticBin.err = err
			return
		}
		staticBin.dir = dir
		bin := filepath.Join(dir, "testorama")
		cmd := exec.CommandContext(t.Context(), "go", "build", "-trimpath", //nolint:gosec // audited — this package's own sources; see the file header
			"-ldflags=-s -w", "-o", bin, ".")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=0")
		if out, err := cmd.CombinedOutput(); err != nil {
			staticBin.err = err
			t.Logf("static build failed: %v\n%s", err, out)
			return
		}
		staticBin.path = bin
	})
	if staticBin.err != nil {
		t.Fatalf("build the static binary: %v", staticBin.err)
	}
	return staticBin.path
}

// readGolden reads the spike's recorded goja keys through the engine's
// exported reader (internal/script/golden.go — one reader for the
// engine tests, the srv package, and this pin).
func readGolden(t *testing.T, n int) (inputs, keys []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "testdata", "goja_golden.bin.gz"))
	if err != nil {
		t.Fatal(err)
	}
	all, allKeys, err := script.LoadGoldenBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) < n {
		t.Fatalf("golden has %d records, want %d", len(all), n)
	}
	return all[:n], allKeys[:n]
}

// loadavg is the host's 1-minute load average as /proc shows it (the
// soak's CPU cost per job scales with it — see the warm loop); "?"
// where there is no /proc.
func loadavg() string {
	b, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return "?"
	}
	return strings.Fields(string(b))[0]
}

func TestShippedBinaryOwnsTheSandboxWorkerArm(t *testing.T) {
	inputs, keys := readGolden(t, 200)
	src, err := os.ReadFile(filepath.Join("..", "..", "internal", "script", "bench", "reference.js"))
	if err != nil {
		t.Fatal(err)
	}
	bin := staticTestoramaBin(t)
	// the argv law: the arm refuses arguments, by name (never "unknown subcommand")
	if out, err := exec.Command(bin, script.WorkerSubcommand, "extra").CombinedOutput(); err == nil || //nolint:gosec // G204: the suite's own binary under test (testoramaBin) with the worker subcommand of this package's own script package and a constant argument (fix-lint-gosec, R-LG-6)
		!strings.Contains(string(out), "sandbox-worker takes no arguments") {
		t.Fatalf("the arm must refuse arguments by name: err=%v out=%s", err, out)
	}
	// the clock WIDE open, as the srv sibling soak has it (cmd/testorama-srv's
	// TestSrvSandboxWorkerWarmSoak): this pin asks about the ARM and the warm
	// child, not the slot — at the defaults (a 250ms job budget, a 100ms
	// result wall) a loaded host reads a clock failure as a lost child
	// (oracle-sweep.md §7 recorded it red: "170 of 200 … slot budget is
	// spent", and eleven batches are eleven exposures). The slot's own
	// numbers are pinned elsewhere (TestSrvSandboxWorkerSlotPercentiles).
	// The regex match timeout too (2s): it is a WALL clock, and at a host
	// load of 50+ a lawful pattern in reference.js was refused mid-match
	// (fix-sandbox-soak-pins); this soak proves no regex oracle — the
	// adversarial list pins it at its default.
	p, err := script.NewPool(script.Options{Workers: 1,
		Limits:        script.Limits{JobBudget: 30 * time.Second, ResultWall: 10 * time.Second, KillGrace: 10 * time.Second, MatchTimeout: 2 * time.Second},
		WorkerCommand: []string{bin, script.WorkerSubcommand}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	// THE WORKLOAD, SIZED FOR A BUSY HOST (fix-sandbox-soak-pins, ruling
	// 4): eleven jobs, each a rotating slice of twenty of the 200 golden
	// keys — job i takes keys [20i, 20i+20), the eleventh wrapping round
	// to the first slice — so the eleven jobs between them verify every
	// key (asserted below: the union of the slices is the golden set),
	// while a job's quiet-host CPU stays small. The quiet-host figure is
	// the recorded one (internal/script's soakLimits: ~0.3ms a key —
	// 0.5–0.9ms at a host load of 3.7): a 200-result job ~60ms, a 20-key
	// slice ~6ms; sixteen times that is ~96ms against half the retire
	// line (500ms). (Measured on this host today, which had no quiet
	// window: 14–18ms per 20-key job at a load of 17–19, 74–95ms at
	// 42–45 — up to sixteen times quiet.) The child enters a job under
	// the 1s retire line, and 1s + 16 × 6ms stays under the 2s hard CPU
	// limit: no job a gate can see is killed by RLIMIT_CPU mid-job. (The
	// old 200-result job: 60ms × 16 = 960ms, so 1.96s against the 2s
	// limit: near the limit, which is why it is sliced.)
	const per = 20
	slice := func(i int) (in, want []string, idx []int) {
		start := (i * per) % len(inputs)
		for k := 0; k < per; k++ {
			j := (start + k) % len(inputs)
			in, want, idx = append(in, inputs[j]), append(want, keys[j]), append(idx, j)
		}
		return in, want, idx
	}
	covered := make([]bool, len(inputs))
	serve := func(i int) {
		in, want, idx := slice(i)
		b, err := p.Run(ctx, script.Job{Code: string(src), Inputs: in, Class: script.ClassConsumer})
		if err != nil {
			t.Fatalf("job %d through the shipped binary's arm: %v", i, err)
		}
		if len(b.Results) != len(in) {
			t.Fatalf("job %d: %d answers for %d keys", i, len(b.Results), len(in))
		}
		for k, r := range b.Results {
			if r.Err != nil || r.Key != want[k] {
				t.Fatalf("job %d, key %d: want %q, got %q (%v)", i, idx[k], want[k], r.Key, r.Err)
			}
			covered[idx[k]] = true
		}
	}
	// …and the WARM child serves pass after pass, the preview's shape —
	// the warm path through this binary's arm: job 0 on the child that
	// greeted, ten more on it, every key golden, no worker lost. (A CPU
	// retirement would replace the child lawfully: the child retires at
	// 1s of CPU, and a 20-key slice costs ~6ms of it on a quiet host —
	// but several times that under load (measured: 180–260ms per 200 keys
	// at a host load of 20 on 20 cores, ~390–980ms at 24–27, more at 50), so
	// under load the line is still crossed. The pin below is an
	// accounting, not a count.)
	for i := 0; i < 11; i++ {
		serve(i)
	}
	// every golden key verified across the eleven slices (ruling 4: the
	// smaller jobs must not cost coverage)
	var missing []int
	for j, c := range covered {
		if !c {
			missing = append(missing, j)
		}
	}
	if len(missing) != 0 {
		t.Errorf("the eleven slices must cover all %d golden keys; %d never verified: %v", len(covered), len(missing), missing)
	}
	// THE ACCOUNTING INVARIANT (fix-sandbox-soak-pins, ruling 1 — the
	// reuse COUNT this replaces was a quiet host's): every job ran on a
	// warm child or on a fresh one (Reused + Spawns == Jobs — pool.go
	// acquire, the only two ways into a slot); every fresh one is a
	// slot's one cold start or the replacement for a child the CPU tally
	// lawfully retired (Retired ≤ Spawns ≤ Retired + slots: a child
	// leaves the warm set only by that retirement, pool.go runJob, or by
	// a death — which the next acquire tallies, pool.go tallyDeath — so
	// a spawn nothing explains is a child that left untallied); nobody
	// died, nobody was killed. The warm path that ends a child after one
	// job cannot hide: the parent finds it dead while idle (acquire →
	// deadWhileIdle → tallyDeath → Deaths) and its replacement is a
	// spawn no retirement explains. Every key golden, above. On a quiet
	// host this reads Spawns 1, Retired 0, Reused 10 — the old floor;
	// under load every child may lawfully retire after its job (Spawns
	// == Retired, Reused 0) and the soak still holds. (Over-retirement
	// itself is not this pin's: the retire line is pinned in process —
	// TestChildRetiresAtHalfItsCPUAllowance,
	// TestPoolRetiresAWarmChildAtItsCPUAllowance.)
	s := p.Stats()
	slots := uint64(p.Workers()) //nolint:gosec // G115: a pool's worker count is positive — NewPool floors a non-positive one at DefaultWorkers (pool.go)
	if s.Jobs != 11 || s.Deaths != 0 || s.Kills != 0 ||
		s.Reused+s.Spawns != s.Jobs ||
		s.Retired > s.Spawns || s.Spawns > s.Retired+slots {
		t.Errorf("stats: %+v, %d slots (every spawn explained by a lawful retirement; none lost)", s, slots)
	}
	t.Logf("the soak on the shipped binary: %d jobs, %d spawns, %d reused, %d retired (CPU), deaths %d, kills %d; load %s", s.Jobs, s.Spawns, s.Reused, s.Retired, s.Deaths, s.Kills, loadavg())
}
