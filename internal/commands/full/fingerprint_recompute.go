// fingerprint-recompute: the typed fingerprint seeding pass (openspec
// add-fingerprint-types — the flip-law FOLD pass retired with it).
// The typed world stores every type's hash per failing result at
// ingest and claims every type on each member gain, so a match_type
// flip changes MATCHING only and owes no backfill. What this command
// still heals, for rows born before the typed world: the builtin
// facts of failing results that lack them (pass A) and the every-type
// registry claims for existing defect members (pass B).
//
// Idempotent by construction (re-running seeds nothing), chunked, one
// transaction per chunk. Dispatched from `testorama admin
// fingerprint-recompute` (the defect-backfill reconcile pattern:
// one-shot ops command, --json for schedulers).
package full

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/triage"
)

// fpBackfillOpts carries `admin fingerprint-recompute`'s flags.
type fpBackfillOpts struct {
	project string
	chunk   int
	jsonOut bool
}

// fpBackfillFlags registers fingerprint-recompute's flags (pflag).
func fpBackfillFlags(fs *pflag.FlagSet) *fpBackfillOpts {
	o := &fpBackfillOpts{}
	fs.StringVarP(&o.project, "project", "p", "", "limit the seeding to one project (default: every project)")
	fs.IntVar(&o.chunk, "chunk", triage.FingerprintChunkDefault, fmt.Sprintf("rows per transaction (1-%d)", triage.FingerprintChunkMax))
	fs.BoolVarP(&o.jsonOut, "json", "j", false, "machine output: the FingerprintBackfillReport as one JSON document")
	return o
}

func fingerprintRecomputeCmd(args []string) error {
	fs := pflag.NewFlagSet("testorama admin fingerprint-recompute", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	o := fpBackfillFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama admin fingerprint-recompute [--project <id>] [--chunk N] [flags]",
		"testorama admin fingerprint-recompute --json",
		"testorama admin fingerprint-recompute --project demo   # one project, then re-run to confirm 0 seeded")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("fingerprint-recompute takes no positional arguments")
	}
	if o.chunk <= 0 || o.chunk > triage.FingerprintChunkMax {
		return commands.UsageErr("fingerprint-recompute: --chunk must be 1-%d", triage.FingerprintChunkMax)
	}

	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	ctx := context.Background()

	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		return err
	}

	settings, serr := triage.LoadSettings(cfg.ConfigDir)
	if serr != nil {
		return serr
	}
	svc := triage.NewService(d, settings)
	rep, berr := svc.BackfillFingerprints(ctx, o.project, o.chunk)
	if berr != nil {
		return berr
	}
	printFingerprintReport(rep, o.jsonOut)
	return nil
}

func printFingerprintReport(rep *triage.FingerprintBackfillReport, jsonOut bool) {
	if jsonOut {
		jsonEncode(cli.New(os.Stdout).Writer(), rep)
		return
	}
	ui := cli.New(os.Stdout)
	fmt.Printf("fingerprint-recompute %s: %d failing result(s) scanned, %d fact row set(s) seeded; %d member occurrence(s) scanned, %d every-type claim set(s) written (%d chunk(s), %.3fs)\n",
		ui.Status("done"), rep.ResultsScanned, rep.FactsSeeded, rep.MembersScanned, rep.ClaimsSeeded, rep.Chunks,
		float64(rep.FinishedAt-rep.StartedAt)/1000)
	fmt.Printf("  effective matching type: %s (a flip changes matching only, never storage)\n",
		rep.EffectiveMatchType)
}
