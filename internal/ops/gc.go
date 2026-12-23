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
	sweepStart := opts.Now().UnixMilli()
	listing, err := sweepBlobs(ctx, d, store, opts, s, sweepStart)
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
	if err := sweepPacks(ctx, d, store, opts, s, sweepStart); err != nil {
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
		cutoff := daysBefore(opts.Now().UnixMilli(), view.LadderFor(p).TestRunDays)
		rows, err := d.Read.QueryContext(ctx, d.Rebind(
			`SELECT id FROM testruns WHERE `+ttlRunWhere), p, cutoff)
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

// ttlRunWhere is the TTL branch of the testRun purge AND the guard
// projection (they must mirror each other exactly — see guardSweep):
// non-live, unpinned, past the ladder cutoff, and outside the org
// keep-floor. The floor's subquery shields the OrgKeepFloor newest
// NON-LIVE runs (live runs are already TTL-exempt and must not consume
// floor slots — a fleet with 2 live runs would otherwise leave its
// finished history unshielded; hidden runs DO count: hidden ≠ retained
// is law, they are real runs). id DESC breaks created_at ties so the
// shielded set is deterministic.
var ttlRunWhere = fmt.Sprintf(`project_id = ? AND lifecycle != 'live' AND pinned = 0 AND created_at < ?
	AND id NOT IN (SELECT floor.id FROM testruns floor WHERE floor.lifecycle != 'live'
		ORDER BY floor.created_at DESC, floor.id DESC LIMIT %d)`, OrgKeepFloor)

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
	rows, err := d.Read.QueryContext(ctx, d.Rebind(fmt.Sprintf(`
		SELECT a.id, a.name, a.mime, a.size, a.stored_at, a.hash,
		       COALESCE(r.full_name, ''), COALESCE(r.status, '')
		FROM attachments a
		LEFT JOIN test_results r ON r.id = a.result_id
		WHERE a.project_id = ? AND a.deleted_at IS NULL AND a.stored_at < ?
		  AND NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = a.testrun_id AND l.lifecycle = 'live')
		  AND%s`,
		fmt.Sprintf(pinnedRunGuard, "a"))),
		project, daysBefore(nowMs, gate))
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
	for rows.Next() {
		var id, name, mime, hash, caseName, status string
		var size, storedAt int64
		if err := rows.Scan(&id, &name, &mime, &size, &storedAt, &hash, &caseName, &status); err != nil {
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
	}
	if err := purgeRows.Err(); err != nil {
		return err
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
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT id, created_at, pinned FROM testruns
		WHERE project_id = ? AND lifecycle != 'live' AND (
			(pinned = 0 AND created_at < ?)
			OR (hidden = 1 AND purge = 1 AND hidden_at < ?)
			OR EXISTS (SELECT 1 FROM test_results pr WHERE pr.testrun_id = testruns.id
				AND pr.hidden = 1 AND pr.purge = 1 AND pr.hidden_at < ?))`),
		project, daysBefore(nowMs, ladder.RawPassedDays), grace, grace)
	if err != nil {
		return fmt.Errorf("gc: testRun scan: %w", err)
	}
	defer rows.Close()
	type testRun struct {
		id        string
		createdAt int64
		pinned    bool
	}
	var testRuns []testRun
	for rows.Next() {
		var l testRun
		if err := rows.Scan(&l.id, &l.createdAt, &l.pinned); err != nil {
			return err
		}
		testRuns = append(testRuns, l)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, l := range testRuns {
		resRows, err := d.Read.QueryContext(ctx, d.Rebind(`
			SELECT id, status, created_at, hidden, purge, hidden_at FROM test_results
			WHERE testrun_id = ? AND raw_deleted_at IS NULL`), l.id)
		if err != nil {
			return fmt.Errorf("gc: result scan: %w", err)
		}
		type res struct {
			id        string
			status    string
			createdAt int64
			hidden    int
			purge     int
			hiddenAt  sql.NullInt64
		}
		var results []res
		for resRows.Next() {
			var r res
			if err := resRows.Scan(&r.id, &r.status, &r.createdAt, &r.hidden, &r.purge, &r.hiddenAt); err != nil {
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
			// not): a pinned run's raw lives until the pin goes.
			ttl := ladder.RawTTLFor(r.status)
			if !l.pinned && r.createdAt < daysBefore(nowMs, ttl) {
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
			if !hasResults && (l.pinned || l.createdAt >= testRunFailedCutoff) {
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
		base := fmt.Sprintf(
			`%s FROM test_results WHERE project_id = ? AND (
				(created_at < ? AND status IN (%s) AND%s)
				OR (hidden = 1 AND purge = 1 AND hidden_at < ?)
			) AND NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = test_results.testrun_id AND l.lifecycle = 'live')`,
			dryVerb, marks, fmt.Sprintf(pinnedRunGuard, "test_results"))
		// Placeholder order is positional: project, created_at cutoff, the
		// status marks, then the hidden_at grace cutoff.
		args := append(append([]any{project, daysBefore(nowMs, c.days)}, toAny(c.statuses)...), purgeGraceCutoff(opts))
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
	// The DELETE-intent OR (add-deletion-hiding): purge-marked runs die
	// past the grace window whatever their age — the irreversible half of
	// a DELETE (hide now, GC later).
	runWhere := `((` + ttlRunWhere + `) OR (hidden = 1 AND purge = 1 AND hidden_at < ?))`
	// The doomed runs, read BEFORE the delete with the same WHERE: their
	// storage prefix is swept once after the rows die (openspec
	// add-ingest-batch-packs, design §8 — the row-less raw objects of
	// today's leak, and any pack the phases above never saw).
	doomedRows, err := d.Read.QueryContext(ctx, d.Rebind(
		`SELECT id, project_id FROM testruns WHERE `+runWhere), project, cutoff, purgeGraceCutoff(opts))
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
		now, project, cutoff, purgeGraceCutoff(opts)); err != nil {
		return fmt.Errorf("gc: run-purge tombstone write: %w", err)
	}
	res, err := tx.ExecContext(ctx, d.Rebind(
		`DELETE FROM testruns WHERE `+runWhere), project, cutoff, purgeGraceCutoff(opts))
	if err != nil {
		return fmt.Errorf("gc: testRun purge: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("gc: testRun purge commit: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		s.TestRunsDeleted += n
	}
	// The dying runs' prefixes, swept once each (their objects; their pack
	// rows with them).
	for _, dr := range doomed {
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
func sweepBlobs(ctx context.Context, d *db.DB, store storage.Storage, opts GCOptions, s *GCSummary, sweepStart int64) ([]storage.Object, error) {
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
	now := opts.Now()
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
		if mark[markKey(orgID, hash)] {
			continue
		}
		if o.ModTime.IsZero() || now.Sub(o.ModTime) < time.Duration(opts.GraceDays)*24*time.Hour {
			continue // fresh (or age unknown): inside the grace window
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
		if opts.DryRun {
			if orphaned(ctx, d, orgID, hash) {
				s.BlobsOrphanDeleted++
			}
			s.BlobsDeleted++
			s.BytesFreed += o.Size
			continue
		}
		if err := store.Delete(ctx, o.Key); err != nil && !isMissing(err) {
			s.Errors++
			opts.Log.Warn("gc: blob delete failed", "key", o.Key, "err", err.Error())
			continue
		}
		s.BlobsDeleted++
		s.BytesFreed += o.Size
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
	return objs, nil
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
func verifyBlobs(ctx context.Context, d *db.DB, store storage.Storage, opts GCOptions, s *GCSummary,
	listing []storage.Object, sweepStart int64) error {
	key := func(org, hash string) string { return org + "\x00" + hash }
	inListing := make(map[string]bool, len(listing))
	for _, o := range listing {
		if org, hash, ok := storage.BlobKeyParts(o.Key); ok {
			inListing[key(org, hash)] = true
		}
	}
	throttle := time.Duration(0)
	if opts.MaxDeletesPerSec > 0 {
		throttle = time.Second / time.Duration(opts.MaxDeletesPerSec)
	}
	probe := func(blobKey string) (bool, error) {
		if throttle > 0 {
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-time.After(throttle):
			}
		}
		return store.Exists(ctx, blobKey)
	}
	type candidate struct {
		org, hash     string
		flaggedBefore bool // missing_at > 0 and missing_at < sweepStart
		live          bool // refcount > 0 (a nominee)
	}
	candidates := map[string]*candidate{}
	// NOMINATE: the live BLOB rows, streamed off the ix_blobs_live partial
	// index. A pack row (stored_as = 'pack', add-ingest-batch-packs) has no
	// object in the blobs/ listing to be absent from: only a blob row is
	// evidence of an object at the blob key.
	if err := func() error {
		rows, err := d.Read.QueryContext(ctx, `SELECT org_id, hash, missing_at, stored_at FROM blobs WHERE refcount > 0 AND stored_as = 'blob'`)
		if err != nil {
			return fmt.Errorf("gc: verify scan: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var org, hash string
			var missingAt, storedAt int64
			if serr := rows.Scan(&org, &hash, &missingAt, &storedAt); serr != nil {
				return fmt.Errorf("gc: verify scan: %w", serr)
			}
			if inListing[key(org, hash)] || storedAt > sweepStart {
				continue // in its listing (healthy), or landed after the listing was taken
			}
			candidates[key(org, hash)] = &candidate{org: org, hash: hash, live: true, flaggedBefore: missingAt > 0 && missingAt < sweepStart}
		}
		return rows.Err()
	}(); err != nil {
		return err
	}
	// CLEAR: every row flagged before the sweep started (the ix_blobs_missing
	// partial index), whether or not its object is in the listing.
	if err := func() error {
		flagged, err := d.Read.QueryContext(ctx, d.Rebind(`SELECT org_id, hash FROM blobs WHERE missing_at > 0 AND missing_at < ? AND stored_as = 'blob'`), sweepStart)
		if err != nil {
			return fmt.Errorf("gc: verify flagged scan: %w", err)
		}
		defer func() { _ = flagged.Close() }()
		for flagged.Next() {
			var org, hash string
			if serr := flagged.Scan(&org, &hash); serr != nil {
				return fmt.Errorf("gc: verify flagged scan: %w", serr)
			}
			if c, ok := candidates[key(org, hash)]; ok {
				c.flaggedBefore = true
				continue
			}
			candidates[key(org, hash)] = &candidate{org: org, hash: hash, flaggedBefore: true}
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
		present, perr := probe(storage.BlobKey(c.org, c.hash))
		if perr != nil {
			s.Errors++
			opts.Log.Warn("gc: verify probe failed", "org", c.org, "hash", c.hash, "err", perr.Error())
			continue
		}
		switch {
		case !present && c.live:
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
			if wrote, lerr := blobledger.Landed(ctx, d.Write, d.Rebind, c.org, c.hash, 0, now); lerr != nil {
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
