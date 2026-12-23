package obs

// storage_plane_test.go — the storage backpressure's observability pins
// (openspec add-storage-backpressure, design section 9): pin 12, THE WARN
// (one line per S3 method per one-minute window, the lazy evaluation at the
// boundary, the minimum of 20, the closed minute's testrun), the wire
// reporter's series and the metered store's interface plane (latency,
// bytes — put at the call, get at the body's close — the error class and
// the batch tally).

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/fakes3"
	"github.com/burgdev/testorama/internal/testutil/metricread"
)

// openFakeBackend serves the fake S3 and opens the REAL store through it,
// its wire reporter set to m.
func openFakeBackend(t *testing.T, m *Metrics) (storage.Storage, *fakes3.Fake) {
	t.Helper()
	fake := fakes3.Start(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	st, err := storage.OpenWith("s3://testorama?endpoint="+fake.URL()+"&region=us-east-1&pathstyle=1", storage.OpenOptions{})
	if err != nil {
		t.Fatalf("open the fake backend: %v", err)
	}
	WireStorageMetrics(st, m)
	return st, fake
}

// warnLine is one captured WARN of the window, its keys read back.
type warnLine struct {
	op, testRun, window string
	p95Ms, requests     int
}

func warnsOf(records []slog.Record) []warnLine {
	var out []warnLine
	for _, r := range records {
		if r.Level != slog.LevelWarn || !strings.HasPrefix(r.Message, "storage: s3 ") {
			continue
		}
		l := warnLine{op: strings.TrimSuffix(strings.TrimPrefix(r.Message, "storage: s3 "), " p95 over threshold")}
		r.Attrs(func(a slog.Attr) bool {
			switch a.Key {
			case "p95Ms":
				l.p95Ms = int(a.Value.Int64())
			case "requests":
				l.requests = int(a.Value.Int64())
			case "testRun":
				l.testRun = a.Value.String()
			case "window":
				l.window = a.Value.String()
			}
			return true
		})
		out = append(out, l)
	}
	return out
}

// TestPin12TheWarnIsOncePerWindow: slow_p95_ms 200, every PUT 300ms; 25
// puts in one minute and the first PUT of the next minute draw exactly one
// WARN (op=put, p95Ms at least 300, thresholdMs 200, the closed minute's
// testrun); more puts in the same minute add none; the next minute's 25
// puts and the minute after's first PUT add a second; a minute with 19
// adds none. The latency is the wire's own (real); the minute is the
// injected clock's.
func TestPin12TheWarnIsOncePerWindow(t *testing.T) {
	m := NewMetrics(nil, 0)
	m.SetStorageSlowThreshold(200)
	var now atomic.Int64
	base := time.Date(2026, 12, 23, 14, 5, 0, 0, time.UTC)
	now.Store(base.UnixNano())
	m.SetStorageClock(func() time.Time { return time.Unix(0, now.Load()).UTC() })
	var mu sync.Mutex
	var records []slog.Record
	m.SetStorageLogger(slog.New(captureHandler(func(r slog.Record) {
		mu.Lock()
		records = append(records, r)
		mu.Unlock()
	})))

	st, fake := openFakeBackend(t, m)
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			return 300 * time.Millisecond
		}
		return 0
	}

	put := func(ctx context.Context, key string) {
		if _, err := st.Put(ctx, key, strings.NewReader("x")); err != nil {
			t.Errorf("put %s: %v", key, err)
		}
	}
	// puts runs n puts stamped with one testrun, eight at a time (each
	// still held 300ms by the backend).
	puts := func(n int, offset int, run string) {
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				put(storage.WithTestRun(context.Background(), run), fmt.Sprintf("pin12/%d.json", offset+i))
			}(i)
		}
		wg.Wait()
	}
	warns := func() []warnLine {
		mu.Lock()
		defer mu.Unlock()
		return warnsOf(records)
	}

	puts(25, 0, "RUN-AAAAAAA") // the first minute's 25 puts
	if got := warns(); len(got) != 0 {
		t.Fatalf("an open window warned: %+v", got)
	}
	now.Store(base.Add(time.Minute + time.Second).UnixNano())
	puts(1, 25, "RUN-BBBBBBB") // the first PUT of the next minute: the first window closes
	got := warns()
	if len(got) != 1 {
		t.Fatalf("the closed minute drew %d WARNs, want exactly one: %+v", len(got), got)
	}
	if got[0].op != "put" || got[0].p95Ms < 300 || got[0].requests != 25 {
		t.Errorf("the WARN reads %+v, want op=put, p95Ms at least 300, requests 25", got[0])
	}
	if got[0].testRun != "RUN-AAAAAAA" {
		t.Errorf("the WARN names testRun %q, want the closed minute's RUN-AAAAAAA", got[0].testRun)
	}
	if got[0].window != base.Format(time.RFC3339) {
		t.Errorf("the WARN's window reads %q, want the closed minute %q", got[0].window, base.Format(time.RFC3339))
	}
	puts(10, 26, "RUN-BBBBBBB") // more puts in the same minute add none
	if got := warns(); len(got) != 1 {
		t.Fatalf("puts inside the minute drew %d WARNs, want still one", len(got))
	}
	now.Store(base.Add(2*time.Minute + time.Second).UnixNano())
	puts(25, 36, "RUN-BBBBBBB") // the next minute's 25
	now.Store(base.Add(3*time.Minute + time.Second).UnixNano())
	puts(1, 61, "RUN-CCCCCCC") // the minute after's first PUT: the second window closes
	got = warns()
	if len(got) != 2 || got[1].testRun != "RUN-BBBBBBB" || got[1].requests != 25 {
		t.Fatalf("the second minute drew %+v, want a second WARN naming RUN-BBBBBBB with 25 requests", got)
	}
	puts(18, 62, "RUN-CCCCCCC") // with its first PUT, a minute of 19
	now.Store(base.Add(4*time.Minute + time.Second).UnixNano())
	puts(1, 80, "RUN-DDDDDDD") // its boundary: under the minimum, none
	if got := warns(); len(got) != 2 {
		t.Fatalf("a minute of 19 drew a third WARN: %+v", got)
	}
	if got := testutil.ToFloat64(m.StorageS3Requests.vec.WithLabelValues("put", "ok")); got != 81 {
		t.Errorf("the wire plane counted %v ok PUTs, want 81", got)
	}
	if got := metricread.HistogramSamples(t, m.Registry(), "testorama_storage_s3_request_duration_seconds", "method", "put"); got != 81 {
		t.Errorf("the wire duration counted %d PUT samples, want 81", got)
	}
	if got := testutil.CollectAndCount(m.StorageS3Duration.vec); got != 1 {
		t.Errorf("the wire duration left %d series, want the put method's one", got)
	}
}

// TestTheWireReporterCountsByOutcome: a request refused at the gate (class
// busy) counts on the requests counter alone — its wait is no latency of
// the backend's; retries and the in-flight gauges reach their series.
func TestTheWireReporterCountsByOutcome(t *testing.T) {
	m := NewMetrics(nil, 0)
	m.S3Request("put", storage.ClassOK, 300*time.Millisecond, "")
	m.S3Request("put", storage.ClassBusy, 2*time.Second, "")
	m.S3Request("head", storage.ClassNotFound, time.Millisecond, "")
	m.S3Retries("put", 3)
	m.S3Retries("put", 0) // nothing to add
	m.S3Inflight(storage.ClassWrite, 2)
	m.S3Inflight(storage.ClassRead, 1)
	if got := testutil.ToFloat64(m.StorageS3Requests.vec.WithLabelValues("put", "ok")); got != 1 {
		t.Errorf("requests_total{put, ok} = %v, want 1", got)
	}
	if got := testutil.ToFloat64(m.StorageS3Requests.vec.WithLabelValues("put", "busy")); got != 1 {
		t.Errorf("requests_total{put, busy} = %v, want 1", got)
	}
	if got := testutil.ToFloat64(m.StorageS3Requests.vec.WithLabelValues("head", "not_found")); got != 1 {
		t.Errorf("requests_total{head, not_found} = %v, want 1", got)
	}
	if n := testutil.CollectAndCount(m.StorageS3Duration.vec); n != 2 {
		t.Errorf("the duration histogram carries %d methods, want 2 (put and head; the refusal is no sample)", n)
	}
	if got := testutil.ToFloat64(m.StorageS3Retries.vec.WithLabelValues("put")); got != 3 {
		t.Errorf("retries_total{put} = %v, want 3", got)
	}
	if got := testutil.ToFloat64(m.StorageS3Inflight.vec.WithLabelValues(storage.ClassWrite)); got != 2 {
		t.Errorf("inflight{write} = %v, want 2", got)
	}
	if got := testutil.ToFloat64(m.StorageS3Inflight.vec.WithLabelValues(storage.ClassRead)); got != 1 {
		t.Errorf("inflight{read} = %v, want 1", got)
	}
}

// TestTheMeteredStoreObservesTheInterfacePlane: every op lands its latency
// sample; a put's bytes are counted at the call and reach the batch tally;
// a get's bytes are counted when the body closes; an error carries its
// class; the stored capability counts as put and get_range.
func TestTheMeteredStoreObservesTheInterfacePlane(t *testing.T) {
	ctx := context.Background()
	inner, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	m := NewMetrics(nil, 0)
	ms := NewMeteredStore(inner, "fs", m)

	bctx, tally := storage.WithBatchTally(ctx)
	payload := strings.Repeat("member-bytes;", 40)
	if _, err := ms.Put(bctx, "p/demo/l/1/raw/a.json", strings.NewReader(payload)); err != nil {
		t.Fatal(err)
	}
	if _, err := storage.StoredOr(ms).PutStored(bctx, "p/demo/l/1/packs/0123456789abcdef0123456789abcdef.tpk", strings.NewReader("pack")); err != nil {
		t.Fatal(err)
	}
	if n, b := tally.Snapshot(); n != 2 || int(b) != len(payload)+4 {
		t.Errorf("the tally reads %d objects, %d bytes; want 2 (the raw put and the pack put) and %d", n, b, len(payload)+4)
	}
	if got := metricread.HistogramSamples(t, m.Registry(), "testorama_storage_op_duration_seconds", "backend", "fs", "op", "put"); got != 2 {
		t.Errorf("op_duration{put} = %d samples, want 2", got)
	}
	if got := testutil.ToFloat64(m.StorageOpBytes.vec.WithLabelValues("fs", "put")); got != float64(len(payload)+4) {
		t.Errorf("op_bytes{put} = %v, want %d (both bodies)", got, len(payload)+4)
	}

	rc, err := ms.Get(ctx, "p/demo/l/1/raw/a.json")
	if err != nil {
		t.Fatal(err)
	}
	if got := testutil.ToFloat64(m.StorageOpBytes.vec.WithLabelValues("fs", "get")); got != 0 {
		t.Errorf("a get's bytes counted before the body closed: %v", got)
	}
	if _, err := io.ReadAll(rc); err != nil {
		t.Fatal(err)
	}
	_ = rc.Close()
	_ = rc.Close() // idempotent: the bytes count once
	if got := testutil.ToFloat64(m.StorageOpBytes.vec.WithLabelValues("fs", "get")); got != float64(len(payload)) {
		t.Errorf("op_bytes{get} = %v after the close, want %d (counted once)", got, len(payload))
	}
	if got := metricread.HistogramSamples(t, m.Registry(), "testorama_storage_op_duration_seconds", "backend", "fs", "op", "get"); got != 1 {
		t.Errorf("op_duration{get} = %d samples, want 1", got)
	}

	if _, err := ms.Get(ctx, "p/demo/l/1/raw/missing.json"); !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("a missing get = %v, want ErrNotFound", err)
	}
	if got := testutil.ToFloat64(m.StorageOpErrors.vec.WithLabelValues("fs", "get", storage.ClassNotFound)); got != 1 {
		t.Errorf("op_errors{get, not_found} = %v, want 1", got)
	}
	if n := testutil.CollectAndCount(m.StorageOpErrors.vec); n != 1 {
		t.Errorf("the errors series count %d, want the one miss alone", n)
	}
	if _, err := storage.StoredOr(ms).GetRange(ctx, "p/demo/l/1/raw/a.json", 7, 12); err != nil {
		t.Fatal(err)
	}
	if got := testutil.ToFloat64(m.StorageOpBytes.vec.WithLabelValues("fs", "get_range")); got != 12 {
		t.Errorf("op_bytes{get_range} = %v, want the range's 12", got)
	}
	// The kept outcome counter is unchanged in shape.
	if got := testutil.ToFloat64(m.StorageOps.vec.WithLabelValues("fs", "put", "ok")); got != 2 {
		t.Errorf("storage_ops_total{put, ok} = %v, want 2", got)
	}
	if got := testutil.CollectAndCount(m.StorageOpDur.vec); got != 3 {
		t.Errorf("op_duration carries %d series, want 3 (put, get, get_range)", got)
	}
	// The buckets: the healthy PUT (0.2s) and the saturated one (1.3s)
	// fall apart, and the 30s budget, the 38s part, the 46s single-PUT
	// ceiling and the 120s end are edges of their own.
	_, healthy := bucketOf(storageDurationBuckets, 0.2)
	_, saturated := bucketOf(storageDurationBuckets, 1.3)
	if healthy == saturated {
		t.Errorf("a 0.2s and a 1.3s op share the bucket ending at %v", healthy)
	}
	for _, edge := range []float64{30, 38, 46, 120} {
		if _, upper := bucketOf(storageDurationBuckets, edge); upper != edge {
			t.Errorf("%v is not a bucket edge", edge)
		}
	}
}

// bucketOf answers the bucket [lower, upper) holding v.
func bucketOf(buckets []float64, v float64) (lower, upper float64) {
	lower = -1
	for _, b := range buckets {
		if v <= b {
			return lower, b
		}
		lower = b
	}
	return lower, lower
}

// TestIngestBatchWrittenObservesBothHistograms: one sample per outcome on
// both per-batch histograms, a zero write included (an attempt that reached
// the store stage and wrote nothing — a batch of noops — is a 0 sample; the
// caller decides whether the stage was reached).
func TestIngestBatchWrittenObservesBothHistograms(t *testing.T) {
	m := NewMetrics(nil, 0)
	m.IngestBatchWritten("demo", "committed", 4, 5000)
	m.IngestBatchWritten("demo", "rolled_back", 8, 9000)
	if got := metricread.HistogramSamples(t, m.Registry(), "testorama_ingest_batch_objects_written", "project", "demo", "outcome", "committed"); got != 1 {
		t.Errorf("objects_written{committed} = %d samples, want 1", got)
	}
	if got := metricread.HistogramSamples(t, m.Registry(), "testorama_ingest_batch_bytes_written", "project", "demo", "outcome", "rolled_back"); got != 1 {
		t.Errorf("bytes_written{rolled_back} = %d samples, want 1", got)
	}
	// The observation's VALUE is the tally's: 4 objects, 9000 bytes.
	if v := metricread.HistogramMean(t, m.Registry(), "testorama_ingest_batch_objects_written", "project", "demo", "outcome", "committed"); v != 4 {
		t.Errorf("the committed sample observed %v objects, want 4", v)
	}
	if v := metricread.HistogramMean(t, m.Registry(), "testorama_ingest_batch_bytes_written", "project", "demo", "outcome", "rolled_back"); v != 9000 {
		t.Errorf("the rolled-back sample observed %v bytes, want 9000", v)
	}
	m.IngestBatchWritten("demo", "rejected", 0, 0)
	if got := testutil.CollectAndCount(m.IngestBatchObjects.vec); got != 3 {
		t.Errorf("objects_written carries %d series, want the three outcomes", got)
	}
	if v := metricread.HistogramMean(t, m.Registry(), "testorama_ingest_batch_objects_written", "project", "demo", "outcome", "rejected"); v != 0 {
		t.Errorf("the rejected sample observed %v objects, want 0", v)
	}
	m.StorageBackpressureRefusal("admission")
	if got := testutil.ToFloat64(m.StorageBackpressure.vec.WithLabelValues("admission")); got != 1 {
		t.Errorf("backpressure_total{admission} = %v, want 1", got)
	}
}
