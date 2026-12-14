package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// blobKeyOf builds the logical blob key for content, mirroring ingest's
// blobKey (blobs/{sha256}) — the key every caller outside this package uses.
func blobKeyOf(t *testing.T, content string) string {
	t.Helper()
	return "blobs/" + sha256Hex([]byte(content))
}

// wantShardPath returns the expected on-disk path of a blob key.
func wantShardPath(root, key string) string {
	h := strings.TrimPrefix(key, blobsPrefix)
	return filepath.Join(root, blobsPrefix, h[:2], h)
}

// TestFSBlobFanoutOnDisk pins the fanout layout: a blob put under its
// logical key blobs/{hash} lands at blobs/{hash[:2]}/{hash} on disk, never
// flat, and every read path (Get/Exists) resolves through the logical key.
func TestFSBlobFanoutOnDisk(t *testing.T) {
	root := t.TempDir()
	s, err := NewFS(root)
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	// Two contents whose hashes start with different hex chars would land
	// in different shards; assert per-blob regardless (hash prefix is
	// content-derived, so we check each key's own fanout).
	for _, content := range []string{"fanout-a", "fanout-b", "fanout-c"} {
		key := blobKeyOf(t, content)
		if _, err := s.Put(ctx, key, strings.NewReader(content)); err != nil {
			t.Fatalf("put %s: %v", key, err)
		}
		dst := wantShardPath(root, key)
		if b, err := os.ReadFile(dst); err != nil || string(b) != content { //nolint:gosec // G304: the test's own storage root (a t.TempDir()) joined with the sharded path of a key the test itself stored (fix-lint-gosec, R-LG-4)
			t.Errorf("on-disk %s = (%q, %v), want content at sharded path", dst, b, err)
		}
		if _, err := os.Stat(filepath.Join(root, key)); !os.IsNotExist(err) {
			t.Errorf("flat path %s exists (must be sharded)", filepath.Join(root, key))
		}
		rc, err := s.Get(ctx, key)
		if err != nil {
			t.Fatalf("get %s: %v", key, err)
		}
		got, _ := io.ReadAll(rc)
		_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
		if string(got) != content {
			t.Errorf("round-trip = %q, want %q", got, content)
		}
		if ok, err := s.Exists(ctx, key); err != nil || !ok {
			t.Errorf("exists(%s) = %v err=%v", key, ok, err)
		}
	}
	// Shard directories are exactly 2-hex leaves under blobs/.
	entries, err := os.ReadDir(filepath.Join(root, blobsPrefix))
	if err != nil {
		t.Fatalf("read blobs/: %v", err)
	}
	for _, e := range entries {
		if !e.IsDir() || len(e.Name()) != 2 || !isLowerHex(e.Name()) {
			t.Errorf("blobs/ entry %q is not a 2-hex shard dir", e.Name())
		}
	}
}

// TestFSBlobListFlattensShards verifies List collapses the fanout back to
// flat logical keys (the GC sweep and rebuild scans see one namespace),
// while non-blob keys pass through untouched.
func TestFSBlobListFlattensShards(t *testing.T) {
	s, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	var want []string
	for _, content := range []string{"list-1", "list-2", "list-3", "list-4"} {
		key := blobKeyOf(t, content)
		if _, err := s.Put(ctx, key, strings.NewReader(content)); err != nil {
			t.Fatalf("put: %v", err)
		}
		want = append(want, key)
	}
	sort.Strings(want)
	if _, err := s.Put(ctx, "p/prj/l/run1/raw/x.json", strings.NewReader("{}")); err != nil {
		t.Fatalf("put raw: %v", err)
	}
	if _, err := s.Put(ctx, blobsPrefix+"not-a-hash.txt", strings.NewReader("stray")); err != nil {
		t.Fatalf("put stray: %v", err)
	}

	objs, err := s.List(ctx, blobsPrefix)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	var got []string
	for _, o := range objs {
		got = append(got, o.Key)
		if strings.Count(o.Key, "/") != 1 {
			t.Errorf("key %q is not flat", o.Key)
		}
	}
	sort.Strings(got)
	wantWithStray := append(append([]string{}, want...), blobsPrefix+"not-a-hash.txt")
	sort.Strings(wantWithStray)
	if len(got) != len(wantWithStray) {
		t.Fatalf("list(blobs/) = %v, want %v", got, wantWithStray)
	}
	for i := range got {
		if got[i] != wantWithStray[i] {
			t.Fatalf("list(blobs/) = %v, want %v", got, wantWithStray)
		}
	}

	// Whole-tree list keeps non-blob trees 1:1 alongside flat blob keys.
	all, err := s.List(ctx, "")
	if err != nil {
		t.Fatalf("list(all): %v", err)
	}
	var sawRaw, sawBlob bool
	for _, o := range all {
		if o.Key == "p/prj/l/run1/raw/x.json" {
			sawRaw = true
		}
		if o.Key == want[0] {
			sawBlob = true
		}
	}
	if !sawRaw || !sawBlob {
		t.Errorf("list(all) missing entries: raw=%v blob=%v", sawRaw, sawBlob)
	}
}

// TestFSBlobListShardPrefix: the shard prefix IS the hash prefix, so listing
// a shard directory returns flat keys that still carry the requested prefix
// (prefix containment survives flattening).
func TestFSBlobListShardPrefix(t *testing.T) {
	s, err := NewFS(t.TempDir())
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	key := blobKeyOf(t, "shard-prefix")
	if _, err := s.Put(ctx, key, strings.NewReader("shard-prefix")); err != nil {
		t.Fatalf("put: %v", err)
	}
	shard := strings.TrimPrefix(key, blobsPrefix)[:2]
	objs, err := s.List(ctx, blobsPrefix+shard)
	if err != nil {
		t.Fatalf("list shard: %v", err)
	}
	if len(objs) != 1 || objs[0].Key != key {
		t.Fatalf("list(blobs/%s) = %+v, want [%s]", shard, objs, key)
	}
	if !strings.HasPrefix(objs[0].Key, blobsPrefix+shard) {
		t.Errorf("flattened key %q lost its prefix %q", objs[0].Key, blobsPrefix+shard)
	}
}

// TestFSLegacyFlatBlobIsAbsent pins the no-compat contract: a blob planted
// flat (pre-fanout layout) is treated as absent — re-stored sharded on the
// next put-if-absent — and never surfaces in List (reporting it would be a
// lie: Get/Delete resolve it to the sharded path).
func TestFSLegacyFlatBlobIsAbsent(t *testing.T) {
	root := t.TempDir()
	s, err := NewFS(root)
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	content := "legacy-flat"
	key := blobKeyOf(t, content)
	if err := os.MkdirAll(filepath.Join(root, blobsPrefix), 0o750); err != nil {
		t.Fatalf("mkdir blobs: %v", err)
	}
	flat := filepath.Join(root, key)
	if err := os.WriteFile(flat, []byte(content), 0o600); err != nil {
		t.Fatalf("plant flat blob: %v", err)
	}

	if ok, err := s.Exists(ctx, key); err != nil || ok {
		t.Errorf("exists(flat legacy) = %v err=%v, want false", ok, err)
	}
	if _, err := s.Get(ctx, key); !errors.Is(err, ErrNotFound) {
		t.Errorf("get(flat legacy) = %v, want ErrNotFound", err)
	}
	obj, existed, err := s.PutIfAbsent(ctx, key, strings.NewReader(content))
	if err != nil {
		t.Fatalf("put-if-absent: %v", err)
	}
	if existed {
		t.Errorf("put-if-absent over legacy flat blob: existed = true, want false")
	}
	if obj.Hash != strings.TrimPrefix(key, blobsPrefix) {
		t.Errorf("hash = %s, want %s", obj.Hash, strings.TrimPrefix(key, blobsPrefix))
	}
	// Stored sharded; the flat stray stays untouched but invisible.
	if b, err := os.ReadFile(wantShardPath(root, key)); err != nil || string(b) != content {
		t.Errorf("sharded copy = (%q, %v), want content", b, err)
	}
	objs, err := s.List(ctx, blobsPrefix)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(objs) != 1 || objs[0].Key != key {
		t.Errorf("list = %+v, want only [%s] (flat stray invisible)", objs, key)
	}
}

// TestFSBlobDedupAndRepairSharded: put-if-absent keeps its unconditional
// rename-overwrite repair semantics through the fanout — presence is
// reported, never trusted, and a corrupt sharded blob is restored.
func TestFSBlobDedupAndRepairSharded(t *testing.T) {
	root := t.TempDir()
	s, err := NewFS(root)
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	content := "dedup-me"
	key := blobKeyOf(t, content)

	if _, existed, err := s.PutIfAbsent(ctx, key, strings.NewReader(content)); err != nil || existed {
		t.Fatalf("first put-if-absent: existed=%v err=%v, want false", existed, err)
	}
	// Dedup: same content again reports present, keyed on the hash (one
	// logical key → one sharded file).
	if _, existed, err := s.PutIfAbsent(ctx, key, strings.NewReader(content)); err != nil || !existed {
		t.Fatalf("second put-if-absent: existed=%v err=%v, want true", existed, err)
	}
	// Corrupt the sharded object on disk; put-if-absent must repair it.
	if err := os.WriteFile(wantShardPath(root, key), []byte("CORRUPT"), 0o600); err != nil {
		t.Fatalf("corrupt: %v", err)
	}
	if _, existed, err := s.PutIfAbsent(ctx, key, strings.NewReader(content)); err != nil || !existed {
		t.Fatalf("repair put-if-absent: existed=%v err=%v, want true", existed, err)
	}
	rc, err := s.Get(ctx, key)
	if err != nil {
		t.Fatalf("get after repair: %v", err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
	if string(got) != content {
		t.Errorf("after repair = %q, want %q", got, content)
	}
	// Exactly one file in the shard leaf.
	shardDir := filepath.Dir(wantShardPath(root, key))
	entries, err := os.ReadDir(shardDir)
	if err != nil {
		t.Fatalf("read shard: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("shard dir has %d files, want 1 (dedup)", len(entries))
	}
}

// TestFSBlobTraversalRejected: traversal stays impossible at the interface
// boundary — including keys crafted to look like shard paths — and nothing
// ever lands outside the root.
func TestFSBlobTraversalRejected(t *testing.T) {
	root := t.TempDir()
	s, err := NewFS(root)
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	h := sha256Hex([]byte("traversal"))
	bad := []string{
		"../" + blobsPrefix + h,
		blobsPrefix + "../" + h,
		blobsPrefix + h[:2] + "/../../" + h,
		blobsPrefix + h + "/../" + h,
		"/" + blobsPrefix + h,
		blobsPrefix + h[:2] + "/" + h + "/../" + h,
	}
	for _, key := range bad {
		if _, err := s.Put(ctx, key, strings.NewReader("x")); err == nil {
			t.Errorf("put(%q) accepted", key)
		}
		if _, err := s.Get(ctx, key); err == nil {
			t.Errorf("get(%q) accepted", key)
		}
		if ok, err := s.Exists(ctx, key); err == nil && ok {
			t.Errorf("exists(%q) = true", key)
		}
	}
	// Nothing outside the root's blobs namespace was created.
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), blobsPrefix)); !os.IsNotExist(err) {
		t.Errorf("blob dir created outside root")
	}
	// A well-formed blob key still works after the rejects.
	key := blobsPrefix + h
	if _, err := s.Put(ctx, key, strings.NewReader("traversal")); err != nil {
		t.Fatalf("put good blob key: %v", err)
	}
}

// TestFSDeletePrefixPrunesShardDirs: manual-delete hygiene empties the
// shard leaves along with blobs/ itself instead of leaving 256 empty dirs.
func TestFSDeletePrefixPrunesShardDirs(t *testing.T) {
	root := t.TempDir()
	s, err := NewFS(root)
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	ctx := context.Background()
	for _, content := range []string{"prune-1", "prune-2", "prune-3"} {
		if _, err := s.Put(ctx, blobKeyOf(t, content), strings.NewReader(content)); err != nil {
			t.Fatalf("put: %v", err)
		}
	}
	n, err := s.DeletePrefix(ctx, blobsPrefix)
	if err != nil {
		t.Fatalf("delete prefix: %v", err)
	}
	if n != 3 {
		t.Errorf("deleted %d, want 3", n)
	}
	blobsDir := filepath.Join(root, blobsPrefix)
	if entries, err := os.ReadDir(blobsDir); err == nil && len(entries) > 0 {
		t.Errorf("blobs/ still has %d entries after DeletePrefix", len(entries))
	} else if !os.IsNotExist(err) {
		t.Errorf("blobs/ state after prune: %v", err)
	}
	// The store keeps working afterwards (shard dirs re-created on demand).
	key := blobKeyOf(t, "prune-4")
	if _, err := s.Put(ctx, key, strings.NewReader("prune-4")); err != nil {
		t.Fatalf("put after prune: %v", err)
	}
	if ok, err := s.Exists(ctx, key); err != nil || !ok {
		t.Errorf("exists after prune = %v err=%v", ok, err)
	}
}

// TestCompressedFSBlobSharding: the zstd wrapper (default-on) is key
// transparent — blobs put through it land sharded, dedup reports presence,
// and Get decompresses through the logical key.
func TestCompressedFSBlobSharding(t *testing.T) {
	root := t.TempDir()
	inner, err := NewFS(root)
	if err != nil {
		t.Fatalf("new fs: %v", err)
	}
	s, err := NewCompressed(inner, DefaultCompression())
	if err != nil {
		t.Fatalf("new compressed: %v", err)
	}
	ctx := context.Background()
	content := "compressible " + strings.Repeat("shard ", 64)
	key := blobKeyOf(t, content)

	if _, existed, err := s.PutIfAbsent(ctx, key, strings.NewReader(content)); err != nil || existed {
		t.Fatalf("first put-if-absent: existed=%v err=%v", existed, err)
	}
	if _, existed, err := s.PutIfAbsent(ctx, key, strings.NewReader(content)); err != nil || !existed {
		t.Fatalf("dedup put-if-absent: existed=%v err=%v, want true", existed, err)
	}
	if _, err := os.Stat(wantShardPath(root, key)); err != nil {
		t.Errorf("sharded object missing: %v", err)
	}
	rc, err := s.Get(ctx, key)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close() // a read-side close of a store object the test read to its end: no reader for its error (fix-lint-gosec, R-LG-2)
	if err != nil || string(got) != content {
		t.Errorf("round-trip = (%q err=%v), want original content", got, err)
	}
}
