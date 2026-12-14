// Command testo-client is the THIN CI client (openspec add-thin-client):
// the run/watch/upload family — the three commands a CI job needs —
// plus version and help, in a ~4-6 MB binary. Built with the `nostyle`
// tag: no charm stack, no server, no database — plain output by
// construction. The command implementations are the SAME package the
// fat testorama binary registers (internal/commands); flags, exit
// codes and `--` semantics are identical by sharing, not by re-testing.
//
// Not here (the fat binary owns them): serve, mcp, admin, config/init,
// set, the test/defect/triage query family, and upload's URL-source
// lane (importfmt pulls the server ingest closure — the size this
// binary exists to shed; a URL positional fails with a pointer at the
// full binary).
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	// Same logging law as the fat main (one slog setup, json|pretty
	// knob); under nostyle the auto format is always json — CI logs get
	// structured lines, humans read the fat binary on a TTY.
	commands.SetupLogging(os.Stderr)
	// Shared narration names THIS binary, not testorama (fix-b6-docs
	// PF-7): run/watch/upload lines print "testo-client …" here.
	commands.SetProgName("testo-client")
	// commands.StreamURLSource stays nil: the URL-source lane is
	// fat-binary wiring (see Upload's refusal path).
	args, cfgPath, err := commands.SplitConfigFlag(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "testo-client: %v\n", err)
		os.Exit(1)
	}
	// Global verbosity grammar (add-cli-verbosity): -q/-v/-vv/-vvv/
	// --log-level before the subcommand — same accumulator, same laws as
	// the fat main (-- and everything after is the wrapped command's).
	args, verr := commands.SplitVerbosityFlags(args)
	if verr != nil {
		fmt.Fprintf(os.Stderr, "testo-client: %v\n\n", verr)
		usage()
		os.Exit(2)
	}
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	if cfgPath != "" {
		cfgfile.SetExplicitConfigFile(cfgPath)
	}
	// The thin surface: the CI family + version + help. Every other fat
	// spelling is a refusal with the usage overview (exit 2) — the fat
	// binary covers the rest of the platform.
	switch args[0] {
	case "run":
		err = commands.Run(args[1:])
	case "watch":
		err = commands.Watch(args[1:])
	case "upload":
		err = commands.Upload(args[1:])
	case "version", "--version": // -v belongs to the verbosity ladder (add-cli-verbosity)
		fmt.Println(version.String())
	case "help", "-h", "--help":
		usage()

	// --- hidden alias for the CI family (fat parity: `testo run`) ---
	case "testo":
		if len(args) > 1 && args[1] == "run" {
			err = commands.Run(args[2:])
		} else if len(args) > 1 {
			fmt.Fprintf(os.Stderr, "testo-client: testo: unknown subcommand %q (testo-client ships run only — the query family lives in the testorama binary)\n\n", args[1])
			usage()
			os.Exit(2)
		} else {
			fmt.Fprintf(os.Stderr, "testo-client: testo: need a subcommand (run)\n\n")
			usage()
			os.Exit(2)
		}
	default:
		fmt.Fprintf(os.Stderr, "testo-client: unknown subcommand %q (serve, mcp, admin, config, init, set and the test/defect/triage reads live in the testorama binary)\n\n", args[0])
		usage()
		os.Exit(2)
	}
	if err != nil {
		// Identical error law to the fat main: help is success (0),
		// usage errors exit 2, runtime failures exit 1 (`run` propagates
		// the wrapped command's code itself).
		if errors.Is(err, pflag.ErrHelp) {
			os.Exit(0)
		}
		var ue commands.UsageError
		if errors.As(err, &ue) {
			fmt.Fprintf(os.Stderr, "testo-client: %v\n", err)
			os.Exit(2)
		}
		commands.RenderError(os.Stderr, "testo-client", err)
		os.Exit(1)
	}
}

func usage() {
	commands.RenderUsage(os.Stderr, usageText(),
		"usage:",
		"configuration: --config FILE picks testorama.toml; TESTORAMA_* env always wins",
		"exit codes: 0 success · 1 runtime failure · 2 usage error; `testo run` instead")
}

// usageText is the thin overview: the CI family, the fat-binary pointer
// for everything else. Same shape and exit-code law as the fat usage.
func usageText() string {
	return `testo-client — the thin CI client (run · watch · upload)

usage:
  testo-client [--config FILE] <command> [flags]
  testo-client <command> -h                 full flags + examples

global flags (every command): -q quiet · -v/-vv/-vvv detail ladder ·
  --log-level error|warn|info|verbose|debug|trace — env TESTORAMA_LOG_LEVEL /
  TESTORAMA_VERBOSE; log lines go to stderr, data and --json stay on stdout

section ci — wrap a test command
  run [--testrun-ref REF] -- <command...>   create a test run, upload live while the command runs,
                                           finish it with the command's exit code + duration
  watch                                  live watcher over a results dir (debounced batches,
                                           heartbeat, explicit finish)
  upload                                 one-shot batch: zip the results, upload once, exit
                                           (URL sources need the testorama binary)

section misc
  version                                print version
  help                                   this overview

Flags, exit codes and ` + "`--`" + ` semantics are identical to testorama's run/watch/upload —
  same implementations, same defaults. Everything else the platform ships (serve, mcp,
  admin, config, init, set, the test/defect/triage reads) lives in the testorama binary;
  invoking those here is a usage error.

configuration: --config FILE picks testorama.toml (or .testorama.toml); TESTORAMA_* env
  always wins. Connection flags: --api-url/--project/--api-key with TESTORAMA_API_URL/
  PROJECT/KEY fallbacks; run/watch/upload also read [cli] settings and discover the
  project from the git repo name (see docs/send-results/cli/).

exit codes: 0 success · 1 runtime failure · 2 usage error; ` + "`testo run`" + ` instead
  exits with the wrapped command's exit code (128+signal when killed).
`
}
