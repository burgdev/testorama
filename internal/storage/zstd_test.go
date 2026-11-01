package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	// PutIfAbsent reports presence and stays hash-stable.
	obj2, existed, err := c.PutIfAbsent(ctx, obj.Key, bytes.NewReader(orig))
	if err != nil || !existed {
		t.Fatalf("put-if-absent: existed=%v err=%v", existed, err)
	}
	if obj2.Hash != hashOfB(orig) {
		t.Fatal("put-if-absent hash must address uncompressed bytes")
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
