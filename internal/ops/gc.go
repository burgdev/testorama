// GC + retention ladder purge (spec 03, authoritative; single maintenance
// job under the registry's DB lease, spec 09). Phases:
//
//  0. guard projection (add-storage-analytics-retention A6): before any
//     mutation, project the TTL run deletions; the org keep-floor of 2
//     runs is exempted by construction, and a sweep projected to delete
//     >50% of the org's runs refuses without the dry-run confirm token.
//     A. ladder purge, per project, outermost layer first (shared with the
//     quota job — the sweep runs BEFORE quota evaluation, A5; see
//     runRetentionPurge):
//  1. attachments (rules first-match → large-size → floor); expired
//     refs tombstone (deleted_at) — metadata stays, blob dies with its
//     last live referrer (max retention over referrers);
//  2. raw (status-aware: passed/skipped at raw.passed, failures at
//     raw.failed); per-result tombstones, raw objects deleted once every
//     result in a file is pruned (no-result files — quarantine/context —
//     purge at raw.failed);
//  3. result rows at raw TTL + grace (hard delete; testRun counters stay);
//  4. testRun rows at testRun TTL (cascade hard-deletes the tombstones —
//     the tombstone → hard-delete phase). Aggregates live forever.
//     B. mark-and-sweep blob GC: mark the referenced-hash set from live ref
//     rows, list blobs/, and delete unreferenced blobs older than the
//     grace window — with a per-blob reference RE-CHECK immediately before
//     each delete. Under the ledger-aware door (openspec
//     fix-storage-trust-registered-blobs) a writer never trusts a row with
//     no live reference, so a racing upload always writes its bytes; a
//     reference that lands between the re-check and the delete is caught
//     by the sweep's OWN CONFESSION — one fresh live-ref count after the
//     delete flags the row it deleted a live object for.
//     C. the verify phase, over the listing B already made: a live ledger
//     row absent from the listing is NOMINATED and confirmed with ONE
//     presence probe (absent flags it; present leaves it — a row landed
//     after the listing was taken is never flagged); a row flagged before
//     the sweep started whose object the probe finds back is cleared; the
//     dry run counts both and writes nothing. Zero storage requests on a
//     healthy instance.
//
// PIN RUNG (add-storage-analytics-retention): every TTL phase exempts
// pinned runs (testruns.pinned) — a pin keeps the run's data from the
// ladder sweep and from quota enforcement, never changes visibility
// (hidden stays hidden — pin ≠ un-hide), never resurrects tombstoned
// layers, and pinned bytes keep counting toward quota (A5). The
// DELETE-intent lane (hidden+purge, add-deletion-hiding) stays pin-blind
// by design: an explicit, irreversible user delete with its own grace
// window is not a ladder sweep, and pinning cannot cancel it.
//
// Dry-run mode computes and reports every phase without mutating — the
// SAME code path, non-mutating (A6): the confirm token a >50% projection
// returns in dry-run is the one the enforcing run demands.
package ops

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/links"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// GCOptions tunes one sweep.
type GCOptions struct {
	// DryRun reports without mutating (CLI `job run gc --dry-run`).
	DryRun bool
	// GraceDays is the blob-sweep grace window (spec 03 default 7).
	GraceDays int
	// MaxDeletesPerSec rate-limits storage deletes (default 100; 0 = unlimited).
	MaxDeletesPerSec int
	// Confirm carries the dry-run confirm token past the >50% mass-
	// deletion guard (A6). Empty = refuse when the guard trips.
	Confirm string
	// Metrics optionally wires testorama_gc_deleted_blobs_total.
	Metrics *obs.Metrics
	// Now is the clock (tests inject; default time.Now).
	Now func() time.Time
	// Log is the logger (default slog.Default).
	Log *slog.Logger
}

// ErrSweepConfirmRequired is the >50% mass-deletion guard refusal (A6):
// the sweep projected to delete more than half the org's runs and
// opts.Confirm did not carry the token the dry-run reported. The summary
// returned alongside carries the token for the retry.
var ErrSweepConfirmRequired = errors.New("gc: mass-deletion guard: projected sweep deletes over 50% of the org's runs; re-run with the dry-run confirm token")

// OrgKeepFloor is the org keep-floor (A6): the TTL sweep never takes the
// org below this many runs — the newest runs are exempt by construction,
// so even a degenerate one-day ladder leaves a minimum viable history.
const OrgKeepFloor = 2

// GCSummary is the run report (audit row, job.finished payload, CLI print).
type GCSummary struct {
	DryRun                bool  `json:"dry_run"`
	AttachmentsTombstoned int64 `json:"attachments_tombstoned"`
	RawObjectsDeleted     int64 `json:"raw_objects_deleted"`
	RawRowsDeleted        int64 `json:"raw_rows_deleted"`
	ResultsDeleted        int64 `json:"results_deleted"`
	TestRunsDeleted       int64 `json:"testruns_deleted"`
	CasesDeleted          int64 `json:"cases_deleted"`        // purge-intent cases whose results died first (add-deletion-hiding)
	LinksOrphanDeleted    int64 `json:"links_orphan_deleted"` // external_links whose owner row died (add-defect-typed-links)
	BlobsScanned          int64 `json:"blobs_scanned"`
	BlobsDeleted          int64 `json:"blobs_deleted"`
	BlobsOrphanDeleted    int64 `json:"blobs_orphan_deleted"`
	// The missing flag (openspec fix-storage-trust-registered-blobs):
	// rows the verify phase flagged (a live row whose object the probe
	// found absent) plus the sweep's own confessions (a delete after
	// which a fresh count found a live reference); rows whose flag the
	// verify phase cleared (an object found back).
	BlobsMissingFlagged int64 `json:"blobs_missing_flagged"`
	BlobsFlagCleared    int64 `json:"blobs_flag_cleared"`
	// The packs (openspec add-ingest-batch-packs, design §8): unheld packs
	// deleted past the grace (object, then rows), orphan pack objects the
	// per-run listing took, packs flagged absent and flags the listing
	// cleared, member index rows a purge released (nothing names them),
	// and the objects a dying run's one prefix listing took.
	PacksDeleted           int64 `json:"packs_deleted"`
	PackOrphansDeleted     int64 `json:"pack_orphans_deleted"`
	PacksFlagged           int64 `json:"packs_flagged"`
	PackFlagsCleared       int64 `json:"pack_flags_cleared"`
	PackMembersReleased    int64 `json:"pack_members_released"`
	DyingRunObjectsDeleted int64 `json:"dying_run_objects_deleted"`
	BytesFreed             int64 `json:"bytes_freed"`
	Errors                 int64 `json:"errors"`
	// Mass-deletion guard state (A6): the projection (TTL run deletions
	// after pin + keep-floor exemptions) vs the org total, and the token
	// the enforcing run must carry when the >50% guard trips.
	RunsTotal     int64  `json:"runs_total"`
	RunsProjected int64  `json:"runs_projected"`
	MassDeletion  bool   `json:"mass_deletion"`           // projected > 50% of the org's runs
	ConfirmToken  string `json:"confirm_token,omitempty"` // present when MassDeletion

	// The access grace (add-access-aware-retention, design §4): the org
	// (global) grace the sweep applied, and what it HELD BACK per tier —
	// counts and bytes (R10: the DB's own figures, never a storage call;
	// R11: the per-tier held sets overlap by construction, one run held
	// at every tier it stands past counts its bytes at each; within a
	// tier a shared blob counts once). The dry run reports the same keys
	// through the same code path, without writing.
	AccessGraceDays           int64 `json:"access_grace_days"`
	AccessHeldAttachments     int64 `json:"access_held_attachments"` // refs whose tombstone the grace held
	AccessHeldAttachmentBytes int64 `json:"access_held_attachment_bytes"`
	AccessHeldRawResults      int64 `json:"access_held_raw_results"` // results whose raw tombstone the grace held
	AccessHeldRawBytes        int64 `json:"access_held_raw_bytes"`
	AccessHeldResults         int64 `json:"access_held_results"` // result rows held
	AccessHeldResultBytes     int64 `json:"access_held_result_bytes"`
	AccessHeldTestRuns        int64 `json:"access_held_testruns"` // runs held
	AccessHeldTestRunBytes    int64 `json:"access_held_testrun_bytes"`
	AccessHeldPacks           int64 `json:"access_held_packs"` // packs the pack phase held
	AccessHeldPackBytes       int64 `json:"access_held_pack_bytes"`
	AccessHeldBlobs           int64 `json:"access_held_blobs"` // blobs the sweep held
	AccessHeldBlobBytes       int64 `json:"access_held_blob_bytes"`

	// The cold tier (add-cold-storage-tier, design §6.3): the age the pass
	// applied, what it moved (the rows' stored sizes), what an hour left
	// for the next sweep, the leftover copies removed, the rows whose place
	// was corrected and what failed. The dry run reports every candidate as
	// moved and writes nothing.
	ColdAfterDays       int64 `json:"cold_after_days"`
	ColdMovedBlobs      int64 `json:"cold_moved_blobs"`
	ColdMovedBlobBytes  int64 `json:"cold_moved_blob_bytes"`
	ColdMovedPacks      int64 `json:"cold_moved_packs"`
	ColdMovedPackBytes  int64 `json:"cold_moved_pack_bytes"`
	ColdPending         int64 `json:"cold_pending"`
	ColdResiduesDeleted int64 `json:"cold_residues_deleted"`
	ColdPlacesCorrected int64 `json:"cold_places_corrected"`
	ColdErrors          int64 `json:"cold_errors"`

	// The cold root's state for this run, opened once (coldState).
	cold *coldSweep

	// The blobs already counted in a tier's held bytes: within a tier a
	// shared blob counts once, across projects and IN-list chunks.
	heldRunBlobs, heldResultBlobs map[blobKey]bool
}

// DefaultGCGraceDays is the spec-03 sweep grace default.
const DefaultGCGraceDays = 7

// RunGC executes the guard projection, the retention ladder purge (phase
// A, shared with the quota job) and the mark-and-sweep blob GC.
func RunGC(ctx context.Context, d *db.DB, store storage.Storage, view RetentionView, opts GCOptions) (*GCSummary, error) {
	if opts.GraceDays <= 0 {
		opts.GraceDays = DefaultGCGraceDays
	}
	if opts.MaxDeletesPerSec == 0 {
		opts.MaxDeletesPerSec = 100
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
	s := &GCSummary{DryRun: opts.DryRun}
	// The org (global) grace the sweep applied (design §4): the ladder
	// rung resolved for the org — the per-project graces rode their own
	// ladders through the purge phases above.
	s.AccessGraceDays = int64(view.Global.AccessGraceDays)
	s.ColdAfterDays = int64(view.ColdAfterDays)
	// The cold root's state comes first: a run holding a cold pack is kept
	// out of the guard projection and the purge while the root is away.
	cold, err := s.coldState(ctx, d, store, opts)
	if err != nil {
		return nil, err
	}

	// Phase 0 — the mass-deletion guard (A6): project the TTL run
	// deletions BEFORE anything mutates. The projection mirrors the TTL
	// branch of purgeTestRunRows exactly (same pin + keep-floor exemptions),
	// so the confirm token binds the very set the enforcing run deletes;
	// drift between projection and execution means a changed world, and a
	// changed world must re-run the dry-run.
	projects, err := listProjects(ctx, d)
	if err != nil {
		return nil, err
	}
	if err := guardSweep(ctx, d, view, projects, opts, s); err != nil {
		return s, err
	}
	if err := runRetentionPurge(ctx, d, store, view, projects, opts, s); err != nil {
		return s, err
	}
	// The external_links orphan tier (add-defect-typed-links 1b) — after
	// the ladder so a same-sweep case purge's links never count as
	// orphans, before the blob sweep (links own no blobs; order is only
	// about one pass, one summary).
	if err := sweepOrphanLinks(ctx, d, opts, s); err != nil {
		return s, err
	}
	// The tier pass (add-cold-storage-tier, design §6.1): after the purge
	// has released what is due, so nothing is moved that dies the same
	// night; before the object sweeps.
	if err := tierPass(ctx, d, store, view, opts, s, cold); err != nil {
		return s, err
	}
	sweepStart := opts.Now().UnixMilli()
	listing, err := sweepBlobs(ctx, d, store, view, opts, s, sweepStart)
	if err != nil {
		return s, err
	}
	// The verify phase (design §4): registered rows verified from the
	// listing the sweep already made — the listing nominates, one probe
	// confirms; zero requests on a healthy instance.
	if err := verifyBlobs(ctx, d, store, opts, s, listing, sweepStart); err != nil {
		return s, err
	}
	// The pack phase (openspec add-ingest-batch-packs, design §8): the
	// holds per member, one listing per run with packs, under the same
	// lock; nothing here touches a blob.
	if err := sweepPacks(ctx, d, store, view, opts, s, sweepStart); err != nil {
		return s, err
	}
	// Page reclaim (fix-db-bloat-and-storage-view, SQLite only): the
	// sweep's DELETEs move pages to the free list; with
	// auto_vacuum=INCREMENTAL (the default since that change, one-time
	// VACUUM converts pre-existing files at Migrate) this hands them back
	// to the OS so page_count*page_size — the storage view's DB-bytes
	// probe and the operator's du — actually shrinks after retention
	// purges instead of monotonically growing. Postgres reclaims via its
	// own autovacuum; a failure here never fails the sweep (next run
	// retries; bytes are already logically free).
	if d.Dialect == db.DialectSQLite && !opts.DryRun {
		// CHUNKED (advisor item 3): unbounded incremental_vacuum on a
		// heavily-freed database can move the file's whole tail in one
		// go — the serialized writer is then unavailable to ingest for
		// the duration. 2048 pages (~8MiB) per sweep keeps each
		// reclamation short; residue returns over the next sweeps.
		if _, verr := d.Write.ExecContext(ctx, `PRAGMA incremental_vacuum(2048)`); verr != nil {
			opts.Log.Warn("gc: incremental_vacuum failed (pages stay free-listed)", "err", verr.Error())
		}
	}
	return s, nil
}

// runRetentionPurge is phase A of the sweep — the ladder walk, per
// project, outermost layer first. Shared verbatim with the quota job
// (A5: the retention sweep runs BEFORE quota evaluation — one deletion
// policy, ordered triggers; the quota job calls this first, then
// reconciles + enforces against post-sweep usage).
func runRetentionPurge(ctx context.Context, d *db.DB, store storage.Storage, view RetentionView,
	projects []string, opts GCOptions, s *GCSummary) error {
	// Both callers' summaries (the gc job's and the quota job's zero value)
	// need the held-bytes sets: a write to a nil map panics.
	if s.heldRunBlobs == nil {
		s.heldRunBlobs = map[blobKey]bool{}
	}
	if s.heldResultBlobs == nil {
		s.heldResultBlobs = map[blobKey]bool{}
	}
	for _, p := range projects {
		ladder := view.LadderFor(p)
		if err := purgeAttachments(ctx, d, p, ladder, view.RulesFor(p), opts, s); err != nil {
			return err
		}
		if err := purgeRaw(ctx, d, store, p, ladder, opts, s); err != nil {
			return err
		}
		if err := purgeResultRows(ctx, d, p, ladder, opts, s); err != nil {
			return err
		}
		if err := purgeTestRunRows(ctx, d, store, p, ladder, opts, s); err != nil {
			return err
		}
		if err := purgeCases(ctx, d, p, opts, s); err != nil {
			return err
		}
	}
	return nil
}

// guardSweep evaluates the mass-deletion guards (A6) against the TTL
// run-deletion projection. The org keep-floor of 2 runs is NOT a refusal:
// it is baked into the projection's WHERE (the newest OrgKeepFloor runs
// are exempt), so a sweep can never take the org below the floor. The
// >50% guard IS a refusal: dry-run reports the token, an enforcing run
// must echo it in opts.Confirm. DELETE-intent runs (hidden+purge) are
// excluded from the projection by design — an explicit user delete with
// its own grace window is not a sweep decision to confirm.
func guardSweep(ctx context.Context, d *db.DB, view RetentionView, projects []string, opts GCOptions, s *GCSummary) error {
	var total int64
	if err := d.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM testruns`).Scan(&total); err != nil {
		return fmt.Errorf("gc: guard org total: %w", err)
	}
	s.RunsTotal = total
	var ids []string
	for _, p := range projects {
		ladder := view.LadderFor(p)
		cutoff := daysBefore(opts.Now().UnixMilli(), ladder.TestRunDays)
		// The projection carries the SAME access predicate as the purge
		// (A6 + add-access-aware-retention): the confirm token binds the
		// access-aware set — a run the grace held is not in the projection,
		// exactly as it is not in the delete.
		gate := newAccessGate(ladder.AccessGraceDays, opts.Now().Unix())
		rows, err := d.Read.QueryContext(ctx, d.Rebind(
			`SELECT id FROM testruns WHERE `+ttlRunWhere(gate)+s.coldRunGuard()),
			append([]any{p, cutoff}, gate.args(p)...)...)
		if err != nil {
			return fmt.Errorf("gc: guard projection: %w", err)
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the project loop: a defer would stack one close per project until the function returns
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return err
		}
		_ = rows.Close()
	}
	s.RunsProjected = int64(len(ids))
	if total == 0 || int64(len(ids))*2 <= total {
		return nil // under the 50% line: no confirm needed
	}
	s.MassDeletion = true
	s.ConfirmToken = sweepConfirmToken(ids)
	if opts.DryRun || opts.Confirm == s.ConfirmToken {
		return nil // dry-run just reports; a confirmed run proceeds
	}
	opts.Log.Warn("gc: mass-deletion guard refused the sweep",
		"projected", len(ids), "total", total, "confirm_required", true)
	return ErrSweepConfirmRequired
}

// sweepConfirmToken binds a confirm to the exact projected run set: the
// enforcing run recomputes it from its own projection — matching means
// the world did not move between preview and execution.
func sweepConfirmToken(ids []string) string {
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)
	h := sha256.Sum256([]byte("testorama-sweep-confirm/v1|" + strings.Join(sorted, ",")))
	return hex.EncodeToString(h[:])
}

func listProjects(ctx context.Context, d *db.DB) ([]string, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT id FROM projects ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("gc: list projects: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// purgeGraceCutoff is the delete-intent grace window's anchor: hidden_at
// of a purge-marked entity must predate it before the ladder may remove
// anything (openspec add-deletion-hiding: hide now, GC later — the grace
// window is the undo window, the same window the blob sweep uses).
func purgeGraceCutoff(opts GCOptions) int64 {
	return daysBefore(opts.Now().UnixMilli(), opts.GraceDays)
}

// purgeAttachments tombstones expired attachment refs (layer: attachments /
// attachments.large + pattern rules). Rules first-match wins: keep exempts
// until the result row expires; purge_after shortens the ladder TTL.
// DELETE intent (add-deletion-hiding): attachments of results — or of runs
// — marked hidden+purge expire with the marker once past the grace window,
// regardless of stored age: the delete lane shortens every tier at once.
// Live testRuns are exempt (the same guard as purgeRaw / purgeResultRows /
// purgeTestRunRows): a testRun still ingesting — soak lanes, long manual
// runs — must not have its refs tombstoned mid-run once stored_at crosses
// the gate; the next sweep after it finishes takes them.
// pinnedRunGuard keeps the TTL ladder away from pinned runs (the pin
// rung, add-storage-analytics-retention): %s is the alias of the table
// carrying testrun_id. The DELETE-intent lanes (hidden+purge) stay
// pin-blind — an explicit user delete is not a ladder sweep.
const pinnedRunGuard = ` NOT EXISTS (SELECT 1 FROM testruns pin WHERE pin.id = %s.testrun_id AND pin.pinned = 1)`

// ttlRunWhereBase is the TTL branch of the testRun purge AND the guard
// projection (they must mirror each other exactly — see guardSweep):
// non-live, unpinned, past the ladder cutoff, and outside the org
// keep-floor. The floor's subquery shields the OrgKeepFloor newest
// NON-LIVE runs (live runs are already TTL-exempt and must not consume
// floor slots — a fleet with 2 live runs would otherwise leave its
// finished history unshielded; hidden runs DO count: hidden ≠ retained
// is law, they are real runs). id DESC breaks created_at ties so the
// shielded set is deterministic.
var ttlRunWhereBase = fmt.Sprintf(`project_id = ? AND lifecycle != 'live' AND pinned = 0 AND created_at < ?
	AND id NOT IN (SELECT floor.id FROM testruns floor WHERE floor.lifecycle != 'live'
		ORDER BY floor.created_at DESC, floor.id DESC LIMIT %d)`, OrgKeepFloor)

// ttlRunWhere composes the base with the access hold (never when the
// grace is OFF — 0 is byte-identical age-only, design §3.1): the same
// fragment serves the guard projection and the purge, so the confirm
// token binds the access-aware set exactly. Args: project, cutoff, then
// g.args(project).
func ttlRunWhere(g accessGate) string {
	if g.off {
		return ttlRunWhereBase
	}
	return ttlRunWhereBase + " AND NOT " + g.held("testruns.id")
}

// accessGate is one sweep pass's resolved access grace (design §3.2):
// the cutoff (unix SECONDS — effective access is second-granular, R1)
// a run's effective last access must predate for its tiers to die, and
// the grace it came from. The ZERO gate (off) is the age-only ladder: no
// predicate, no held counts — today's behaviour byte for byte.
type accessGate struct {
	off    bool
	days   int
	cutoff int64
}

// newAccessGate resolves the gate for one ladder's grace at one sweep
// clock. days <= 0 = OFF. The cutoff never drops below 1: a grace longer
// than the epoch still holds no never-read object (its stamp is 0, R2).
func newAccessGate(days int, nowSec int64) accessGate {
	if days <= 0 {
		return accessGate{off: true, days: days}
	}
	return accessGate{days: days, cutoff: max(1, nowSec-int64(days)*86400)}
}

// args is held's parameter list: (project, cutoff) once per arm.
func (g accessGate) args(project string) []any {
	if g.off {
		return nil
	}
	return []any{project, g.cutoff, project, g.cutoff, project, g.cutoff, project, g.cutoff}
}

// held is "runRef names a run of the project whose effective last access
// is newer than the grace". The effective access is the newest of the
// run's own stamp (0 = never read, which holds nothing — R2), the
// stamps of the blob rows its live attachment and run-artifact refs name
// (stored_as = 'blob': a packed member's ref names the pack, not a blob
// object), and the stamps of its pack rows. Computed AT SWEEP TIME, never
// a maintained max-column (design §3.2). The set is UNCORRELATED — one
// pass per arm, built once per statement — so a sweep stays linear in the
// project's refs however many candidate rows ask.
func (g accessGate) held(runRef string) string {
	if g.off {
		return "(1 = 0)" // the off gate holds nothing and binds nothing
	}
	return fmt.Sprintf(`%[1]s IN (
		SELECT xt.id FROM testruns xt WHERE xt.project_id = ? AND xt.last_accessed_at >= ?
		UNION SELECT xa.testrun_id FROM attachments xa JOIN blobs xb ON xb.org_id = xa.org_id AND xb.hash = xa.hash
			WHERE xa.project_id = ? AND xa.deleted_at IS NULL AND xb.stored_as = 'blob'
			AND xb.last_accessed_at >= ?
		UNION SELECT xra.testrun_id FROM run_artifacts xra JOIN blobs xrb ON xrb.org_id = xra.org_id AND xrb.hash = xra.hash
			WHERE xra.project_id = ? AND xra.deleted_at IS NULL AND xra.hash != '' AND xrb.stored_as = 'blob'
			AND xrb.last_accessed_at >= ?
		UNION SELECT xp.testrun_id FROM raw_packs xp
			WHERE xp.project_id = ? AND xp.last_accessed_at >= ?)`, runRef)
}

func purgeAttachments(ctx context.Context, d *db.DB, project string, ladder Ladder, rules []Rule, opts GCOptions, s *GCSummary) error {
	nowMs := opts.Now().UnixMilli()
	// Candidate gate = the EARLIEST possible expiry: the large tier and
	// any short purge_after rule can expire long before the 30d floor.
	gate := ladder.AttachmentsDays
	if ladder.AttachmentsLargeDays < gate {
		gate = ladder.AttachmentsLargeDays
	}
	for _, r := range rules {
		if !r.Keep && r.PurgeAfterDays > 0 && r.PurgeAfterDays < gate {
			gate = r.PurgeAfterDays
		}
	}
	// The access gate (add-access-aware-retention, design §3.2): the
	// TTL scan carries a held flag per row (the run's effective access
	// is newer than the grace — one correlated predicate over the
	// candidate set the gate above already bounds); a held row's
	// tombstone is counted, never written. The DELETE-intent scan below
	// carries no flag: that lane is access-blind by ruling (R9).
	acc := newAccessGate(ladder.AccessGraceDays, opts.Now().Unix())
	heldCol := "0"
	if !acc.off {
		heldCol = "CASE WHEN " + acc.held("a.testrun_id") + " THEN 1 ELSE 0 END"
	}
	rows, err := d.Read.QueryContext(ctx, d.Rebind(fmt.Sprintf(`
		SELECT a.id, a.name, a.mime, a.size, a.stored_at, a.hash,
		       COALESCE(r.full_name, ''), COALESCE(r.status, ''),
		       %s
		FROM attachments a
		LEFT JOIN test_results r ON r.id = a.result_id
		WHERE a.project_id = ? AND a.deleted_at IS NULL AND a.stored_at < ?
		  AND NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = a.testrun_id AND l.lifecycle = 'live')
		  AND%s`,
		heldCol, fmt.Sprintf(pinnedRunGuard, "a"))),
		append(acc.args(project), project, daysBefore(nowMs, gate))...)
	if err != nil {
		return fmt.Errorf("gc: attachments scan: %w", err)
	}
	defer rows.Close()
	type cand struct {
		id       string
		hash     string
		storedAt int64
	}
	var expired []cand
	held := map[string]int64{} // ref id → declared size: the grace's holds
	for rows.Next() {
		var id, name, mime, hash, caseName, status string
		var size, storedAt, heldFlag int64
		if err := rows.Scan(&id, &name, &mime, &size, &storedAt, &hash, &caseName, &status, &heldFlag); err != nil {
			return err
		}
		var ttlDays int
		if act := evalRules(rules, name, mime, caseName); act != nil {
			if act.keep {
				continue // exempt until the result row itself expires
			}
			ttlDays = act.ttlDays
		} else if size > ladder.LargeSizeBytes {
			ttlDays = ladder.AttachmentsLargeDays
		} else {
			ttlDays = ladder.AttachmentsDays
		}
		if storedAt < daysBefore(nowMs, ttlDays) {
			if heldFlag != 0 {
				// The grace held the ref's tombstone: counted below,
				// never written (the dry run reports the same keys
				// through the same code path).
				held[id] = size
				continue
			}
			expired = append(expired, cand{id: id, hash: hash, storedAt: storedAt})
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	// DELETE-intent candidates (add-deletion-hiding): the hidden+purge
	// marker expires attachments of hidden results (and of hidden runs)
	// once past the grace window, independent of stored age — the TTL
	// scan above never sees young rows. They join the same tombstone
	// pass; the live-run guard keeps ingesting runs untouched.
	grace := purgeGraceCutoff(opts)
	purgeRows, perr := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT a.id, a.hash, a.stored_at FROM attachments a
		LEFT JOIN test_results r ON r.id = a.result_id
		WHERE a.project_id = ? AND a.deleted_at IS NULL
			AND r.id IS NOT NULL
			AND ((r.hidden = 1 AND r.purge = 1 AND r.hidden_at < ?)
			 OR EXISTS (SELECT 1 FROM testruns lh WHERE lh.id = r.testrun_id
				AND lh.hidden = 1 AND lh.purge = 1 AND lh.hidden_at < ?))
			AND NOT EXISTS (SELECT 1 FROM testruns l2 WHERE l2.id = a.testrun_id AND l2.lifecycle = 'live')`),
		project, grace, grace)
	if perr != nil {
		return fmt.Errorf("gc: attachments purge scan: %w", perr)
	}
	defer purgeRows.Close()
	for purgeRows.Next() {
		var c cand
		if err := purgeRows.Scan(&c.id, &c.hash, &c.storedAt); err != nil {
			return err
		}
		expired = append(expired, c)
		delete(held, c.id) // the delete-intent lane takes it: not held (R9)
	}
	if err := purgeRows.Err(); err != nil {
		return err
	}
	for _, size := range held {
		s.AccessHeldAttachments++
		s.AccessHeldAttachmentBytes += size
	}
	for _, c := range expired {
		if opts.DryRun {
			s.AttachmentsTombstoned++
			continue
		}
		// Tombstone + blobs-ledger decrement in one tx (spec 03 quota
		// ledger: refcount tracks live refs transactionally at tombstone).
		tx, terr := d.Write.BeginTx(ctx, nil)
		if terr != nil {
			s.Errors++
			opts.Log.Warn("gc: attachment tombstone tx failed", "id", c.id, "err", terr.Error())
			continue
		}
		res, err := tx.ExecContext(ctx, d.Rebind(
			`UPDATE attachments SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`), nowMs, c.id)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				// Clamp at 0: drift can only overcount, never below.
				err = blobledger.UnrefByRow(ctx, tx, d.Rebind, "attachments", c.id)
			}
		}
		if err != nil {
			_ = tx.Rollback()
			s.Errors++
			opts.Log.Warn("gc: attachment tombstone failed", "id", c.id, "err", err.Error())
			continue
		}
		if err := tx.Commit(); err != nil {
			s.Errors++
			opts.Log.Warn("gc: attachment tombstone commit failed", "id", c.id, "err", err.Error())
			continue
		}
		if n, _ := res.RowsAffected(); n > 0 {
			s.AttachmentsTombstoned++
		}
	}
	return nil
}

// purgeRaw walks results status-aware: tombstone raw per result at
// raw.passed / raw.failed, then delete the raw storage objects (all
// versions) of files whose every result is pruned. Files with no results
// (quarantine, context files) purge at raw.failed of the testRun age.
func purgeRaw(ctx context.Context, d *db.DB, store storage.Storage, project string, ladder Ladder, opts GCOptions, s *GCSummary) error {
	nowMs := opts.Now().UnixMilli()
	// Candidate testRuns: anything at least raw.passed old (the earliest
	// layer), live and PINNED testRuns exempt from the TTL branch. DELETE
	// intent (add-deletion-hiding) joins the candidate set early and stays
	// pin-blind: a hidden+purge run — or a run holding hidden+purge
	// results — past the grace window walks the same raw tombstone +
	// file-deletion path regardless of age or pin.
	grace := purgeGraceCutoff(opts)
	// The access gate (add-access-aware-retention): each candidate run
	// carries a held flag (its effective last access is newer than the
	// grace); a held run's TTL tombstones and quarantine file deletes
	// hold (counted, never written) while the DELETE-intent arms below
	// stay access-blind (R9) — the flag never gates them.
	acc := newAccessGate(ladder.AccessGraceDays, opts.Now().Unix())
	rows, err := d.Read.QueryContext(ctx, d.Rebind(fmt.Sprintf(`
		SELECT id, created_at, pinned, CASE WHEN %s THEN 1 ELSE 0 END,
			CASE WHEN hidden = 1 AND purge = 1 AND hidden_at < ? THEN 1 ELSE 0 END FROM testruns
		WHERE project_id = ? AND lifecycle != 'live' AND (
			(pinned = 0 AND created_at < ?)
			OR (hidden = 1 AND purge = 1 AND hidden_at < ?)
			OR EXISTS (SELECT 1 FROM test_results pr WHERE pr.testrun_id = testruns.id
				AND pr.hidden = 1 AND pr.purge = 1 AND pr.hidden_at < ?))`,
		acc.held("testruns.id"))),
		append(acc.args(project), grace, project, daysBefore(nowMs, ladder.RawPassedDays), grace, grace)...)
	if err != nil {
		return fmt.Errorf("gc: testRun scan: %w", err)
	}
	defer rows.Close()
	type testRun struct {
		id        string
		createdAt int64
		pinned    bool
		held      bool
		dying     bool // the run's own delete intent takes it this sweep (R9)
	}
	var testRuns []testRun
	for rows.Next() {
		var l testRun
		var heldFlag, dyingFlag int64
		if err := rows.Scan(&l.id, &l.createdAt, &l.pinned, &heldFlag, &dyingFlag); err != nil {
			return err
		}
		l.held, l.dying = heldFlag != 0, dyingFlag != 0
		testRuns = append(testRuns, l)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	// heldRefs collects one held run's distinct would-be-pruned raw
	// refs (the raw tier's held bytes: Σ the raw objects' sizes the DB
	// records — a pack member's size, a blob row's size, 0 for a plain
	// raw registry row; R10: never a storage call).
	for _, l := range testRuns {
		heldRefs := map[string]bool{}
		resRows, err := d.Read.QueryContext(ctx, d.Rebind(`
			SELECT id, status, created_at, filename, hidden, purge, hidden_at FROM test_results
			WHERE testrun_id = ? AND raw_deleted_at IS NULL`), l.id)
		if err != nil {
			return fmt.Errorf("gc: result scan: %w", err)
		}
		type res struct {
			id        string
			status    string
			createdAt int64
			filename  string
			hidden    int
			purge     int
			hiddenAt  sql.NullInt64
		}
		var results []res
		for resRows.Next() {
			var r res
			if err := resRows.Scan(&r.id, &r.status, &r.createdAt, &r.filename, &r.hidden, &r.purge, &r.hiddenAt); err != nil {
				_ = resRows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the testrun loop: a defer would stack one close per testrun until the function returns
				return err
			}
			results = append(results, r)
		}
		if err := resRows.Err(); err != nil {
			_ = resRows.Close()
			return err
		}
		_ = resRows.Close()

		for _, r := range results {
			// DELETE intent rides ahead of the TTL: a purge-marked result
			// past grace tombstones now, whatever its age or status.
			if r.hidden == 1 && r.purge == 1 && r.hiddenAt.Valid && r.hiddenAt.Int64 < grace {
				if opts.DryRun {
					continue
				}
				if _, err := d.Write.ExecContext(ctx, d.Rebind(
					`UPDATE test_results SET raw_deleted_at = ? WHERE id = ? AND raw_deleted_at IS NULL`),
					nowMs, r.id); err != nil {
					s.Errors++
					opts.Log.Warn("gc: raw tombstone failed", "result", r.id, "err", err.Error())
				}
				continue
			}
			// TTL tombstoning is pin-exempt (the DELETE-intent branch above is
			// not): a pinned run's raw lives until the pin goes. The access
			// grace holds a held run's TTL tombstones — counted, never
			// written (the held bytes follow the file walk below).
			ttl := ladder.RawTTLFor(r.status)
			if !l.pinned && r.createdAt < daysBefore(nowMs, ttl) {
				if l.held {
					if !l.dying {
						s.AccessHeldRawResults++
						heldRefs[r.filename] = true
					}
					continue
				}
				if opts.DryRun {
					continue // counted via RawObjectsDeleted estimate below
				}
				if _, err := d.Write.ExecContext(ctx, d.Rebind(
					`UPDATE test_results SET raw_deleted_at = ? WHERE id = ? AND raw_deleted_at IS NULL`),
					nowMs, r.id); err != nil {
					s.Errors++
					opts.Log.Warn("gc: raw tombstone failed", "result", r.id, "err", err.Error())
				}
			}
		}

		// Files whose every result is raw-pruned (or that never had
		// results — quarantine/context — at raw.failed of testRun age).
		liveFiles, allFiles, err := fileSets(ctx, d, l.id)
		if err != nil {
			return err
		}
		testRunFailedCutoff := daysBefore(nowMs, ladder.RawFailedDays)
		// optimize-db-schema: the two-arm scan rides the two PARTIAL
		// indexes (EXPLAIN-pinned) — the non-noop arm seeks
		// uq_upload_files_version, the noop arm the tiny ix_upload_files_noop
		// (the full ix_upload_files_latest was dropped as redundant: every
		// status-filtered consumer already preferred the unique index). The
		// UNION ALL returns the SAME row multiset the old single scan did
		// (both arms, no dedup) — the byName grouping and its per-version
		// object deletes keep their exact behavior, duplicate keys and all.
		fileRows, err := d.Read.QueryContext(ctx, d.Rebind(`
			SELECT filename, storage_key FROM upload_files WHERE testrun_id = ? AND status != 'noop'
			UNION ALL
			SELECT filename, storage_key FROM upload_files WHERE testrun_id = ? AND status = 'noop'`), l.id, l.id)
		if err != nil {
			return fmt.Errorf("gc: upload file scan: %w", err)
		}
		type fileRef struct {
			filename string
			key      string
		}
		var files []fileRef
		for fileRows.Next() {
			var f fileRef
			if err := fileRows.Scan(&f.filename, &f.key); err != nil {
				_ = fileRows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the testrun loop: a defer would stack one close per testrun until the function returns
				return err
			}
			files = append(files, f)
		}
		if err := fileRows.Err(); err != nil {
			_ = fileRows.Close()
			return err
		}
		_ = fileRows.Close()

		byName := map[string][]fileRef{}
		for _, f := range files {
			byName[f.filename] = append(byName[f.filename], f)
		}
		for name, refs := range byName {
			_, hasResults := allFiles[name]
			_, liveResults := liveFiles[name]
			if hasResults && liveResults {
				continue // some result still needs its raw
			}
			// No-result files (quarantine/context) of a PINNED run stay too —
			// the TTL branch is pin-exempt; only result-linked deletions (above)
			// can take a pinned run's files.
			// A HELD run's no-result files stay as well (the quarantine tier is
			// the raw ladder's own TTL path; a hidden+purge run's objects are
			// taken by its own death — the run-level DELETE arm is
			// access-blind — so holding here costs a delete-intent run
			// nothing).
			if !hasResults && (l.pinned || l.held || l.createdAt >= testRunFailedCutoff) {
				continue // quarantine/context: keep until raw.failed age
			}
			if opts.DryRun {
				for _, f := range refs {
					if !ingest.IsBlobKey(f.key) && !storage.IsPackRef(f.key) {
						s.RawObjectsDeleted++
					}
				}
				continue
			}
			// Delete every version; the registry rows die only when ALL
			// version deletes succeeded — a transient Delete failure must not
			// orphan raw objects (raw/ paths are outside the blob sweep, so a
			// row-less object leaks forever). Failed files keep their rows
			// and the next sweep retries them.
			// BLOB-KEYED registry rows (attachment bytes deduped onto the blob
			// plane at ingest) skip the object delete — the blob sweep owns
			// their bytes by refcount; deleting here would kill LIVE blobs
			// (raw TTL < attachments TTL). Their registry rows still die with
			// the run's raw: nothing leaks (the blob sweep is refcount-driven,
			// registry-independent). A PACK MEMBER's row dies the same way
			// (add-ingest-batch-packs, design §8): its bytes leave with its
			// pack, held by whatever still names it; the member's index row
			// is released below when nothing does.
			failed := false
			for _, f := range refs {
				if ingest.IsBlobKey(f.key) || storage.IsPackRef(f.key) {
					continue
				}
				if err := store.Delete(ctx, f.key); err != nil && !isMissing(err) {
					failed = true
					s.Errors++
					opts.Log.Warn("gc: raw delete failed", "key", f.key, "err", err.Error())
					continue
				}
				s.RawObjectsDeleted++
			}
			if failed {
				continue
			}
			// optimize-db-schema: the row delete splits along the same two
			// partial indexes (non-noop arm then noop arm — same rows removed,
			// same convergence on partial failure: leftover rows keep their
			// objects-deleted precondition and the next sweep retries them).
			if _, err := d.Write.ExecContext(ctx, d.Rebind(
				`DELETE FROM upload_files WHERE testrun_id = ? AND filename = ? AND status != 'noop'`), l.id, name); err != nil {
				s.Errors++
				opts.Log.Warn("gc: upload file row delete failed", "testrun", l.id, "file", name, "err", err.Error())
				continue
			}
			if _, err := d.Write.ExecContext(ctx, d.Rebind(
				`DELETE FROM upload_files WHERE testrun_id = ? AND filename = ? AND status = 'noop'`), l.id, name); err != nil {
				s.Errors++
				opts.Log.Warn("gc: upload noop row delete failed", "testrun", l.id, "file", name, "err", err.Error())
				continue
			}
			s.RawRowsDeleted++
		}
		// The run's member index rows nothing names any more die with the
		// rows that named them (add-ingest-batch-packs, design §8): a
		// content-deduped twin's noop row keeps its anchor's member until
		// the twin's row dies too; a live attachments or run-artifacts row
		// keeps its member whatever the registry did.
		released, rerr := releaseUnheldMembers(ctx, d, l.id, opts.DryRun)
		if rerr != nil {
			s.Errors++
			opts.Log.Warn("gc: member release failed", "testrun", l.id, "err", rerr.Error())
			continue
		}
		s.PackMembersReleased += released
		// A held run's raw tier held: land the held bytes (Σ the distinct
		// raw objects' sizes the DB records — one batched read per run,
		// R10: the DB's own figures, never a storage call).
		if l.held && len(heldRefs) > 0 {
			var heldNames []string
			for name := range heldRefs {
				heldNames = append(heldNames, name)
			}
			sort.Strings(heldNames)
			dedup := map[string]bool{}
			for _, name := range heldNames {
				for _, f := range byName[name] {
					dedup[f.key] = true
				}
			}
			var keys []string
			for k := range dedup {
				keys = append(keys, k)
			}
			if n, err := rawObjectSizes(ctx, d, keys); err != nil {
				s.Errors++
				opts.Log.Warn("gc: raw held-bytes read failed", "testrun", l.id, "err", err.Error())
			} else {
				s.AccessHeldRawBytes += n
			}
		}
	}
	return nil
}

// fileSets returns the testRun's filenames with any live (unpruned) raw and
// with any results at all.
func fileSets(ctx context.Context, d *db.DB, testRunID string) (live, all map[string]bool, err error) {
	live, all = map[string]bool{}, map[string]bool{}
	rows, qerr := d.Read.QueryContext(ctx, d.Rebind(
		`SELECT filename, raw_deleted_at FROM test_results WHERE testrun_id = ?`), testRunID)
	if qerr != nil {
		return nil, nil, fmt.Errorf("gc: file set scan: %w", qerr)
	}
	defer rows.Close()
	for rows.Next() {
		var fn string
		var rawDeleted sql.NullInt64
		if err := rows.Scan(&fn, &rawDeleted); err != nil {
			return nil, nil, err
		}
		all[fn] = true
		if !rawDeleted.Valid || rawDeleted.Int64 == 0 {
			live[fn] = true
		}
	}
	return live, all, rows.Err()
}

// purgeResultRows hard-deletes result rows past raw TTL + grace. TestRun
// counters stay exact (historical view); per-result children cascade.
func purgeResultRows(ctx context.Context, d *db.DB, project string, ladder Ladder, opts GCOptions, s *GCSummary) error {
	nowMs := opts.Now().UnixMilli()
	cutoffs := []struct {
		statuses []string
		days     int
	}{
		{[]string{"passed", "skipped"}, ladder.RawPassedDays + ladder.ResultGraceDays},
		{[]string{"failed", "broken", "unknown"}, ladder.RawFailedDays + ladder.ResultGraceDays},
	}
	// The access gate (add-access-aware-retention): the TTL arm demands
	// the run's effective access older than the grace; the DELETE-intent
	// OR is access-blind (R9 — an explicit user delete is not a ladder
	// sweep).
	acc := newAccessGate(ladder.AccessGraceDays, opts.Now().Unix())
	var heldIDs []string
	for _, c := range cutoffs {
		dryVerb := "DELETE"
		if opts.DryRun {
			dryVerb = "SELECT COUNT(*)"
		}
		marks := "?" + strings.Repeat(", ?", len(c.statuses)-1)
		// lifecycle != 'live' guard, same as purgeRaw (via its testRun scan)
		// and purgeTestRunRows: a live testRun is still ingesting — its result
		// rows must survive the ladder purge no matter their age. The
		// DELETE-intent OR (add-deletion-hiding) hard-deletes purge-marked
		// results past the grace window whatever their age or status.
		// Placeholder order is positional: project, created_at cutoff, the
		// status marks, the access hold's cutoff (×4, the TTL arm alone —
		// the DELETE-intent OR stays access-blind, R9), then the hidden_at
		// grace cutoff.
		ttlArm := fmt.Sprintf("created_at < ? AND status IN (%s) AND%s", marks, fmt.Sprintf(pinnedRunGuard, "test_results"))
		heldArm := ""
		if !acc.off {
			heldArm = " AND " + acc.held("test_results.testrun_id")
		}
		purgeArm := ttlArm
		if !acc.off {
			purgeArm += " AND NOT " + acc.held("test_results.testrun_id")
		}
		base := fmt.Sprintf(
			`%s FROM test_results WHERE project_id = ? AND (
				(%s)
				OR (hidden = 1 AND purge = 1 AND hidden_at < ?)
			) AND NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = test_results.testrun_id AND l.lifecycle = 'live')`,
			dryVerb, purgeArm)
		args := []any{project, daysBefore(nowMs, c.days)}
		args = append(args, toAny(c.statuses)...)
		args = append(args, acc.args(project)...)
		args = append(args, purgeGraceCutoff(opts))
		// THE HELD COUNT (add-access-aware-retention, design §4): the
		// result rows the grace holds — the TTL arm's mirror with the
		// predicate inverted, counted in the dry run AND the enforcing
		// run (the same code path), with the distinct blob bytes their
		// live refs pin (the cascade the row delete would release).
		if !acc.off {
			heldArgs := []any{project, daysBefore(nowMs, c.days)}
			heldArgs = append(heldArgs, toAny(c.statuses)...)
			heldArgs = append(heldArgs, acc.args(project)...)
			heldArgs = append(heldArgs, purgeGraceCutoff(opts), purgeGraceCutoff(opts))
			// A row the delete-intent lane takes anyway is not held (R9):
			// its own mark, or its run's.
			ids, herr := queryIDs(ctx, d, fmt.Sprintf(
				`SELECT id FROM test_results WHERE project_id = ? AND (%s%s)
			  AND NOT (hidden = 1 AND purge = 1 AND hidden_at IS NOT NULL AND hidden_at < ?)
			  AND testrun_id NOT IN (SELECT xi.id FROM testruns xi WHERE xi.hidden = 1 AND xi.purge = 1 AND xi.hidden_at < ?)
			  AND NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = test_results.testrun_id AND l.lifecycle = 'live')`,
				ttlArm, heldArm), heldArgs...)
			if herr != nil {
				return fmt.Errorf("gc: result held scan: %w", herr)
			}
			heldIDs = append(heldIDs, ids...)
		}
		if opts.DryRun {
			var n int64
			if err := d.Read.QueryRowContext(ctx, d.Rebind(base), args...).Scan(&n); err != nil {
				return fmt.Errorf("gc: result count: %w", err)
			}
			s.ResultsDeleted += n
			continue
		}
		res, err := d.Write.ExecContext(ctx, d.Rebind(base), args...)
		if err != nil {
			return fmt.Errorf("gc: result purge: %w", err)
		}
		if n, _ := res.RowsAffected(); n > 0 {
			s.ResultsDeleted += n
		}
	}
	if len(heldIDs) > 0 {
		s.AccessHeldResults += int64(len(heldIDs))
		if n, err := heldResultBytes(ctx, d, heldIDs, s.heldResultBlobs); err != nil {
			s.Errors++
			opts.Log.Warn("gc: result held-bytes read failed", "err", err.Error())
		} else {
			s.AccessHeldResultBytes += n
		}
	}
	return nil
}

// purgeTestRunRows deletes expired testRun rows; the cascade is the
// tombstone → hard-delete phase (attachment tombstones, results, raw
// registry rows all die with their testRun). Aggregates survive forever.
// The TTL branch is ttlRunWhere (pin-exempt, org keep-floor exempt) — the
// same fragment the guard projection mirrors; the DELETE-intent OR
// (add-deletion-hiding) is pin-blind by design.
func purgeTestRunRows(ctx context.Context, d *db.DB, store storage.Storage, project string, ladder Ladder, opts GCOptions, s *GCSummary) error {
	cutoff := daysBefore(opts.Now().UnixMilli(), ladder.TestRunDays)
	// The access gate (add-access-aware-retention, design §3.2): the TTL
	// arm — ttlRunWhere, the SAME fragment the guard projection mirrors —
	// demands the run's effective access older than the grace; the
	// DELETE-intent OR is access-blind (R9).
	acc := newAccessGate(ladder.AccessGraceDays, opts.Now().Unix())
	// The DELETE-intent OR (add-deletion-hiding): purge-marked runs die
	// past the grace window whatever their age — the irreversible half of
	// a DELETE (hide now, GC later).
	// A run holding a cold pack stands, whichever arm names it, while the
	// cold root cannot be swept (add-cold-storage-tier, design §6.2).
	runWhere := `((` + ttlRunWhere(acc) + `) OR (hidden = 1 AND purge = 1 AND hidden_at < ?))` + s.coldRunGuard()
	// The doomed runs, read BEFORE the delete with the same WHERE: their
	// storage prefix is swept once after the rows die (openspec
	// add-ingest-batch-packs, design §8 — the row-less raw objects of
	// today's leak, and any pack the phases above never saw).
	doomedRows, err := d.Read.QueryContext(ctx, d.Rebind(
		`SELECT id, project_id FROM testruns WHERE `+runWhere),
		append(append([]any{project, cutoff}, acc.args(project)...), purgeGraceCutoff(opts))...)
	if err != nil {
		return fmt.Errorf("gc: dying run scan: %w", err)
	}
	defer func() { _ = doomedRows.Close() }()
	type doomedRun struct{ id, project string }
	var doomed []doomedRun
	for doomedRows.Next() {
		var dr doomedRun
		if serr := doomedRows.Scan(&dr.id, &dr.project); serr != nil {
			return fmt.Errorf("gc: dying run scan: %w", serr)
		}
		doomed = append(doomed, dr)
	}
	if derr := doomedRows.Err(); derr != nil {
		return fmt.Errorf("gc: dying run scan: %w", derr)
	}
	// THE HELD SET (add-access-aware-retention, design §4): the runs the
	// grace holds — the TTL arm's base with the predicate inverted, its
	// count and the distinct blob bytes its live refs pin reported in the
	// dry run AND the enforcing run, and one log line per held run naming
	// its effective access (the operator's why: the run past its TTL
	// still stands because it was read).
	if !acc.off {
		heldIDs, herr := queryIDs(ctx, d, `SELECT id FROM testruns WHERE `+ttlRunWhereBase+` AND `+acc.held("testruns.id")+
			` AND NOT (hidden = 1 AND purge = 1 AND hidden_at IS NOT NULL AND hidden_at < ?)`+s.coldRunGuard(),
			append(append([]any{project, cutoff}, acc.args(project)...), purgeGraceCutoff(opts))...)
		if herr != nil {
			return fmt.Errorf("gc: held run scan: %w", herr)
		}
		if len(heldIDs) > 0 {
			s.AccessHeldTestRuns += int64(len(heldIDs))
			if n, berr := heldRunBytes(ctx, d, heldIDs, s.heldRunBlobs); berr != nil {
				s.Errors++
				opts.Log.Warn("gc: testrun held-bytes read failed", "err", berr.Error())
			} else {
				s.AccessHeldTestRunBytes += n
			}
			eff, eerr := runsEffectiveAccess(ctx, d, heldIDs)
			if eerr != nil {
				s.Errors++
				opts.Log.Warn("gc: held run access read failed", "err", eerr.Error())
			}
			for _, id := range heldIDs {
				at := eff[id]
				opts.Log.Info("gc: testrun held by the access grace (read too recently to purge)",
					"run", id, "effective_access", time.Unix(at, 0).UTC().Format(time.RFC3339),
					"grace_days", acc.days)
			}
		}
	}
	if opts.DryRun {
		s.TestRunsDeleted += int64(len(doomed))
		for _, dr := range doomed {
			if err := sweepRunPrefix(ctx, d, store, dr.project, dr.id, opts, s); err != nil {
				return err
			}
		}
		return nil
	}
	// Run-purge tombstones (add-storage-analytics-retention, the "run
	// purged" state): record the doomed ids BEFORE the delete — same
	// WHERE, one transaction — so compare ?base=, the case history and
	// gate baselines can answer an explicit purged state instead of a
	// generic 404 / silently-empty listing. The run row is the ONLY
	// durable handle on its id, so the marker is written exactly here;
	// ON CONFLICT DO NOTHING keeps a re-run sweep idempotent.
	now := opts.Now().UnixMilli()
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("gc: testRun purge tx: %w", err)
	}
	// The rollback undoes a failed or abandoned purge (a statement's error, a
	// panic, a cancelled context); its error adds nothing to the one returned,
	// and after the commit it is only sql.ErrTxDone.
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, d.Rebind(
		`INSERT INTO run_purge_tombstones (run_id, project_id, purged_at)
		 SELECT id, project_id, ? FROM testruns WHERE `+runWhere+`
		 ON CONFLICT (run_id) DO NOTHING`),
		append(append([]any{now, project, cutoff}, acc.args(project)...), purgeGraceCutoff(opts))...); err != nil {
		return fmt.Errorf("gc: run-purge tombstone write: %w", err)
	}
	res, err := tx.ExecContext(ctx, d.Rebind(
		`DELETE FROM testruns WHERE `+runWhere),
		append(append([]any{project, cutoff}, acc.args(project)...), purgeGraceCutoff(opts))...)
	if err != nil {
		return fmt.Errorf("gc: testRun purge: %w", err)
	}
	// A run the delete spared keeps no tombstone. On Postgres each statement
	// reads its own snapshot: a stamp flushed between the insert above and
	// the delete holds a run the insert already marked.
	if _, err := tx.ExecContext(ctx, d.Rebind(
		`DELETE FROM run_purge_tombstones WHERE project_id = ? AND purged_at = ?
		 AND run_id IN (SELECT id FROM testruns WHERE project_id = ?)`),
		project, now, project); err != nil {
		return fmt.Errorf("gc: run-purge tombstone settle: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gc: testRun purge commit: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		s.TestRunsDeleted += n
	}
	// The dying runs' prefixes, swept once each (their objects; their pack
	// rows with them). Only a run whose ROW is gone: a stamp flushed
	// between the list above and the delete holds the run, and a held run
	// keeps every object.
	for _, dr := range doomed {
		var one int
		switch err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT 1 FROM testruns WHERE id = ?`), dr.id).Scan(&one); {
		case err == nil:
			continue
		case !errors.Is(err, sql.ErrNoRows):
			s.Errors++
			opts.Log.Warn("gc: dying run recheck failed", "testrun", dr.id, "err", err.Error())
			continue
		}
		if err := sweepRunPrefix(ctx, d, store, dr.project, dr.id, opts, s); err != nil {
			return err
		}
	}
	return nil
}

// purgeCases is the delete lane's LAST tier (openspec add-deletion-hiding):
// a purge-marked hidden case hard-deletes once past the grace window AND
// its results are gone (the result tier above takes them first — the
// ladder order guarantees a same-sweep delete completes only when the
// case's every result already died). case_aggregates cascade with the
// row; a case with ANY remaining result keeps until the ladder clears
// it, so the FK never dangles.
func purgeCases(ctx context.Context, d *db.DB, project string, opts GCOptions, s *GCSummary) error {
	const where = `project_id = ? AND hidden = 1 AND purge = 1 AND hidden_at < ?
		AND NOT EXISTS (SELECT 1 FROM test_results r WHERE r.case_id = test_cases.id)`
	if opts.DryRun {
		var n int64
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT COUNT(*) FROM test_cases WHERE `+where), project, purgeGraceCutoff(opts)).Scan(&n); err != nil {
			return fmt.Errorf("gc: case count: %w", err)
		}
		s.CasesDeleted += n
		return nil
	}
	// EXPLICIT LINK CLEANUP (add-defect-typed-links task 1b): the case's
	// external_links rows are polymorphic (owner_kind/owner_id — NO FK
	// cascade by design), so the purge deletes them in the SAME call as
	// the case rows — a link whose owner died this sweep never survives
	// it, and the orphan sweep below is the belt-and-braces tier.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`DELETE FROM external_links WHERE owner_kind = 'testcase' AND owner_id IN (
		   SELECT id FROM test_cases WHERE `+where+`)`),
		project, purgeGraceCutoff(opts)); err != nil {
		return fmt.Errorf("gc: case link cleanup: %w", err)
	}
	res, err := d.Write.ExecContext(ctx, d.Rebind(
		`DELETE FROM test_cases WHERE `+where), project, purgeGraceCutoff(opts))
	if err != nil {
		return fmt.Errorf("gc: case purge: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		s.CasesDeleted += n
	}
	return nil
}

// sweepOrphanLinks is the external_links belt-and-braces tier
// (add-defect-typed-links task 1b): the owner_id is polymorphic with no
// FK, so a crashed write or a future defect-delete lane that misses the
// explicit cleanup strands rows — this sweep reaps every link whose
// owner row is gone (both kinds), the same posture sweepBlobs carries.
func sweepOrphanLinks(ctx context.Context, d *db.DB, opts GCOptions, s *GCSummary) error {
	if opts.DryRun {
		var n int64
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT COUNT(*) FROM external_links WHERE
			   (owner_kind = 'defect' AND owner_id NOT IN (SELECT id FROM defects))
			   OR (owner_kind = 'testcase' AND owner_id NOT IN (SELECT id FROM test_cases))`)).Scan(&n); err != nil {
			return fmt.Errorf("gc: orphan link count: %w", err)
		}
		s.LinksOrphanDeleted += n
		return nil
	}
	n, err := links.SweepOrphanLinks(ctx, d)
	if err != nil {
		return err
	}
	s.LinksOrphanDeleted += n
	return nil
}

// sweepBlobs is the mark-and-sweep GC: mark the referenced set from live
// attachment rows AND comment attachment refs (add-case-collaboration:
// a comment's blobs are live refs too — missing them here would strand
// comments by reaping their screenshots), list blobs/, delete
// unreferenced blobs older than the grace window — re-checking the
// reference set immediately before each delete (a concurrent ingest that
// wrote its blob through the door and just inserted its ref row keeps
// the blob alive; spec 03 "No live blob deletion"). Returns the listing it
// made — the verify phase nominates from it, never from a second listing.
//
// With a cold root (add-cold-storage-tier, design §6.2) the listing covers
// both roots: an object due for deletion leaves both before its row goes,
// and a copy in the root its row does not name is removed once the named
// copy is confirmed (settleCopy).
func sweepBlobs(ctx context.Context, d *db.DB, store storage.Storage, view RetentionView, opts GCOptions, s *GCSummary, sweepStart int64) (*blobListing, error) {
	// Marks are (org, hash) pairs — the ledger and the blob keys are
	// org-scoped (add-orgs-tenancy rule 7b: cross-org dedupe forbidden,
	// so the sweep must never confuse two tenants' identical content).
	mark := map[string]bool{}
	markKey := func(org, hash string) string { return org + "\x00" + hash }
	// The ONE referrer list drives the mark scan (fable B3-04): every
	// table that references blobs — result attachments, comment
	// attachments, run-level artifacts — from internal/blobledger, the
	// ledger's owning seam. The sweep, the reconcile and the live-ref
	// recheck below can no longer disagree about who references a blob
	// (they used to: the recheck missed run_artifacts and would have
	// deleted a live run-artifact blob that appeared after the mark
	// scan).
	for _, markQ := range blobledger.MarkScans() {
		rows, err := d.Read.QueryContext(ctx, markQ)
		if err != nil {
			return nil, fmt.Errorf("gc: mark scan: %w", err)
		}
		for rows.Next() {
			var org, h string
			if err := rows.Scan(&org, &h); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the mark-scan loop: a defer would stack one close per scan until the function returns
				return nil, err
			}
			mark[markKey(org, h)] = true
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}

	// List per org: the blob keys live under {org}/blobs/. Orgs come from
	// the orgs TABLE, not the ledger — an orphan blob (crashed ingest, no
	// ledger row) still belongs to a real org and must be swept.
	orgRows, err := d.Read.QueryContext(ctx, `SELECT id FROM orgs`)
	if err != nil {
		return nil, fmt.Errorf("gc: org scan: %w", err)
	}
	defer orgRows.Close()
	var orgs []string
	for orgRows.Next() {
		var org string
		if err := orgRows.Scan(&org); err != nil {
			return nil, err
		}
		orgs = append(orgs, org)
	}
	if err := orgRows.Err(); err != nil {
		return nil, err
	}

	var objs []storage.Object
	for _, org := range orgs {
		o, lerr := store.List(ctx, org+"/blobs/")
		if lerr != nil {
			return nil, fmt.Errorf("gc: blob list: %w", lerr)
		}
		objs = append(objs, o...)
	}
	cold, err := s.coldState(ctx, d, store, opts)
	if err != nil {
		return nil, err
	}
	listing := &blobListing{hot: objectsByKey(objs), cold: map[string]storage.Object{}}
	coldRows := map[string]bool{} // the keys whose row says cold
	if cold.ready() {
		var found []storage.Object
		for _, org := range orgs {
			o, lerr := cold.root.Store().List(ctx, org+"/blobs/")
			if lerr != nil {
				cold.fail(opts, s, "blob listing", lerr)
				found = nil
				break
			}
			found = append(found, o...)
		}
		listing.cold = objectsByKey(found)
		for _, o := range found {
			if _, both := listing.hot[o.Key]; !both {
				objs = append(objs, o) // a cold-only object is swept too
			}
		}
	}
	if cold.root != nil {
		if coldRows, err = coldBlobKeys(ctx, d); err != nil {
			return nil, err
		}
	}
	pace := newPacer(opts)
	now := opts.Now()
	// The blob sweep's own access condition (add-access-aware-retention,
	// design §3.3): an unreferenced blob's last read newer than the
	// ORG/GLOBAL grace stands one grace — R7: nearly unreachable in the
	// TTL flow (the reference itself is held by the same grace), it
	// bites where a non-access-aware lane released the object (the
	// quota tiers, the delete-intent lane). The blob is org-scoped and
	// shared — no project's grace may hold or release another project's
	// object, so the org (global) ladder resolves it. A blob with no
	// ledger row is an orphan: no row, no stamp, the sweep's own window
	// governs as before.
	blobGate := newAccessGate(view.Global.AccessGraceDays, now.Unix())
	throttle := time.Duration(0)
	if opts.MaxDeletesPerSec > 0 {
		throttle = time.Second / time.Duration(opts.MaxDeletesPerSec)
	}
	for _, o := range objs {
		orgID, hash, ok := storage.BlobKeyParts(o.Key)
		if !ok {
			continue // not a blob key (fan-out residue, staging strays)
		}
		s.BlobsScanned++
		rowCold := coldRows[o.Key]
		if cold.ready() {
			if err := settleBlobCopies(ctx, d, store, cold, opts, s, pace, listing, o.Key, orgID, hash, rowCold); err != nil {
				return nil, err
			}
		} else if rowCold && cold.failed {
			continue // no cold row is judged while the root does not answer
		}
		if mark[markKey(orgID, hash)] {
			continue
		}
		hotObj, inHot := listing.hot[o.Key]
		coldObj, inCold := listing.cold[o.Key]
		if !inHot && !inCold {
			continue // its one copy was a leftover, already removed
		}
		// The newest copy decides the age: a fresh one is an upload whose
		// landing may not have committed.
		youngest := hotObj.ModTime
		if !inHot || (inCold && coldObj.ModTime.After(youngest)) {
			youngest = coldObj.ModTime
		}
		if (inHot && hotObj.ModTime.IsZero()) || (inCold && coldObj.ModTime.IsZero()) {
			youngest = time.Time{} // age unknown
		}
		if youngest.IsZero() || now.Sub(youngest) < time.Duration(opts.GraceDays)*24*time.Hour {
			continue // fresh (or age unknown): inside the grace window
		}
		// The blob's own stamp: one column read beside the row the sweep
		// already holds (the candidate set bounds it — unreferenced, past
		// the window). A read failure skips the delete (the sweep's own
		// posture on its recheck): never delete what could not be checked.
		if !blobGate.off {
			var stamp int64
			if serr := d.Read.QueryRowContext(ctx, d.Rebind(
				`SELECT last_accessed_at FROM blobs WHERE org_id = ? AND hash = ?`),
				orgID, hash).Scan(&stamp); serr != nil {
				if !errors.Is(serr, sql.ErrNoRows) {
					s.Errors++
					opts.Log.Warn("gc: blob access-stamp read failed", "org", orgID, "hash", hash, "err", serr.Error())
					continue
				}
				// no row: an orphan — no stamp, the window governs
			} else if stamp >= blobGate.cutoff {
				s.AccessHeldBlobs++
				s.AccessHeldBlobBytes += o.Size
				continue
			}
		}
		// Pre-delete re-check: the mark set is stale by design — the
		// reference may have appeared since (concurrent upload). The
		// check is org-scoped and reads the SAME referrer list as the
		// mark scan (blobledger), so the two can never disagree.
		live, lerr := blobledger.LiveRefs(ctx, d.Read, d.Rebind, orgID, hash)
		if lerr != nil {
			s.Errors++
			opts.Log.Warn("gc: recheck failed", "org", orgID, "hash", hash, "err", lerr.Error())
			continue
		}
		if live > 0 {
			continue
		}
		var freed int64
		if inHot {
			freed += hotObj.Size
		}
		if inCold {
			freed += coldObj.Size
		}
		if opts.DryRun {
			if orphaned(ctx, d, orgID, hash) {
				s.BlobsOrphanDeleted++
			}
			s.BlobsDeleted++
			s.BytesFreed += freed
			continue
		}
		// Both roots, then the row: a failed delete in either keeps it.
		if inHot {
			if err := store.Delete(ctx, o.Key); err != nil && !isMissing(err) {
				s.Errors++
				opts.Log.Warn("gc: blob delete failed", "key", o.Key, "err", err.Error())
				continue
			}
		}
		if inCold {
			if err := cold.root.Store().Delete(ctx, o.Key); err != nil && !isMissing(err) {
				s.Errors++
				s.ColdErrors++
				opts.Log.Warn("gc: cold blob delete failed (the row is kept)", "key", o.Key, "err", err.Error())
				continue
			}
		}
		s.BlobsDeleted++
		s.BytesFreed += freed
		if orphaned(ctx, d, orgID, hash) {
			s.BlobsOrphanDeleted++
		}
		// The blob object is gone: drop its ledger row too (guarded on
		// refcount = 0 — a reference that already acquired its row keeps
		// it; spec 03 quota ledger).
		if err := blobledger.DropRowIfUnreferenced(ctx, d.Write, d.Rebind, orgID, hash); err != nil {
			s.Errors++
			opts.Log.Warn("gc: ledger row drop failed", "org", orgID, "hash", hash, "err", err.Error())
		}
		if afterBlobDrop != nil {
			afterBlobDrop(orgID, hash) // test seam (P13's second interleaving); never set outside tests
		}
		// THE SWEEP's OWN CONFESSION (fix-storage-trust-registered-blobs,
		// design §4): one fresh live-ref count after the delete, whatever
		// the drop did — the drop's outcome is no evidence (a reference's
		// landing re-creates a dropped row). A count above zero means the
		// sweep deleted a live object: it says so (the row is flagged;
		// the next landing of the same content writes it again). A count
		// of zero (a drift-high refcount with no referrer left) is not
		// that case. A reference that lands after this count re-creates
		// the row unflagged: the lazy net's (the first read, the next
		// verify).
		if live, cerr := blobledger.LiveRefs(ctx, d.Read, d.Rebind, orgID, hash); cerr != nil {
			s.Errors++
			opts.Log.Warn("gc: confession count failed", "org", orgID, "hash", hash, "err", cerr.Error())
		} else if live > 0 {
			if wrote, ferr := blobledger.FlagMissing(ctx, d.Write, d.Rebind, orgID, hash, now.UnixMilli()); ferr != nil {
				s.Errors++
				opts.Log.Warn("gc: confession flag failed", "org", orgID, "hash", hash, "err", ferr.Error())
			} else if wrote {
				s.BlobsMissingFlagged++
				opts.Log.Warn("gc: deleted a live blob (a reference landed inside the sweep's window); the row is flagged missing until the content lands again",
					"org", orgID, "hash", hash, "liveRefs", live)
			}
		}
		if opts.Metrics != nil {
			opts.Metrics.GCBlobs.Inc()
		}
		if throttle > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(throttle):
			}
		}
	}
	return listing, nil
}

// blobListing is what sweepBlobs listed at the blob keys of each root.
type blobListing struct {
	hot, cold map[string]storage.Object
}

func objectsByKey(objs []storage.Object) map[string]storage.Object {
	m := make(map[string]storage.Object, len(objs))
	for _, o := range objs {
		m[o.Key] = o
	}
	return m
}

// coldBlobKeys is the object keys of the rows that say cold.
func coldBlobKeys(ctx context.Context, d *db.DB) (map[string]bool, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT org_id, hash FROM blobs WHERE place = 'cold' AND stored_as = 'blob'`)
	if err != nil {
		return nil, fmt.Errorf("gc: cold rows scan: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string]bool{}
	for rows.Next() {
		var org, hash string
		if err := rows.Scan(&org, &hash); err != nil {
			return nil, fmt.Errorf("gc: cold rows scan: %w", err)
		}
		out[storage.BlobKey(org, hash)] = true
	}
	return out, rows.Err()
}

// settleBlobCopies judges a blob's copy in the root its row does not name
// (design §6.2): removed past the grace window once the named copy is
// confirmed; else the row takes the other place. An object with no row is
// an orphan and the delete phase's. A removed copy leaves the listing.
func settleBlobCopies(ctx context.Context, d *db.DB, store storage.Storage, cold *coldSweep, opts GCOptions, s *GCSummary,
	pace pacer, listing *blobListing, key, orgID, hash string, rowCold bool) error {
	named, other := store, cold.root.Store()
	otherList, place := listing.cold, blobledger.PlaceCold
	if rowCold {
		named, other = other, named
		otherList, place = listing.hot, blobledger.PlaceHot
	}
	obj, ok := otherList[key]
	if !ok {
		return nil
	}
	if !rowCold {
		var one int
		err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT 1 FROM blobs WHERE org_id = ? AND hash = ? AND stored_as = 'blob'`),
			orgID, hash).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			s.Errors++
			opts.Log.Warn("gc: blob row read failed", "org", orgID, "hash", hash, "err", err.Error())
			return nil
		}
	}
	verdict, removed, err := settleCopy(ctx, cold, opts, s, pace, key, named, other, obj)
	if err != nil {
		return err
	}
	if removed {
		delete(otherList, key)
	}
	if verdict != copyMisplaced {
		return nil
	}
	if opts.DryRun {
		s.ColdPlacesCorrected++
		return nil
	}
	wrote, werr := blobledger.SetPlace(ctx, d.Write, d.Rebind, orgID, hash, place, opts.Now().UnixMilli())
	if werr != nil {
		s.Errors++
		opts.Log.Warn("gc: place correction failed", "org", orgID, "hash", hash, "err", werr.Error())
	} else if wrote {
		s.ColdPlacesCorrected++
		opts.Log.Warn("gc: the object stands in the other root; the row's place is corrected", "key", key, "place", place)
	}
	return nil
}

// copyVerdict is what settleCopy found about the named copy.
type copyVerdict int

const (
	copyUnknown   copyVerdict = iota // a root did not answer: nothing is done
	copyNamed                        // the named copy stands
	copyMisplaced                    // only the other copy stands
)

// settleCopy asks the named root for its copy before the other one may go:
// THE CONFIRMING PROBE is what keeps the last copy. removed reports that
// the other copy is gone (or, in the dry run, would be).
func settleCopy(ctx context.Context, cold *coldSweep, opts GCOptions, s *GCSummary, pace pacer,
	key string, named, other storage.Storage, otherObj storage.Object) (verdict copyVerdict, removed bool, err error) {
	present, perr := named.Exists(ctx, key)
	if perr != nil {
		s.ColdErrors++
		opts.Log.Warn("gc: probe of the named copy failed", "key", key, "err", perr.Error())
		return copyUnknown, false, ctx.Err()
	}
	if !present {
		return copyMisplaced, false, nil
	}
	// A young copy may be an upload whose landing is not committed yet; a
	// sweep that could not prove the roots distinct removes no leftover.
	if cold.frozen || !olderThan(otherObj, opts.Now(), opts.GraceDays) {
		return copyNamed, false, nil
	}
	if opts.DryRun {
		s.ColdResiduesDeleted++
		return copyNamed, true, nil
	}
	if err := pace.wait(ctx); err != nil {
		return copyNamed, false, err
	}
	if derr := other.Delete(ctx, key); derr != nil && !isMissing(derr) {
		s.ColdErrors++
		opts.Log.Warn("gc: leftover copy delete failed", "key", key, "err", derr.Error())
		return copyNamed, false, ctx.Err()
	}
	s.ColdResiduesDeleted++
	return copyNamed, true, nil
}

// afterBlobDrop is a test seam invoked after the sweep dropped (or was
// refused) a deleted blob's ledger row and before its confession count
// (P13's second interleaving: the reference commits after the drop).
// Never set outside tests.
var afterBlobDrop func(orgID, hash string)

// verifyBlobs is the GC's verify phase (openspec
// fix-storage-trust-registered-blobs, design §4): registered rows are
// verified from the listing the sweep already made. The listing NOMINATES
// — every live ledger row (refcount > 0) whose (org, hash) is absent from
// it — and one `Exists` per examined row CONFIRMS, under the sweep's own
// delete throttle (a lazy probe is never a storm): absent flags the row;
// present leaves it (the confirm is what makes a stale listing harmless:
// a row first registered, or a repair landed, after the listing was taken
// is absent from it and present to the probe). A nominee whose stored_at
// is later than the listing's start is skipped without a probe (its
// object landed after the listing was taken; a repair's clear then costs
// one probe at most). CLEAR: a row flagged BEFORE this sweep started whose
// probe finds the object back (a restored bucket, a flag that lost its
// race to a repair) is cleared with that one probe; a flag set during the
// sweep is left alone — the listing is stale for an object the sweep
// itself just deleted. The dry run counts both and writes nothing.
//
// Cost: ZERO storage requests on a healthy instance (every live row is in
// its listing); at most one `Exists` per row examined; one streamed read
// of the live rows.
//
// With a cold root (add-cold-storage-tier, design §6.2) a row is judged at
// the root it names, the other root is asked before a flag, and no flag is
// written on a root that is unset, unavailable or silent. A cold row whose
// object is in the hot listing becomes hot while the root is unset or
// unavailable. A cleared flag leaves the place as it is.
func verifyBlobs(ctx context.Context, d *db.DB, store storage.Storage, opts GCOptions, s *GCSummary,
	listing *blobListing, sweepStart int64) error {
	key := func(org, hash string) string { return org + "\x00" + hash }
	cold, err := s.coldState(ctx, d, store, opts)
	if err != nil {
		return err
	}
	throttle := time.Duration(0)
	if opts.MaxDeletesPerSec > 0 {
		throttle = time.Second / time.Duration(opts.MaxDeletesPerSec)
	}
	probe := func(root storage.Storage, blobKey string) (bool, error) {
		if throttle > 0 {
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-time.After(throttle):
			}
		}
		return root.Exists(ctx, blobKey)
	}
	type candidate struct {
		org, hash, place string
		flaggedBefore    bool // missing_at > 0 and missing_at < sweepStart
		live             bool // refcount > 0 (a nominee)
	}
	candidates := map[string]*candidate{}
	var backToHot []candidate // cold rows of an unset or unavailable root
	// NOMINATE: the live BLOB rows, streamed off the ix_blobs_live partial
	// index. A pack row (stored_as = 'pack', add-ingest-batch-packs) has no
	// object in the blobs/ listing to be absent from: only a blob row is
	// evidence of an object at the blob key.
	if err := func() error {
		rows, err := d.Read.QueryContext(ctx, `SELECT org_id, hash, missing_at, stored_at, place FROM blobs WHERE refcount > 0 AND stored_as = 'blob'`)
		if err != nil {
			return fmt.Errorf("gc: verify scan: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var org, hash, place string
			var missingAt, storedAt int64
			if serr := rows.Scan(&org, &hash, &missingAt, &storedAt, &place); serr != nil {
				return fmt.Errorf("gc: verify scan: %w", serr)
			}
			named := listing.hot
			if place == blobledger.PlaceCold {
				if cold.stranded() {
					if _, ok := listing.hot[storage.BlobKey(org, hash)]; ok {
						backToHot = append(backToHot, candidate{org: org, hash: hash})
					}
				}
				if !cold.ready() {
					continue // a cold row is not judged without its root
				}
				named = listing.cold
			}
			if _, ok := named[storage.BlobKey(org, hash)]; ok || storedAt > sweepStart {
				continue // in its listing (healthy), or landed after the listing was taken
			}
			candidates[key(org, hash)] = &candidate{org: org, hash: hash, place: place, live: true,
				flaggedBefore: missingAt > 0 && missingAt < sweepStart}
		}
		return rows.Err()
	}(); err != nil {
		return err
	}
	for _, c := range backToHot {
		if opts.DryRun {
			s.ColdPlacesCorrected++
			continue
		}
		wrote, werr := blobledger.SetPlace(ctx, d.Write, d.Rebind, c.org, c.hash, blobledger.PlaceHot, opts.Now().UnixMilli())
		if werr != nil {
			s.Errors++
			opts.Log.Warn("gc: place correction failed", "org", c.org, "hash", c.hash, "err", werr.Error())
		} else if wrote {
			s.ColdPlacesCorrected++
		}
	}
	// CLEAR: every row flagged before the sweep started (the ix_blobs_missing
	// partial index), whether or not its object is in the listing.
	if err := func() error {
		flagged, err := d.Read.QueryContext(ctx, d.Rebind(`SELECT org_id, hash, place FROM blobs WHERE missing_at > 0 AND missing_at < ? AND stored_as = 'blob'`), sweepStart)
		if err != nil {
			return fmt.Errorf("gc: verify flagged scan: %w", err)
		}
		defer func() { _ = flagged.Close() }()
		for flagged.Next() {
			var org, hash, place string
			if serr := flagged.Scan(&org, &hash, &place); serr != nil {
				return fmt.Errorf("gc: verify flagged scan: %w", serr)
			}
			if place == blobledger.PlaceCold && !cold.ready() {
				continue
			}
			if c, ok := candidates[key(org, hash)]; ok {
				c.flaggedBefore = true
				continue
			}
			candidates[key(org, hash)] = &candidate{org: org, hash: hash, place: place, flaggedBefore: true}
		}
		return flagged.Err()
	}(); err != nil {
		return err
	}

	// Deterministic order.
	keys := make([]string, 0, len(candidates))
	for k := range candidates {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	now := opts.Now().UnixMilli()
	for _, k := range keys {
		c := candidates[k]
		if c.place == blobledger.PlaceCold && !cold.ready() {
			continue // the root went away during this phase
		}
		named, other, otherPlace := store, storage.Storage(nil), blobledger.PlaceCold
		if cold.ready() {
			other = cold.root.Store()
		}
		if c.place == blobledger.PlaceCold {
			named, other, otherPlace = other, named, blobledger.PlaceHot
		}
		present, perr := probe(named, storage.BlobKey(c.org, c.hash))
		if perr == nil && !present && other != nil {
			// The second root, before the object counts as gone.
			if present, perr = probe(other, storage.BlobKey(c.org, c.hash)); perr == nil && present {
				if opts.DryRun {
					s.ColdPlacesCorrected++
				} else if wrote, werr := blobledger.SetPlace(ctx, d.Write, d.Rebind, c.org, c.hash, otherPlace, now); werr != nil {
					s.Errors++
					opts.Log.Warn("gc: place correction failed", "org", c.org, "hash", c.hash, "err", werr.Error())
					continue
				} else if wrote {
					s.ColdPlacesCorrected++
				}
			}
		}
		if perr != nil {
			s.Errors++
			opts.Log.Warn("gc: verify probe failed", "org", c.org, "hash", c.hash, "err", perr.Error())
			continue
		}
		mayFlag := true
		if !present && c.live {
			var merr error
			if mayFlag, merr = cold.mayFlag(ctx, d, opts, s); merr != nil {
				return merr
			}
		}
		switch {
		case !present && c.live && mayFlag:
			if opts.DryRun {
				s.BlobsMissingFlagged++
				continue
			}
			if wrote, ferr := blobledger.FlagMissing(ctx, d.Write, d.Rebind, c.org, c.hash, now); ferr != nil {
				s.Errors++
				opts.Log.Warn("gc: verify flag failed", "org", c.org, "hash", c.hash, "err", ferr.Error())
			} else if wrote {
				s.BlobsMissingFlagged++
				opts.Log.Warn("gc: registered blob missing from storage (flagged; its next landing writes it again)",
					"org", c.org, "hash", c.hash)
			}
		case present && c.flaggedBefore:
			if opts.DryRun {
				s.BlobsFlagCleared++
				continue
			}
			if wrote, lerr := blobledger.ClearMissing(ctx, d.Write, d.Rebind, c.org, c.hash); lerr != nil {
				s.Errors++
				opts.Log.Warn("gc: flag clear failed", "org", c.org, "hash", c.hash, "err", lerr.Error())
			} else if wrote {
				s.BlobsFlagCleared++
				opts.Log.Info("gc: flagged blob found back in storage (flag cleared)", "org", c.org, "hash", c.hash)
			}
		}
	}
	return nil
}

// orphaned reports whether no referrer of any kind — result attachment
// rows (live or tombstoned), comment attachment refs, or run-level
// artifact rows — exists for the (org, hash) blob: a blob stranded by a
// crashed ingest. Org-scoped per the ledger law (rule 7b): another
// org's identical content is not this blob's referrer. Reads the same
// blobledger referrer list as the sweep and the reconcile.
func orphaned(ctx context.Context, d *db.DB, orgID, hash string) bool {
	ok, err := blobledger.HasAnyRef(ctx, d.Read, d.Rebind, orgID, hash)
	if err != nil {
		return false
	}
	return !ok
}

func isMissing(err error) bool {
	// errors.Is: a wrapped ErrNotFound is a miss too; the text clause stays
	// for a storage backend that answers the sentinel as text alone.
	return err != nil && (errors.Is(err, storage.ErrNotFound) || strings.Contains(err.Error(), storage.ErrNotFound.Error()))
}

func toAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// --- the access grace's helpers (add-access-aware-retention) ------------------

// inListChunk is the bounded IN-list law's chunk (500 per list); a var
// so a test can cross a chunk boundary with two rows.
var inListChunk = 500

// inListPlaceholders builds one IN list's placeholders and args.
func inListPlaceholders(vals []string) (string, []any) {
	ph := make([]string, len(vals))
	args := make([]any, len(vals))
	for i, v := range vals {
		ph[i] = "?"
		args[i] = v
	}
	return strings.Join(ph, ","), args
}

// rawObjectSizes sums the raw objects' DB-recorded sizes for one held
// run's distinct refs (R10: a blob row's size for a blob-keyed ref, a
// pack member's size for a packed member, 0 for a plain raw registry
// row — the DB's own figures, never a storage call).
func rawObjectSizes(ctx context.Context, d *db.DB, refs []string) (int64, error) {
	if len(refs) == 0 {
		return 0, nil
	}
	var total int64
	// Blob-keyed refs: (org, hash) → blobs.size.
	type bh struct{ org, hash string }
	blobKeys := map[bh]bool{}
	type pk struct{ key, hash string }
	packKeys := map[pk]bool{}
	for _, ref := range refs {
		if org, hash, ok := storage.BlobKeyParts(ref); ok {
			blobKeys[bh{org, hash}] = true
		} else if key, hash, ok := storage.PackRefParts(ref); ok {
			packKeys[pk{key, hash}] = true
		}
	}
	for k := range blobKeys {
		var size int64
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT size FROM blobs WHERE org_id = ? AND hash = ?`), k.org, k.hash).Scan(&size); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue // no row, no recorded size: counts 0 (R10)
			}
			return 0, fmt.Errorf("gc: raw held sizes (blobs): %w", err)
		}
		total += size
	}
	for k := range packKeys {
		var size int64
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT m.size FROM raw_pack_members m JOIN raw_packs p ON p.id = m.pack_id
				WHERE p.storage_key = ? AND m.hash = ?`), k.key, k.hash).Scan(&size); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			return 0, fmt.Errorf("gc: raw held sizes (pack members): %w", err)
		}
		total += size
	}
	return total, nil
}

// runsEffectiveAccess computes each candidate run's effective access
// (unix seconds) — THE JOIN OVER THE CANDIDATE SET the design names
// (§3.2): the run's own stamp, the stamps of the blob rows its live
// attachment and run-artifact refs name, the stamps of its pack rows —
// reads only (0 = never read; a write is not an access, R2). Chunked by the
// bounded IN-list law.
func runsEffectiveAccess(ctx context.Context, d *db.DB, runIDs []string) (map[string]int64, error) {
	out := map[string]int64{}
	for start := 0; start < len(runIDs); start += inListChunk {
		end := start + inListChunk
		if end > len(runIDs) {
			end = len(runIDs)
		}
		chunk := runIDs[start:end]
		ph, ids := inListPlaceholders(chunk)
		var args []any
		for range 4 { // one bind per IN list
			args = append(args, ids...)
		}
		q := fmt.Sprintf(`SELECT run_id, MAX(sec) FROM (
				SELECT xt.id AS run_id, xt.last_accessed_at AS sec FROM testruns xt WHERE xt.id IN (%[1]s)
				UNION ALL
				SELECT xa.testrun_id, xb.last_accessed_at FROM attachments xa
					JOIN blobs xb ON xb.org_id = xa.org_id AND xb.hash = xa.hash
					WHERE xa.testrun_id IN (%[1]s) AND xa.deleted_at IS NULL AND xb.stored_as = 'blob'
				UNION ALL
				SELECT xra.testrun_id, xrb.last_accessed_at FROM run_artifacts xra
					JOIN blobs xrb ON xrb.org_id = xra.org_id AND xrb.hash = xra.hash
					WHERE xra.testrun_id IN (%[1]s) AND xra.deleted_at IS NULL AND xra.hash != '' AND xrb.stored_as = 'blob'
				UNION ALL
				SELECT xp.testrun_id, xp.last_accessed_at FROM raw_packs xp
					WHERE xp.testrun_id IN (%[1]s)
			) eff GROUP BY run_id`, ph)
		if err := scanEffectiveAccess(ctx, d, out, q, args); err != nil {
			return nil, fmt.Errorf("gc: effective access: %w", err)
		}
	}
	return out, nil
}

// scanEffectiveAccess reads one chunk's (run, seconds) rows into out.
func scanEffectiveAccess(ctx context.Context, d *db.DB, out map[string]int64, q string, args []any) error {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(q), args...)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var sec int64
		if err := rows.Scan(&id, &sec); err != nil {
			return err
		}
		out[id] = sec
	}
	return rows.Err()
}

// queryIDs reads a one-column id query whole.
func queryIDs(ctx context.Context, d *db.DB, q string, args ...any) ([]string, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(q), args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// heldRunBytes sums the blob bytes the held runs' live refs pin (their
// attachment and run-artifact refs — the cascade the run delete would
// release), counting each (org, hash) once across the sweep's chunks and
// projects (seen).
func heldRunBytes(ctx context.Context, d *db.DB, runIDs []string, seen map[blobKey]bool) (int64, error) {
	return distinctBlobBytes(ctx, d, runIDs, seen, `
		SELECT xb.org_id, xb.hash, xb.size FROM attachments xa JOIN blobs xb ON xb.org_id = xa.org_id AND xb.hash = xa.hash
			WHERE xa.testrun_id IN (%[1]s) AND xa.deleted_at IS NULL AND xb.stored_as = 'blob'
		UNION SELECT xb.org_id, xb.hash, xb.size FROM run_artifacts xra JOIN blobs xb ON xb.org_id = xra.org_id AND xb.hash = xra.hash
			WHERE xra.testrun_id IN (%[1]s) AND xra.deleted_at IS NULL AND xra.hash != '' AND xb.stored_as = 'blob'`, 2)
}

// heldResultBytes is the same for the held result rows' live attachment
// refs (attachments result_id ON DELETE CASCADE).
func heldResultBytes(ctx context.Context, d *db.DB, resultIDs []string, seen map[blobKey]bool) (int64, error) {
	return distinctBlobBytes(ctx, d, resultIDs, seen, `
		SELECT DISTINCT xb.org_id, xb.hash, xb.size FROM attachments xa JOIN blobs xb ON xb.org_id = xa.org_id AND xb.hash = xa.hash
			WHERE xa.result_id IN (%[1]s) AND xa.deleted_at IS NULL AND xb.stored_as = 'blob'`, 1)
}

// distinctBlobBytes runs q over ids in bounded chunks and sums the size of
// each blob not yet in seen. lists is the number of IN lists q holds.
func distinctBlobBytes(ctx context.Context, d *db.DB, ids []string, seen map[blobKey]bool, q string, lists int) (int64, error) {
	var total int64
	for start := 0; start < len(ids); start += inListChunk {
		ph, chunk := inListPlaceholders(ids[start:min(start+inListChunk, len(ids))])
		var args []any
		for range lists {
			args = append(args, chunk...)
		}
		n, err := unseenBlobBytes(ctx, d, seen, fmt.Sprintf(q, ph), args)
		if err != nil {
			return 0, fmt.Errorf("gc: held bytes: %w", err)
		}
		total += n
	}
	return total, nil
}

// unseenBlobBytes sums one chunk's (org, hash, size) rows, skipping and
// recording the blobs seen already.
func unseenBlobBytes(ctx context.Context, d *db.DB, seen map[blobKey]bool, q string, args []any) (int64, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(q), args...)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()
	var total int64
	for rows.Next() {
		var k blobKey
		var size int64
		if err := rows.Scan(&k.org, &k.hash, &size); err != nil {
			return 0, err
		}
		if !seen[k] {
			seen[k] = true
			total += size
		}
	}
	return total, rows.Err()
}

// blobKey is one blob's identity in a tier's held-bytes set.
type blobKey struct{ org, hash string }
