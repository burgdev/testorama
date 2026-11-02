// Snapshot capture for remote imports (openspec add-remote-import D5):
// "the location (as fetched)". Two transports (listing, archive) are
// walkable, but STATIC report hosts (GH-Pages shape — index.html answers
// the root, no autoindex) cannot be walked from the root, and the file
// vocabulary that IS fetchable there (widget names, uid-named case files,
// hash-named attachments) is knowledge only an Import exercises. So the
// snapshot source of truth is the recorder: every path a Location
// successfully OPENED during the import is remembered, and the snapshot
// zips exactly those paths — format-agnostic, transport-agnostic, and
// byte-faithful to what the import actually consumed.
package importfmt

import (
	"context"
	"io"
	"sort"
	"sync"
)

// Recorder remembers every file path successfully opened through a
// Location's transport. Safe for concurrent use.
type Recorder struct {
	mu    sync.Mutex
	paths []string
	seen  map[string]bool
}

// NewRecorder builds an empty recorder.
func NewRecorder() *Recorder { return &Recorder{seen: map[string]bool{}} }

// Attach wraps loc's transport so every successful Open is recorded.
// Call BEFORE running an Import; the returned loc records from then on.
func (r *Recorder) Attach(loc *Location) {
	loc.f = &recordingFetcher{inner: loc.f, rec: r}
}

// Paths returns the recorded paths, sorted, deduplicated.
func (r *Recorder) Paths() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.paths))
	copy(out, r.paths)
	sort.Strings(out)
	return out
}

func (r *Recorder) add(p string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.seen[p] {
		r.seen[p] = true
		r.paths = append(r.paths, p)
	}
}

// recordingFetcher decorates a Fetcher, recording successful opens.
type recordingFetcher struct {
	inner Fetcher
	rec   *Recorder
}

func (f *recordingFetcher) List(ctx context.Context, dir string) ([]FileInfo, error) {
	return f.inner.List(ctx, dir)
}

func (f *recordingFetcher) Open(ctx context.Context, p string) (io.ReadCloser, int64, error) {
	rc, size, err := f.inner.Open(ctx, p)
	if err == nil {
		f.rec.add(p)
	}
	return rc, size, err
}

// Close passes through when the wrapped transport is closeable (archive
// temp files).
func (f *recordingFetcher) Close() error {
	if c, ok := f.inner.(interface{ Close() error }); ok {
		return c.Close()
	}
	return nil
}
