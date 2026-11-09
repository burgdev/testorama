// fingerprint-recompute: the fingerprint flip-law completion pass
// (openspec add-triage-fingerprint-scope). Fingerprints are computed at
// ingest and stored; flipping `case_scoped` or `signature_anchor`
// changes the formula for NEW results only — without this pass a flip
// would silently over-split every stored defect (new-formula results
// never match old-formula rows). The pass re-derives every stored
// fingerprint, signature, message key and root-cause key from each
// row's seed result under the CURRENT effective per-project config.
//
// Idempotent by construction (re-running computes the same keys),
// chunked, one transaction per chunk; never auto-merges colliding
// defects (matching prefers the ordered first; humans merge via the
// registry's bulk MERGE or the root-cause fast merge). Dispatched from
// `testorama admin fingerprint-recompute` (the defect-backfill
// reconcile pattern: one-shot ops command, --json for schedulers).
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
	fs.StringVarP(&o.project, "project", "p", "", "limit the recompute to one project (default: every project)")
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
		"testorama admin fingerprint-recompute --project demo   # one project, then re-run to confirm 0 moved")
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
	fmt.Printf("fingerprint-recompute %s: %d defect(s) scanned, %d recomputed (%d moved), %d seedless skipped; %d open suggestion(s) scanned, %d re-keyed, %d folded (%d chunk(s), %.3fs)\n",
		ui.Status("done"), rep.DefectsScanned, rep.DefectsRecomputed, rep.DefectsMoved, rep.DefectsSkippedSeedless,
		rep.SuggestionsScanned, rep.SuggestionsRekeyed, rep.SuggestionsFolded, rep.Chunks,
		float64(rep.FinishedAt-rep.StartedAt)/1000)
	if rep.DefectsSkippedSeedless > 0 {
		fmt.Printf("  %s seedless defects keep their stored identity (no occurrence to re-derive from)%s\n",
			ui.Status("note"), skipIDsNote(rep.SkippedDefectIDs))
	}
	fmt.Printf("  effective posture: case_scoped=%v, signature_anchor=%s\n",
		rep.EffectiveCaseScoped, rep.EffectiveAnchor)
}

func skipIDsNote(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	note := "; first: "
	for i, id := range ids {
		if i > 0 {
			note += ", "
		}
		note += id
	}
	return note
}
