// reconcile: the case-layer drift guard entrypoint (openspec add-case-layer,
// spec 03 aggregate drift guard). Recomputes every case's aggregates, diffs
// them against the maintained rows, records the run — and reports drift
// without rewriting anything.
//
// Contract: one-shot mode prints the report and exits 0 on clean / 1 on
// drift (schedulers and CI can alert on the exit code); --repair re-runs
// maintenance on the drifted cases first (the upgrade backfill for
// pre-case-layer deployments and the sanctioned fix for drift) and exits 1
// when repairs were applied or drift remains; --watch runs the nightly
// loop (interval from --interval or TESTORAMA_RECONCILE_INTERVAL) and keeps
// running across transient errors. Dispatched from main.go's `reconcile`
// case.
package full

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/pflag"

	testcase "github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
)

// reconcileOpts carries `admin reconcile`'s flags.
type reconcileOpts struct {
	watch    bool
	repair   bool
	interval time.Duration
	epsilon  float64
	detail   int
	jsonOut  bool
}

// reconcileFlags registers reconcile's flags (pflag).
func reconcileFlags(fs *pflag.FlagSet) *reconcileOpts {
	o := &reconcileOpts{}
	fs.BoolVarP(&o.watch, "watch", "w", false, "run continuously on the reconcile interval (the nightly job)")
	fs.BoolVar(&o.repair, "repair", false, "before reporting, re-run maintenance on drifted cases (the upgrade backfill: run once when upgrading a pre-case-layer deployment; exit 1 when repairs were applied)")
	fs.DurationVar(&o.interval, "interval", 0, "reconcile interval for --watch (default $TESTORAMA_RECONCILE_INTERVAL or 24h)")
	fs.Float64Var(&o.epsilon, "epsilon", testcase.DefaultEpsilon, "drift tolerance for the flaky ratio")
	fs.IntVarP(&o.detail, "detail", "d", 50, "drift entries printed and persisted per run")
	fs.BoolVarP(&o.jsonOut, "json", "j", false, "machine output: the reconcile Report as one JSON document")
	return o
}

func reconcileCmd(args []string) error {
	fs := pflag.NewFlagSet("admin reconcile", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	o := reconcileFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama admin reconcile [--repair] [--watch] [flags]",
		"testorama admin reconcile --json",
		"testorama admin reconcile --repair   # upgrade backfill, then re-run to confirm")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("reconcile takes no positional arguments")
	}
	watch, repair, interval, epsilon, detail, jsonOut := &o.watch, &o.repair, &o.interval, &o.epsilon, &o.detail, &o.jsonOut

	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		return err
	}

	iv := *interval
	if iv == 0 {
		if iv, err = testcase.IntervalFromEnv(); err != nil {
			return err
		}
	}
	m := testcase.NewMaintainer(d, slog.Default())

	if *repair {
		if *watch {
			return fmt.Errorf("--repair is a one-shot mode and cannot be combined with --watch (the watch loop is report-only by design)")
		}
		rep, repaired, rerr := m.Repair(ctx, *epsilon, *detail)
		if rerr != nil {
			return rerr
		}
		printReconcileReport(rep, *jsonOut)
		if repaired > 0 {
			fmt.Printf("repair: rewrote %d case aggregates (no events fired; updated_reason='repair')\n", repaired)
			return fmt.Errorf("reconcile --repair: %d case aggregates backfilled — re-run to confirm clean", repaired)
		}
		if rep.Status == "drift" {
			return fmt.Errorf("case aggregate drift persists after repair: %d of %d cases", rep.CasesDrifted, rep.CasesChecked)
		}
		return nil
	}

	if !*watch {
		rep, rerr := m.Reconcile(ctx, *epsilon, *detail)
		if rerr != nil {
			return rerr
		}
		printReconcileReport(rep, *jsonOut)
		if rep.Status == "drift" {
			return fmt.Errorf("case aggregate drift: %d of %d cases (report-only; aggregates not rewritten)",
				rep.CasesDrifted, rep.CasesChecked)
		}
		return nil
	}
	fmt.Fprintf(os.Stderr, "testorama: reconcile watch (interval %s, epsilon %g)\n", iv, *epsilon)
	return m.RunLoop(ctx, iv, *epsilon)
}

func printReconcileReport(rep *testcase.Report, jsonOut bool) {
	if jsonOut {
		jsonEncode(cli.New(os.Stdout).Writer(), rep)
		return
	}
	ui := cli.New(os.Stdout)
	fmt.Printf("reconcile %s: %d cases checked, %d drifted (epsilon %g, %.3fs)\n",
		ui.Status(rep.Status), rep.CasesChecked, rep.CasesDrifted, rep.Epsilon,
		float64(rep.FinishedAt-rep.StartedAt)/1000)
	if rep.MaxFlakyPctDelta > 0 {
		fmt.Printf("  max flaky_pct delta: %g\n", rep.MaxFlakyPctDelta)
	}
	for _, d := range rep.Drift {
		b, _ := json.Marshal(d)
		fmt.Printf("  drift: %s\n", string(b))
	}
}
