package storage

// context.go — the stamps a batch's context carries (openspec
// add-storage-backpressure, design section 4): the resolved testrun, so the
// storage meter attributes the ops to it (never as a label), and the batch
// tally the metered store adds to on every write op, observed per ingest
// batch attempt with its outcome. Plus the wire reporter's seam.

import (
	"context"
	"sync"
)

type testRunKey struct{}

// WithTestRun stamps ctx with the resolved testrun id; the store and the S3
// transport read it per op (the p95 window names the run).
func WithTestRun(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, testRunKey{}, id)
}

// TestRunFrom reads the stamp ("" when none).
func TestRunFrom(ctx context.Context) string {
	id, _ := ctx.Value(testRunKey{}).(string)
	return id
}

// BatchTally counts the objects and bytes one ingest batch's storage writes
// put on the backend (the per-batch histograms' samples). Safe for the
// store's concurrent workers.
type BatchTally struct {
	mu      sync.Mutex
	objects int
	bytes   int64
	store   bool // the batch reached its store stage (the ingest marks it)
}

// EnterStore marks the tally's batch as having reached the store stage: its
// writes are observed at the attempt's end, 0 of them included.
func (t *BatchTally) EnterStore() {
	t.mu.Lock()
	t.store = true
	t.mu.Unlock()
}

// StoreReached reports whether the batch reached the store stage.
func (t *BatchTally) StoreReached() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.store
}

// Add records one write op.
func (t *BatchTally) Add(objects int, bytes int64) {
	t.mu.Lock()
	t.objects += objects
	t.bytes += bytes
	t.mu.Unlock()
}

// Snapshot reads the counts.
func (t *BatchTally) Snapshot() (objects int, bytes int64) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.objects, t.bytes
}

type batchTallyKey struct{}

// WithBatchTally opens a batch's tally on ctx (IngestBatch calls it once
// per attempt; the metered store adds to it on every write op).
func WithBatchTally(ctx context.Context) (context.Context, *BatchTally) {
	t := &BatchTally{}
	return context.WithValue(ctx, batchTallyKey{}, t), t
}

// BatchTallyFrom reads the tally (nil: the context is not a batch's).
func BatchTallyFrom(ctx context.Context) *BatchTally {
	t, _ := ctx.Value(batchTallyKey{}).(*BatchTally)
	return t
}

// SetWireReporter hands the S3 backend its wire reporter (obs implements
// WireReporter); a store with no S3 backend under it is left alone. Called
// once at the server's construction, before the first request.
func SetWireReporter(st Storage, r WireReporter) {
	if s := s3Of(st); s != nil {
		s.wire.report.set(r)
	}
}
