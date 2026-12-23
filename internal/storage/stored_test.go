package storage

// The stored capability's pins (openspec add-ingest-batch-packs, design §9):
// P1 — PutStored is byte-exact through Compressed, GetRange returns exactly
// the range on fs, a range past the end answers ErrNotFound, and the
// fallback slices a plain store correctly; its mutant M1 routes PutStored
// through the framing Put and reds the first clause. runStoredConformance
// is the conformance suite's ranged block, run on every backend that
// carries the capability (fs here, Garage in s3_garage_test.go).

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

// conformancePack is the ranged block's object: 384 bytes of a repeated
// pattern — compressible, so a write that framed it would not equal it.
var conformancePack = bytes.Repeat([]byte("0123456789abcdef"), 24)

// runStoredConformance is the conformance suite's ranged block: one
// byte-exact write, the range reads (the first six bytes among them: the
// ranged read never un-frames, so a wrapper that framed the write would
// hand back its own magic there), the two misses (a missing object; a
// range the object's size does not contain, at and past its end), the
// usage errors (never a miss), and the miss after a delete. The block
// costs ONE Put and FOUR GetRange requests and no probe: a request-
// counting leg over the suite adds exactly those.
func runStoredConformance(t *testing.T, s Stored) {
	t.Helper()
	ctx := context.Background()
	const key = "conformance/pack.bin"
	payload := conformancePack
	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("pre-clean: %v", err)
	}

	obj, err := s.PutStored(ctx, key, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("put stored: %v", err)
	}
	if obj.Size != int64(len(payload)) || obj.Hash != sha256Hex(payload) {
		t.Errorf("put stored = size %d hash %s, want the stored bytes' %d %s", obj.Size, obj.Hash, len(payload), sha256Hex(payload))
	}
	// Byte-exact at offset 0, and exactly the range in the middle.
	if got, err := s.GetRange(ctx, key, 0, 6); err != nil || !bytes.Equal(got, payload[:6]) {
		t.Errorf("range [0,6) = %q err=%v, want the payload's first six bytes %q (a framed write shows its own magic here)", got, err, payload[:6])
	}
	if got, err := s.GetRange(ctx, key, 10, 50); err != nil || !bytes.Equal(got, payload[10:60]) {
		t.Errorf("range [10,60) err=%v equal=%v, want exactly payload[10:60]", err, bytes.Equal(got, payload[10:60]))
	}
	if got, err := s.GetRange(ctx, key, 0, int64(len(payload))); err != nil || !bytes.Equal(got, payload) {
		t.Errorf("the whole object by range err=%v equal=%v, want the payload", err, bytes.Equal(got, payload))
	}
	// A missing object is a miss.
	if _, err := s.GetRange(ctx, "conformance/missing.bin", 0, 4); !errors.Is(err, ErrNotFound) {
		t.Errorf("range on a missing object = %v, want ErrNotFound", err)
	}
	// A range the object's size does not contain is a miss: one past the
	// end, straddling it, and starting at it.
	for _, r := range [][2]int64{{int64(len(payload)) - 4, 8}, {int64(len(payload)), 1}, {int64(len(payload)) + 10, 4}} {
		if _, err := s.GetRange(ctx, key, r[0], r[1]); !errors.Is(err, ErrNotFound) {
			t.Errorf("range [%d,%d) past the end = %v, want ErrNotFound", r[0], r[0]+r[1], err)
		}
	}
	// A malformed request is a usage error, never a miss.
	for _, r := range [][2]int64{{-1, 4}, {0, 0}, {4, -1}, {int64(1) << 62, int64(1) << 62}} {
		if _, err := s.GetRange(ctx, key, r[0], r[1]); err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("range [%d,+%d) = %v, want a usage error that is not ErrNotFound", r[0], r[1], err)
		}
	}
	// Through the transparent view the object reads back whole.
	rc, err := s.Get(ctx, key)
	if err != nil {
		t.Fatalf("get after put stored: %v", err)
	}
	whole, rerr := io.ReadAll(rc)
	_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
	if rerr != nil || !bytes.Equal(whole, payload) {
		t.Fatalf("whole read = %d bytes err=%v, want the payload", len(whole), rerr)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetRange(ctx, key, 0, 4); !errors.Is(err, ErrNotFound) {
		t.Errorf("range after delete = %v, want ErrNotFound", err)
	}
}

// TestP1StoredByteExactThroughCompressed: the pack's side door. Through
// the transparent compression layer PutStored lands the ORIGINAL bytes
// (no TZST1 head, no zstd stream) where the layer's own Put frames, and
// GetRange returns exactly the range — the first six bytes included —
// with the misses answering ErrNotFound. M1 (PutStored routed through
// the framing Put) reds the first clause: the stored object grows a head.
func TestP1StoredByteExactThroughCompressed(t *testing.T) {
	c, inner, _ := newCompressedFS(t)
	ctx := context.Background()
	payload := testContent(4096, 'p')
	const key = "p/demo/l/run_01/packs/0123456789abcdef0123456789abcdef.tpk"

	obj, err := c.PutStored(ctx, key, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("put stored: %v", err)
	}
	if obj.Hash != hashOfB(payload) || obj.Size != int64(len(payload)) {
		t.Fatalf("put stored = hash %s size %d, want the STORED bytes' %s %d", obj.Hash, obj.Size, hashOfB(payload), len(payload))
	}
	// Byte-exact on the backend below: the inner object IS the payload.
	stored := getBytes(t, inner, key)
	if !bytes.Equal(stored, payload) {
		t.Fatalf("PutStored through Compressed must land the original bytes byte-exact: stored %d bytes, head %q (M1: routed through the framing Put)", len(stored), stored[:min(9, len(stored))])
	}
	if bytes.HasPrefix(stored, zstdFrameMagic) {
		t.Fatal("a pack must not carry the transparent layer's frame magic")
	}
	// Control: the layer's own Put frames the same bytes.
	if _, err := c.Put(ctx, "p/demo/l/run_01/raw/control.bin", bytes.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	if framed := getBytes(t, inner, "p/demo/l/run_01/raw/control.bin"); !bytes.HasPrefix(framed, zstdFrameMagic) {
		t.Fatal("control: the layer's Put must frame (the pin's witness that the side door is a different path)")
	}
	// Exactly the range, through the layer.
	if got, err := c.GetRange(ctx, key, 0, 6); err != nil || !bytes.Equal(got, payload[:6]) {
		t.Fatalf("range [0,6) = %q err=%v, want %q", got, err, payload[:6])
	}
	if got, err := c.GetRange(ctx, key, 1000, 2048); err != nil || !bytes.Equal(got, payload[1000:3048]) {
		t.Fatalf("range [1000,3048) err=%v equal=%v", err, bytes.Equal(got, payload[1000:3048]))
	}
	// The misses.
	for _, r := range [][2]int64{{int64(len(payload)) - 1, 2}, {int64(len(payload)), 1}} {
		if _, err := c.GetRange(ctx, key, r[0], r[1]); !errors.Is(err, ErrNotFound) {
			t.Errorf("range [%d,+%d) past the end = %v, want ErrNotFound", r[0], r[1], err)
		}
	}
	if _, err := c.GetRange(ctx, "p/demo/l/run_01/packs/missing.tpk", 0, 6); !errors.Is(err, ErrNotFound) {
		t.Errorf("range on a missing pack = %v, want ErrNotFound", err)
	}
	// The whole-object read through the layer passes the pack through
	// untouched (its magic is not TZST1): an unadapted reader of the pack
	// KEY sees the pack's own bytes, never a stripped or decoded view.
	if whole := getBytes(t, c, key); !bytes.Equal(whole, payload) {
		t.Fatal("the pack object must pass through the transparent layer byte-identical")
	}
	// The capability resolves through the layer.
	if st, ok := AsStored(c); !ok || st != Stored(c) {
		t.Fatalf("AsStored(Compressed) = %T %v, want the layer itself", st, ok)
	}
	opts, ok := CompressionOf(c)
	if !ok || opts.Level != DefaultCompression().Level || !opts.Enabled {
		t.Fatalf("CompressionOf(Compressed) = %+v %v, want the layer's settings", opts, ok)
	}
}

// plainView hides a store's capability behind the base interface alone:
// the shape of a test double, or of a wrapper without Unwrap.
type plainView struct {
	Storage
}

// TestP1StoredFallbackSlicesAPlainStore: a Storage without the capability
// resolves to the fallback — AsStored says no, StoredOr answers — and the
// fallback is correct: a range is exactly the range, a short object is a
// miss, a missing object is a miss. Over a framing layer seen plain, the
// fallback writes framed and reads un-framed: the SAME original bytes
// come back, which is all a fake needs (never a real backend's path).
func TestP1StoredFallbackSlicesAPlainStore(t *testing.T) {
	ctx := context.Background()
	payload := testContent(300, 'f')

	plainFS, err := NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	hidden := plainView{plainFS}
	if _, ok := AsStored(hidden); ok {
		t.Fatal("a plain view must not resolve to the capability")
	}
	fb := StoredOr(hidden)
	if _, ok := fb.(fallbackStored); !ok {
		t.Fatalf("StoredOr(plain) = %T, want the fallback", fb)
	}
	const key = "p/demo/l/run_02/packs/fedcba9876543210fedcba9876543210.tpk"
	if _, err := fb.PutStored(ctx, key, bytes.NewReader(payload)); err != nil {
		t.Fatalf("put stored (fallback): %v", err)
	}
	if got, err := fb.GetRange(ctx, key, 5, 10); err != nil || !bytes.Equal(got, payload[5:15]) {
		t.Fatalf("fallback range [5,15) = %q err=%v", got, err)
	}
	if got, err := fb.GetRange(ctx, key, 290, 10); err != nil || !bytes.Equal(got, payload[290:300]) {
		t.Fatalf("fallback range to the end = %q err=%v", got, err)
	}
	if _, err := fb.GetRange(ctx, key, 295, 10); !errors.Is(err, ErrNotFound) {
		t.Errorf("fallback range past the end = %v, want ErrNotFound", err)
	}
	if _, err := fb.GetRange(ctx, "p/demo/l/run_02/packs/none.tpk", 0, 4); !errors.Is(err, ErrNotFound) {
		t.Errorf("fallback range on a missing object = %v, want ErrNotFound", err)
	}
	if _, err := fb.GetRange(ctx, key, -1, 4); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("fallback malformed range = %v, want a usage error", err)
	}

	// The same fallback over a framing layer seen plain: framed below,
	// un-framed above, the original bytes either way.
	c, _, _ := newCompressedFS(t)
	fbc := StoredOr(plainView{c})
	const key2 = "p/demo/l/run_03/packs/0123456789abcdef0123456789abcdef.tpk"
	if _, err := fbc.PutStored(ctx, key2, bytes.NewReader(payload)); err != nil {
		t.Fatalf("put stored (fallback over the layer): %v", err)
	}
	if got, err := fbc.GetRange(ctx, key2, 7, 20); err != nil || !bytes.Equal(got, payload[7:27]) {
		t.Fatalf("fallback over the layer: range [7,27) = %q err=%v", got, err)
	}
	if _, ok := CompressionOf(plainView{c}); ok {
		t.Fatal("CompressionOf must not see through a plain view (no Unwrap)")
	}
}

// TestFSGetRangeIsOneReadAtAnOffset pins the fs backend's own clause on a
// file written by hand: the bytes come from the offset, not from a whole
// read, and a directory or a vanished file is told from a range miss.
func TestFSGetRangeIsOneReadAtAnOffset(t *testing.T) {
	ctx := context.Background()
	s, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Put(ctx, "p/demo/l/r/packs/x.tpk", strings.NewReader("abcdefghij")); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRange(ctx, "p/demo/l/r/packs/x.tpk", 3, 4)
	if err != nil || string(got) != "defg" {
		t.Fatalf("GetRange(3,4) = %q err=%v, want \"defg\"", got, err)
	}
	// A cancelled context is itself, never a miss.
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := s.GetRange(cctx, "p/demo/l/r/packs/x.tpk", 0, 4); !errors.Is(err, context.Canceled) {
		t.Fatalf("GetRange under a cancelled context = %v, want context.Canceled", err)
	}
	// The range check runs before any filesystem access.
	if _, err := s.GetRange(ctx, "../escape", 0, 4); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("GetRange on a traversal key = %v, want the key error", err)
	}
}
