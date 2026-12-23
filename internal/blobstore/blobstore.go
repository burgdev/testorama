// Package blobstore is the one door to the blob plane's writes and the
// verifying read over the server's store (openspec
// fix-storage-trust-registered-blobs).
//
// THE LAW OF THE DOOR (design §2). A content-addressed blob write asks the
// blobs ledger BEFORE the object store, and never the store's own presence:
//
//   - a hash whose ledger row carries a live reference and no missing flag
//     is REGISTERED and lands no storage request — neither a presence probe
//     nor a write. The object is there by construction: every ledger row is
//     written in a transaction that starts AFTER its object's write
//     completed, on every writer, so the row is a witness of the write;
//   - every other hash — no row, a row with no live reference (the sweep
//     deletes only in that state, and a writer that trusted it could skip
//     its write into the sweep's window), a flagged row (the ledger's own
//     statement that the object is gone) — lands exactly ONE write and no
//     presence probe;
//   - after a successful write the landing clears the hash's missing flag
//     where a row stands (blobledger.Landed): the write restored the
//     object. The caller's referrer transaction is unchanged.
//
// The ledger is asked ONCE per pass for the pass's distinct hashes
// (blobledger.Registered: one SELECT per chunk of 500), never per link.
// The object store's interface carries no put-if-absent: the backends
// write; the ledger decides.
//
// WHY NO LOCK. Two writers of one new hash both find it unregistered and
// both write. Content addressing makes the second write identical bytes
// over identical bytes; both backends publish atomically (fs: stage,
// fsync, rename; S3: one PutObject, or a multipart upload completed in
// one request), so a reader never sees a torn object. A per-hash lock
// would guard one process and sit on the hot path.
//
// THE VERIFYING READ (design §4; reader.go). The server wraps its store
// once in a Reader. Presence is never probed for on a write path or by
// the report; a bad object is DETECTED lazily and the ledger's missing
// flag is the only record of absence: a blob read that answers not-found,
// yields bytes that do not hash to its key, or meets a frame the store's
// own decoder rejects (storage.ErrCorrupt) flags the row — set, never
// cleared, by a read; at most one write per row between two clears. Any
// other error is not evidence, and a read that stops before its end gives
// no verdict. A flagged row is trusted by no writer (the next landing of
// the same content, from any writer, writes the object and the landing
// clears the flag) and is missed by the report. Nothing fabricates or
// restores bytes.
package blobstore

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// Door is the registry-aware write. It imports the storage backend, the
// DB and the ledger seam and nothing else; nothing under storage reaches
// it. Build one per service (ingest.NewService, the server) — it holds no
// state beyond its three dependencies.
type Door struct {
	st  storage.Storage
	d   *db.DB
	log *slog.Logger
	now func() int64
}

// NewDoor builds the write over st (the backend the writers already use)
// and the ledger's DB.
func NewDoor(st storage.Storage, d *db.DB) *Door {
	return &Door{st: st, d: d, log: slog.Default(), now: func() int64 { return time.Now().UnixMilli() }}
}

// Store is the backend the door writes through.
func (d *Door) Store() storage.Storage { return d.st }

// Verdict is the ledger's answer for one landed hash.
type Verdict struct {
	// Registered: a live, unflagged row stood — no request was issued.
	Registered bool
	// StoredSize is the size the ledger should carry: the row's own
	// compressed_size when registered, the written object's size otherwise.
	StoredSize int64
}

// Land lands ONE hash: the caller's sha256 (over the uncompressed
// bytes), the uncompressed size (informational here; the caller's Ref
// records it) and the content, consumed only when the hash is not
// registered. tx names the caller's open transaction — the batch
// transaction of insertRunArtifactsTx, whose writer IS the write pool's
// one connection, so a second writer there would await itself: the probe
// reads on it (it sees the transaction's own uncommitted rows) and the
// landing runs on it; nil reads the probe on the read pool and lands on
// the write pool. The verdict's Registered is the event payloads' dedup
// flag.
func (d *Door) Land(ctx context.Context, org, hash string, size int64, content io.Reader, tx *sql.Tx) (Verdict, error) {
	out, err := d.landBatch(ctx, org, []Item{{Hash: hash, Size: size, reader: content}}, BatchOptions{Tx: tx, Workers: 1})
	if err != nil {
		return Verdict{}, err
	}
	return out[hash], nil
}

// Item is one distinct hash of a pass with its bytes.
type Item struct {
	Hash    string
	Size    int64 // uncompressed (informational; the caller's Ref records it)
	Content []byte
	// reader is the one-hash form's content (a staged file, a stream):
	// used when Content is nil.
	reader io.Reader
}

// BatchOptions tunes one pass.
type BatchOptions struct {
	// Workers bounds the pool the writes run on (capped at the number of
	// hashes to write). Ignored (forced to 1) with Tx.
	Workers int
	// Tx names the caller's open transaction: the probe reads on it (it
	// sees the transaction's own uncommitted rows), the writes run
	// sequentially, and the landings run on it. nil = the read pool for
	// the probe, the bounded pool for the writes, the write pool for the
	// landings.
	Tx *sql.Tx
}

// LandBatch asks the ledger ONCE for the pass's distinct hashes and
// writes the unregistered ones on a bounded pool of workers: storage
// puts only — the pool overlaps the fs stage's fsync waits and the
// network round-trips, and the landings run afterwards, serially, on
// the write pool (the single serialized writer's law). The first error
// in DECLARATION order fails the pass — the sequential store's law, not
// whichever worker lost the race. A hash with no row runs no landing
// statement: its row is the caller's Ref's to insert with its size (on
// SQLite the write pool is one `immediate` connection, and an UPDATE
// matching nothing still takes the lock for a turn). The answer carries
// one Verdict per distinct hash.
func (d *Door) LandBatch(ctx context.Context, org string, items []Item, opts BatchOptions) (map[string]Verdict, error) {
	return d.landBatch(ctx, org, items, opts)
}

func (d *Door) landBatch(ctx context.Context, org string, items []Item, opts BatchOptions) (map[string]Verdict, error) {
	hashes := make([]string, 0, len(items))
	byHash := make(map[string]int, len(items)) // hash → index of its first item
	for i := range items {
		if _, seen := byHash[items[i].Hash]; !seen {
			byHash[items[i].Hash] = i
			hashes = append(hashes, items[i].Hash)
		}
	}
	out := make(map[string]Verdict, len(hashes))
	if len(hashes) == 0 {
		return out, nil
	}
	var probe blobledger.RowsQuerier = d.d.Read
	if opts.Tx != nil {
		probe = opts.Tx
	}
	standing, err := blobledger.Registered(ctx, probe, d.d.Rebind, org, hashes)
	if err != nil {
		return nil, err
	}
	var toWrite []int    // indices into hashes, declaration order
	var registered []int // the hashes a registered row answered (no write)
	for i, h := range hashes {
		if s, ok := standing[h]; ok && s.Registered() {
			registered = append(registered, i)
			out[h] = Verdict{Registered: true, StoredSize: s.CompressedSize}
			continue
		}
		toWrite = append(toWrite, i)
	}
	if len(toWrite) == 0 {
		// Every hash registered: nothing to write. A repair's hash may still
		// have live rows on a flagged pack: they move to the landed copy.
		for _, i := range registered {
			if err := d.repoint(ctx, opts.Tx, org, hashes[i]); err != nil {
				return nil, err
			}
		}
		return out, nil
	}
	sizes := make([]int64, len(hashes))
	errs := make([]error, len(hashes))
	workers := opts.Workers
	if opts.Tx != nil { // the transaction's writer is the write pool's one connection
		workers = 1
	}
	if workers > len(toWrite) {
		workers = len(toWrite)
	}
	if workers < 1 {
		workers = 1
	}
	write := func(i int) {
		h := hashes[i]
		item := items[byHash[h]]
		var rd io.Reader = bytes.NewReader(item.Content)
		if item.Content == nil {
			rd = item.reader
		}
		obj, err := d.st.Put(ctx, storage.BlobKey(org, h), rd)
		if err != nil {
			errs[i] = fmt.Errorf("blob put %s: %w", shortHash(h), err)
			return
		}
		sizes[i] = obj.Size
	}
	if workers == 1 {
		for _, i := range toWrite {
			write(i)
		}
	} else {
		var (
			mu   sync.Mutex
			head int
			wg   sync.WaitGroup
		)
		for w := 0; w < workers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					mu.Lock()
					if head >= len(toWrite) {
						mu.Unlock()
						return
					}
					i := toWrite[head]
					head++
					mu.Unlock()
					write(i)
				}
			}()
		}
		wg.Wait()
	}
	for _, i := range toWrite { // declaration order
		if err := errs[i]; err != nil {
			return nil, err
		}
	}
	for _, i := range toWrite { // the landings, serially
		h := hashes[i]
		if _, ok := standing[h]; ok {
			if err := d.land(ctx, opts.Tx, org, h, sizes[i], items[byHash[h]].Size); err != nil {
				return nil, err
			}
		}
		out[h] = Verdict{Registered: false, StoredSize: sizes[i]}
	}
	// A registered hash the door was asked for on a repair (its object
	// stands; no write landed): its flagged pack's live rows still move to
	// the landed copy (add-ingest-batch-packs, design §6).
	for _, i := range registered {
		if err := d.repoint(ctx, opts.Tx, org, hashes[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// land clears the flag where a row stands, on the caller's transaction
// (the write pool when tx is nil).
func (d *Door) land(ctx context.Context, tx *sql.Tx, org, hash string, storedSize, size int64) error {
	var ex blobledger.Execer = d.d.Write
	if tx != nil {
		ex = tx
	}
	wrote, err := blobledger.Landed(ctx, ex, d.d.Rebind, org, hash, storedSize, d.now())
	if err != nil {
		return fmt.Errorf("blob landing %s: %w", shortHash(hash), err)
	}
	if wrote {
		d.log.Debug("blobstore: landing recorded", "org", org, "hash", hash, "size", size, "storedSize", storedSize)
	}
	// THE REPOINT (openspec add-ingest-batch-packs, design §6): the live
	// references that name a FLAGGED pack's member of this hash move to the
	// landed copy, in the landing's transaction — the live attachments and
	// run-artifacts rows; registry rows and their noop shadows keep the
	// member's ref (raw anchors are served or missed with their pack).
	return d.repoint(ctx, tx, org, hash)
}

// repoint moves the live rows naming a flagged pack's member of the hash
// to the blob key, on the caller's transaction. Two UPDATEs that match
// nothing on a healthy instance; the member rows' index (pack, hash) and
// attachments' hash index serve them.
func (d *Door) repoint(ctx context.Context, tx *sql.Tx, org, hash string) error {
	var ex blobledger.Execer = d.d.Write
	if tx != nil {
		ex = tx
	}
	moved, err := repointPackedRefs(ctx, ex, d.d.Rebind, org, hash, storage.BlobKey(org, hash))
	if err != nil {
		return fmt.Errorf("blob repoint %s: %w", shortHash(hash), err)
	}
	if moved > 0 {
		d.log.Info("blobstore: live references repointed from a flagged pack to the landed copy",
			"org", org, "hash", hash, "rows", moved)
	}
	return nil
}

func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}
