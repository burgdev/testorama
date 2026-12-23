package ingest

// backpressure_test.go — the ingest's storage-backpressure pins (openspec
// add-storage-backpressure, design section 9): pin 6's service half (the
// saturated gate refuses the batch at the door: the admission 429, nothing
// written, nothing requested, the outcome rejected), the post-commit
// attachment pass refused at the gate (the gate 429 of a COMMITTED batch:
// its message, its outcome, a re-send completing the attachments), the
// classification of the storage verdicts and the batch budget by phase,
// the once-a-minute Warn per stage, pin 11's ingest half (ten results and
// three large attachments on the fake after the packs: ONE pack PUT and
// three blob PUTs on both planes, one sample of 4 objects written) and the
// rolled-back batch's tally. The service stands on the REAL S3 backend
// through the module's one fake, the metered store attached, its admission
// wired from the gate as the server wires it.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/blobstore"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
	"github.com/burgdev/testorama/internal/testutil/fakes3"
	"github.com/burgdev/testorama/internal/testutil/metricread"
)

// newBackpressureService is the production shape on the fake: a real SQLite
// service over the REAL S3 backend (the gate at opts), metrics attached,
// the admission wired from the gate as the server wires it, the pack
// ceiling ON at ceilingKB. The service's logger is captured.
func newBackpressureService(t *testing.T, opts storage.OpenOptions, ceilingKB int) (*Service, *obs.Metrics, *fakes3.Fake, *logCapture) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	fake := fakes3.Start(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	st, err := storage.OpenWith("s3://testorama?endpoint="+url.QueryEscape(fake.URL())+"&region=us-east-1&pathstyle=1", opts)
	if err != nil {
		t.Fatalf("open the fake backend: %v", err)
	}
	m := obs.NewMetrics(nil, 0)
	s := NewService(d, st, Options{AutoCreateProjects: true, PackCeiling: int64(ceilingKB) << 10})
	s.AttachMetrics(m, "s3")
	obs.WireStorageMetrics(st, m)
	if g := storage.GateOf(st); g != nil {
		s.opt.Admit = g.Admit
	}
	capture := &logCapture{}
	s.log = slog.New(capture)
	return s, m, fake, capture
}

// logCapture keeps every record a logger wrote.
type logCapture struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *logCapture) Enabled(context.Context, slog.Level) bool { return true }
func (h *logCapture) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	h.records = append(h.records, r)
	h.mu.Unlock()
	return nil
}
func (h *logCapture) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *logCapture) WithGroup(string) slog.Handler      { return h }

// lines answers the captured records at a level whose message carries text.
func (h *logCapture) lines(level slog.Level, text string) []slog.Record {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []slog.Record
	for _, r := range h.records {
		if r.Level == level && strings.Contains(r.Message, text) {
			out = append(out, r)
		}
	}
	return out
}

func attrOf(r slog.Record, key string) (slog.Value, bool) {
	var v slog.Value
	found := false
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == key {
			v, found = a.Value, true
		}
		return true
	})
	return v, found
}

// resultsOf n allure2 results, each declaring its large attachment.
func resultsOf(n, attBytes int) []FileInput {
	files := make([]FileInput, 0, 2*n)
	for i := 1; i <= n; i++ {
		files = append(files,
			FileInput{Name: fmt.Sprintf("%02d-result.json", i), Content: packResultJSON(i, 400, [][3]string{{"shot", fmt.Sprintf("shot-%d.png", i), "image/png"}})},
			FileInput{Name: fmt.Sprintf("shot-%d.png", i), Content: pngBytes(i, attBytes)},
		)
	}
	return files
}

func post(s *Service, ctx context.Context, files ...FileInput) (*BatchResult, *APIError) {
	return s.IngestBatch(ctx, model.DefaultOrgID, BatchRequest{Project: "proj", ExternalRef: "ci#1", Files: files})
}

// TestPin6TheServiceHalfSaturatedGateRefusesAtTheDoor: every slot held for
// the whole wait; the batch answers the admission 429 with Retry-After the
// rounded wait, the backend received nothing, the DB holds no row of the
// batch, the counter's admission stage gained one and the batches counter
// counts the attempt rejected. Mutant: the admission removed, the batch
// walks into the gate and answers the gate 429 of a rolled-back batch.
func TestPin6TheServiceHalfSaturatedGateRefusesAtTheDoor(t *testing.T) {
	s, m, fake, logs := newBackpressureService(t, storage.OpenOptions{MaxInflight: 2, InflightWait: 200 * time.Millisecond}, 64)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		h, err := storage.GateOf(s.st).Hold(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer h()
	}
	start := time.Now()
	_, aerr := post(s, ctx, resultsOf(5, 300)...)
	if aerr == nil {
		t.Fatal("a batch at a saturated gate landed")
	}
	if aerr.Status != 429 || aerr.Code != "storage-slow" {
		t.Fatalf("the answer is %d %s, want 429 storage-slow", aerr.Status, aerr.Code)
	}
	if aerr.storageStage != StageAdmission || aerr.storageOutcome != outcomeRejected {
		t.Errorf("the answer's stage/outcome = %s/%s, want admission/rejected", aerr.storageStage, aerr.storageOutcome)
	}
	if aerr.RetryAfterSeconds != 1 {
		t.Errorf("Retry-After = %d, want 1 (200ms rounded up)", aerr.RetryAfterSeconds)
	}
	if took := time.Since(start); took < 200*time.Millisecond || took > 3*time.Second {
		t.Errorf("the refusal came after %s, want about the 200ms wait", took)
	}
	if reqs := fake.Requests(); len(reqs) != 0 {
		t.Errorf("the backend received %d requests, want none: %v", len(reqs), reqs)
	}
	if n := countRows(t, s, "SELECT COUNT(*) FROM upload_batches"); n != 0 {
		t.Errorf("upload_batches holds %d rows after the refusal, want none", n)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_storage_backpressure_total", "stage", "admission"); got != 1 {
		t.Errorf("backpressure_total{admission} = %v, want 1", got)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_ingest_batches_total", "project", "proj", "outcome", "rejected"); got != 1 {
		t.Errorf("ingest_batches_total{rejected} = %v, want 1", got)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_ingest_batches_total", "project", "proj", "outcome", "rolled_back"); got != 0 {
		t.Errorf("ingest_batches_total{rolled_back} = %v, want 0 (nothing was written)", got)
	}
	if got := metricread.CounterSum(t, m.Registry(), "testorama_ingest_batch_objects_written"); got != 0 {
		t.Errorf("objects_written holds %v samples before the store stage, want none", got)
	}
	if n := len(logs.lines(slog.LevelWarn, "ingest: batch refused at the admission")); n != 1 {
		t.Errorf("%d admission Warn lines, want 1", n)
	}
	if n := len(logs.lines(slog.LevelError, "")); n != 0 {
		t.Errorf("%d ERROR lines at a saturated gate, want none (a 429 is not a fault)", n)
	}
}

// TestTheShutdownCancelsAnAdmissionWait: every slot held and the batch's
// context cancelled 50ms into the admission wait (the server's shutdown
// through the lifecycle hook): the answer is the 503 `shutting-down` with
// Retry-After — never the 500 of an internal error — one Warn line names
// the cancellation, no ERROR line, nothing written, the backend saw
// nothing, no backpressure refusal counted, the batches counter counts
// rolled_back and the gate holds the holders' slots alone (the code
// review's Q6, the master's ruling). Mutant: the admission's context
// short-circuit removed, "ingest internal error" at ERROR and a 500.
func TestTheShutdownCancelsAnAdmissionWait(t *testing.T) {
	s, m, fake, logs := newBackpressureService(t, storage.OpenOptions{MaxInflight: 2, InflightWait: 5 * time.Second}, 64)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		h, err := storage.GateOf(s.st).Hold(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer h()
	}
	bctx, cancel := context.WithCancel(ctx)
	defer cancel()
	// The shutdown lands once the admission WAIT has begun (the gate counts
	// the timed acquire; the holders keep both slots, so the count is the
	// batch's alone) — wherever the cold first queries end.
	gate := storage.GateOf(s.st)
	waited := gate.Waited()
	go func() {
		for gate.Waited() == waited {
			time.Sleep(2 * time.Millisecond)
		}
		cancel()
	}()
	start := time.Now()
	_, aerr := post(s, bctx, resultsOf(2, 100)...)
	if aerr == nil {
		t.Fatal("a batch cancelled at the admission landed")
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("the cancelled admission answered after %s, want at the cancel", took)
	}
	if aerr.Status != 503 || aerr.Code != "shutting-down" {
		t.Fatalf("the answer is %d %s, want the 503 shutting-down", aerr.Status, aerr.Code)
	}
	if aerr.RetryAfterSeconds < 1 || aerr.storageOutcome != outcomeRolledBack {
		t.Errorf("Retry-After %d, outcome %q; want a Retry-After and rolled_back", aerr.RetryAfterSeconds, aerr.storageOutcome)
	}
	if reqs := fake.Requests(); len(reqs) != 0 {
		t.Errorf("the backend received %d requests, want none: %v", len(reqs), reqs)
	}
	if n := len(logs.lines(slog.LevelError, "")); n != 0 {
		t.Errorf("%d ERROR lines after the shutdown's cancellation, want none: %v", n, logs.lines(slog.LevelError, "")[0].Message)
	}
	if n := len(logs.lines(slog.LevelWarn, "ingest: batch cancelled by the server's shutdown")); n != 1 {
		t.Errorf("%d cancellation Warn lines, want 1", n)
	}
	if got := metricread.CounterSum(t, m.Registry(), "testorama_storage_backpressure_total"); got != 0 {
		t.Errorf("backpressure_total = %v, want 0 (a shutdown is no storage refusal)", got)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_ingest_batches_total", "project", "proj", "outcome", "rolled_back"); got != 1 {
		t.Errorf("ingest_batches_total{rolled_back} = %v, want 1", got)
	}
	if n := countRows(t, s, "SELECT COUNT(*) FROM upload_batches"); n != 0 {
		t.Errorf("upload_batches holds %d rows, want none", n)
	}
	if n := storage.GateOf(s.st).Inflight(); n != 2 {
		t.Errorf("the gate holds %d slots after the cancelled wait, want the holders' 2", n)
	}
}

// TestABusyAttachmentPassAfterTheCommitIsACommittedBatch: the transaction
// commits, then the attachment pass's blob write finds every slot taken:
// the answer is the gate 429, its message says the results were indexed and
// a re-send completes the attachments, the batches counter counts one
// committed, and the re-send does complete them. Mutant: the outcome read
// off the status reds it with rejected.
func TestABusyAttachmentPassAfterTheCommitIsACommittedBatch(t *testing.T) {
	s, m, fake, logs := newBackpressureService(t, storage.OpenOptions{MaxInflight: 2, InflightWait: 150 * time.Millisecond}, 64)
	ctx := context.Background()
	gate := storage.GateOf(s.st)
	// The pack's PUT waits at the fake until two holders park on the gate's
	// slots; the reservation's release hands the slots to them (a parked
	// acquire takes a freed slot at once), so the attachment pass's blob
	// write finds none.
	packSeen, holdersPark := make(chan struct{}), make(chan struct{})
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut && strings.Contains(r.URL.Path, "/packs/") {
			close(packSeen)
			<-holdersPark
		}
		return 0
	}
	// The batch runs on its own: once its pack's PUT reached the backend
	// the reservation holds both slots, and two holders park on them.
	type answer struct {
		res  *BatchResult
		aerr *APIError
	}
	done := make(chan answer, 1)
	files := resultsOf(2, 100<<10)
	go func() {
		res, aerr := post(s, ctx, files...)
		done <- answer{res, aerr}
	}()
	select {
	case <-packSeen:
	case <-time.After(15 * time.Second):
		t.Fatal("the pack's PUT never reached the backend")
	}
	holders := make(chan func(), 2)
	go func() {
		for i := 0; i < 2; i++ {
			h, err := gate.Hold(ctx)
			if err != nil {
				t.Errorf("hold: %v", err)
				return
			}
			holders <- h
		}
	}()
	time.Sleep(20 * time.Millisecond) // the holders park on the reservation's two slots
	close(holdersPark)

	var got answer
	select {
	case got = <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("the batch did not answer")
	}
	aerr := got.aerr
	if aerr == nil {
		t.Fatal("the attachment pass found a slot: the holders did not take the released reservation")
	}
	if aerr.Status != 429 || aerr.Code != "storage-slow" || aerr.storageStage != StageGate {
		t.Fatalf("the answer is %d %s stage %q, want 429 storage-slow at the gate", aerr.Status, aerr.Code, aerr.storageStage)
	}
	if aerr.storageOutcome != outcomeCommitted {
		t.Errorf("the outcome = %s, want committed (the transaction landed)", aerr.storageOutcome)
	}
	if !strings.Contains(aerr.Message, "results were indexed") || !strings.Contains(aerr.Message, "re-sending the same batch completes them") {
		t.Errorf("the message reads %q, want the attachment pass's", aerr.Message)
	}
	if n := countRows(t, s, "SELECT COUNT(*) FROM test_results"); n != 2 {
		t.Errorf("test_results holds %d rows, want the batch's 2 (indexed)", n)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_ingest_batches_total", "project", "proj", "outcome", "committed"); got != 1 {
		t.Errorf("ingest_batches_total{committed} = %v, want 1", got)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_storage_backpressure_total", "stage", "gate"); got != 1 {
		t.Errorf("backpressure_total{gate} = %v, want 1", got)
	}
	if got := metricread.HistogramMean(t, m.Registry(), "testorama_ingest_batch_objects_written", "project", "proj", "outcome", "committed"); got != 1 {
		t.Errorf("the committed attempt observed %v objects, want the pack's 1 (the refused blob is no landed write)", got)
	}
	if n := len(logs.lines(slog.LevelError, "")); n != 0 {
		t.Errorf("%d ERROR lines, want none", n)
	}
	// The slots return; the re-send is a noop for the results and lands the
	// attachments.
	for i := 0; i < 2; i++ {
		(<-holders)()
	}
	res, aerr := post(s, ctx, resultsOf(2, 100<<10)...)
	if aerr != nil {
		t.Fatalf("the re-send failed: %v", aerr)
	}
	if n := countRows(t, s, "SELECT COUNT(*) FROM attachments"); n != 2 {
		t.Errorf("attachments holds %d rows after the re-send, want the 2 completed", n)
	}
	if n := countRows(t, s, "SELECT COUNT(*) FROM test_results"); n != 2 {
		t.Errorf("test_results holds %d rows after the re-send, want still 2 (the results were noops)", n)
	}
	_ = res
}

// TestTheStorageVerdictsClassifyByPhase: a write the gate refused and a
// storage slow after its retries are the 429 storage-slow at their stages
// with the outcome of where they met the batch; the batch budget's expiry
// is the budget stage with its own Warn line; everything else stays the
// opaque 500.
func TestTheStorageVerdictsClassifyByPhase(t *testing.T) {
	s, _, _, logs := newBackpressureService(t, storage.OpenOptions{MaxInflight: 2, InflightWait: 250 * time.Millisecond}, 64)
	busy := &storage.BusyError{Wait: 250 * time.Millisecond, Inflight: 2, Limit: 2}
	aerr := s.internalErr(fmt.Errorf("stage raw: %w", busy))
	if aerr.Status != 429 || aerr.Code != "storage-slow" || aerr.storageStage != StageGate || aerr.storageOutcome != outcomeRolledBack {
		t.Fatalf("a busy write inside the transaction = %d %s %s/%s, want 429 storage-slow gate/rolled_back", aerr.Status, aerr.Code, aerr.storageStage, aerr.storageOutcome)
	}
	if !strings.Contains(aerr.Message, "nothing was indexed") {
		t.Errorf("the message reads %q, want the in-transaction one", aerr.Message)
	}
	if aerr.RetryAfterSeconds != 1 {
		t.Errorf("Retry-After = %d, want 1 (250ms rounded up)", aerr.RetryAfterSeconds)
	}
	slow := &storage.SlowError{Class: storage.ClassTimeout, Err: errors.New("the last attempt timed out")}
	aerr = s.internalErr(fmt.Errorf("put: %w", slow))
	if aerr.Status != 429 || aerr.storageStage != StageBudget || aerr.storageOutcome != outcomeRolledBack {
		t.Fatalf("a slow write inside the transaction = %d %s %s/%s, want 429 storage-slow budget/rolled_back", aerr.Status, aerr.Code, aerr.storageStage, aerr.storageOutcome)
	}
	aerr = s.internalErr(fmt.Errorf("begin: %w", context.DeadlineExceeded))
	if aerr.Status != 429 || aerr.storageStage != StageBudget {
		t.Fatalf("the batch budget's expiry = %d %s %s, want 429 storage-slow budget", aerr.Status, aerr.Code, aerr.storageStage)
	}
	if aerr = s.internalErr(errors.New("disk on fire")); aerr.Status != 500 {
		t.Fatalf("an ordinary fault = %d, want the opaque 500", aerr.Status)
	}
	// The Warn lines are once a minute per STAGE: the budget's second answer
	// in the minute (the deadline after the slow verdict) adds none, and a
	// second busy write adds none either.
	_, _ = s.internalErr(fmt.Errorf("stage raw: %w", busy)), s.internalErr(fmt.Errorf("stage raw: %w", busy))
	for text, want := range map[string]int{
		"ingest: storage write refused at the gate mid-batch": 1,
		"ingest: storage slow after the retries":              1,
		"ingest: batch budget exhausted":                      0,
	} {
		if n := len(logs.lines(slog.LevelWarn, text)); n != want {
			t.Errorf("%d %q lines, want %d", n, text, want)
		}
	}
	// On a fresh minute the budget's own line is the deadline's.
	fresh, _, _, freshLogs := newBackpressureService(t, storage.OpenOptions{}, 64)
	fresh.slowWarn.mu.Lock()
	for stage := range fresh.slowWarn.at {
		fresh.slowWarn.at[stage] = time.Now().Add(-2 * time.Minute)
	}
	fresh.slowWarn.mu.Unlock()
	_ = fresh.internalErr(fmt.Errorf("begin: %w", context.DeadlineExceeded))
	if n := len(freshLogs.lines(slog.LevelWarn, "ingest: batch budget exhausted")); n != 1 {
		t.Errorf("%d 'batch budget exhausted' lines on a fresh minute, want 1", n)
	}
}

// TestPin11IngestHalfTenResultsThreeBlobsOnTheFake: after the packs, a batch
// of ten results and three large attachments is ONE pack PUT and three blob
// PUTs on both planes — no HEAD, no POST, no retry — and one sample of 4
// objects written under committed. Mutant: a tally that skips the pack PUT
// reds it with 3.
func TestPin11IngestHalfTenResultsThreeBlobsOnTheFake(t *testing.T) {
	s, m, fake, _ := newBackpressureService(t, storage.OpenOptions{}, 64)
	ctx := context.Background()
	files := resultsOf(3, 100<<10)
	for i := 4; i <= 10; i++ {
		files = append(files, FileInput{Name: fmt.Sprintf("%02d-result.json", i), Content: packResultJSON(i, 400, nil)})
	}
	res, aerr := post(s, ctx, files...)
	if aerr != nil {
		t.Fatalf("the batch failed: %v", aerr)
	}
	if len(res.Files) != 13 {
		t.Errorf("%d file outcomes, want 13", len(res.Files))
	}
	reg := m.Registry()
	if got := metricread.Counter(t, reg, "testorama_storage_ops_total", "backend", "s3", "op", "put", "outcome", "ok"); got != 4 {
		t.Errorf("storage_ops_total{s3, put, ok} = %v, want 4 (the pack and three blobs)", got)
	}
	if got := metricread.HistogramSamples(t, reg, "testorama_storage_op_duration_seconds", "backend", "s3", "op", "put"); got != 4 {
		t.Errorf("op_duration{put} = %d samples, want 4", got)
	}
	if got := metricread.CounterSum(t, reg, "testorama_storage_op_bytes_total", "backend", "s3", "op", "put"); got <= 0 {
		t.Errorf("op_bytes_total{put} = %v, want the written bytes", got)
	}
	if got := metricread.Counter(t, reg, "testorama_storage_s3_requests_total", "method", "put", "outcome", "ok"); got != 4 {
		t.Errorf("s3_requests_total{put, ok} = %v, want 4", got)
	}
	for _, method := range []string{"head", "post", "delete"} {
		if got := metricread.CounterSum(t, reg, "testorama_storage_s3_requests_total", "method", method); got != 0 {
			t.Errorf("s3_requests_total{%s} = %v, want 0", method, got)
		}
	}
	if got := metricread.CounterSum(t, reg, "testorama_storage_s3_retries_total"); got != 0 {
		t.Errorf("s3_retries_total = %v, want 0", got)
	}
	if got := metricread.HistogramMean(t, reg, "testorama_ingest_batch_objects_written", "project", "proj", "outcome", "committed"); got != 4 {
		t.Errorf("objects_written{committed} observed %v objects, want 4", got)
	}
	if got := metricread.HistogramSamples(t, reg, "testorama_ingest_batch_objects_written", "project", "proj", "outcome", "committed"); got != 1 {
		t.Errorf("objects_written{committed} holds %d samples, want 1", got)
	}
	if got := metricread.HistogramMean(t, reg, "testorama_ingest_batch_bytes_written", "project", "proj", "outcome", "committed"); got <= 0 {
		t.Errorf("bytes_written{committed} observed %v bytes, want the written bytes", got)
	}
	if got := fake.Count("PUT"); got != 4 || fake.Count("HEAD") != 0 {
		t.Errorf("the fake saw PUT %d HEAD %d, want 4 and 0", fake.Count("PUT"), fake.Count("HEAD"))
	}
}

// cancelAfterStore wraps a store and cancels a context once n raw puts
// landed: the transaction then fails for good (the packs' failingStore's
// cancelAfterPut shape, counted).
type cancelAfterStore struct {
	storage.Storage
	n      int
	puts   atomic.Int64
	cancel context.CancelFunc
	once   sync.Once
}

func (c *cancelAfterStore) Put(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	obj, err := c.Storage.Put(ctx, key, r)
	if err == nil && c.puts.Add(1) >= int64(c.n) {
		c.once.Do(c.cancel)
	}
	return obj, err
}

func (c *cancelAfterStore) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	return storage.StoredOr(c.Storage).PutStored(ctx, key, r)
}

func (c *cancelAfterStore) Unwrap() storage.Storage { return c.Storage }

// TestARolledBackBatchStillCountsItsObjects: with packing off, a batch of
// eight results writes eight objects; its context dies after the eighth
// and the transaction rolls back: the histograms gain one sample each
// under rolled_back and none under committed.
func TestARolledBackBatchStillCountsItsObjects(t *testing.T) {
	s, m, _, _ := newBackpressureService(t, storage.OpenOptions{}, 0)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s.st = &cancelAfterStore{Storage: s.st, n: 8, cancel: cancel}
	s.door = blobstore.NewDoor(s.st, s.db) // the door follows the re-wrapped store (AttachMetrics' own step)
	files := []FileInput{}
	for i := 1; i <= 8; i++ {
		files = append(files, FileInput{Name: fmt.Sprintf("%02d-result.json", i), Content: packResultJSON(i, 400, nil)})
	}
	_, aerr := post(s, ctx, files...)
	if aerr == nil {
		t.Fatal("a batch cancelled before its commit landed")
	}
	if n := countRows(t, s, "SELECT COUNT(*) FROM upload_batches"); n != 0 {
		t.Errorf("upload_batches holds %d rows after the rollback, want none", n)
	}
	reg := m.Registry()
	if got := metricread.HistogramMean(t, reg, "testorama_ingest_batch_objects_written", "project", "proj", "outcome", "rolled_back"); got != 8 {
		t.Errorf("objects_written{rolled_back} observed %v objects, want 8", got)
	}
	if got := metricread.HistogramSamples(t, reg, "testorama_ingest_batch_bytes_written", "project", "proj", "outcome", "rolled_back"); got != 1 {
		t.Errorf("bytes_written{rolled_back} holds %d samples, want 1", got)
	}
	if got := metricread.CounterSum(t, reg, "testorama_ingest_batch_objects_written", "outcome", "committed"); got != 0 {
		t.Errorf("objects_written{committed} holds %v samples after a rollback, want none", got)
	}
	if got := metricread.Counter(t, reg, "testorama_ingest_batches_total", "project", "proj", "outcome", "rolled_back"); got != 1 {
		t.Errorf("ingest_batches_total{rolled_back} = %v, want 1", got)
	}
}

// TestTheBatchBudgetEndsAWedgedBatch: the storage stalls past the batch
// budget; the ingest ends with the 429 storage-slow at the budget stage,
// its line is logged, and no request of it remains in flight.
func TestTheBatchBudgetEndsAWedgedBatch(t *testing.T) {
	s, m, fake, logs := newBackpressureService(t, storage.OpenOptions{}, 64)
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			return 30 * time.Second
		}
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, aerr := post(s, ctx, resultsOf(2, 300)...)
	if took := time.Since(start); took > 5*time.Second {
		t.Fatalf("the wedged batch answered after %s, want about its budget", took)
	}
	if aerr == nil || aerr.Status != 429 || aerr.storageStage != StageBudget || aerr.storageOutcome != outcomeRolledBack {
		t.Fatalf("the answer = %+v, want 429 storage-slow budget/rolled_back", aerr)
	}
	if n := len(logs.lines(slog.LevelWarn, "ingest: batch budget exhausted")); n != 1 {
		t.Errorf("%d 'batch budget exhausted' lines, want 1", n)
	}
	if got := metricread.Counter(t, m.Registry(), "testorama_storage_backpressure_total", "stage", "budget"); got != 1 {
		t.Errorf("backpressure_total{budget} = %v, want 1", got)
	}
	deadline := time.Now().Add(2 * time.Second)
	for fake.Held() != 0 {
		if time.Now().After(deadline) {
			t.Fatalf("%d requests of the batch remain in flight at the backend", fake.Held())
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestTheTestrunStampReachesTheWireThroughTheIngest: a batch of 25 wire PUTs
// (one pack and 24 large attachments) under the resolved run, a p95
// threshold of 1ms against 5ms PUTs, and the first PUT of the next minute:
// the WARN names the batch's testrun — the stamp rode the batch's context
// to the transport. Mutant: the stamp dropped after resolveTestRun reds it
// with an empty run.
func TestTheTestrunStampReachesTheWireThroughTheIngest(t *testing.T) {
	s, m, fake, _ := newBackpressureService(t, storage.OpenOptions{}, 64)
	m.SetStorageSlowThreshold(1)
	var now atomic.Int64
	base := time.Date(2026, 12, 23, 15, 0, 0, 0, time.UTC)
	now.Store(base.UnixNano())
	m.SetStorageClock(func() time.Time { return time.Unix(0, now.Load()).UTC() })
	var logs logCapture
	m.SetStorageLogger(slog.New(&logs))
	fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			return 5 * time.Millisecond
		}
		return 0
	}
	ctx := context.Background()
	res, aerr := post(s, ctx, resultsOf(24, 100<<10)...)
	if aerr != nil {
		t.Fatalf("the batch failed: %v", aerr)
	}
	if got := fake.Count("PUT"); got != 25 {
		t.Fatalf("the batch issued %d PUTs, want 25 (the pack and 24 blobs)", got)
	}
	if n := len(logs.lines(slog.LevelWarn, "p95 over threshold")); n != 0 {
		t.Fatalf("an open window warned %d times", n)
	}
	now.Store(base.Add(time.Minute + time.Second).UnixNano())
	if _, err := s.st.Put(ctx, "p/proj/l/next/raw/next.json", strings.NewReader("x")); err != nil {
		t.Fatal(err)
	}
	warns := logs.lines(slog.LevelWarn, "p95 over threshold")
	if len(warns) != 1 {
		t.Fatalf("the closed minute drew %d WARNs, want one", len(warns))
	}
	run, _ := attrOf(warns[0], "testRun")
	if run.String() == "" || run.String() != res.TestRunID {
		t.Errorf("the WARN names testRun %q, want the batch's %q", run.String(), res.TestRunID)
	}
}
