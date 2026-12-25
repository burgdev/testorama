// job: one-shot registry runs for centrally scheduled deployments (spec 09
// job table: `testorama job run <name>` on system cron / Kubernetes
// CronJob — both models first-class). `job list` shows the registry.
package full

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// jobEnv opens db + storage from the environment (same resolution as Serve).
func jobEnv() (*config.Config, *db.DB, storage.Storage, error) {
	cfg, err := config.FromEnv()
	if err != nil {
		return nil, nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := d.Migrate(ctx); err != nil {
		_ = d.Close() // an abort path: the step's own error is returned; closing the just-opened pools releases idle connections
		return nil, nil, nil, err
	}
	st, err := storage.OpenPair(cfg.StorageURL, cfg.StorageColdURL, cfg.StorageOptions())
	if err != nil {
		_ = d.Close() // an abort path: the step's own error is returned; closing the just-opened pools releases idle connections
		return nil, nil, nil, err
	}
	// Fail loud on retention/GC env typos, exactly like Serve.
	if _, err := ops.RetentionFromEnv(os.Getenv); err != nil {
		_ = d.Close() // an abort path: the env typo's error is returned; closing the just-opened pools releases idle connections
		return nil, nil, nil, err
	}
	if _, err := ops.GCIntervalFromEnv(nil); err != nil {
		_ = d.Close() // an abort path: the env typo's error is returned; closing the just-opened pools releases idle connections
		return nil, nil, nil, err
	}
	return cfg, d, st, nil
}

// buildJobRegistry assembles the default registry (gc + audit-prune) with
// the given dry-run mode and the gc mass-deletion confirm token
// (--confirm; "" = the TESTORAMA_GC_CONFIRM env fallback). Interval is 0:
// a one-shot CLI never schedules.
func buildJobRegistry(cfg *config.Config, d *db.DB, st storage.Storage, dryRun bool, confirm string) (*ops.Registry, error) {
	envLadder, err := ops.RetentionFromEnv(os.Getenv)
	if err != nil {
		return nil, err
	}
	retention := func() (ops.RetentionView, error) {
		dir, lerr := config.LoadDir(cfg.ConfigDir)
		if lerr != nil || cfg.ConfigDir == "" {
			dir = nil
		}
		return ops.ResolveRetention(envLadder, dir)
	}
	reg := ops.NewRegistry(d, ops.RegistryOptions{})
	if err := (ops.DefaultDeps{
		DB: d, Store: st, Retention: retention, GCInterval: 0, GCDryRun: dryRun,
		GCConfirm: confirm,
	}).RegisterDefaults(reg); err != nil {
		return nil, err
	}
	return reg, nil
}

func jobList() error {
	cfg, d, st, err := jobEnv()
	if err != nil {
		return err
	}
	defer d.Close()
	_ = st
	reg, err := buildJobRegistry(cfg, d, st, false, "")
	if err != nil {
		return err
	}
	for _, j := range reg.Jobs() {
		sched := "manual"
		if j.Interval > 0 {
			sched = j.Interval.String()
		}
		fmt.Printf("%-12s schedule=%s\n", j.Name, sched)
	}
	rows, err := d.ListJobs(context.Background())
	if err == nil && len(rows) > 0 {
		fmt.Println("\nleases:")
		for _, r := range rows {
			state := "unleased"
			if r.LeaseUntil > time.Now().UnixMilli() {
				state = "owner=" + r.Owner
			}
			fmt.Printf("%-12s runs=%d last=%s %s\n", r.Name, r.Runs, r.LastOutcome, state)
		}
	}
	return nil
}

// jobRunExec runs one registry job (the pflag-parsed `admin job run` and
// the legacy `job run` alias both land here). confirm is the gc
// mass-deletion guard's token (--confirm; empty = the env fallback).
func jobRunExec(name string, dryRun bool, confirm string) error {
	cfg, d, st, err := jobEnv()
	if err != nil {
		return err
	}
	defer d.Close()
	reg, err := buildJobRegistry(cfg, d, st, dryRun, confirm)
	if err != nil {
		return err
	}
	// Interrupt handling mirrors Serve: a gc sweep on a big bucket must
	// still shut down cleanly on SIGTERM.
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	summary, runErr := reg.RunOnce(ctx, name)
	out, merr := json.MarshalIndent(summary, "", "  ")
	if merr == nil && summary != nil {
		fmt.Println(string(out))
	}
	return runErr
}
