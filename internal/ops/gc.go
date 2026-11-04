// GC + retention ladder purge (spec 03, authoritative; single maintenance
// job under the registry's DB lease, spec 09). Phases:
//
//	A. ladder purge, per project, outermost layer first:
//	   1. attachments (rules first-match → large-size → floor); expired
//	      refs tombstone (deleted_at) — metadata stays, blob dies with its
//	      last live referrer (max retention over referrers);
//	   2. raw (status-aware: passed/skipped at raw.passed, failures at
//	      raw.failed); per-result tombstones, raw objects deleted once every
//	      result in a file is pruned (no-result files — quarantine/context —
//	      purge at raw.failed);
//	   3. result rows at raw TTL + grace (hard delete; testRun counters stay);
//	   4. testRun rows at testRun TTL (cascade hard-deletes the tombstones —
//	      the tombstone → hard-delete phase). Aggregates live forever.
//	B. mark-and-sweep blob GC: mark the referenced-hash set from live ref
//	   rows, list blobs/, and delete unreferenced blobs older than the
//	   grace window — with a per-blob reference RE-CHECK immediately before
//	   each delete (put-if-absent re-write semantics close the concurrent
//	   upload race by construction; the re-check covers the residue).
//
// Dry-run mode computes and reports every phase without mutating.
package ops

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/db"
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
	// Metrics optionally wires testorama_gc_deleted_blobs_total.
	Metrics *obs.Metrics
	// Now is the clock (tests inject; default time.Now).
	Now func() time.Time
	// Log is the logger (default slog.Default).
	Log *slog.Logger
}

// GCSummary is the run report (audit row, job.finished payload, CLI print).
type GCSummary struct {
	DryRun                bool  `json:"dry_run"`
	AttachmentsTombstoned int64 `json:"attachments_tombstoned"`
	RawObjectsDeleted     int64 `json:"raw_objects_deleted"`
	RawRowsDeleted        int64 `json:"raw_rows_deleted"`
	ResultsDeleted        int64 `json:"results_deleted"`
	TestRunsDeleted       int64 `json:"testruns_deleted"`
	CasesDeleted          int64 `json:"cases_deleted"` // purge-intent cases whose results died first (add-deletion-hiding)
	BlobsScanned          int64 `json:"blobs_scanned"`
	BlobsDeleted          int64 `json:"blobs_deleted"`
	BlobsOrphanDeleted    int64 `json:"blobs_orphan_deleted"`
	BytesFreed            int64 `json:"bytes_freed"`
	Errors                int64 `json:"errors"`
}

// DefaultGCGraceDays is the spec-03 sweep grace default.
const DefaultGCGraceDays = 7

// RunGC executes the retention ladder purge + mark-and-sweep blob GC.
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

	projects, err := listProjects(ctx, d)
	if err != nil {
		return nil, err
	}
	for _, p := range projects {
		ladder := view.LadderFor(p)
		if err := purgeAttachments(ctx, d, p, ladder, view.RulesFor(p), opts, s); err != nil {
			return nil, err
		}
		if err := purgeRaw(ctx, d, store, p, ladder, opts, s); err != nil {
			return nil, err
		}
		if err := purgeResultRows(ctx, d, p, ladder, opts, s); err != nil {
			return nil, err
		}
		if err := purgeTestRunRows(ctx, d, p, ladder, opts, s); err != nil {
			return nil, err
		}
		if err := purgeCases(ctx, d, p, opts, s); err != nil {
			return nil, err
		}
	}
	if err := sweepBlobs(ctx, d, store, opts, s); err != nil {
		return nil, err
	}
	return s, nil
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
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT a.id, a.name, a.mime, a.size, a.stored_at, a.hash,
		       COALESCE(r.full_name, ''), COALESCE(r.status, '')
		FROM attachments a
		LEFT JOIN test_results r ON r.id = a.result_id
		WHERE a.project_id = ? AND a.deleted_at IS NULL AND a.stored_at < ?
		  AND NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = a.testrun_id AND l.lifecycle = 'live')`),
		project, daysBefore(nowMs, gate))
	if err != nil {
		return fmt.Errorf("gc: attachments scan: %w", err)
	}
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
			rows.Close()
			return err
		}
		ttlDays := -1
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
		rows.Close()
		return err
	}
	rows.Close()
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
	for purgeRows.Next() {
		var c cand
		if err := purgeRows.Scan(&c.id, &c.hash, &c.storedAt); err != nil {
			purgeRows.Close()
			return err
		}
		expired = append(expired, c)
	}
	if err := purgeRows.Err(); err != nil {
		purgeRows.Close()
		return err
	}
	purgeRows.Close()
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
				_, err = tx.ExecContext(ctx, d.Rebind(
					`UPDATE blobs SET refcount = CASE WHEN refcount > 0 THEN refcount - 1 ELSE 0 END WHERE hash = ?`), c.hash)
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
	// layer); live testRuns are exempt. DELETE intent (add-deletion-hiding)
	// joins the candidate set early: a hidden+purge run — or a run holding
	// hidden+purge results — past the grace window walks the same raw
	// tombstone + file-deletion path regardless of age.
	grace := purgeGraceCutoff(opts)
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT id, created_at FROM testruns
		WHERE project_id = ? AND lifecycle != 'live' AND (
			created_at < ?
			OR (hidden = 1 AND purge = 1 AND hidden_at < ?)
			OR EXISTS (SELECT 1 FROM test_results pr WHERE pr.testrun_id = testruns.id
				AND pr.hidden = 1 AND pr.purge = 1 AND pr.hidden_at < ?))`),
		project, daysBefore(nowMs, ladder.RawPassedDays), grace, grace)
	if err != nil {
		return fmt.Errorf("gc: testRun scan: %w", err)
	}
	type testRun struct {
		id        string
		createdAt int64
	}
	var testRuns []testRun
	for rows.Next() {
		var l testRun
		if err := rows.Scan(&l.id, &l.createdAt); err != nil {
			rows.Close()
			return err
		}
		testRuns = append(testRuns, l)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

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
				resRows.Close()
				return err
			}
			results = append(results, r)
		}
		if err := resRows.Err(); err != nil {
			resRows.Close()
			return err
		}
		resRows.Close()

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
			ttl := ladder.RawTTLFor(r.status)
			if r.createdAt >= daysBefore(nowMs, ttl) {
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

		// Files whose every result is raw-pruned (or that never had
		// results — quarantine/context — at raw.failed of testRun age).
		liveFiles, allFiles, err := fileSets(ctx, d, l.id)
		if err != nil {
			return err
		}
		testRunFailedCutoff := daysBefore(nowMs, ladder.RawFailedDays)
		fileRows, err := d.Read.QueryContext(ctx, d.Rebind(
			`SELECT filename, storage_key FROM upload_files WHERE testrun_id = ?`), l.id)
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
				fileRows.Close()
				return err
			}
			files = append(files, f)
		}
		if err := fileRows.Err(); err != nil {
			fileRows.Close()
			return err
		}
		fileRows.Close()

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
			if !hasResults && l.createdAt >= testRunFailedCutoff {
				continue // quarantine/context: keep until raw.failed age
			}
			if opts.DryRun {
				s.RawObjectsDeleted += int64(len(refs))
				continue
			}
			// Delete every version; the registry rows die only when ALL
			// version deletes succeeded — a transient Delete failure must not
			// orphan raw objects (raw/ paths are outside the blob sweep, so a
			// row-less object leaks forever). Failed files keep their rows
			// and the next sweep retries them.
			failed := false
			for _, f := range refs {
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
			if _, err := d.Write.ExecContext(ctx, d.Rebind(
				`DELETE FROM upload_files WHERE testrun_id = ? AND filename = ?`), l.id, name); err != nil {
				s.Errors++
				opts.Log.Warn("gc: upload file row delete failed", "testrun", l.id, "file", name, "err", err.Error())
				continue
			}
			s.RawRowsDeleted++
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
				(created_at < ? AND status IN (%s))
				OR (hidden = 1 AND purge = 1 AND hidden_at < ?)
			) AND NOT EXISTS (SELECT 1 FROM testruns l WHERE l.id = test_results.testrun_id AND l.lifecycle = 'live')`,
			dryVerb, marks)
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
func purgeTestRunRows(ctx context.Context, d *db.DB, project string, ladder Ladder, opts GCOptions, s *GCSummary) error {
	cutoff := daysBefore(opts.Now().UnixMilli(), ladder.TestRunDays)
	// The DELETE-intent OR (add-deletion-hiding): purge-marked runs die
	// past the grace window whatever their age — the irreversible half of
	// a DELETE (hide now, GC later).
	const runWhere = `project_id = ? AND lifecycle != 'live' AND (created_at < ? OR (hidden = 1 AND purge = 1 AND hidden_at < ?))`
	if opts.DryRun {
		var n int64
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT COUNT(*) FROM testruns WHERE `+runWhere),
			project, cutoff, purgeGraceCutoff(opts)).Scan(&n); err != nil {
			return fmt.Errorf("gc: testRun count: %w", err)
		}
		s.TestRunsDeleted += n
		return nil
	}
	res, err := d.Write.ExecContext(ctx, d.Rebind(
		`DELETE FROM testruns WHERE `+runWhere), project, cutoff, purgeGraceCutoff(opts))
	if err != nil {
		return fmt.Errorf("gc: testRun purge: %w", err)
	}
	if n, _ := res.RowsAffected(); n > 0 {
		s.TestRunsDeleted += n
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

// sweepBlobs is the mark-and-sweep GC: mark the referenced set from live
// attachment rows AND comment attachment refs (add-case-collaboration:
// a comment's blobs are live refs too — missing them here would strand
// comments by reaping their screenshots), list blobs/, delete
// unreferenced blobs older than the grace window — re-checking the
// reference set immediately before each delete (a concurrent ingest that
// put-if-absent-rewrote an old blob and just inserted its ref row keeps
// the blob alive; spec 03 "No live blob deletion").
func sweepBlobs(ctx context.Context, d *db.DB, store storage.Storage, opts GCOptions, s *GCSummary) error {
	mark := map[string]bool{}
	for _, markQ := range []string{
		`SELECT DISTINCT hash FROM attachments WHERE deleted_at IS NULL`,
		`SELECT DISTINCT hash FROM case_comment_attachments`,
	} {
		rows, err := d.Read.QueryContext(ctx, markQ)
		if err != nil {
			return fmt.Errorf("gc: mark scan: %w", err)
		}
		for rows.Next() {
			var h string
			if err := rows.Scan(&h); err != nil {
				rows.Close()
				return err
			}
			mark[h] = true
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
	}

	objs, err := store.List(ctx, "blobs/")
	if err != nil {
		return fmt.Errorf("gc: blob list: %w", err)
	}
	now := opts.Now()
	throttle := time.Duration(0)
	if opts.MaxDeletesPerSec > 0 {
		throttle = time.Second / time.Duration(opts.MaxDeletesPerSec)
	}
	for _, o := range objs {
		hash := strings.TrimPrefix(o.Key, "blobs/")
		s.BlobsScanned++
		if hash == "" || mark[hash] {
			continue
		}
		if o.ModTime.IsZero() || now.Sub(o.ModTime) < time.Duration(opts.GraceDays)*24*time.Hour {
			continue // fresh (or age unknown): inside the grace window
		}
		// Pre-delete re-check: the mark set is stale by design — the
		// reference may have appeared since (concurrent upload).
		var live int
		if err := d.Read.QueryRowContext(ctx, d.Rebind(`
			SELECT (SELECT COUNT(*) FROM attachments WHERE hash = ? AND deleted_at IS NULL)
			     + (SELECT COUNT(*) FROM case_comment_attachments WHERE hash = ?)`), hash, hash).Scan(&live); err != nil {
			s.Errors++
			opts.Log.Warn("gc: recheck failed", "hash", hash, "err", err.Error())
			continue
		}
		if live > 0 {
			continue
		}
		if opts.DryRun {
			if orphaned(ctx, d, hash) {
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
		if orphaned(ctx, d, hash) {
			s.BlobsOrphanDeleted++
		}
		// The blob object is gone: drop its ledger row too (guarded on
		// refcount = 0 — a concurrent put-if-absent re-write that already
		// acquired a new live ref keeps its row; spec 03 quota ledger).
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`DELETE FROM blobs WHERE hash = ? AND refcount = 0`), hash); err != nil {
			s.Errors++
			opts.Log.Warn("gc: ledger row drop failed", "hash", hash, "err", err.Error())
		}
		if opts.Metrics != nil {
			opts.Metrics.GCBlobs.Inc()
		}
		if throttle > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(throttle):
			}
		}
	}
	return nil
}

// orphaned reports whether no referrer of any kind — result attachment
// rows (live or tombstoned) or comment attachment refs — exists for the
// hash: a blob stranded by a crashed ingest.
func orphaned(ctx context.Context, d *db.DB, hash string) bool {
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(`
		SELECT (SELECT COUNT(*) FROM attachments WHERE hash = ?)
		     + (SELECT COUNT(*) FROM case_comment_attachments WHERE hash = ?)`), hash, hash).Scan(&n); err != nil {
		return false
	}
	return n == 0
}

func isMissing(err error) bool {
	return err != nil && (err == storage.ErrNotFound || strings.Contains(err.Error(), storage.ErrNotFound.Error()))
}

func toAny(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}
