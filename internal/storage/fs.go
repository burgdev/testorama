package storage

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// FS is the local-filesystem backend (default): data dir, atomic writes
// (tmp+rename), fsync on close; works on a bind-mounted volume (spec 03).
//
// Blob fanout: content-addressed blob keys (blobs/ + 64-hex sha256) are
// stored one level deep on disk, blobs/{hash[:2]}/{hash} — Docker-registry
// style, 256 leaf dirs, so rsync/tar/backup tooling never faces a
// million-entry directory (openspec add-fs-sharding). The LOGICAL key —
// what callers pass and what the attachments.ref column and the S3 backend
// (flat, no directory penalty) carry — stays blobs/{hash}. The mapping
// lives in exactly two functions below: path() (key → disk) and unshardKey
// (disk → key). No caller outside this file knows about the fanout.
type FS struct {
	root string
	// noFsync waives the per-object fsync for EPHEMERERAL workspaces
	// (offline scratch dirs whose lifetime is the process's): the
	// stage+rename atomicity stays — a reader never sees a partial
	// object — but crash durability is moot when the whole tree is
	// deleted on exit. Set only via NewFSEphemeral.
	noFsync bool
}

// NewFS returns a filesystem store rooted at dir (created if missing).
func NewFS(dir string) (*FS, error) {
	if dir == "" {
		return nil, fmt.Errorf("storage: fs URL needs a directory")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("storage: resolve %q: %w", dir, err)
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, fmt.Errorf("storage: create root %q: %w", abs, err)
	}
	return &FS{root: abs}, nil
}

// NewFSEphemeral is NewFS for a workspace whose lifetime is one
// process (openspec add-offline-report: the offline scratch dir):
// identical layout and per-object atomicity, no fsync-per-object —
// a 16k-results ingest otherwise spends minutes in fsyncs for a
// tree that is removed on exit anyway. Never for deployed storage
// (durability is the contract there).
func NewFSEphemeral(dir string) (*FS, error) {
	f, err := NewFS(dir)
	if err != nil {
		return nil, err
	}
	f.noFsync = true
	return f, nil
}

// Root returns the absolute data directory (disk-cap checks, manual delete).
func (f *FS) Root() string { return f.root }

// StagingDir reserves (and creates) a disposable staging plane as a
// directory under the root — a SIBLING of blobs/ and tmp/, never inside
// either: blob sweeps and Put's atomic-rename namespace must never see
// staging bytes. name must be one safe segment (no separators, no
// traversal — ValidateKey plus a single-segment check) and must not
// collide with the reserved namespaces. Callers own lifecycle: content
// here is raw, unaccounted, and swept by TTL (tus uploads,
// add-tus-uploads).
func (f *FS) StagingDir(name string) (string, error) {
	if err := ValidateKey(name); err != nil {
		return "", err
	}
	if strings.Contains(name, "/") || name == "tmp" || name == "blobs" {
		return "", fmt.Errorf("storage: staging dir %q must be a single unreserved segment", name)
	}
	dir := filepath.Join(f.root, name)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return "", fmt.Errorf("storage: create staging dir %q: %w", dir, err)
	}
	return dir, nil
}

// blobsPrefix is the content-addressed attachment namespace (spec 03).
const blobsPrefix = "blobs/"

// sha256HexLen is the length of a hex-encoded sha256 (blob hashes).
const sha256HexLen = 64

func isLowerHex(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// blobKeyHash returns the sha256 hex of a content-addressed blob key,
// or "" for every other key. Two shapes fan out (add-orgs-tenancy
// rule 7b): the ORG-SCOPED {org}/blobs/{hash} (the tenancy layout —
// cross-org dedupe forbidden, each org owns its objects) and the legacy
// blobs/{hash} (pre-tenancy roots; alpha regenerates, recognition kept
// so old dev roots still read). Anything else maps 1:1.
func blobKeyHash(key string) (hash string, orgPrefix string) {
	if h, ok := strings.CutPrefix(key, blobsPrefix); ok {
		if len(h) == sha256HexLen && isLowerHex(h) {
			return h, ""
		}
		return "", ""
	}
	segs := strings.Split(key, "/")
	if len(segs) == 3 && segs[1] == "blobs" &&
		len(segs[2]) == sha256HexLen && isLowerHex(segs[2]) && segs[0] != "" {
		return segs[2], segs[0] + "/"
	}
	return "", ""
}

// path maps a logical key to its on-disk path. Blob keys fan out one
// level ({org}/blobs/{hash[:2]}/{hash}); all other keys map 1:1.
// ValidateKey runs first, and both branches return directly through
// checkUnderRoot so the guarded cleanDst flows straight to callers
// (fix-codeql-first-sweep R1).
func (f *FS) path(key string) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	var dst string
	if h, orgPrefix := blobKeyHash(key); h != "" {
		dst = filepath.Join(f.root, orgPrefix+blobsPrefix, h[:2], h)
	} else {
		dst = filepath.Join(f.root, filepath.FromSlash(key))
	}
	return checkUnderRoot(f.root, dst, key)
}

// checkUnderRoot verifies that dst lies strictly beneath filepath.Clean(root)
// without doubling the path separator when cleanRoot already ends in one
// (such as "/" or "C:\"), returning the guarded cleanDst on success.
func checkUnderRoot(root, dst, key string) (string, error) {
	cleanRoot := filepath.Clean(root)
	cleanDst := filepath.Clean(dst)
	rel, err := filepath.Rel(cleanRoot, cleanDst)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("storage: key %q escapes storage root", key)
	}
	prefix := cleanRoot
	if !strings.HasSuffix(prefix, string(filepath.Separator)) {
		prefix += string(filepath.Separator)
	}
	if !strings.HasPrefix(cleanDst, prefix) {
		return "", fmt.Errorf("storage: key %q escapes storage root", key)
	}
	return cleanDst, nil
}

// unshardKey maps an on-disk relative path (slash form, root-relative) back
// to its logical key. Sharded blobs ({org}/blobs/{xy}/{hash} and the legacy
// blobs/{xy}/{hash}) collapse to their flat logical key; note the shard
// prefix is the hash's first two chars, so a flattened key still has every
// prefix of its hash — List's prefix containment holds for blob prefixes.
//
// A 64-hex file sitting FLAT under blobs/ is a pre-fanout stray (alpha:
// no migration — dev storage roots regenerate). Reporting it would be a
// lie: Get/Delete resolve it to the sharded path. It is invisible; delete
// the storage root to reclaim it.
func unshardKey(rel string) (key string, visible bool) {
	var blobRest string
	if r, ok := strings.CutPrefix(rel, blobsPrefix); ok {
		blobRest = r
	} else if i := strings.Index(rel, "/"+blobsPrefix); i > 0 {
		// {org}/blobs/… — keep the org prefix on the logical key.
		return unshardBlob(rel[:i+1], rel[i+1+len(blobsPrefix):])
	} else {
		return rel, true // every other key maps 1:1
	}
	k, vis := unshardBlob("", blobRest)
	return k, vis
}

// unshardBlob collapses the blobs/-relative remainder of a sharded blob
// path back to its flat form; orgPrefix carries "{org}/" for the
// org-scoped layout ("" for the legacy root layout).
func unshardBlob(orgPrefix, rest string) (key string, visible bool) {
	if shard, h, slash := strings.Cut(rest, "/"); slash {
		if len(shard) == 2 && isLowerHex(shard) &&
			len(h) == sha256HexLen && isLowerHex(h) && strings.HasPrefix(h, shard) {
			return orgPrefix + blobsPrefix + h, true
		}
		return orgPrefix + blobsPrefix + rest, true // not a shard pair — 1:1
	}
	if len(rest) == sha256HexLen && isLowerHex(rest) {
		return "", false // legacy flat blob: unreachable by design
	}
	return orgPrefix + blobsPrefix + rest, true // stray non-blob file — 1:1
}

// Put stores content at key via tmp+rename and returns its sha256.
func (f *FS) Put(ctx context.Context, key string, r io.Reader) (Object, error) {
	dst, err := f.path(key)
	if err != nil {
		return Object{}, err
	}
	st, err := f.stage(ctx, dst, r)
	if err != nil {
		return Object{}, err
	}
	if err := os.Rename(st.tmp, dst); err != nil {
		_ = os.Remove(st.tmp) // an abort path: the rename's own error is returned; the staged file's removal only reclaims space (fix-lint-gosec, R-LG-2)
		return Object{}, fmt.Errorf("storage: rename into place: %w", err)
	}
	return Object{Key: key, Size: st.size, Hash: st.hash}, nil
}

// PutIfAbsent publishes content at key, reporting whether an object was
// already present. Presence is never trusted to skip the write: the staged
// content is renamed over the destination unconditionally, so a corrupt or
// truncated object under a content-addressed key is repaired (spec 03).
func (f *FS) PutIfAbsent(ctx context.Context, key string, r io.Reader) (Object, bool, error) {
	dst, err := f.path(key)
	if err != nil {
		return Object{}, false, err
	}
	existed := false
	if _, statErr := os.Stat(dst); statErr == nil {
		existed = true
	} else if !os.IsNotExist(statErr) {
		return Object{}, false, fmt.Errorf("storage: stat %q: %w", dst, statErr)
	}
	// Always rename-overwrite: never trust the presence pre-check.
	obj, err := f.Put(ctx, key, r)
	if err != nil {
		return Object{}, false, err
	}
	return obj, existed, nil
}

// staged holds a fully written temp object awaiting rename.
type staged struct {
	tmp  string
	size int64
	hash string
}

// stage writes r into tmp/ under the destination's directory, fsyncing
// before close (crash safety: never a partially visible object).
func (f *FS) stage(ctx context.Context, dst string, r io.Reader) (staged, error) {
	if err := ctx.Err(); err != nil {
		return staged{}, err
	}
	tmpDir := filepath.Join(f.root, "tmp")
	if err := os.MkdirAll(tmpDir, 0o750); err != nil {
		return staged{}, fmt.Errorf("storage: mkdir tmp: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return staged{}, fmt.Errorf("storage: mkdir parent: %w", err)
	}
	tmp, err := os.CreateTemp(tmpDir, "stage-*")
	if err != nil {
		return staged{}, fmt.Errorf("storage: temp file: %w", err)
	}
	name := tmp.Name()
	cleanup := func() { _ = tmp.Close(); _ = os.Remove(name) } // an abort path: the write's or the sync's own error is returned; the close only releases the descriptor and the removal reclaims the scratch (fix-lint-gosec, R-LG-2)

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), r)
	if err != nil {
		cleanup()
		return staged{}, fmt.Errorf("storage: write %q: %w", dst, err)
	}
	if !f.noFsync {
		if err := tmp.Sync(); err != nil {
			cleanup()
			return staged{}, fmt.Errorf("storage: fsync %q: %w", name, err)
		}
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name) // an abort path: the close's own error is returned; the removal only reclaims the scratch (fix-lint-gosec, R-LG-2)
		return staged{}, fmt.Errorf("storage: close %q: %w", name, err)
	}
	return staged{tmp: name, size: n, hash: hex.EncodeToString(h.Sum(nil))}, nil
}

// Get opens the object for reading.
func (f *FS) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	p, err := f.path(key)
	if err != nil {
		return nil, err
	}
	fh, err := os.Open(p) //nolint:gosec // G304: p is f.path(key), mapped only after ValidateKey refused the empty, absolute, dot and dot-dot segments, and a blob key fans out to {root}/{org}/blobs/{hash[:2]}/{hash} under a 64-lower-hex check; the root is the operator's TESTORAMA_STORAGE directory (fix-lint-gosec, R-LG-4)
	if os.IsNotExist(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("storage: open %q: %w", p, err)
	}
	return fh, nil
}

// Exists reports presence.
func (f *FS) Exists(ctx context.Context, key string) (bool, error) {
	p, err := f.path(key)
	if err != nil {
		return false, err
	}
	_, statErr := os.Stat(p)
	if os.IsNotExist(statErr) {
		return false, nil
	}
	if statErr != nil {
		return false, fmt.Errorf("storage: stat %q: %w", p, statErr)
	}
	return true, nil
}

// Delete removes the object; a missing key is not an error.
func (f *FS) Delete(ctx context.Context, key string) error {
	p, err := f.path(key)
	if err != nil {
		return err
	}
	err = os.Remove(p)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("storage: delete %q: %w", p, err)
	}
	return nil
}

// List returns objects under prefix, ordered by key. A trailing slash is
// tolerated and stripped (directory-style prefixes). Sharded blobs are
// flattened back to their logical keys (blobs/{hash}), so callers — the GC
// sweep, rebuild scans — see one flat namespace while WalkDir descends the
// 256 shard directories.
func (f *FS) List(ctx context.Context, prefix string) ([]Object, error) {
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix != "" {
		if err := ValidateKey(prefix); err != nil {
			return nil, err
		}
	}
	base := filepath.Join(f.root, filepath.FromSlash(prefix))
	if st, err := os.Stat(base); err == nil && !st.IsDir() {
		return []Object{{Key: prefix, Size: st.Size()}}, nil
	}
	var objs []Object
	err := filepath.WalkDir(base, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			if os.IsNotExist(walkErr) {
				return nil // empty prefix match
			}
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(f.root, p)
		if err != nil {
			return err
		}
		key, visible := unshardKey(filepath.ToSlash(rel))
		if !visible {
			return nil // legacy flat blob: unreachable, unreportable
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		objs = append(objs, Object{Key: key, Size: info.Size(), ModTime: info.ModTime()})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("storage: list %q: %w", prefix, err)
	}
	sort.Slice(objs, func(i, j int) bool { return objs[i].Key < objs[j].Key })
	return objs, nil
}

// DeletePrefix removes every object under prefix and returns the count.
// Used by the manual-delete disk-hygiene path (spec 03 M0).
func (f *FS) DeletePrefix(ctx context.Context, prefix string) (int, error) {
	objs, err := f.List(ctx, prefix)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, o := range objs {
		if strings.HasPrefix(o.Key, "tmp/") {
			continue
		}
		if err := f.Delete(ctx, o.Key); err != nil {
			return n, err
		}
		n++
	}
	// Best-effort cleanup of now-empty directories: shard leaves under
	// the prefix first (post-order), then the upward walk.
	f.pruneEmptyUnder(filepath.Join(f.root, filepath.FromSlash(prefix)))
	f.pruneDirs(prefix)
	return n, nil
}

// pruneEmptyUnder removes empty directories under base, deepest first
// (children before parents; os.Remove refuses non-empty dirs anyway, so
// this is best-effort hygiene). The blob fanout adds a leaf level
// (blobs/{xy}/) that would otherwise linger empty after DeletePrefix.
func (f *FS) pruneEmptyUnder(base string) {
	var dirs []string
	_ = filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() && p != f.root {
			dirs = append(dirs, p)
		}
		return nil
	})
	sort.Slice(dirs, func(i, j int) bool {
		return strings.Count(dirs[i], string(filepath.Separator)) > strings.Count(dirs[j], string(filepath.Separator))
	})
	for _, dir := range dirs {
		_ = os.Remove(dir)
	}
}

func (f *FS) pruneDirs(prefix string) {
	base := filepath.Join(f.root, filepath.FromSlash(prefix))
	for dir := base; dir != f.root && strings.HasPrefix(dir, f.root); dir = filepath.Dir(dir) {
		if err := os.Remove(dir); err != nil {
			return // non-empty or failure — fine
		}
	}
}
