// oneshot.go — the jobs one-shot pass (openspec add-serverless-deploy
// task 4b, USER RULING): "serve disables the in-process scheduler;
// testorama-srv jobs runs one pass for any platform scheduler; advisory
// lock = overlap guard". Scale-to-zero deployments have no resident
// worker, so the maintenance that the self-host binary runs in-process
// (the spec-09 registry) becomes ONE pass a platform scheduler triggers
// — Scaleway Serverless Jobs schedule, Cloud Scheduler → Run Job, k8s
// CronJob, plain cron:
//
//	testo-server jobs   →  advisory lock  →  migrations  →  gc +
//	                       audit-prune + quota + analytics  →  exit 0
//
// Overlap safety is TWO layers deep. The pg advisory lock serializes
// whole passes (a cron firing mid-pass skips cleanly — idempotent
// maintenance never needs to pile up). The per-job DB leases (RunOnce)
// remain underneath: a mixed fleet (one self-host worker + cron one-shot
// passes against the same DB) still never double-runs a job. SQLite
// deployments (the full binary's single-box lane) have no advisory lock:
// the file DB's single-writer BEGIN IMMEDIATE discipline plus the job
// leases carry the same guarantee.
package ops

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// AdvisoryPassLockKey is the stable Postgres advisory-lock key for the
// one-shot pass ("TORAJOB" as a 7-byte literal — session-scoped
// pg_try_advisory_lock space, never written to a table, so the value is
// an arbitrary constant that must simply never change).
const AdvisoryPassLockKey int64 = 0x544F52414A4F42

// OneShotJobs is the pass's job order: the registry's recurring set
// (everything the worker role schedules — analytics-reconcile stays out:
// interval 0, the operator's on-demand full pass).
var OneShotJobs = []string{JobGC, JobAuditPrune, JobQuota, JobAnalytics}

// OneShotResult is the pass outcome (the CLI printout + tests).
type OneShotResult struct {
	// Skipped names why the pass did not run ("" when it ran): the
	// advisory lock was held — another pass (cron overlap or a racing
	// scheduler) owns the maintenance window.
	Skipped string
	// Migrated reports whether the embedded migrations were applied
	// (the pass ALWAYS migrates first; false + no error = already
	// current — goose is idempotent, the flag reflects work done).
	Migrated bool
	// Jobs carries each job's RunOnce summary in pass order (a lease-held
	// job reports {"outcome":"skipped"} — a mixed fleet, not an error).
	Jobs []map[string]any
}

// RunOneShotPass runs the full maintenance pass under the advisory-lock
// overlap guard (see the package comment): lock → migrate → one pass of
// the recurring registry jobs → release. The per-job DB leases stay
// active underneath (RunOnce), so a concurrent worker-role process
// anywhere in the fleet still wins exactly one execution of each job.
// A job ERROR does not abort the pass (maintenance jobs are independent;
// quota and analytics still run when gc trips its mass-deletion guard) —
// errors are joined into the returned error and every summary carries
// its own outcome.
func RunOneShotPass(ctx context.Context, cfg *config.Config, d *db.DB, st storage.Storage, log *slog.Logger) (*OneShotResult, error) {
	if log == nil {
		log = slog.Default()
	}
	release, free, err := AcquireAdvisoryPass(ctx, d)
	if err != nil {
		return nil, fmt.Errorf("jobs pass: advisory lock: %w", err)
	}
	if !free {
		log.Info("jobs pass skipped: another pass holds the advisory lock (cron overlap is safe — maintenance is idempotent and lease-guarded)")
		return &OneShotResult{Skipped: "advisory lock held by another pass"}, nil
	}
	defer release()

	// Migrations FIRST (the ruling): the pass is the deploy step that
	// guarantees the schema — serve boots with migrations off by default
	// in this flavor, so this is where DDL happens. Idempotent; under
	// the lock, so two schedulers can never race goose.
	if err := d.Migrate(ctx); err != nil {
		return nil, fmt.Errorf("jobs pass: migrate: %w", err)
	}

	// The registry: same defaults the worker role registers, no
	// scheduling (RunOnce is the only entry point here).
	envLadder, err := RetentionFromEnv(os.Getenv)
	if err != nil {
		return nil, err
	}
	retention := func() (RetentionView, error) {
		dir, lerr := config.LoadDir(cfg.ConfigDir)
		if lerr != nil || cfg.ConfigDir == "" {
			dir = nil
		}
		return ResolveRetention(envLadder, dir)
	}
	reg := NewRegistry(d, RegistryOptions{})
	if err := (DefaultDeps{
		DB: d, Store: st, Retention: retention, GCInterval: 0,
	}).RegisterDefaults(reg); err != nil {
		return nil, err
	}

	res := &OneShotResult{Migrated: true}
	var jobErrs []error
	for _, name := range OneShotJobs {
		summary, rerr := reg.RunOnce(ctx, name)
		if summary != nil {
			res.Jobs = append(res.Jobs, summary)
		}
		if rerr != nil {
			log.Error("jobs pass: job failed (pass continues)", "job", name, "err", rerr.Error())
			jobErrs = append(jobErrs, fmt.Errorf("%s: %w", name, rerr))
		}
	}
	return res, errors.Join(jobErrs...)
}

// AcquireAdvisoryPass tries the session-scoped pg advisory lock on a
// DEDICATED pooled connection (advisory locks are per-session: the
// connection is held for the guarded section and the release returns it
// to the pool). Non-Postgres dialects are a no-op guard (always free —
// SQLite's single-writer BEGIN IMMEDIATE discipline serializes writers
// on the file itself). free=false means another pass holds the lock.
func AcquireAdvisoryPass(ctx context.Context, d *db.DB) (release func(), free bool, err error) {
	if d.Dialect != db.DialectPostgres {
		return func() {}, true, nil
	}
	conn, err := d.Write.Conn(ctx)
	if err != nil {
		return nil, false, err
	}
	var got bool
	if err := conn.QueryRowContext(ctx,
		`SELECT pg_try_advisory_lock($1)`, AdvisoryPassLockKey).Scan(&got); err != nil {
		_ = conn.Close()
		return nil, false, err
	}
	if !got {
		_ = conn.Close()
		return nil, false, nil
	}
	return func() {
		// Unlock on a short context DETACHED from the guarded one
		// (fix-lint-context R-LC-2: its values kept, its cancellation
		// dropped): the guarded ctx may already be dying, and the unlock
		// must still reach the server before the connection returns to the
		// pool (a pooled session holding the lock would block every later
		// pass until the pool recycles it).
		rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_, _ = conn.ExecContext(rctx, `SELECT pg_advisory_unlock($1)`, AdvisoryPassLockKey)
		_ = conn.Close()
	}, true, nil
}
