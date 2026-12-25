// Default registry contents (spec 09 job table, scoped to what exists in
// this change): gc (retention ladder purge + blob sweep) and audit-prune.
// The outbox prune stays part of the live loop and reconcile keeps its own
// env-driven loop (both noted "—" in the spec-09 table).
package ops

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// GCIntervalFromEnv resolves TESTORAMA_GC_INTERVAL (Go duration, default
// 24h; "0" disables the in-process schedule — the `job run gc` CLI stays
// first-class for central scheduling).
func GCIntervalFromEnv(getenv func(string) string) (time.Duration, error) {
	v := os.Getenv("TESTORAMA_GC_INTERVAL")
	if getenv != nil {
		v = getenv("TESTORAMA_GC_INTERVAL")
	}
	if v == "" {
		return DefaultGCInterval, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("ops: TESTORAMA_GC_INTERVAL must be a non-negative duration, got %q", v)
	}
	return d, nil
}

// DefaultGCAnchor is the spec-09 maintenance window: gc runs daily at
// 02:00, local time.
const DefaultGCAnchor = "02:00"

// GCAnchorFromEnv resolves TESTORAMA_GC_AT — the gc maintenance window's
// wall-clock anchor ("HH:MM", 24h, local; default 02:00 per spec 09;
// "off"/"none" disables anchoring → plain interval schedule from boot).
// Malformed values fail loudly (boot-time validation, like the other
// TESTORAMA_* knobs).
func GCAnchorFromEnv(getenv func(string) string) (string, error) {
	v := os.Getenv("TESTORAMA_GC_AT")
	if getenv != nil {
		v = getenv("TESTORAMA_GC_AT")
	}
	switch v = strings.TrimSpace(v); v {
	case "":
		return DefaultGCAnchor, nil
	case "off", "none":
		return "", nil
	}
	if _, _, err := parseClock(v); err != nil {
		return "", fmt.Errorf("ops: TESTORAMA_GC_AT must be HH:MM or off, got %q", v)
	}
	return v, nil
}

// DefaultDeps assembles the default job set for one process.
type DefaultDeps struct {
	DB         *db.DB
	Store      storage.Storage
	Retention  func() (RetentionView, error) // resolved per run (hot-reloadable)
	GCInterval time.Duration                 // 0 = CLI-only (no schedule)
	// GCAnchor is the gc maintenance-window anchor ("HH:MM", local;
	// "off" disables). Empty = resolve TESTORAMA_GC_AT (default 02:00).
	GCAnchor string
	GCDryRun bool
	// GCConfirm is the >50% mass-deletion guard's confirm token from the
	// CLI --confirm flag (add-storage-analytics-retention A6 follow-up):
	// non-empty wins over the one-shot TESTORAMA_GC_CONFIRM env.
	GCConfirm string
	Metrics   *obs.Metrics
	Now       func() time.Time
}

// RegisterDefaults adds gc + audit-prune + quota to the registry.
func (dd DefaultDeps) RegisterDefaults(r *Registry) error {
	gcOpts := GCOptions{DryRun: dd.GCDryRun, Metrics: dd.Metrics, Now: r.now}
	// interval 0 = CLI-only (central scheduling via `testorama job run gc`).
	interval := dd.GCInterval
	// Maintenance-window anchor (spec 09: daily 02:00 by default): with
	// the default 24h interval this schedules gc at 02:00 local each day;
	// shorter intervals anchor the day's first run and repeat from there.
	anchor := dd.GCAnchor
	if anchor == "" {
		a, err := GCAnchorFromEnv(nil)
		if err != nil {
			return err
		}
		anchor = a
	}
	// The >50% mass-deletion guard's confirm token (add-storage-analytics-
	// retention A6): run `job run gc --dry-run`, read summary.confirm_token,
	// then pass it to the next enforcing run — the CLI --confirm flag (the
	// ergonomic; non-empty wins) or the one-shot TESTORAMA_GC_CONFIRM env
	// (the token binds to the projected run set — a changed world refuses
	// again). One-shot by design; unset it after the confirmed sweep.
	gcOpts.Confirm = strings.TrimSpace(dd.GCConfirm)
	if gcOpts.Confirm == "" {
		gcOpts.Confirm = strings.TrimSpace(os.Getenv("TESTORAMA_GC_CONFIRM"))
	}
	runGC := func(ctx context.Context) (map[string]any, error) {
		view, err := dd.Retention()
		if err != nil {
			return nil, fmt.Errorf("retention config invalid, run skipped: %w", err)
		}
		gcOpts.Now = dd.Now
		summary, err := RunGC(ctx, dd.DB, dd.Store, view, gcOpts)
		if summary != nil {
			// json-serializable copy for the audit/event payload. The access
			// grace's keys (add-access-aware-retention, design §4) ride the
			// same payload unchanged in shape — snake_case on the wire.
			out := map[string]any{"dry_run": summary.DryRun,
				"attachments_tombstoned":       summary.AttachmentsTombstoned,
				"raw_objects_deleted":          summary.RawObjectsDeleted,
				"results_deleted":              summary.ResultsDeleted,
				"testruns_deleted":             summary.TestRunsDeleted,
				"blobs_deleted":                summary.BlobsDeleted,
				"blobs_missing_flagged":        summary.BlobsMissingFlagged,
				"blobs_flag_cleared":           summary.BlobsFlagCleared,
				"bytes_freed":                  summary.BytesFreed,
				"runs_total":                   summary.RunsTotal,
				"runs_projected":               summary.RunsProjected,
				"mass_deletion":                summary.MassDeletion,
				"confirm_token":                summary.ConfirmToken,
				"errors":                       summary.Errors,
				"access_grace_days":            summary.AccessGraceDays,
				"access_held_attachments":      summary.AccessHeldAttachments,
				"access_held_attachment_bytes": summary.AccessHeldAttachmentBytes,
				"access_held_raw_results":      summary.AccessHeldRawResults,
				"access_held_raw_bytes":        summary.AccessHeldRawBytes,
				"access_held_results":          summary.AccessHeldResults,
				"access_held_result_bytes":     summary.AccessHeldResultBytes,
				"access_held_testruns":         summary.AccessHeldTestRuns,
				"access_held_testrun_bytes":    summary.AccessHeldTestRunBytes,
				"access_held_packs":            summary.AccessHeldPacks,
				"access_held_pack_bytes":       summary.AccessHeldPackBytes,
				"access_held_blobs":            summary.AccessHeldBlobs,
				"access_held_blob_bytes":       summary.AccessHeldBlobBytes,
				"cold_after_days":              summary.ColdAfterDays,
				"cold_moved_blobs":             summary.ColdMovedBlobs,
				"cold_moved_blob_bytes":        summary.ColdMovedBlobBytes,
				"cold_moved_packs":             summary.ColdMovedPacks,
				"cold_moved_pack_bytes":        summary.ColdMovedPackBytes,
				"cold_pending":                 summary.ColdPending,
				"cold_residues_deleted":        summary.ColdResiduesDeleted,
				"cold_places_corrected":        summary.ColdPlacesCorrected,
				"cold_errors":                  summary.ColdErrors}
			return out, err
		}
		return nil, err
	}
	if err := r.Register(Job{
		Name:     JobGC,
		Interval: interval,
		Anchor:   anchor,
		Run:      runGC,
	}); err != nil {
		return err
	}
	if err := r.Register(Job{
		Name:       JobAuditPrune,
		Interval:   DefaultAuditPruneInterval,
		RunOnStart: true,
		Run: func(ctx context.Context) (map[string]any, error) {
			view, err := dd.Retention()
			if err != nil {
				return nil, fmt.Errorf("retention config invalid, run skipped: %w", err)
			}
			n, err := pruneAudit(ctx, dd.DB, view.AuditDays, dd.Now)
			return map[string]any{"deleted": n, "days": view.AuditDays}, err
		},
	}); err != nil {
		return err
	}
	if err := dd.registerQuota(r); err != nil {
		return err
	}
	if err := dd.registerAnalytics(r); err != nil {
		return err
	}
	return dd.registerUsageRefresh(r)
}

// registerUsageRefresh adds the throttled usage-recompute listener
// (openspec fix-usage-freshness): testrun.finished outbox events arm a
// recompute of the usage rollup at most one window later, never
// starved by sustained traffic (the owner's throttle law — see
// usage_refresh.go). The state-snapshot job is the pattern: a registry
// job at UsageRefreshPollInterval whose Run is one Tick, single-writer
// behind the DB lease. TESTORAMA_USAGE_REFRESH_DEBOUNCE resolves the
// window (default 60s); "0" disables the listener entirely — the
// hourly analytics-rollup pass stays the usage floor either way.
func (dd DefaultDeps) registerUsageRefresh(r *Registry) error {
	window, err := UsageRefreshWindowFromEnv(nil)
	if err != nil {
		return err
	}
	if window <= 0 {
		r.log.Info("usage-refresh: listener disabled (TESTORAMA_USAGE_REFRESH_DEBOUNCE=0); " +
			"the hourly analytics job remains the usage floor")
		return nil
	}
	ref := NewUsageRefresher(dd.DB, window, UsageRefreshOptions{Now: dd.Now})
	return r.Register(Job{
		Name:     JobUsageRefresh,
		Interval: UsageRefreshPollInterval,
		// QuietWhen (the audit-noise law): a pass with no recompute
		// writes no audit row — audit volume equals recompute volume
		// (≤ 1/window), like the snapshot debouncer's quiet polls.
		QuietWhen: func(summary map[string]any) bool {
			fired, _ := summary["recomputed"].(bool)
			return !fired
		},
		Run: ref.Tick,
	})
}

// QuotaIntervalFromEnv resolves TESTORAMA_QUOTA_INTERVAL (Go duration,
// default 1h; "0" disables the in-process schedule — `testorama job run
// quota` stays first-class for central scheduling).
func QuotaIntervalFromEnv(getenv func(string) string) (time.Duration, error) {
	v := os.Getenv("TESTORAMA_QUOTA_INTERVAL")
	if getenv != nil {
		v = getenv("TESTORAMA_QUOTA_INTERVAL")
	}
	if v == "" {
		return DefaultQuotaInterval, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("ops: TESTORAMA_QUOTA_INTERVAL must be a non-negative duration, got %q", v)
	}
	return d, nil
}

// registerQuota adds the quota job (add-storage-quotas). It resolves its
// own interval env so the existing DefaultDeps wiring (serve) registers it
// unchanged: hourly by default, after gc in the registry set. RunOnStart
// (staggered after audit-prune — the registry's boot slots) so usage
// gauges and the soft/unreachable flags exist right after boot, not an
// hour in. No storage backend is touched — enforcement tombstones refs
// (the ladder's own deletion verb); bytes leave the disk at the next gc
// sweep.
func (dd DefaultDeps) registerQuota(r *Registry) error {
	interval, err := QuotaIntervalFromEnv(nil)
	if err != nil {
		return err
	}
	quotaOpts := QuotaOptions{Metrics: dd.Metrics, Now: dd.Now}
	return r.Register(Job{
		Name:       JobQuota,
		Interval:   interval,
		RunOnStart: true,
		Run: func(ctx context.Context) (map[string]any, error) {
			view, err := dd.Retention()
			if err != nil {
				return nil, fmt.Errorf("retention config invalid, run skipped: %w", err)
			}
			quotaOpts.Now = dd.Now
			summary, err := RunQuota(ctx, dd.DB, dd.Store, view, quotaOpts)
			if summary != nil {
				return map[string]any{
					"dry_run":                summary.DryRun,
					"global_used_bytes":      summary.GlobalUsed,
					"global_quota_bytes":     summary.GlobalQuota,
					"ledger_drift":           summary.LedgerDrift,
					"ledger_reconciled":      summary.LedgerFixed,
					"attachments_tombstoned": summary.Tombstoned,
					"raw_marked_pruned":      summary.RawMarked,
					"result_rows_deleted":    summary.RowsDeleted,
					"bytes_freed":            summary.BytesFreed,
					"soft_over":              summary.SoftOver,
					"unreachable":            summary.Unreachable,
					"sweep_runs_deleted":     summary.SweepRunsDeleted,
					"sweep_refused":          summary.SweepRefused,
					"mass_deletion":          summary.MassDeletion,
					"confirm_token":          summary.ConfirmToken,
					"snapshot_written":       summary.SnapshotWritten,
					"errors":                 summary.Errors,
				}, err
			}
			return nil, err
		},
	})
}

// registerAnalytics adds the analytics jobs (add-analytics-foundations
// section 2): the hourly rollup (milestone fills since the watermarks +
// the trailing-day recompute) and the CLI-first-class full reconcile
// (interval 0 — operators run it on demand; `job run analytics-reconcile`).
// RunOnStart lands the boot backfill right after deploy (staggered by
// the registry's boot slots, after audit-prune/quota).
func (dd DefaultDeps) registerAnalytics(r *Registry) error {
	interval, err := AnalyticsIntervalFromEnv(nil)
	if err != nil {
		return err
	}
	opts := AnalyticsOptions{Now: dd.Now}
	if err := r.Register(Job{
		Name:       JobAnalytics,
		Interval:   interval,
		RunOnStart: true,
		Run: func(ctx context.Context) (map[string]any, error) {
			summary, aerr := RunAnalyticsRollup(ctx, dd.DB, opts)
			if summary != nil {
				return summary.report(), aerr
			}
			return nil, aerr
		},
	}); err != nil {
		return err
	}
	return r.Register(Job{
		Name:     JobAnalyticsReconcile,
		Interval: 0, // CLI one-shot only: the full pass is an operator call
		Run: func(ctx context.Context) (map[string]any, error) {
			summary, aerr := RunAnalyticsReconcile(ctx, dd.DB, opts)
			if summary != nil {
				return summary.report(), aerr
			}
			return nil, aerr
		},
	})
}

// report renders a summary for the audit row / job.finished payload.
func (s *AnalyticsSummary) report() map[string]any {
	return map[string]any{
		"runs_walked": s.RunsWalked, "result_batches": s.ResultBatches,
		"milestones_filled": s.MilestonesFilled, "verdicts_changed": s.VerdictsChanged,
		"projects_rolled": s.ProjectsRolled, "days_rolled": s.DaysRolled,
		"rows_written": s.RowsWritten, "backlog": s.Backlog,
	}
}

// report renders the reconcile summary.
func (s *AnalyticsReconcileSummary) report() map[string]any {
	return map[string]any{
		"milestones_walked": s.MilestonesWalked, "cases_upserted": s.CasesUpserted,
		"cases_deleted": s.CasesDeleted, "verdicts_changed": s.VerdictsChanged,
		"projects_rolled": s.ProjectsRolled, "days_rolled": s.DaysRolled,
		"rows_written": s.RowsWritten,
	}
}

// pruneAudit applies the audit retention window (spec 09: audit rows are
// operational state, own retention — never snapshotted).
func pruneAudit(ctx context.Context, d *db.DB, days int, now func() time.Time) (int64, error) {
	if now == nil {
		now = time.Now
	}
	cutoff := daysBefore(now().UnixMilli(), days)
	res, err := d.Write.ExecContext(ctx, d.Rebind(
		`DELETE FROM audit_log WHERE created_at < ?`), cutoff)
	if err != nil {
		return 0, fmt.Errorf("audit prune: %w", err)
	}
	return res.RowsAffected()
}
