package server

// backpressure_internal_test.go — the server's storage-backpressure pins
// (openspec add-storage-backpressure, design section 9), each through
// server.NewWithOptions on the REAL S3 backend over the module's one fake:
// pin 6 (the saturated gate refuses the batch at the door, the service built
// through the server so its wiring is what reds), pin 7 (three concurrent
// 20-file batches: at least one 429 with Retry-After, every file in the DB
// exactly once once the retries land), pin 10 (an accepted batch survives
// its client's cancellation: committed, no ERROR line, the two Info lines),
// pin 11 (one batch's writes on both planes and the per-batch histogram),
// pin 13 (Close waits for the detached ingests, in the tus pin's own shape
// and with a real detached batch in flight), and the one error writer's
// classification of the storage verdicts (a write's 429, a read's 503).

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/fakes3"
	"github.com/burgdev/testorama/internal/testutil/metricread"
)

// bpEnv is a server on the fake S3 through NewWithOptions (the production
// wiring: the metered store, the door, the admission, the wire reporter and
// the p95 threshold), its logger captured.
type bpEnv struct {
	srv   *Server
	ts    *httptest.Server
	dbh   *db.DB
	fake  *fakes3.Fake
	m     *obs.Metrics
	logs  *bpLogCapture
	store storage.Storage
}

func newBackpressureEnv(t *testing.T, opts storage.OpenOptions, ceilingKB int, cfgFn func(*config.Config)) *bpEnv {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := openEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	fake := fakes3.Start(t)
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	s3URL := "s3://testorama?endpoint=" + url.QueryEscape(fake.URL()) + "&region=us-east-1&pathstyle=1"
	st, err := storage.OpenWith(s3URL, opts)
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	// The logger is slog's default for the constructions (the SERVICE takes
	// slog.Default() in NewService — its Warn and ERROR lines are the pins'
	// facts — and the server and its planes take it there too) and is
	// restored after: a parallel test's own lines may land in the capture
	// too — the pins read theirs by message.
	capture := &bpLogCapture{}
	prev := slog.Default()
	slog.SetDefault(slog.New(capture))
	t.Cleanup(func() { slog.SetDefault(prev) })
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         s3URL,
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		IngestBatchTimeout: 2 * time.Minute,
		Limits:             config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10},
	}
	if cfgFn != nil {
		cfgFn(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		PackCeiling:        int64(ceilingKB) << 10,
	})
	srv := NewWithOptions(cfg, d, st, svc, nil, Options{IPRatePerMin: -1})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	return &bpEnv{srv: srv, ts: ts, dbh: d, fake: fake, m: srv.Metrics(), logs: capture, store: st}
}

// bpLogCapture keeps every record the server's logger wrote.
type bpLogCapture struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *bpLogCapture) Enabled(context.Context, slog.Level) bool { return true }
func (h *bpLogCapture) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	h.records = append(h.records, r)
	h.mu.Unlock()
	return nil
}
func (h *bpLogCapture) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *bpLogCapture) WithGroup(string) slog.Handler      { return h }

func (h *bpLogCapture) lines(level slog.Level, text string) []slog.Record {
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

// inOrder reports whether each text's first record follows the previous
// one's in the capture (the story the log tells, read in print order).
func (h *bpLogCapture) inOrder(texts ...string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	last := -1
	for _, text := range texts {
		found := -1
		for i, r := range h.records {
			if i > last && strings.Contains(r.Message, text) {
				found = i
				break
			}
		}
		if found < 0 {
			return false
		}
		last = found
	}
	return true
}

// resultJSON is one distinct allure2 result declaring its attachments.
func resultJSON(i int, atts [][3]string) []byte {
	list := []map[string]string{}
	for _, a := range atts {
		list = append(list, map[string]string{"name": a[0], "source": a[1], "type": a[2]})
	}
	att, _ := json.Marshal(list)
	return []byte(fmt.Sprintf(`{"uuid":"9a0f6c3e-3333-4aaa-9001-%012d","historyId":"h%d","testCaseId":"c%d","name":"result %d","fullName":"F.r%d","status":"passed","stage":"finished","start":1,"stop":2,"attachments":%s}`, i, i, i, i, i, att))
}

func payload(i, n int) []byte {
	b := make([]byte, n)
	copy(b, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'})
	copy(b[8:], []byte(fmt.Sprintf("attachment-%d|", i)))
	for j := 24; j < n; j++ {
		b[j] = byte((i*7 + j%13) & 0xff)
	}
	return b
}

// resultsOf n results with their attachment of attBytes.
func resultsOf(n, attBytes int, offset int) map[string][]byte {
	files := map[string][]byte{}
	for i := 1 + offset; i <= n+offset; i++ {
		files[fmt.Sprintf("%02d-result.json", i)] = resultJSON(i, [][3]string{{"shot", fmt.Sprintf("shot-%d.png", i), "image/png"}})
		files[fmt.Sprintf("shot-%d.png", i)] = payload(i, attBytes)
	}
	return files
}

// bpReply is a post's answer: the status, the headers and the decoded body
// (the body read and closed inside post).
type bpReply struct {
	status int
	header http.Header
	body   map[string]any
}

// post posts files as multipart with the headers on the client given; the
// answer's body is read and closed here.
func (e *bpEnv) post(t *testing.T, client *http.Client, path string, files map[string][]byte, hdr map[string]string) bpReply {
	t.Helper()
	// the files as parts (the part name and the file name are the same: the
	// curl -F "name=@file" shape)
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	for name, content := range files {
		part, err := writer.CreateFormFile(name, name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+path, body)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	var out map[string]any
	_ = json.Unmarshal(raw, &out)
	if out == nil {
		out = map[string]any{"raw": string(raw)}
	}
	return bpReply{status: resp.StatusCode, header: resp.Header, body: out}
}

func (e *bpEnv) rows(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(query), args...).Scan(&n); err != nil {
		t.Fatalf("count %q: %v", query, err)
	}
	return n
}

// TestPin6ASaturatedGateRefusesTheBatchAtTheDoor: through the server, every
// slot held; the answer is 429 storage-slow with Retry-After the rounded
// wait, the backend received nothing, the DB holds no row of the batch and
// the admission stage gained one. Mutant: the server's wiring of the
// admission removed, the batch walks into the gate and answers the gate 429
// of a rolled-back batch.
func TestPin6ASaturatedGateRefusesTheBatchAtTheDoor(t *testing.T) {
	e := newBackpressureEnv(t, storage.OpenOptions{MaxInflight: 2, InflightWait: 200 * time.Millisecond}, 64, nil)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		h, err := storage.GateOf(e.store).Hold(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer h()
	}
	ans := e.post(t, e.ts.Client(), "/api/v1/projects/proj/uploads", resultsOf(5, 300, 0), map[string]string{"X-Testrun-Ref": "ci#1"})
	if ans.status != http.StatusTooManyRequests {
		t.Fatalf("the answer is %d (%v), want 429", ans.status, ans.body)
	}
	if ans.header.Get("Retry-After") != "1" {
		t.Errorf("Retry-After = %q, want 1 (200ms rounded up)", ans.header.Get("Retry-After"))
	}
	if ans.body["error"] != "storage-slow" {
		t.Errorf("the code = %v, want storage-slow", ans.body["error"])
	}
	if msg, _ := ans.body["message"].(string); !strings.Contains(msg, "batch was not accepted") {
		t.Errorf("the message = %q, want the admission's", msg)
	}
	if reqs := e.fake.Requests(); len(reqs) != 0 {
		t.Errorf("the backend received %d requests, want none: %v", len(reqs), reqs)
	}
	if n := e.rows(t, "SELECT COUNT(*) FROM upload_batches"); n != 0 {
		t.Errorf("upload_batches holds %d rows, want none", n)
	}
	if got := metricread.Counter(t, e.m.Registry(), "testorama_storage_backpressure_total", "stage", "admission"); got != 1 {
		t.Errorf("backpressure_total{admission} = %v, want 1", got)
	}
	if n := len(e.logs.lines(slog.LevelError, "")); n != 0 {
		t.Errorf("%d ERROR lines at a saturated gate, want none", n)
	}
}

// TestPin7The429EndToEndUnderLoad: the server on the fake (200ms a PUT,
// max_inflight 1, inflight_wait 100ms); three concurrent 20-file batches;
// at least one answer is 429 with Retry-After, and once the retries land
// every file is in the DB exactly once. Mutant: the classification removed
// (the refusal a 500).
func TestPin7The429EndToEndUnderLoad(t *testing.T) {
	e := newBackpressureEnv(t, storage.OpenOptions{MaxInflight: 1, InflightWait: 100 * time.Millisecond}, 64, nil)
	e.fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			return 200 * time.Millisecond
		}
		return 0
	}
	path := "/api/v1/projects/proj/uploads"
	var saw429 atomic.Bool
	var mu sync.Mutex
	var wg sync.WaitGroup
	for b := 0; b < 3; b++ {
		wg.Add(1)
		go func(b int) {
			defer wg.Done()
			files := resultsOf(20, 300, b*20)
			hdr := map[string]string{"X-Testrun-Ref": fmt.Sprintf("ci#%d", b)}
			for attempt := 0; attempt < 10; attempt++ {
				ans := e.post(t, e.ts.Client(), path, files, hdr)
				switch ans.status {
				case http.StatusOK:
					if ra := ans.header.Get("Retry-After"); ra != "" {
						t.Errorf("a 200 carried Retry-After %q", ra)
					}
					return
				case http.StatusTooManyRequests:
					mu.Lock()
					if ans.header.Get("Retry-After") == "" {
						t.Errorf("a 429 without Retry-After: %v", ans.body)
					} else {
						saw429.Store(true)
					}
					mu.Unlock()
					time.Sleep(250 * time.Millisecond)
				default:
					mu.Lock()
					t.Errorf("batch %d answered %d: %v", b, ans.status, ans.body)
					mu.Unlock()
					return
				}
			}
			mu.Lock()
			t.Errorf("batch %d never landed", b)
			mu.Unlock()
		}(b)
	}
	wg.Wait()
	if !saw429.Load() {
		t.Fatal("three concurrent batches at max_inflight 1 drew no 429")
	}
	if n := e.rows(t, "SELECT COUNT(*) FROM upload_files WHERE status IN ('stored','indexed')"); n != 60 {
		t.Errorf("upload_files holds %d landed rows, want the 60 files", n)
	}
	if n := e.rows(t, "SELECT COUNT(*) FROM (SELECT 1 FROM upload_files GROUP BY testrun_id, filename HAVING COUNT(*) > 1)"); n != 0 {
		t.Errorf("%d files landed twice", n)
	}
	if n := e.rows(t, "SELECT COUNT(*) FROM test_results"); n != 60 {
		t.Errorf("test_results holds %d rows, want 60", n)
	}
	if n := len(e.logs.lines(slog.LevelError, "")); n != 0 {
		t.Errorf("%d ERROR lines under load, want none (a 429 is not a fault)", n)
	}
	if got := metricread.CounterSum(t, e.m.Registry(), "testorama_storage_backpressure_total"); got < 1 {
		t.Errorf("backpressure_total = %v, want at least one refusal", got)
	}
}

// TestPin10TheAcceptedBatchSurvivesItsClient: the fake delays a PUT 300ms;
// the client cancels its request after the fake saw the first PUT; the
// batch's results are in the DB, batches_total gained one committed and no
// rolled_back, no ERROR line, and the two Info lines are present. Mutant:
// the ingest left on the request's own context reds it with a rolled-back
// batch.
func TestPin10TheAcceptedBatchSurvivesItsClient(t *testing.T) {
	e := newBackpressureEnv(t, storage.OpenOptions{}, 64, nil)
	firstPut := make(chan struct{}, 1)
	var once sync.Once
	e.fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			once.Do(func() { close(firstPut) })
			return 300 * time.Millisecond
		}
		return 0
	}
	client := &http.Client{Transport: &http.Transport{}}
	reqCtx, cancel := context.WithCancel(context.Background())
	// The client goes away once the backend holds the first PUT.
	go func() {
		<-firstPut
		cancel()
	}()
	type answer struct {
		err error
	}
	done := make(chan answer, 1)
	go func() {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		for name, content := range resultsOf(3, 300, 0) {
			part, err := writer.CreateFormFile(name, name)
			if err != nil {
				done <- answer{err}
				return
			}
			_, _ = part.Write(content)
		}
		_ = writer.Close()
		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, e.ts.URL+"/api/v1/projects/proj/uploads", body)
		if err != nil {
			done <- answer{err}
			return
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("X-Testrun-Ref", "ci#gone")
		resp, err := client.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		done <- answer{err}
	}()
	select {
	case a := <-done:
		if a.err == nil {
			t.Fatal("the cancelled request completed: the client never went away")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request neither completed nor was cancelled")
	}
	// The accepted batch lands whatever the client did.
	deadline := time.Now().Add(10 * time.Second)
	for e.rows(t, "SELECT COUNT(*) FROM test_results") < 3 {
		if time.Now().After(deadline) {
			t.Fatalf("the batch's results never landed: %d rows", e.rows(t, "SELECT COUNT(*) FROM test_results"))
		}
		time.Sleep(10 * time.Millisecond)
	}
	// The finish line follows the landing; give it a beat.
	for len(e.logs.lines(slog.LevelInfo, "ingest: batch finished without its client")) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("the 'finished without its client' line never came")
		}
		time.Sleep(10 * time.Millisecond)
	}
	reg := e.m.Registry()
	if got := metricread.Counter(t, reg, "testorama_ingest_batches_total", "project", "proj", "outcome", "committed"); got != 1 {
		t.Errorf("ingest_batches_total{committed} = %v, want 1", got)
	}
	if got := metricread.Counter(t, reg, "testorama_ingest_batches_total", "project", "proj", "outcome", "rolled_back"); got != 0 {
		t.Errorf("ingest_batches_total{rolled_back} = %v, want 0", got)
	}
	if n := len(e.logs.lines(slog.LevelError, "")); n != 0 {
		t.Errorf("%d ERROR lines after the client left, want none: %+v", n, e.logs.lines(slog.LevelError, ""))
	}
	if n := len(e.logs.lines(slog.LevelInfo, "ingest: batch accepted")); n != 1 {
		t.Errorf("%d 'batch accepted' lines, want 1", n)
	}
	if n := len(e.logs.lines(slog.LevelInfo, "ingest: client went away; the accepted batch continues")); n != 1 {
		t.Errorf("%d 'client went away' lines, want 1", n)
	}
	if n := len(e.logs.lines(slog.LevelInfo, "ingest: batch finished without its client")); n != 1 {
		t.Errorf("%d 'finished without its client' lines, want 1", n)
	}
	// The three lines read one story, in print order (ingest_farewell.go,
	// the code review's D3): accepted, then the continuation, then the end
	// without its client — never a continuation after an end.
	if !e.logs.inOrder("ingest: batch accepted", "ingest: client went away; the accepted batch continues", "ingest: batch finished without its client") {
		t.Errorf("the lines do not read accepted → continues → finished without its client in print order")
	}
	// The client's retry converges: every file answers noop, no write.
	before := metricread.CounterSum(t, reg, "testorama_storage_s3_requests_total", "method", "put")
	ans := e.post(t, e.ts.Client(), "/api/v1/projects/proj/uploads", resultsOf(3, 300, 0), map[string]string{"X-Testrun-Ref": "ci#gone"})
	if ans.status != http.StatusOK {
		t.Fatalf("the re-send answered %d: %v", ans.status, ans.body)
	}
	noops := 0
	if files, ok := ans.body["files"].([]any); ok {
		for _, f := range files {
			if m, ok := f.(map[string]any); ok && m["status"] == "noop" {
				noops++
			}
		}
	}
	if noops != 6 {
		t.Errorf("%d of the re-sent files answered noop, want all 6: %v", noops, ans.body["files"])
	}
	if after := metricread.CounterSum(t, reg, "testorama_storage_s3_requests_total", "method", "put"); after != before {
		t.Errorf("the re-send wrote: s3 PUTs %v → %v, want unchanged", before, after)
	}
}

// TestPin11TheMetricsOfOneBatchThroughTheServer: ten results and three
// large attachments through the server: the interface counters gain put 4,
// the duration counts the same, op_bytes_total the bytes; the wire plane
// reads put 4, head 0, post 0, retries 0; objects_written{committed} one
// sample of 4.
func TestPin11TheMetricsOfOneBatchThroughTheServer(t *testing.T) {
	e := newBackpressureEnv(t, storage.OpenOptions{}, 64, nil)
	files := resultsOf(3, 100<<10, 0)
	for i := 4; i <= 10; i++ {
		files[fmt.Sprintf("%02d-result.json", i)] = resultJSON(i, nil)
	}
	if ans := e.post(t, e.ts.Client(), "/api/v1/projects/proj/uploads", files, map[string]string{"X-Testrun-Ref": "ci#m"}); ans.status != http.StatusOK {
		t.Fatalf("the batch answered %d: %v", ans.status, ans.body)
	}
	reg := e.m.Registry()
	if got := metricread.Counter(t, reg, "testorama_storage_ops_total", "backend", "s3", "op", "put", "outcome", "ok"); got != 4 {
		t.Errorf("storage_ops_total{s3, put, ok} = %v, want 4", got)
	}
	if got := metricread.HistogramSamples(t, reg, "testorama_storage_op_duration_seconds", "backend", "s3", "op", "put"); got != 4 {
		t.Errorf("op_duration{put} = %d samples, want 4", got)
	}
	if got := metricread.CounterSum(t, reg, "testorama_storage_op_bytes_total", "backend", "s3", "op", "put"); got <= 0 {
		t.Errorf("op_bytes_total{put} = %v, want the bytes", got)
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
}

// TestPin13CloseWaitsForTheDetachedIngests: in the tus pin's own shape — an
// ingest in flight drops its count 150ms in and Close does not return
// before it ended; a wedged count is bounded (log-and-proceed); no ingest,
// instant — and with a REAL detached batch in flight over the fake: Close
// returns only after the ingest ended and no goroutine of it remains.
// Mutant: the wait removed reds the first shape (Close returns at once).
func TestPin13CloseWaitsForTheDetachedIngests(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	origCloseWait := ingestCloseWait
	t.Cleanup(func() { ingestCloseWait = origCloseWait }) // every bound below is restored once
	shortGrace(t, 60*time.Millisecond)                    // a held batch is cancelled once the grace ends
	newBare := func() *Server {
		s := &Server{log: log}
		s.baseCtx, s.stop = context.WithCancel(context.Background())
		return s
	}

	// An ingest in flight: its count drops 150ms in — Close must not
	// return before the ingest is actually gone.
	s := newBare()
	s.ingestWG.Add(1)
	time.AfterFunc(150*time.Millisecond, s.ingestWG.Done)
	drained := make(chan struct{})
	go func() { s.ingestWG.Wait(); close(drained) }()
	start := time.Now()
	s.Close()
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("Close returned after %v — it did not wait for the detached ingest", elapsed)
	}
	if !waitUntil(drained, time.Now().Add(time.Second)) {
		t.Fatal("an ingest is still counted after Close returned")
	}
	s.Close() // idempotent

	// Wedged: the count never drops — Close proceeds at the bound.
	ingestCloseWait = 60 * time.Millisecond
	s2 := newBare()
	s2.ingestWG.Add(1)
	start = time.Now()
	s2.Close()
	elapsed := time.Since(start)
	if elapsed < 50*time.Millisecond {
		t.Fatalf("wedged Close returned after %v — it did not honor the bound", elapsed)
	}
	if elapsed > 5*time.Second {
		t.Fatalf("wedged Close hung for %v — the bound is not bounded", elapsed)
	}
	s2.ingestWG.Done()

	// No ingest at all: nothing to wait on, instant.
	s3 := newBare()
	start = time.Now()
	s3.Close()
	if time.Since(start) > time.Second {
		t.Fatal("Close without a detached ingest must not wait")
	}

	// A REAL detached batch in flight over the fake: Close cancels it with
	// the lifecycle and returns only after it ended — well inside a short
	// bound, with no "did not settle" line. Mutants: the wait removed (Close
	// returns while the batch is still counted); the lifecycle hook dropped
	// (the batch outlives the bound: Close waits it out and warns).
	ingestCloseWait = 500 * time.Millisecond
	e := newBackpressureEnv(t, storage.OpenOptions{}, 64, nil)
	firstPut := make(chan struct{}, 1)
	var once sync.Once
	e.fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			once.Do(func() { close(firstPut) })
			return 30 * time.Second
		}
		return 0
	}
	client := &http.Client{Transport: &http.Transport{}}
	reqCtx, cancel := context.WithCancel(context.Background())
	go func() {
		<-firstPut
		cancel()
	}()
	ended := make(chan struct{})
	go func() {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		for name, content := range resultsOf(3, 300, 0) {
			part, _ := writer.CreateFormFile(name, name)
			_, _ = part.Write(content)
		}
		_ = writer.Close()
		req, _ := http.NewRequestWithContext(reqCtx, http.MethodPost, e.ts.URL+"/api/v1/projects/proj/uploads", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("X-Testrun-Ref", "ci#close")
		resp, err := client.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}
		close(ended)
	}()
	<-firstPut // the accepted batch is in flight
	<-ended    // its client is gone
	drained = make(chan struct{})
	go func() { e.srv.ingestWG.Wait(); close(drained) }()
	start = time.Now()
	e.srv.Close()
	if elapsed := time.Since(start); elapsed >= ingestCloseWait {
		t.Fatalf("Close waited %v for a cancelled ingest, want far below the %v bound", elapsed, ingestCloseWait)
	}
	if !waitUntil(drained, time.Now().Add(time.Second)) {
		t.Fatal("a detached ingest is still counted after Close returned")
	}
	if n := len(e.logs.lines(slog.LevelWarn, "detached batch did not settle")); n != 0 {
		t.Errorf("%d 'did not settle' lines: Close did not cancel the batch with the lifecycle", n)
	}
	// The cancellation is not an internal error: no ERROR line of it.
	if errs := e.logs.lines(slog.LevelError, ""); len(errs) > 0 {
		t.Errorf("%d ERROR lines after the shutdown cancelled the batch, want none: %v", len(errs), errs[0].Message)
	}
	// No goroutine of it remains (the Close pins' own shape: a bounded poll
	// for the frame's last return).
	deadline := time.Now().Add(5 * time.Second)
	for strings.Contains(bpGoroutineDump(), "ingestDetached.func1") {
		if time.Now().After(deadline) {
			t.Fatal("a goroutine of the detached ingest remains after Close")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// TestAShutdownsCancellationIsNotAnInternalError: Close cancels an
// accepted batch mid-flight (the fake holds its first PUT) while its client
// is STILL CONNECTED; the client receives the 503 `shutting-down` with
// Retry-After — never a 500 — and the log carries ONE Warn line naming the
// cancellation and NO ERROR line; the batch counts rolled_back, committed
// none, and no row landed (the master's ruling on the code review's Q6).
// Mutant: the context's short-circuit removed, "ingest internal error" at
// ERROR and a 500.
func TestAShutdownsCancellationIsNotAnInternalError(t *testing.T) {
	const grace = 400 * time.Millisecond
	shortGrace(t, grace)
	e := newBackpressureEnv(t, storage.OpenOptions{}, 64, nil)
	firstPut := make(chan struct{}, 1)
	var once sync.Once
	e.fake.Delay = func(r *http.Request) time.Duration {
		if r.Method == http.MethodPut {
			once.Do(func() { close(firstPut) })
			return 30 * time.Second
		}
		return 0
	}
	type answer struct {
		reply bpReply
		err   error
	}
	done := make(chan answer, 1)
	go func() {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		for name, content := range resultsOf(3, 300, 0) {
			part, _ := writer.CreateFormFile(name, name)
			_, _ = part.Write(content)
		}
		_ = writer.Close()
		req, err := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/proj/uploads", body) // the client waits: no cancel
		if err != nil {
			done <- answer{err: err}
			return
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())
		req.Header.Set("X-Testrun-Ref", "ci#shutdown")
		resp, err := e.ts.Client().Do(req)
		if err != nil {
			done <- answer{err: err}
			return
		}
		raw, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		done <- answer{reply: bpReply{status: resp.StatusCode, header: resp.Header, body: out}}
	}()
	<-firstPut // the accepted batch is in flight, its client waiting
	start := time.Now()
	closed := make(chan struct{})
	go func() { e.srv.Close(); close(closed) }()
	var a answer
	select {
	case a = <-done:
		if took := time.Since(start); took < grace {
			t.Errorf("the batch was cancelled %v into the shutdown, before the grace of %v ended", took, grace)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("the waiting client never received an answer")
	}
	select {
	case <-closed:
	case <-time.After(15 * time.Second):
		t.Fatal("Close never returned")
	}
	if a.err != nil {
		t.Fatalf("the client's request: %v", a.err)
	}
	if a.reply.status != http.StatusServiceUnavailable || a.reply.body["error"] != "shutting-down" {
		t.Fatalf("the shutdown answered %d %v, want the 503 shutting-down", a.reply.status, a.reply.body)
	}
	if ra := a.reply.header.Get("Retry-After"); ra == "" {
		t.Errorf("the 503 carries no Retry-After header: %v", a.reply.header)
	}
	if msg, _ := a.reply.body["message"].(string); !strings.Contains(msg, "nothing was indexed") {
		t.Errorf("the 503's message = %q, want it to say nothing was indexed", msg)
	}
	if errs := e.logs.lines(slog.LevelError, ""); len(errs) > 0 {
		t.Errorf("%d ERROR lines after the shutdown, want none: %v", len(errs), errs[0].Message)
	}
	if n := len(e.logs.lines(slog.LevelWarn, "ingest: batch cancelled by the server's shutdown")); n != 1 {
		t.Errorf("%d 'batch cancelled by the server's shutdown' Warn lines, want 1", n)
	}
	reg := e.m.Registry()
	if got := metricread.Counter(t, reg, "testorama_ingest_batches_total", "project", "proj", "outcome", "rolled_back"); got != 1 {
		t.Errorf("ingest_batches_total{rolled_back} = %v, want 1", got)
	}
	if got := metricread.Counter(t, reg, "testorama_ingest_batches_total", "project", "proj", "outcome", "committed"); got != 0 {
		t.Errorf("ingest_batches_total{committed} = %v, want 0", got)
	}
	if n := e.rows(t, "SELECT COUNT(*) FROM test_results"); n != 0 {
		t.Errorf("%d result rows landed from the cancelled batch, want none", n)
	}
	if n := len(e.logs.lines(slog.LevelWarn, graceExpiredLine)); n != 1 {
		t.Errorf("%d '%s' Warn lines, want 1", n, graceExpiredLine)
	}
	if n := len(e.logs.lines(slog.LevelWarn, "detached batch did not settle")); n != 0 {
		t.Errorf("%d 'did not settle' lines: the batch was not cancelled after the grace", n)
	}
	deadline := time.Now().Add(5 * time.Second)
	for strings.Contains(bpGoroutineDump(), "ingestDetached.func1") {
		if time.Now().After(deadline) {
			t.Fatal("a goroutine of the detached ingest remains after Close")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// graceExpiredLine is Close's one Warn when the shutdown grace runs out.
const graceExpiredLine = "ingest: the shutdown grace expired"

// shortGrace shortens Close's shutdown grace for one test.
func shortGrace(t *testing.T, d time.Duration) {
	t.Helper()
	orig := ingestGrace
	ingestGrace = d
	t.Cleanup(func() { ingestGrace = orig })
}

// TestABatchThatEndsInsideTheGraceIsCommitted (openspec
// fix-batch-queued-small-1224): Close runs while an accepted batch's first
// PUT is held for 300ms; the batch needs less than the grace, so it commits:
// its waiting client reads the 200, the rows are there, and nothing says the
// grace expired. Mutant: the lifecycle ended before the wait, a 503.
func TestABatchThatEndsInsideTheGraceIsCommitted(t *testing.T) {
	shortGrace(t, 8*time.Second)
	e := newBackpressureEnv(t, storage.OpenOptions{}, 64, nil)
	firstPut := make(chan struct{}, 1)
	var once sync.Once
	e.fake.Delay = func(r *http.Request) time.Duration {
		held := time.Duration(0)
		if r.Method == http.MethodPut {
			once.Do(func() { close(firstPut); held = 300 * time.Millisecond })
		}
		return held
	}
	done := make(chan bpReply, 1)
	go func() {
		done <- e.post(t, e.ts.Client(), "/api/v1/projects/proj/uploads", resultsOf(3, 300, 0), map[string]string{"X-Testrun-Ref": "ci#grace"})
	}()
	<-firstPut
	start := time.Now()
	e.srv.Close()
	took := time.Since(start)
	if took < 200*time.Millisecond || took > 5*time.Second {
		t.Errorf("Close took %v: it waits for the batch, not for the whole grace", took)
	}
	if n := e.rows(t, "SELECT COUNT(*) FROM test_results"); n != 3 {
		t.Errorf("%d result rows when Close returned, want the batch's 3", n)
	}
	select {
	case a := <-done:
		if a.status != http.StatusOK {
			t.Errorf("the client read %d %v, want the 200", a.status, a.body)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("the waiting client never received an answer")
	}
	if n := len(e.logs.lines(slog.LevelWarn, graceExpiredLine)); n != 0 {
		t.Errorf("%d grace-expired lines for a batch that ended in time", n)
	}
}

// TestALateBatchMayJoinWhileCloseWaits: a request still served after a late
// HTTP Shutdown may count its batch just as the count reaches zero under
// Close's wait. A sync.WaitGroup reused like that panics ("reused before
// previous Wait has returned"); the server's count must not.
func TestALateBatchMayJoinWhileCloseWaits(t *testing.T) {
	s := &Server{}
	var waiters sync.WaitGroup
	for range 20000 {
		s.ingestWG.Add(1)
		waiters.Add(1)
		go func() {
			defer waiters.Done()
			s.ingestWG.Wait()
		}()
		runtime.Gosched() // the waiter reaches its wait
		s.ingestWG.Done()
		s.ingestWG.Add(1) // the late batch
		s.ingestWG.Done()
	}
	waiters.Wait()
}

// bpGoroutineDump is every goroutine's stack (the external package's
// goroutineDump is not reachable from here).
func bpGoroutineDump() string {
	buf := make([]byte, 1<<20)
	for {
		n := runtime.Stack(buf, true)
		if n < len(buf) {
			return string(buf[:n])
		}
		buf = make([]byte, 2*len(buf))
	}
}

// TestTheErrorWriterClassifiesTheStorageVerdicts: a storage verdict reaching
// the one error writer is never a 500 — the gate's refusal and a slow put
// answer the 429 storage-slow, a slow get the 503, each with Retry-After
// the gate's wait rounded up; the SQLite busy class keeps its 503.
func TestTheErrorWriterClassifiesTheStorageVerdicts(t *testing.T) {
	capture := &bpLogCapture{}
	s := &Server{log: slog.New(capture), storageRetry: 2500 * time.Millisecond}
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{"the gate's refusal of a write", &storage.BusyError{Wait: 2500 * time.Millisecond, Inflight: 8, Limit: 8}, 429},
		{"a slow put", &storage.SlowError{Op: "put", Class: storage.ClassTimeout, Err: context.DeadlineExceeded}, 429},
		{"a slow delete", &storage.SlowError{Op: "delete", Class: storage.ClassServer, Err: context.DeadlineExceeded}, 429},
		{"a slow get", &storage.SlowError{Op: "get", Class: storage.ClassServer, Err: context.DeadlineExceeded}, 503},
		{"a slow head", &storage.SlowError{Op: "head", Class: storage.ClassThrottled, Err: context.DeadlineExceeded}, 503},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		s.writeErr(rec, fmt.Errorf("route: %w", c.err))
		if rec.Code != c.status {
			t.Errorf("%s answered %d, want %d", c.name, rec.Code, c.status)
		}
		if got := rec.Header().Get("Retry-After"); got != "3" {
			t.Errorf("%s: Retry-After = %q, want 3 (2500ms rounded up)", c.name, got)
		}
		var body map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["error"] != "storage-slow" {
			t.Errorf("%s: the code = %v, want storage-slow", c.name, body["error"])
		}
		if n := len(capture.lines(slog.LevelError, "")); n != 0 {
			t.Errorf("%s: the writer logged an ERROR line (a verdict is no fault)", c.name)
		}
	}
	rec := httptest.NewRecorder()
	s.writeErr(rec, &ingest.APIError{Status: 503, Code: "storage-busy", RetryAfterSeconds: 2})
	if rec.Code != 503 || rec.Header().Get("Retry-After") != "2" {
		t.Errorf("the SQLite busy class = %d Retry-After %q, want 503 and 2 (unchanged)", rec.Code, rec.Header().Get("Retry-After"))
	}
}
