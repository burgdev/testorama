// it_reports_attachment_read_test.go — the report's attachment read answers
// by the CAUSE of a failure (openspec fix-attachment-read-failure-distinction;
// the web-ui-reports letter "Missing attachments follow the registry", the
// api-platform letter "The API reference states an attachment read's
// answers"): the route reads the typed errors and answers the one table —
//
//	the storage's not-found, a corrupt frame at the open, an unknown hash
//	  → the placeholder 404 report-attachment-unavailable, byte-identical to
//	    the standing one (the reader's flags untouched: the lazy law)
//	the storage's slow verdict after its retries (a get, a packed member's
//	  ranged read) → the one error writer's read answer: 503 storage-slow
//	  with Retry-After; NOTHING flagged, no ERROR line
//	any other error → the error writer's opaque 500 with one ERROR line
//	the caller left → nothing written, nothing at WARN or ERROR
//
// THE STAGING: the env's store wrapped BELOW the verifying reader
// (readFailureStore: blobstore's erroringStorage pattern over the keys a
// cell names, the stored capability carried so the Reader's pack read meets
// the hook and never walks past it to the backend — serverTally's shape),
// over the COMPRESSED fs backend (production's framing: a frame the decoder
// rejects at the open is C3's). The real verdict path — the fake S3 answering
// 503 to every attempt behind the real SDK client, the retries ending in the
// verdict — is the internal twin's leg (it_reports_attachment_read_internal_
// test.go, on newBackpressureEnv). The standing prune leg of
// TestReportViewerAttachments (it_reports_test.go) is kept where it is.
//
// THE MUTANTS (each reds the cell named): the kinds collapsed back into the
// placeholder (C2 and C4, on the status); a 503 that flags (C2, on the row);
// the corrupt kind moved to the 503 or the 500 (C3); a departure answered
// through the error writer (C5, on the ERROR line); the envelope re-worded or
// the header dropped (C2, on the header or the code).
package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// THE PLACEHOLDER, byte for byte (json.Encoder over a map: keys sorted, one
// trailing newline): serveAttachmentMissing's four keys. C1 and C3 pin it.
const placeholderBody = `{"error":"report-attachment-unavailable","guidance":"report data references it as a placeholder (missed); retention removed the underlying object","message":"the attachment blob is pruned or missing from storage","status":404}` + "\n"

// readFailureStore wraps the env's store BELOW the verifying reader: a read
// of a key a cell named answers what the cell's hook decides — the S3's own
// shape of a slow verdict, a sentinel, or a park until the caller leaves —
// and every other call delegates. It carries the stored capability itself,
// so the Reader's pack read (storage.StoredOr(r.inner)) meets the hook.
type readFailureStore struct {
	storage.Storage
	mu   sync.Mutex
	hook func(ctx context.Context, op, key string) error // nil: delegate
}

var _ storage.Stored = (*readFailureStore)(nil)

func (s *readFailureStore) Unwrap() storage.Storage { return s.Storage }

// setHook installs the hook (nil: every read delegates again).
func (s *readFailureStore) setHook(h func(ctx context.Context, op, key string) error) {
	s.mu.Lock()
	s.hook = h
	s.mu.Unlock()
}

func (s *readFailureStore) fail(ctx context.Context, op, key string) error {
	s.mu.Lock()
	h := s.hook
	s.mu.Unlock()
	if h == nil {
		return nil
	}
	return h(ctx, op, key)
}

func (s *readFailureStore) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := s.fail(ctx, "get", key); err != nil {
		return nil, err
	}
	return s.Storage.Get(ctx, key)
}

func (s *readFailureStore) GetRange(ctx context.Context, key string, offset, length int64) ([]byte, error) {
	if err := s.fail(ctx, "get range", key); err != nil {
		return nil, err
	}
	return storage.StoredOr(s.Storage).GetRange(ctx, key, offset, length)
}

func (s *readFailureStore) PutStored(ctx context.Context, key string, r io.Reader) (storage.Object, error) {
	return storage.StoredOr(s.Storage).PutStored(ctx, key, r)
}

// slowVerdict is the S3's own shape of a read's slow verdict ((*S3).verdict:
// the op and the key in front, the SlowError behind %w, so errors.Is sees
// storage.ErrSlow and errors.As the class).
func slowVerdict(op, key, class string) error {
	return fmt.Errorf("storage: s3 %s %q: %w", op, key, &storage.SlowError{
		Op: op, Class: class, Err: errors.New("attempt budget exhausted: the last attempt answered 503 InternalError"),
	})
}

// readLogCapture keeps every record the server's logger wrote while the env
// lived (the server, its planes and the reader take slog.Default() at their
// construction: the capture is installed before them). Sequential cells only:
// slog's default is the process's.
type readLogCapture struct {
	mu      sync.Mutex
	records []slog.Record
}

func (h *readLogCapture) Enabled(context.Context, slog.Level) bool { return true }
func (h *readLogCapture) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	h.records = append(h.records, r)
	h.mu.Unlock()
	return nil
}
func (h *readLogCapture) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *readLogCapture) WithGroup(string) slog.Handler      { return h }

// text is the record's message and its attributes' values on one line.
func recordText(r slog.Record) string {
	var b strings.Builder
	b.WriteString(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		b.WriteByte(' ')
		b.WriteString(a.Value.String())
		return true
	})
	return b.String()
}

// count answers how many records at level carry text in their message or
// attributes (the route's ERROR line names the attachment through the
// synthesizer's wrap: a parallel cell's lines never match).
func (h *readLogCapture) count(level slog.Level, text string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	n := 0
	for _, r := range h.records {
		if r.Level == level && strings.Contains(recordText(r), text) {
			n++
		}
	}
	return n
}

// readEnv is newEnv's shape (it_packs_test.go's newPackEnv: a local boot
// with the store wrapped) over the compressed fs backend, its logger
// captured.
type readEnv struct {
	*env
	fs   *storage.FS
	cz   *storage.Compressed
	fail *readFailureStore
	logs *readLogCapture
}

// newReadEnv boots the server on the wrapped compressed store; cfgFn tunes
// the config (the content plane), ceiling > 0 turns the pack ceiling on
// (small attachments become pack members).
func newReadEnv(t *testing.T, cfgFn func(*config.Config), ceiling int64) *readEnv {
	t.Helper()
	dir := envTempDir(t)
	ctx := context.Background()
	d, err := server.OpenEnvDB(t, ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	fs, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cz, err := storage.NewCompressed(fs, storage.DefaultCompression())
	if err != nil {
		t.Fatalf("open compressed storage: %v", err)
	}
	fail := &readFailureStore{Storage: cz}
	logs := &readLogCapture{}
	prev := slog.Default()
	slog.SetDefault(slog.New(logs))
	t.Cleanup(func() { slog.SetDefault(prev) })
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits:             config.Limits{MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20, MaxMultipartParts: 20000, ZipBombFactor: 10},
	}
	if cfgFn != nil {
		cfgFn(cfg)
	}
	svcOpts := ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	}
	if ceiling > 0 {
		svcOpts.PackCeiling = ceiling
	}
	svc := ingest.NewService(d, fail, svcOpts)
	srv := server.New(cfg, d, fail, svc, nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		srv.Close()
		_ = d.Close()
	})
	return &readEnv{
		env:  &env{ts: ts, srv: srv, dbh: d, store: fs, svc: svc, client: ts.Client()},
		fs:   fs,
		cz:   cz,
		fail: fail,
		logs: logs,
	}
}

// attRow is one attachment of the run: its hash, its storage ref and the
// result carrying it (the API's result-scoped stream is keyed by the pair).
type attRow struct {
	hash, ref, result string
}

func oneAttachment(t *testing.T, e *env, runID, name string) attRow {
	t.Helper()
	var a attRow
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT hash, ref, result_id FROM attachments WHERE testrun_id = ? AND name = ? AND deleted_at IS NULL LIMIT 1`), runID, name).
		Scan(&a.hash, &a.ref, &a.result); err != nil {
		t.Fatalf("attachment %s of %s: %v", name, runID, err)
	}
	return a
}

const mountPath = "/testruns/%s/report/awesome/data/attachments/%s"

func apiAttachmentPath(project, runID string, a attRow) string {
	return fmt.Sprintf("/api/v1/projects/%s/testruns/%s/results/%s/attachments/%s", project, runID, a.result, a.hash)
}

// get is getRaw over the env's client, the answer's bytes kept whole.
func get(t *testing.T, e *env, path string) (int, http.Header, []byte) {
	t.Helper()
	return getRaw(t, e, path)
}

// ledgerMissingAt reads the blobs row's flag (0 = whole).
func ledgerMissingAt(t *testing.T, e *env, hash string) int64 {
	t.Helper()
	var missingAt int64
	if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
		`SELECT missing_at FROM blobs WHERE hash = ?`), hash).Scan(&missingAt); err != nil {
		t.Fatalf("blobs row of %s: %v", hash, err)
	}
	return missingAt
}

// retryAfterDefault is the gate's wait rounded up where no gate stands (the
// fs backend): the default wait, the writer's Retry-After.
func retryAfterDefault() int {
	return int(math.Ceil(float64(storage.DefaultInflightWait) / float64(time.Second)))
}

// assertSlowAnswer reads the one error writer's read answer off the wire:
// 503, code storage-slow, the message by class, the standing guidance,
// Retry-After the gate's wait rounded up, no-store, no ETag — verbatim,
// never re-worded by the route.
func assertSlowAnswer(t *testing.T, where, class string, status int, hdr http.Header, body []byte) {
	t.Helper()
	t.Logf("%s: the answer on the wire: status=%d headers=%v body=%q", where, status, hdr, body)
	if status != http.StatusServiceUnavailable {
		t.Errorf("%s: status %d, want 503 (a storage that did not answer is the writer's read answer, never the placeholder): %s", where, status, body)
		return
	}
	var got map[string]any
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatalf("%s: the answer is not JSON: %v (%q)", where, err, body)
	}
	if got["error"] != "storage-slow" {
		t.Errorf("%s: error = %v, want storage-slow", where, got["error"])
	}
	if want := "the object storage did not answer within its budget (" + class + "); the request was not served"; got["message"] != want {
		t.Errorf("%s: message = %q, want the writer's own %q", where, got["message"], want)
	}
	if want := "retry shortly with the same request (uploads are idempotent); the testo CLI waits the Retry-After automatically"; got["guidance"] != want {
		t.Errorf("%s: guidance = %q, want the writer's own %q", where, got["guidance"], want)
	}
	ra := hdr.Get("Retry-After")
	secs, err := strconv.Atoi(ra)
	if err != nil || secs < 1 {
		t.Errorf("%s: Retry-After = %q, want the gate's wait rounded up (at least 1)", where, ra)
	} else if want := retryAfterDefault(); secs != want {
		t.Errorf("%s: Retry-After = %d, want %d (the default wait, %s, rounded up)", where, secs, want, storage.DefaultInflightWait)
	}
	if cc := hdr.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("%s: Cache-Control = %q, want no-store", where, cc)
	}
	if et := hdr.Get("ETag"); et != "" {
		t.Errorf("%s: ETag = %q, want none on an error answer", where, et)
	}
}

// assertPresentAfter asserts what a slow answer leaves behind: the ledger
// row unflagged, no ERROR line naming the attachment, and the next report
// status and the result's attachments list saying present (the synthesis
// makes no storage call: the hook stays on).
func assertPresentAfter(t *testing.T, e *readEnv, project, runID string, a attRow) {
	t.Helper()
	if m := ledgerMissingAt(t, e.env, a.hash); m != 0 {
		t.Errorf("blobs.missing_at = %d, want 0 (a verdict is no evidence: nothing is flagged)", m)
	}
	if n := e.logs.count(slog.LevelError, a.hash); n != 0 {
		t.Errorf("%d ERROR line(s) name the attachment (a verdict is no fault)", n)
	}
	stStatus, _, sbody := getJSON(t, e.env, "/api/v1/projects/"+project+"/testruns/"+runID+"/report")
	if stStatus != 200 {
		t.Fatalf("report status = %d: %v", stStatus, sbody)
	}
	if data, _ := sbody["data"].(map[string]any); data["synthesis_ok"] != "ok" {
		t.Errorf("synthesis_ok after the slow answer = %v, want ok (the attachment is present)", data["synthesis_ok"])
	}
	stStatus, _, lbody := getJSON(t, e.env, "/api/v1/projects/"+project+"/testruns/"+runID+"/results/"+a.result+"/attachments")
	if stStatus != 200 {
		t.Fatalf("attachments list = %d: %v", stStatus, lbody)
	}
	items, _ := lbody["data"].([]any)
	found := false
	for _, it := range items {
		m, _ := it.(map[string]any)
		if m["hash"] == a.hash {
			found = true
			if m["missed"] != false {
				t.Errorf("the list's item for %s: missed = %v, want false", a.hash, m["missed"])
			}
		}
	}
	if !found {
		t.Errorf("the list names no item for %s: %v", a.hash, lbody)
	}
}

// C2 — the storage did not answer: on every road the report's attachment
// read streams from, the storage's slow verdict (the S3's own shape, after
// its retries) is the one error writer's read answer — 503 storage-slow with
// Retry-After — and nothing is flagged or logged. BEFORE the cure every leg
// answered the placeholder 404 report-attachment-unavailable (the hole, on
// record under the lane's logs: hole-on-base.log).
//
// Mutants: the kinds collapsed back into the placeholder (reds on the
// status); a 503 that flags (reds on the row); the envelope re-worded or the
// header dropped (reds on the code or the header).
func TestAttachmentReadCauseStorageDidNotAnswer(t *testing.T) {
	t.Run("the mount, a blob key's get", func(t *testing.T) {
		e := newReadEnv(t, nil, 0)
		runID := seedEmbedded(t, e.env, "rep", "run-slow", false)
		a := oneAttachment(t, e.env, runID, "screenshot")
		if storage.IsPackRef(a.ref) {
			t.Fatalf("the attachment's ref %q names a pack member, want a blob key", a.ref)
		}
		e.fail.setHook(func(_ context.Context, op, key string) error {
			if op == "get" && key == a.ref {
				return slowVerdict(op, key, storage.ClassServer)
			}
			return nil
		})
		status, hdr, body := get(t, e.env, fmt.Sprintf(mountPath, runID, a.hash))
		assertSlowAnswer(t, "the mount", storage.ClassServer, status, hdr, body)
		assertPresentAfter(t, e, "rep", runID, a)
	})

	t.Run("the API's result-scoped stream", func(t *testing.T) {
		e := newReadEnv(t, nil, 0)
		runID := seedEmbedded(t, e.env, "rep", "run-slow", false)
		a := oneAttachment(t, e.env, runID, "screenshot")
		e.fail.setHook(func(_ context.Context, op, key string) error {
			if op == "get" && key == a.ref {
				return slowVerdict(op, key, storage.ClassTimeout)
			}
			return nil
		})
		status, hdr, body := get(t, e.env, apiAttachmentPath("rep", runID, a))
		assertSlowAnswer(t, "the API's stream", storage.ClassTimeout, status, hdr, body)
		assertPresentAfter(t, e, "rep", runID, a)
	})

	t.Run("the mount, a packed member's ranged read", func(t *testing.T) {
		e := newReadEnv(t, nil, 64<<10)
		runID := seedEmbedded(t, e.env, "rep", "run-slow-pack", false)
		a := oneAttachment(t, e.env, runID, "screenshot")
		packKey, _, ok := storage.PackRefParts(a.ref)
		if !ok {
			t.Fatalf("the attachment's ref %q names no pack member (the ceiling is on)", a.ref)
		}
		e.fail.setHook(func(_ context.Context, op, key string) error {
			if op == "get range" && key == packKey {
				return slowVerdict(op, key, storage.ClassServer)
			}
			return nil
		})
		status, hdr, body := get(t, e.env, fmt.Sprintf(mountPath, runID, a.hash))
		assertSlowAnswer(t, "the mount (a packed member)", storage.ClassServer, status, hdr, body)
		if m := ledgerMissingAt(t, e.env, a.hash); m != 0 {
			t.Errorf("blobs.missing_at = %d, want 0", m)
		}
		var packFlag int64
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT missing_at FROM raw_packs WHERE storage_key = ?`), packKey).Scan(&packFlag); err != nil {
			t.Fatalf("raw_packs row of %s: %v", packKey, err)
		}
		if packFlag != 0 {
			t.Errorf("raw_packs.missing_at = %d, want 0 (a verdict flags the pack no more than the row)", packFlag)
		}
		assertPresentAfter(t, e, "rep", runID, a)
	})

	t.Run("the user-content plane's signed URL", func(t *testing.T) {
		e := newReadEnv(t, func(cfg *config.Config) {
			cfg.UserContentDomain = "usercontent.example.test"
			cfg.KeyPepper = "attachment-read-test-pepper"
			cfg.AuthAllowedHosts = append(cfg.AuthAllowedHosts, "usercontent.example.test")
		}, 0)
		runID := seedWithHTML(t, e.env, "rep", "run-slow-uc")
		a := oneAttachment(t, e.env, runID, "uc-page")
		// The mount mints the signed URL while the store answers (the
		// redirect decision is a read too): the content host is what fails.
		nofollow := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		req, err := http.NewRequest(http.MethodGet, e.ts.URL+fmt.Sprintf(mountPath, runID, a.hash), nil)
		if err != nil {
			t.Fatal(err)
		}
		res, err := nofollow.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		if res.StatusCode != http.StatusFound {
			t.Fatalf("the mount's answer for a document-capable attachment = %d, want 302 to the content host", res.StatusCode)
		}
		loc, err := url.Parse(res.Header.Get("Location"))
		if err != nil || loc.Host != "usercontent.example.test" {
			t.Fatalf("Location = %q, want the content host's signed URL", res.Header.Get("Location"))
		}
		e.fail.setHook(func(_ context.Context, op, key string) error {
			if op == "get" && key == a.ref {
				return slowVerdict(op, key, storage.ClassServer)
			}
			return nil
		})
		creq, err := http.NewRequest(http.MethodGet, e.ts.URL+loc.RequestURI(), nil)
		if err != nil {
			t.Fatal(err)
		}
		creq.Host = loc.Host // the content host is a vhost of this process (ucGet's shape)
		cres, err := nofollow.Do(creq)
		if err != nil {
			t.Fatal(err)
		}
		raw, _ := io.ReadAll(cres.Body)
		_ = cres.Body.Close()
		assertSlowAnswer(t, "the user-content plane", storage.ClassServer, cres.StatusCode, cres.Header, raw)
		assertPresentAfter(t, e, "rep", runID, a)
	})
}

// seedWithHTML seeds the embedded fixture plus one HTML attachment on the
// passed result (ucSeed's shape): the document-capable class the content
// plane redirects.
func seedWithHTML(t *testing.T, e *env, project, ref string) string {
	t.Helper()
	files := embedFixture(t)
	files["uc-page-attachment.html"] = []byte("<html><body><p>page source</p></body></html>")
	var res map[string]any
	if err := json.Unmarshal(files["00-login-passed-result.json"], &res); err != nil {
		t.Fatal(err)
	}
	res["attachments"] = append(res["attachments"].([]any), map[string]any{"name": "uc-page", "source": "uc-page-attachment.html", "type": "text/html"})
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	files["00-login-passed-result.json"] = raw
	resp, body := e.postMultipart(t, "/api/v1/projects/"+project+"/uploads", files, map[string]string{"X-Testrun-Ref": ref})
	if resp.StatusCode != 200 {
		t.Fatalf("seed upload %s: status %d body %v", ref, resp.StatusCode, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRunId in %v", body)
	}
	return id
}

// assertPlaceholder reads the placeholder off the wire: 404, the four keys
// BYTE-IDENTICAL to the standing answer (serveAttachmentMissing), no-store.
func assertPlaceholder(t *testing.T, where string, status int, hdr http.Header, body []byte) {
	t.Helper()
	t.Logf("%s: the answer on the wire: status=%d headers=%v body=%q", where, status, hdr, body)
	if status != http.StatusNotFound {
		t.Errorf("%s: status %d, want 404 (the placeholder)", where, status)
	}
	if string(body) != placeholderBody {
		t.Errorf("%s: the placeholder's bytes moved:\n got %q\nwant %q", where, body, placeholderBody)
	}
	if cc := hdr.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("%s: Cache-Control = %q, want no-store", where, cc)
	}
	if ct := hdr.Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("%s: Content-Type = %q, want the JSON writer's", where, ct)
	}
	if et := hdr.Get("ETag"); et != "" {
		t.Errorf("%s: ETag = %q, want none on the placeholder", where, et)
	}
}

// C1 — the absent object: the prune through the store (TestReportViewerAttachments'
// standing leg, kept), the placeholder's four keys byte-identical to the
// base's (hole-on-base.log), no-store; the read flags the row (the lazy law:
// the reader's, untouched) and a second read writes nothing; an unknown hash
// answers the same placeholder (the synthesizer's typed not-found) and flags
// nothing. Mutant: the placeholder re-worded (reds on the bytes).
func TestAttachmentReadCauseAbsentObject(t *testing.T) {
	e := newReadEnv(t, nil, 0)
	runID := seedEmbedded(t, e.env, "rep", "run-absent", false)
	a := oneAttachment(t, e.env, runID, "screenshot")
	mount := fmt.Sprintf(mountPath, runID, a.hash)

	// Present first: the stream answers, the row whole.
	status, _, _ := get(t, e.env, mount)
	if status != 200 {
		t.Fatalf("a present attachment answered %d, want the stream", status)
	}
	if m := ledgerMissingAt(t, e.env, a.hash); m != 0 {
		t.Fatalf("blobs.missing_at = %d before any miss, want 0", m)
	}

	// Retention prunes the blob through the storage API (the standing leg's
	// way; the fs backend fans blobs out while ref stays the logical key).
	if err := e.fs.Delete(context.Background(), a.ref); err != nil {
		t.Fatalf("prune blob: %v", err)
	}
	status, hdr, body := get(t, e.env, mount)
	assertPlaceholder(t, "the pruned object", status, hdr, body)
	if m := ledgerMissingAt(t, e.env, a.hash); m == 0 {
		t.Fatal("blobs.missing_at = 0 after the not-found read, want the reader's flag (the lazy law, untouched)")
	}
	stStatus, _, sbody := getJSON(t, e.env, "/api/v1/projects/rep/testruns/"+runID+"/report")
	if stStatus != 200 {
		t.Fatalf("report status = %d: %v", stStatus, sbody)
	}
	if data, _ := sbody["data"].(map[string]any); data["synthesis_ok"] != "partial" {
		t.Errorf("synthesis_ok after the prune = %v, want partial", data["synthesis_ok"])
	}

	// A second read writes nothing: the stamp hand-set, read again, it stands.
	if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(`UPDATE blobs SET missing_at = 5 WHERE hash = ?`), a.hash); err != nil {
		t.Fatal(err)
	}
	status, hdr, body = get(t, e.env, mount)
	assertPlaceholder(t, "the pruned object, second read", status, hdr, body)
	if m := ledgerMissingAt(t, e.env, a.hash); m != 5 {
		t.Errorf("the second miss wrote again: missing_at = %d, want the standing 5", m)
	}

	// An unknown hash: the same placeholder, and nothing is flagged.
	status, hdr, body = get(t, e.env, fmt.Sprintf(mountPath, runID, "deadbeef"))
	assertPlaceholder(t, "an unknown hash", status, hdr, body)
	if n := e.logs.count(slog.LevelError, "deadbeef"); n != 0 {
		t.Errorf("%d ERROR line(s) name the unknown hash (a not-found is no fault)", n)
	}
}

// corruptAtTheOpen is the lazy law's staging (TestP10LiveReadFlagsOnceAndTheNextBuildMisses,
// TestReaderDecoderRejectionFlags): a framed object written through the
// compressed store, then its frame header's reserved bit set on disk — the
// decoder rejects it AT THE OPEN (storage.ErrCorrupt).
func corruptAtTheOpen(t *testing.T, e *readEnv, ref string) {
	t.Helper()
	if _, err := e.cz.Put(context.Background(), ref, bytes.NewReader([]byte("a framed object that will be corrupted"))); err != nil {
		t.Fatal(err)
	}
	org, hash, _ := storage.BlobKeyParts(ref)
	path := filepath.Join(e.fs.Root(), org, "blobs", hash[:2], hash)
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the test's own storage root (the env's temp objects dir) joined with the attachment's sharded path (fix-lint-gosec, R-LG-4)
	if err != nil {
		t.Fatal(err)
	}
	raw[9] |= 1 << 3                                       // the frame header's reserved bit
	if err := os.WriteFile(path, raw, 0o600); err != nil { //nolint:gosec // G703: the test's own storage root (the env's temp objects dir) joined with the attachment's sharded path (fix-lint-gosec, R-LG-4)
		t.Fatal(err)
	}
}

// C3 — a corrupt object at the open: the placeholder, byte-identical to C1's
// (the standing answer: the lazy law's treatment of a bad object IS a missing
// one — flagged, missed by the next synthesis); the row flagged by the reader,
// no ERROR line (the reader logs its verdict at WARN). Mutant: the corrupt
// kind moved to the 503 or the 500 (reds on the status).
func TestAttachmentReadCauseCorruptAtTheOpen(t *testing.T) {
	e := newReadEnv(t, nil, 0)
	runID := seedEmbedded(t, e.env, "rep", "run-corrupt", false)
	a := oneAttachment(t, e.env, runID, "screenshot")
	corruptAtTheOpen(t, e, a.ref)

	status, hdr, body := get(t, e.env, fmt.Sprintf(mountPath, runID, a.hash))
	assertPlaceholder(t, "a corrupt frame at the open, the mount", status, hdr, body)
	status, hdr, body = get(t, e.env, apiAttachmentPath("rep", runID, a))
	assertPlaceholder(t, "a corrupt frame at the open, the API's stream", status, hdr, body)

	if m := ledgerMissingAt(t, e.env, a.hash); m == 0 {
		t.Error("blobs.missing_at = 0 after the rejected frame, want the reader's flag")
	}
	if n := e.logs.count(slog.LevelError, a.hash); n != 0 {
		t.Errorf("%d ERROR line(s) name the attachment (the reader's WARN is the verdict's own)", n)
	}
	stStatus, _, sbody := getJSON(t, e.env, "/api/v1/projects/rep/testruns/"+runID+"/report")
	if stStatus != 200 {
		t.Fatalf("report status = %d: %v", stStatus, sbody)
	}
	if data, _ := sbody["data"].(map[string]any); data["synthesis_ok"] != "partial" {
		t.Errorf("synthesis_ok after the rejected frame = %v, want partial", data["synthesis_ok"])
	}
}

// assertInternalAnswer reads the error writer's opaque 500 off the wire: code
// internal, the correlation sentence, no-store, no Retry-After.
func assertInternalAnswer(t *testing.T, where string, status int, hdr http.Header, body []byte) {
	t.Helper()
	t.Logf("%s: the answer on the wire: status=%d headers=%v body=%q", where, status, hdr, body)
	if status != http.StatusInternalServerError {
		t.Errorf("%s: status %d, want 500 (the error writer's own answer)", where, status)
	}
	var got map[string]any
	_ = json.Unmarshal(body, &got)
	if got["error"] != "internal" {
		t.Errorf("%s: error = %v, want internal", where, got["error"])
	}
	msg, _ := got["message"].(string)
	if m := regexp.MustCompile(`^internal error; quote correlation id ([0-9A-Za-z]{12}) when reporting this$`).FindStringSubmatch(msg); m == nil {
		t.Errorf("%s: the correlation sentence = %q, want the writer's own (a 12-character id)", where, msg)
	}
	if hdr.Get("Retry-After") != "" {
		t.Errorf("%s: Retry-After = %q, want none on a 500", where, hdr.Get("Retry-After"))
	}
	if cc := hdr.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("%s: Cache-Control = %q, want no-store", where, cc)
	}
}

// C4 — another error: a pack of a format this build does not read
// (storage.ErrPackVersion: injected, then the REAL pack read's own answer over
// an index row of another version) and a disk error answer the error writer's
// opaque 500 with its correlation sentence and ONE ERROR line, and flag
// nothing. Mutant: the fold restored (the placeholder) reds on the status.
func TestAttachmentReadCauseAnotherError(t *testing.T) {
	t.Run("a pack of an unknown format, injected", func(t *testing.T) {
		e := newReadEnv(t, nil, 0)
		runID := seedEmbedded(t, e.env, "rep", "run-other", false)
		a := oneAttachment(t, e.env, runID, "screenshot")
		e.fail.setHook(func(_ context.Context, op, key string) error {
			if op == "get" && key == a.ref {
				return fmt.Errorf("storage: pack %s is TPK9, this build reads TPK%d: %w", key, storage.PackFormatVersion, storage.ErrPackVersion)
			}
			return nil
		})
		status, hdr, body := get(t, e.env, fmt.Sprintf(mountPath, runID, a.hash))
		assertInternalAnswer(t, "the mount", status, hdr, body)
		if n := e.logs.count(slog.LevelError, a.hash); n != 1 {
			t.Errorf("%d ERROR line(s) name the attachment, want exactly one (the writer's)", n)
		}
		if m := ledgerMissingAt(t, e.env, a.hash); m != 0 {
			t.Errorf("blobs.missing_at = %d, want 0 (an operator's fault is no evidence)", m)
		}
	})

	t.Run("a pack of an unknown format, the real pack read", func(t *testing.T) {
		e := newReadEnv(t, nil, 64<<10)
		runID := seedEmbedded(t, e.env, "rep", "run-other-pack", false)
		a := oneAttachment(t, e.env, runID, "screenshot")
		packKey, _, ok := storage.PackRefParts(a.ref)
		if !ok {
			t.Fatalf("the attachment's ref %q names no pack member (the ceiling is on)", a.ref)
		}
		// Present first (the pack reads by range).
		if status, _, _ := get(t, e.env, fmt.Sprintf(mountPath, runID, a.hash)); status != 200 {
			t.Fatalf("a present packed attachment answered %d, want the stream", status)
		}
		if _, err := e.dbh.Write.ExecContext(context.Background(), e.dbh.Rebind(`UPDATE raw_packs SET format_version = 99 WHERE storage_key = ?`), packKey); err != nil {
			t.Fatal(err)
		}
		status, hdr, body := get(t, e.env, fmt.Sprintf(mountPath, runID, a.hash))
		assertInternalAnswer(t, "the mount (a pack of TPK99)", status, hdr, body)
		if n := e.logs.count(slog.LevelError, a.hash); n != 1 {
			t.Errorf("%d ERROR line(s) name the attachment, want exactly one (the writer's)", n)
		}
		var packFlag int64
		if err := e.dbh.Read.QueryRowContext(context.Background(), e.dbh.Rebind(
			`SELECT missing_at FROM raw_packs WHERE storage_key = ?`), packKey).Scan(&packFlag); err != nil {
			t.Fatal(err)
		}
		if packFlag != 0 {
			t.Errorf("raw_packs.missing_at = %d, want 0 (an unknown format is an error, never a miss)", packFlag)
		}
	})

	t.Run("a disk error", func(t *testing.T) {
		e := newReadEnv(t, nil, 0)
		runID := seedEmbedded(t, e.env, "rep", "run-disk", false)
		a := oneAttachment(t, e.env, runID, "screenshot")
		e.fail.setHook(func(_ context.Context, op, key string) error {
			if op == "get" && key == a.ref {
				return fmt.Errorf("storage: fs get: %w", os.ErrPermission)
			}
			return nil
		})
		status, hdr, body := get(t, e.env, fmt.Sprintf(mountPath, runID, a.hash))
		assertInternalAnswer(t, "the mount", status, hdr, body)
		if n := e.logs.count(slog.LevelError, a.hash); n != 1 {
			t.Errorf("%d ERROR line(s) name the attachment, want exactly one (the writer's)", n)
		}
		if m := ledgerMissingAt(t, e.env, a.hash); m != 0 {
			t.Errorf("blobs.missing_at = %d, want 0 (a disk error is no evidence)", m)
		}
	})
}

// writeRecorder records whether the handler wrote ANYTHING (httptest's
// ResponseRecorder defaults its Code to 200: it cannot tell a written 200
// from silence).
type writeRecorder struct {
	hdr    http.Header
	wrote  bool
	status int
	body   bytes.Buffer
}

func (r *writeRecorder) Header() http.Header { return r.hdr }
func (r *writeRecorder) WriteHeader(code int) {
	if !r.wrote {
		r.wrote = true
		r.status = code
	}
}
func (r *writeRecorder) Write(b []byte) (int, error) {
	if !r.wrote {
		r.WriteHeader(http.StatusOK)
	}
	return r.body.Write(b)
}

// C5 — the caller left: a request whose context ends while the store is
// still answering; the store answers the caller's own context error (the
// storage letter's NEVER RETRIED rule: never a verdict, never a miss) and
// the route writes NOTHING and logs nothing at WARN or ERROR. Mutant: the
// departure answered through the error writer (reds on the ERROR line, and
// on the written 500).
func TestAttachmentReadCauseCallerLeft(t *testing.T) {
	e := newReadEnv(t, nil, 0)
	runID := seedEmbedded(t, e.env, "rep", "run-left", false)
	a := oneAttachment(t, e.env, runID, "screenshot")
	entered := make(chan struct{})
	e.fail.setHook(func(ctx context.Context, op, key string) error {
		if op == "get" && key == a.ref {
			close(entered)
			<-ctx.Done() // the store answers only once the caller is gone
			return ctx.Err()
		}
		return nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, e.ts.URL+fmt.Sprintf(mountPath, runID, a.hash), nil).WithContext(ctx)
	rec := &writeRecorder{hdr: http.Header{}}
	done := make(chan struct{})
	go func() {
		e.srv.Handler().ServeHTTP(rec, req)
		close(done)
	}()
	<-entered
	cancel()
	<-done

	// The recorder sits OUTSIDE the chain: a silent handler is finished by
	// the compress middleware's deferred close, which writes the transport's
	// empty 200 (net/http's own implicit 200, made explicit). The route's
	// silence is proven by no error status and no body — never a 500 envelope.
	t.Logf("the departure: the chain wrote status %d, body %q", rec.status, rec.body.String())
	if rec.status >= 400 || rec.body.Len() != 0 {
		t.Errorf("the departure was answered: status %d, body %q (want the transport's empty 200 alone)", rec.status, rec.body.String())
	}
	if n := e.logs.count(slog.LevelWarn, a.hash) + e.logs.count(slog.LevelError, a.hash); n != 0 {
		t.Errorf("%d line(s) at WARN or ERROR name the departure (want none): a caller that left is not a fault", n)
	}
	if m := ledgerMissingAt(t, e.env, a.hash); m != 0 {
		t.Errorf("blobs.missing_at = %d, want 0 (a departure is no evidence)", m)
	}
}
