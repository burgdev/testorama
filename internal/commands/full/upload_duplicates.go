// repair upload-duplicates: the fix-upload-dedup collapse entrypoint
// (openspec fix-upload-dedup). Runs whose results were multiplied by the
// pre-law upload path (identical report bytes re-landed under different
// filenames — every file a new version, every result a new row, the run
// rendering as phantom retries) collapse to their true set: earliest per
// content identity kept, the rest soft-hidden, counters and the case
// layer recomputed.
//
// Dry-run by default (reports what would collapse, writes nothing);
// --apply performs the collapse; idempotent — re-run to confirm clean
// (exit 0). Finds duplicates in a dry run or applies repairs: exit 1,
// the reconcile convention schedulers already alert on. Dispatched from
// `testorama admin repair upload-duplicates` (the defect-backfill /
// fingerprint-recompute pattern: one-shot ops command, --json for
// schedulers).
package full

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/storage"
)

// repairUploadDuplicatesOpts carries `admin repair upload-duplicates`'s flags.
type repairUploadDuplicatesOpts struct {
	project string
	apply   bool
	jsonOut bool
}

// repairUploadDuplicatesFlags registers the command's flags (pflag).
func repairUploadDuplicatesFlags(fs *pflag.FlagSet) *repairUploadDuplicatesOpts {
	o := &repairUploadDuplicatesOpts{}
	fs.StringVarP(&o.project, "project", "p", "", "limit the collapse to one project (default: every project)")
	fs.BoolVar(&o.apply, "apply", false, "perform the collapse (default: dry-run — report what would collapse, write nothing)")
	fs.BoolVarP(&o.jsonOut, "json", "j", false, "machine output: the UploadDuplicatesReport as one JSON document")
	return o
}

// repairCmd dispatches `admin repair <pass>` — the one-off data-repair
// family (upload-duplicates today; future repair passes land here).
func repairCmd(args []string) error {
	if len(args) == 0 || commands.WantsHelp(args) {
		return GroupHelpCmd(adminGroupSpec)
	}
	switch args[0] {
	case "upload-duplicates":
		return repairUploadDuplicatesCmd(args[1:])
	default:
		return commands.GroupUnknownSubcommand("admin repair", args[0])
	}
}

func repairUploadDuplicatesCmd(args []string) error {
	fs := pflag.NewFlagSet("testorama admin repair upload-duplicates", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	o := repairUploadDuplicatesFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testorama admin repair upload-duplicates [--project <id>] [--apply] [flags]",
		"testorama admin repair upload-duplicates --json",
		"testorama admin repair upload-duplicates                    # dry-run: what would collapse",
		"testorama admin repair upload-duplicates --apply           # collapse, then re-run to confirm 0")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageErr("repair upload-duplicates takes no positional arguments")
	}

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
	// The collapse never touches the object plane (hides + counter/case
	// recompute are DB-only); the service constructor takes the storage
	// handle like every embedding command.
	st, err := storage.OpenWith(cfg.StorageURL, cfg.StorageOptions())
	if err != nil {
		return err
	}
	svc := ingest.NewService(d, st, ingest.Options{})

	rep, rerr := svc.RepairUploadDuplicates(ctx, o.project, o.apply)
	if rerr != nil {
		return rerr
	}
	printUploadDuplicatesReport(rep, o.jsonOut)

	switch {
	case !o.apply && rep.ResultsCollapsed > 0:
		return fmt.Errorf("repair upload-duplicates: %d duplicate result(s) in %d testrun(s) — re-run with --apply to collapse them",
			rep.ResultsCollapsed, rep.RunsAffected)
	case o.apply && rep.ResultsCollapsed > 0:
		return fmt.Errorf("repair upload-duplicates: %d result(s) collapsed in %d testrun(s) — re-run to confirm clean",
			rep.ResultsCollapsed, rep.RunsAffected)
	}
	return nil
}

func printUploadDuplicatesReport(rep *ingest.UploadDuplicatesReport, jsonOut bool) {
	if jsonOut {
		jsonEncode(cli.New(os.Stdout).Writer(), rep)
		return
	}
	ui := cli.New(os.Stdout)
	mode := ui.Status("dry-run")
	if rep.Applied {
		mode = ui.Status("applied")
	}
	fmt.Printf("repair upload-duplicates %s: %d testrun(s) scanned, %d affected, %d result(s) %s (%.3fs)\n",
		mode, rep.RunsScanned, rep.RunsAffected, rep.ResultsCollapsed,
		map[bool]string{true: "collapsed", false: "would collapse"}[rep.Applied],
		float64(rep.FinishedAt-rep.StartedAt)/1000)
	for _, r := range rep.Runs {
		fmt.Printf("  %s  project=%s  results=%d  collapsed=%d  cases=%d\n",
			r.TestRunID, r.ProjectID, r.ResultsScanned, r.ResultsCollapsed, r.CasesAffected)
	}
}
