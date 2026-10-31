// Command testorama is the self-hosted, Allure-native test-results platform
// server: one static binary, many entrypoints (architecture §3.3). This
// change ships serve/migrate; agent, publish and rebuild land with their own
// changes.
package main

import (
	"context"
	"fmt"
	"os"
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
	var err error
	switch os.Args[1] {
	case "serve":
		err = serve(os.Args[2:])
	case "migrate":
		err = migrateCmd(os.Args[2:])
	case "reconcile":
		err = reconcileCmd(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println(version.String())
	case "openapi":
		err = openapiCmd(os.Args[2:])
	case "doctor":
		err = doctorCmd(os.Args[2:])
	case "config":
		err = configCmd(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown subcommand %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `testorama — self-hosted test-results platform

usage:
  testorama serve    [--addr :8080]   run the HTTP server
  testorama migrate                    apply database migrations and exit
  testorama reconcile [--watch|--repair]  recompute + diff case aggregates (report-only; exit 1 on drift)
                                       --repair backfills drifted/pre-migration cases first (upgrade step: run once; exit 1 when repairs were applied)
  testorama openapi                    print the OpenAPI document for the v1 API
  testorama doctor                     deployment health checks (bind guard, storage, migrations, config drift)
  testorama config export [--effective]  write the effective config (secrets never exported)
  testorama config import <file>          validate + merge an exported config file
  testorama version                    print version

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
