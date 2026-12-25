package blobstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"log/slog"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// Reader is the verifying read over the server's store (design §4): a
// full Storage whose every method but Get delegates, and whose Get, for a
// blob key, flags the ledger row when the read is evidence of a bad
// object. The read's own answer is unchanged — the error flows on, the
// stream is the store's own bytes.
type Reader struct {
	inner storage.Storage
	d     *db.DB
	log   *slog.Logger
	now   func() int64
}

// NewReader wraps inner (the server's metered store) with the verifying
// read over the ledger's DB.
func NewReader(inner storage.Storage, d *db.DB) *Reader {
	return &Reader{inner: inner, d: d, log: slog.Default(), now: func() int64 { return time.Now().UnixMilli() }}
}

// Unwrap exposes the wrapped store (storage.AsFS keeps finding the fs
// root through it: the tus staging plane and the disk checks read it).
func (r *Reader) Unwrap() storage.Storage { return r.inner }

// Put delegates: a write is never probed or hashed here (the ledger
// decides a write; the door asks it).
func (r *Reader) Put(ctx context.Context, key string, rd io.Reader) (storage.Object, error) {
	return r.inner.Put(ctx, key, rd)
}

// Get opens key. A blob key opens in the root its ledger row names
// (openspec add-cold-storage-tier, tier.go): absent there, it is looked
// for once in the other root, and a miss the cold root could not answer
// for is storage.ErrColdUnavailable, which flags nothing. For a blob key the read is evidence (design §4): a
// not-found answer flags the row, whatever its refcount (a tombstoned row
// whose bytes are gone is a miss too), and a decode failure the store
// marked storage.ErrCorrupt flags it at the open; a successful open
// returns a stream that hashes what it yields and, at EOF only, flags the
// row when the bytes do not hash to the key (both hashes logged at WARN),
// or the moment the store's decoder rejects the frame. Any other error
// flags nothing — a transport failure and the caller's cancellation are
// not evidence — and a read that stops before its end gives no verdict.
// A non-blob key is never flagged. A PACK REF (openspec
// add-ingest-batch-packs, packreader.go) opens through the index and one
// ranged read, verified whole before a byte is answered; its failure
// path flags the PACK, never a ledger row.
func (r *Reader) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	if packKey, hash, ok := storage.PackRefParts(key); ok {
		content, err := readPackMember(ctx, r.inner, r.d, r.log, r.now, packKey, hash, "read")
		if err != nil {
			return nil, err
		}
		return io.NopCloser(bytes.NewReader(content)), nil
	}
	org, hash, isBlob := storage.BlobKeyParts(key)
	var rc io.ReadCloser
	var err error
	if isBlob {
		// The root the row names, with the second look (tier.go).
		rc, err = openBlob(ctx, r.inner, r.d, r.log, key, org, hash)
	} else {
		rc, err = r.inner.Get(ctx, key)
	}
	if err != nil {
		if isBlob {
			switch {
			case errors.Is(err, storage.ErrNotFound):
				r.flag(ctx, org, hash, "read answered not-found")
			case errors.Is(err, storage.ErrCorrupt):
				r.flag(ctx, org, hash, "the store's decoder rejected the frame at the open: "+err.Error())
			}
		}
		return nil, err
	}
	if !isBlob {
		return rc, nil
	}
	return &verifyingStream{ctx: ctx, rc: rc, r: r, org: org, hash: hash, h: sha256.New()}, nil
}

// Exists delegates unchanged (the readiness probe, the sweep's confirm).
func (r *Reader) Exists(ctx context.Context, key string) (bool, error) {
	return r.inner.Exists(ctx, key)
}

// Delete delegates unchanged.
func (r *Reader) Delete(ctx context.Context, key string) error { return r.inner.Delete(ctx, key) }

// List delegates unchanged.
func (r *Reader) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	return r.inner.List(ctx, prefix)
}

// PutStored and GetRange forward the stored capability (storage.Stored)
// without re-framing or verifying: the pack read does its own verification
// of exactly the frame it asks for.
func (r *Reader) PutStored(ctx context.Context, key string, rd io.Reader) (storage.Object, error) {
	return storage.StoredOr(r.inner).PutStored(ctx, key, rd)
}

func (r *Reader) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	return storage.StoredOr(r.inner).GetRange(ctx, key, offset, length)
}

var _ storage.Storage = (*Reader)(nil)
var _ storage.Stored = (*Reader)(nil)

// flag flags the (org, hash) row when it is unflagged: a read of the row
// first (the read pool), a write only when it is unflagged — a storm of
// misses on one hash costs one write between two clears, and a miss on an
// unregistered key (the report snapshot keeps no row) costs none.
func (r *Reader) flag(ctx context.Context, org, hash, reason string) {
	standing, err := blobledger.Registered(ctx, r.d.Read, r.d.Rebind, org, []string{hash})
	if err != nil {
		r.log.Warn("blobstore: could not read the ledger row to flag it", "org", org, "hash", hash, "err", err.Error())
		return
	}
	s, ok := standing[hash]
	if !ok || s.MissingAt > 0 {
		return
	}
	wrote, err := blobledger.FlagMissing(ctx, r.d.Write, r.d.Rebind, org, hash, r.now())
	if err != nil {
		r.log.Warn("blobstore: could not flag the ledger row", "org", org, "hash", hash, "err", err.Error())
		return
	}
	if wrote {
		r.log.Warn("blobstore: blob flagged missing (its next landing writes it again; the report shows the placeholder until then)",
			"org", org, "hash", hash, "refcount", s.Refcount, "reason", reason)
	}
}

// verifyingStream hashes the bytes it yields (sha256 over the
// decompressed bytes: the Reader sits outside the Compressed wrapper) and
// gives its verdict at EOF, or the moment the store's decoder rejects the
// frame (storage.ErrCorrupt). One verdict per stream.
type verifyingStream struct {
	ctx  context.Context
	rc   io.ReadCloser
	r    *Reader
	org  string
	hash string
	h    hash.Hash
	n    int64
	done bool
}

func (v *verifyingStream) Read(p []byte) (int, error) {
	n, err := v.rc.Read(p)
	if n > 0 {
		_, _ = v.h.Write(p[:n])
		v.n += int64(n)
	}
	if err == nil || v.done {
		return n, err
	}
	switch {
	case errors.Is(err, storage.ErrCorrupt):
		v.done = true
		v.r.flag(v.ctx, v.org, v.hash, "the store's decoder rejected the frame mid-stream: "+err.Error())
	case errors.Is(err, io.EOF):
		v.done = true
		if got := hex.EncodeToString(v.h.Sum(nil)); got != v.hash {
			v.r.flag(v.ctx, v.org, v.hash, "the bytes do not hash to the key")
			v.r.log.Warn("blobstore: object content does not hash to its key (flagged missing; its next landing writes it again)",
				"org", v.org, "key", v.hash, "got", got, "bytes", v.n)
		}
	}
	return n, err
}

func (v *verifyingStream) Close() error { return v.rc.Close() }
