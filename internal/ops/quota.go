// Byte quotas via the blob ledger (openspec add-storage-quotas, spec 03):
// dedup-aware usage accounting (one blobs row per content-addressed hash,
// refcount = live attachment refs) and a hard ceiling enforced through the
// SAME tier ladder the time-retention purge walks — oldest-first within
// tier, age-blind — so there is one deletion policy with two triggers.
//
// Job shape (registry name "quota", default hourly):
//
//	A. drift-reconcile sub-pass: re-derive refcounts from the attachment
//	   rows, log + fix drift (the maintained paths — put ++, tombstone --,
//	   sweep row-drop — cannot undercount; cascaded hard-deletes can only
//	   leave refcounts too high, the safe direction for a ceiling).
//	B. usage from the LEDGER ONLY (zero storage-backend calls): global =
//	   SUM(size) WHERE refcount > 0; per project = SUM(size) over the
//	   DISTINCT hashes the project's live attachment rows reference.
//	C. enforcement, per explicitly-quota'd project then globally, walking
//	   the SAME ladder the time-retention purge walks, verbatim, tier by
//	   tier: attachments.large (size > ladder.large_size) → the
//	   attachments floor → raw.passed → raw.failed → result rows —
//	   oldest-first (stored_at / created_at) within each tier, AGE-BLIND
//	   (the ladder's day cutoffs do not apply), stopping the moment the
//	   scope is within its limit. Live testRuns are never touched (the
//	   same guard as the gc purge), nor are PINNED runs (add-storage-
//	   analytics-retention: pinned bytes keep counting toward quota —
//	   a scope over quota with only pinned/keep-protected data remaining
//	   is quota-unreachable); keep-rule protection holds through
//	   the rows tier (a result carrying a live keep-rule attachment is
//	   never hard-deleted). The attachment tiers TOMBSTONE refs and
//	   decrement the ledger (the ladder's own deletion verb — the bytes
//	   leave the disk at the next gc sweep); the raw tiers tombstone raw
//	   (raw_deleted_at, swept by the next gc run); the rows tier
//	   hard-deletes result rows, decrementing the ledger for their
//	   cascaded live refs in the same tx. If the limit still cannot be
//	   met, everything deletable was deleted and the scope is reported
//	   quota-unreachable (metric + status flag) instead.
//	D. observability: testorama_storage_usage_bytes{scope, project} and
//	   testorama_quota_unreachable{scope, project} gauges (capped vecs),
//	   soft-limit flags at 80%, and the last-run state surfaced on
//	   /api/v1/status.
//
// Quotas are OFF by default (0): the job still reconciles and emits usage
// gauges — two aggregate SUMs over the indexed ledger, no backend calls —
// and enforces nothing.
package ops

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// DefaultQuotaSoftPct is the soft-limit threshold (usage/quota at which the
// job flags pressure before the hard ceiling hits).
const DefaultQuotaSoftPct = 0.8

// QuotaView is the resolved quota surface (storage.yaml + projects/*.yaml,
// env wins over the dir; resolved with the retention view so one closure
// feeds both jobs). GlobalBytes 0 = off. Projects maps an EXPLICIT
// per-project ceiling — the project key is exact, no pattern matching; the
// global ceiling is a fleet total, not a per-project default (a project
// without its own ceiling is bounded only by the global quota).
type QuotaView struct {
	GlobalBytes int64
	Projects    map[string]int64
}

// For returns the explicit per-project limit (ok=false when unset).
func (v QuotaView) For(project string) (int64, bool) {
	n, ok := v.Projects[project]
	return n, ok
}

// QuotaFromEnv parses TESTORAMA_QUOTA_GLOBAL_BYTES (non-negative integer
// bytes; 0 = off). set=false when unset.
func QuotaFromEnv(getenv func(string) string) (n int64, set bool, err error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	v := strings.TrimSpace(getenv("TESTORAMA_QUOTA_GLOBAL_BYTES"))
	if v == "" {
		return 0, false, nil
	}
	n, perr := strconv.ParseInt(v, 10, 64)
	if perr != nil || n < 0 {
		return 0, false, fmt.Errorf("ops: TESTORAMA_QUOTA_GLOBAL_BYTES must be a non-negative integer (bytes), got %q", v)
	}
	return n, true, nil
}

// resolveQuota combines dir < env into the quota view (spec 09 precedence).
func resolveQuota(envBytes int64, envSet bool, dir *config.DirConfig) QuotaView {
	qv := QuotaView{GlobalBytes: 0, Projects: map[string]int64{}}
	if dir != nil && dir.Storage != nil && dir.Storage.Quota.GlobalBytes != nil {
		qv.GlobalBytes = *dir.Storage.Quota.GlobalBytes
	}
	if envSet {
		qv.GlobalBytes = envBytes
	}
	if dir != nil {
		for id, pf := range dir.Projects {
			if pf.Storage.QuotaBytes != nil {
				qv.Projects[id] = *pf.Storage.QuotaBytes
			}
		}
	}
	return qv
}

// ResolveQuotaView is the status-endpoint entry: env + config dir → quota
// view (quota-only parse; a malformed retention env knob elsewhere must not
// take usage reporting down with it).
func ResolveQuotaView(getenv func(string) string, dir *config.DirConfig) (QuotaView, error) {
	n, set, err := QuotaFromEnv(getenv)
	if err != nil {
		return QuotaView{Projects: map[string]int64{}}, err
	}
	return resolveQuota(n, set, dir), nil
}

// --- usage (ledger only — zero storage-backend calls) -------------------------

// GlobalUsage returns the fleet usage: SUM(blobs.size) WHERE refcount > 0 —
// a blob costs once however many projects reference it.
func GlobalUsage(ctx context.Context, d *db.DB) (int64, error) {
	var n int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(size), 0) FROM blobs WHERE refcount > 0`).Scan(&n); err != nil {
		return 0, fmt.Errorf("quota: global usage: %w", err)
	}
	return n, nil
}

// ProjectUsage returns one project's usage: SUM(blobs.size) over the
// DISTINCT hashes the project's live attachment rows reference. A blob
// shared with another project counts fully here — per-project ceilings are
// independent; dedup only collapses the GLOBAL bill (and the disk).
// The LEDGER is the size truth by law (TestQuotaLedgerSizeHealed-
// Enforcement): legacy zero-size attachment rows are healed in blobs
// only — usage must read blobs.size, never attachments.size.
func ProjectUsage(ctx context.Context, d *db.DB, project string) (int64, error) {
	var n int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(`
		SELECT COALESCE(SUM(b.size), 0)
		FROM (SELECT DISTINCT org_id, hash FROM attachments WHERE project_id = ? AND deleted_at IS NULL) live
		JOIN blobs b ON b.hash = live.hash AND b.org_id = live.org_id`),
		project).Scan(&n); err != nil {
		return 0, fmt.Errorf("quota: project usage: %w", err)
	}
	return n, nil
}

// ProjectUsageAll returns every project's usage in one grouped query (the
// job's per-scope pass and the status snapshot share it). The DISTINCT
// (project_id, org_id, hash) projection is covered in scan order by the
// partial ix_attachments_live index (migration 00041) — no DISTINCT
// sort; the size comes from the LEDGER join (the size-truth law above).
// Owner-shape evidence: 14.0s pre-index → ~1.8s with the index at
// ~300k live refs (the remaining cost is ~300k blobs PK dives — the
// precompute follow-up in the change's design.md).
func ProjectUsageAll(ctx context.Context, d *db.DB) (map[string]int64, error) {
	rows, err := d.Read.QueryContext(ctx, `
		SELECT live.project_id, COALESCE(SUM(b.size), 0)
		FROM (SELECT DISTINCT project_id, org_id, hash FROM attachments WHERE deleted_at IS NULL) live
		JOIN blobs b ON b.hash = live.hash AND b.org_id = live.org_id
		GROUP BY live.project_id`)
	if err != nil {
		return nil, fmt.Errorf("quota: project usage map: %w", err)
	}
	defer rows.Close()
	out := map[string]int64{}
	for rows.Next() {
		var p string
		var n int64
		if err := rows.Scan(&p, &n); err != nil {
			return nil, err
		}
		out[p] = n
	}
	return out, rows.Err()
}

// ProjectUsageView is one project's row in the status snapshot.
type ProjectUsageView struct {
	ID          string   `json:"id"`
	Used        int64    `json:"used"`
	Quota       *int64   `json:"quota"`             // null = no explicit per-project ceiling
	Pct         *float64 `json:"pct"`               // null when no quota (or quota off)
	OverSoft    bool     `json:"over_soft"`         // ≥ 80% of the quota
	Unreachable bool     `json:"quota_unreachable"` // last enforcement was blocked by keep rules
}

// UsageSnapshot is the /api/v1/status usage view (status:read scope): all
// numbers come from the ledger; no storage backend is touched.
type UsageSnapshot struct {
	GlobalBytes int64              `json:"global_bytes"` // used bytes, fleet-wide
	QuotaBytes  int64              `json:"quota_bytes"`  // global ceiling; 0 = off
	Pct         *float64           `json:"pct"`          // null when quota off
	Projects    []ProjectUsageView `json:"projects"`
}

// SnapshotUsage builds the status snapshot. unreachable marks scopes the
// last quota run reported unreachable (from the job's run state; nil fine).
func SnapshotUsage(ctx context.Context, d *db.DB, qv QuotaView, unreachable map[string]bool) (*UsageSnapshot, error) {
	per, err := ProjectUsageAll(ctx, d)
	if err != nil {
		return nil, err
	}
	global, err := GlobalUsage(ctx, d)
	if err != nil {
		return nil, err
	}
	projects, err := listProjects(ctx, d)
	if err != nil {
		return nil, err
	}
	snap := &UsageSnapshot{GlobalBytes: global, QuotaBytes: qv.GlobalBytes, Projects: []ProjectUsageView{}}
	if qv.GlobalBytes > 0 {
		pct := float64(global) / float64(qv.GlobalBytes)
		snap.Pct = &pct
	}
	for _, p := range projects {
		v := ProjectUsageView{ID: p, Used: per[p], Unreachable: unreachable[p]}
		if limit, ok := qv.For(p); ok && limit > 0 {
			pct := float64(v.Used) / float64(limit)
			v.Quota = &limit
			v.Pct = &pct
			v.OverSoft = pct >= DefaultQuotaSoftPct
		}
		snap.Projects = append(snap.Projects, v)
	}
	return snap, nil
}

// --- drift reconcile (sub-pass A) ---------------------------------------------

// ReconcileLedger re-derives the blobs ledger from the attachment rows:
// refcounts are recomputed, live hashes missing a row are inserted (size
// from the rows; 0 when the DB never saw one), and rows no attachment row
// references anymore are dropped. Returns (fixes, driftedHashesSeen) — the
// drift count is reported BEFORE fixing so operators see it in the audit
// payload even when the fix is a no-op difference.
func ReconcileLedger(ctx context.Context, d *db.DB, log *slog.Logger) (fixes, drifted int64, err error) {
	if log == nil {
		log = slog.Default()
	}
	// Drift report first (refcount ≠ live-refs), then the set-based fixes.
	// Live refs = result attachment rows + comment attachment refs
	// (add-case-collaboration: the comment row holds refs — both planes
	// count, or the reconcile would strand comment blobs).
	rows, qerr := d.Read.QueryContext(ctx, `
		SELECT b.hash, b.refcount, COALESCE(live.n, 0)
		FROM blobs b
		LEFT JOIN (SELECT org_id, hash, SUM(n) n FROM (
			SELECT org_id, hash, COUNT(*) n FROM attachments WHERE deleted_at IS NULL GROUP BY org_id, hash
			UNION ALL
			SELECT org_id, hash, COUNT(*) n FROM case_comment_attachments GROUP BY org_id, hash
		) u GROUP BY org_id, hash) live
			ON live.hash = b.hash AND live.org_id = b.org_id
		WHERE b.refcount <> COALESCE(live.n, 0)`)
	if qerr != nil {
		return 0, 0, fmt.Errorf("quota: reconcile drift scan: %w", qerr)
	}
	var examples []string
	for rows.Next() {
		var h string
		var have, want int64
		if serr := rows.Scan(&h, &have, &want); serr != nil {
			rows.Close()
			return 0, 0, serr
		}
		drifted++
		if len(examples) < 5 {
			examples = append(examples, fmt.Sprintf("%s(%d→%d)", shortHash(h), have, want))
		}
	}
	if rerr := rows.Err(); rerr != nil {
		rows.Close()
		return 0, 0, rerr
	}
	rows.Close()
	if drifted > 0 {
		log.Warn("quota: ledger drift reconciled", "hashes", drifted, "examples", strings.Join(examples, ", "))
	}

	// (1) refcounts ← live refs (portable correlated update). The WHERE
	// guard narrows the write to drifted rows AND closes the lost-update
	// race with a concurrent put: an unguarded UPDATE recomputes every
	// row from this statement's snapshot, so on PG READ COMMITTED a put
	// that commits mid-scan gets its refcount+1 overwritten with the
	// stale count. With the guard, a row whose count already matches is
	// never a target (no lock taken, no rewrite); only rows that actually
	// drifted — cascaded hard-deletes, which can only OVERcount — are
	// corrected.
	if _, err := d.Write.ExecContext(ctx, `
		UPDATE blobs SET refcount =
			(SELECT COUNT(*) FROM attachments a WHERE a.hash = blobs.hash AND a.org_id = blobs.org_id AND a.deleted_at IS NULL)
			+ (SELECT COUNT(*) FROM case_comment_attachments c WHERE c.hash = blobs.hash AND c.org_id = blobs.org_id)
		WHERE refcount <>
			(SELECT COUNT(*) FROM attachments a WHERE a.hash = blobs.hash AND a.org_id = blobs.org_id AND a.deleted_at IS NULL)
			+ (SELECT COUNT(*) FROM case_comment_attachments c WHERE c.hash = blobs.hash AND c.org_id = blobs.org_id)`); err != nil {
		return fixes, drifted, fmt.Errorf("quota: reconcile refcounts: %w", err)
	}
	// (2) missing rows for live hashes (legacy puts, crashed writes).
	res, err := d.Write.ExecContext(ctx, `
		INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
		SELECT org_id, hash, MAX(size), 0, SUM(n), MIN(stored_at) FROM (
			SELECT org_id, hash, size, stored_at, COUNT(*) n FROM attachments
			WHERE deleted_at IS NULL AND NOT EXISTS
				(SELECT 1 FROM blobs b WHERE b.org_id = attachments.org_id AND b.hash = attachments.hash)
			GROUP BY org_id, hash, size, stored_at
			UNION ALL
			SELECT c.org_id, c.hash, c.size, cc.created_at, COUNT(*) n FROM case_comment_attachments c
			JOIN case_comments cc ON cc.id = c.comment_id
			WHERE NOT EXISTS
				(SELECT 1 FROM blobs b WHERE b.org_id = c.org_id AND b.hash = c.hash)
			GROUP BY c.org_id, c.hash, c.size, cc.created_at
		) live GROUP BY org_id, hash`)
	if err != nil {
		return fixes, drifted, fmt.Errorf("quota: reconcile inserts: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		fixes += n
		log.Warn("quota: ledger rows re-created for live hashes", "rows", n)
	}
	// (3) rows nothing references anymore (their object died with the last
	// referrer's cascade; a refcount=0 row with only tombstoned refs is
	// kept until those rows cascade away — it counts toward nothing).
	// Comment attachment refs count as live referrers too.
	res, err = d.Write.ExecContext(ctx, `
		DELETE FROM blobs WHERE NOT EXISTS
			(SELECT 1 FROM attachments a WHERE a.hash = blobs.hash AND a.org_id = blobs.org_id)
			AND NOT EXISTS
			(SELECT 1 FROM case_comment_attachments c WHERE c.hash = blobs.hash AND c.org_id = blobs.org_id)`)
	if err != nil {
		return fixes, drifted, fmt.Errorf("quota: reconcile deletes: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		fixes += n
	}
	return fixes + drifted, drifted, nil
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// --- the job -------------------------------------------------------------------

// QuotaOptions tunes one quota pass.
type QuotaOptions struct {
	// DryRun reports without mutating (enforcement planning only).
	DryRun bool
	// SoftPct is the soft-limit fraction (default 0.8).
	SoftPct float64
	// Metrics optionally wires the usage/unreachable gauges + run state.
	Metrics *obs.Metrics
	// Now is the clock (tests inject; default time.Now).
	Now func() time.Time
	// Log is the logger (default slog.Default).
	Log *slog.Logger
}

// QuotaSummary is the run report (audit row, job.finished payload).
type QuotaSummary struct {
	DryRun      bool     `json:"dry_run"`
	GlobalUsed  int64    `json:"global_used_bytes"`
	GlobalQuota int64    `json:"global_quota_bytes"`
	LedgerDrift int64    `json:"ledger_drift"`      // drifted hashes seen (fixed)
	LedgerFixed int64    `json:"ledger_reconciled"` // total fixes incl. re-created rows
	Tombstoned  int64    `json:"attachments_tombstoned"`
	RawMarked   int64    `json:"raw_marked_pruned"`     // raw-tier tombstones (raw_deleted_at set)
	RowsDeleted int64    `json:"result_rows_deleted"`   // rows-tier hard deletes
	BytesFreed  int64    `json:"bytes_freed"`           // ledger usage reduction achieved
	SoftOver    []string `json:"soft_over,omitempty"`   // scopes ≥ 80% after the pass
	Unreachable []string `json:"unreachable,omitempty"` // scopes keep rules/pins keep over quota
	// Pre-quota sweep (A5: retention runs BEFORE quota evaluation).
	SweepRunsDeleted int64 `json:"sweep_runs_deleted"` // TTL run deletions the sweep phase took
	SweepRefused     bool  `json:"sweep_refused"`      // mass-deletion guard refused the sweep; enforcement skipped this run
	SnapshotWritten  bool  `json:"snapshot_written"`   // today's usage_snapshots bucket upserted
	// The refused guard's own state (fix-first ruling #5), threaded so an
	// unattended operator SEES why enforcement skipped — the job.finished
	// payload, the audit row and the log line all carry them.
	MassDeletion bool   `json:"mass_deletion"`           // true when the refusal was the >50% guard
	ConfirmToken string `json:"confirm_token,omitempty"` // the dry-run token to echo for the confirming sweep
	Errors       int64  `json:"errors"`
}

// RunQuota executes one quota pass (sweep → reconcile → usage →
// enforcement → gauges + snapshot). view carries the ladders/rules
// (enforcement reuses them verbatim) and the quota limits (view.Quota).
// store is required for the pre-quota retention sweep (A5: the sweep
// runs BEFORE quota evaluation, on the SAME purge code path the gc job
// walks — one deletion policy, ordered triggers; raw objects the sweep
// frees die here, blob objects at the next gc mark-and-sweep).
func RunQuota(ctx context.Context, d *db.DB, store storage.Storage, view RetentionView, opts QuotaOptions) (*QuotaSummary, error) {
	if opts.SoftPct <= 0 || opts.SoftPct > 1 {
		opts.SoftPct = DefaultQuotaSoftPct
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Log == nil {
		opts.Log = slog.Default()
	}
	if err := view.Global.Validate(); err != nil {
		return nil, err
	}
	s := &QuotaSummary{DryRun: opts.DryRun, GlobalQuota: view.Quota.GlobalBytes}

	// Phase 0 — the retention sweep BEFORE quota evaluation (A5): the
	// same guard-gated ladder purge the gc job walks, so time-expired
	// bytes leave the ledger before quota decides anything. A guard
	// refusal (mass deletion >50% without a confirm token) skips
	// enforcement for this run — age-blind deletion on un-swept usage
	// would delete data the sweep was about to free — but usage, gauges
	// and the snapshot still emit (read-only).
	projects, err := listProjects(ctx, d)
	if err != nil {
		return nil, err
	}
	// GraceDays rides along (fix-first #1): without it the DELETE-intent
	// lane's grace cutoff collapses to "now" and hidden+purge items die
	// immediately — the pre-quota sweep must honor the same 7-day undo
	// window the gc job does.
	gcOpts := GCOptions{DryRun: opts.DryRun, GraceDays: DefaultGCGraceDays,
		MaxDeletesPerSec: 100, Metrics: opts.Metrics, Now: opts.Now, Log: opts.Log}
	var gcS GCSummary
	if err := guardSweep(ctx, d, view, projects, gcOpts, &gcS); err != nil {
		if !errors.Is(err, ErrSweepConfirmRequired) {
			return nil, err
		}
		s.SweepRefused = true
		// The ruling (fix-first #5): the refusal must be VISIBLE to an
		// unattended operator — thread the guard's mass_deletion flag and
		// confirm token into this job's own summary (job.finished payload
		// + audit row) so "why did enforcement skip" answers itself.
		s.MassDeletion = gcS.MassDeletion
		s.ConfirmToken = gcS.ConfirmToken
		opts.Log.Warn("quota: pre-quota sweep refused by the mass-deletion guard — enforcement skipped this run",
			"projected", gcS.RunsProjected, "total", gcS.RunsTotal,
			"mass_deletion", gcS.MassDeletion, "confirm_token", gcS.ConfirmToken,
			"hint", "run `job run gc --dry-run`, then set TESTORAMA_GC_CONFIRM for the confirming sweep")
	} else if err := runRetentionPurge(ctx, d, store, view, projects, gcOpts, &gcS); err != nil {
		return nil, err
	} else {
		s.SweepRunsDeleted = gcS.TestRunsDeleted
	}

	// A. drift reconcile — always in enforcing runs: the ledger is the
	// quota's accounting truth, and enforcement decisions must not act on
	// drifted numbers. Dry-run never mutates (planning only): the ledger
	// is read as-is and the drift counters stay zero.
	var fixes, drift int64
	if !opts.DryRun {
		fixes, drift, err = ReconcileLedger(ctx, d, opts.Log)
		if err != nil {
			return nil, err
		}
	}
	s.LedgerFixed, s.LedgerDrift = fixes, drift

	// B/C. enforcement per explicitly-quota'd project, then the fleet
	// ceiling (oldest-first tier walk inside each scope). SKIPPED when the
	// pre-quota sweep was refused by the mass-deletion guard: acting on
	// un-swept usage would age-blind-delete data the sweep was about to
	// free (A5 ordering, conservative direction).
	unreachable := map[string]bool{}
	if !s.SweepRefused {
		for _, p := range projects {
			limit, ok := view.Quota.For(p)
			if !ok || limit <= 0 {
				continue
			}
			over, err := enforceQuotaScope(ctx, d, view, opts, s, false, p, limit)
			if err != nil {
				return nil, err
			}
			if over {
				unreachable[p] = true
				s.Unreachable = append(s.Unreachable, p)
				opts.Log.Warn("quota: unreachable — keep rules or pins protect everything deletable",
					"project", p, "limit_bytes", limit)
			}
		}
		if view.Quota.GlobalBytes > 0 {
			over, err := enforceQuotaScope(ctx, d, view, opts, s, true, "", view.Quota.GlobalBytes)
			if err != nil {
				return nil, err
			}
			if over {
				unreachable["global"] = true
				s.Unreachable = append(s.Unreachable, "global")
				opts.Log.Warn("quota: global ceiling unreachable — keep rules or pins protect everything deletable",
					"limit_bytes", view.Quota.GlobalBytes)
			}
		}
	}

	// D. final usage → gauges + soft flags + run state.
	global, err := GlobalUsage(ctx, d)
	if err != nil {
		return nil, err
	}
	per, err := ProjectUsageAll(ctx, d)
	if err != nil {
		return nil, err
	}
	s.GlobalUsed = global
	s.SoftOver = []string{}
	if view.Quota.GlobalBytes > 0 && frac(global, view.Quota.GlobalBytes) >= opts.SoftPct {
		s.SoftOver = append(s.SoftOver, "global")
	}
	for _, p := range projects {
		if limit, ok := view.Quota.For(p); ok && limit > 0 && frac(per[p], limit) >= opts.SoftPct {
			s.SoftOver = append(s.SoftOver, p)
		}
	}
	emitQuotaObservability(opts, view, projects, per, global, unreachable, s)

	// E. usage snapshot (add-storage-analytics-retention): today's
	// usage_snapshots bucket from the ledger numbers this pass already
	// computed — no second usage math, no storage-backend calls. Dry-run
	// NEVER writes (fix-first #2: preview must not mutate, snapshots
	// included). Best effort: a failed snapshot write logs, never fails
	// the quota run.
	if !opts.DryRun {
		if err := WriteUsageSnapshots(ctx, d, opts.Now(), per, global); err != nil {
			opts.Log.Warn("quota: usage snapshot write failed", "err", err.Error())
		} else {
			s.SnapshotWritten = true
		}
	}
	return s, nil
}

func frac(used, limit int64) float64 {
	if limit <= 0 {
		return 0
	}
	return float64(used) / float64(limit)
}

func emitQuotaObservability(opts QuotaOptions, view RetentionView, projects []string,
	per map[string]int64, global int64, unreachable map[string]bool, s *QuotaSummary) {
	if opts.Metrics != nil {
		opts.Metrics.StorageUsage.Set(float64(global), "global", "")
		for _, p := range projects {
			opts.Metrics.StorageUsage.Set(float64(per[p]), "project", p)
		}
		for _, p := range projects {
			if limit, ok := view.Quota.For(p); ok && limit > 0 {
				opts.Metrics.QuotaUnreachable.Set(b2f(unreachable[p]), "project", p)
			}
		}
		if view.Quota.GlobalBytes > 0 {
			opts.Metrics.QuotaUnreachable.Set(b2f(unreachable["global"]), "global", "")
		}
		opts.Metrics.SetQuotaRunState(&obs.QuotaRunState{
			CheckedAtMS: opts.Now().UnixMilli(),
			SoftOver:    append([]string(nil), s.SoftOver...),
			Unreachable: append([]string(nil), s.Unreachable...),
		})
	}
}

func b2f(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// --- enforcement (sub-pass C) ---------------------------------------------------

// quotaPageSize bounds the candidate walk's keyset pages (500 rows: cheap
// pages, walk as far as the quota demands).
const quotaPageSize = 500

// quotaTier is one rung of the enforcement ladder — the SAME ladder the
// time-retention purge walks (spec 03), in the same order; the quota job
// only swaps the age cutoff for oldest-first-within-tier.
type quotaTier int

const (
	tierAttLarge  quotaTier = iota // attachments over ladder.large_size
	tierAttFloor                   // the attachments floor
	tierRawPassed                  // raw of passed/skipped results
	tierRawFailed                  // raw of failed/broken/unknown results
	tierRows                       // result rows (hard delete; children cascade)
)

// rawTierStatuses are the result statuses each raw tier covers (mirrors
// Ladder.RawTTLFor's split).
var rawTierStatuses = map[quotaTier][]string{
	tierRawPassed: {"passed", "skipped"},
	tierRawFailed: {"failed", "broken", "unknown"},
}

// enforceQuotaScope brings one scope (a project, or the fleet) within
// limit by walking the ladder tier by tier — attachments.large → the
// attachments floor → raw.passed → raw.failed → rows — oldest-first
// (stored_at / created_at) within tier, AGE-BLIND: the ladder's day
// cutoffs do not apply, only its tier order, per-project keep rules
// (never violated) and the pin rung (pinned runs' data is never the
// quota's to delete; its bytes still count, so pins can make a scope
// quota-unreachable). Attachment tiers tombstone refs (the ladder's own
// deletion verb — the blob objects die at the next GC sweep); the raw
// tiers mark raw pruned (raw_deleted_at; the objects die at the next GC
// sweep); the rows tier hard-deletes result rows, maintaining the ledger
// for their cascaded live refs in the same tx. Live testRuns are never
// touched (the same guard as the gc purge). Returns over=true when the
// limit could not be met (unreachable).
func enforceQuotaScope(ctx context.Context, d *db.DB, view RetentionView, opts QuotaOptions,
	s *QuotaSummary, global bool, project string, limit int64) (over bool, err error) {
	// Scoped accounting: stats per hash over the scope's live refs, sized
	// from the LEDGER (blobs.size) — the same column the usage queries
	// read, so what status reports over is what enforcement frees.
	stats, start, err := quotaScopeStats(ctx, d, global, project)
	if err != nil {
		return false, err
	}
	if start <= limit {
		return false, nil
	}
	freed := int64(0)
	over = true // still over after the whole ladder → unreachable
	for tier := tierAttLarge; tier <= tierRows; tier++ {
		if start-freed <= limit {
			over = false
			break
		}
		done, err := quotaWalkTier(ctx, d, view, opts, s, stats, global, project, tier, limit, start, &freed)
		if err != nil {
			return true, err
		}
		if done {
			over = false
			break
		}
	}
	return over, nil
}

// quotaScopeStats seeds the per-hash accounting for one scope. For a
// project scope live = the project's live refs (usage counts the hash once
// the project's LAST ref dies); for the fleet live = all live refs (the
// blob leaves the global bill only with its last referrer anywhere —
// dedup). size comes from blobs (hash is the ledger's PK, so MAX is the
// row's size): sizes are ONE TRUTH with GlobalUsage/ProjectUsage, and a
// healed ledger row (a re-put recorded the real size over legacy zero-size
// attachment rows) frees real bytes. size 0 (legacy, unknown) hashes are
// tracked but never freed by the walk.
func quotaScopeStats(ctx context.Context, d *db.DB, global bool, project string) (map[string]*quotaHashStat, int64, error) {
	q := `SELECT a.hash, MAX(b.size), COUNT(*)
		FROM attachments a
		JOIN blobs b ON b.hash = a.hash
		WHERE a.deleted_at IS NULL` + scopeWhere(global, project, "a") + `
		GROUP BY a.hash`
	rows, err := d.Read.QueryContext(ctx, d.Rebind(q), scopeArgs(global, project)...)
	if err != nil {
		return nil, 0, fmt.Errorf("quota: scope stats: %w", err)
	}
	defer rows.Close()
	stats := map[string]*quotaHashStat{}
	total := int64(0)
	for rows.Next() {
		var h string
		var size, live int64
		if err := rows.Scan(&h, &size, &live); err != nil {
			return nil, 0, err
		}
		stats[h] = &quotaHashStat{size: size, live: live}
		total += size
	}
	return stats, total, rows.Err()
}

// scopeWhere/scopeArgs narrow a scope-filtered walk: the fleet (global) or
// one project, on the given table alias's project column.
func scopeWhere(global bool, project, alias string) string {
	if global {
		return ""
	}
	return " AND " + alias + ".project_id = ?"
}

func scopeArgs(global bool, project string) []any {
	if global {
		return nil
	}
	return []any{project}
}

// liveTestRunGuard keeps every tier away from live testRuns (the gc purge's
// own guard): a testRun still ingesting must survive quota enforcement —
// its refs, raw and rows all stay until it finishes (the next pass then
// applies the ladder).
const liveTestRunGuard = ` NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = %s.testrun_id AND l.lifecycle = 'live')`

type quotaHashStat struct {
	size int64
	live int64 // live refs inside the accounting scope
}

// quotaWalkTier dispatches one rung of the ladder. Returns done=true when
// the limit was reached inside the tier; false = tier exhausted still
// over (the ladder continues; rows exhausting means unreachable).
func quotaWalkTier(ctx context.Context, d *db.DB, view RetentionView, opts QuotaOptions, s *QuotaSummary,
	stats map[string]*quotaHashStat, global bool, project string, tier quotaTier,
	limit, start int64, freed *int64) (bool, error) {
	switch tier {
	case tierAttLarge, tierAttFloor:
		return quotaWalkAttachments(ctx, d, view, opts, s, stats, global, project, tier == tierAttLarge, limit, start, freed)
	case tierRawPassed, tierRawFailed:
		return false, quotaWalkRawTier(ctx, d, opts, s, global, project, tier)
	default:
		return quotaWalkRowsTier(ctx, d, view, opts, s, stats, global, project, limit, start, freed)
	}
}

// quotaAccountFree books one scope-ref gone for the hash: the ledger
// usage only drops when the scope's LAST live ref dies (dedup — per
// project the hash leaves that project's bill at its last project ref;
// globally only at its last referrer anywhere).
func quotaAccountFree(stats map[string]*quotaHashStat, hash string, freed *int64, s *QuotaSummary) {
	if st, ok := stats[hash]; ok {
		st.live--
		if st.live == 0 {
			*freed += st.size
			s.BytesFreed += st.size
		}
	}
}

// quotaWalkAttachments pages through the scope's live attachment rows
// oldest-first (keyset on (stored_at, id)), tombstoning every eligible ref
// until the scope is within limit. Eligible: the testRun is not live, not
// keep-rule-protected, blob size known (> 0 — a size-0 legacy row frees
// nothing the ledger can see), and in the requested tier (large = size
// over the row's project ladder.large_size). Returns done=true when the
// limit was reached; false = tier exhausted still over.
func quotaWalkAttachments(ctx context.Context, d *db.DB, view RetentionView, opts QuotaOptions, s *QuotaSummary,
	stats map[string]*quotaHashStat, global bool, project string, largeTier bool,
	limit, start int64, freed *int64) (bool, error) {
	nowMs := opts.Now().UnixMilli()
	curStored, curID := int64(-1), ""
	for {
		rows, err := d.Read.QueryContext(ctx, d.Rebind(fmt.Sprintf(`
			SELECT a.id, a.project_id, a.name, a.mime, a.hash, COALESCE(r.full_name, ''), a.stored_at, b.size
			FROM attachments a
			JOIN blobs b ON b.hash = a.hash
			LEFT JOIN test_results r ON r.id = a.result_id
			WHERE a.deleted_at IS NULL%s AND %s AND%s
			  AND (a.stored_at > ? OR (a.stored_at = ? AND a.id > ?))
			ORDER BY a.stored_at, a.id
			LIMIT %d`, scopeWhere(global, project, "a"), fmt.Sprintf(liveTestRunGuard, "a"), fmt.Sprintf(pinnedRunGuard, "a"), quotaPageSize)),
			append(scopeArgs(global, project), curStored, curStored, curID)...)
		if err != nil {
			return false, fmt.Errorf("quota: candidate scan: %w", err)
		}
		type cand struct {
			id, project, name, mime, hash, caseName string
			storedAt, size                          int64
		}
		var cands []cand
		for rows.Next() {
			var c cand
			if serr := rows.Scan(&c.id, &c.project, &c.name, &c.mime, &c.hash, &c.caseName, &c.storedAt, &c.size); serr != nil {
				rows.Close()
				return false, serr
			}
			cands = append(cands, c)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			return false, rerr
		}
		rows.Close()
		if len(cands) == 0 {
			return false, nil // tier exhausted, still over
		}
		last := cands[len(cands)-1]
		curStored, curID = last.storedAt, last.id
		for _, c := range cands {
			ladder := view.LadderFor(c.project)
			if largeTier != (c.size > ladder.LargeSizeBytes) {
				continue // not this tier
			}
			if act := evalRules(view.RulesFor(c.project), c.name, c.mime, c.caseName); act != nil && act.keep {
				continue // keep rules are NEVER violated (spec 03)
			}
			st, ok := stats[c.hash]
			if !ok || st.size <= 0 {
				continue // outside this walk's accounting (appeared mid-walk) or size unknown
			}
			if opts.DryRun {
				st.live--
				if st.live == 0 {
					*freed += st.size
					s.BytesFreed += st.size
				}
				s.Tombstoned++
				if start-*freed <= limit {
					return true, nil
				}
				continue
			}
			// Tombstone + ledger decrement in one tx (the same
			// transactional maintenance the retention purge applies).
			tx, terr := d.Write.BeginTx(ctx, nil)
			if terr != nil {
				s.Errors++
				opts.Log.Warn("quota: tombstone tx failed", "id", c.id, "err", terr.Error())
				continue
			}
			res, uerr := tx.ExecContext(ctx, d.Rebind(
				`UPDATE attachments SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`), nowMs, c.id)
			if uerr == nil {
				if n, _ := res.RowsAffected(); n > 0 {
					_, uerr = tx.ExecContext(ctx, d.Rebind(
						`UPDATE blobs SET refcount = CASE WHEN refcount > 0 THEN refcount - 1 ELSE 0 END
						WHERE (org_id, hash) = (SELECT org_id, hash FROM attachments WHERE id = ?)`), c.id)
				}
			}
			if uerr != nil {
				_ = tx.Rollback()
				s.Errors++
				opts.Log.Warn("quota: tombstone failed", "id", c.id, "err", uerr.Error())
				continue
			}
			if cerr := tx.Commit(); cerr != nil {
				s.Errors++
				opts.Log.Warn("quota: tombstone commit failed", "id", c.id, "err", cerr.Error())
				continue
			}
			s.Tombstoned++
			st.live--
			if st.live == 0 {
				*freed += st.size
				s.BytesFreed += st.size
			}
			if start-*freed <= limit {
				return true, nil
			}
		}
	}
}

// quotaWalkRawTier is the raw.passed / raw.failed rung: it marks raw
// pruned (raw_deleted_at) oldest-first by result creation, AGE-BLIND and
// live-testRun-guarded — the ladder's next sacrifice after the
// attachments floor, before any result row is touched. The raw objects
// die at the next GC sweep (files whose every result is pruned). Raw is
// outside the blob ledger, so this rung frees no ledger bytes and can
// never itself reach the limit — it always walks to tier exhaustion
// (done=false), and the ladder continues into the rows tier.
func quotaWalkRawTier(ctx context.Context, d *db.DB, opts QuotaOptions, s *QuotaSummary,
	global bool, project string, tier quotaTier) error {
	nowMs := opts.Now().UnixMilli()
	statuses := rawTierStatuses[tier]
	marks := "?" + strings.Repeat(", ?", len(statuses)-1)
	curCreated, curID := int64(-1), ""
	for {
		rows, err := d.Read.QueryContext(ctx, d.Rebind(fmt.Sprintf(`
			SELECT r.id, r.created_at
			FROM test_results r
			WHERE r.raw_deleted_at IS NULL AND r.status IN (%s)%s AND %s AND%s
			  AND (r.created_at > ? OR (r.created_at = ? AND r.id > ?))
			ORDER BY r.created_at, r.id
			LIMIT %d`, marks, scopeWhere(global, project, "r"), fmt.Sprintf(liveTestRunGuard, "r"), fmt.Sprintf(pinnedRunGuard, "r"), quotaPageSize)),
			append(append(toAny(statuses), scopeArgs(global, project)...), curCreated, curCreated, curID)...)
		if err != nil {
			return fmt.Errorf("quota: raw scan: %w", err)
		}
		var ids []string
		var lastCreated int64
		var lastID string
		for rows.Next() {
			var id string
			var created int64
			if serr := rows.Scan(&id, &created); serr != nil {
				rows.Close()
				return serr
			}
			ids = append(ids, id)
			lastCreated, lastID = created, id
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			return rerr
		}
		rows.Close()
		if len(ids) == 0 {
			return nil // tier exhausted, still over
		}
		curCreated, curID = lastCreated, lastID
		for _, id := range ids {
			if opts.DryRun {
				s.RawMarked++
				continue
			}
			res, uerr := d.Write.ExecContext(ctx, d.Rebind(
				`UPDATE test_results SET raw_deleted_at = ? WHERE id = ? AND raw_deleted_at IS NULL`), nowMs, id)
			if uerr != nil {
				s.Errors++
				opts.Log.Warn("quota: raw prune mark failed", "result", id, "err", uerr.Error())
				continue
			}
			if n, _ := res.RowsAffected(); n > 0 {
				s.RawMarked++
			}
		}
	}
}

// quotaWalkRowsTier is the final rung: it hard-deletes result rows
// oldest-first by creation, AGE-BLIND and live-testRun-guarded, skipping
// results that still carry a live keep-rule-protected attachment (keep
// binds every tier — "quota unreachable", not "delete the protected
// thing"). Children cascade (attachments, labels); the ledger is
// maintained for the cascaded live refs in the same tx, so the freed
// hashes leave the scope's usage immediately. Aggregates and testRun rows
// are never touched (aggregates live forever; testRuns are their own,
// blunter ladder rung that quota does not take).
func quotaWalkRowsTier(ctx context.Context, d *db.DB, view RetentionView, opts QuotaOptions, s *QuotaSummary,
	stats map[string]*quotaHashStat, global bool, project string,
	limit, start int64, freed *int64) (bool, error) {
	curCreated, curID := int64(-1), ""
	for {
		rows, err := d.Read.QueryContext(ctx, d.Rebind(fmt.Sprintf(`
			SELECT r.id, r.project_id, COALESCE(r.full_name, ''), r.created_at
			FROM test_results r
			WHERE TRUE%s AND %s AND%s
			  AND (r.created_at > ? OR (r.created_at = ? AND r.id > ?))
			ORDER BY r.created_at, r.id
			LIMIT %d`, scopeWhere(global, project, "r"), fmt.Sprintf(liveTestRunGuard, "r"), fmt.Sprintf(pinnedRunGuard, "r"), quotaPageSize)),
			append(scopeArgs(global, project), curCreated, curCreated, curID)...)
		if err != nil {
			return false, fmt.Errorf("quota: rows scan: %w", err)
		}
		type cand struct {
			id, project, caseName string
			createdAt             int64
		}
		var cands []cand
		for rows.Next() {
			var c cand
			if serr := rows.Scan(&c.id, &c.project, &c.caseName, &c.createdAt); serr != nil {
				rows.Close()
				return false, serr
			}
			cands = append(cands, c)
		}
		if rerr := rows.Err(); rerr != nil {
			rows.Close()
			return false, rerr
		}
		rows.Close()
		if len(cands) == 0 {
			return false, nil // ladder exhausted, still over → unreachable
		}
		last := cands[len(cands)-1]
		curCreated, curID = last.createdAt, last.id
		for _, c := range cands {
			// The row's live refs decide eligibility + ledger work.
			attRows, aerr := d.Read.QueryContext(ctx, d.Rebind(
				`SELECT a.name, a.mime, a.org_id, a.hash FROM attachments a WHERE a.result_id = ? AND a.deleted_at IS NULL`), c.id)
			if aerr != nil {
				return false, fmt.Errorf("quota: rows-tier ref scan: %w", aerr)
			}
			type attRef struct{ name, mime, orgID, hash string }
			var atts []attRef
			for attRows.Next() {
				var a attRef
				if serr := attRows.Scan(&a.name, &a.mime, &a.orgID, &a.hash); serr != nil {
					attRows.Close()
					return false, serr
				}
				atts = append(atts, a)
			}
			if rerr := attRows.Err(); rerr != nil {
				attRows.Close()
				return false, rerr
			}
			attRows.Close()
			protected := false
			for _, a := range atts {
				if act := evalRules(view.RulesFor(c.project), a.name, a.mime, c.caseName); act != nil && act.keep {
					protected = true
					break
				}
			}
			if protected {
				continue // keep rules are NEVER violated (spec 03)
			}
			if opts.DryRun {
				for _, a := range atts {
					quotaAccountFree(stats, a.hash, freed, s)
				}
				s.RowsDeleted++
				if start-*freed <= limit {
					return true, nil
				}
				continue
			}
			// Row delete + ledger decrements for the cascaded live refs
			// in one tx (the cascades themselves carry no hook).
			tx, terr := d.Write.BeginTx(ctx, nil)
			if terr != nil {
				s.Errors++
				opts.Log.Warn("quota: row delete tx failed", "id", c.id, "err", terr.Error())
				continue
			}
			_, uerr := tx.ExecContext(ctx, d.Rebind(`DELETE FROM test_results WHERE id = ?`), c.id)
			if uerr == nil {
				for _, a := range atts {
					_, uerr = tx.ExecContext(ctx, d.Rebind(
						`UPDATE blobs SET refcount = CASE WHEN refcount > 0 THEN refcount - 1 ELSE 0 END WHERE org_id = ? AND hash = ?`), a.orgID, a.hash)
					if uerr != nil {
						break
					}
				}
			}
			if uerr != nil {
				_ = tx.Rollback()
				s.Errors++
				opts.Log.Warn("quota: row delete failed", "id", c.id, "err", uerr.Error())
				continue
			}
			if cerr := tx.Commit(); cerr != nil {
				s.Errors++
				opts.Log.Warn("quota: row delete commit failed", "id", c.id, "err", cerr.Error())
				continue
			}
			s.RowsDeleted++
			for _, a := range atts {
				quotaAccountFree(stats, a.hash, freed, s)
			}
			if start-*freed <= limit {
				return true, nil
			}
		}
	}
}
