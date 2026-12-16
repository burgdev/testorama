// Command testorama is the self-hosted, Allure-native test-results platform
// server: one static binary, many entrypoints (architecture §3.3).
//
// add-thin-client: this file is the WIRING SHELL only — every command
// implementation lives in internal/commands (the CI family run/watch/
// upload, shared with the thin testo-client binary) and
// internal/commands/full (the server-side and query surfaces). The
// switch below registers everything; the command surface is identical
// to the pre-restructure package-main layout.
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/commands/full"
	"github.com/burgdev/testorama/internal/config/cfgfile"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/script"
	"github.com/burgdev/testorama/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		exitCode(nil, 2) // pre-init: the plane cannot exist yet (no-op passthrough)
	}
	// Central logging first (task 1.1): every subcommand — including the
	// long-lived serve — logs through one slog setup (json|pretty knob,
	// level knob, TTY auto-detect). Called before ANY dispatch so serve's
	// slog.Info and the CLI lanes share the handler.
	commands.SetupLogging(os.Stderr)
	// Fat-only capabilities injected into the shared command package
	// before dispatch: the remote-import streaming URL source (importfmt
	// registry) lives here so the thin binary never links it.
	commands.StreamURLSource = full.StreamURLSource
	// Persistent --config: recognized anywhere before/among the args and
	// stripped before dispatch, so every subcommand (serve, doctor,
	// migrate, job, config…) resolves through the same file without each
	// parser needing the flag (add-config-file).
	args, cfgPath, err := commands.SplitConfigFlag(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
		exitCode(nil, 1) // pre-init: the plane cannot exist yet (no-op passthrough)
	}
	// Global verbosity grammar (add-cli-verbosity): -q / -v / -vv / -vvv /
	// --log-level before the subcommand feed the same accumulator the
	// commands' own flag sets use; everything from a `--` terminator on is
	// the wrapped command's argv, never ours to strip.
	args, verr := commands.SplitVerbosityFlags(args)
	if verr != nil {
		fmt.Fprintf(os.Stderr, "testorama: %v\n\n", verr)
		usage()
		exitCode(nil, 2) // pre-init: the plane cannot exist yet (no-op passthrough)
	}
	if len(args) == 0 {
		usage()
		exitCode(nil, 2) // pre-init: the plane cannot exist yet (no-op passthrough)
	}
	if cfgPath != "" {
		cfgfile.SetExplicitConfigFile(cfgPath)
	}
	// Sentry-compatible error tracking (openspec add-pluggable-analytics,
	// user ruling: HARD-WIRED IN CORE, before any dispatch: config /
	// migration / boot errors are captured from here on). Empty DSN =
	// the compiled-in no-op: nothing initializes, zero outbound requests.
	initErrorTracking()

	// Top level (13 visible commands; add-cli-restructure + add-mcp-server): the ci family
	// stays flat (run/watch/upload — grouping would kill `testo run`
	// brevity), reads group under test/defect/triage, settings under set,
	// ops under admin. Every previous flat spelling below the marker is a
	// HIDDEN alias dispatching identically — scripts keep working, help
	// stays clean.
	switch args[0] {
	case "run":
		err = commands.Run(args[1:])
	case "watch":
		err = commands.Watch(args[1:])
	case "upload":
		err = commands.Upload(args[1:])
	case "test":
		err = full.TestGroup(args[1:])
	case "defect":
		err = full.DefectGroup(args[1:])
	case "triage":
		err = full.TriageGroup(args[1:])
	case "set":
		err = full.SetGroup(args[1:])
	case "tui":
		err = full.TUI(args[1:])
	case "login":
		err = full.Login(args[1:])
	case "logout":
		err = full.Logout(args[1:])
	case "whoami":
		err = full.Whoami(args[1:])
	case "serve":
		err = full.Serve(args[1:])
	case "healthcheck":
		// The container HEALTHCHECK's client half (openspec
		// fix-image-hardening-2026-12-16): one GET to the configured
		// listener's /healthz, exit 0 on 200, 1 otherwise, 2 on a usage
		// error — and 0 without a dial in a role that binds no HTTP
		// listener (openspec fix-healthcheck-names-and-roles). This arm
		// exits by its own line: a probe's verdict is never
		// a capture — an outage must not become an event flood on the
		// error plane (every failed probe would otherwise report).
		if herr := full.Healthcheck(args[1:]); herr != nil {
			var ue commands.UsageError
			if errors.As(herr, &ue) {
				fmt.Fprintf(os.Stderr, "testorama: %v\n", herr)
				exitCode(nil, 2)
			}
			commands.RenderError(os.Stderr, "testorama", herr)
			exitCode(nil, 1)
		}
		exitCode(nil, 0)
	// sandbox-worker is INTERNAL (add-js-detector-runtime): the JS
	// detector runtime re-execs THIS binary (os.Executable()) with this
	// subcommand as its sandboxed child (internal/script/child.go
	// DefaultWorkerCommand). Every binary that serves detectors must own
	// the arm, or every preview is a 503 "unknown subcommand" — the S5
	// GUI lane found `bin/testorama serve` without it (only
	// cmd/testorama-srv had it, and that one refuses SQLite). Hidden
	// from usage; takes no arguments.
	case script.WorkerSubcommand:
		err = runSandboxWorker(args[1:])
	case "report":
		err = full.Report(args[1:])
	case "mcp":
		err = full.MCP(args[1:])
	case "config":
		err = full.Config(args[1:])
	case "init":
		err = full.Init(args[1:])
	case "admin":
		err = full.AdminGroup(args[1:])
	case "version", "--version": // -v belongs to the verbosity ladder (add-cli-verbosity)
		fmt.Println(version.String())
	case "help", "-h", "--help":
		if len(args) > 1 {
			if g, ok := full.AllGroups[args[1]]; ok {
				// A help page lost to a closed stdout is a failure, not a silent
				// success: the write's error is the command's (exit 1).
				if err := full.WriteGroupHelp(os.Stdout, g); err != nil {
					commands.RenderError(os.Stderr, "testorama", err)
					exitCode(err, 1)
				}
			} else {
				fmt.Fprintf(os.Stderr, "testorama: unknown group %q (test | defect | triage | set | admin)\n\n", args[1])
				usage()
				os.Exit(2)
			}
		} else {
			usage()
		}

	// --- hidden aliases: every pre-restructure spelling, identical dispatch ---
	case "testo": // the old group path: testo testruns / testo run / …
		err = full.Testo(args[1:])
	case "testruns":
		err = full.TestGroup(commands.Prepend(args[1:], "runs", "list"))
	case "testrun":
		err = full.TestGroup(commands.Prepend(args[1:], "runs", "detail"))
	case "testcases":
		err = full.TestGroup(commands.Prepend(args[1:], "cases", "list"))
	case "case", "testcase":
		err = full.TestGroup(commands.Prepend(args[1:], "cases", "detail"))
	case "properties":
		err = full.TestGroup(commands.Prepend(args[1:], "properties"))
	case "defects":
		err = full.DefectGroup(commands.Prepend(args[1:], "list"))
	case "mute":
		err = full.TriageGroup(commands.Prepend(args[1:], "mute"))
	case "unmute":
		err = full.TriageGroup(commands.Prepend(args[1:], "unmute"))
	case "migrate":
		err = full.AdminGroup(commands.Prepend(args[1:], "migrate"))
	case "doctor":
		err = full.AdminGroup(commands.Prepend(args[1:], "doctor"))
	case "reconcile":
		err = full.AdminGroup(commands.Prepend(args[1:], "reconcile"))
	case "repair": // the dispatch brief's flat spelling: testorama repair …
		err = full.AdminGroup(commands.Prepend(args[1:], "repair"))
	case "openapi":
		err = full.AdminGroup(commands.Prepend(args[1:], "openapi"))
	case "job":
		err = full.AdminGroup(commands.Prepend(args[1:], "job"))
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown subcommand %q\n\n", args[0])
		usage()
		exitCode(nil, 2) // an operator typo, not a crash: flush, never capture
	}
	if err != nil {
		// pflag.ErrHelp: the command already printed its usage (a -h that
		// reached fs.Parse instead of the wantsHelp pre-check). Help is
		// success: exit 0, no error line.
		if errors.Is(err, pflag.ErrHelp) {
			exitCode(nil, 0)
		}
		var gue commands.GroupUsageError
		if errors.As(err, &gue) {
			// unknown subcommand INSIDE a group: print that group's help
			// (the relevant surface), exit 2.
			fmt.Fprintf(os.Stderr, "testorama: %v\n\n", err)
			if g, ok := full.AllGroups[gue.Group]; ok {
				// The group's help on a usage error: a page lost to a closed
				// stderr is captured by the exit path, exit 2 either way.
				exitCode(full.WriteGroupHelp(os.Stderr, g), 2)
			} else {
				usage()
			}
			exitCode(nil, 2)
		}
		var ue commands.UsageError
		if errors.As(err, &ue) {
			fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
			exitCode(nil, 2)
		}
		// Error presentation (task 1.x polish): red+bold on a terminal,
		// the same plain "testorama: …" line everywhere else. The capture
		// rides exitCode: a failing command's terminal error (boot,
		// migration, anything) is reported before the process dies.
		commands.RenderError(os.Stderr, "testorama", err)
		exitCode(err, 1)
	}
	// Clean shutdown: still flush: earlier error-level log records may
	// be in flight on the async transport.
	exitCode(nil, 0)
}

// exitCode is the ONLY exit path in main: it captures the terminal
// error (when one exists) and flushes the error-tracking plane before
// os.Exit: the SDK's transport is async, so an abrupt exit would drop
// boot/migration/boot-panic reports mid-flight (the hard-wired ruling:
// a crash before the server boots is captured). A nil plane (no DSN
// configured) makes this a bare os.Exit: zero outbound requests.
func exitCode(err error, code int) {
	if plane := obs.ErrorsPlane(); plane != nil {
		if err != nil && code != 0 {
			plane.Capture(err)
		}
		plane.Flush(2 * time.Second)
	}
	os.Exit(code)
}

// initErrorTracking hard-wires the Sentry-compatible error plane
// (openspec add-pluggable-analytics, USER RULING: core, not the
// analytics plugin: error capture must exist from the earliest
// moment: config parse, DB open, migration failures, boot panics fire
// before any plugin registers). Resolves the DSN env-wins-over-file,
// initializes the SDK BEFORE any command dispatch, and bridges the
// process logger's error-level records into the plane (writeErr's 500
// lines, future slow-query logs). Empty DSN = the compiled-in no-op.
// A refused DSN is LOUD but never fatal: booting without error
// tracking beats not booting (the command's own config validation
// still fails hard on malformed values).
func initErrorTracking() {
	dsn := strings.TrimSpace(os.Getenv("TESTORAMA_ERRORS_DSN"))
	if dsn == "" {
		if path, _, _, derr := cfgfile.Discover(); derr == nil && path != "" {
			if root, lerr := cfgfile.Load(path); lerr == nil && root.Errors != nil && root.Errors.DSN != nil {
				dsn = strings.TrimSpace(*root.Errors.DSN)
			}
		}
	}
	if dsn == "" {
		return // the default deployment: nothing initializes, zero outbound
	}
	if err := obs.InitErrors(dsn, obs.ErrorsOptions{Release: version.String()}); err != nil {
		slog.Error("errors: DSN refused; error tracking stays off", "err", err.Error())
		return
	}
	if plane := obs.ErrorsPlane(); plane != nil {
		slog.SetDefault(slog.New(plane.SlogBridge(slog.Default().Handler())))
		slog.Info("errors: Sentry-compatible error tracking active")
	}
}

func usage() {
	commands.RenderUsage(os.Stderr, usageText(),
		"usage:",
		"configuration: --config FILE picks testorama.toml; TESTORAMA_* env always wins",
		"exit codes: 0 success · 1 runtime failure · 2 usage error; `testo run` instead")
}

// usageText is the plain help — the OVERVIEW (add-cli-restructure): five
// sections, one line per command; full flags + examples live one level
// down (`<group> -h` / `<command> -h`). Old flat spellings still dispatch
// as hidden aliases.
func usageText() string {
	return `testorama — self-hosted test-results platform

usage:
  testorama [--config FILE] <command> [flags]
  testorama <group> -h                  full flags + examples for one group

global flags (every command): -q quiet · -v/-vv/-vvv detail ladder ·
  --log-level error|warn|info|verbose|debug|trace — env TESTORAMA_LOG_LEVEL /
  TESTORAMA_VERBOSE; precedence --log-level > -v count > -q > env; log lines go
  to stderr, data and --json stay on stdout (docs/send-results/cli/)

section ci — wrap a test command
  run [--testrun-ref REF] -- <command...>   create a test run, upload live while the command runs,
                                           finish it with the command's exit code + duration
  watch                                  live watcher over a results dir (debounced batches,
                                           heartbeat, explicit finish)
  upload                                 one-shot batch: zip the results, upload once, exit

section test — reads over the v1 API
  test runs [list]|<id>                  test run list / one run (--results, --failed-only,
                                          --open prints/opens the report view)
  test cases [list]|<name>               case list / one case (--history, --window)
  test results <id>                      one result detail + the report deep-link
  test properties                        discovered test run property keys (filter building)

section defect & triage
  defect [list]|<id>                     defect queues (--state, --category) / one defect
  triage [queue|confirm|dismiss|mute|unmute]   the suggestion queue + its actions

section set & admin
  set chart|dims|project|defect          settings surface (metrics prefs, dim allowlist,
                                          project YAML, defect state)
  admin migrate|doctor|reconcile|openapi|job   deployment + maintenance ops

section server & misc
  serve [--addr ADDR] [--insecure]       run the HTTP server (default loopback, random port;
                                           the bound URL is logged at boot)
  healthcheck [--addr ADDR] [--timeout DURATION]
                                           the container HEALTHCHECK's client: one GET to the
                                           listener serve binds (TESTORAMA_ADDR, else the config
                                           default) at /healthz; exit 0 on 200, 1 otherwise, and 0
                                           without a dial in a role that binds no HTTP listener
                                           (TESTORAMA_ROLES=worker); a wildcard address asks the
                                           loopback of its own family, then the other's —
                                           liveness only (/readyz is a platform readiness probe)
  report PATH [--export DIR] [--open]   offline report: ingest a local results/report dir and
                                           serve the viewer on loopback (--export writes a
                                           static awesome report; scratch data removed on exit)
  login [--api-url URL] [--pat NAME]    log in interactively; every command then uses the
                                           stored URL + token (logout clears it, whoami shows
                                           the resolved identity — docs/send-results/cli/)
  logout | whoami                       clear the stored login | show identity + roles
  init [--force] [--print]               write a commented starter testorama.toml (values from
                                           the loader defaults; --print pipes to stdout)
  mcp                                   run the stdio MCP server for LLM agents (12 tools
                                           + failure-analysis prompt; docs/developers/mcp/)
  config export|import                   write / validate the effective configuration
  version                                print version
  help [<group>]                         this overview; <group> -h shows full flags + examples

configuration: --config FILE picks testorama.toml (or .testorama.toml); TESTORAMA_* env
  always wins (TESTORAMA_DB, TESTORAMA_STORAGE, TESTORAMA_AUTH, TESTORAMA_CONFIG_DIR … —
  see docs/self-hosting/configuration/; 'testorama init' writes a starter file). Connection
  flags for the API commands: --api-url/--project/--api-key with TESTORAMA_API_URL/
  PROJECT/KEY fallbacks; run/watch/upload also read [cli] settings and discover the
  project from the git repo name (see docs/send-results/cli/). testo login stores a
  server URL + token in ~/.config/testorama/cli.json — the last fallback for every
  connection flag after env (flag > env > [cli] > stored login).

exit codes: 0 success · 1 runtime failure · 2 usage error; ` + "`testo run`" + ` instead
  exits with the wrapped command's exit code (128+signal when killed).
`
}

// runSandboxWorker is the JS detector runtime's internal child entry —
// the identical arm cmd/testorama-srv carries (sandbox_worker.go): the
// parent re-execs this binary with the subcommand and speaks the
// length-prefixed protocol over stdio.
func runSandboxWorker(args []string) error {
	if len(args) > 0 {
		return commands.UsageError{Err: fmt.Errorf("sandbox-worker takes no arguments (it is the detector runtime's internal child; got %q)", args)}
	}
	return script.WorkerMain(os.Stdin, os.Stdout, os.Stderr)
}
