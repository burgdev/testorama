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
	"sort"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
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
	place        string // the root the row names (add-cold-storage-tier)
	members      []blobstore.PackMember
}

// loadRunPacks reads a run's packs and their members (the members joined
// to their pack so the ref is one concatenation).
func loadRunPacks(ctx context.Context, d *db.DB, testRunID string) ([]runPack, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT p.id, p.storage_key, p.size, p.created_at, p.last_accessed_at, p.missing_at, p.place, m.hash, m.frame_offset, m.frame_len, m.size, m.encoding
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
		var id, key, place string
		var size, createdAt, lastAccessed, missingAt int64
		var hash sql.NullString
		var off, flen, msize sql.NullInt64
		var enc sql.NullString
		if err := rows.Scan(&id, &key, &size, &createdAt, &lastAccessed, &missingAt, &place, &hash, &off, &flen, &msize, &enc); err != nil {
			return nil, err
		}
		i, ok := byID[id]
		if !ok {
			i = len(packs)
			byID[id] = i
			packs = append(packs, runPack{id: id, key: key, size: size, createdAt: createdAt, lastAccessed: lastAccessed, missingAt: missingAt, place: place})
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
//
// With a cold root (add-cold-storage-tier, design §6.2) a run holding a
// cold pack is listed in both roots; a pack is judged at the root its row
// names, leaves both roots before its row goes, and is flagged only when
// both answer absent.
func sweepPacks(ctx context.Context, d *db.DB, store storage.Storage, view RetentionView, opts GCOptions, s *GCSummary, sweepStart int64) error {
	graceCutoff := opts.Now().Add(-time.Duration(opts.GraceDays) * 24 * time.Hour).UnixMilli()
	pace := newPacer(opts)
	cold, err := s.coldState(ctx, d, store, opts)
	if err != nil {
		return err
	}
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
		packGate := newAccessGate(view.LadderFor(r.projectID).AccessGraceDays, opts.Now().Unix())
		holds, err := loadRunHolds(ctx, d, r.testRunID)
		if err != nil {
			return err
		}
		packs, err := loadRunPacks(ctx, d, r.testRunID)
		if err != nil {
			return err
		}
		prefix := storage.PacksPrefix(r.projectID, r.testRunID)
		listed := map[string]storage.Object{}
		objs, lerr := store.List(ctx, prefix)
		if lerr != nil {
			s.Errors++
			opts.Log.Warn("gc: pack listing failed", "testrun", r.testRunID, "err", lerr.Error())
			objs = nil
		}
		for _, o := range objs {
			listed[o.Key] = o
		}
		coldListed := map[string]storage.Object{}
		byKey := map[string]bool{}
		hasCold := false
		for _, p := range packs {
			byKey[p.key] = true
			hasCold = hasCold || p.place == blobledger.PlaceCold
		}
		if hasCold && cold.ready() {
			found, cerr := cold.root.Store().List(ctx, prefix)
			if cerr != nil {
				cold.fail(opts, s, "pack listing", cerr)
			}
			for _, o := range found {
				coldListed[o.Key] = o
			}
		}
		for _, p := range packs {
			rowCold := p.place == blobledger.PlaceCold
			if rowCold && !cold.ready() {
				if _, inHot := listed[p.key]; !inHot || !cold.stranded() {
					continue // not judged without its root
				}
				// The cold root is unset or unavailable and the object is
				// back in the hot root: the row becomes hot.
				if err := correctPackPlace(ctx, d, opts, s, &p, blobledger.PlaceHot); err != nil {
					return err
				}
				rowCold = false
			}
			// A copy in the root the row does not name.
			if cold.ready() {
				named, other, otherList, otherPlace := store, cold.root.Store(), coldListed, blobledger.PlaceCold
				if rowCold {
					named, other, otherList, otherPlace = other, named, listed, blobledger.PlaceHot
				}
				if obj, ok := otherList[p.key]; ok {
					verdict, removed, err := settleCopy(ctx, cold, opts, s, pace, p.key, named, other, obj)
					if err != nil {
						return err
					}
					if removed {
						delete(otherList, p.key)
					}
					if verdict == copyMisplaced {
						if err := correctPackPlace(ctx, d, opts, s, &p, otherPlace); err != nil {
							return err
						}
						rowCold = otherPlace == blobledger.PlaceCold
					}
				}
			}
			// The holds: any row naming any member keeps the pack.
			held := false
			for _, m := range p.members {
				if holds.holds(storage.PackRef(p.key, m.Hash)) {
					held = true
					break
				}
			}
			if !held && p.createdAt < graceCutoff {
				// The pack's own stamp (0 = never read, which holds
				// nothing): a recently read pack stands one grace, counted
				// (the dry run and the enforcing run alike).
				if !packGate.off && p.lastAccessed >= packGate.cutoff {
					s.AccessHeldPacks++
					s.AccessHeldPackBytes += p.size
					continue
				}
				if opts.DryRun {
					s.PacksDeleted++
					s.BytesFreed += p.size
					continue
				}
				if err := pace.wait(ctx); err != nil {
					return err
				}
				// Both roots, then the rows: a failed delete keeps them.
				if derr := store.Delete(ctx, p.key); derr != nil && !isMissing(derr) {
					s.Errors++
					opts.Log.Warn("gc: pack delete failed (rows kept for the next sweep)", "pack", p.key, "err", derr.Error())
					continue
				}
				if cold.ready() {
					if derr := cold.root.Store().Delete(ctx, p.key); derr != nil && !isMissing(derr) {
						s.Errors++
						s.ColdErrors++
						opts.Log.Warn("gc: cold pack delete failed (rows kept for the next sweep)", "pack", p.key, "err", derr.Error())
						continue
					}
				} else if cold.failed && rowCold {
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
			named, namedList := store, listed
			if rowCold {
				if !cold.ready() {
					continue // a correction above could not make it readable
				}
				named, namedList = cold.root.Store(), coldListed
			}
			_, inListing := namedList[p.key]
			if !inListing && !opts.DryRun {
				// Absent from the listing: one confirming probe, then the flag.
				if err := pace.wait(ctx); err != nil {
					return err
				}
				ok, perr := named.Exists(ctx, p.key)
				corrected := false
				if perr == nil && !ok && cold.ready() {
					// The second root, before the object counts as gone.
					other, otherPlace := cold.root.Store(), blobledger.PlaceCold
					if rowCold {
						other, otherPlace = store, blobledger.PlaceHot
					}
					if ok, perr = other.Exists(ctx, p.key); perr == nil && ok {
						if err := correctPackPlace(ctx, d, opts, s, &p, otherPlace); err != nil {
							return err
						}
						corrected = p.place == otherPlace
					}
				}
				if perr != nil {
					s.Errors++
					opts.Log.Warn("gc: pack probe failed", "pack", p.key, "err", perr.Error())
					continue
				}
				if !ok {
					mayFlag, merr := cold.mayFlag(ctx, d, opts, s)
					if merr != nil {
						return merr
					}
					if !mayFlag {
						continue
					}
					if wrote, ferr := blobstore.FlagPackMissing(ctx, d.Write, d.Rebind, p.key, opts.Now().UnixMilli()); ferr != nil {
						s.Errors++
						opts.Log.Warn("gc: pack flag failed", "pack", p.key, "err", ferr.Error())
					} else if wrote {
						s.PacksFlagged++
						opts.Log.Warn("gc: pack flagged missing (its live packed attachments are missed until it is back or a landing repoints them)", "pack", p.key, "testrun", r.testRunID)
					}
				}
				if !corrected {
					continue
				}
				inListing = true // found in the other root: an older flag goes with the correction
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
		orphans := []struct {
			root   storage.Storage
			listed map[string]storage.Object
		}{{store, listed}}
		if cold.ready() {
			orphans = append(orphans, struct {
				root   storage.Storage
				listed map[string]storage.Object
			}{cold.root.Store(), coldListed})
		}
		for _, side := range orphans {
			for key, o := range side.listed {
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
				if derr := side.root.Delete(ctx, key); derr != nil && !isMissing(derr) {
					s.Errors++
					opts.Log.Warn("gc: orphan pack delete failed", "pack", key, "err", derr.Error())
					continue
				}
				s.PackOrphansDeleted++
			}
		}
	}
	return nil
}

// correctPackPlace records the root a pack's object was found in.
func correctPackPlace(ctx context.Context, d *db.DB, opts GCOptions, s *GCSummary, p *runPack, place string) error {
	if !opts.DryRun {
		if err := setPackPlace(ctx, d, p.id, place, opts.Now().UnixMilli()); err != nil {
			s.Errors++
			opts.Log.Warn("gc: pack place correction failed", "pack", p.key, "err", err.Error())
			return ctx.Err()
		}
		opts.Log.Warn("gc: the pack stands in the other root; the row's place is corrected", "pack", p.key, "place", place)
	}
	p.place = place
	s.ColdPlacesCorrected++
	return nil
}

// sweepRunPrefix is the dying run's sweep (design §8): one listing of
// p/{project}/l/{run}/ and a delete of every object left under it (no blob
// lives there) — the row-less raw objects of today's leak and any pack the
// phases above never saw; the run's pack rows go with their objects. The
// dry run counts and writes nothing.
//
// With a cold root both are listed (add-cold-storage-tier, design §6.2),
// and a pack's row goes only after its object left both.
func sweepRunPrefix(ctx context.Context, d *db.DB, store storage.Storage, projectID, testRunID string, opts GCOptions, s *GCSummary) error {
	prefix := "p/" + projectID + "/l/" + testRunID
	cold, err := s.coldState(ctx, d, store, opts)
	if err != nil {
		return err
	}
	roots := []storage.Storage{store}
	if cold.ready() {
		roots = append(roots, cold.root.Store())
	}
	kept := map[string]bool{} // keys an object may still stand under
	keepAll := cold.failed    // a root that did not answer keeps every row
	for i, root := range roots {
		objs, err := root.List(ctx, prefix)
		if err != nil {
			s.Errors++
			opts.Log.Warn("gc: dying run listing failed", "testrun", testRunID, "err", err.Error())
			if i == 0 {
				return nil
			}
			cold.fail(opts, s, "dying run listing", err)
			keepAll = true
			continue
		}
		if opts.DryRun {
			s.DyingRunObjectsDeleted += int64(len(objs))
			continue
		}
		for _, o := range objs {
			if !strings.HasPrefix(o.Key, prefix+"/") {
				continue
			}
			if derr := root.Delete(ctx, o.Key); derr != nil && !isMissing(derr) {
				s.Errors++
				kept[o.Key] = true
				opts.Log.Warn("gc: dying run object delete failed", "key", o.Key, "err", derr.Error())
				continue
			}
			s.DyingRunObjectsDeleted++
		}
	}
	if opts.DryRun || keepAll {
		return nil
	}
	// The run's pack rows: their objects are gone, and nothing of a dead
	// run holds them. A row whose object a delete left stands: the pack
	// phase takes it later.
	query, args := `DELETE FROM raw_packs WHERE testrun_id = ?`, []any{testRunID}
	if len(kept) > 0 {
		keys := make([]string, 0, len(kept))
		for k := range kept {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		ph, in := inListPlaceholders(keys)
		query, args = query+` AND storage_key NOT IN (`+ph+`)`, append(args, in...)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(query), args...); err != nil {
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
