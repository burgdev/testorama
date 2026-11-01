// job: one-shot registry runs for centrally scheduled deployments (spec 09
// job table: `testorama job run <name>` on system cron / Kubernetes
// CronJob — both models first-class). `job list` shows the registry.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

func jobCmd(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: testorama job run <name> [--dry-run] | testorama job list")
	}
	switch args[0] {
	case "list":
		return jobList()
	case "run":
		return jobRun(args[1:])
	default:
		return fmt.Errorf("job: unknown subcommand %q (want run|list)", args[0])
	}
}

// jobEnv opens db + storage from the environment (same resolution as serve).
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
		d.Close()
		return nil, nil, nil, err
	}
	st, err := storage.Open(cfg.StorageURL)
	if err != nil {
		d.Close()
		return nil, nil, nil, err
	}
	// Fail loud on retention/GC env typos, exactly like serve.
	if _, err := ops.RetentionFromEnv(os.Getenv); err != nil {
		d.Close()
		return nil, nil, nil, err
	}
	if _, err := ops.GCIntervalFromEnv(nil); err != nil {
		d.Close()
		return nil, nil, nil, err
	}
	return cfg, d, st, nil
}

// buildJobRegistry assembles the default registry (gc + audit-prune) with
// the given dry-run mode. Interval is 0: a one-shot CLI never schedules.
func buildJobRegistry(cfg *config.Config, d *db.DB, st storage.Storage, dryRun bool) (*ops.Registry, error) {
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
	reg, err := buildJobRegistry(cfg, d, st, false)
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

func jobRun(args []string) error {
	// Spec-09 syntax is `job run <name> [--dry-run]` — the flag may follow
	// the positional, which Go's flag package does not parse, so scan
	// manually and reject unknown dash-arguments loudly.
	dryRun := false
	var pos []string
	for _, a := range args {
		switch a {
		case "--dry-run", "-dry-run":
			dryRun = true
		case "--dry-run=true", "--dry-run=false":
			dryRun = strings.HasSuffix(a, "true")
		default:
			if strings.HasPrefix(a, "-") {
				return fmt.Errorf("job run: unknown flag %q (known: --dry-run)", a)
			}
			pos = append(pos, a)
		}
	}
	if len(pos) != 1 {
		return fmt.Errorf("usage: testorama job run <name> [--dry-run]")
	}
	name := pos[0]
	cfg, d, st, err := jobEnv()
	if err != nil {
		return err
	}
	defer d.Close()
	reg, err := buildJobRegistry(cfg, d, st, dryRun)
	if err != nil {
		return err
	}
	// Interrupt handling mirrors serve: a gc sweep on a big bucket must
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
