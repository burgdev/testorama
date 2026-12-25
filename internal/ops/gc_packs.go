package ops

// THE PACKS' RETENTION (openspec add-ingest-batch-packs, design §8): a pack
// is retained by its HOLDS — an upload_files row of any status naming one
// of its members, a live attachments row naming one, a live run-artifacts
// row naming one — never compacted. Every purge keeps its letter at the row
// level and releases only its own rows: a packed file's registry rows die
// in purgeRaw as before, without a per-member object delete, and the
// member's index row dies with them when nothing else names it. The pack
// PHASE of the sweep (after the ladder purge and the blob sweep, under the
// same lock) checks the holds per member, deletes an unheld pack past the
// grace window (object, then rows; a failed delete keeps the rows), lists
// each run's packs/ prefix once (orphans past the grace deleted, an absent
// object flagged after one confirming probe, a stale flag cleared when the
// object is back), and counts everything in the dry run without writing.
// A dying run's prefix is swept in one listing.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// runHolds is one run's rows that hold pack members: every registry row's
// key (a noop shadow holds too: it names its anchor's member), every live
// attachments ref, every live run-artifacts ref.
type runHolds struct {
	registry    map[string]bool
	attachments map[string]bool
	artifacts   map[string]bool
}

func (h *runHolds) holds(ref string) bool {
	return h.registry[ref] || h.attachments[ref] || h.artifacts[ref]
}

// loadRunHolds reads the run's holds in three scans of its own rows.
func loadRunHolds(ctx context.Context, d *db.DB, testRunID string) (*runHolds, error) {
	h := &runHolds{registry: map[string]bool{}, attachments: map[string]bool{}, artifacts: map[string]bool{}}
	scan := func(query string, into map[string]bool) error {
		rows, err := d.Read.QueryContext(ctx, d.Rebind(query), testRunID)
		if err != nil {
			return err
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var ref string
			if err := rows.Scan(&ref); err != nil {
				return err
			}
			into[ref] = true
		}
		return rows.Err()
	}
	if err := scan(`SELECT storage_key FROM upload_files WHERE testrun_id = ?`, h.registry); err != nil {
		return nil, fmt.Errorf("gc: pack holds (registry): %w", err)
	}
	if err := scan(`SELECT ref FROM attachments WHERE testrun_id = ? AND deleted_at IS NULL`, h.attachments); err != nil {
		return nil, fmt.Errorf("gc: pack holds (attachments): %w", err)
	}
	if err := scan(`SELECT ref FROM run_artifacts WHERE testrun_id = ? AND deleted_at IS NULL AND hash != ''`, h.artifacts); err != nil {
		return nil, fmt.Errorf("gc: pack holds (run artifacts): %w", err)
	}
	return h, nil
}

// runPack is one pack row of a run with its members.
type runPack struct {
	id           string
	key          string
	size         int64
	createdAt    int64
	lastAccessed int64
	missingAt    int64
	members      []blobstore.PackMember
}

// loadRunPacks reads a run's packs and their members (the members joined
// to their pack so the ref is one concatenation).
func loadRunPacks(ctx context.Context, d *db.DB, testRunID string) ([]runPack, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT p.id, p.storage_key, p.size, p.created_at, p.last_accessed_at, p.missing_at, m.hash, m.frame_offset, m.frame_len, m.size, m.encoding
		FROM raw_packs p LEFT JOIN raw_pack_members m ON m.pack_id = p.id
		WHERE p.testrun_id = ?
		ORDER BY p.created_at, p.id, m.hash`), testRunID)
	if err != nil {
		return nil, fmt.Errorf("gc: pack scan: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var packs []runPack
	byID := map[string]int{}
	for rows.Next() {
		var id, key string
		var size, createdAt, lastAccessed, missingAt int64
		var hash sql.NullString
		var off, flen, msize sql.NullInt64
		var enc sql.NullString
		if err := rows.Scan(&id, &key, &size, &createdAt, &lastAccessed, &missingAt, &hash, &off, &flen, &msize, &enc); err != nil {
			return nil, err
		}
		i, ok := byID[id]
		if !ok {
			i = len(packs)
			byID[id] = i
			packs = append(packs, runPack{id: id, key: key, size: size, createdAt: createdAt, lastAccessed: lastAccessed, missingAt: missingAt})
		}
		if hash.Valid {
			packs[i].members = append(packs[i].members, blobstore.PackMember{PackID: id, StorageKey: key, Hash: hash.String,
				FrameOffset: off.Int64, FrameLen: flen.Int64, Size: msize.Int64, Encoding: enc.String, MissingAt: missingAt})
		}
	}
	return packs, rows.Err()
}

// releaseUnheldMembers deletes the member index rows of the run that
// nothing names any more — no registry row of any status, no live
// attachments row, no live run-artifacts row — and reports how many died.
// A purged file's rows took their member with them; a content-deduped
// twin's noop row keeps the member (its ref names it) until the twin's
// row dies too. The run's packs are read FIRST and a run that holds no
// pack row returns before the three hold tables are scanned (the code
// review's Q4: every pre-pack run paid three scans per sweep for
// nothing). Chunks of 500 hashes per statement (the bounded IN-list
// law). The dry run counts and writes nothing.
func releaseUnheldMembers(ctx context.Context, d *db.DB, runID string, dryRun bool) (int64, error) {
	packs, err := loadRunPacks(ctx, d, runID)
	if err != nil {
		return 0, err
	}
	if len(packs) == 0 {
		return 0, nil
	}
	holds, err := loadRunHolds(ctx, d, runID)
	if err != nil {
		return 0, err
	}
	var released int64
	for _, p := range packs {
		var gone []string
		for _, m := range p.members {
			if !holds.holds(storage.PackRef(p.key, m.Hash)) {
				gone = append(gone, m.Hash)
			}
		}
		for start := 0; start < len(gone); start += 500 {
			end := start + 500
			if end > len(gone) {
				end = len(gone)
			}
			if dryRun {
				released += int64(end - start)
				continue
			}
			ph := make([]string, 0, end-start)
			args := []any{p.id}
			for _, h := range gone[start:end] {
				ph = append(ph, "?")
				args = append(args, h)
			}
			res, derr := d.Write.ExecContext(ctx, d.Rebind(
				`DELETE FROM raw_pack_members WHERE pack_id = ? AND hash IN (`+strings.Join(ph, ",")+`)`), args...)
			if derr != nil {
				return released, fmt.Errorf("gc: release members of %s: %w", p.key, derr)
			}
			n, _ := res.RowsAffected()
			released += n
		}
	}
	return released, nil
}

// pacer spaces storage deletes and probes at the sweep's throttle.
type pacer struct{ every time.Duration }

func newPacer(opts GCOptions) pacer {
	if opts.MaxDeletesPerSec > 0 {
		return pacer{every: time.Second / time.Duration(opts.MaxDeletesPerSec)}
	}
	return pacer{}
}

func (p pacer) wait(ctx context.Context) error {
	if p.every <= 0 {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(p.every):
		return nil
	}
}

// packRuns is one run that holds pack rows.
type packRun struct {
	testRunID string
	projectID string
}

// packRuns lists every run that holds a pack row, with its project (the
// listing's key needs it).
func packRuns(ctx context.Context, d *db.DB) ([]packRun, error) {
	rows, err := d.Read.QueryContext(ctx, `SELECT DISTINCT testrun_id, project_id FROM raw_packs ORDER BY testrun_id`)
	if err != nil {
		return nil, fmt.Errorf("gc: pack runs scan: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var runs []packRun
	for rows.Next() {
		var r packRun
		if err := rows.Scan(&r.testRunID, &r.projectID); err != nil {
			return nil, err
		}
		runs = append(runs, r)
	}
	return runs, rows.Err()
}

// sweepPacks is the pack phase of the sweep: the holds per member over
// every run that holds a pack row (an unheld pack past the grace window
// goes — object, then rows; a failed delete keeps the rows), then ONE
// listing of each run's packs/ prefix: an object with no row past the
// grace window is an orphan and is deleted; a row whose object the
// listing does not carry is flagged after one confirming Exists; a flag
// older than the sweep is cleared when the object is back. The dry run
// counts and writes nothing. A healthy instance spends one listing per
// run and no probe.
func sweepPacks(ctx context.Context, d *db.DB, store storage.Storage, view RetentionView, opts GCOptions, s *GCSummary, sweepStart int64) error {
	graceCutoff := opts.Now().Add(-time.Duration(opts.GraceDays) * 24 * time.Hour).UnixMilli()
	pace := newPacer(opts)
	runs, err := packRuns(ctx, d)
	if err != nil {
		return err
	}
	for _, r := range runs {
		// The pack phase's own access condition (add-access-aware-retention,
		// design §3.3): an unheld pack's last read newer than the RUN'S
		// PROJECT grace stands one grace (R7: it bounds the byte
		// reclamation of the lanes that release without the grace — the
		// quota tiers, the delete-intent lane; in the TTL flow the pack's
		// reference is held by the same grace, so the object never reaches
		// here while recently read).
		packGate := newAccessGate(view.LadderFor(r.projectID).AccessGraceDays, opts.Now().Unix(), d.Dialect)
		holds, err := loadRunHolds(ctx, d, r.testRunID)
		if err != nil {
			return err
		}
		packs, err := loadRunPacks(ctx, d, r.testRunID)
		if err != nil {
			return err
		}
		listed := map[string]storage.Object{}
		objs, lerr := store.List(ctx, storage.PacksPrefix(r.projectID, r.testRunID))
		if lerr != nil {
			s.Errors++
			opts.Log.Warn("gc: pack listing failed", "testrun", r.testRunID, "err", lerr.Error())
			objs = nil
		}
		for _, o := range objs {
			listed[o.Key] = o
		}
		byKey := map[string]bool{}
		for _, p := range packs {
			byKey[p.key] = true
		}
		for _, p := range packs {
			// The holds: any row naming any member keeps the pack.
			held := false
			for _, m := range p.members {
				if holds.holds(storage.PackRef(p.key, m.Hash)) {
					held = true
					break
				}
			}
			_, inListing := listed[p.key]
			if !held && p.createdAt < graceCutoff {
				// The pack's own stamp (0 = never read, read as its own
				// write): a recently read pack stands one grace, counted
				// (the dry run and the enforcing run alike).
				if !packGate.off {
					eff := p.lastAccessed
					if v := p.createdAt / 1000; v > eff {
						eff = v
					}
					if eff >= packGate.cutoff {
						s.AccessHeldPacks++
						s.AccessHeldPackBytes += p.size
						continue
					}
				}
				if opts.DryRun {
					s.PacksDeleted++
					s.BytesFreed += p.size
					continue
				}
				if err := pace.wait(ctx); err != nil {
					return err
				}
				if derr := store.Delete(ctx, p.key); derr != nil && !isMissing(derr) {
					s.Errors++
					opts.Log.Warn("gc: pack delete failed (rows kept for the next sweep)", "pack", p.key, "err", derr.Error())
					continue
				}
				// The object is gone; the rows follow (the members cascade).
				if _, derr := d.Write.ExecContext(ctx, d.Rebind(`DELETE FROM raw_packs WHERE id = ?`), p.id); derr != nil {
					s.Errors++
					opts.Log.Warn("gc: pack row delete failed", "pack", p.key, "err", derr.Error())
					continue
				}
				s.PacksDeleted++
				s.BytesFreed += p.size
				continue
			}
			if !inListing && !opts.DryRun {
				// Absent from the listing: one confirming probe, then the flag.
				if err := pace.wait(ctx); err != nil {
					return err
				}
				ok, perr := store.Exists(ctx, p.key)
				if perr != nil {
					s.Errors++
					opts.Log.Warn("gc: pack probe failed", "pack", p.key, "err", perr.Error())
					continue
				}
				if !ok {
					if wrote, ferr := blobstore.FlagPackMissing(ctx, d.Write, d.Rebind, p.key, opts.Now().UnixMilli()); ferr != nil {
						s.Errors++
						opts.Log.Warn("gc: pack flag failed", "pack", p.key, "err", ferr.Error())
					} else if wrote {
						s.PacksFlagged++
						opts.Log.Warn("gc: pack flagged missing (its live packed attachments are missed until it is back or a landing repoints them)", "pack", p.key, "testrun", r.testRunID)
					}
				}
				continue
			}
			if inListing && p.missingAt > 0 && p.missingAt < sweepStart {
				// Back in the listing: a flag older than the sweep is cleared.
				if opts.DryRun {
					s.PackFlagsCleared++
					continue
				}
				if _, uerr := d.Write.ExecContext(ctx, d.Rebind(`UPDATE raw_packs SET missing_at = 0 WHERE storage_key = ? AND missing_at = ?`), p.key, p.missingAt); uerr != nil {
					s.Errors++
					opts.Log.Warn("gc: pack flag clear failed", "pack", p.key, "err", uerr.Error())
					continue
				}
				s.PackFlagsCleared++
			}
		}
		if opts.DryRun && lerr != nil {
			continue
		}
		// Orphans: an object under the prefix with no row, past the grace
		// window (a write whose rows are still in flight stays).
		for key, o := range listed {
			if byKey[key] || o.ModTime.After(opts.Now()) || o.ModTime.UnixMilli() >= graceCutoff {
				continue
			}
			if opts.DryRun {
				s.PackOrphansDeleted++
				continue
			}
			if err := pace.wait(ctx); err != nil {
				return err
			}
			if derr := store.Delete(ctx, key); derr != nil && !isMissing(derr) {
				s.Errors++
				opts.Log.Warn("gc: orphan pack delete failed", "pack", key, "err", derr.Error())
				continue
			}
			s.PackOrphansDeleted++
		}
	}
	return nil
}

// sweepRunPrefix is the dying run's sweep (design §8): one listing of
// p/{project}/l/{run}/ and a delete of every object left under it (no blob
// lives there) — the row-less raw objects of today's leak and any pack the
// phases above never saw; the run's pack rows go with their objects. The
// dry run counts and writes nothing.
func sweepRunPrefix(ctx context.Context, d *db.DB, store storage.Storage, projectID, testRunID string, opts GCOptions, s *GCSummary) error {
	prefix := "p/" + projectID + "/l/" + testRunID
	objs, err := store.List(ctx, prefix)
	if err != nil {
		s.Errors++
		opts.Log.Warn("gc: dying run listing failed", "testrun", testRunID, "err", err.Error())
		return nil
	}
	if opts.DryRun {
		s.DyingRunObjectsDeleted += int64(len(objs))
		return nil
	}
	for _, o := range objs {
		if !strings.HasPrefix(o.Key, prefix+"/") {
			continue
		}
		if derr := store.Delete(ctx, o.Key); derr != nil && !isMissing(derr) {
			s.Errors++
			opts.Log.Warn("gc: dying run object delete failed", "key", o.Key, "err", derr.Error())
			continue
		}
		s.DyingRunObjectsDeleted++
	}
	// The run's pack rows: their objects are gone, and nothing of a dead
	// run holds them.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`DELETE FROM raw_packs WHERE testrun_id = ?`), testRunID); err != nil {
		s.Errors++
		opts.Log.Warn("gc: dying run pack rows delete failed", "testrun", testRunID, "err", err.Error())
	}
	return nil
}

// PackHeld reports whether a live attachments or run-artifacts row names a
// member of the pack (the manual delete's keep rule: attachment bytes
// inside a pack are never deleted with a run while a live row names them).
func PackHeld(ctx context.Context, d *db.DB, packKey string) (bool, error) {
	members, err := blobstore.PackMembersByKey(ctx, d.Read, d.Rebind, packKey)
	if err != nil {
		return false, err
	}
	for _, m := range members {
		var one int
		err := d.Read.QueryRowContext(ctx, d.Rebind(`SELECT 1 FROM attachments WHERE ref = ? AND deleted_at IS NULL LIMIT 1`),
			storage.PackRef(packKey, m.Hash)).Scan(&one)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
		err = d.Read.QueryRowContext(ctx, d.Rebind(`SELECT 1 FROM run_artifacts WHERE ref = ? AND deleted_at IS NULL LIMIT 1`),
			storage.PackRef(packKey, m.Hash)).Scan(&one)
		if err == nil {
			return true, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return false, err
		}
	}
	return false, nil
}
