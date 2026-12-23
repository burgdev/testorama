package ingest

// THE PACK INDEX FROM THE INGEST SIDE (openspec add-ingest-batch-packs,
// design §3, §5): the index lookups live in internal/blobstore beside the
// pack read (the one seam every reader of a ref goes through); these are
// the service's doors to them. A member row the index no longer carries
// (a purged member) answers ok=false and no error: its pack is whole.

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/storage"
)

// packMemberByRef resolves a pack ref to its member row and the pack's.
func (s *Service) packMemberByRef(ctx context.Context, ref string) (blobstore.PackMember, bool, error) {
	return blobstore.PackMemberByRef(ctx, s.db.Read, s.db.Rebind, ref)
}

// packMembersByHash lists every member row of a hash — in one testRun
// when testRunID is set, in the whole org otherwise — oldest pack first.
func (s *Service) packMembersByHash(ctx context.Context, org, testRunID, hash string) ([]blobstore.PackMember, error) {
	return blobstore.PackMembersByHash(ctx, s.db.Read, s.db.Rebind, org, testRunID, hash)
}

// packCeiling is the ceiling in bytes a batch is packed under: the live
// view when one is wired (the manager's Effective() reaches every
// transport, as MaxBatchFilesFn does), the static value otherwise. A
// negative value reads as 0 (off): no ceiling below zero exists.
func (s *Service) packCeiling() int64 {
	if s.opt.PackCeilingFn != nil {
		return max(s.opt.PackCeilingFn(), 0)
	}
	return max(s.opt.PackCeiling, 0)
}

// belowCeiling reports whether a file of size n is a member: strictly
// below the ceiling (a file AT it keeps its own object), and never when
// packing is off.
func (s *Service) belowCeiling(n int64) bool {
	ceiling := s.packCeiling()
	return ceiling > 0 && n < ceiling
}

// THE WRITER (design §4): writePack replaces stageRawFiles at the one place
// the raw puts landed — inside the batch transaction, after the registry
// loop has decided every file, before any row.

// packMemberInput is one file whose bytes join the batch's pack: its name
// and registry version ride in the frame. pos is the file's place in the
// batch (the first error in declaration order fails the pass).
type packMemberInput struct {
	input   FileInput
	hash    string
	version int
	pos     int
}

// packWritten is the pack a batch wrote: its key, the STORED bytes' hash
// and size (the raw_packs row), and the members' index rows.
type packWritten struct {
	key     string
	sha256  string
	size    int64
	members []storage.PackMember
}

// writePack lands a batch's staged bytes on the bounded prepare pool
// (add-ingest-batching's stage workers): the pack's frames are encoded on
// the pool BESIDE the above-ceiling files' puts — one wall for both, never
// PUT-then-pack serially (the writer-hold law: the transaction holds from
// the first byte to the last, and a serial order would make it the sum) —
// the pack is assembled once every frame stands and written with ONE
// byte-exact PutStored through the same pool. A batch with no member
// writes no pack. Rename-overwrite and the deterministic frames make the
// write idempotent under the batch's busy restarts (the same batch id, the
// same key, the same bytes). The first error in DECLARATION order fails
// the pass — the serial loop's law. A pack whose PUT landed is answered
// BESIDE a sibling's error, never beside its own: its rows cannot commit
// after any failure, and the caller deletes it (design §4; the code
// review's D1: the pack landed, an above-ceiling sibling's PUT failed).
func (s *Service) writePack(ctx context.Context, st storage.Storage, key string, members []packMemberInput, above []rawStage) (*packWritten, error) {
	if len(members) == 0 && len(above) == 0 {
		return nil, nil
	}
	var enc *storage.PackEncoder
	if len(members) > 0 {
		var err error
		if enc, err = storage.NewPackEncoder(storage.PackOptionsOf(st)); err != nil {
			return nil, err
		}
	}
	stored := storage.StoredOr(st)
	workers := ingestPrepareWorkers()
	jobs := make(chan func())
	var workersWG sync.WaitGroup
	for w := 0; w < workers; w++ {
		workersWG.Add(1)
		go func() {
			defer workersWG.Done()
			for job := range jobs {
				job()
			}
		}()
	}
	submit := func(job func()) { jobs <- job }

	type failure struct {
		pos int
		err error
	}
	var mu sync.Mutex
	var failures []failure
	fail := func(pos int, err error) {
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			failures = append(failures, failure{pos: pos, err: err})
		}
	}

	// The frames (declaration order), then the pack's PUT once they stand.
	frames := make([][]byte, len(members))
	index := make([]storage.PackMember, len(members))
	var framesWG sync.WaitGroup
	for i, m := range members {
		framesWG.Add(1)
		submit(func() {
			defer framesWG.Done()
			f, im, err := enc.EncodeFrame(storage.PackInput{Name: m.input.Name, Version: uint32(m.version), Content: m.input.Content}) //nolint:gosec // G115: a registry version is a small positive int (the next slot after the run's stored versions) (fix-lint-gosec, R-LG-1)
			frames[i], index[i] = f, im
			fail(m.pos, err)
		})
	}
	var written *packWritten
	var packErr error
	var packWG sync.WaitGroup
	var submitted sync.WaitGroup
	submitted.Add(1) // the caller's own submissions below
	if len(members) > 0 {
		packWG.Add(1)
		submitted.Add(1)
		go func() {
			defer submitted.Done()
			defer packWG.Done()
			framesWG.Wait()
			mu.Lock()
			bad := len(failures) > 0
			mu.Unlock()
			if bad {
				// A frame, or already a sibling's above-ceiling put, failed: the
				// pass has failed in declaration order whatever lands now, so no
				// object is written; the caller reads the failure.
				return
			}
			pack, err := storage.AssemblePack(index, frames)
			if err != nil {
				packErr = err
				return
			}
			submit(func() {
				obj, perr := stored.PutStored(ctx, key, bytes.NewReader(pack))
				if perr != nil {
					packErr = perr
					return
				}
				written = &packWritten{key: key, sha256: obj.Hash, size: obj.Size, members: index}
			})
		}()
	}
	// The above-ceiling files' puts, on the same pool.
	for _, a := range above {
		submit(func() {
			_, err := st.Put(ctx, a.key, bytes.NewReader(a.content))
			fail(a.pos, err)
		})
	}
	// Everything is submitted once the caller (here) and the pack's
	// goroutine have both handed in their jobs; then the channel closes
	// and the workers drain it.
	submitted.Done()
	go func() {
		submitted.Wait()
		close(jobs)
	}()
	workersWG.Wait()
	packWG.Wait()
	if len(failures) > 0 {
		sort.Slice(failures, func(i, j int) bool { return failures[i].pos < failures[j].pos })
		return written, failures[0].err // written is non-nil only if the pack's own PUT landed
	}
	if packErr != nil {
		return nil, packErr
	}
	return written, nil
}

// discardPack is the compensation after a landed PUT whose transaction then
// failed for good: ONE best-effort Delete of the pack, on the caller's
// context detached from its cancellation (the request's may be the thing
// that was cancelled) under a bound of its own. A crash in the window
// leaves an orphan the sweep's listing takes (design §8).
func (s *Service) discardPack(ctx context.Context, key string, why error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	if err := s.st.Delete(ctx, key); err != nil {
		s.log.Warn("ingest: pack left behind after a failed batch (the sweep deletes it as an orphan)",
			"pack", key, "why", why.Error(), "err", err.Error())
		return
	}
	s.log.Warn("ingest: pack deleted after a failed batch (its rows never committed)", "pack", key, "why", why.Error())
}

// insertPackRowsTx writes the pack's index rows with the batch's row: one
// raw_packs row (the pack's id IS the batch id) and one raw_pack_members
// row per member. Inside the batch transaction; nothing lands if it fails.
func (s *Service) insertPackRowsTx(ctx context.Context, tx *sql.Tx, org, projectID, testRunID, batchID string, w *packWritten, now int64) error {
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO raw_packs (id, org_id, project_id, testrun_id, storage_key, sha256, size, members, format_version, created_at, missing_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0)`),
		batchID, org, projectID, testRunID, w.key, w.sha256, w.size, len(w.members), storage.PackFormatVersion, now); err != nil {
		return fmt.Errorf("insert raw_pack: %w", err)
	}
	for _, m := range w.members {
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			INSERT INTO raw_pack_members (pack_id, org_id, hash, frame_offset, frame_len, size, encoding)
			VALUES (?, ?, ?, ?, ?, ?, ?)`),
			batchID, org, m.Hash, m.Offset, m.FrameLen, m.Size, m.Encoding); err != nil {
			return fmt.Errorf("insert raw_pack_member: %w", err)
		}
	}
	return nil
}

// flaggedMemberRefsSQL selects the refs of every member of every FLAGGED
// pack ({pack key}/{hash}): the rows that name one of them are a live
// reference on a pack a read found gone (design §6).
const flaggedMemberRefsSQL = `(SELECT p.storage_key || '/' || m.hash FROM raw_pack_members m JOIN raw_packs p ON p.id = m.pack_id WHERE p.missing_at != 0)`
