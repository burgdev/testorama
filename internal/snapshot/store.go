package snapshot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/storage"
)

// Store owns the meta/ blob namespace:
//
//	meta/{project}/state-v{n}.json    immutable per-version snapshots
//	meta/{project}/state-latest.json  pointer {version, fingerprint, …}
//
// The namespace is new (add-state-snapshots): no existing reader touches
// meta/, and the GC sweep only walks blobs/ and raw/ prefixes, so
// snapshots are retention-immune by construction. Writes go through the
// same atomic tmp+rename path as every other object (fs.go Put).
type Store struct {
	st  storage.Storage
	mu  sync.Mutex // serializes version allocation in-process
	now func() time.Time
}

// NewStore binds the snapshot namespace to a blob store.
func NewStore(st storage.Storage) *Store {
	return &Store{st: st, now: time.Now}
}

// Pointer is the latest-snapshot pointer object. Fingerprint is the full
// content hash (ContentHash) of the pointed-at version's sections.
type Pointer struct {
	Version       int    `json:"version"`
	SchemaVersion int    `json:"schema_version"`
	Fingerprint   string `json:"fingerprint"`
	CreatedAt     int64  `json:"created_at"` // unix ms
}

func stateKey(project string, version int) string {
	return fmt.Sprintf("meta/%s/state-v%d.json", project, version)
}

// LatestKey is the pointer object key (exported for the export API's
// explicit-file lane and tests).
func LatestKey(project string) string {
	return fmt.Sprintf("meta/%s/state-latest.json", project)
}

// Pointer reads the latest pointer; nil (no error) when none exists.
func (s *Store) Pointer(ctx context.Context, project string) (*Pointer, error) {
	r, err := s.st.Get(ctx, LatestKey(project))
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("snapshot: read pointer: %w", err)
	}
	defer r.Close()
	var p Pointer
	if err := json.NewDecoder(r).Decode(&p); err != nil {
		return nil, fmt.Errorf("snapshot: decode pointer: %w", err)
	}
	return &p, nil
}

// Write stores snap as the next version and advances the pointer. The
// in-process mutex serializes version allocation; across processes the
// job lane is serialized by the jobs-registry DB lease, and explicit
// store calls re-read the pointer under the mutex, so the version chain
// stays gap-free (a lost race can at worst overwrite a version object
// with a fresher serialization of the same state — content addressed by
// fingerprint in the pointer, never silently wrong).
func (s *Store) Write(ctx context.Context, project string, snap *Snapshot) (int, []byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.Pointer(ctx, project)
	if err != nil {
		return 0, nil, err
	}
	version := 1
	if p != nil && p.Version >= version {
		version = p.Version + 1
	}
	body, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return 0, nil, fmt.Errorf("snapshot: marshal: %w", err)
	}
	if _, err := s.st.Put(ctx, stateKey(project, version), bytes.NewReader(body)); err != nil {
		return 0, nil, fmt.Errorf("snapshot: write state-v%d: %w", version, err)
	}
	ptr := &Pointer{
		Version:       version,
		SchemaVersion: snap.SchemaVersion,
		Fingerprint:   ContentHash(snap.Sections),
		CreatedAt:     snap.CreatedAt,
	}
	pbody, err := json.MarshalIndent(ptr, "", "  ")
	if err != nil {
		return version, body, fmt.Errorf("snapshot: marshal pointer: %w", err)
	}
	if _, err := s.st.Put(ctx, LatestKey(project), bytes.NewReader(pbody)); err != nil {
		return version, body, fmt.Errorf("snapshot: write pointer: %w", err)
	}
	return version, body, nil
}

// ReadVersion returns one stored snapshot (raw bytes + parsed).
func (s *Store) ReadVersion(ctx context.Context, project string, version int) (*Snapshot, []byte, error) {
	return s.read(ctx, stateKey(project, version))
}

// ReadLatest returns the pointer's snapshot; (*nil*, nil, nil) when no
// snapshot was ever written.
func (s *Store) ReadLatest(ctx context.Context, project string) (*Snapshot, []byte, *Pointer, error) {
	p, err := s.Pointer(ctx, project)
	if err != nil {
		return nil, nil, nil, err
	}
	if p == nil {
		return nil, nil, nil, nil
	}
	snap, body, err := s.ReadVersion(ctx, project, p.Version)
	if err != nil {
		return nil, nil, p, err
	}
	return snap, body, p, nil
}

func (s *Store) read(ctx context.Context, key string) (*Snapshot, []byte, error) {
	r, err := s.st.Get(ctx, key)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, nil, fmt.Errorf("snapshot: %s: not found", key)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("snapshot: read %s: %w", key, err)
	}
	defer r.Close()
	body, err := io.ReadAll(r)
	if err != nil {
		return nil, nil, fmt.Errorf("snapshot: read %s: %w", key, err)
	}
	var snap Snapshot
	if err := json.Unmarshal(body, &snap); err != nil {
		return nil, nil, fmt.Errorf("snapshot: decode %s: %w", key, err)
	}
	return &snap, body, nil
}
