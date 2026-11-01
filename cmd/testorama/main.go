// Command testorama is the self-hosted, Allure-native test-results platform
// server: one static binary, many entrypoints (architecture §3.3). This
// change ships serve/migrate; watch, publish and rebuild land with their own
// changes.
package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	// Persistent --config: recognized anywhere before/among the args and
	// stripped before dispatch, so every subcommand (serve, doctor,
	// migrate, job, config…) resolves through the same file without each
	// parser needing the flag (add-config-file).
	args, cfgPath, err := splitConfigFlag(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
		os.Exit(1)
	}
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	if cfgPath != "" {
		config.SetExplicitConfigFile(cfgPath)
	}
	switch args[0] {
	case "serve":
		err = serve(args[1:])
	case "watch":
		err = agentCmd(args[1:])
	case "upload":
		err = publishCmd(args[1:])
	case "migrate":
		err = migrateCmd(args[1:])
	case "job":
		err = jobCmd(args[1:])
	case "reconcile":
		err = reconcileCmd(args[1:])
	case "version", "--version", "-v":
		fmt.Println(version.String())
	case "openapi":
		err = openapiCmd(args[1:])
	case "doctor":
		err = doctorCmd(args[1:])
	case "config":
		err = configCmd(args[1:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown subcommand %q\n\n", args[0])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
		os.Exit(1)
	}
}

// splitConfigFlag extracts the persistent --config flag (either
// "--config=path" or "--config path") from anywhere in the argument
// vector and returns the remaining args in order. A --config without a
// value is an error.
func splitConfigFlag(args []string) (rest []string, path string, err error) {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--config":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("--config needs a file path")
			}
			i++
			path = args[i]
		case strings.HasPrefix(args[i], "--config="):
			path = strings.TrimPrefix(args[i], "--config=")
			if path == "" {
				return nil, "", fmt.Errorf("--config needs a file path")
			}
		default:
			rest = append(rest, args[i])
		}
	}
	return rest, path, nil
}

func usage() {
	fmt.Fprint(os.Stderr, `testorama — self-hosted test-results platform

usage:
  testorama [--config FILE] <command> [flags]   run a command against one config
  testorama serve    [--addr :8080]   run the HTTP server
  testorama watch    --api-url URL --project P --launch-ref REF [--results-dir DIR] [--once]
                                     live watcher: debounced batch uploads, heartbeat, explicit finish
  testorama upload   --api-url URL --project P --launch-ref REF [--results-dir DIR]
                                     batch: zip results, upload once, print counters, exit
  testorama migrate                    apply database migrations and exit
  testorama job run <name> [--dry-run]  one-shot registry run (gc, audit-prune) for central scheduling
  testorama job list                   registry contents + lease state
  testorama reconcile [--watch|--repair]  recompute + diff case aggregates (report-only; exit 1 on drift)
                                       --repair backfills drifted/pre-migration cases first (upgrade step: run once; exit 1 when repairs were applied)
  testorama openapi                    print the OpenAPI document for the v1 API
  testorama doctor                     deployment health checks (bind guard, storage, migrations, config drift)
  testorama config export [--effective] [--format yaml|toml|json|env]  write the effective config (secrets never exported)
  testorama config import <file>          validate + merge an exported config file
  testorama version                    print version

configuration (config file, then environment — env always wins):
  --config FILE            explicit testorama.toml (missing = startup error);
                           without it: ./testorama.toml > $XDG_CONFIG_HOME/
                           testorama/config.toml > /etc/testorama/testorama.toml
                           (first hit wins; secrets are refused in the file —
                           see docs/how-to/configuration.md)

configuration (environment):
  TESTORAMA_ADDR          listen address (default ":8080")
  TESTORAMA_DB            sqlite://path | postgres://dsn
  TESTORAMA_STORAGE       fs://dir | s3://bucket/prefix?region=…&endpoint=…
  TESTORAMA_AUTH          none | single-admin | keys (default keys)
  TESTORAMA_ADMIN_TOKEN   admin bearer token (default: bootstrap token printed once at first boot)
  TESTORAMA_CONFIG_DIR    config dir (YAML, hot-reloaded; spec 09 layout)
  TESTORAMA_MAX_BODY      max upload body in MB (default 100)
  TESTORAMA_DISK_CAP      disk-cap alarm ratio, (0,1] (default 0.9)
  TESTORAMA_RECONCILE_INTERVAL  nightly case reconcile interval (Go duration; default 24h, 0 disables)
  TESTORAMA_ROLES          api | worker | all (default all) — api serves HTTP only,
                          worker runs the job registry only (spec 09 T2 split)
  TESTORAMA_GC_INTERVAL    gc + retention sweep cadence (Go duration; default 24h, 0 = CLI-only)
  TESTORAMA_ZSTD           transparent zstd compression on|off (default on; spec 03)
  TESTORAMA_ZSTD_LEVEL     zstd level 1..22 (default 3)
  TESTORAMA_ZSTD_SKIP      extra skip-list entries (builtin names or hex:<magic>)
  TESTORAMA_RETENTION_*    retention ladder overrides (attachments_large_days, attachments_days,
                          raw_passed_days, raw_failed_days, result_grace_days, launch_days,
                          large_size_mb, audit_days)
  TESTORAMA_CASE_DURATION_CAP   distinct-duration entries kept per case (default 10000; must match across serve/reconcile/rebuild — exceeding it quantizes durations to power-of-ten ms buckets, percentiles read low by <1 bucket)
`)
}

func migrateCmd(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("migrate takes no arguments")
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Migrate(ctx)
}

func dbScheme(raw string) string {
	for i := 0; i < len(raw); i++ {
		if raw[i] == ':' && i+2 < len(raw) && raw[i+1] == '/' && raw[i+2] == '/' {
			return raw[:i]
		}
	}
	return raw
}
