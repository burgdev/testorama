// Command audit is the scale-audit harness (openspec
// scale-audit-generator, task 1): it builds the server + the synthetic
// generator, boots a SCRATCH server (fresh sqlite + fs storage under
// $TMPDIR — NEVER the demo's state), seeds the three generator shapes,
// then runs timed HTTP probes over the hot surfaces and direct-SQL
// EXPLAIN/timing probes against the scratch database. One command seeds
// + probes + prints the tables (openspec/changes/scale-audit-generator/
// evidence.md carries the published numbers).
//
// Usage (from the repo root; vocabulary law applies — testrun/testcase):
//
//	go run ./examples/synthetic/audit                 # full run: seed + probe + report
//	go run ./examples/synthetic/audit -skip-seed      # re-probe an existing scratch dir
//	go run ./examples/synthetic/audit -only defects   # filter probe groups by substring
//
// The harness never touches .demo/ and never writes outside its scratch
// dir (default $TMPDIR/testorama-audit; -keep preserves it).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "audit: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	fs := flag.NewFlagSet("audit", flag.ContinueOnError)
	repo := fs.String("repo", ".", "repo root (the module with cmd/testorama + examples/synthetic/gen)")
	dir := fs.String("dir", "", "scratch root (default $TMPDIR/testorama-audit)")
	project := fs.String("project", "synthetic", "the audit project (auto-minted on first push)")
	port := fs.Int("port", 0, "scratch server port (0 = pick a free one)")
	reps := fs.Int("reps", 5, "timed repetitions per HTTP probe (plus 1 warmup)")
	keep := fs.Bool("keep", false, "keep the scratch dir at the end (default: remove on success)")
	skipBuild := fs.Bool("skip-build", false, "reuse previously built scratch binaries")
	skipSeed := fs.Bool("skip-seed", false, "skip generation+upload (probe the existing scratch state)")
	only := fs.String("only", "", "filter probe groups by substring (ingest|report|defects|lists|gc|explain)")
	seriesRuns := fs.Int("series-runs", 6, "testruns in the recurring-defect series shape")
	tiny := fs.Bool("tiny", false, "dev mode: tiny shapes (fast harness self-check; NOT a valid audit)")
	timeout := fs.Duration("timeout", 20*time.Minute, "budget for one seeded ingest (upload/live)")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}

	ctx := context.Background()
	h, err := newHarness(ctx, *repo, *dir, *project, *port, *reps, *timeout)
	if err != nil {
		return err
	}

	if !*skipBuild || !h.built() {
		if err := h.build(ctx); err != nil {
			return err
		}
	}
	if err := h.startServer(ctx); err != nil {
		return err
	}
	defer h.stopServer()

	a := &audit{h: h, seriesRuns: *seriesRuns, ingestCtxTimeout: *timeout, tiny: *tiny}
	if !*skipSeed {
		if err := a.seed(ctx); err != nil {
			return err
		}
	} else {
		if err := a.adopt(ctx); err != nil { // discover run ids from the existing state
			return err
		}
	}
	if err := a.probeWithExplain(ctx, *only); err != nil {
		return err
	}
	a.render(os.Stdout, *dir)
	if err := h.writeJSON(ctx, a.snapshot()); err != nil {
		return err
	}
	if !*keep {
		h.cleanup()
	}
	fmt.Printf("\naudit: %d/%d budgets PASS — scratch %s (kept: %v)\n",
		a.passCount(), a.budgetCount(), h.dir, *keep)
	return nil
}
