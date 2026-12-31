// tus resumable-upload plane (openspec: add-tus-uploads) — the protocol
// mount for large artifacts (videos, traces, dumps) where retry-the-batch
// is wrong and byte-level resume is right.
//
//	Mount (per-method patterns, in server.go routes() → routesTus):
//
//	  POST   /api/v1/projects/{p}/testruns/{t}/attachments/upload       creation (+creation-with-upload)
//	  HEAD   /api/v1/projects/{p}/testruns/{t}/attachments/upload/{id}  offset query (resume)
//	  PATCH  /api/v1/projects/{p}/testruns/{t}/attachments/upload/{id}  append bytes
//	  DELETE /api/v1/projects/{p}/testruns/{t}/attachments/upload/{id}  terminate
//	  OPTIONS …upload[/id]                                             protocol discovery
//
// AUTH: the middleware table (internal/auth routes.go) pins every pattern
// above to testruns:write, project-isolated — the wrapper itself never
// scope-checks (spec 08: single enforcement point). The wrapper DOES
// validate ids and binding before tusd runs (defense in depth):
//
//   - the tus {id} must be server-shaped ([A-Za-z0-9_-]{1,64}): tusd's
//     filestore joins the id into a filesystem path (infoPath = dir/id.info),
//     so an unvalidated id would be a traversal-class hole. The mux's
//     single-segment wildcard and its dot-dot redirect are the outer layer;
//     this is the inner one — the same reserved-plane discipline the UI
//     catch-all applies (routes_ui.go): never let a foreign shape reach a
//     path join.
//   - creation validates (project, testRun) exist and the testRun is not
//     closed, then INJECTS the binding into Upload-Metadata (trproject,
//     trtestrun — overwriting any client-supplied copies): the staged .info
//     file durably records which project/testRun the upload belongs to.
//   - HEAD/PATCH/DELETE re-check the recorded binding against the URL:
//     a client may not operate on another project's staged upload by
//     rewriting the URL (the middleware isolates the URL project; the
//     binding check isolates the UPLOAD).
//
// STAGING: tusd filestore + filelocker in {storage_root}/tus-staging/
// (storage.FS.StagingDir — sibling of blobs/, invisible to GC/quota/list).
// Staging is disposable raw bytes; completion promotes them into the
// content-addressed blob store via the SAME ledger-aware landing + attachments-row
// + blobs-ledger transaction + attachment.stored outbox event the batch
// path uses (internal/ingest storeAttachmentBlob is unexported and its
// package is owned by a parallel slice — the SQL is mirrored here and
// pinned by tests that assert parity with the batch lane).
//
// CHECKSUM: tusd v2 dropped the tus 1.0.0 checksum extension (deprecated
// in the protocol); integrity rides Upload-Metadata instead: a sha256 key
// (base64, tus metadata format — raw digest bytes OR the 64-char hex
// string; both accepted) is verified against the finished file by the
// completion consumer — end-to-end across resume boundaries, not
// per-chunk. The wrapper NORMALIZES the declared value to hex at
// creation: raw digest bytes are not valid UTF-8 and the staged .info is
// a JSON round trip (encoding/json replaces invalid UTF-8), so an
// un-normalized checksum could never verify after a server restart
// (pinned by TestTusResumeAcrossServerRestart). A mismatch rejects the
// upload: staged bytes deleted, no attachment row, tus.upload_rejected
// event, loud log.
//
// LOCATION: creation answers a RELATIVE Location (the mount path + id):
// proxy-proof (no scheme/host guessing), resolved by clients against the
// request URL. tusd computes an absolute URL from its static BasePath —
// unusable under a per-project mount — so the wrapper rewrites the header
// on the way out (locationWriter).
//
// EXPIRATION: staged uploads older than the TTL (TESTORAMA_TUS_TTL,
// default 24h) are swept by a registry job (tus-expire, hourly) when this
// process owns the worker role. Completed uploads are deleted by the
// consumer immediately — EXCEPT failed promotes (blob-store or row-insert
// errors) and shutdown-mid-promote leftovers, which are KEPT: the NEXT
// BOOT's recovery pass (recoverStaged in initTus) re-feeds every completed
// leftover through the same promote path, and whatever it cannot land the
// sweep reaps with the other abandoned partials — the tus.upload_rejected
// event explains the failures (review fix: silent loss on row-insert
// failure).
package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/tus/tusd/v2/pkg/filelocker"
	"github.com/tus/tusd/v2/pkg/filestore"
	tusd "github.com/tus/tusd/v2/pkg/handler"
	xslog "golang.org/x/exp/slog"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/storage"
)

// tus mount layout: the protocol subtree under the testRun API.
const (
	tusMountSegment  = "upload"      // final path segment of the mount
	tusStagingDir    = "tus-staging" // storage-root sibling (never inside blobs/)
	tusJobName       = "tus-expire"
	tusMetaProject   = "trproject" // binding metadata keys (server-injected)
	tusMetaTestRun   = "trtestrun"
	tusMetaChecksum  = "sha256"     // client-declared end-to-end checksum
	tusMetaResultRef = "resultfile" // optional: declaring result's source file
)

// tusIDRe is the server-shaped tus id allowlist: tusd's uid tokens are
// URL-safe base (xid); anything else (dots, slashes, escapes) is refused
// BEFORE the filestore joins the id into a path.
var tusIDRe = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// tusPlane is the mounted tus protocol: the unrouted tusd handler (each
// method dispatched by OUR mux), the filestore for staging, and the
// completion consumer. A nil plane (construction failed, e.g. no staging
// dir) still serves the patterns — with 503s — so the route table, the
// auth specs and the OpenAPI artifact stay in lockstep (drift tests pin
// all three to the mounted patterns).
type tusPlane struct {
	handler    *tusd.UnroutedHandler
	store      filestore.FileStore
	stagingDir string
	srv        *Server
	maxSize    int64
	ttl        time.Duration
	workers    int           // completion-pool width (see consume)
	done       chan struct{} // closed when the consumer (recovery + pool) has fully returned (see tusPoolDone)
}

// initTus builds the plane. Failures are loud but non-fatal: the rest of
// the server boots (batch uploads keep working); the tus patterns answer
// 503 with a pointer to the failure.
func (s *Server) initTus() {
	opts := tusOptionsFromEnv(os.Getenv)
	s.tus = s.buildTus(opts)
	if s.tus != nil {
		// OWNERSHIP (fix-tus-pool-race): the completion consumer runs on
		// the server's lifecycle context — it stops accepting events when
		// the server closes and drains its workers instead of running on
		// (the old bare `go s.tus.consume(...)` leaked the pool past
		// Close/DB-teardown: the only off-request plane without a stop
		// signal, promoting against a dying database). Shutdown ordering
		// guarantees no tusd sender is mid-send when the context cancels:
		// tests close the transport BEFORE srv.Close; production never
		// calls Close (process exit owns the lifetime).
		//
		// MUST 2 (review fix-tus-pool-race): done closes only after the
		// whole consumer has RETURNED (boot recovery + poolConsume, which
		// waits out its workers); Server.Close waits on it (bounded) so no
		// worker is still promoting when Close returns.
		//
		// MUST 1 (review fix-tus-pool-race): the BOOT-TIME RECOVERY pass
		// runs FIRST, on this same goroutine — leftover completed uploads
		// from a previous process are promoted BEFORE the pool starts
		// consuming live events (ordering + backpressure for free).
		s.tus.done = make(chan struct{})
		go func() {
			defer close(s.tus.done)
			s.tus.recoverStaged(s.baseCtx, s.log)
			s.tus.consume(s.baseCtx, s.log)
		}()
	}
}

// buildTus resolves staging, store and handler; nil (with a loud log) when
// the plane cannot come up.
func (s *Server) buildTus(opts tusOptions) *tusPlane {
	dir, err := s.tusStagingDir(opts.StagingDir)
	if err != nil {
		s.log.Error("tus: staging dir unusable; resumable uploads disabled", "err", err.Error())
		return nil
	}
	store := filestore.New(dir)
	locker := filelocker.New(dir)
	composer := tusd.NewStoreComposer()
	store.UseIn(composer)
	locker.UseIn(composer)
	h, err := tusd.NewUnroutedHandler(tusd.Config{
		StoreComposer: composer,
		// Empty BasePath: the wrapper rewrites Location to the per-project
		// mount (tusd's static BasePath cannot express a parameterized one).
		BasePath:              "/",
		MaxSize:               opts.MaxSize,
		DisableDownload:       true, // staging is not a serving plane; blobs serve via /files
		NotifyCompleteUploads: true,
		AcquireLockTimeout:    2 * time.Minute,
		Logger:                newTusLogger(s.log),
	})
	if err != nil {
		s.log.Error("tus: handler construction failed; resumable uploads disabled", "err", err.Error())
		return nil
	}
	return &tusPlane{handler: h, store: store, stagingDir: dir, srv: s,
		maxSize: opts.MaxSize, ttl: opts.TTL, workers: opts.Workers}
}

// tusStagingDir resolves the staging plane location: explicit override >
// fs storage root sibling (the default) > TMPDIR fallback (non-fs
// backends, e.g. S3 — local staging still required; loud because TMPDIR
// is often small and volatile).
func (s *Server) tusStagingDir(override string) (string, error) {
	if override != "" {
		// The service's own staging directories: 0750 (nothing but this
		// process reads the staging plane; fix-lint-gosec, R-LG-3).
		if err := os.MkdirAll(override, 0o750); err != nil {
			return "", fmt.Errorf("tus: create TESTORAMA_TUS_STAGING_DIR %q: %w", override, err)
		}
		return override, nil
	}
	if fs := storage.AsFS(s.store); fs != nil {
		return fs.StagingDir(tusStagingDir)
	}
	fallback := filepath.Join(os.TempDir(), "testorama-"+tusStagingDir)
	s.log.Warn("tus: storage backend has no local root; staging in the OS temp dir "+
		"(set TESTORAMA_TUS_STAGING_DIR for a durable location)", "dir", fallback)
	if err := os.MkdirAll(fallback, 0o750); err != nil {
		return "", fmt.Errorf("tus: create temp staging dir: %w", err)
	}
	return fallback, nil
}

// tusOptions are the boot-time knobs. Env-only by design for this slice
// (the config package belongs to a parallel change); migration TODO: fold
// into limits.* once that lands.
type tusOptions struct {
	MaxSize    int64         // 0 = unlimited
	TTL        time.Duration // staged-upload expiration
	StagingDir string        // override (non-fs backends)
	Workers    int           // parallel completion promotions (1..64)
}

func tusOptionsFromEnv(getenv func(string) string) tusOptions {
	opts := tusOptions{TTL: 24 * time.Hour, MaxSize: 5120 << 20, Workers: 4}
	if v := strings.TrimSpace(getenv("TESTORAMA_TUS_MAX_MB")); v != "" {
		if mb, err := strconv.Atoi(v); err == nil && mb >= 0 {
			opts.MaxSize = int64(mb) << 20 // 0 = unlimited (tusd semantics)
		}
	}
	if v := strings.TrimSpace(getenv("TESTORAMA_TUS_TTL")); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			opts.TTL = d
		}
	}
	opts.StagingDir = strings.TrimSpace(getenv("TESTORAMA_TUS_STAGING_DIR"))
	if v := strings.TrimSpace(getenv("TESTORAMA_TUS_WORKERS")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 1 && n <= 64 {
			opts.Workers = n
		}
	}
	return opts
}

// --- routes ---------------------------------------------------------------------

// routesTus mounts the per-method protocol patterns. Always mounted — even
// without a live plane (503) — so mux/auth/OpenAPI stay in lockstep.
func (s *Server) routesTus(m *http.ServeMux) {
	const mount = "/api/v1/projects/{project}/testruns/{testRun}/attachments/upload"
	m.HandleFunc("POST "+mount, s.tusCreate)
	m.HandleFunc("HEAD "+mount+"/{id}", s.tusResource)
	m.HandleFunc("PATCH "+mount+"/{id}", s.tusResource)
	m.HandleFunc("DELETE "+mount+"/{id}", s.tusResource)
	m.HandleFunc("OPTIONS "+mount, s.tusResource)
	m.HandleFunc("OPTIONS "+mount+"/{id}", s.tusResource)
}

// tusUnavailable answers the 503 every pattern gives when the plane is down.
func (s *Server) tusUnavailable(w http.ResponseWriter) {
	s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{
		Status: 503, Code: "tus-unavailable",
		Message: "the resumable-upload plane is not running on this process " +
			"(check the serve log for the staging-dir failure)",
	})
}

// tusCreate is the POST wrapper: validate binding → inject metadata →
// delegate → rewrite Location to the per-project mount.
func (s *Server) tusCreate(w http.ResponseWriter, r *http.Request) {
	if s.tus == nil {
		s.tusUnavailable(w)
		return
	}
	project, testRun := r.PathValue("project"), r.PathValue("testRun")
	if !s.tus.validateBinding(w, r.Context(), project, testRun) {
		return // response written (404/409, ingest-shaped)
	}
	// Creation is uploader activity on the bound run: refresh an open
	// lease (openspec add-upload-lease) so the tus lane's create-PATCH-
	// complete arc keeps a begun session warm at every step.
	s.svc.TouchLeaseIfOpen(r.Context(), testRun)
	// Inject the binding into Upload-Metadata: strip client copies of the
	// reserved keys, then add ours — plus checksum normalization (hex is
	// JSON-durable in the staged .info; raw digest bytes are not). The
	// .info file carries the binding durably across restarts (resume after
	// reboot keeps project isolation).
	meta := tusd.ParseMetadataHeader(r.Header.Get("Upload-Metadata"))
	delete(meta, tusMetaProject)
	delete(meta, tusMetaTestRun)
	if err := normalizeChecksumMeta(meta); err != nil {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{
			Status: 400, Code: "invalid-upload-metadata",
			Message: "sha256 metadata must be the 32 raw digest bytes or the 64-char hex string (base64-encoded per tus)",
		})
		return
	}
	meta[tusMetaProject] = project
	meta[tusMetaTestRun] = testRun
	r2 := r.Clone(r.Context())
	r2.URL.Path = "/"
	r2.Header.Set("Upload-Metadata", tusd.SerializeMetadataHeader(meta))

	lw := &locationWriter{ResponseWriter: w, mount: r.URL.Path}
	s.tus.handler.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.tus.handler.PostFile(w, r)
	})).ServeHTTP(lw, r2)
}

// tusResource is the HEAD/PATCH/DELETE/OPTIONS wrapper: validate the id
// shape, re-check the staged upload's binding against the URL, delegate.
func (s *Server) tusResource(w http.ResponseWriter, r *http.Request) {
	if s.tus == nil {
		s.tusUnavailable(w)
		return
	}
	project, testRun := r.PathValue("project"), r.PathValue("testRun")
	id := r.PathValue("id")
	if id != "" && !tusIDRe.MatchString(id) {
		// Traversal-class guard: tusd's filestore joins this id into a
		// filesystem path; dots and separators must never reach it.
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{
			Status: 404, Code: "upload-not-found", Message: "no such upload"})
		return
	}
	// OPTIONS (no id) skips the binding check: it is protocol discovery,
	// it touches no staged file.
	if id != "" {
		upload, err := s.tus.store.GetUpload(r.Context(), id)
		if err != nil {
			s.tus.delegate(w, r, id) // tusd answers 404 for unknown ids
			return
		}
		info, ierr := upload.GetInfo(r.Context())
		if ierr != nil {
			s.tus.delegate(w, r, id)
			return
		}
		if info.MetaData[tusMetaProject] != project || info.MetaData[tusMetaTestRun] != testRun {
			// No-leak 404, foreign-project shape: the upload is not this
			// URL's to touch (the middleware already isolated the URL's
			// project; this isolates the UPLOAD).
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{
				Status: 404, Code: "upload-not-found", Message: "no such upload"})
			return
		}
		// In-flight PATCH activity refreshes an open upload lease (openspec
		// add-upload-lease): a multi-GB transfer PATCHes for hours and every
		// chunk is uploader activity on the run this mount feeds. Conditional
		// stamp — never OPENS a lease (tus clients that never began the
		// handshake keep today's semantics); HEAD/DELETE ride the same path,
		// harmless and rare next to the PATCH traffic.
		s.svc.TouchLeaseIfOpen(r.Context(), testRun)
	}
	s.tus.delegate(w, r, id)
}

// delegate rewrites the request path to the stripped form tusd's unrouted
// handlers expect ("/" or "/{id}") and dispatches by method. OPTIONS never
// reaches the inner handler — tusd's Middleware answers discovery itself.
func (p *tusPlane) delegate(w http.ResponseWriter, r *http.Request, id string) {
	stripped := "/"
	if id != "" {
		stripped = "/" + id
	}
	r2 := r.Clone(r.Context())
	r2.URL.Path = stripped
	lw := &locationWriter{ResponseWriter: w, mount: strings.TrimSuffix(r.URL.Path, "/"+id)}
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			p.handler.HeadFile(w, r)
		case http.MethodPatch:
			p.handler.PatchFile(w, r)
		case http.MethodDelete:
			p.handler.DelFile(w, r)
		}
	})
	p.handler.Middleware(inner).ServeHTTP(lw, r2)
}

// validateBinding enforces the pre-create rules (task 1.1): the project
// and testRun must exist and the testRun must not be closed. Error shapes
// mirror the ingest lane (byte-identical codes: project-not-found /
// testrun-not-found / testrun-closed) so clients see one failure surface.
func (p *tusPlane) validateBinding(w http.ResponseWriter, ctx context.Context, project, testRun string) bool {
	var lifecycle string
	err := p.srv.db.Read.QueryRowContext(ctx, p.srv.db.Rebind(
		`SELECT lifecycle FROM testruns WHERE id = ? AND project_id = ?`), testRun, project).Scan(&lifecycle)
	if errors.Is(err, sql.ErrNoRows) {
		// Distinguish unknown project from unknown testRun without leaking
		// foreign projects (the middleware's no-leak 404 posture).
		var n int
		if qerr := p.srv.db.Read.QueryRowContext(ctx, p.srv.db.Rebind(
			`SELECT COUNT(1) FROM projects WHERE id = ?`), project).Scan(&n); qerr == nil && n == 0 {
			p.srv.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "project-not-found",
				Message:  "project " + strconv.Quote(project) + " does not exist",
				Guidance: "create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS"})
			return false
		}
		p.srv.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "testrun-not-found",
			Message:  "no testRun " + strconv.Quote(testRun) + " in this project",
			Guidance: "create the testRun first (POST /api/v1/projects/{p}/testruns)"})
		return false
	}
	if err != nil {
		p.srv.writeErr(w, err)
		return false
	}
	if lifecycle == "closed" {
		p.srv.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "testrun-closed",
			Message:  "testRun " + strconv.Quote(testRun) + " is closed; uploads are rejected",
			Guidance: "re-open is not supported; use a new testRun"})
		return false
	}
	return true
}

// normalizeChecksumMeta rewrites the declared sha256 value into its
// canonical 64-char lowercase hex form. tusd decodes the header's base64
// into RAW digest bytes — not valid UTF-8, so the .info JSON round trip
// replaces them with U+FFFD and a checksum declared before a restart
// could never verify after it. Hex is JSON-durable; a client that sent
// hex directly passes through (case-folded). Values that are neither a
// 32-byte digest nor a 64-char hex string are an error (fail loud, not
// fail-open on the end-to-end integrity check).
func normalizeChecksumMeta(meta map[string]string) error {
	v, ok := meta[tusMetaChecksum]
	if !ok {
		return nil
	}
	if h := checksumHex(v); h != "" {
		meta[tusMetaChecksum] = h
		return nil
	}
	return fmt.Errorf("unusable sha256 metadata (%d bytes)", len(v))
}

// checksumHex interprets a declared sha256 value — raw digest bytes
// (base64-decoded by tusd) or an ASCII hex string — as canonical hex;
// "" when the value is not a usable digest.
func checksumHex(declared string) string {
	if len(declared) == 64 && isHexString(declared) {
		return strings.ToLower(declared)
	}
	if len(declared) == 32 {
		return hex.EncodeToString([]byte(declared))
	}
	return ""
}

// isHexString reports whether s consists solely of hex digits.
func isHexString(s string) bool {
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

// --- Location header ------------------------------------------------------------

// locationWriter rewrites tusd's absolute Location (static BasePath +
// id) into the per-project mount-relative form. Implements Unwrap so
// http.NewResponseController (tusd v2's deadline control) reaches the
// native writer through this wrapper.
type locationWriter struct {
	http.ResponseWriter
	mount   string // the mount path this response belongs to
	rewrote bool
}

// Unwrap exposes the wrapped writer (ResponseController requirement).
func (lw *locationWriter) Unwrap() http.ResponseWriter { return lw.ResponseWriter }

// WriteHeader rewrites Location once, before any byte leaves: keep only
// the trailing id segment of whatever tusd composed and rebase it on the
// mount. Ids are single segments by construction (creation minted them),
// so the trailing-segment cut is total.
func (lw *locationWriter) WriteHeader(code int) {
	if !lw.rewrote {
		lw.rewrote = true
		if loc := lw.Header().Get("Location"); loc != "" && lw.mount != "" {
			id := path.Base(strings.TrimSuffix(loc, "/"))
			lw.Header().Set("Location", strings.TrimSuffix(lw.mount, "/")+"/"+id)
		}
	}
	lw.ResponseWriter.WriteHeader(code)
}

// Write covers handlers that write without an explicit WriteHeader
// (implicit 200): the header rewrite must still happen first.
func (lw *locationWriter) Write(p []byte) (int, error) {
	if !lw.rewrote {
		lw.WriteHeader(http.StatusOK)
	}
	return lw.ResponseWriter.Write(p)
}

// --- completion consumer ----------------------------------------------------------

// consume drains CompleteUploads forever through a bounded worker pool:
// hash the finished file, verify the declared checksum, promote into the
// blob store + attachments rows, emit the pipeline events, delete the
// staged file. Every step is best-effort-loud: a failed promote logs and
// emits a rejection event but never crashes the consumer (the staged file
// stays for the TTL sweep to reap — retry-by-operator on the event).
//
// The pool is the throughput fix: tusd's notify channel is UNBUFFERED and
// the send happens inline in the request goroutine ("CompleteUploads <- ev"
// right before the 204 leaves), so a single consumer would hold every
// other upload's PATCH response hostage while it streams one multi-GB
// sha256. N finishers run in parallel; jobs itself stays unbuffered so
// backpressure lands on the dispatcher only while ALL workers are busy
// (bounded queueing, never unbounded memory).
func (p *tusPlane) consume(ctx context.Context, log *slog.Logger) {
	poolConsume(ctx, p.handler.CompleteUploads, func(ctx context.Context, ev tusd.HookEvent) {
		p.finish(ctx, log, ev)
	}, p.workers)
}

// tusCloseWait bounds how long Server.Close waits for the completion
// pool to drain (MUST 2): generous enough for multi-MB in-flight promotes
// to observe the cancel and return, short enough that a wedged pool
// cannot hang shutdown forever (log-and-proceed — the bytes it holds stay
// staged for the next boot's recovery pass). A var (not a const) so the
// wedged-close pin can run fast.
var tusCloseWait = 5 * time.Second

// tusPoolDone exposes the consumer's done channel for Close's bounded
// wait (nil when the plane is down). done closes only after recoverStaged
// AND poolConsume have returned, and poolConsume returns only after every
// worker exited — so its close means NO pool goroutine is still
// processing an upload.
func (s *Server) tusPoolDone() <-chan struct{} {
	if s.tus == nil {
		return nil
	}
	return s.tus.done
}

// poolConsume runs process over every event from source with n parallel
// workers (min 1) until source closes OR ctx is canceled, then drains:
// close(jobs) waits out the in-flight jobs before returning — the pool
// never leaves a process() running after it returns. On cancellation an
// event pulled from source but not yet handed to a worker is dropped
// (its staged bytes stay for the NEXT BOOT's recovery pass / TTL sweep —
// at shutdown there are no senders left, so this is a shutdown-window
// courtesy, not a steady-state behavior).
//
// SENDER CAVEAT (review minor b): tusd sends on CompleteUploads INLINE in
// the request goroutine; a sender parked on that unbuffered send when the
// pool stops reading (ctx canceled) never wakes — the goroutine leaks
// until process exit. Accepted cost of the drain design: a parked sender
// means the 201/204 never left, so no client ever saw the upload succeed
// (it will retry against the next boot), tests close the transport before
// Close (their fire helpers only return once the response arrived, i.e.
// once the send completed), and production never calls Close but exits.
func poolConsume[T any](ctx context.Context, source <-chan T, process func(context.Context, T), n int) {
	if n < 1 {
		n = 1
	}
	var wg sync.WaitGroup
	jobs := make(chan T)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ev := range jobs {
				process(ctx, ev)
			}
		}()
	}
dispatch:
	for {
		select {
		case <-ctx.Done():
			break dispatch
		case ev, ok := <-source:
			if !ok {
				break dispatch
			}
			select {
			case jobs <- ev:
			case <-ctx.Done():
				break dispatch
			}
		}
	}
	close(jobs)
	wg.Wait()
}

// tusRejected emits the outbox event + loud log for a rejected/failed
// completion (visible on the SSE stream, like every ingest outcome).
func (p *tusPlane) emit(ctx context.Context, typ, project, testRun string, payload map[string]any) {
	e := events.New(typ, project, testRun, payload)
	payloadJSON, err := json.Marshal(e.Payload)
	if err != nil {
		return
	}
	_, _ = p.srv.db.Write.ExecContext(ctx, p.srv.db.Rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`),
		e.ID, e.Type, e.ProjectID, e.TestRunID, e.Actor, payloadJSON, e.CreatedAt)
}

// finish promotes one completed upload (task 1.1/1.2 core path). It runs
// on the plane's lifecycle ctx (NOT context.Background): the ops are
// off-request — a request ctx would die with the 204 — but they must not
// outlive the server. When the plane is shutting down (ctx canceled) the
// promote cannot complete cleanly (the DB is closing under it), so the
// staged file is KEPT — the next boot's recoverStaged pass (initTus)
// re-feeds it through this same function; if no next boot comes, the TTL
// sweep owns the bytes. Never deleted mid-shutdown: deleting here
// destroyed the only recoverable copy of a client-acknowledged (204'd)
// upload whenever teardown landed mid-promote (fix-tus-pool-race).
func (p *tusPlane) finish(ctx context.Context, log *slog.Logger, ev tusd.HookEvent) {
	id := ev.Upload.ID
	project := ev.Upload.MetaData[tusMetaProject]
	testRun := ev.Upload.MetaData[tusMetaTestRun]
	name := ev.Upload.MetaData["filename"]
	mime := ev.Upload.MetaData["mime"]
	declared := ev.Upload.MetaData[tusMetaChecksum]
	resultFile := ev.Upload.MetaData[tusMetaResultRef]
	// Staged cleanup is deferred but SKIPPABLE: loss paths that already
	// touched the blob store keep the bytes (TTL sweep owns them then;
	// deleting would destroy the only recoverable copy — review fix), and
	// so does a shutdown-mid-promote (fix-tus-pool-race: the next boot's
	// recovery pass finishes the salvage). A FULLY successful promote
	// clears the bytes even under a canceled ctx (promoted — review minor
	// a): keeping them would only make the next boot re-feed an already
	// finished upload through recovery (duplicate events, wasted hashing).
	keepStaged := false
	promoted := false
	defer func() {
		if !keepStaged && !promoted && ctx.Err() != nil {
			keepStaged = true
			log.Warn("tus: shutdown during completion; staged file kept for boot recovery", "id", id)
		}
		if !keepStaged {
			p.removeStaged(id)
		}
	}()
	if ctx.Err() != nil {
		// The server is closing: skip the doomed promote entirely (the
		// deferred guard above keeps the staged bytes).
		return
	}

	if project == "" || testRun == "" || name == "" {
		// Pre-injection clients cannot occur (the wrapper injects), but a
		// corrupt .info would land here — loud, visible, done.
		log.Error("tus: completed upload without usable binding; staged file dropped", "id", id)
		p.emit(ctx, "tus.upload_rejected", project, testRun,
			map[string]any{"id": id, "reason": "missing-binding-or-filename"})
		return
	}
	base := sanitizeUploadName(name)
	// ORG (slice 2): the tus finish hook runs off-request — the project
	// chain resolves the tenancy (default-org fallback for the none-mode
	// auto-create shapes, the write-org law).
	org := p.orgOf(ctx, project)

	// Hash the finished staged file (streaming; large artifacts never
	// buffer) and verify the declared checksum when present.
	f, err := os.Open(path.Join(p.stagingDir, id)) //nolint:gosec // G304: id is tusd's own minted upload id (filestore uid.Uid; the hook's FileInfo, or the .info beside a directory entry recoverStaged filtered through tusIDRe), never a client path (fix-lint-gosec, R-LG-4)
	if err != nil {
		log.Error("tus: staged file unreadable at completion", "id", id, "err", err.Error())
		return
	}
	h := sha256.New()
	size, err := io.Copy(h, f)
	_ = f.Close() // a read-side close: the staged file was only read (hashed); released before the promote reopens it below (fix-lint-resources, R-LR-1)
	if err != nil {
		log.Error("tus: staged file unreadable at completion", "id", id, "err", err.Error())
		return
	}
	hash := hex.EncodeToString(h.Sum(nil))
	if declared != "" {
		// Upload-Metadata values arrive base64-encoded on the wire; tusd's
		// ParseMetadataHeader already decodes them. The wrapper normalizes
		// to hex at creation (restart durability — see normalizeChecksumMeta);
		// the raw-digest form is still tolerated for robustness (e.g. an
		// in-flight staged upload from an older build).
		declared = checksumHex(declared)
		if declared != hash {
			log.Warn("tus: checksum mismatch; upload rejected", "id", id, "name", base, "size", size)
			p.emit(ctx, "tus.upload_rejected", project, testRun,
				map[string]any{"id": id, "name": base, "size": size, "reason": "checksum-mismatch"})
			return
		}
	}

	// Mime parity with the batch lane (review fix): ingest stores
	// effectiveMime(content, declared) — declared wins unless empty or a
	// generic bucket, then magic bytes. The tus lane must record the SAME
	// effective mime for the same bytes, not the bare (possibly empty)
	// declared value. Pinned by TestTusMimeParityWithBatchLane.
	mime = p.effectiveMimeOf(id, mime)

	// Result linkage: attachments reference a result (schema NOT NULL).
	// Explicit resultFile wins; else the late-attachment scan (a result in
	// this testRun declaring this source), mirroring the batch lane's
	// out-of-order tolerance (spec 02).
	links := p.resolveLinks(ctx, testRun, base, resultFile)
	if len(links) == 0 {
		log.Warn("tus: no result references this attachment; staged file dropped",
			"id", id, "name", base, "size", size,
			"hint", "upload results first, or declare resultFile in Upload-Metadata")
		p.emit(ctx, "tus.upload_rejected", project, testRun,
			map[string]any{"id": id, "name": base, "size": size, "reason": "no-result-references"})
		return
	}

	// Promote into the content-addressed store — the SAME ledger-aware
	// landing + ref-row + ledger transaction the batch lane runs (parity
	// pinned by tests): the blobs ledger decides the write (a registered
	// hash issues no request; fix-storage-trust-registered-blobs), the
	// ledger refcounts stay exact.
	if ctx.Err() != nil {
		return // shutdown raced the promote: too late to START it cleanly —
		// the deferred guard keeps the staged bytes for boot recovery
	}
	f, err = os.Open(path.Join(p.stagingDir, id)) //nolint:gosec // G304: the same minted id as the hash read above (fix-lint-gosec, R-LG-4)
	if err != nil {
		log.Error("tus: staged file vanished before promote", "id", id, "err", err.Error())
		return
	}
	v, err := p.srv.blobs.Land(ctx, org, hash, size, f, nil)
	_ = f.Close() // a read-side close: the staged file was only read into the blob store (fix-lint-resources, R-LR-1)
	if err != nil {
		log.Error("tus: blob promote failed (staged file kept until TTL sweep)", "id", id, "err", err.Error())
		p.emit(ctx, "tus.upload_rejected", project, testRun,
			map[string]any{"id": id, "name": base, "reason": "blob-store-error"})
		return
	}
	storedAny := false
	// Declared-ref retirement (add-storage-v3): every link that landed
	// folds into the retirement set — after the promote, the owning
	// results' attachments_json loses these names via the SAME bounded
	// chunk pass the batch lane runs (ingest.RetireAttachmentRefs).
	// attachments_json is linking state: a ref with an attachments row is
	// spent, and retiring it keeps the declared-ref scan (late linking,
	// tus resolveLinks) from re-resolving names the blob plane already
	// owns. Idempotent — boot recovery re-feeds land as no-ops.
	// The set keys on the ref's name AND source (openspec
	// fix-attachments-swapped, design R6): the first file of a name to
	// land retires its own ref alone, and a same-named ref whose file has
	// not landed stays declared for the scan. An explicit resultFile link
	// names no ref: its source is the file's base name, and it retires
	// exactly that pair.
	linked := ingest.LinkedRefs{}
	for _, link := range links {
		if p.insertAttachment(ctx, org, project, testRun, link.resultID, link.name, link.source, mime, size, hash, v.StoredSize, v.Registered) {
			storedAny = true
			if linked[link.resultID] == nil {
				linked[link.resultID] = map[ingest.AttRefKey]bool{}
			}
			linked[link.resultID][ingest.AttRefKey{Name: link.name, Source: link.source}] = true
		}
	}
	if !storedAny {
		// LOSS PATH (review fix): the door already landed the blob —
		// possibly a NEW blob no row references — and the attachments
		// transaction failed for every link. Mirror the blob-store-error
		// path above: emit the rejection event (a log alone leaves SSE
		// clients waiting forever and the orphaned blob invisible to quota
		// reconcile) and KEEP the staged file — deleting here destroys the
		// only recoverable copy of the payload. The TTL sweep owns these
		// bytes; the event carries the reason.
		log.Error("tus: attachment row insert failed for every link (staged file kept until TTL sweep)",
			"id", id, "name", base)
		keepStaged = true
		p.emit(ctx, "tus.upload_rejected", project, testRun,
			map[string]any{"id": id, "name": base, "reason": "attachment-row-error"})
		return
	}
	// Every link row landed (or deduped): the upload is stored — the
	// staged bytes are spent. Clear them even under a canceled ctx (the
	// promote already happened; keeping them would double-process on the
	// next boot's recovery pass).
	promoted = true
	// Declared-ref retirement (add-storage-v3) — same pass the batch lane
	// runs post-link. Best-effort by that lane's law: a leftover declared
	// ref is inert (a later duplicate link dedupes on (result_id, name,
	// hash)). Runs after `promoted` so a failure here never re-promotes;
	// nil-svc servers (synthetic harnesses) simply skip the pass.
	if len(linked) > 0 && p.srv.svc != nil {
		p.srv.svc.RetireAttachmentRefs(ctx, testRun, linked)
	}
	// Completion is the strongest uploader activity there is: refresh an
	// open lease on the run this transfer fed (openspec add-upload-lease).
	// Conditional — never OPENS one; the handshake's begin is the only
	// opener (the CLI's lease session or an X-Testrun-Lease batch).
	p.srv.svc.TouchLeaseIfOpen(ctx, testRun)
	p.srv.audit.Record(ctx, auth.AuditEntry{
		Actor: "system", Action: "tus.upload_stored", Target: blobKeyTus(org, hash),
		After: map[string]any{"id": id, "name": base, "size": size, "testRun": testRun, "project": project},
	})
	log.Info("tus: upload stored", "id", id, "name", base, "size", size,
		"hash", hash, "dedup", v.Registered, "results", len(links))
}

// attLinkTus is the resolved result linkage for one attachment: the
// result, the ref's name and the ref's source as written — the identity
// its attachment_sources row is keyed by (openspec fix-attachments-swapped,
// design R1). An explicit resultFile names no ref: its source is the
// file's base name.
type attLinkTus struct {
	resultID string
	name     string
	source   string
}

// resolveLinks finds the result rows an attachment belongs to: an explicit
// resultFile declaration first, else every result in the testRun whose
// declared attachment sources match the file's base name (late-attachment
// linking, same shape as the batch lane's scan).
func (p *tusPlane) resolveLinks(ctx context.Context, testRun, base, resultFile string) []attLinkTus {
	if resultFile != "" {
		// add-ingest-batching plan pin: the per-file shape is the retired
		// resultIDForFile probe's twin — unpinned, SQLite (stat1 absent)
		// walks ix_results_testrun(testrun_id, seq) newest-first to dodge
		// the sort (the disease the growth audit buried). SHARED CODE (opus
		// review fix 2): db.LatestResultIDByFilename renders it for this
		// caller AND the EXPLAIN-asserting test — a pin dropped here fails
		// the suite, not the next audit.
		var id string
		err := p.srv.db.Read.QueryRowContext(ctx, p.srv.db.Rebind(
			db.LatestResultIDByFilename(p.srv.db.Dialect)),
			testRun, resultFile).Scan(&id)
		if err == nil {
			return []attLinkTus{{resultID: id, name: base, source: base}}
		}
		return nil // explicit declaration that does not resolve: no silent fallback
	}
	rows, err := p.srv.db.Read.QueryContext(ctx, p.srv.db.Rebind(
		`SELECT id, attachments_json FROM test_results WHERE testrun_id = ?`), testRun)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var links []attLinkTus
	for rows.Next() {
		var id, refs string
		if err := rows.Scan(&id, &refs); err != nil {
			return nil
		}
		for _, att := range decodeAttachmentRefs(refs) {
			if path.Base(att.source) == base {
				links = append(links, attLinkTus{resultID: id, name: att.name, source: att.source})
			}
		}
	}
	// The scan's own failure ends the linkage: a partial list would link
	// only the results read before it.
	if err := rows.Err(); err != nil {
		return nil
	}
	return links
}

// attRef is one declared attachment reference on a result JSON.
type attRef struct{ name, source string }

// decodeAttachmentRefs reads a result's attachments_json (tolerant: any
// parse failure reads as zero refs — the linkage scan is best-effort, the
// explicit resultFile lane is the authoritative one).
func decodeAttachmentRefs(refsJSON string) []attRef {
	if refsJSON == "" || refsJSON == "[]" {
		return nil
	}
	var raw []struct {
		Name   string `json:"name"`
		Source string `json:"source"`
	}
	if err := json.Unmarshal([]byte(refsJSON), &raw); err != nil {
		return nil
	}
	out := make([]attRef, 0, len(raw))
	for _, r := range raw {
		if r.Source != "" {
			out = append(out, attRef{name: r.Name, source: r.Source})
		}
	}
	return out
}

// insertAttachment runs the batch lane's ref-row + ledger transaction
// (mirrored from ingest storeAttachmentBlob; parity pinned by tests):
// ON CONFLICT (result_id, name, hash) DO NOTHING dedupes, the blobs
// ledger increments only on a NEW ref row. The ref row carries org_id
// EXPLICITLY (add-audit-fixes-4 finding 5): the column default stamps
// the default org, and the GC mark scan keys on (attachments.org_id,
// hash) — a default-stamped row would leave the owning org's blob
// UNMARKED and the sweep would delete the LIVE foreign-org blob
// (silent data loss), while the quota joins would miss the ledger row.
//
// A REF KEEPS ITS FILE (openspec fix-attachments-swapped, design R1, R4):
// the same transaction upserts the ref's source row in
// attachment_sources, also when the attachments insert was a no-op — the
// batch lane's commitAttachmentChunk writes the same statement. A ref
// linked again moves to the bytes of its latest link. A ref without a
// source, or one past ingest.AttRefKeyMax (the key's limit on Postgres,
// one rule on both engines), writes no row.
func (p *tusPlane) insertAttachment(ctx context.Context, org, project, testRun, resultID, name, source, mime string,
	size int64, hash string, storedSize int64, dedup bool) bool {
	now := nowMillis()
	tx, terr := p.srv.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		return false
	}
	q := func(s string) string { return p.srv.db.Rebind(s) }
	res, ierr := tx.ExecContext(ctx, q(`
		INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (result_id, name, hash) DO NOTHING`),
		model.InternalRid(resultID, name, hash), ids.New(), org, project, testRun, resultID, name, mime,
		size, hash, blobKeyTus(org, hash), now)
	if ierr == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			// blobledger.Ref is the ONE ledger upsert seam (fable B3-04) —
			// this mirror used to carry its own hand copy of the statement.
			ierr = blobledger.Ref(ctx, tx, q, org, hash, size, storedSize, now)
		}
	}
	if ierr == nil && source != "" && len(name)+len(source) <= ingest.AttRefKeyMax {
		_, ierr = tx.ExecContext(ctx, q(`
			INSERT INTO attachment_sources (org_id, testrun_id, result_id, name, source, hash, stored_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (result_id, name, source) DO UPDATE SET hash = excluded.hash, stored_at = excluded.stored_at
			WHERE attachment_sources.hash <> excluded.hash`),
			org, testRun, resultID, name, source, hash, now)
	}
	if ierr != nil {
		_ = tx.Rollback()
		return false
	}
	if cerr := tx.Commit(); cerr != nil {
		return false
	}
	p.emit(ctx, events.AttachmentStored, project, testRun,
		map[string]any{"name": name, "hash": hash, "ref": blobKeyTus(org, hash),
			"dedup": dedup, "resultId": resultID, "via": "tus"})
	return true
}

// --- mime parity (batch-lane mirror) ---------------------------------------------

// tusMimeSniffLen is the head the mime sniff reads: the ingest lane's
// sniffMime probes at most 512 bytes (magic prefixes are ≤12; the text
// probe caps at 512), so a bounded head sees everything the sniffer can.
const tusMimeSniffLen = 512

// effectiveMimeOf applies the batch lane's effectiveMime policy over a
// bounded head of the staged file. An unreadable head keeps the declared
// value verbatim (the promote below re-opens the file and fails loudly
// if it is truly gone).
func (p *tusPlane) effectiveMimeOf(id, declared string) string {
	f, err := os.Open(path.Join(p.stagingDir, id)) //nolint:gosec // G304: finish's minted id, the same as its two reads of the staged file (fix-lint-gosec, R-LG-4)
	if err != nil {
		return declared
	}
	defer f.Close()
	head := make([]byte, tusMimeSniffLen)
	n, _ := io.ReadFull(f, head) // short head is fine (sniff probes ≤512B)
	return effectiveMimeTus(head[:n], declared)
}

// effectiveMimeTus mirrors ingest's effectiveMime (unexported there and
// that package belongs to a parallel slice — like the promote SQL, this
// copy is pinned to the original by tests): declared type wins, empty or
// generic buckets fall back to magic bytes.
func effectiveMimeTus(head []byte, declared string) string {
	switch strings.ToLower(strings.TrimSpace(declared)) {
	case "", "application/octet-stream", "binary/octet-stream", "application/binary":
		if m := sniffMimeTus(head); m != "" {
			return m
		}
	}
	return declared
}

// sniffMimeTus mirrors ingest's sniffMime. Keep in lockstep with
// internal/ingest/helpers.go — behavior parity is pinned by
// TestTusEffectiveMimeMirror + TestTusMimeParityWithBatchLane.
func sniffMimeTus(b []byte) string {
	switch {
	case len(b) >= 8 && bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case len(b) >= 3 && b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "image/jpeg"
	case len(b) >= 6 && (bytes.HasPrefix(b, []byte("GIF87a")) || bytes.HasPrefix(b, []byte("GIF89a"))):
		return "image/gif"
	case len(b) >= 12 && bytes.Equal(b[:4], []byte("RIFF")) && bytes.Equal(b[8:12], []byte("WEBP")):
		return "image/webp"
	case len(b) >= 4 && bytes.HasPrefix(b, []byte("%PDF")):
		return "application/pdf"
	case len(b) >= 4 && bytes.Equal(b[:4], []byte("PK\x03\x04")):
		return "application/zip"
	}
	// No binary magic: treat NUL-free leading bytes as text.
	if n := len(b); n > 0 {
		probe := n
		if probe > 512 {
			probe = 512
		}
		if !bytes.ContainsRune(b[:probe], 0) {
			return "text/plain; charset=utf-8"
		}
	}
	return ""
}

// removeStaged deletes the staged bytes + info + lock sidecars (idempotent).
func (p *tusPlane) removeStaged(id string) {
	for _, suffix := range []string{"", ".info", ".lock"} {
		if err := os.Remove(filepath.Join(p.stagingDir, id+suffix)); err != nil && !os.IsNotExist(err) {
			p.srv.log.Warn("tus: staged file cleanup failed", "file", id+suffix, "err", err.Error())
		}
	}
}

// --- boot-time recovery -----------------------------------------------------------

// recoverStaged is the BOOT-TIME RECOVERY pass (fix-tus-pool-race review
// MUST 1): a previous process may leave fully-received uploads in staging
// — its completion pool was canceled mid-drain (finish deliberately kept
// the bytes), its dispatcher dropped an already-received event, or the
// process died outright mid-promote. The old lifecycle CALLED those bytes
// "salvage on the next boot" in comments while the only reader of
// leftover files was the TTL sweep — which DELETES them: deferred loss
// dressed as recovery. This pass is the real thing: every staged upload
// whose data file holds its full declared size is fed through finish
// (the same promote path live completions take) BEFORE the pool consumes
// live events (initTus runs this at the head of the consumer goroutine).
//
// Re-feeding needs no "already promoted?" DB pre-check — it is idempotent
// by construction: the blobs ledger decides the blob write (the door), the attachments rows are
// ON CONFLICT DO NOTHING, so the one corner (crash between row commit and
// staged-file cleanup, or a live client re-completing an upload recovery
// just promoted) costs a single duplicate attachment.stored event. A
// fully successful promote removes its staged bytes even at shutdown
// (finish's promoted flag — review minor a), so completed leftovers are
// exactly the not-yet-promoted ones.
//
// Bounded: one log line per recovered upload. Partial uploads are never
// touched — the client resumes those through the protocol
// (TestTusResumeAcrossServerRestart); foreign/corrupt entries are left to
// the TTL sweep.
func (p *tusPlane) recoverStaged(ctx context.Context, log *slog.Logger) {
	entries, err := os.ReadDir(p.stagingDir)
	if err != nil {
		if !os.IsNotExist(err) {
			log.Warn("tus: boot recovery cannot read the staging dir", "err", err.Error())
		}
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".info") {
			continue
		}
		id := strings.TrimSuffix(e.Name(), ".info")
		if !tusIDRe.MatchString(id) {
			continue // foreign file in the staging dir — the sweep owns it
		}
		info, why := recoverableUpload(p.stagingDir, id)
		if info == nil {
			if why != "" {
				log.Warn("tus: boot recovery skipped a staging entry", "id", id, "reason", why)
			}
			continue
		}
		log.Info("tus: boot recovery: promoting completed upload left in staging",
			"id", id, "name", info.MetaData["filename"], "size", info.Size,
			"project", info.MetaData[tusMetaProject], "testRun", info.MetaData[tusMetaTestRun])
		p.finish(ctx, log, tusd.HookEvent{Upload: *info})
	}
}

// recoverableUpload loads a staged upload's .info and reports whether it
// is a fully-received upload awaiting promotion. COMPLETION IS THE DATA
// FILE'S SIZE, NOT the .info's Offset field: tusd's filestore bumps
// info.Offset in MEMORY only (WriteChunk never re-persists the .info) and
// re-derives it from the data file on every boot (GetUpload:
// info.Offset = stat.Size()) — the bytes on disk are the only durable
// offset, so a leftover is completed exactly when they fill the declared
// size. Returns (nil, "") for ordinary skips (partial upload, unreadable
// .info — client/sweep owns it), (nil, reason) for the odd shapes worth
// one log line, and a FileInfo (binding + checksum metadata from the
// .info, offset derived like GetUpload) to feed through finish.
func recoverableUpload(stagingDir, id string) (*tusd.FileInfo, string) {
	raw, err := os.ReadFile(filepath.Join(stagingDir, id+".info")) //nolint:gosec // G304: id is the staging directory's own entry name after recoverStaged's tusIDRe check; stagingDir the service's own plane (fix-lint-gosec, R-LG-4)
	if err != nil {
		return nil, "" // vanished/unreadable .info: the sweep owns the remains
	}
	var info tusd.FileInfo
	if err := json.Unmarshal(raw, &info); err != nil {
		return nil, "corrupt .info: " + err.Error()
	}
	if info.ID == "" {
		info.ID = id // .info carries it; belt-and-braces for finish's paths
	}
	if info.SizeIsDeferred || info.IsPartial {
		return nil, "" // deferred/partial shapes are not ours to promote
	}
	if info.Size < 0 {
		return nil, "" // corrupt shape: the sweep owns it
	}
	st, err := os.Stat(path.Join(stagingDir, id))
	if err != nil || st.IsDir() {
		return nil, "no data file behind a staged .info"
	}
	if st.Size() != info.Size {
		return nil, "" // partial: the client resumes via the protocol
	}
	info.Offset = info.Size // carry the derived offset, like GetUpload
	return &info, ""
}

// --- expiration ------------------------------------------------------------------

// sweepStaged reaps abandoned uploads: every staging entry (upload,
// .info, .lock) whose newest mtime is older than ttl. Completed uploads
// are removed by the consumer at completion (or by boot recovery, which
// retries shutdown/failed-promote leftovers first), so survivors here
// are crashed or abandoned partials — plus failed promotes that recovery
// could not land either, which finish() deliberately leaves for this
// sweep (see the loss-path comment there). Returns
// (examined, deleted, bytesFreed).
func (p *tusPlane) sweepStaged(now time.Time) (int, int64, error) {
	return SweepTusStaging(p.stagingDir, p.ttl, now)
}

// SweepTusStaging is the staging-dir reap, extracted from the plane for
// the serverless jobs one-shot (openspec add-serverless-deploy: serve
// disables the in-process scheduler there, so the hourly janitor lane
// rides `testo-server jobs` instead — same filesystem walk, same TTL
// semantics, one implementation). An unreadable/missing dir is the
// caller's error to report.
func SweepTusStaging(stagingDir string, ttl time.Duration, now time.Time) (int, int64, error) {
	entries, err := os.ReadDir(stagingDir)
	if err != nil {
		return 0, 0, err
	}
	// Group sidecars by upload id: an upload is stale when ALL its files
	// are older than ttl (a fresh PATCH touches the data file; the .info
	// may lag without the upload being abandoned).
	groups := map[string]time.Time{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		id := strings.TrimSuffix(strings.TrimSuffix(e.Name(), ".info"), ".lock")
		if !tusIDRe.MatchString(id) {
			continue // foreign file in the staging dir — leave it alone
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if t, ok := groups[id]; !ok || info.ModTime().After(t) {
			groups[id] = info.ModTime()
		}
	}
	var deleted int
	var freed int64
	for id, lastTouch := range groups {
		if now.Sub(lastTouch) < ttl {
			continue
		}
		for _, suffix := range []string{"", ".info", ".lock"} {
			fp := filepath.Join(stagingDir, id+suffix)
			if st, err := os.Stat(fp); err == nil && !st.IsDir() {
				if err := os.Remove(fp); err == nil {
					freed += st.Size()
				}
			}
		}
		deleted++
	}
	return len(groups), freed, nil
}

// registerTusJanitor puts the sweep on the jobs registry (hourly) when
// this process owns jobs. Registered from the SERVER wiring via
// EnsureJob — the ops package's own job table is owned by a parallel
// slice; EnsureJob is the supported post-Start registration lane
// (same mechanism as the volume watcher's dynamic jobs).
func (s *Server) registerTusJanitor(ctx context.Context) {
	if s.jobs == nil || s.tus == nil {
		return
	}
	err := s.jobs.EnsureJob(ctx, ops.Job{
		Name:     tusJobName,
		Interval: time.Hour,
		Run: func(ctx context.Context) (map[string]any, error) {
			n, freed, err := s.tus.sweepStaged(time.Now())
			if err != nil {
				return nil, err
			}
			if n > 0 || freed > 0 {
				s.log.Info("tus: staging swept", "uploads", n, "bytesFreed", freed)
			}
			return map[string]any{"uploadsSeen": n, "bytesFreed": freed}, nil
		},
	})
	if err != nil {
		s.log.Error("tus: expiration job registration failed (staged uploads will outlive their TTL)", "err", err.Error())
	}
}

// blobKeyTus mirrors the ingest lane's ORG-SCOPED content-addressed key
// ({org}/blobs/{sha256} — add-orgs-tenancy rule 7b; the fs backend fans it
// out on disk). Slice 1 stamps the default org; slice 2 threads the
// caller's. Pinned to the ingest constant by test (it lives in an
// unexported helper there).
func blobKeyTus(orgID, hash string) string { return orgID + "/blobs/" + hash }

// --- tusd logger adapter ----------------------------------------------------------

// tusd v2 logs through the golang.org/x/exp/slog prototype (its own Logger
// and Handler types — not log/slog aliases). tusLogHandler adapts them onto
// the server's slog: Warn/Error pass through at their level, Info drops to
// Debug — tusd logs "RequestIncoming" at Info on every request and that is
// noise, while its network/deadline warnings stay operationally loud.
type tusLogHandler struct{ inner *slog.Logger }

func newTusLogger(server *slog.Logger) *xslog.Logger {
	return xslog.New(tusLogHandler{inner: server.With("plane", "tus")})
}

// Enabled reports whether the inner logger handles the mapped level. The
// context is the one tusd handed in, forwarded as is: a handler may read
// a trace or a request id off it, and a bare context would hide them
// (fix-lint-context, R-LC-1).
func (h tusLogHandler) Enabled(ctx context.Context, lvl xslog.Level) bool {
	return h.inner.Enabled(ctx, mapTusLevel(lvl))
}

// Handle converts one x/exp record into a log/slog record, under the
// context tusd handed in (see Enabled).
func (h tusLogHandler) Handle(ctx context.Context, r xslog.Record) error {
	out := slog.NewRecord(r.Time, mapTusLevel(r.Level), r.Message, r.PC)
	var attrs []any
	r.Attrs(func(a xslog.Attr) bool {
		attrs = append(attrs, slog.Any(a.Key, a.Value.Any()))
		return true
	})
	if len(attrs) > 0 {
		out.Add(attrs...)
	}
	return h.inner.Handler().Handle(ctx, out)
}

// WithAttrs keeps the adapter through slog's With (the wrapper's attrs
// ride on the inner logger instead — the adapter is level-stable).
func (h tusLogHandler) WithAttrs(attrs []xslog.Attr) xslog.Handler {
	conv := make([]any, 0, len(attrs))
	for _, a := range attrs {
		conv = append(conv, slog.Any(a.Key, a.Value.Any()))
	}
	return tusLogHandler{inner: h.inner.With(conv...)}
}

// WithGroup forwards group naming to the inner logger.
func (h tusLogHandler) WithGroup(name string) xslog.Handler {
	return tusLogHandler{inner: h.inner.WithGroup(name)}
}

// mapTusLevel maps x/exp levels onto log/slog levels (same numbering;
// Info → Debug per the adapter policy).
func mapTusLevel(lvl xslog.Level) slog.Level {
	switch lvl {
	case xslog.LevelWarn, xslog.LevelError:
		return slog.Level(lvl)
	default:
		return slog.LevelDebug
	}
}

// orgOf resolves the tenancy for the tus plane's off-request paths: the
// project chain, with the default-org fallback (the write-org law — a
// write never stamps an empty org).
func (p *tusPlane) orgOf(ctx context.Context, project string) string {
	org, _, err := p.srv.db.ProjectOrg(ctx, project)
	if err != nil {
		// Store failure: fail CLOSED to the default org would be a
		// tenancy guess — the promote path refuses instead (the staged
		// file survives for the TTL sweep; a retry resolves cleanly).
		return ""
	}
	if org != "" {
		return org
	}
	return model.DefaultOrgID
}
