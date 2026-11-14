// The admin group (add-cli-restructure): deployment and maintenance ops.
//
//	testo admin migrate      apply database migrations and exit
//	testo admin doctor       deployment health checks
//	testo admin reconcile    recompute + diff case aggregates (--repair)
//	testo admin openapi      print the v1 OpenAPI document
//	testo admin job run|list the spec-09 job registry (central scheduling)
//	testo admin repair …     one-off data repairs (upload-duplicates)
//
// The previous flat spellings (migrate, doctor, reconcile, openapi, job)
// remain hidden aliases at the top level.
package full

import (
	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
)

// AdminGroup dispatches `testo admin …`.
func AdminGroup(args []string) error {
	if len(args) == 0 || commands.WantsHelp(args) {
		return GroupHelpCmd(adminGroupSpec)
	}
	rest := args[1:]
	switch args[0] {
	case "migrate":
		return MigrateCmd(rest)
	case "doctor":
		return doctorCmd(rest)
	case "reconcile":
		return reconcileCmd(rest)
	case "defect-backfill":
		return defectBackfillCmd(rest)
	case "fingerprint-recompute":
		return fingerprintRecomputeCmd(rest)
	case "repair":
		return repairCmd(rest)
	case "openapi":
		return openapiCmd(rest)
	case "job":
		return adminJobCmd(rest)
	default:
		return commands.GroupUnknownSubcommand("admin", args[0])
	}
}

// adminJobCmd dispatches `testo admin job …` (run | list). The legacy
// bare `job` top-level word lands here too.
func adminJobCmd(args []string) error {
	if len(args) == 0 || commands.WantsHelp(args) { // `admin job -h` is help, not "unknown subcommand '-h'"
		return GroupHelpCmd(adminGroupSpec)
	}
	switch args[0] {
	case "list":
		return jobList()
	case "run":
		return jobRunCmd(args[1:])
	default:
		return commands.GroupUnknownSubcommand("admin job", args[0])
	}
}

// jobRunFlags registers `admin job run`'s flags (pflag; the old manual
// --dry-run scan is retired).
type jobRunOpts struct {
	dryRun  bool
	confirm string
}

func jobRunFlags(fs *pflag.FlagSet) *jobRunOpts {
	o := &jobRunOpts{}
	fs.BoolVarP(&o.dryRun, "dry-run", "n", false, "report what would run without deleting anything")
	fs.StringVar(&o.confirm, "confirm", "", "the gc mass-deletion guard's confirm token (from `job run gc --dry-run`'s summary.confirm_token); overrides TESTORAMA_GC_CONFIRM")
	return o
}

// jobRunCmd is the pflag-based `admin job run <name>`.
func jobRunCmd(args []string) error {
	fs := pflag.NewFlagSet("testo admin job run", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	o := jobRunFlags(fs)
	args = commands.ReorderPositionals(fs, args)
	fs.Usage = commands.SubUsage(fs, "testorama admin job run <name> [--dry-run] [--confirm <token>] [flags]",
		"testorama admin job run gc --dry-run")
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 1 {
		return commands.UsageErr("testo admin job run: exactly one job name is required")
	}
	return jobRunExec(fs.Arg(0), o.dryRun, o.confirm)
}

// adminGroupSpec is the `admin` group help page.
var adminGroupSpec = &groupSpec{
	name:  "admin",
	title: "deployment and maintenance ops (the old flat spellings still work, hidden)",
	usage: []string{
		"testorama admin migrate [flags]",
		"testorama admin doctor [--json] [flags]",
		"testorama admin reconcile [--repair] [--watch] [flags]",
		"testorama admin defect-backfill [--project <id>] [flags]",
		"testorama admin fingerprint-recompute [--project <id>] [flags]",
		"testorama admin repair upload-duplicates [--project <id>] [--apply] [flags]",
		"testorama admin openapi [flags]",
		"testorama admin job run <name> [--dry-run] [flags]",
		"testorama admin job list [flags]",
	},
	subs: []subEntry{
		{
			usage: "admin migrate",
			short: "apply database migrations and exit",
			examples: []string{
				"testorama admin migrate",
			},
		},
		{
			usage:   "admin doctor",
			short:   "deployment health checks (bind guard, storage, migrations, config drift)",
			flagsFn: func(fs *pflag.FlagSet) { doctorFlags(fs) },
			examples: []string{
				"testorama admin doctor --json",
			},
		},
		{
			usage:   "admin reconcile",
			short:   "recompute + diff case aggregates (report-only; --repair is the upgrade backfill; exit 1 on drift)",
			flagsFn: func(fs *pflag.FlagSet) { reconcileFlags(fs) },
			examples: []string{
				"testorama admin reconcile --repair",
			},
		},
		{
			usage:   "admin defect-backfill",
			short:   "re-match historical failures against existing defects (materializes occurrences + result stamps; idempotent)",
			flagsFn: func(fs *pflag.FlagSet) { backfillFlags(fs) },
			examples: []string{
				"testorama admin defect-backfill",
				"testorama admin defect-backfill --project demo",
			},
		},
		{
			usage:   "admin fingerprint-recompute",
			short:   "recompute stored fingerprints under the current case_scoped/signature_anchor knobs (the flip-law pass: run it after flipping; never auto-merges; idempotent)",
			flagsFn: func(fs *pflag.FlagSet) { fpBackfillFlags(fs) },
			examples: []string{
				"testorama admin fingerprint-recompute",
				"testorama admin fingerprint-recompute --project demo",
			},
		},
		{
			usage:   "admin repair upload-duplicates",
			short:   "collapse results multiplied by identical re-uploads (keep the earliest per content identity, hide the rest, recompute aggregates; dry-run default; idempotent)",
			flagsFn: func(fs *pflag.FlagSet) { repairUploadDuplicatesFlags(fs) },
			examples: []string{
				"testorama admin repair upload-duplicates",
				"testorama admin repair upload-duplicates --apply",
			},
		},
		{
			usage: "admin openapi",
			short: "print the OpenAPI document for the v1 API",
			examples: []string{
				"testorama admin openapi > openapi-v1.json",
			},
		},
		{
			usage:   "admin job run <name>",
			short:   "one-shot registry run (gc, audit-prune) for central scheduling; gc's >50% mass-deletion guard takes --confirm <token> from the --dry-run summary",
			flagsFn: func(fs *pflag.FlagSet) { jobRunFlags(fs) },
			examples: []string{
				"testorama admin job run gc --dry-run",
				"testorama admin job run gc --confirm 9f2c1b",
			},
		},
		{
			usage: "admin job list",
			short: "registry contents + lease state",
			examples: []string{
				"testorama admin job list",
			},
		},
	},
}
