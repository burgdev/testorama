package obs

import (
	"context"
	"io"

	"github.com/burgdev/testorama/internal/storage"
)

// MeteredStore wraps a storage.Storage and counts every backend operation
// into testorama_storage_ops_total{backend, op, outcome} (spec 11 system
// series). The server wraps its store at construction; the metering is
// read-transparent — errors pass through unchanged.
type MeteredStore struct {
	inner   storage.Storage
	backend string
	m       *Metrics
}

// NewMeteredStore wraps st; backend is the storage URL scheme ("fs",
// "s3"). A nil metrics disables counting (transparent pass-through).
func NewMeteredStore(st storage.Storage, backend string, m *Metrics) *MeteredStore {
	return &MeteredStore{inner: st, backend: backend, m: m}
}

// Unwrap returns the wrapped backend (type assertions by callers).
func (s *MeteredStore) Unwrap() storage.Storage { return s.inner }

func (s *MeteredStore) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	obj, err := s.inner.Put(ctx, key, r)
	s.m.StorageOp(s.backend, "put", err)
	return obj, err
}

func (s *MeteredStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	rc, err := s.inner.Get(ctx, key)
	s.m.StorageOp(s.backend, "get", err)
	return rc, err
}

func (s *MeteredStore) Exists(ctx context.Context, key string) (bool, error) {
	ok, err := s.inner.Exists(ctx, key)
	s.m.StorageOp(s.backend, "exists", err)
	return ok, err
}

func (s *MeteredStore) Delete(ctx context.Context, key string) error {
	err := s.inner.Delete(ctx, key)
	s.m.StorageOp(s.backend, "delete", err)
	return err
}

func (s *MeteredStore) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	objs, err := s.inner.List(ctx, prefix)
	s.m.StorageOp(s.backend, "list", err)
	return objs, err
}

// PutStored forwards the byte-exact write (storage.Stored; openspec
// add-ingest-batch-packs) and counts it as a `put`: a batch pack is one
// object write, whatever it holds.
func (s *MeteredStore) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	obj, err := storage.StoredOr(s.inner).PutStored(ctx, key, r)
	s.m.StorageOp(s.backend, "put", err)
	return obj, err
}

// GetRange forwards the ranged read (storage.Stored) and counts it as
// `get_range`: one request per packed member read.
func (s *MeteredStore) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	buf, err := storage.StoredOr(s.inner).GetRange(ctx, key, offset, length)
	s.m.StorageOp(s.backend, "get_range", err)
	return buf, err
}

// interface assertions: the metered store is a full backend, and it
// carries the stored capability when the layers below it do.
var _ storage.Storage = (*MeteredStore)(nil)
var _ storage.Stored = (*MeteredStore)(nil)
