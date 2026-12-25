package obs

import (
	"context"
	"io"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/storage"
)

// MeteredStore wraps a storage.Storage and counts every backend operation
// into testorama_storage_ops_total{backend, op, outcome} (spec 11 system
// series) and, since add-storage-backpressure (design section 4), into the
// interface plane's three series: the op's latency, the bytes it moved and
// its error class. The server wraps its store at construction; the
// metering is read-transparent — errors pass through unchanged. Every write
// op that lands adds to the batch tally its context carries
// (storage.WithBatchTally), the sample of the per-batch write histograms.
type MeteredStore struct {
	inner   storage.Storage
	backend string
	m       *Metrics
	now     func() time.Time
}

// NewMeteredStore wraps st; backend is the storage URL scheme ("fs",
// "s3"). A nil metrics disables counting (transparent pass-through).
func NewMeteredStore(st storage.Storage, backend string, m *Metrics) *MeteredStore {
	return &MeteredStore{inner: st, backend: backend, m: m, now: time.Now}
}

// Unwrap returns the wrapped backend (type assertions by callers).
func (s *MeteredStore) Unwrap() storage.Storage { return s.inner }

// observe records one op on the interface plane: the kept outcome counter,
// the latency, the bytes (0: none moved) and the error class.
func (s *MeteredStore) observe(op string, start time.Time, bytes int64, err error) {
	s.m.StorageOpObserved(s.backend, op, s.now().Sub(start), bytes, err)
}

// tallyWrite hands one landed write op to the batch tally on its context
// (the ingest's per-batch write histograms read it at the attempt's end).
func tallyWrite(ctx context.Context, obj storage.Object, err error) {
	if err != nil {
		return
	}
	if t := storage.BatchTallyFrom(ctx); t != nil {
		t.Add(1, obj.Size)
	}
}

func (s *MeteredStore) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	start := s.now()
	obj, err := s.inner.Put(ctx, key, r)
	if err != nil {
		obj.Size = 0
	}
	s.observe("put", start, obj.Size, err)
	tallyWrite(ctx, obj, err)
	return obj, err
}

func (s *MeteredStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	start := s.now()
	rc, err := s.inner.Get(ctx, key)
	if err != nil {
		s.observe("get", start, 0, err)
		return rc, err
	}
	s.observe("get", start, 0, nil)
	// The bytes are the caller's to read: counted when the body closes (a
	// nil metrics stays transparent here too: the doc's law holds on this
	// path as on every other, which go through the nil-safe observe).
	return &countingBody{ReadCloser: rc, done: func(n int64) {
		if s.m != nil && n > 0 {
			s.m.StorageOpBytes.Add(float64(n), s.backend, "get")
		}
	}}, nil
}

func (s *MeteredStore) Exists(ctx context.Context, key string) (bool, error) {
	start := s.now()
	ok, err := s.inner.Exists(ctx, key)
	s.observe("exists", start, 0, err)
	return ok, err
}

func (s *MeteredStore) Delete(ctx context.Context, key string) error {
	start := s.now()
	err := s.inner.Delete(ctx, key)
	s.observe("delete", start, 0, err)
	return err
}

func (s *MeteredStore) List(ctx context.Context, prefix string) ([]storage.Object, error) {
	start := s.now()
	objs, err := s.inner.List(ctx, prefix)
	s.observe("list", start, 0, err)
	return objs, err
}

// PutStored forwards the byte-exact write (storage.Stored; openspec
// add-ingest-batch-packs) and counts it as a `put`: a batch pack is one
// object write, whatever it holds — on the series and on the batch tally
// alike.
func (s *MeteredStore) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	start := s.now()
	obj, err := storage.StoredOr(s.inner).PutStored(ctx, key, r)
	if err != nil {
		obj.Size = 0
	}
	s.observe("put", start, obj.Size, err)
	tallyWrite(ctx, obj, err)
	return obj, err
}

// GetRange forwards the ranged read (storage.Stored) and counts it as
// `get_range`: one request per packed member read, its bytes the range's.
func (s *MeteredStore) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	start := s.now()
	buf, err := storage.StoredOr(s.inner).GetRange(ctx, key, offset, length)
	s.observe("get_range", start, int64(len(buf)), err)
	return buf, err
}

// GetStored forwards the read of an object's stored bytes (the tier's
// copy, openspec add-cold-storage-tier) and counts it as a `get`.
func (s *MeteredStore) GetStored(ctx context.Context, key string) (io.ReadCloser, error) {
	start := s.now()
	rc, err := storage.GetStored(ctx, s.inner, key)
	s.observe("get", start, 0, err)
	if err != nil {
		return rc, err
	}
	return &countingBody{ReadCloser: rc, done: func(n int64) {
		if s.m != nil && n > 0 {
			s.m.StorageOpBytes.Add(float64(n), s.backend, "get")
		}
	}}, nil
}

// countingBody counts what the caller read and hands the count to done at
// the close (once, whatever the close's own answer).
type countingBody struct {
	io.ReadCloser
	n    int64
	once sync.Once
	done func(bytes int64)
}

func (b *countingBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	b.n += int64(n)
	return n, err
}

func (b *countingBody) Close() error {
	err := b.ReadCloser.Close()
	b.once.Do(func() { b.done(b.n) })
	return err
}

// interface assertions: the metered store is a full backend, and it
// carries the stored capability when the layers below it do.
var _ storage.Storage = (*MeteredStore)(nil)
var _ storage.Stored = (*MeteredStore)(nil)
