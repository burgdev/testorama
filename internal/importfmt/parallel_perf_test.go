// parallel_perf_test.go — the perf smoke that justifies the change
// (openspec add-import-parallel): ~2k files over an httptest listing
// with 20ms artificial per-file latency. Serial floor = 2000 × 20ms =
// 40s (the shape of the user's 23-minute LAN import); the pooled walk
// at the default 6 workers must land under a LOAD-HONEST budget with
// real concurrency observed server-side.
//
// BUDGET (the B6 rework, measured 2026-11-12 on the lane box —
// i7-1280P, 20 cores): the old flat 8s had zero headroom — it breached
// at 8.57s when ≥3 lanes ran race suites concurrently. Decomposition
// (elapsed = delivered/workers + residual, residual = client-side
// scheduling cost the server cannot see):
//
//	shape                        norace elapsed   race elapsed   delivered
//	idle box                     7.05–7.35s        8.48s          ~41s
//	+3 race-suite lanes          7.19s             9.12s          ~41s
//	full-battery shape           8.57s (proposal)  10.57s         ~41s
//	compile-storm contaminated   —                 12.86s         ~41s
//	FULL battery + conc. lanes   —                 19.06s         44.5s
//	GOMAXPROCS=2 (idle)          7.11s             7.66s          ~41s
//
// Findings: (1) DELIVERED service time is stable at ~41s ±2% in the
// focused-lane shapes (~44.5s under the full battery — the sleeps
// overshoot there too, and the delivered-derived base absorbs it);
// (2) ALL inflation is the client-side residual, swinging 0.24s →
// ~1.8s (norace) and 1.6s → 11.6s (race: the full battery racing
// every package at once plus concurrent lanes — the catchup world
// the smoke lives in) with machine load; (3) GOMAXPROCS does not
// matter (sleep-bound work) — CPU contention from OTHER processes is
// the entire load factor.
//
// So the budget is derived from the run's OWN measured delivered
// service: budget = delivered/workers × overhead + slack (per-build
// constants in the two tagged files), so a slower box or inflated
// sleeps grow the budget with the work genuinely delivered, while the
// additive slack absorbs the scheduler residual at its measured
// worst. A hard cap (delivered × capFactor/workers) keeps even a
// pathological delivered from letting a ≤2-worker collapse pass. The
// POOL-SHAPE net (max in-flight, load-immune — it is sleep-bound) is
// the sharp detector for degraded widths; the wall-clock budget is
// the honest end-to-end floor: the slack is load-scaled (norace 2s +
// 8s/unit, race 5s + 24s/unit of ambient load above the quiet
// fraction, factor capped at 1.0), so the worst measured race shape
// (19.06s, loaded box) passes with margin while an idle 2-worker
// collapse (delivered/2 + idle residual ≈ 22.1s vs the ~13.5s quiet
// race budget) still reds. Under saturating load the hard cap
// (norace 2.5, race 4.2 × delivered/workers) bounds the budget; a
// 2-worker collapse there is carried by the max-in-flight net.

package importfmt

import (
	"net/http/httptest"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The budget constants, set by the two build-tagged init files (race /
// !race) — the value, not a function, so the tagged files declare no
// duplicate symbol (same pattern the old flat budget used).
var (
	// perfSmokeOverhead multiplies the delivered/workers base: the
	// proportional client-side cost the server-side accounting cannot
	// see (idle measured ~1.07× norace, ~1.24× race).
	perfSmokeOverhead float64
	// perfSmokeSlackBase is the quiet-box additive allowance (covers
	// the full battery racing every package at once with no other
	// lanes: race residual measured ~3.7s, norace ~1.8s worst).
	perfSmokeSlackBase time.Duration
	// perfSmokeSlackPerUnit is the additive allowance per unit of
	// ambient load factor ABOVE the quiet fraction — the measured
	// residual slope (race: 4s at loadavg 13/20 → 14.7s at 18/20).
	perfSmokeSlackPerUnit time.Duration
	// perfSmokeFactorCap bounds the load factor the slack will chase;
	// beyond it the wall budget stops widening and the max-in-flight
	// net carries collapse detection (documented design point).
	perfSmokeFactorCap float64
	// perfSmokeCapFactor bounds the budget to capFactor/workers of the
	// delivered service time, so small-scale collapsed walks (the
	// red-probe) always red and a pathologically inflated delivered
	// cannot buy unbounded headroom.
	perfSmokeCapFactor float64
)

func TestImportPerfSmoke2000Files(t *testing.T) {
	const (
		files = 2000
		perRp = 20 * time.Millisecond
	)
	workers := DefaultImportConcurrency
	m := newMemListing(files, func(string) time.Duration { return perRp })
	srv := httptest.NewServer(m.handler(t))
	t.Cleanup(srv.Close)

	start := time.Now()
	order := emissionOrder(t, srv.URL, workers)
	elapsed := time.Since(start)

	if len(order) != files {
		t.Fatalf("emitted %d files, want %d", len(order), files)
	}
	// The pool-shape net: with sleep-bound fetches, a healthy
	// workers-wide pool keeps (at least) workers-1 fetches in flight at
	// some point regardless of machine load — a degraded width or a
	// collapsed pool cannot fake this. Observed max is exactly
	// `workers` in every measured shape, including GOMAXPROCS=2 and
	// under multi-lane race load.
	if mx := m.maxInflight(); mx < workers-1 {
		t.Fatalf("max concurrent file fetches = %d, want >= %d (pool degraded — the wall budget alone no longer pins this)",
			mx, workers-1)
	}
	serial := time.Duration(files) * perRp
	delivered := m.deliveredService()
	budget := perfSmokeBudgetFor(t, delivered, workers)
	if elapsed > budget {
		t.Fatalf("pooled import of %d files @%v each took %v (budget %v; delivered %v /%d workers, residual %v, ambient load factor %.2f; serial floor %v)",
			files, perRp, elapsed, budget, delivered, workers, elapsed-delivered/time.Duration(workers), ambientLoadFactor(), serial)
	}
	t.Logf("perf smoke: %d files @%v latency — pooled(%d) %v vs serial floor %v (%.1fx), delivered %v, residual %v, budget %v (load factor %.2f), max in-flight %d",
		files, perRp, workers, elapsed, serial,
		float64(serial)/float64(elapsed), delivered, elapsed-delivered/time.Duration(workers), budget, ambientLoadFactor(), m.maxInflight())
}

// TestPerfSmokeBudgetRedsOnSerialWalk is the smoke's teeth probe (the
// red-probe discipline the battery follows elsewhere): a walk whose
// pool width has collapsed to 1 — the exact regression class the smoke
// exists to catch — must exceed the SAME delivered-derived budget the
// smoke applies at the nominal width, even at a small fixture scale
// where the additive slack is proportionally largest.
func TestPerfSmokeBudgetRedsOnSerialWalk(t *testing.T) {
	const (
		files = 200
		perRp = 20 * time.Millisecond
	)
	workers := DefaultImportConcurrency
	m := newMemListing(files, func(string) time.Duration { return perRp })
	srv := httptest.NewServer(m.handler(t))
	t.Cleanup(srv.Close)

	start := time.Now()
	emissionOrder(t, srv.URL, 1) // width collapsed: the regression shape
	elapsed := time.Since(start)
	delivered := m.deliveredService()

	if mx := m.maxInflight(); mx > 1 {
		t.Fatalf("serial-walk probe observed %d concurrent fetches, want 1", mx)
	}
	// The budget the smoke would apply, computed from THIS run's
	// delivered work at the NOMINAL width the production default
	// promises. A collapsed pool takes ~delivered (not delivered/6) —
	// it must exceed the budget by construction.
	budget := perfSmokeBudgetFor(t, delivered, workers)
	if elapsed <= budget {
		t.Fatalf("serial walk %v did NOT exceed the smoke budget %v (delivered %v, workers %d) — the budget is toothless",
			elapsed, budget, delivered, workers)
	}
}

// perfSmokeBudgetFor derives the load-honest budget from the
// delivered service time and the ambient machine load (see the file
// header for the measurement table):
//
//	budget = delivered/workers × overhead + slack(load)
//	slack(load) = slackBase + slackPerUnit × clamp(loadFactor, 0, factorCap)
//	loadFactor  = max(0, loadavg1m/ncores − quietFraction)
//
// The overhead factor covers the proportional client cost (idle
// norace runs at ~1.07× the delivered/6 floor, race at ~1.24×). The
// slack's BASE covers the quiet-box full battery (race residual ~3.7s
// measured; base 5s); the per-unit term is the measured residual
// slope with machine load (race: ~4s residual at loadavg ~13/20 →
// 14.7s at 18/20 — the run-queue blowup past saturation), and the
// factor cap bounds the slack so even at max load the budget stays
// below a collapsed walk — with the caveat that under heavy load the
// WALL budget's collapse detection degrades to the max-in-flight net
// by design (see TestImportPerfSmoke2000Files). A hard cap at
// delivered × capFactor/workers keeps small-scale collapsed walks
// (the red-probe) red and a pathologically inflated delivered honest.
func perfSmokeBudgetFor(t *testing.T, delivered time.Duration, workers int) time.Duration {
	t.Helper()
	base := time.Duration(float64(delivered) / float64(workers) * perfSmokeOverhead)
	factor := min(max(ambientLoadFactor()-perfSmokeQuietFraction, 0), perfSmokeFactorCap)
	slack := perfSmokeSlackBase + time.Duration(float64(perfSmokeSlackPerUnit)*factor)
	budget := base + slack
	if capped := time.Duration(float64(delivered) * perfSmokeCapFactor / float64(workers)); budget > capped {
		budget = capped
		t.Logf("budget capped: base %v + slack %v (load factor %.2f) capped to %v (delivered %v)", base, slack, ambientLoadFactor(), capped, delivered)
	}
	return budget
}

// perfSmokeQuietFraction is the ambient-load fraction (of ncores)
// below which the box counts as quiet — the lane box idles at
// loadavg 3–5 on 20 cores (browser/IDE), and that idle residual is
// already inside the slack base.
const perfSmokeQuietFraction = 0.2

// ambientLoadFactor reads the 1-minute load average as a fraction of
// the core count (1.0 = exactly saturated). Non-Linux or unreadable
// → 0 (quiet assumption — the flat-budget posture, documented).
func ambientLoadFactor() float64 {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return 0
	}
	load, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return 0
	}
	return load / float64(runtime.NumCPU())
}
