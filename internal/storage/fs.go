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
type FS struct {
	root string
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
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("storage: create root %q: %w", abs, err)
	}
	return &FS{root: abs}, nil
}

// Root returns the absolute data directory (disk-cap checks, manual delete).
func (f *FS) Root() string { return f.root }

func (f *FS) path(key string) (string, error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	return filepath.Join(f.root, filepath.FromSlash(key)), nil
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
		os.Remove(st.tmp)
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
	if err := os.MkdirAll(tmpDir, 0o755); err != nil {
		return staged{}, fmt.Errorf("storage: mkdir tmp: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return staged{}, fmt.Errorf("storage: mkdir parent: %w", err)
	}
	tmp, err := os.CreateTemp(tmpDir, "stage-*")
	if err != nil {
		return staged{}, fmt.Errorf("storage: temp file: %w", err)
	}
	name := tmp.Name()
	cleanup := func() { tmp.Close(); os.Remove(name) }

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(tmp, h), r)
	if err != nil {
		cleanup()
		return staged{}, fmt.Errorf("storage: write %q: %w", dst, err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return staged{}, fmt.Errorf("storage: fsync %q: %w", name, err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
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
	fh, err := os.Open(p)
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
// tolerated and stripped (directory-style prefixes).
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
		info, err := d.Info()
		if err != nil {
			return err
		}
		objs = append(objs, Object{Key: filepath.ToSlash(rel), Size: info.Size(), ModTime: info.ModTime()})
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
	// Best-effort cleanup of now-empty directories.
	f.pruneDirs(prefix)
	return n, nil
}

func (f *FS) pruneDirs(prefix string) {
	base := filepath.Join(f.root, filepath.FromSlash(prefix))
	for dir := base; dir != f.root && strings.HasPrefix(dir, f.root); dir = filepath.Dir(dir) {
		if err := os.Remove(dir); err != nil {
			return // non-empty or failure — fine
		}
	}
}
