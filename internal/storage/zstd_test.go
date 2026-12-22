package storage

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"path/filepath"
	"testing"
)

func testContent(n int, seed byte) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = seed + byte(i%25)
	}
	return out
}

func newCompressedFS(t *testing.T) (*Compressed, *FS, string) {
	t.Helper()
	dir := t.TempDir()
	inner, err := NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewCompressed(inner, DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	return c, inner, dir
}

func hashOfB(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func getBytes(t *testing.T, s Storage, key string) []byte {
	t.Helper()
	rc, err := s.Get(context.Background(), key)
	if err != nil {
		t.Fatalf("get %q: %v", key, err)
	}
	defer rc.Close()
	b, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("read %q: %v", key, err)
	}
	return b
}

// Spec 03 "Compressed round-trip": JSON-ish content compresses, fetched
// bytes equal the original, the stored object is framed zstd, and the
// object hash addresses the UNCOMPRESSED bytes.
func TestCompressedRoundtrip(t *testing.T) {
	c, inner, _ := newCompressedFS(t)
	ctx := context.Background()
	orig := bytes.Repeat([]byte(`{"name":"login","status":"passed","steps":[1,2,3]}`), 200)

	obj, err := c.Put(ctx, "blobs/"+hashOfB(orig), bytes.NewReader(orig))
	if err != nil {
		t.Fatal(err)
	}
	if obj.Hash != hashOfB(orig) {
		t.Fatalf("hash must address uncompressed bytes: %s != %s", obj.Hash, hashOfB(orig))
	}
	if got := getBytes(t, c, obj.Key); !bytes.Equal(got, orig) {
		t.Fatal("round-trip mismatch")
	}
	// Stored bytes are framed zstd and actually smaller.
	raw := getBytes(t, inner, obj.Key)
	if !bytes.HasPrefix(raw, zstdFrameMagic) {
		t.Fatal("stored object must carry the zstd frame magic")
	}
	if int64(len(raw)) >= int64(len(orig)) {
		t.Fatalf("compressible content must shrink: stored=%d orig=%d", len(raw), len(orig))
	}
	// A re-put stays hash-stable (the hash addresses uncompressed bytes).
	obj2, err := c.Put(ctx, obj.Key, bytes.NewReader(orig))
	if err != nil {
		t.Fatalf("re-put: %v", err)
	}
	if obj2.Hash != hashOfB(orig) {
		t.Fatal("re-put hash must address uncompressed bytes")
	}
}

// Spec 03 "Media skipped": already-compressed media is stored byte-identical.
func TestCompressedSkipList(t *testing.T) {
	c, inner, _ := newCompressedFS(t)
	ctx := context.Background()
	cases := map[string][]byte{
		"png":   append([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}, testContent(512, 'x')...),
		"jpeg":  append([]byte{0xFF, 0xD8, 0xFF, 0xE0}, testContent(512, 'x')...),
		"webp":  append([]byte("RIFF\x00\x00\x00\x00WEBP"), testContent(512, 'x')...),
		"mp4":   append([]byte("\x00\x00\x00\x20ftypisom"), testContent(512, 'x')...),
		"webm":  append([]byte{0x1A, 0x45, 0xDF, 0xA3}, testContent(512, 'x')...),
		"zip":   append([]byte("PK\x03\x04"), testContent(512, 'x')...),
		"pdf":   append([]byte("%PDF-1.7\n"), testContent(512, 'x')...),
		"woff2": append([]byte("wOF2"), testContent(512, 'x')...),
		"zstd":  append([]byte{0x28, 0xB5, 0x2F, 0xFD}, testContent(512, 'x')...),
	}
	for name, content := range cases {
		key := "blobs/" + name
		obj, err := c.Put(ctx, key, bytes.NewReader(content))
		if err != nil {
			t.Fatalf("%s: put: %v", name, err)
		}
		if obj.Hash != hashOfB(content) {
			t.Fatalf("%s: skip path hash must be the raw content hash", name)
		}
		stored := getBytes(t, inner, key)
		if !bytes.Equal(stored, content) {
			t.Fatalf("%s: skip-listed media must be stored byte-identical", name)
		}
		if got := getBytes(t, c, key); !bytes.Equal(got, content) {
			t.Fatalf("%s: read-back mismatch", name)
		}
	}
}

// Objects written before compression existed (plain bytes under the inner
// backend) pass through uncompressed on Get.
func TestCompressedGetLegacyObject(t *testing.T) {
	c, inner, _ := newCompressedFS(t)
	ctx := context.Background()
	plain := []byte("plain legacy object, no frame")
	if _, err := inner.Put(ctx, "blobs/legacy", bytes.NewReader(plain)); err != nil {
		t.Fatal(err)
	}
	if got := getBytes(t, c, "blobs/legacy"); !bytes.Equal(got, plain) {
		t.Fatal("legacy object must pass through unchanged")
	}
}

// Header-collision guard (add-storage-ops review): a user file whose
// first bytes literally spell "TZST1" is stored uncompressed (the
// skip-list "testorama" entry) — Get must NOT strip the 5-byte prefix
// and zstd-decode the remainder. The frame sniff requires the raw zstd
// magic after "TZST1" before treating an object as framed, so such
// files round-trip byte-identical end to end.
func TestCompressedTZST1PrefixPassthrough(t *testing.T) {
	c, inner, _ := newCompressedFS(t)
	ctx := context.Background()
	junk := testContent(2048, 'a')
	cases := map[string][]byte{
		// 5 magic bytes + non-zstd payload (the reviewed bug).
		"text after magic": append([]byte("TZST1"), junk...),
		// 5 magic bytes + exactly 4 non-magic bytes, then payload.
		"wrong follow magic": append(append([]byte("TZST1"), 'X', 'Y', 'Z', 'W'), junk...),
		// Bare magic: shorter than the 9-byte framed header sniff.
		"magic only":   []byte("TZST1"),
		"magic almost": []byte("TZST1abc"),
	}
	for name, content := range cases {
		key := "blobs/tzst1-" + name
		obj, err := c.Put(ctx, key, bytes.NewReader(content))
		if err != nil {
			t.Fatalf("%s: put: %v", name, err)
		}
		if obj.Hash != hashOfB(content) {
			t.Fatalf("%s: skip path hash must be the raw content hash", name)
		}
		// Stored uncompressed, byte-identical (skip-list hit on the prefix).
		if stored := getBytes(t, inner, key); !bytes.Equal(stored, content) {
			t.Fatalf("%s: TZST1-prefixed user file must be stored byte-identical", name)
		}
		// Get returns ALL bytes, prefix included — no strip, no decode.
		if got := getBytes(t, c, key); !bytes.Equal(got, content) {
			t.Fatalf("%s: round-trip corrupted the TZST1-prefixed file: got %d bytes, want %d",
				name, len(got), len(content))
		}
	}
}

// A short object (< frame magic length) and an empty object survive.
func TestCompressedTinyObjects(t *testing.T) {
	c, _, _ := newCompressedFS(t)
	ctx := context.Background()
	for _, in := range [][]byte{[]byte("ab"), {}} {
		obj, err := c.Put(ctx, "blobs/tiny-"+string(in), bytes.NewReader(in))
		if err != nil {
			t.Fatalf("put %q: %v", in, err)
		}
		if got := getBytes(t, c, obj.Key); !bytes.Equal(got, in) {
			t.Fatalf("tiny round-trip mismatch for %q", in)
		}
	}
}

func TestCompressionFromEnv(t *testing.T) {
	t.Run("default on", func(t *testing.T) {
		opts, err := CompressionFromEnv()
		if err != nil || !opts.Enabled || opts.Level != 3 {
			t.Fatalf("defaults: %+v %v", opts, err)
		}
	})
	t.Run("off", func(t *testing.T) {
		t.Setenv("TESTORAMA_ZSTD", "off")
		opts, err := CompressionFromEnv()
		if err != nil || opts.Enabled {
			t.Fatalf("off: %+v %v", opts, err)
		}
	})
	t.Run("level", func(t *testing.T) {
		t.Setenv("TESTORAMA_ZSTD_LEVEL", "9")
		opts, err := CompressionFromEnv()
		if err != nil || opts.Level != 9 {
			t.Fatalf("level: %+v %v", opts, err)
		}
	})
	t.Run("skip builtin name", func(t *testing.T) {
		t.Setenv("TESTORAMA_ZSTD_SKIP", "png,zip")
		if _, err := CompressionFromEnv(); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("skip hex", func(t *testing.T) {
		t.Setenv("TESTORAMA_ZSTD_SKIP", "hex:1A45DFA3")
		opts, err := CompressionFromEnv()
		if err != nil || len(opts.extraSkip) != 1 {
			t.Fatalf("hex skip: %+v %v", opts, err)
		}
	})
	for _, tc := range []struct{ k, v string }{
		{"TESTORAMA_ZSTD", "sometimes"},
		{"TESTORAMA_ZSTD_LEVEL", "0"},
		{"TESTORAMA_ZSTD_LEVEL", "99"},
		{"TESTORAMA_ZSTD_SKIP", "mkv"},
		{"TESTORAMA_ZSTD_SKIP", "hex:zz"},
	} {
		t.Run("bad "+tc.k, func(t *testing.T) {
			t.Setenv(tc.k, tc.v)
			if _, err := CompressionFromEnv(); err == nil {
				t.Fatalf("%s=%s must fail loudly", tc.k, tc.v)
			}
		})
	}
}

// Open() wraps the resolved backend with the compression layer by default
// (spec 03), and TESTORAMA_ZSTD=off returns the bare backend.
func TestOpenWrapsCompression(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TESTORAMA_ZSTD", "")
	s, err := Open("fs://" + filepath.Join(dir, "a"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.(*Compressed); !ok {
		t.Fatalf("Open must wrap with compression by default, got %T", s)
	}
	// The wrapped store round-trips through the full Open path.
	ctx := context.Background()
	orig := testContent(4096, 'q')
	obj, err := s.Put(ctx, "blobs/x", bytes.NewReader(orig))
	if err != nil {
		t.Fatal(err)
	}
	if got := getBytes(t, s, obj.Key); !bytes.Equal(got, orig) {
		t.Fatal("round-trip mismatch through Open")
	}
	t.Setenv("TESTORAMA_ZSTD", "off")
	s2, err := Open("fs://" + filepath.Join(dir, "b"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s2.(*Compressed); ok {
		t.Fatal("off must disable the wrapper")
	}
	// Bad env fails Open loudly (boot-time validation).
	t.Setenv("TESTORAMA_ZSTD_LEVEL", "bogus")
	if _, err := Open("fs://" + filepath.Join(dir, "c")); err == nil {
		t.Fatal("malformed zstd env must fail Open")
	}
}

// Extra skip-list entries via env are honored at Put time.
func TestCompressionExtraSkip(t *testing.T) {
	dir := t.TempDir()
	inner, err := NewFS(filepath.Join(dir, "o"))
	if err != nil {
		t.Fatal(err)
	}
	opts := DefaultCompression()
	opts.extraSkip = [][]byte{[]byte("MKV\xA1")}
	c, err := NewCompressed(inner, opts)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	content := append([]byte("MKV\xA1"), testContent(2048, 'z')...)
	obj, err := c.Put(ctx, "blobs/mkv", bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	if stored := getBytes(t, inner, obj.Key); !bytes.Equal(stored, content) {
		t.Fatal("custom skip magic must store byte-identical")
	}
}

// --- the decoder's rejection is a verdict (openspec fix-storage-trust-registered-blobs, design §4) ---

// blipStorage is an fs backend whose Get answers a stream that fails with
// a transport error after a few bytes — the one class of read error that
// is no evidence about the object.
type blipStorage struct {
	*FS
	after int
}

func (b *blipStorage) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	rc, err := b.FS.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return &blipReader{rc: rc, after: b.after}, nil
}

type blipReader struct {
	rc    io.ReadCloser
	seen  int
	after int
}

func (b *blipReader) Read(p []byte) (int, error) {
	if b.seen >= b.after {
		return 0, errors.New("transport blip")
	}
	if len(p) > b.after-b.seen {
		p = p[:b.after-b.seen]
	}
	n, err := b.rc.Read(p)
	b.seen += n
	return n, err
}

func (b *blipReader) Close() error { return b.rc.Close() }

// corruptNthBlockType sets the n-th block's type to RESERVED in a framed
// object (the frame header's layout is walked: FHD, window descriptor,
// dictionary id, content size, then the block headers).
func corruptNthBlockType(t *testing.T, framed []byte, n int) []byte {
	t.Helper()
	b := append([]byte(nil), framed...)
	i := len(zstdFrameMagic) + len(rawZstdMagic)
	fhd := b[i]
	i++
	single := fhd&(1<<5) != 0
	if !single {
		i++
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
			b[i] = (b[i] & ^byte(6)) | 6
			return b
		}
		typ := (bh >> 1) & 3
		size := bh >> 3
		last := bh&1 != 0
		i += 3
		switch typ {
		case 0, 2:
			i += int(size)
		case 1:
			i++
		}
		if last {
			t.Fatalf("frame has only %d blocks", k+1)
		}
	}
}

// TestCompressedDecodeErrorsAreCorrupt: a frame header the decoder
// rejects is the OPEN's storage.ErrCorrupt; a block it rejects is the
// STREAM's ErrCorrupt; an error of the underlying stream passes through
// unmarked (a transport failure is no evidence).
func TestCompressedDecodeErrorsAreCorrupt(t *testing.T) {
	inner, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c, err := NewCompressed(inner, DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	big := make([]byte, 300<<10) // incompressible: several RAW blocks
	if _, err := rand.Read(big); err != nil {
		t.Fatal(err)
	}
	obj, err := c.Put(ctx, "blobs/multi", bytes.NewReader(big))
	if err != nil {
		t.Fatal(err)
	}
	raw := getBytes(t, inner, obj.Key)

	// At the open: the frame header's reserved bit.
	atOpen := append([]byte(nil), raw...)
	atOpen[len(zstdFrameMagic)+len(rawZstdMagic)] |= 1 << 3
	if _, err := inner.Put(ctx, obj.Key, bytes.NewReader(atOpen)); err != nil {
		t.Fatal(err)
	}
	rc, err := c.Get(ctx, obj.Key)
	if rc != nil || !errors.Is(err, ErrCorrupt) {
		t.Fatalf("open on a rejected header = (%v, %v), want ErrCorrupt", rc, err)
	}

	// In the stream: the second block's type is reserved.
	midStream := corruptNthBlockType(t, raw, 1)
	if _, err := inner.Put(ctx, obj.Key, bytes.NewReader(midStream)); err != nil {
		t.Fatal(err)
	}
	rc, err = c.Get(ctx, obj.Key)
	if err != nil {
		t.Fatalf("the open must succeed on an intact header: %v", err)
	}
	if _, err := io.ReadAll(rc); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("stream on a rejected block = %v, want ErrCorrupt", err)
	}
	_ = rc.Close()

	// A frame cut short at rest (the object ends mid-block).
	if _, err := inner.Put(ctx, obj.Key, bytes.NewReader(raw[:len(raw)-40])); err != nil {
		t.Fatal(err)
	}
	rc, err = c.Get(ctx, obj.Key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(rc); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("stream on a frame cut short at rest = %v, want ErrCorrupt", err)
	}
	_ = rc.Close()

	// A transport error mid-stream is NOT marked.
	if _, err := inner.Put(ctx, obj.Key, bytes.NewReader(raw)); err != nil {
		t.Fatal(err)
	}
	blip, err := NewCompressed(&blipStorage{FS: inner, after: 64}, DefaultCompression())
	if err != nil {
		t.Fatal(err)
	}
	rc, err = blip.Get(ctx, obj.Key)
	if err != nil {
		t.Fatal(err)
	}
	_, err = io.ReadAll(rc)
	_ = rc.Close()
	if err == nil || errors.Is(err, ErrCorrupt) {
		t.Fatalf("a transport error = %v, want it unmarked", err)
	}

	// The intact object round-trips again.
	if got := getBytes(t, c, obj.Key); !bytes.Equal(got, big) {
		t.Fatal("round-trip mismatch after the corruption legs")
	}
}
