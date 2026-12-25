// jobs.go — the one-shot maintenance pass (openspec add-serverless-deploy
// task 4b, USER RULING): "testorama-srv jobs runs one pass for any
// platform scheduler; advisory lock = overlap guard". One full pass =
// migrations first, then the recurring registry jobs (gc + audit-prune +
// quota + analytics) under the pg advisory lock, then the tus staging
// sweep when a staging dir is configured (serve in this flavor runs no
// janitors — roles are forced to api), then exit 0. Driven by Scaleway
// Serverless Jobs schedules, Cloud Scheduler → Run Job, k8s CronJob or
// plain cron.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

func runJobs(args []string) error {
	fs := pflag.NewFlagSet("jobs", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	fs.Usage = commands.SubUsage(fs, "testo-server jobs",
		"testo-server jobs   # one pass: migrate + gc + quota + audit-prune (+ tus sweep)")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() > 0 {
		return commands.UsageError{Err: fmt.Errorf("jobs takes no arguments (the pass set is fixed; per-job one-shots live in the full binary's `job run` — this flavor is the platform-scheduled pass)")}
	}

	cfg, err := config.FromEnvOnly()
	if err != nil {
		return err
	}
	if strings.HasPrefix(strings.ToLower(cfg.DBURL), "sqlite") {
		return fmt.Errorf("testo-server is the Postgres-only serverless flavor: TESTORAMA_DB is a sqlite:// DSN (%q). Use a postgres:// DSN, or schedule the full testorama binary's job surface for sqlite deployments", cfg.DBURL)
	}

	// Interrupt handling mirrors serve: a long gc sweep on a big bucket
	// must still shut down cleanly on SIGTERM (platform job timeout).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	st, err := storage.OpenPair(cfg.StorageURL, cfg.StorageColdURL, cfg.StorageOptions())
	if err != nil {
		return err
	}

	res, err := ops.RunOneShotPass(ctx, cfg, d, st, slog.Default())
	if res != nil && res.Skipped != "" {
		slog.Info("jobs pass skipped", "reason", res.Skipped)
		out, _ := json.MarshalIndent(map[string]any{"skipped": res.Skipped}, "", "  ")
		fmt.Println(string(out))
		return nil
	}

	// The tus staging sweep (task 5's serverless closure): serve runs no
	// janitor in this flavor, so expired staged uploads are reaped HERE.
	// Only when a staging location exists for this deployment — the
	// explicit TESTORAMA_TUS_STAGING_DIR, or an fs storage root (an s3
	// deployment with no staging dir has no local staging to sweep: the
	// tus plane itself would have fallen back to the OS temp dir, which a
	// one-shot process should not go guessing at).
	summary := map[string]any{"migrated": res != nil && res.Migrated, "jobs": jobsSummary(res)}
	if dir := stagingDirForSweep(st); dir != "" {
		ttl := tusTTLOrDefault()
		n, freed, serr := server.SweepTusStaging(dir, ttl, time.Now())
		if serr != nil && !os.IsNotExist(serr) {
			slog.Warn("jobs pass: tus staging sweep failed", "err", serr.Error())
			summary["tus_sweep_error"] = serr.Error()
		} else {
			summary["tus_sweep"] = map[string]any{"uploads_seen": n, "bytes_freed": freed, "ttl": ttl.String()}
		}
	}
	out, merr := json.MarshalIndent(summary, "", "  ")
	if merr == nil {
		fmt.Println(string(out))
	}
	return err
}

// jobsSummary renders the per-job outcomes for the printout (nil-safe).
func jobsSummary(res *ops.OneShotResult) any {
	if res == nil {
		return nil
	}
	return res.Jobs
}

// stagingDirForSweep resolves the tus staging location for the one-shot
// sweep (TESTORAMA_TUS_STAGING_DIR > the fs storage root's sibling;
// empty = nothing local to sweep).
func stagingDirForSweep(st storage.Storage) string {
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_TUS_STAGING_DIR")); v != "" {
		return v
	}
	if fsys := storage.AsFS(st); fsys != nil {
		if dir, err := fsys.StagingDir("tus-staging"); err == nil {
			return dir
		}
	}
	return ""
}

// tusTTLOrDefault reads TESTORAMA_TUS_TTL (same spelling and default as
// the server's tus plane — internal/server keeps the authoritative
// parse; this mirror only feeds the one-shot sweep).
func tusTTLOrDefault() time.Duration {
	if v := strings.TrimSpace(os.Getenv("TESTORAMA_TUS_TTL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return 24 * time.Hour
}
