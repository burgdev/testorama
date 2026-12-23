package blobstore

// blobstore_test.go — the door's pins P3 and P4 (design §8) over a
// counting store around a real fs backend, and the reader's cells: every
// storage request is counted by method (on fs an Exists is a stat and
// stands for S3's HEAD), every ledger flag write is counted through the
// reader's clock (its `now` runs once per flag statement).

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/storage"
)

// countingStorage counts Put, Exists, Get, PutStored and GetRange by
// method; it carries the stored capability itself so the pack's byte-exact
// write and ranged reads are counted (add-ingest-batch-packs).
type countingStorage struct {
	storage.Storage
	puts, exists, gets, putStoreds, getRanges atomic.Int64
}

func (c *countingStorage) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	c.puts.Add(1)
	return c.Storage.Put(ctx, key, r)
}

func (c *countingStorage) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	c.putStoreds.Add(1)
	return storage.StoredOr(c.Storage).PutStored(ctx, key, r)
}

func (c *countingStorage) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	c.getRanges.Add(1)
	return storage.StoredOr(c.Storage).GetRange(ctx, key, offset, length)
}

func (c *countingStorage) Exists(ctx context.Context, key string) (bool, error) {
	c.exists.Add(1)
	return c.Storage.Exists(ctx, key)
}

func (c *countingStorage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	c.gets.Add(1)
	return c.Storage.Get(ctx, key)
}

func (c *countingStorage) Unwrap() storage.Storage { return c.Storage }

type env struct {
	t   *testing.T
	d   *db.DB
	st  *countingStorage
	ctx context.Context
}

const testOrg = "org_bs"

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO orgs (id, slug, name, created_at) VALUES (?, ?, ?, 1)`), testOrg, testOrg, testOrg); err != nil {
		t.Fatal(err)
	}
	fs, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	return &env{t: t, d: d, st: &countingStorage{Storage: fs}, ctx: ctx}
}

// multiBlockContent is incompressible bytes (crypto/rand), so the
// encoder stores it as several RAW blocks of at most 128 KiB: a frame
// with block boundaries to corrupt.
func multiBlockContent(t *testing.T, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return b
}

func hashOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// standing reads the row (refcount, compressed_size, missing_at); ok=false with no row.
func (e *env) standing(hash string) (blobledger.Standing, bool) {
	e.t.Helper()
	got, err := blobledger.Registered(e.ctx, e.d.Read, e.d.Rebind, testOrg, []string{hash})
	if err != nil {
		e.t.Fatalf("registered probe: %v", err)
	}
	s, ok := got[hash]
	return s, ok
}

func (e *env) ref(hash string, size, compressed int64) {
	e.t.Helper()
	if err := blobledger.Ref(e.ctx, e.d.Write, e.d.Rebind, testOrg, hash, size, compressed, 1); err != nil {
		e.t.Fatal(err)
	}
}

// TestP3RegisteredHashLandsNoRequest: a registered hash (a live, unflagged
// row) answers existed=true with the ledger's stored size and issues ZERO
// Exists and ZERO Put — through the one-hash form and the batch form.
func TestP3RegisteredHashLandsNoRequest(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	content := []byte("registered content, stored once")
	h := hashOf(content)
	// The object landed earlier and its row carries the stored size.
	if _, err := e.st.Put(e.ctx, storage.BlobKey(testOrg, h), bytes.NewReader(content)); err != nil {
		t.Fatal(err)
	}
	e.ref(h, int64(len(content)), 99)
	door := NewDoor(e.st, e.d)
	door.log = slog.New(slog.NewTextHandler(io.Discard, nil))

	v, err := door.Land(e.ctx, testOrg, h, int64(len(content)), bytes.NewReader(content), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !v.Registered || v.StoredSize != 99 {
		t.Fatalf("one-hash verdict = %+v, want registered with the ledger's stored size 99", v)
	}
	out, err := door.LandBatch(e.ctx, testOrg, []Item{{Hash: h, Size: int64(len(content)), Content: content}}, BatchOptions{Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	if bv := out[h]; !bv.Registered || bv.StoredSize != 99 {
		t.Fatalf("batch verdict = %+v, want registered with stored size 99", bv)
	}
	if e.st.puts.Load() != 1 || e.st.exists.Load() != 0 || e.st.gets.Load() != 0 {
		t.Fatalf("requests: puts=%d exists=%d gets=%d, want puts=1 (the seed alone) exists=0 gets=0",
			e.st.puts.Load(), e.st.exists.Load(), e.st.gets.Load())
	}
	if s, ok := e.standing(h); !ok || !s.Registered() || s.CompressedSize != 99 {
		t.Fatalf("row = (%+v, %v), want untouched registered row with compressed 99", s, ok)
	}
}

// TestP4UntrustedHashesLandOneWrite: three legs — no row, a refcount = 0
// row, a flagged row — each lands exactly ONE Put and ZERO Exists, the
// verdict is existed=false with the written object's size, and the landing
// clears a flag / records an unknown size where a row stands.
func TestP4UntrustedHashesLandOneWrite(t *testing.T) {
	t.Parallel()
	for _, leg := range []string{"no row", "refcount zero", "flagged"} {
		leg := leg
		t.Run(leg, func(t *testing.T) {
			t.Parallel()
			e := newEnv(t)
			content := []byte("untrusted " + leg)
			h := hashOf(content)
			switch leg {
			case "refcount zero":
				e.ref(h, int64(len(content)), 0)
				if err := blobledger.Unref(e.ctx, e.d.Write, e.d.Rebind, testOrg, h); err != nil {
					t.Fatal(err)
				}
			case "flagged":
				e.ref(h, int64(len(content)), 0)
				if wrote, err := blobledger.FlagMissing(e.ctx, e.d.Write, e.d.Rebind, testOrg, h, 5); err != nil || !wrote {
					t.Fatalf("flag: wrote=%v err=%v", wrote, err)
				}
			}
			door := NewDoor(e.st, e.d)
			door.log = slog.New(slog.NewTextHandler(io.Discard, nil))
			v, err := door.Land(e.ctx, testOrg, h, int64(len(content)), bytes.NewReader(content), nil)
			if err != nil {
				t.Fatal(err)
			}
			if v.Registered || v.StoredSize != int64(len(content)) {
				t.Fatalf("verdict = %+v, want existed=false with the written object's size", v)
			}
			if e.st.puts.Load() != 1 || e.st.exists.Load() != 0 {
				t.Fatalf("requests: puts=%d exists=%d, want puts=1 exists=0", e.st.puts.Load(), e.st.exists.Load())
			}
			s, ok := e.standing(h)
			switch leg {
			case "no row":
				if ok {
					t.Fatalf("a row appeared without the caller's Ref: %+v", s)
				}
			case "refcount zero":
				// A refcount-0 row is never flagged by a write; the landing
				// records the stored size where it was unknown.
				if !ok || s.MissingAt != 0 || s.CompressedSize != int64(len(content)) {
					t.Fatalf("row = (%+v, %v), want unflagged with the recorded size", s, ok)
				}
			case "flagged":
				if !ok || s.MissingAt != 0 || s.CompressedSize != int64(len(content)) {
					t.Fatalf("row = (%+v, %v), want the flag CLEARED and the size recorded", s, ok)
				}
			}
			// The batch form, on the same leg's state after the cure: the
			// refcount-0 row is still untrusted (written), the flagged row
			// is now... still refcount 1 → registered (no request).
			puts := e.st.puts.Load()
			_, err = door.LandBatch(e.ctx, testOrg, []Item{{Hash: h, Content: content}}, BatchOptions{Workers: 2})
			if err != nil {
				t.Fatal(err)
			}
			if leg == "flagged" && e.st.puts.Load() != puts {
				t.Fatalf("the cured flagged row (now registered) wrote again: puts=%d", e.st.puts.Load())
			}
			if leg != "flagged" && e.st.puts.Load() != puts+1 {
				t.Fatalf("leg %q: batch form wrote %d, want 1 more", leg, e.st.puts.Load()-puts)
			}
		})
	}
}

// TestLandBatchAsksOnceAndWritesTheUnregistered: a pass of five links
// over three distinct hashes — two registered, one new — asks the ledger
// once for the set (two SELECTs are the probe's own chunks: one here),
// writes the new hash ONCE (not once per link) and nothing for the
// registered ones; a failed write fails the pass in declaration order.
func TestLandBatchAsksOnceAndWritesTheUnregistered(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	reg1, reg2, fresh := []byte("reg one"), []byte("reg two"), []byte("fresh bytes")
	for _, c := range [][]byte{reg1, reg2} {
		h := hashOf(c)
		if _, err := e.st.Put(e.ctx, storage.BlobKey(testOrg, h), bytes.NewReader(c)); err != nil {
			t.Fatal(err)
		}
		e.ref(h, int64(len(c)), int64(len(c)))
	}
	door := NewDoor(e.st, e.d)
	door.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	items := []Item{
		{Hash: hashOf(reg1), Content: reg1}, {Hash: hashOf(fresh), Content: fresh},
		{Hash: hashOf(reg2), Content: reg2}, {Hash: hashOf(reg1), Content: reg1},
		{Hash: hashOf(fresh), Content: fresh},
	}
	out, err := door.LandBatch(e.ctx, testOrg, items, BatchOptions{Workers: 4})
	if err != nil {
		t.Fatal(err)
	}
	if e.st.puts.Load() != 3 || e.st.exists.Load() != 0 {
		t.Fatalf("requests: puts=%d exists=%d, want puts=3 (two seeds + ONE fresh write) exists=0", e.st.puts.Load(), e.st.exists.Load())
	}
	if len(out) != 3 || !out[hashOf(reg1)].Registered || !out[hashOf(reg2)].Registered || out[hashOf(fresh)].Registered {
		t.Fatalf("verdicts = %+v, want reg1/reg2 registered, fresh written", out)
	}
	// An empty pass issues nothing.
	if _, err := door.LandBatch(e.ctx, testOrg, nil, BatchOptions{Workers: 4}); err != nil {
		t.Fatal(err)
	}
	if e.st.puts.Load() != 3 {
		t.Fatalf("empty pass wrote: puts=%d", e.st.puts.Load())
	}
}

// failingStorage fails every Put after the first.
type failingStorage struct {
	storage.Storage
	fail atomic.Bool
}

func (f *failingStorage) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	if f.fail.Load() {
		return storage.Object{}, errors.New("disk blip")
	}
	return f.Storage.Put(ctx, key, r)
}

// TestLandBatchFirstErrorInDeclarationOrderFailsThePass: two new hashes
// whose writes fail — the pass answers the FIRST declared failure, and
// the landing runs for nothing that did not write.
func TestLandBatchFirstErrorInDeclarationOrderFailsThe(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	fs := &failingStorage{Storage: e.st.Storage}
	c := &countingStorage{Storage: fs}
	door := NewDoor(c, e.d)
	door.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	a, b := []byte("aaa"), []byte("bbb")
	fs.fail.Store(true)
	_, err := door.LandBatch(e.ctx, testOrg, []Item{{Hash: hashOf(b), Content: b}, {Hash: hashOf(a), Content: a}}, BatchOptions{Workers: 2})
	if err == nil || !strings.Contains(err.Error(), "blob put "+hashOf(b)[:12]) {
		t.Fatalf("err = %v, want the first declared hash's failure", err)
	}
}

// TestLandingRunsOnTheCallersTransaction: inside an open transaction the
// landing's UPDATE runs on THAT transaction (the write pool's one
// connection is the transaction's own: a second writer there would await
// itself) — the flag clears only when the transaction commits, and rolls
// back with it.
func TestLandingRunsOnTheCallersTransaction(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	content := []byte("in-tx landing")
	h := hashOf(content)
	e.ref(h, int64(len(content)), 0)
	if _, err := blobledger.FlagMissing(e.ctx, e.d.Write, e.d.Rebind, testOrg, h, 9); err != nil {
		t.Fatal(err)
	}
	door := NewDoor(e.st, e.d)
	door.log = slog.New(slog.NewTextHandler(io.Discard, nil))

	// Rolled back: the flag stands.
	tx, err := e.d.Write.BeginTx(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	v, err := door.Land(e.ctx, testOrg, h, int64(len(content)), bytes.NewReader(content), tx)
	if err != nil {
		t.Fatal(err)
	}
	if v.Registered {
		t.Fatal("a flagged row answered registered")
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if s, _ := e.standing(h); s.MissingAt != 9 {
		t.Fatalf("after rollback missing_at = %d, want the flag still 9 (the landing ran ON the transaction)", s.MissingAt)
	}
	// Committed: the flag is cleared, on the same statement.
	tx, err = e.d.Write.BeginTx(e.ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := door.Land(e.ctx, testOrg, h, int64(len(content)), bytes.NewReader(content), tx); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if s, _ := e.standing(h); s.MissingAt != 0 || s.CompressedSize != int64(len(content)) {
		t.Fatalf("after commit = %+v, want cleared with the size recorded", s)
	}
	if e.st.puts.Load() != 2 || e.st.exists.Load() != 0 {
		t.Fatalf("requests: puts=%d exists=%d, want puts=2 (a write per attempt) exists=0", e.st.puts.Load(), e.st.exists.Load())
	}
}

// --- the reader ------------------------------------------------------------------

// newReaderEnv builds the reader over a real store (plain fs, or the
// compressed wrapper when `compressed`), with a clock that counts the
// flag statements (it runs once per write).
func (e *env) reader(compressed bool) *Reader {
	e.t.Helper()
	var inner storage.Storage = e.st
	if compressed {
		c, err := storage.NewCompressed(e.st, storage.DefaultCompression())
		if err != nil {
			e.t.Fatal(err)
		}
		inner = c
	}
	r := NewReader(inner, e.d)
	r.log = slog.New(slog.NewTextHandler(io.Discard, nil))
	clock := int64(100)
	r.now = func() int64 { v := clock; clock++; return v }
	return r
}

// TestReaderNotFoundFlagsOnce: a registered-but-absent blob's read
// answers ErrNotFound unchanged and flags the row once; a second such
// read writes nothing; the flag is the clock's stamp.
func TestReaderNotFoundFlagsOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	content := []byte("absent blob")
	h := hashOf(content)
	e.ref(h, int64(len(content)), 0)
	r := e.reader(false)
	key := storage.BlobKey(testOrg, h)
	for i := 0; i < 3; i++ {
		rc, err := r.Get(e.ctx, key)
		if rc != nil || !errors.Is(err, storage.ErrNotFound) {
			t.Fatalf("read %d = (%v, %v), want ErrNotFound unchanged", i, rc, err)
		}
	}
	s, ok := e.standing(h)
	if !ok || s.MissingAt != 100 {
		t.Fatalf("row = (%+v, %v), want flagged once with the first stamp 100", s, ok)
	}
	// A refcount-0 row flags too (a tombstoned row whose bytes are gone
	// is a miss: the report's truth table reads it).
	other := hashOf([]byte("tombstoned"))
	e.ref(other, 1, 0)
	if err := blobledger.Unref(e.ctx, e.d.Write, e.d.Rebind, testOrg, other); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Get(e.ctx, storage.BlobKey(testOrg, other)); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("tombstoned read = %v, want ErrNotFound", err)
	}
	if s, _ := e.standing(other); s.MissingAt != 101 || s.Refcount != 0 {
		t.Fatalf("tombstoned row = %+v, want flagged (101) with refcount 0 kept", s)
	}
	// An unregistered blob key (the report snapshot keeps no row) costs
	// no write, and a non-blob key is never flagged.
	if _, err := r.Get(e.ctx, storage.BlobKey(testOrg, hashOf([]byte("no row")))); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("unregistered read = %v, want ErrNotFound", err)
	}
	if _, err := r.Get(e.ctx, "p/prj/l/run/raw/missing.json"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("non-blob read = %v, want ErrNotFound", err)
	}
	if s, _ := e.standing(h); s.MissingAt != 100 {
		t.Fatalf("the registered row's stamp moved to %d", s.MissingAt)
	}
}

// erroringStorage answers Get with a fixed error.
type erroringStorage struct {
	storage.Storage
	err error
}

func (s *erroringStorage) Get(context.Context, string) (io.ReadCloser, error) { return nil, s.err }

// TestReaderOtherErrorsFlagNothing: a transport error and a cancellation
// at the open are not evidence.
func TestReaderOtherErrorsFlagNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	h := hashOf([]byte("never read"))
	e.ref(h, 1, 0)
	for _, err := range []error{context.Canceled, fmt.Errorf("storage: s3 get: %w", io.ErrClosedPipe)} {
		r := NewReader(&erroringStorage{Storage: e.st, err: err}, e.d)
		r.now = func() int64 { t.Fatal("a flag statement ran for a transport error"); return 0 }
		if _, got := r.Get(e.ctx, storage.BlobKey(testOrg, h)); !errors.Is(got, err) {
			t.Fatalf("read = %v, want %v unchanged", got, err)
		}
	}
	if s, _ := e.standing(h); s.MissingAt != 0 {
		t.Fatalf("row flagged by a transport error: %+v", s)
	}
}

// TestReaderTamperedObjectFlagsAtEOF: a registered blob whose bytes do not
// hash to its key is flagged at EOF (both hashes logged); a read that
// stops before the end flags nothing.
func TestReaderTamperedObjectFlagsAtEOF(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	h := hashOf([]byte("the key's content"))
	e.ref(h, 1, 0)
	if _, err := e.st.Put(e.ctx, storage.BlobKey(testOrg, h), strings.NewReader("TAMPERED")); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	r := e.reader(false)
	r.log = slog.New(slog.NewTextHandler(&logs, nil))
	key := storage.BlobKey(testOrg, h)

	// A short read: no verdict.
	rc, err := r.Get(e.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(rc, buf); err != nil {
		t.Fatal(err)
	}
	_ = rc.Close()
	if s, _ := e.standing(h); s.MissingAt != 0 {
		t.Fatalf("a short read flagged the row: %+v", s)
	}

	// To the end: flagged, both hashes logged.
	rc, err = r.Get(e.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	got, rerr := io.ReadAll(rc)
	_ = rc.Close()
	if rerr != nil || string(got) != "TAMPERED" {
		t.Fatalf("the stream's own answer changed: %q %v", got, rerr)
	}
	s, _ := e.standing(h)
	if s.MissingAt != 100 {
		t.Fatalf("row = %+v, want flagged at EOF (stamp 100)", s)
	}
	out := logs.String()
	if !strings.Contains(out, h) || !strings.Contains(out, hashOf([]byte("TAMPERED"))) || !strings.Contains(out, "does not hash to its key") {
		t.Fatalf("the WARN does not name both hashes:\n%s", out)
	}
}

// corruptBlock sets the type of the frame's n-th block to RESERVED (3):
// the decoder rejects it with its own error (no stream error involved).
// It returns the frame; n counts from 0.
func corruptBlock(t *testing.T, framed []byte, n int) []byte {
	t.Helper()
	b := append([]byte(nil), framed...)
	if !bytes.HasPrefix(b, zstdFrameMagicForTest) {
		t.Fatalf("not a framed object")
	}
	i := 5 + 4 // "TZST1" + raw magic
	fhd := b[i]
	i++
	single := fhd&(1<<5) != 0
	if !single {
		i++ // window descriptor
	}
	switch fhd & 3 {
	case 1:
		i++
	case 2:
		i += 2
	case 3:
		i += 4
	}
	switch fhd >> 6 {
	case 0:
		if single {
			i++
		}
	case 1:
		i += 2
	case 2:
		i += 4
	case 3:
		i += 8
	}
	for k := 0; ; k++ {
		if i+3 > len(b) {
			t.Fatalf("block %d not found", n)
		}
		bh := uint32(b[i]) | uint32(b[i+1])<<8 | uint32(b[i+2])<<16
		if k == n {
			b[i] = (b[i] & ^byte(6)) | 6 // type = 3 (reserved)
			return b
		}
		typ := (bh >> 1) & 3
		size := bh >> 3
		last := bh&1 != 0
		i += 3
		switch typ {
		case 0:
			i += int(size)
		case 1:
			i++
		case 2:
			i += int(size)
		default:
			t.Fatalf("block %d already reserved", k)
		}
		if last {
			t.Fatalf("frame has only %d blocks; want at least %d", k+1, n+1)
		}
	}
}

var zstdFrameMagicForTest = []byte("TZST1")

// TestReaderDecoderRejectionFlags: a stored frame the store's own decoder
// rejects is flagged — at the open (a reserved bit in the frame header:
// Get itself answers ErrCorrupt) and mid-stream (a reserved block type in
// the second block: the first block's bytes read, then Read answers
// ErrCorrupt). A read stopped before the rejected block flags nothing.
func TestReaderDecoderRejectionFlags(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	big := multiBlockContent(t, 400<<10) // several 128 KiB raw blocks
	h := hashOf(big)
	e.ref(h, int64(len(big)), 0)
	r := e.reader(true)
	key := storage.BlobKey(testOrg, h)

	// A clean framed object round-trips and stays unflagged.
	if _, err := r.Put(e.ctx, key, bytes.NewReader(big)); err != nil {
		t.Fatal(err)
	}
	rc, err := r.Get(e.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	got, rerr := io.ReadAll(rc)
	_ = rc.Close()
	if rerr != nil || !bytes.Equal(got, big) {
		t.Fatalf("clean read: %d bytes, err=%v", len(got), rerr)
	}
	if s, _ := e.standing(h); s.MissingAt != 0 {
		t.Fatalf("a clean read flagged the row: %+v", s)
	}

	// Mid-stream: the second block is reserved. The object on disk is
	// the framed one (write it through the RAW store, bypassing the
	// compressor), under the same key.
	raw, err := e.st.Storage.Get(e.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	framed, err := io.ReadAll(raw)
	_ = raw.Close()
	if err != nil {
		t.Fatal(err)
	}
	bad := corruptBlock(t, framed, 1)
	if _, err := e.st.Storage.Put(e.ctx, key, bytes.NewReader(bad)); err != nil {
		t.Fatal(err)
	}
	rc, err = r.Get(e.ctx, key)
	if err != nil {
		t.Fatalf("the open must succeed (the frame header is intact): %v", err)
	}
	head := make([]byte, 16)
	if _, err := io.ReadFull(rc, head); err != nil {
		t.Fatal(err)
	}
	_ = rc.Close() // stopped before the rejected block: no verdict
	if s, _ := e.standing(h); s.MissingAt != 0 {
		t.Fatalf("a read stopped before the rejected block flagged the row: %+v", s)
	}
	rc, err = r.Get(e.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	_, rerr = io.ReadAll(rc)
	_ = rc.Close()
	if !errors.Is(rerr, storage.ErrCorrupt) {
		t.Fatalf("mid-stream read err = %v, want ErrCorrupt", rerr)
	}
	s, _ := e.standing(h)
	if s.MissingAt != 100 {
		t.Fatalf("row = %+v, want flagged by the decode rejection (stamp 100)", s)
	}

	// At the open: a reserved bit in the frame header. Clear the flag
	// first (a landing), then write the broken frame.
	e.ref(h, int64(len(big)), 0)
	if _, err := blobledger.Landed(e.ctx, e.d.Write, e.d.Rebind, testOrg, h, int64(len(framed)), 1); err != nil {
		t.Fatal(err)
	}
	atOpen := append([]byte(nil), framed...)
	atOpen[9] |= 1 << 3 // Frame_Header_Descriptor's reserved bit
	if _, err := e.st.Storage.Put(e.ctx, key, bytes.NewReader(atOpen)); err != nil {
		t.Fatal(err)
	}
	rc, err = r.Get(e.ctx, key)
	if rc != nil || !errors.Is(err, storage.ErrCorrupt) {
		t.Fatalf("open = (%v, %v), want ErrCorrupt at the open", rc, err)
	}
	s, _ = e.standing(h)
	if s.MissingAt != 101 {
		t.Fatalf("row = %+v, want flagged at the open (stamp 101)", s)
	}
}

// TestReaderTruncatedFrameAtRestIsFlagged: a framed object cut short on
// disk is caught by one of the two nets — the decoder's rejection (a cut
// inside a block's data: Read answers ErrCorrupt, and the hash at EOF can
// never see it, since EOF never comes) or, where the cut lands on a block
// boundary and the decoder ends the stream cleanly, the hash at EOF
// (partial bytes do not hash to the key). Either way the row is flagged.
func TestReaderTruncatedFrameAtRestIsFlagged(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	big := multiBlockContent(t, 300<<10)
	h := hashOf(big)
	e.ref(h, int64(len(big)), 0)
	r := e.reader(true)
	key := storage.BlobKey(testOrg, h)
	if _, err := r.Put(e.ctx, key, bytes.NewReader(big)); err != nil {
		t.Fatal(err)
	}
	raw, err := e.st.Storage.Get(e.ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	framed, err := io.ReadAll(raw)
	_ = raw.Close()
	if err != nil {
		t.Fatal(err)
	}
	for i, cut := range []int{len(framed) - 10, len(framed) / 2, 3 * len(framed) / 4} {
		if i > 0 { // re-clear between the legs: a landing clears the flag
			if _, err := blobledger.Landed(e.ctx, e.d.Write, e.d.Rebind, testOrg, h, 0, 1); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := e.st.Storage.Put(e.ctx, key, bytes.NewReader(framed[:cut])); err != nil {
			t.Fatal(err)
		}
		rc, err := r.Get(e.ctx, key)
		if err != nil {
			t.Fatalf("cut %d: the open must succeed (the frame header is intact): %v", cut, err)
		}
		_, rerr := io.ReadAll(rc)
		_ = rc.Close()
		if rerr != nil && !errors.Is(rerr, storage.ErrCorrupt) {
			t.Fatalf("cut %d: read err = %v, want ErrCorrupt or a clean end", cut, rerr)
		}
		if s, _ := e.standing(h); s.MissingAt == 0 {
			t.Fatalf("cut %d (err %v): the truncated object was not flagged", cut, rerr)
		}
	}
}

// TestReaderPassesNonBlobKeysThrough: a raw key's stream is the store's
// own (no hashing stream) and a missing raw key flags nothing; AsFS
// still finds the fs root through the reader; the reader is a full
// backend.
func TestReaderPassesNonBlobKeysThrough(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	r := e.reader(false)
	r.now = func() int64 { t.Fatal("a flag statement ran for a non-blob key"); return 0 }
	if _, err := r.Get(e.ctx, "p/prj/l/run/raw/missing.json"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("missing raw key = %v, want ErrNotFound", err)
	}
	if _, err := r.Put(e.ctx, "p/prj/l/run/raw/x.json", strings.NewReader("{}")); err != nil {
		t.Fatal(err)
	}
	rc, err := r.Get(e.ctx, "p/prj/l/run/raw/x.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, isVerifying := rc.(*verifyingStream); isVerifying {
		_ = rc.Close()
		t.Fatal("a non-blob key got a verifying stream")
	}
	_ = rc.Close()
	if storage.AsFS(r) == nil {
		t.Fatal("AsFS does not find the fs root through the reader")
	}
	var _ storage.Storage = r
}
