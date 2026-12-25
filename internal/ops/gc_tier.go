package ops

// THE COLD TIER IN THE SWEEP (openspec add-cold-storage-tier, design §3,
// §4, §6): what one sweep knows of the cold root, and the tier pass that
// moves unread objects there.
//
// THE MOVE is probe, copy, verify, RECORD, delete (C14): the record comes
// before the hot delete, so a stop at any point leaves at most a duplicate. THE
// INVARIANT of every delete here and in the object sweeps: a copy is
// deleted only while the other root's copy is known to stand (or the
// object itself is due for deletion).
//
// The pass runs in the gc job alone, after the ladder purge and before the
// object sweeps, one object at a time, least recently used first, for at
// most an hour (C21).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// tierPassBudget bounds one sweep's moves (design §6.1 C21): checked
// before each object; the one in flight finishes.
const tierPassBudget = time.Hour

// The move's steps, as tierStepDone names them.
const (
	stepCopy   = "copy"
	stepVerify = "verify"
	stepRecord = "record"
	stepDelete = "delete"
)

// tierStepDone is a test seam run after each step of a move; an error from
// it stops the sweep there, as a killed process would. Never set outside
// tests.
var tierStepDone func(step, key string) error

func stepDone(step, key string) error {
	if tierStepDone == nil {
		return nil
	}
	return tierStepDone(step, key)
}

// coldSweep is what one sweep knows of the cold root. It is one of four:
//
//   - off: no cold root is configured;
//   - unavailable: a row says cold and the marker is absent, or the probe
//     found the two roots to be one store (C5). Nothing is moved, nothing
//     flagged, no leftover removed; a cold row whose object is in the hot
//     listing becomes hot;
//   - failed: the cold root did not answer. Every cold decision is skipped
//     and no cold row is touched;
//   - ready.
//
// frozen (the probe could not be written) stops the moves and the leftover
// deletes of a ready root, not the deletions that are due.
type coldSweep struct {
	root        *storage.Cold
	marked      bool
	unavailable bool
	failed      bool
	frozen      bool

	anyCold *bool // the lazy answer of holdsCold
}

// ready reports whether the cold root takes part in this sweep.
func (c *coldSweep) ready() bool { return c.root != nil && !c.unavailable && !c.failed }

// stranded reports a cold row that cannot be judged in the cold root
// although its hot copy can turn it hot: no root, or an unavailable one.
func (c *coldSweep) stranded() bool { return !c.failed && (c.root == nil || c.unavailable) }

// holdsCold reports whether any row says cold, asked at most once and only
// where a verdict depends on it: a healthy sweep without a cold root never
// asks.
func (c *coldSweep) holdsCold(ctx context.Context, d *db.DB) (bool, error) {
	if c.anyCold == nil {
		any, err := blobledger.AnyCold(ctx, d.Read)
		if err != nil {
			return false, fmt.Errorf("gc: cold row read: %w", err)
		}
		c.anyCold = &any
	}
	return *c.anyCold, nil
}

// mayFlag reports whether "absent from every root asked" is evidence for a
// hot row (design §6.2: the flag only when both roots answer absent and the
// cold root is not UNAVAILABLE). The marker is read again here, one request
// on a miss only (design §2.3): the tier pass may have run for an hour since
// the sweep began, and a disk unmounted meanwhile answers absent for every
// key.
func (c *coldSweep) mayFlag(ctx context.Context, d *db.DB, opts GCOptions, s *GCSummary) (bool, error) {
	if c.failed || c.unavailable {
		return false, nil
	}
	if c.root == nil {
		any, err := c.holdsCold(ctx, d)
		return !any, err
	}
	marked, err := c.root.HasMarker(ctx)
	if err != nil {
		c.fail(opts, s, "marker", err)
		return false, ctx.Err()
	}
	if marked {
		return true, nil
	}
	any, err := blobledger.AnyCold(ctx, d.Read) // read fresh: this sweep may have moved the first object
	if err != nil {
		return false, fmt.Errorf("gc: cold row read: %w", err)
	}
	if any {
		c.unavailable = true
		opts.Log.Error("gc: the cold root went away during the sweep: rows say cold and its marker is absent; nothing more is flagged",
			"marker", storage.ColdMarkerKey)
	}
	return !any, nil
}

// fail records the cold root's first failed answer of a sweep: one error,
// and every cold decision behind it is skipped.
func (c *coldSweep) fail(opts GCOptions, s *GCSummary, what string, err error) {
	if c.failed {
		return
	}
	c.failed = true
	s.ColdErrors++
	opts.Log.Error("gc: the cold root did not answer; this sweep skips every cold decision", "op", what, "err", err.Error())
}

// openColdSweep reads the cold root's state at the start of a sweep: the
// marker, and — in a sweep that is not a dry run and asks for it — the
// probe that the two roots are two stores (design §2.1, §2.3).
func openColdSweep(ctx context.Context, d *db.DB, store storage.Storage, opts GCOptions, s *GCSummary) (*coldSweep, error) {
	c := &coldSweep{root: storage.ColdOf(store)}
	if c.root == nil {
		return c, nil
	}
	marked, err := c.root.HasMarker(ctx)
	if err != nil {
		c.fail(opts, s, "marker", err)
		return c, nil
	}
	c.marked = marked
	if !marked {
		any, err := c.holdsCold(ctx, d)
		if err != nil {
			return nil, err
		}
		if any {
			c.unavailable = true
			opts.Log.Error("gc: the cold root is unavailable: rows say cold and its marker is absent (an unmounted disk or a wrong bucket); nothing moves and nothing is flagged",
				"marker", storage.ColdMarkerKey)
			return c, nil
		}
	}
	if opts.DryRun {
		return c, nil
	}
	same, err := c.root.Probe(ctx, store)
	switch {
	case err != nil:
		c.frozen = true
		s.ColdErrors++
		opts.Log.Error("gc: the cold root's probe failed: this sweep moves nothing and removes no leftover copy", "err", err.Error())
	case same:
		c.unavailable = true
		opts.Log.Error("gc: the cold root and the hot root are one store under two names: this sweep moves nothing and removes no leftover copy (fix storage.cold_url / TESTORAMA_STORAGE_COLD)")
	}
	return c, nil
}

// coldState is the run's cold state, opened at its first use.
func (s *GCSummary) coldState(ctx context.Context, d *db.DB, store storage.Storage, opts GCOptions) (*coldSweep, error) {
	if s.cold == nil {
		c, err := openColdSweep(ctx, d, store, opts, s)
		if err != nil {
			return nil, err
		}
		s.cold = c
	}
	return s.cold, nil
}

// coldRunGuard keeps a run holding a cold pack out of the run purge and
// its guard projection while the cold root cannot be swept: the pack's row
// is the only record of the object. Empty when the root takes part.
func (s *GCSummary) coldRunGuard() string {
	if s.cold == nil || s.cold.ready() {
		return ""
	}
	return ` AND NOT EXISTS (SELECT 1 FROM raw_packs cp WHERE cp.testrun_id = testruns.id AND cp.place = 'cold')`
}

// tierCandidate is one object the pass may move.
type tierCandidate struct {
	key    string
	bytes  int64 // the row's stored size
	access int64 // the newest of read, write and change of place, unix ms
	// a blob
	org, hash string
	// a pack
	packID, packSum string
}

func (t tierCandidate) isPack() bool { return t.packID != "" }

// moveOutcome is what one move did to the pass.
type moveOutcome int

const (
	moveDone     moveOutcome = iota // moved
	moveKept                        // left hot; the pass goes on
	moveColdDown                    // the cold root failed: the pass's moves end
)

// tierPass moves the objects nobody read for cold_after_days from the hot
// root to the cold one (design §3.2, §4). It reads candidates from the
// rows and lists nothing. The dry run reports every candidate as moved and
// writes nothing to either root or to the ledger; it judges rows as they
// stand, so it also counts what this sweep's purge would release.
func tierPass(ctx context.Context, d *db.DB, store storage.Storage, view RetentionView, opts GCOptions, s *GCSummary, cold *coldSweep) error {
	if view.ColdAfterDays <= 0 || !cold.ready() || cold.frozen || !cold.root.Movable() {
		return nil
	}
	start := opts.Now()
	before := daysBefore(start.UnixMilli(), view.ColdAfterDays)
	cands, err := tierCandidates(ctx, d, before)
	if err != nil {
		return err
	}
	pace := newPacer(opts)
	for i, c := range cands {
		if opts.DryRun {
			countMoved(s, c)
			continue
		}
		if opts.Now().Sub(start) >= tierPassBudget {
			s.ColdPending += int64(len(cands) - i)
			opts.Log.Info("gc: the tier pass reached its hour; the rest moves at the next sweep", "pending", len(cands)-i)
			return nil
		}
		if !cold.marked {
			if err := cold.root.WriteMarker(ctx); err != nil {
				s.ColdErrors++
				s.ColdPending += int64(len(cands) - i)
				opts.Log.Error("gc: the cold root's marker could not be written; nothing moves", "err", err.Error())
				return nil
			}
			cold.marked = true
		}
		out, err := moveObject(ctx, d, store, cold.root, c, before, pace, opts, s)
		if err != nil {
			return err
		}
		switch out {
		case moveDone:
			countMoved(s, c)
		case moveColdDown:
			s.ColdPending += int64(len(cands) - i)
			return nil
		}
	}
	return nil
}

func countMoved(s *GCSummary, c tierCandidate) {
	if c.isPack() {
		s.ColdMovedPacks++
		s.ColdMovedPackBytes += c.bytes
		return
	}
	s.ColdMovedBlobs++
	s.ColdMovedBlobBytes += c.bytes
}

// tierCandidates reads the objects that meet design §3.2 at the cutoff
// (unix ms), least recently used first, blobs and packs in one order. The
// newest of three times is older than the cutoff exactly when each of them
// is; the read stamp is in seconds.
func tierCandidates(ctx context.Context, d *db.DB, before int64) ([]tierCandidate, error) {
	var out []tierCandidate
	// Blobs: hot, unflagged, a blob row, referenced, unread, and no space's
	// icon (C10: the icon route is not one of the stamping call sites).
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT b.org_id, b.hash, b.size, b.compressed_size, b.last_accessed_at, b.stored_at, b.placed_at
		FROM blobs b
		WHERE b.place = 'hot' AND b.missing_at = 0 AND b.stored_as = 'blob' AND b.refcount > 0
			AND b.last_accessed_at < ? AND b.stored_at < ? AND b.placed_at < ?
			AND NOT EXISTS (SELECT 1 FROM spaces sp WHERE sp.org_id = b.org_id AND sp.icon_hash = b.hash)`),
		before/1000, before, before)
	if err != nil {
		return nil, fmt.Errorf("gc: tier blob scan: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var c tierCandidate
		var size, compressed, read, written, placed int64
		if err := rows.Scan(&c.org, &c.hash, &size, &compressed, &read, &written, &placed); err != nil {
			return nil, fmt.Errorf("gc: tier blob scan: %w", err)
		}
		c.key = storage.BlobKey(c.org, c.hash)
		c.bytes = compressed
		if c.bytes == 0 {
			c.bytes = size
		}
		c.access = max(read*1000, written, placed)
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gc: tier blob scan: %w", err)
	}
	packs, err := tierPackCandidates(ctx, d, before)
	if err != nil {
		return nil, err
	}
	out = append(out, packs...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].access != out[j].access {
			return out[i].access < out[j].access
		}
		return out[i].key < out[j].key
	})
	return out, nil
}

// tierPackCandidates is tierCandidates' pack half: hot, unflagged, unread,
// its run not live, and held by a row (an unheld pack is the delete
// phase's, never moved first). A pinned run's pack moves like any other
// (C12).
func tierPackCandidates(ctx context.Context, d *db.DB, before int64) ([]tierCandidate, error) {
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT p.id, p.storage_key, p.sha256, p.size, p.testrun_id, p.last_accessed_at, p.created_at, p.placed_at
		FROM raw_packs p
		WHERE p.place = 'hot' AND p.missing_at = 0
			AND p.last_accessed_at < ? AND p.created_at < ? AND p.placed_at < ?
			AND NOT EXISTS (SELECT 1 FROM testruns lt WHERE lt.id = p.testrun_id AND lt.lifecycle = 'live')
		ORDER BY p.testrun_id, p.id`),
		before/1000, before, before)
	if err != nil {
		return nil, fmt.Errorf("gc: tier pack scan: %w", err)
	}
	defer func() { _ = rows.Close() }()
	type row struct {
		c   tierCandidate
		run string
	}
	var found []row
	for rows.Next() {
		var r row
		var read, written, placed int64
		if err := rows.Scan(&r.c.packID, &r.c.key, &r.c.packSum, &r.c.bytes, &r.run, &read, &written, &placed); err != nil {
			return nil, fmt.Errorf("gc: tier pack scan: %w", err)
		}
		r.c.access = max(read*1000, written, placed)
		found = append(found, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gc: tier pack scan: %w", err)
	}
	var out []tierCandidate
	var holds *runHolds
	holdsRun := ""
	for _, r := range found {
		if holds == nil || r.run != holdsRun {
			if holds, err = loadRunHolds(ctx, d, r.run); err != nil {
				return nil, err
			}
			holdsRun = r.run
		}
		members, err := blobstore.PackMembersByKey(ctx, d.Read, d.Rebind, r.c.key)
		if err != nil {
			return nil, fmt.Errorf("gc: tier pack members: %w", err)
		}
		for _, m := range members {
			if holds.holds(storage.PackRef(r.c.key, m.Hash)) {
				out = append(out, r.c)
				break
			}
		}
	}
	return out, nil
}

// sourceReader records the hot stream's own failure, so a failed copy is
// put on the root that failed.
type sourceReader struct {
	r   io.Reader
	err error
}

func (s *sourceReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		s.err = err
	}
	return n, err
}

// moveObject moves one object (design §4). An error is the sweep's (a
// cancelled context, the test seam); everything the roots or the ledger
// answer is counted and logged.
func moveObject(ctx context.Context, d *db.DB, store storage.Storage, cold *storage.Cold, c tierCandidate,
	before int64, pace pacer, opts GCOptions, s *GCSummary) (moveOutcome, error) {
	fail := func(what string, err error) {
		s.ColdErrors++
		opts.Log.Warn("gc: tier move step failed", "key", c.key, "step", what, "err", err.Error())
	}
	coldDown := func(what string, err error) (moveOutcome, error) {
		s.ColdErrors++
		opts.Log.Error("gc: the cold root failed: no more moves in this sweep", "key", c.key, "step", what, "err", err.Error())
		return moveColdDown, ctx.Err()
	}
	// dropCopy removes the cold copy THIS pass wrote; the hot copy stands. A
	// copy that stood before is never dropped: it may be the only good one.
	wroteCopy := false
	dropCopy := func() {
		if !wroteCopy {
			return
		}
		if err := cold.Store().Delete(ctx, c.key); err != nil {
			s.ColdErrors++
			opts.Log.Warn("gc: tier: the unused cold copy could not be deleted (a later sweep takes it)", "key", c.key, "err", err.Error())
		}
	}

	// THE ORDER (design §4): PROBE the cold root, then RECORD, and only after
	// the record DELETE the hot copy. A cold copy a stopped pass left behind
	// that reads back whole is recorded as it stands, never written over (the
	// hot copy may have rotted since); an absent or rotten one is copied and
	// verified first. So the hot copy goes only beside a cold copy that was
	// read whole.
	rc, err := storage.GetStored(ctx, store, c.key)
	if errors.Is(err, storage.ErrNotFound) {
		// An ABSENT hot copy may leave the cold copy as the only one (a
		// restored database, a lost commit): delete nothing, leave the row
		// to the object sweeps.
		return moveKept, nil
	}
	if err != nil {
		fail("hot read", err)
		return moveKept, ctx.Err()
	}
	standing, err := coldCopyWhole(ctx, cold.Store(), c)
	if err != nil {
		_ = rc.Close()
		// One unreadable copy is not a failed root: the object stays hot.
		if marked, merr := cold.HasMarker(ctx); merr == nil && marked {
			fail("probe", err)
			return moveKept, ctx.Err()
		}
		return coldDown("probe", err)
	}
	// The marker still stands: a disk unmounted since the sweep began takes
	// the copy into the empty mount point, and it reads back there. Asked
	// between the copy and its read-back, so a disk that went and came back
	// around the copy fails the read-back.
	markerStands := func() error {
		marked, err := cold.HasMarker(ctx)
		if err == nil && !marked {
			err = errors.New("the marker is absent (the cold root went away during the pass)")
		}
		return err
	}
	if standing {
		_ = rc.Close()
		if err := markerStands(); err != nil {
			return coldDown("marker", err)
		}
	} else {
		// 1. COPY the stored bytes unchanged, streamed.
		sum := sha256.New()
		src := &sourceReader{r: io.TeeReader(rc, sum)}
		wroteCopy = true
		_, err = storage.StoredOr(cold.Store()).PutStored(ctx, c.key, src)
		_ = rc.Close()
		if src.err != nil {
			fail("hot read", src.err)
			return moveKept, ctx.Err()
		}
		if err != nil {
			return coldDown("copy", err)
		}
		if err := stepDone(stepCopy, c.key); err != nil {
			return moveKept, err
		}

		if err := markerStands(); err != nil {
			dropCopy()
			return coldDown("marker", err)
		}

		// 2. VERIFY by reading the cold copy back (C15).
		if c.isPack() {
			if hex.EncodeToString(sum.Sum(nil)) != c.packSum {
				dropCopy()
				return moveKept, flagBadPack(ctx, d, c, opts, s)
			}
			got, err := hashOfRead(storage.GetStored(ctx, cold.Store(), c.key))
			if err != nil {
				dropCopy()
				return coldDown("read-back", err)
			}
			if got != c.packSum {
				dropCopy()
				fail("read-back", errors.New("the cold copy does not hash to the pack"))
				return moveKept, nil
			}
		} else {
			got, err := hashOfRead(cold.Store().Get(ctx, c.key))
			if err != nil && !errors.Is(err, storage.ErrCorrupt) {
				dropCopy()
				return coldDown("read-back", err)
			}
			if got != c.hash {
				dropCopy()
				// Which copy is bad: the hot one, read and decoded, decides.
				hot, herr := hashOfRead(storage.HotOf(store).Get(ctx, c.key))
				if errors.Is(herr, storage.ErrCorrupt) || (herr == nil && hot != c.hash) {
					return moveKept, flagBadBlob(ctx, d, c, opts, s)
				}
				fail("read-back", errors.New("the cold copy does not hash to the key"))
				return moveKept, nil
			}
		}
	}
	if err := stepDone(stepVerify, c.key); err != nil {
		return moveKept, err
	}

	// 3. RECORD, guarded on the condition as it stands in the row.
	wrote, err := recordMove(ctx, d, c, before, opts.Now().UnixMilli())
	if err != nil {
		// Whether it landed is unknown: both copies stay, the sweep sorts
		// them out.
		fail("record", err)
		return moveKept, ctx.Err()
	}
	if !wrote {
		// Read, landed or died meanwhile.
		dropCopy()
		return moveKept, nil
	}
	if err := stepDone(stepRecord, c.key); err != nil {
		return moveKept, err
	}

	// 4. DELETE the hot copy.
	if err := pace.wait(ctx); err != nil {
		return moveKept, err
	}
	if err := store.Delete(ctx, c.key); err != nil && !isMissing(err) {
		fail("hot delete", err) // the row says cold: the sweep removes the leftover
		return moveDone, ctx.Err()
	}
	return moveDone, stepDone(stepDelete, c.key)
}

// coldCopyWhole reads the cold root's copy of c, if it has one: true only
// when it hashes to the object. An absent and a rotten copy answer false; an
// error is the cold root's own.
func coldCopyWhole(ctx context.Context, cold storage.Storage, c tierCandidate) (bool, error) {
	open, want := cold.Get, c.hash
	if c.isPack() {
		open, want = func(ctx context.Context, key string) (io.ReadCloser, error) {
			return storage.GetStored(ctx, cold, key)
		}, c.packSum
	}
	got, err := hashOfRead(open(ctx, c.key))
	if errors.Is(err, storage.ErrNotFound) || errors.Is(err, storage.ErrCorrupt) {
		return false, nil
	}
	return got == want, err
}

// hashOfRead reads an opened object to its end and answers the sha256.
func hashOfRead(rc io.ReadCloser, err error) (string, error) {
	if err != nil {
		return "", err
	}
	defer func() { _ = rc.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, rc); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func recordMove(ctx context.Context, d *db.DB, c tierCandidate, before, now int64) (bool, error) {
	if !c.isPack() {
		return blobledger.MoveToCold(ctx, d.Write, d.Rebind, c.org, c.hash, before/1000, before, now)
	}
	res, err := d.Write.ExecContext(ctx, d.Rebind(`
		UPDATE raw_packs SET place = 'cold', placed_at = ?
		WHERE id = ? AND place = 'hot' AND missing_at = 0
			AND last_accessed_at < ? AND created_at < ? AND placed_at < ?`),
		now, c.packID, before/1000, before, before)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// flagBadBlob flags a row whose hot copy does not hash to its key: the
// standing law's verdict, as a read would give it.
func flagBadBlob(ctx context.Context, d *db.DB, c tierCandidate, opts GCOptions, s *GCSummary) error {
	s.ColdErrors++
	wrote, err := blobledger.FlagMissing(ctx, d.Write, d.Rebind, c.org, c.hash, opts.Now().UnixMilli())
	if err != nil {
		opts.Log.Warn("gc: tier: flag failed", "org", c.org, "hash", c.hash, "err", err.Error())
		return ctx.Err()
	}
	if wrote {
		s.BlobsMissingFlagged++
		opts.Log.Warn("gc: tier: the hot copy does not hash to its key (flagged missing, not moved)", "org", c.org, "hash", c.hash)
	}
	return nil
}

// flagBadPack is flagBadBlob for a pack.
func flagBadPack(ctx context.Context, d *db.DB, c tierCandidate, opts GCOptions, s *GCSummary) error {
	s.ColdErrors++
	wrote, err := blobstore.FlagPackMissing(ctx, d.Write, d.Rebind, c.key, opts.Now().UnixMilli())
	if err != nil {
		opts.Log.Warn("gc: tier: pack flag failed", "pack", c.key, "err", err.Error())
		return ctx.Err()
	}
	if wrote {
		s.PacksFlagged++
		opts.Log.Warn("gc: tier: the hot pack does not hash to its row (flagged missing, not moved)", "pack", c.key)
	}
	return nil
}

// setPackPlace corrects a pack row's place to where its object was found.
func setPackPlace(ctx context.Context, d *db.DB, packID, place string, now int64) error {
	_, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE raw_packs SET place = ?, placed_at = ? WHERE id = ? AND place <> ?`), place, now, packID, place)
	return err
}

// olderThan reports a listed object old enough to be a leftover: its age
// known and past the grace window, which protects an upload whose landing
// is not committed yet.
func olderThan(o storage.Object, now time.Time, graceDays int) bool {
	return !o.ModTime.IsZero() && now.Sub(o.ModTime) >= time.Duration(graceDays)*24*time.Hour
}
