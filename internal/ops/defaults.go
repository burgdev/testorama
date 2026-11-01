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
	Metrics  *obs.Metrics
	Now      func() time.Time
}

// RegisterDefaults adds gc + audit-prune to the registry.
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
	runGC := func(ctx context.Context) (map[string]any, error) {
		view, err := dd.Retention()
		if err != nil {
			return nil, fmt.Errorf("retention config invalid, run skipped: %w", err)
		}
		gcOpts.Now = dd.Now
		summary, err := RunGC(ctx, dd.DB, dd.Store, view, gcOpts)
		if summary != nil {
			// json-serializable copy for the audit/event payload
			out := map[string]any{"dry_run": summary.DryRun,
				"attachments_tombstoned": summary.AttachmentsTombstoned,
				"raw_objects_deleted":    summary.RawObjectsDeleted,
				"results_deleted":        summary.ResultsDeleted,
				"launches_deleted":       summary.LaunchesDeleted,
				"blobs_deleted":          summary.BlobsDeleted,
				"bytes_freed":            summary.BytesFreed,
				"errors":                 summary.Errors}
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
	return r.Register(Job{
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
	})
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
