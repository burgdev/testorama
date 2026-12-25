// Command testo-server is the SERVERLESS flavor of testorama (openspec
// add-serverless-deploy): a headless, Postgres-only, fast-start API
// container for platforms like Scaleway Serverless Containers, Cloud Run
// and Container Apps — scale-to-zero, PORT injected, ephemeral FS. The
// IMAGE it ships in is testorama-srv; the BINARY keeps the thin-family
// testo- prefix (testo-client <-> testo-server are siblings — the user
// ruling; the image name and the binary name MAY differ).
//
// DROPPED from this flavor, by build tags and by construction (the
// closure guard in srv_test.go fails the build if any of it creeps back
// in — the testo-client thin_test precedent):
//
//   - the embedded web UI: no dist embed (the build overlays
//     web/distembed_gen.go with an empty package — see the justfile's
//     _build-srv). The SPA shell paths answer a JSON notice plus a
//     redirect to TESTORAMA_UI_EXTERNAL_URL (the hosted SPA rides the
//     cross-site bearer mode, security-gates SG-2).
//   - SQLite: PG-only (serverless storage is ephemeral; a file DB is
//     wrong there anyway). Boot REFUSES a sqlite:// DSN with a clear
//     error, and the modernc driver is not linked at all.
//   - the TUI and the ENTIRE client command surface (run, watch, upload,
//     login, the query families, admin, config init/set): exactly TWO
//     operator modes exist — serve (the no-arg default: the container
//     ENTRYPOINT) and jobs (the one-shot maintenance pass). One more arm
//     exists for the container runtime alone: healthcheck, the image's
//     HEALTHCHECK client (the binary dials its own /healthz listener;
//     the shell-less image has no curl — openspec
//     fix-image-hardening-2026-12-16). The only other subcommand is
//     INTERNAL: sandbox-worker, the JS detector runtime's re-exec'd child
//     (sandbox_worker.go), never run by hand.
//
// Everything server-side STAYS: the API, report synthesis + data routes,
// SSE (with the LISTEN/NOTIFY outbox bridge), tus, MCP, notifications.
//
// serve in this flavor follows the fast-startup law: the listener binds
// and answers healthz IMMEDIATELY; DB pool + storage + the full server
// construct behind it; readyz flips when they are up (target: < 500ms
// cold start to readyz — pinned by startup_test.go). Migrations are OFF
// by default (--migrate opts in; `testo-server jobs` migrates under the
// advisory lock), the in-process job scheduler is DISABLED (roles are
// forced to api — `jobs` is the one-shot replacement for any platform
// scheduler), and configuration is ENV-ONLY (no testorama.toml is read
// on the cold path).
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/script"
	"github.com/burgdev/testorama/internal/version"
)

func main() {
	// Same logging law as the fat main (one slog setup, json|pretty
	// knob); built with the nostyle tag this flavor never links the
	// charm stack — container logs are structured JSON by construction.
	commands.SetupLogging(os.Stderr)
	if len(os.Args) < 2 {
		// No-arg invocation IS serve (container-friendly ENTRYPOINT).
		if err := serve(nil); err != nil {
			exit(err)
		}
		return
	}
	// Global verbosity grammar (-q/-v/-vv/-vvv/--log-level before the
	// subcommand), same accumulator and laws as the fat main. There is
	// deliberately NO --config flag in this flavor: env-only config is
	// the cold-path law (testorama.toml is never read).
	args, verr := commands.SplitVerbosityFlags(os.Args[1:])
	if verr != nil {
		fmt.Fprintf(os.Stderr, "testo-server: %v\n\n", verr)
		usage()
		os.Exit(2)
	}
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	var err error
	switch args[0] {
	case "serve":
		err = serve(args[1:])
	case "jobs":
		err = runJobs(args[1:])
	case "healthcheck":
		// the container HEALTHCHECK's client half (serve.go): exit 0 on
		// 200, 1 otherwise — exit() renders the failure, nothing is captured
		err = healthcheckCommand(args[1:])
	case script.WorkerSubcommand:
		// internal: the detector pool's child (sandbox_worker.go)
		err = runSandboxWorker(args[1:])
	case "version", "--version":
		fmt.Println(version.String())
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "testo-server: unknown subcommand %q (this flavor ships serve and jobs for operators — the run/watch/upload CI family, the query surfaces, the TUI and admin live in the full testorama binary)\n\n", args[0])
		usage()
		os.Exit(2)
	}
	if err != nil {
		exit(err)
	}
}

// exit applies the shared error law (help is success, usage errors exit
// 2, runtime failures exit 1) and flushes the error-tracking plane when
// one is configured (TESTORAMA_ERRORS_DSN — srv wires it in initErrors).
func exit(err error) {
	if errors.Is(err, pflag.ErrHelp) {
		os.Exit(0)
	}
	var ue commands.UsageError
	if errors.As(err, &ue) {
		fmt.Fprintf(os.Stderr, "testo-server: %v\n", err)
		os.Exit(2)
	}
	commands.RenderError(os.Stderr, "testo-server", err)
	os.Exit(1)
}

func usage() {
	commands.RenderUsage(os.Stderr, usageText(),
		"usage:",
		"configuration: ENV ONLY (TESTORAMA_*; testorama.toml is never read in this flavor)",
		"exit codes: 0 success · 1 runtime failure · 2 usage error",
	)
}

func usageText() string {
	return `testo-server — the serverless flavor (serve · jobs)

usage:
  testo-server [serve] [flags]        run the HTTP API server (no-arg
                                      default — the container ENTRYPOINT)
  testo-server jobs                   one maintenance pass (migrate +
                                      gc + quota + audit-prune) for any
                                      platform scheduler, then exit 0

global flags (every command): -q quiet · -v/-vv/-vvv detail ladder ·
  --log-level error|warn|info|verbose|debug|trace — env TESTORAMA_LOG_LEVEL /
  TESTORAMA_VERBOSE; log lines go to stderr (JSON — this build has no
  styling stack)

section server
  serve [--addr ADDR] [--insecure]   bind + healthz immediately, readyz
                                      when Postgres + storage are up
                                      (<500ms cold start); PORT env (as
                                      injected by Scaleway/Cloud Run)
                                      binds 0.0.0.0:$PORT when no address
                                      is configured; migrations OFF by
                                      default (--migrate opts in); the
                                      in-process scheduler is DISABLED —
                                      schedule ` + "`testo-server jobs`" + ` instead
  healthcheck [--addr ADDR] [--timeout DURATION]
                                      the container HEALTHCHECK's client: one GET to the
                                      listener serve binds (TESTORAMA_ADDR, else PORT,
                                      else the config default) at /healthz; exit 0 on
                                      200, 1 otherwise — liveness only (/readyz is the
                                      readiness probe)

section ops
  jobs                               advisory-locked one-shot: migrate,
                                      gc, quota, audit-prune (+ the tus
                                      staging sweep when a staging dir is
                                      configured); skips cleanly when
                                      another pass holds the lock

section misc
  version                            print version
  help                               this overview
  sandbox-worker                     INTERNAL — the JS detector runtime's
                                     re-exec'd child (a stdin/stdout
                                     protocol); never run by hand

configuration: ENV ONLY — TESTORAMA_DB (postgres:// DSN; sqlite is
  refused in this flavor), TESTORAMA_STORAGE (s3:// or fs://),
  TESTORAMA_STORAGE_COLD (the optional cold root, same two forms),
  TESTORAMA_AUTH (keys|single-admin — a public serverless endpoint must
  not run auth=none outside loopback), TESTORAMA_UI_EXTERNAL_URL (the
  hosted SPA: shell paths redirect there), TESTORAMA_SSE_NOTIFY
  (auto|on|off — the Postgres outbox LISTEN/NOTIFY bridge), and every
  other TESTORAMA_* knob the full binary reads
  (docs/self-hosting/serverless/).

the run/watch/upload CI family, the test/defect/triage queries, the TUI,
admin and config init/set live in the full testorama binary (or the thin
testo-client for CI).
`
}
