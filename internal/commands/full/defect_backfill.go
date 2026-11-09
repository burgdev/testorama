// defect-backfill: the triage history backfill (openspec
// add-defect-view-refactoring, DATA BUG B2). Replays the defect
// matcher's attach tiers over historical failed/broken results so
// occurrences materialize without re-upload — the upgrade path for
// deployments whose defects predate the ingest stamp (B1).
//
// Idempotent by construction: occurrences are keyed (defect_id,
// result_id), result stamps are guarded on the empty column — re-runs
// attach nothing and make no events. Dispatched from `testorama admin
// defect-backfill` (the reconcile pattern: one-shot ops command, --json
// for schedulers).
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

// backfillOpts carries `admin defect-backfill`'s flags.
type backfillOpts struct {
	project string
	chunk   int
	jsonOut bool
}

// backfillFlags registers defect-backfill's flags (pflag).
func backfillFlags(fs *pflag.FlagSet) *backfillOpts {
	o := &backfillOpts{}
	fs.StringVarP(&o.project, "project", "p", "", "limit the scan to one project (default: every project)")
	fs.IntVar(&o.chunk, "chunk", triage.BackfillChunkDefault, fmt.Sprintf("results per transaction (1-%d)", triage.BackfillChunkMax))
	fs.BoolVarP(&o.jsonOut, "json", "j", false, "machine output: the BackfillReport as one JSON document")
	return o
}

func defectBackfillCmd(args []string) error {
	fs := pflag.NewFlagSet("testorama admin defect-backfill", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	o := backfillFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama admin defect-backfill [--project <id>] [--chunk N] [flags]",
		"testorama admin defect-backfill --json",
		"testorama admin defect-backfill --project demo   # one project, then re-run to confirm 0 attached")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("defect-backfill takes no positional arguments")
	}
	if o.chunk <= 0 || o.chunk > triage.BackfillChunkMax {
		return commands.UsageErr("defect-backfill: --chunk must be 1-%d", triage.BackfillChunkMax)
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

	svc := triage.NewService(d, triage.DefaultSettings())
	rep, berr := svc.BackfillOccurrences(ctx, o.project, o.chunk)
	if berr != nil {
		return berr
	}
	printBackfillReport(rep, o.jsonOut)
	return nil
}

func printBackfillReport(rep *triage.BackfillReport, jsonOut bool) {
	if jsonOut {
		jsonEncode(cli.New(os.Stdout).Writer(), rep)
		return
	}
	ui := cli.New(os.Stdout)
	fmt.Printf("defect-backfill %s: %d results scanned, %d occurrences materialized (%d defect(s), %d chunk(s), %.3fs)\n",
		ui.Status("done"), rep.Scanned, rep.Attached, rep.Defects, rep.Chunks,
		float64(rep.FinishedAt-rep.StartedAt)/1000)
	if len(rep.DefectIDs) > 0 && len(rep.DefectIDs) <= 10 {
		for _, id := range rep.DefectIDs {
			fmt.Printf("  defect %s gained occurrences\n", id)
		}
	}
}
