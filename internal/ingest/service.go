// Package ingest implements the data-plane pipeline (spec 02, order is
// normative):
//
//	receive → sanity (name/size guards) → store RAW unchanged →
//	parse+normalize (format@version recorded) → transform hooks (M0: no-op
//	interface + chain recording) → case resolution (spec 01 stable keys) →
//	DB upserts (counters, aggregates) + events
//
// Raw storage commits immediately (append-only); DB indexing commits per
// batch. Parse errors are per-file (others proceed); a fail-closed transform
// aborts the whole batch (409, nothing indexed).
package ingest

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
	"path"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/blobstore"
	testcase "github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	mh "github.com/burgdev/testorama/internal/metrics"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/storage"
)

// DiskUsage reports filesystem pressure for the disk-cap alarm (spec 02/03).
type DiskUsage struct {
	UsedRatio float64
	UsedBytes uint64
	Total     uint64
}

// OverCap reports whether usage exceeds the configured cap ratio.
func (u DiskUsage) OverCap(ratio float64) bool { return u.UsedRatio >= ratio }

// DiskChecker is the disk-cap probe; nil disables the check.
type DiskChecker interface {
	CheckDisk(ctx context.Context) (DiskUsage, error)
}

// Options configures a Service.
type Options struct {
	// AutoCreateProjects creates the project row on first sight.
	AutoCreateProjects bool
	// Transforms is the declared chain, in order (M0: empty or Noop).
	Transforms []Transform
	// Disk is the disk-cap checker; nil disables the 507 alarm path.
	Disk DiskChecker
	// DiskCapRatio is the alarm threshold (default 0.9).
	DiskCapRatio float64
	// Metrics counts the ingest counters + durations (spec 11); nil =
	// unmetered (bare-constructor tests). Wired via AttachMetrics.
	Metrics *obs.Metrics
	// LeaseGrace is how long an upload lease stays warm after its last
	// refresh (openspec add-upload-lease): while warm, the implicit batch
	// finish is suppressed and the run presents uploading=true. 0 =
	// DefaultLeaseGrace. MUST stay in lockstep with the live manager's
	// HeartbeatTimeout — one inactivity law, one knob (the server wires
	// both from config.HeartbeatTimeout; TESTORAMA_HEARTBEAT_TIMEOUT).
	LeaseGrace time.Duration
	// MaxBatchFiles caps the number of files one ingest batch may carry
	// (add-chunked-uploads B5-01b): one batch is ONE write transaction,
	// and an uncapped batch holds the instance-global SQLite writer for
	// minutes at the 50k shape (288s-1197s measured). Over-cap batches
	// are refused with 400 batch-too-large naming the cap and the
	// chunking guidance. 0 = uncapped (the classic lane; embedders and
	// bare constructors keep it). The server ALSO enforces the config
	// knob at the HTTP routes (hot-reloadable); this seam covers every
	// OTHER transport (volume mappings, import jobs, tus).
	MaxBatchFiles int
	// MaxBatchFilesFn is the LIVE view of the cap (the review fix: the
	// hot-reloadable promise must hold at the seam too). When set it
	// wins over MaxBatchFiles on every check — the manager-driven
	// deployments wire it from the same Effective() view the routes
	// read; the env-only cold path keeps the static int (no reload to
	// honor there).
	MaxBatchFilesFn func() int
	// PackCeiling is the pack ceiling in BYTES (openspec
	// add-ingest-batch-packs, design §3): a file BELOW it is a framed
	// member of its ingest batch's one pack object; a file at or above it
	// keeps its own object under the earlier key laws. 0 = packing off
	// (every file its own object; earlier packs still read). The lanes
	// that build Options{} with no ceiling keep one object per file (the
	// offline export and the repair lane, ruling 13: the server packs).
	PackCeiling int64
	// PackCeilingFn is the LIVE view of the ceiling, as MaxBatchFilesFn
	// is of the cap: when set it wins over PackCeiling on every batch.
	PackCeilingFn func() int64
	// Admit is the storage write gate's admission (openspec
	// add-storage-backpressure, design section 1): process reserves the
	// batch's k slots BEFORE its transaction opens and holds them to the
	// transaction's end, so the pack PUT inside it never waits at the gate
	// and the writer is never parked on a slot. Wired by the server from
	// storage.GateOf; nil (the fs backend, a bare constructor) admits
	// every batch without a reservation. Its refusal is the admission 429.
	Admit storage.AdmitFunc
}

// DefaultLeaseGrace mirrors the live manager's default heartbeat
// timeout (15m): a bare-constructor service (no LeaseGrace wired) keeps
// the same inactivity law the finisher applies.
const DefaultLeaseGrace = 15 * time.Minute

// Service runs the ingest pipeline against the DB and storage.
type Service struct {
	db *db.DB
	st storage.Storage
	// door is the registry-aware blob write (openspec
	// fix-storage-trust-registered-blobs): every content-addressed
	// landing asks the blobs ledger through it and never probes the
	// store for presence. Rebuilt beside st wherever st is re-wrapped
	// (AttachMetrics).
	door *blobstore.Door
	opt  Options
	log  *slog.Logger
	// Plugin-transform activation (slice 2a): nil = off (zero overhead).
	// Guarded by its own RWMutex so attach stays safe under traffic.
	transformMu  sync.RWMutex
	transformSrc PluginHooks
	// Defect match-on-insert stamp (add-defect-view-refactoring DATA BUG
	// B1): nil = off. Guarded like transformSrc — the server attaches the
	// triage domain's matcher in initTriage, after both services exist
	// (triage imports this package; the cycle only resolves this way).
	defectMu    sync.RWMutex
	defectStamp DefectMatcher
	// Categories seeding pass (openspec add-categories-import): nil =
	// off. Same wiring law as defectStamp — the server attaches the
	// triage domain's seeder in initTriage (categorieshook.go).
	categoriesMu   sync.RWMutex
	categoriesSeed CategoriesSeeder
	cases          *testcase.Maintainer // per-case aggregate maintenance (add-case-layer)
	metricx        *mh.Extractor        // post-store metric extraction (add-metric-history)
	// attRefs memoizes per-run declared-attachment indexes across the
	// run's batches (add-ingest-batching's growth law): ONE incremental
	// probe per batch instead of an O(run) scan — a 16-batch 10k upload
	// paid 16 full scans before (quadratic). Zero-value usable; guarded
	// by its own mutex (concurrent batches on different runs share it).
	attRefs attRefCache
	// Audit bridges hide/unhide + resurrection into the audit writer
	// (openspec add-deletion-hiding); nil = unaudited (bare-constructor
	// tests). Wired post-construction like triage's Audit field.
	Audit func(ctx context.Context, actor, action, target string, before, after any)
	// SpaceMemberships resolves the spaces a pushing user belongs to
	// (openspec add-push-space-default, resolution 3): the SERVER injects
	// it from the auth store — direct grants + group space grants,
	// org-scoped. nil (bare constructors, embedders) = the user tier
	// never fires; every non-explicit push lands ungrouped as before.
	// Read-only after wiring (set once at boot, before traffic).
	SpaceMemberships func(ctx context.Context, org, userID string) ([]SpaceRef, error)
	// auditMu + auditQueue carry audits queued INSIDE a transaction
	// (resurrections fire from the batch tx): the single-connection write
	// pool forbids recording in-tx, so the commit path flushes them after
	// Commit and drops them on rollback.
	auditMu    sync.Mutex
	auditQueue []func()

	// slowWarn rate-limits the storage-slow Warn lines (once a minute per
	// stage; add-storage-backpressure, backpressure.go).
	slowWarn slowWarnState
}

// queueAudit appends one deferred audit action (runs post-commit).
func (s *Service) queueAudit(f func()) {
	s.auditMu.Lock()
	s.auditQueue = append(s.auditQueue, f)
	s.auditMu.Unlock()
}

// dropAuditsFrom discards queued audits from a mark (rolled-back tx).
func (s *Service) dropAuditsFrom(mark int) {
	s.auditMu.Lock()
	if mark <= len(s.auditQueue) {
		s.auditQueue = s.auditQueue[:mark]
	}
	s.auditMu.Unlock()
}

// flushAuditsFrom records queued audits from a mark (committed tx), then
// drops them. Best-effort by design: the audit writer never fails the
// caller (it logs loudly on its own).
func (s *Service) flushAuditsFrom(ctx context.Context, mark int) {
	s.auditMu.Lock()
	pending := append([]func(){}, s.auditQueue[mark:]...)
	s.auditQueue = s.auditQueue[:mark]
	s.auditMu.Unlock()
	for _, f := range pending {
		f()
	}
}

// NewService builds a Service.
func NewService(d *db.DB, st storage.Storage, opt Options) *Service {
	if opt.DiskCapRatio <= 0 {
		opt.DiskCapRatio = 0.90
	}
	return &Service{db: d, st: st, door: blobstore.NewDoor(st, d), opt: opt, log: slog.Default(),
		cases:   testcase.NewMaintainer(d, nil),
		metricx: mh.NewExtractor(d, nil)}
}

// AutoCreateProjects reports the service-wide first-sight provisioning
// flag (TESTORAMA_AUTO_CREATE_PROJECTS): the ONLY authoritative answer —
// transport surfaces (the remote-import enqueue's project gate) must ask
// here, never re-read the boot config, so a future hot-reload of the flag
// stays single-sourced.
func (s *Service) AutoCreateProjects() bool { return s.opt.AutoCreateProjects }

// AttachMetrics wires the observability plane (spec 11) after
// construction: the server owns the metrics instance (one registry shared
// across storage, ingest and the testRun gauges) and hands it down here.
// The service's storage backend is metered through the same instance so
// pipeline ops land in testorama_storage_ops_total. Nil-safe/idempotent.
func (s *Service) AttachMetrics(m *obs.Metrics, backend string) {
	if m == nil {
		return
	}
	s.opt.Metrics = m
	if backend != "" {
		s.st = obs.NewMeteredStore(s.st, backend, m)
		s.door = blobstore.NewDoor(s.st, s.db) // the door follows the wrapped store
	}
}

// FileInput is one uploaded file (multipart part, zip entry, or JSON body).
type FileInput struct {
	Name    string // sanitized relative path within the batch
	Content []byte
}

// BatchRequest is one upload from any transport mode.
type BatchRequest struct {
	Project     string // project slug
	TestRunID   string // explicit testRun (live transports); "" → resolve by ref
	ExternalRef string // X-Testrun-Ref / form / executor.buildOrder
	Title       string
	Live        bool // ?live=1 (project-level batches auto-finish otherwise)
	Files       []FileInput
	// Source names the transport provenance on quarantine events (spec 02:
	// quarantined files name their source). The shared-volume watcher sets
	// "volume:<mapping>" (spec 05); the HTTP transports leave it empty —
	// the request itself is the provenance there.
	Source string
	// Executor is the WRAPPER-provided executor context (the create-body
	// executor field or the X-Testrun-Executor upload header): it lands on
	// the testRun at arrival — before any test results import — so the run
	// is never blank mid-flight and every finish path (explicit, implicit
	// batch, heartbeat timeout) inherits it. File-only transports (volume
	// watcher, tus) leave it empty: their executor.json/environment.properties
	// ride as files. Precedence: the wrapper executor wins on its keys; the
	// file-derived props fill the rest.
	Executor json.RawMessage
	// AutoCreateProject is a per-caller opt-in independent of the
	// service-wide AutoCreateProjects flag: the volume mapping's own
	// decision (spec 02 failure table — "dir mapping config decides").
	AutoCreateProject bool
	// Space is the EXPLICIT space segment for a first-sight project mint
	// (openspec add-push-space-default, resolution 1): a space slug or id
	// (the opaque-segment law), or the reserved "general" for an explicit
	// ungrouped choice. "" = no explicit choice. Resolved ONLY at mint;
	// existing projects keep their space.
	Space string
	// PusherUserID names the pushing USER for the space resolution
	// (resolution 3): the session user, or a personal token's owner (the
	// server resolves which). "" = no user identity (CI keys, auth=none,
	// server-side transports) — ungrouped stays the default.
	PusherUserID string
	// Lease says this batch carries the upload-lease handshake
	// (X-Testrun-Lease: 1): the resolved run's lease refresh timestamp
	// is stamped in the batch's transaction (opening the lease when none
	// was open) while the run is live. Batches WITHOUT the flag still
	// refresh an already-open lease — batch activity is uploader
	// activity (openspec add-upload-lease).
	Lease bool
}

// FileOutcome statuses.
const (
	OutcomeStored      = "stored"
	OutcomeNoop        = "noop"
	OutcomeQuarantined = "quarantined"
	OutcomeError       = "error"
	OutcomeIndexed     = "indexed"
)

// FileOutcome reports per-file status (partial-success responses).
type FileOutcome struct {
	Filename string `json:"filename"`
	Status   string `json:"status"`
	Version  int    `json:"version"`
	Hash     string `json:"hash,omitempty"`
	Detail   string `json:"detail,omitempty"`
}

// BatchResult summarizes an accepted batch.
type BatchResult struct {
	BatchID      string        `json:"batchId"`
	ProjectID    string        `json:"projectId"`
	TestRunID    string        `json:"testrunId"`
	TestRunTitle string        `json:"testrunTitle,omitempty"`
	ExternalRef  string        `json:"externalRef,omitempty"`
	Lifecycle    string        `json:"lifecycle"`
	Verdict      string        `json:"verdict"`
	Counts       model.Counts  `json:"counters"`
	Created      bool          `json:"created"` // testRun newly created by this batch
	Files        []FileOutcome `json:"files"`
	// Warnings carries non-fatal ingest outcomes (add-analytics-
	// foundations): e.g. the milestone auto-create cap holding the run
	// unassigned — additive context for the agent, never a failure.
	Warnings []string `json:"warnings,omitempty"`
	// Gate is the finish-time outcome when THIS batch finished the run
	// (add-quality-gates; nil on live responses).
	Gate *GateResult `json:"gate,omitempty"`
}

// APIError is an HTTP-mappable ingest error.
type APIError struct {
	Status   int    `json:"status"`
	Code     string `json:"error"`
	Message  string `json:"message"`
	Guidance string `json:"guidance,omitempty"`
	// BatchID surfaces the quarantine batch on 409 testrun-closed responses
	// so agents can ack what was parked (spec 02).
	BatchID string `json:"batchId,omitempty"`
	// RetryAfterSeconds (fix-b5-quick B5-04, wire-hidden): when > 0 the
	// server's error writer stamps the Retry-After response header — the
	// honest hint on the busy-class 503 (storage-busy) so non-CLI clients
	// converge instead of hammering.
	RetryAfterSeconds int `json:"-"`
	// BatchCap (add-chunked-uploads B5-01b, wire-hidden): the advertised
	// files-per-batch cap on a batch-too-large refusal — the server's
	// error writer stamps it as the X-Max-Batch-Files response header so
	// a chunking client can re-plan under the cap without parsing prose.
	BatchCap int `json:"-"`

	retryTestRun bool // Postgres first-sighting race: reload testRun and redo once

	// A storage-class answer's two wire-hidden facts (add-storage-backpressure,
	// design section 3): the stage the backpressure counter counts
	// (admission, gate, budget; empty on a shutdown's 503) and the batch
	// OUTCOME the counters count, read off the transaction (never off the
	// status): rejected at the admission, rolled_back inside it, committed
	// from the attachment pass.
	storageStage   string
	storageOutcome string
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

// BatchTooLargeError builds the B5-01b refusal: one shared shape for the
// ingest seam (Options.MaxBatchFiles) and the server routes
// (limits.max_batch_files) — the message names the cap, the guidance
// names the chunking remedy, and BatchCap rides for the server's
// X-Max-Batch-Files response header so a chunking client re-plans
// without parsing prose.
func BatchTooLargeError(cap int) *APIError {
	return &APIError{
		Status: 400, Code: "batch-too-large", BatchCap: cap,
		Message:  fmt.Sprintf("batch of files exceeds the cap of %d files per batch (limits.max_batch_files / TESTORAMA_MAX_BATCH_FILES)", cap),
		Guidance: "split the upload into batches of at most the cap — the testo CLI chunks automatically (--chunk-files, default 2000) and re-plans under this cap",
	}
}

// LandedHashes answers the resume seam's probe (add-chunked-uploads
// B5-02): which of the given content hashes already LANDED in the
// testrun. Landed is the UNION of two planes (fix-chunk-resume-
// attachments): the per-run content-dedup identity (fix-upload-dedup:
// upload_files rows with a stored status; a noop shadow row witnessed a
// landing, it never landed bytes itself) AND the blob plane's live
// attachments rows by hash — a same-batch attachment keeps no registry
// row (add-storage-v3's registry skip), the attachments plane is its
// record, and without this half a resuming uploader re-POSTed every
// landed attachment alone (no same-batch result → the raw-Put path →
// the upload_files mirror rows the blob plane was built to avoid).
// Tombstoned refs do not count (their bytes may be GC'd; a re-send is a
// legitimate re-store — the attachmentsLinkedTx law), nor does a hash
// the blobs ledger flags missing (its bytes are gone, and a re-send
// re-stores them: fix-storage-trust-registered-blobs, design §6). A
// resuming uploader skips those files client-side: already-committed
// chunks are never re-POSTed — results and attachment bytes alike — and
// a re-run writes no new shadow rows for landed work. Read-only,
// bounded IN-lists; unknown run → the run-not-found envelope.
func (s *Service) LandedHashes(ctx context.Context, org, projectID, testRunID string, hashes []string) ([]string, *APIError) {
	if testRunID == "" {
		return nil, apiErr(400, "testrun-required", "testrun is required", "")
	}
	// Tenancy BEFORE body validation: a foreign/unknown run answers 404
	// whatever the payload shape — the ownership matrix's shape-only
	// probes must never learn anything from a 400-vs-404 difference.
	run, err := s.loadTestRun(ctx, org, testRunID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apiErr(404, "testrun-not-found", fmt.Sprintf("testrun %s not found", testRunID),
				"resolve the run by external ref first")
		}
		return nil, s.internalErr(err)
	}
	if run.ProjectID != projectID {
		return nil, apiErr(404, "testrun-not-found", fmt.Sprintf("testrun %s not found", testRunID),
			"resolve the run by external ref first")
	}
	for _, h := range hashes {
		if len(h) != 64 {
			return nil, apiErr(400, "bad-hash", fmt.Sprintf("hash %q is not a sha256 hex digest", h), "")
		}
		for _, c := range h {
			if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
				return nil, apiErr(400, "bad-hash", fmt.Sprintf("hash %q is not a sha256 hex digest", h), "")
			}
		}
	}
	want := make(map[string]bool, len(hashes))
	for _, h := range hashes {
		want[h] = true
	}
	landed := []string{}
	// collect folds one scan's rows into the answer (bounded to the
	// requested set — the answer is always a subset of the ask).
	collect := func(rows *sql.Rows) *APIError {
		for rows.Next() {
			var h string
			if err := rows.Scan(&h); err != nil {
				_ = rows.Close()
				return s.internalErr(err)
			}
			if want[h] {
				landed = append(landed, h)
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return s.internalErr(err)
		}
		_ = rows.Close()
		return nil
	}
	const step = 500 // bounded IN-lists (the retire pass's law)
	for start := 0; start < len(hashes); start += step {
		end := start + step
		if end > len(hashes) {
			end = len(hashes)
		}
		batch := hashes[start:end]
		ph := make([]string, 0, len(batch))
		args := make([]any, 0, len(batch)+1)
		args = append(args, testRunID)
		for _, h := range batch {
			ph = append(ph, "?")
			args = append(args, h)
		}
		inList := strings.Join(ph, ",")
		// Registry half: the stored-row hashes — minus a hash whose every
		// stored row in the run names a member of a FLAGGED PACK (openspec
		// add-ingest-batch-packs, design §6: its bytes are gone with the
		// pack; a re-send re-stores them through the door, and the landing
		// repoints the live rows).
		rows, qerr := s.db.Read.QueryContext(ctx, s.db.Rebind( //nolint:rowserrcheck // R-LR-4: collect, the callee, checks rows.Err() after its walk
			`SELECT DISTINCT u.content_hash FROM upload_files u
			 WHERE u.testrun_id = ? AND u.status != 'noop' AND u.content_hash IN (`+inList+`)
			   AND EXISTS (SELECT 1 FROM upload_files u2
			               WHERE u2.testrun_id = u.testrun_id AND u2.content_hash = u.content_hash AND u2.status != 'noop'
			                 AND u2.storage_key NOT IN (`+flaggedMemberRefsSQL+`))`), args...)
		if qerr != nil {
			return nil, s.internalErr(qerr)
		}
		if aerr := collect(rows); aerr != nil {
			return nil, aerr
		}
		// Blob-plane half: live attachments rows by hash (the record for
		// registry-skipped files; tombstoned refs never count), minus a
		// hash the ledger flags missing (its bytes are gone: a resuming
		// client re-sends the chunk, and the blob-plane path re-stores
		// them through the door — the landing clears the flag).
		// The same for a live row on a FLAGGED PACK (add-ingest-batch-packs):
		// a hash whose every live row names a flagged member is not landed.
		rows, qerr = s.db.Read.QueryContext(ctx, s.db.Rebind( //nolint:rowserrcheck // R-LR-4: collect, the callee, checks rows.Err() after its walk
			`SELECT DISTINCT a.hash FROM attachments a
			 WHERE a.testrun_id = ? AND a.deleted_at IS NULL AND a.hash IN (`+inList+`)
			   AND NOT EXISTS (SELECT 1 FROM blobs b
			                   WHERE b.org_id = a.org_id AND b.hash = a.hash AND b.missing_at > 0)
			   AND EXISTS (SELECT 1 FROM attachments a2
			               WHERE a2.testrun_id = a.testrun_id AND a2.hash = a.hash AND a2.deleted_at IS NULL
			                 AND a2.ref NOT IN (`+flaggedMemberRefsSQL+`))`), args...)
		if qerr != nil {
			return nil, s.internalErr(qerr)
		}
		if aerr := collect(rows); aerr != nil {
			return nil, aerr
		}
	}
	return landed, nil
}

func apiErr(status int, code, msg, guidance string) *APIError {
	return &APIError{Status: status, Code: code, Message: msg, Guidance: guidance}
}

// internalErr hides the underlying cause behind an opaque 500 with a
// correlation id: the real error (driver/SQL/path text included) is logged
// internally, never leaked to the response (spec 02 error hygiene).
// EXCEPT the busy class (fix-b5-quick B5-04): SQLite lock contention is
// a normal retryable state under write concurrency, not a server fault —
// it maps to 503 + Retry-After (storage-busy) so ordinary sharded-CI
// upload shapes never see a 500. And EXCEPT the storage's own verdicts
// (add-storage-backpressure, design section 3): a write the gate refused
// and a storage slow after its retries — or the batch budget running out —
// are the 429 storage-slow, never a 500, counted where they met the batch
// (inside the transaction, unless the caller knows better: the attachment
// pass classifies its own, the transaction having landed).
func (s *Service) internalErr(err error) *APIError {
	if db.IsSQLiteBusy(err) {
		s.log.Warn("ingest storage busy — surfacing 503", "err", err.Error())
		return &APIError{
			Status: 503, Code: "storage-busy",
			Message:           "storage is under heavy write load; retry shortly",
			Guidance:          "safe to retry the same batch (ingest is idempotent)",
			RetryAfterSeconds: busyRetryAfterSeconds,
		}
	}
	if aerr, ok := s.storageSlow(err, insideTx, "", ""); ok {
		return aerr
	}
	corr := ids.New()[:12]
	s.log.Error("ingest internal error", "correlationId", corr, "err", err.Error())
	return apiErr(500, "internal",
		"internal error; quote correlation id "+corr+" when reporting this", "")
}

// busyRetryAfterSeconds is the Retry-After hint on storage-busy 503s:
// busy_timeout is 30s and the burst contention windows in the Block 5
// probes were seconds — 2s asks the client to rejoin the queue without
// storming it. Package var so tests can pin it.
var busyRetryAfterSeconds = 2

// errConcurrentCreate marks a lost first-sighting race (project, testRun,
// case, or raw-version allocation): the unique index won on another writer
// (spec 01 failure table — serialized writer for SQLite; unique index +
// retry for Postgres).
var errConcurrentCreate = errors.New("entity created concurrently")

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint") || // SQLite
		strings.Contains(msg, "duplicate key") || // Postgres
		strings.Contains(msg, "23505") // SQLSTATE unique_violation
}

// stagedFile is a batch file after registry comparison and raw staging.
type stagedFile struct {
	input       FileInput
	hash        string
	version     int    // 0 = noop (identical re-upload)
	prevVersion int    // registry version before this batch (0 = none)
	prevKey     string // registry storage key (noop keeps it)
	key         string // storage key when version > 0
	replaced    bool   // superseded earlier version → reindex
	// deduped marks the fix-upload-dedup content no-op: the file's sha256
	// already landed in this testRun under ANOTHER filename (or an older
	// version of this one), so the bytes are skipped — no raw copy, no
	// re-parked quarantine, no result rows. The landed registry row is the
	// anchor (prevVersion/prevKey point at it).
	deduped bool
	// blobPlane marks the files whose bytes the blob plane owns (the
	// raw-dedupe path: same-batch-referenced attachment-class files, and
	// noops over a legacy blob-keyed registry row). add-storage-v3: such
	// files SKIP their upload_files row — the blob plane's refcount plus
	// the attachments/run_artifacts rows ARE the record. The flag never
	// sets for files that keep rows: result JSONs, context files,
	// globals, parse errors (quarantine), orphans and late arrivals.
	blobPlane bool
	// repair marks a blob-plane noop whose linked hash the ledger flags
	// missing (openspec fix-storage-trust-registered-blobs, design §6):
	// the attachments row IS the record and stands (the re-send stays a
	// noop), and the attachment pass adds a repair job for the bytes —
	// the door writes them (the row is flagged, so not registered) and
	// the landing clears the flag; no referrer row, no event. A live row
	// that names a member of a FLAGGED PACK marks it too (add-ingest-
	// batch-packs, design §6): the door writes the blob and the landing
	// repoints the live rows to it.
	repair bool
	// packMember marks a file whose bytes are a MEMBER of this batch's
	// pack (openspec add-ingest-batch-packs): key is the member's ref,
	// {pack key}/{hash}; no object of its own, no blob object. A twin of
	// an already-staged member carries the same ref and adds no frame.
	packMember bool
}

// memberRef answers the pack member's ref when the file's bytes live in a
// pack — its own frame (packMember) or its anchor's (a deduped noop's
// prevKey names the landed member) — and "" when they do not.
func (st stagedFile) memberRef() string {
	if IsPackRef(st.key) {
		return st.key
	}
	if IsPackRef(st.prevKey) {
		return st.prevKey
	}
	return ""
}

func (st stagedFile) registryVersion() int {
	if st.version == 0 {
		return st.prevVersion
	}
	return st.version
}

func (st stagedFile) registryKey() string {
	if st.version == 0 {
		return st.prevKey
	}
	return st.key
}

// attachmentClassFile reports whether the staged file parsed as
// NOTHING structured (parseFile's default branch — attachments and
// unknown payloads): its bytes are content-addressed blob material, not
// result/props/globals input. Such a file referenced by a same-batch
// result skips its raw copy (the blob plane owns the bytes).
func attachmentClassFile(p parsedFile) bool {
	return p.err == nil && len(p.results) == 0 && len(p.props) == 0 && len(p.globals) == 0 && p.container == nil
}

// parsedFile is one batch file's parse outcome. Parsing is pure and runs
// before the write transaction; staging decides which results get indexed.
// A `*-container.json` that decoded rides `container` (never beside
// results: the container is STRUCTURED — a fixture-carrying file stored
// raw like a result, never blob material — openspec
// add-allure2-container-ingest, design §2); one that failed to decode is
// `err`, the result file's quarantine law.
type parsedFile struct {
	results   []model.Result
	props     []model.Property
	globals   []model.RunArtifactInput // *-globals.json entries (add-run-artifacts)
	container *Allure2Container        // a decoded *-container.json
	err       error                    // parse failure → quarantine, batch proceeds
}

// IngestBatch runs the full pipeline for one upload request. The batch
// span (spec 11 self plane) wraps the whole call; ingest counters and the
// batch-duration histogram land here — one place, every entry path
// (testRun-scoped, project-level, per-result lane all funnel through).
// Virtual projects are projects rows now (kind='virtual',
// add-orgs-tenancy rule 6): the old vp_ reserved-id-prefix guard RETIRED
// — kind is the discriminator; writes to virtual projects are refused
// by the kind check, not by an id-shape reservation.

func (s *Service) IngestBatch(ctx context.Context, org string, req BatchRequest) (res *BatchResult, aerr *APIError) {
	// WRITE ORG LAW (slice 2): a write NEVER stamps an empty org — the
	// instance-scope principal (operator, none-mode) auto-creating a
	// project lands it in the default org, exactly like the explicit
	// create route; every org-bound request arrives with its real org.
	if org == "" {
		org = model.DefaultOrgID
	}
	start := time.Now()
	// THE TALLY (add-storage-backpressure, design section 4): the batch's
	// context carries its write tally; the metered store adds every write op
	// that lands to it, and the deferred block observes it under the
	// attempt's outcome.
	ctx, tally := storage.WithBatchTally(ctx)
	ctx, span := obs.StartIngestBatch(ctx, req.Project, len(req.Files))
	defer func() {
		outcome := "ok"
		if aerr != nil {
			outcome = "rejected"
			obs.EndErr(span, aerr)
		} else {
			obs.EndOK(span)
		}
		// Nil-safe helpers (obs.Metrics methods no-op on a nil receiver):
		// a bare-constructor service (no AttachMetrics) is unmetered.
		//
		// fix-b5-quick B5-07 — the attempt plane vs the commit plane:
		// uploads_total keeps its attempt-plane {ok|rejected} shape
		// (dashboards already read it), but batch_duration now samples
		// COMMITTED batches only (a rolled-back attempt used to inflate
		// it — 100k "results" and two duration samples for two dead 50k
		// batches), and every attempt lands on batches_total with its
		// honest outcome: committed (200 ack), rolled_back (5xx-class —
		// the work never landed), rejected (4xx-class client error).
		// A storage-slow 429 is read off the TRANSACTION, never off its
		// status (add-storage-backpressure, design section 3): the answer
		// carries the outcome of where it met the batch — rejected at the
		// admission, rolled_back inside the write transaction, committed
		// from the post-commit attachment pass.
		batchOutcome := "committed"
		if aerr != nil {
			switch {
			case aerr.storageOutcome != "":
				batchOutcome = aerr.storageOutcome
			case aerr.Status >= 500:
				batchOutcome = "rolled_back"
			default:
				batchOutcome = "rejected"
			}
		}
		s.opt.Metrics.IngestBatchOutcome(req.Project, batchOutcome)
		if batchOutcome == "committed" {
			s.opt.Metrics.IngestBatchDuration(req.Project, time.Since(start).Seconds())
		}
		// The writes of every attempt that reached the store stage count
		// under its outcome: a rolled-back batch's objects are the churn an
		// operator must see.
		if tally.StoreReached() {
			objects, bytes := tally.Snapshot()
			s.opt.Metrics.IngestBatchWritten(req.Project, batchOutcome, objects, bytes)
		}
		s.opt.Metrics.IngestUpload(req.Project, outcome)
	}()
	if req.Project == "" {
		return nil, apiErr(400, "project-required", "project is required", "")
	}
	if len(req.Files) == 0 {
		return nil, apiErr(400, "empty-batch", "upload contains no files", "")
	}
	// Batch cap (add-chunked-uploads B5-01b): one batch is one write
	// transaction; an over-cap batch would hold the instance-global
	// writer for minutes. Refused BEFORE any staging, with the cap and
	// the chunking remedy named (the shared builder keeps the route-side
	// check byte-identical). 0 = uncapped (embedders, bare constructors).
	// the LIVE cap (the review fix): the Fn view wins when wired — a
	// runtime RAISE or a 0-uncap must reach this seam, not just the
	// routes (the hot-reloadable promise)
	maxBatch := s.opt.MaxBatchFiles
	if s.opt.MaxBatchFilesFn != nil {
		maxBatch = s.opt.MaxBatchFilesFn()
	}
	if maxBatch > 0 && len(req.Files) > maxBatch {
		return nil, BatchTooLargeError(maxBatch)
	}
	// Wrapper executor context validates up front (mirrors the finish
	// body's bad-executor 400): it attaches on arrival in ANY batch.
	executorProps, xerr := executorPropsFromRaw(req.Executor)
	if xerr != nil {
		return nil, xerr
	}
	for _, f := range req.Files {
		if err := sanitizeName(f.Name); err != nil {
			return nil, apiErr(400, "bad-filename", err.Error(), "")
		}
	}
	// Last occurrence wins for duplicate filenames within one batch: the
	// registry is one row per (batch, filename, version).
	req.Files = dedupeFiles(req.Files)

	// Disk floor (spec 02 failure table: disk full → 507, never silent drop).
	if s.opt.Disk != nil {
		usage, derr := s.opt.Disk.CheckDisk(ctx)
		if derr == nil && usage.OverCap(s.opt.DiskCapRatio) {
			s.alarmDiskFull(ctx, usage)
			return nil, apiErr(507, "disk-full",
				"storage disk over configured cap; ingest paused",
				"free disk space or adjust TESTORAMA_DISK_CAP; alarm visible at /api/v1/health")
		}
	}

	projectNew := false
	mintSpace := "" // the resolved space a first-sight mint lands in (add-push-space-default)
	exists, err := s.projectExists(ctx, req.Project)
	if errors.Is(err, errVirtualProject) {
		return nil, virtualProjectRefusal(req.Project)
	}
	if err != nil {
		return nil, s.internalErrCtx(ctx, req.Project, err)
	}
	if !exists {
		if !s.opt.AutoCreateProjects && !req.AutoCreateProject {
			return nil, apiErr(404, "project-not-found",
				fmt.Sprintf("project %q does not exist", req.Project),
				"create it first or enable TESTORAMA_AUTO_CREATE_PROJECTS")
		}
		projectNew = true
		// The mint-time space resolution (openspec add-push-space-default):
		// explicit > the pushing identity's single space > ungrouped — with
		// the honest multi-space refusal. Runs HERE, before any bytes are
		// staged; a re-push of an existing project never enters this branch
		// (existing projects keep their space).
		var serr *APIError
		mintSpace, serr = s.resolveMintSpace(ctx, org, req.Space, req.PusherUserID)
		if serr != nil {
			return nil, serr
		}
	}

	testRun, testRunNew, aerr := s.resolveTestRun(ctx, org, req.Project, req)
	if aerr != nil {
		return nil, aerr
	}
	// THE STAMP (add-storage-backpressure, design section 4): the resolved
	// testrun rides the batch's context, so the storage meter attributes the
	// batch's ops to it (the p95 window names the run; never a label).
	ctx = storage.WithTestRun(ctx, testRun.ID)
	// Normative implicit batch finish: project-level uploads only.
	autoFinish := !req.Live && req.TestRunID == ""

	res, aerr = s.process(ctx, processParams{
		org: org, projectID: req.Project, projectNew: projectNew, mintSpace: mintSpace,
		testRun: testRun, testRunNew: testRunNew, autoFinish: autoFinish, req: req,
		executorProps: executorProps,
	})
	if aerr != nil && aerr.retryTestRun {
		// Concurrent first sighting won a unique index (Postgres path —
		// SQLite is serialized): reload EVERYTHING the race may have settled
		// (project and testRun) and redo the batch once.
		if exists, perr := s.projectExists(ctx, req.Project); errors.Is(perr, errVirtualProject) {
			return nil, virtualProjectRefusal(req.Project)
		} else if perr != nil {
			return nil, s.internalErrCtx(ctx, req.Project, perr)
		} else {
			projectNew = !exists
		}
		testRun, testRunNew, aerr = s.resolveTestRun(ctx, org, req.Project, req)
		if aerr != nil {
			return nil, aerr
		}
		res, aerr = s.process(ctx, processParams{
			org: org, projectID: req.Project, projectNew: projectNew, mintSpace: mintSpace,
			testRun: testRun, testRunNew: testRunNew, autoFinish: autoFinish, req: req,
			executorProps: executorProps,
		})
	}
	return res, aerr
}

type processParams struct {
	org        string
	projectID  string
	projectNew bool
	// mintSpace is the RESOLVED space a first-sight project mint lands
	// in ("" = ungrouped) — resolved once in IngestBatch before staging
	// (add-push-space-default); fires only when projectNew.
	mintSpace  string
	testRun    testRunRow
	testRunNew bool
	autoFinish bool
	req        BatchRequest
	// executorProps is the WRAPPER executor context (BatchRequest.Executor),
	// parsed once at IngestBatch entry: stored on the testRun at arrival in
	// ANY batch — before any results import — so every finish path inherits
	// it (never blank mid-flight).
	executorProps []model.Property
}

// resolveTestRun implements the normative testRun resolution: explicit testRun
// id, or external_ref via (project, external_ref) identity; unresolvable →
// 400 with guidance.
func (s *Service) resolveTestRun(ctx context.Context, org, projectID string, req BatchRequest) (testRunRow, bool, *APIError) {
	if req.TestRunID != "" {
		// Boundary id validation (add-orgs-tenancy rule 1): ONE grammar,
		// type confusion caught at parse — an id that is not a run_-shape
		// never reaches a query. Well-formed-but-unknown stays 404 below.
		if model.IDKind(req.TestRunID) != model.PrefixRun {
			return testRunRow{}, false, apiErr(400, "bad-testrun-id",
				fmt.Sprintf("testRun id %q is not a run_ id", req.TestRunID),
				"testRun ids use the run_ grammar (30 chars); check the id from the create/upload response")
		}
		l, err := s.loadTestRun(ctx, org, req.TestRunID)
		if errors.Is(err, sql.ErrNoRows) {
			return testRunRow{}, false, apiErr(404, "testrun-not-found",
				fmt.Sprintf("testRun %q does not exist", req.TestRunID), "")
		}
		if err != nil {
			return testRunRow{}, false, s.internalErrCtx(ctx, projectID, err)
		}
		if l.ProjectID != projectID {
			return testRunRow{}, false, apiErr(404, "testrun-not-found",
				fmt.Sprintf("testRun %q is not in project %q", req.TestRunID, projectID), "")
		}
		return l, false, nil
	}

	ref := strings.TrimSpace(req.ExternalRef)
	if ref == "" {
		// Out-of-order tolerance: executor.json may ride in the batch itself —
		// peek it for the CI-job + build-order default (spec 02).
		for _, f := range req.Files {
			if path.Base(f.Name) == "executor.json" {
				if _, r, _ := ParseExecutor(f.Content); r != "" {
					ref = r
					break
				}
			}
		}
	}
	if ref == "" {
		return testRunRow{}, false, apiErr(400, "external-ref-required",
			"upload cannot be resolved to a testRun: no X-Testrun-Ref header, no prior testRun, and no executor.json build order",
			"send X-Testrun-Ref: <job#build>, create the testRun first via POST /api/v1/projects/{p}/testruns, or include executor.json with buildName/buildOrder")
	}
	l, err := s.loadTestRunByRef(ctx, org, projectID, ref)
	if errors.Is(err, sql.ErrNoRows) {
		return testRunRow{
			ID: testRunIDFor(org, projectID, ref, nowMillis()), ProjectID: projectID,
			ExternalRef: ref, Lifecycle: string(model.LifecycleLive),
			Title: firstNonEmpty(req.Title, ref),
		}, true, nil
	}
	if err != nil {
		return testRunRow{}, false, s.internalErrCtx(ctx, projectID, err)
	}
	return l, false, nil
}

// testRunRow is the working set of a testRun during ingest.
type testRunRow struct {
	ID          string
	ProjectID   string
	ExternalRef string
	Lifecycle   string
	Title       string
}

func (s *Service) loadTestRun(ctx context.Context, org, id string) (testRunRow, error) {
	var l testRunRow
	var ref sql.NullString
	w, args := `id = ?`, []any{id}
	if org != "" {
		w += ` AND org_id = ?`
		args = append(args, org)
	}
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, project_id, external_ref, lifecycle, title FROM testruns WHERE `+w), args...).
		Scan(&l.ID, &l.ProjectID, &ref, &l.Lifecycle, &l.Title)
	if err != nil {
		return l, err
	}
	l.ExternalRef = ref.String
	return l, nil
}

func (s *Service) loadTestRunByRef(ctx context.Context, org, projectID, ref string) (testRunRow, error) {
	var l testRunRow
	w, args := `project_id = ? AND external_ref = ?`, []any{projectID, ref}
	if org != "" {
		w += ` AND org_id = ?`
		args = append(args, org)
	}
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, project_id, external_ref, lifecycle, title FROM testruns
		 WHERE `+w), args...).
		Scan(&l.ID, &l.ProjectID, &l.ExternalRef, &l.Lifecycle, &l.Title)
	return l, err
}

// errVirtualProject marks a kind='virtual' project id on the ingest
// lane (add-audit-fixes-3 finding 6, task 8 — the deferred
// defense-in-depth half): the middleware's virtual enforcement arms
// only when the resolver is healthy, so the ingest lane must refuse
// virtual ids ITSELF — existence-only checks degraded a read-only
// view to a writable target under a resolver failure.
var errVirtualProject = errors.New("ingest: virtual project")

// virtualProjectRefusal is the ingest lane's UNIFORM answer for a
// virtual id — the same pointed 400 the middleware's read-only
// surface table gives (code virtual-project-readonly), so the refusal
// shape is identical whichever gate fires first.
func virtualProjectRefusal(project string) *APIError {
	return apiErr(400, "virtual-project-readonly",
		fmt.Sprintf("virtual projects are read-only views: %q is a virtual project", project),
		"open one of the member projects (see GET /api/v1/projects) - uploads, triage, defects, requirements, settings and every write stay in real projects")
}

func (s *Service) projectExists(ctx context.Context, id string) (bool, error) {
	var kind string
	err := s.db.Read.QueryRowContext(ctx,
		s.db.Rebind(`SELECT kind FROM projects WHERE id = ?`), id).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// Task 8 (finding 6): a virtual project EXISTS but never accepts
	// writes — the kind refusal here, not an id-shape reservation (the
	// 00021 law), and not only at the middleware (the resolver-failure
	// downgrade path this finding rode).
	if kind == "virtual" {
		return false, errVirtualProject
	}
	return true, nil
}

// process runs steps 1–6 of the pipeline for one resolved batch. The
// raw-version allocation and RAW storage happen INSIDE the write
// transaction, behind the testRun-row lock — two concurrent identical
// uploads collapse to an idempotent no-op, two concurrent changed-content
// uploads get sequential versions, and the stored bytes always match the
// registry hash (TOCTOU closed).
func (s *Service) process(ctx context.Context, p processParams) (*BatchResult, *APIError) {
	now := nowMillis()

	// A closed testRun rejects and quarantines (spec 01 failure table: 409).
	if p.testRun.Lifecycle == string(model.LifecycleClosed) {
		batchID, outcomes, quarantineEvents := s.quarantineBatch(ctx, p.org, p.projectID, p.testRun.ID, p.req.Files, "testRun closed", p.req.Source, now)
		s.countQuarantined(p.projectID, outcomes)
		// The events ride the standalone outbox now the transaction ended.
		for i := range quarantineEvents {
			s.emitStandalone(ctx, quarantineEvents[i])
		}
		e := apiErr(409, "testrun-closed",
			fmt.Sprintf("testRun %s is closed; results are rejected", p.testRun.ID),
			"files were quarantined under the testRun prefix; create a new testRun")
		e.BatchID = batchID
		return nil, e
	}

	// --- 1. Parse + normalize per file (pure; per-file errors quarantine at
	// staging). Files that turn out to be noop re-uploads are dropped there.
	// The parse stage span (spec 11) wraps the loop. The per-format results
	// counter moved POST-COMMIT (fix-b5-quick B5-07): parse-time counting
	// made rolled-back attempts count as ingested work (100k "results"
	// for two dead 50k batches — block-5-evidence §2.4); only committed
	// work counts now.
	pctx, parseSpan := obs.StartIngestStage(ctx, "parse")
	// Bounded parallel prepare (add-ingest-batching task 3): parseFile is
	// pure format dispatch over immutable bytes and the per-file sha256
	// used to be computed INSIDE the write transaction — both move onto
	// the prepare pool, hashes minted ONCE per batch and threaded through
	// every busy restart (file bytes are immutable for the batch's
	// lifetime). The pool PREPARES ONLY: DB writes stay on the single
	// serialized writer (the locked-517 law).
	parsed, fileHashes := parseAndHashFiles(p.req.Files)
	obs.EndOK(parseSpan)

	// --- 2. Transform hooks (spec 02's order is an OBSERVABLE order —
	// raw kept, then transformed, then indexed — not a lock-holding
	// one; fable B3-03): the chain resolves ONCE, on the caller's
	// context, and applies to the parsed results BEFORE the write
	// transaction. Third-party plugin code never runs under the
	// instance's single write lock (a slow plugin used to stall every
	// concurrent write and each busy restart re-invoked it), and a
	// fail-closed abort rejects the batch here, before anything is
	// staged — stores nothing; the 409's "retry as a unit" is the whole
	// contract. The resolved chain threads into the commit, so the
	// recorded chain is exactly the chain that ran.
	chain := s.batchChain()
	transformSkipped, terr := applyChainOverParsed(pctx, chain, parsed)
	if terr != nil {
		return nil, apiErr(409, "transform-fail-closed", terr.Error(),
			"the batch was rejected; nothing was indexed — retry as a unit")
	}

	// --- 3–4. Staging (registry compare + RAW store) and the batch DB
	// commit run in one write transaction. The seam retries the WHOLE
	// transaction on SQLite lock contention (locked-517: a second
	// process writing the same file can starve even a 30s busy_timeout,
	// and snapshot staleness never waits at all) — the batch is
	// idempotent (content-addressed raw storage, deterministic ids,
	// unique-index race handling), so a restart converges. The transform
	// chain above is OUTSIDE the retry: a BUSY restart re-lands rows,
	// never re-invokes plugins. (The Postgres first-sighting race below
	// re-runs process() — parse and transform once more: plugins are
	// called twice there, over a fresh parse, never applied twice to
	// the same results.)
	// fix-b5-quick B5-07: the seam's wall window is the WRITER HOLD —
	// observed per attempt outcome (committed or rolled back, the
	// occupancy is real either way); the B5-01 acceptance number (writer
	// hold p95) reads off testorama_ingest_writer_hold_seconds.
	sctx, storeSpan := obs.StartIngestStage(pctx, "store")
	batchID := ids.New()
	// THE STORE STAGE (add-storage-backpressure, design section 4): from
	// here the batch's writes count on the per-batch histograms, whatever
	// the attempt's outcome.
	if t := storage.BatchTallyFrom(sctx); t != nil {
		t.EnterStore()
	}
	// THE ADMISSION (design section 1): the reservation at the storage's
	// write gate comes BEFORE the transaction opens — the pack PUT inside
	// it runs under the reservation and never waits at the gate, so the
	// writer is never parked on a slot; a gate that cannot spare the batch's
	// slots refuses it here, nothing written (the admission 429).
	tctx, release, aerr := s.admit(sctx, p.projectID, p.testRun.ID)
	if aerr != nil {
		obs.EndErr(storeSpan, aerr)
		return nil, aerr
	}
	writerHoldStart := time.Now()
	commit, cerr := s.commitBatchRetryBusy(tctx, commitParams{
		org:       p.org,
		projectID: p.projectID, projectNew: p.projectNew, mintSpace: p.mintSpace,
		testRun: p.testRun, testRunNew: p.testRunNew, autoFinish: p.autoFinish,
		batchID: batchID, files: p.req.Files, parsed: parsed, hashes: fileHashes, now: now,
		source: p.req.Source, executorProps: p.executorProps, lease: p.req.Lease,
		chain: chain, transformSkipped: transformSkipped,
	})
	// The reservation ends with the transaction, commit or rollback, and
	// so does the stamped context: everything below runs on sctx, the
	// batch's ordinary context — the attachment pass takes its slots as
	// ordinary writes (its refusal is the gate 429 of a COMMITTED batch).
	if release != nil {
		release()
	}
	s.opt.Metrics.IngestWriterHoldSeconds(p.projectID, time.Since(writerHoldStart).Seconds())
	// Quarantine events queue during the transaction (the standalone outbox
	// write would deadlock on the single SQLite writer): emit them now,
	// regardless of the commit outcome (storage is append-only). The emit
	// stage span (spec 11) wraps the ACTUAL event emission — the outbox
	// writes — not the attachment pass below.
	ectx, emitSpan := obs.StartIngestStage(sctx, "emit")
	for _, e := range commit.quarantineEvents {
		s.emitStandalone(ectx, e)
	}
	obs.EndOK(emitSpan)
	if cerr != nil {
		obs.EndErr(storeSpan, cerr)
		if errors.Is(cerr, errConcurrentCreate) {
			race := apiErr(503, "ingest-race",
				"concurrent first sighting; the batch is retried", "")
			race.retryTestRun = true
			return nil, race
		}
		// A storage verdict inside the transaction (add-storage-backpressure):
		// the gate or budget 429 of a batch that rolled back, named with its
		// project and run in the Warn.
		if aerr, ok := s.storageSlow(cerr, insideTx, p.projectID, p.testRun.ID); ok {
			return nil, aerr
		}
		// The batch's own context ended under the error (a shutdown's
		// cancellation, the budget's expiry): never an internal error.
		if aerr := s.contextAnswer(ctx, insideTx, p.projectID, p.testRun.ID); aerr != nil {
			return nil, aerr
		}
		return nil, s.internalErr(cerr)
	}
	obs.EndOK(storeSpan)
	s.countQuarantined(p.projectID, commit.outcomes)

	// --- 4a. Commit-plane results counter (fix-b5-quick B5-07): the
	// batch's write transaction LANDED — its parsed results count now,
	// exactly once, by format. A rolled-back attempt never reaches here.
	for i := range parsed {
		if parsed[i].err == nil {
			s.opt.Metrics.IngestResultsAdd(p.projectID,
				formatOf(p.req.Files[i].Name), len(parsed[i].results))
		}
	}

	// --- 5. Attachments: content-addressed blobs through the ledger-aware
	// door (fix-storage-trust-registered-blobs: a registered hash lands no
	// request, any other hash one write and no presence probe).
	// Refs are immutable and the registry dedupes, so best-effort post-commit
	// is safe; attachment.stored fires for dedup hits and new blobs alike.
	// The pass carries its own stage name — "emit" belongs to the outbox
	// writes above, not to the blob pass.
	//
	// B5-04 (fix-b5-quick): the pass runs under the SAME bounded busy-retry
	// the batch seam uses — this lane is where the 8-parallel-burst 500
	// leaked from (block-5-evidence §2.3): the batch commits, then the
	// per-attachment transactions lose the write lock to a sibling batch
	// and SQLITE_BUSY surfaced as a client-visible 500. The lane is
	// idempotent (the ledger decides a blob write; the ref rows are ON
	// CONFLICT DO NOTHING), so a restart converges; residual busy maps to
	// 503 + Retry-After in internalErr. A storage verdict here
	// (add-storage-backpressure) is the gate or budget 429 of a batch
	// whose transaction DID land: counted committed, its message saying
	// the results were indexed and a re-send completes the attachments.
	actx, attSpan := obs.StartIngestStage(sctx, "attachments")
	var metricAtts []mh.Attachment
	var attErr error
	_, attErr = retryOnBusy(actx, busyRetryAttempts, busyRetryPause, func() (struct{}, error) {
		metricAtts, attErr = s.storeAttachments(actx, p.org, p.projectID, p.testRun.ID, commit.staged, parsed, commit.results, commit.containerRefs)
		return struct{}{}, attErr
	})
	if attErr != nil {
		// The blob plane is the ONLY copy for deduped attachment files; a
		// failed store must fail the batch so the client retries (the
		// idempotent re-run heals: the ledger decides the write, and the
		// ref rows are ON CONFLICT DO NOTHING).
		obs.EndErr(attSpan, attErr)
		if aerr, ok := s.storageSlow(attErr, afterTx, p.projectID, p.testRun.ID); ok {
			return nil, aerr
		}
		if aerr := s.contextAnswer(ctx, afterTx, p.projectID, p.testRun.ID); aerr != nil {
			return nil, aerr
		}
		return nil, s.internalErr(attErr)
	}
	obs.EndOK(attSpan)

	// --- 5a. Run-artifact globals (add-run-artifacts): fill PENDING global
	// attachment rows from earlier batches' registry or THIS batch's late
	// files (bytes that arrive after their *-globals.json). Best-effort
	// post-commit, same posture as the attachment pass above — the rows
	// are honestly pending until the bytes exist.
	s.resolveRunArtifacts(sctx, p.org, p.projectID, p.testRun.ID, commit.staged, parsed)

	// --- 5a'. Categories seeding (openspec add-categories-import): the
	// batch's categories files (categories.json + the .js spellings,
	// raw-staged verbatim) seed kind='category' defect-pattern
	// suggestions through the attached triage seeder — POST-COMMIT and
	// best-effort by contract, exactly like the metric passes: a parse
	// refusal, a settings-off, or a seeding error logs and the import
	// stands (the categories file is never worth a failed upload). The
	// match stays BOUNDED to the importing run's failures — never a
	// historical scan.
	if seeder := s.categoriesSeeder(); seeder != nil {
		if cats := collectCategoriesFiles(commit.staged); len(cats) > 0 {
			if serr := seeder.SeedCategories(sctx, p.org, p.projectID, p.testRun.ID, cats); serr != nil {
				s.log.Warn("categories seeding skipped (the import stands)",
					"testRun", p.testRun.ID, "err", serr.Error())
			}
		}
	}

	// --- 5b. Metric extraction (add-metric-history): the post-store
	// transform-hook lane. Per attachment, behind the per-project toggle
	// (off | auto | strict, default OFF). Best-effort by contract: a parse
	// failure or DB hiccup logs inside the extractor — extraction never
	// fails the upload, the attachment stays a normal attachment.
	if s.metricx != nil {
		s.metricx.Extract(actx, p.projectID, p.testRun.ID, metricAtts)

		// --- 5c. Perf files (add-perf-metrics): the batch's perf-named
		// files — raw-staged verbatim by the import walk — become
		// run-anchored metric rows at the same post-commit seam, behind
		// the same project toggle (off | auto | strict; a perf file name
		// is a declared carrier, so auto and strict both extract). Call
		// shape pinned by TestPerfFileEndToEndRunAnchoredMetrics
		// (internal/importfmt).
		var perfFiles []mh.PerfFile
		for i := range commit.staged {
			if base := path.Base(commit.staged[i].input.Name); mh.IsPerfFileName(base) {
				perfFiles = append(perfFiles, mh.PerfFile{Source: base, Content: commit.staged[i].input.Content})
			}
		}
		s.metricx.ExtractPerf(actx, p.projectID, p.testRun.ID, perfFiles)
	}

	// --- 6. Response view (fresh counters from the commit).
	view, verr := s.loadTestRunView(ctx, p.testRun.ID)
	if verr != nil {
		if aerr := s.contextAnswer(ctx, afterTx, p.projectID, p.testRun.ID); aerr != nil {
			return nil, aerr
		}
		return nil, s.internalErr(verr)
	}
	// Implicit batch finish (spec 02): the testRun finished in this commit —
	// feed the testRun-duration histogram (every finish path feeds it once).
	if p.autoFinish && view.Lifecycle == string(model.LifecycleFinished) {
		s.observeFinish(ctx, p.projectID, p.testRun.ID)
		// Coverage % into metrics history (add-requirements-traceability):
		// one snapshot per finished testRun, best-effort post-commit.
		s.SnapshotRequirementCoverage(ctx, p.org, p.projectID, p.testRun.ID)
	}
	return &BatchResult{
		BatchID: batchID, ProjectID: p.projectID, TestRunID: p.testRun.ID,
		TestRunTitle: view.Title, ExternalRef: p.testRun.ExternalRef,
		Lifecycle: view.Lifecycle, Verdict: view.Verdict,
		Counts: view.Counts, Created: p.testRunNew, Files: commit.outcomes,
		Warnings: commit.warnings, Gate: view.Gate,
	}, nil
}

// countQuarantined adds the quarantined-file outcome rows to the uploads
// counter (spec 11: outcome=ok|rejected|quarantined — a batch that
// quarantines files is counted per quarantined file in addition to its
// batch-level outcome).
func (s *Service) countQuarantined(project string, outcomes []FileOutcome) {
	for _, o := range outcomes {
		if o.Status == OutcomeQuarantined {
			s.opt.Metrics.IngestUpload(project, "quarantined")
		}
	}
}

// formatOf names the parse format of one uploaded file for the
// testorama_ingest_results_total{format} label (mirrors parseFile's
// dispatch; context files carry no results and count as "properties").
func formatOf(name string) string {
	base := path.Base(name)
	switch {
	case IsAllure2Result(base):
		return "allure2"
	case IsAllure2Container(base):
		// A container is a result-bearing file of the allure2 format: it
		// counts under the label with zero results (openspec
		// add-allure2-container-ingest, design §2).
		return "allure2"
	case IsJUnit(base):
		return "junit"
	case base == allureEnvPropsFile, base == allureExecutorFile:
		return "properties"
	default:
		return "other"
	}
}

// observeFinish feeds the testRun-duration histogram from the stored
// timestamps — one read, shared by every finish path (explicit, implicit
// batch, heartbeat timeout in live). Best-effort by design.
func (s *Service) observeFinish(ctx context.Context, projectID, testRunID string) {
	if s.opt.Metrics == nil {
		return
	}
	var created, finished int64
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT created_at, finished_at FROM testruns WHERE id = ?`), testRunID).
		Scan(&created, &finished)
	if err != nil || finished <= 0 {
		return
	}
	d := float64(finished-created) / 1000
	if d < 0 {
		d = 0
	}
	s.opt.Metrics.TestRunFinished(projectID, d)
}

// ingestPrepareWorkers bounds the ingest prepare pool (add-ingest-batching
// task 3): parsing, hashing and blob staging fan out over GOMAXPROCS
// workers — floor 2, cap 8 (past that the single serialized writer and
// the disk, not CPU, are the wall; zstd encoders run one goroutine each
// by construction). Workers PREPARE ONLY — every DB write stays on the
// write pool (the locked-517 single-writer law, never widened).
func ingestPrepareWorkers() int {
	n := runtime.GOMAXPROCS(0)
	if n < 2 {
		n = 2
	}
	if n > 8 {
		n = 8
	}
	return n
}

// parseAndHashFiles is the batch's bounded parallel prepare: the pure
// per-file parse and the sha256 (the registry-compare input) computed
// together, index-ordered — workers write disjoint slots, the outputs
// are parallel to files whatever the completion order. The serial path
// is the pool of one (len(files) <= 1 skips the goroutines entirely).
func parseAndHashFiles(files []FileInput) (parsed []parsedFile, hashes []string) {
	parsed = make([]parsedFile, len(files))
	hashes = make([]string, len(files))
	one := func(i int) {
		parsed[i] = parseFile(files[i])
		sum := sha256.Sum256(files[i].Content)
		hashes[i] = hex.EncodeToString(sum[:])
	}
	workers := ingestPrepareWorkers()
	if workers <= 1 || len(files) <= 1 {
		for i := range files {
			one(i)
		}
		return parsed, hashes
	}
	if workers > len(files) {
		workers = len(files)
	}
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				i := int(next.Add(1)) - 1
				if i >= len(files) {
					return
				}
				one(i)
			}
		}()
	}
	wg.Wait()
	return parsed, hashes
}

// rawStage is one deferred raw-plane put from commitBatch's staging
// loop: the storage key is decided (registry versioning happened in the
// serial loop — the landed-set dedupe is order-law), the bytes immutable
// for the batch's lifetime.
type rawStage struct {
	key     string
	content []byte
	pos     int // the file's place in the batch (the first error in declaration order)
}

// parseFile dispatches one file to its parser. Context files contribute
// testRun properties; categories.json is raw-only; a `*-container.json`
// is parsed for a test's fixtures (stored raw like a result, never a
// result itself: it rides parsedFile.container, design §2).
func parseFile(f FileInput) parsedFile {
	base := path.Base(f.Name)
	switch {
	case IsAllure2Result(base):
		r, err := ParseAllure2Result(f.Name, f.Content)
		if err != nil {
			return parsedFile{err: err}
		}
		return parsedFile{results: []model.Result{r}}
	case IsAllure2Container(base):
		c, err := ParseAllure2Container(f.Name, f.Content)
		if err != nil {
			return parsedFile{err: err}
		}
		return parsedFile{container: &c}
	case IsJUnit(base):
		out, err := ParseJUnit(f.Name, f.Content)
		if err != nil {
			return parsedFile{err: err}
		}
		// Suite timestamp (UTC when offset-less) anchors ordering for JUnit
		// results that carry no absolute times (spec 02).
		for j := range out.Results {
			r := &out.Results[j]
			if r.StartMs == 0 && out.StartedMs > 0 {
				r.StartMs = out.StartedMs
				r.StopMs = out.StartedMs + r.DurationMs
			}
		}
		return parsedFile{results: out.Results, props: out.TestRunProps}
	case base == allureEnvPropsFile:
		return parsedFile{props: ParseEnvironmentProperties(f.Content)}
	case base == allureExecutorFile:
		_, _, props := ParseExecutor(f.Content)
		return parsedFile{props: props}
	case IsAllure2Globals(base):
		// allure3 run-level globals (add-run-artifacts): the entries land
		// as run_artifacts rows inside the batch commit (executor.json's
		// journal discipline); malformed JSON quarantines like a bad result.
		globals, err := ParseRunGlobals(f.Content)
		if err != nil {
			return parsedFile{err: err}
		}
		return parsedFile{globals: globals}
	default:
		// Attachments and unknown files: raw storage only.
		return parsedFile{}
	}
}

// commitParams bundles the batch-transaction inputs.
type commitParams struct {
	org        string
	projectID  string
	projectNew bool
	// mintSpace is the resolved space stamped on the project INSERT when
	// projectNew ("" = ungrouped; add-push-space-default).
	mintSpace  string
	testRun    testRunRow
	testRunNew bool
	autoFinish bool
	batchID    string
	files      []FileInput
	parsed     []parsedFile // parallel to files
	// hashes is the per-file sha256 precomputed by the parse pool
	// (add-ingest-batching): pure over immutable bytes, so ONE compute
	// serves every busy restart of this batch. nil (direct callers)
	// falls back to an inline compute in commitBatch — same values.
	hashes []string // parallel to files
	now    int64
	// chain is the transform chain RESOLVED AND APPLIED by the caller
	// (fable B3-03): the chain runs before this transaction, so the
	// recorded chain (testruns.transform_chain) is exactly the chain
	// that executed — one resolved value threaded through busy restarts.
	chain []Transform
	// transformSkipped carries the chain's fail-open skips (the
	// upload_batches.transform_skipped flag); nil/empty = clean run.
	transformSkipped []string
	// source is the transport provenance (BatchRequest.Source) — the
	// quarantine events inside this commit name it (spec 02).
	source string
	// lease is BatchRequest.Lease: this batch carries the upload-lease
	// handshake (X-Testrun-Lease: 1) — the resolved run's lease opens
	// or refreshes in this transaction (openspec add-upload-lease).
	lease bool
	// executorProps is the WRAPPER executor context (BatchRequest.Executor):
	// stored on the testRun at arrival in ANY batch, first in the props
	// section so the file-derived upserts below see the claimed keys.
	executorProps []model.Property
}

// batchCommit carries the commit's outputs back to process: per-file
// outcomes, staged registry state (attachments), and quarantine events
// queued during the transaction — the standalone outbox write would wait on
// the single SQLite writer mid-transaction, so they emit after it ends.
type batchCommit struct {
	outcomes         []FileOutcome
	staged           []stagedFile
	results          []model.Result
	quarantineEvents []events.Event
	// containerRefs carries the fixture attachment refs a landed container
	// declared on ALREADY-LANDED results (the container-later order,
	// openspec add-allure2-container-ingest design §8): the attachment
	// pass links them and folds them into the run's cached ref index.
	containerRefs []containerRefJob
	// warnings collects non-fatal outcomes for the batch response (the
	// milestone auto-create cap's guard-rail text — the engine comment
	// promises 'ingest responses + run detail'; the response half rides
	// here, the run-detail half is the query lane's read).
	warnings []string
	// packKey names the pack this attempt PUT (openspec add-ingest-batch-
	// packs): the retry wrapper deletes it if the batch then fails for
	// good — its rows never committed. Empty when no pack was written.
	packKey string
}

// busyRetryAttempts / busyRetryPause bound the batch-seam retry on
// SQLite lock contention (locked-517): attempt 1 plus 3 restarts, each
// after an exponentially growing pause. With busy_timeout=30s absorbing
// transient contention, the retry only fires when another process held
// the write lock past the timeout (or, pre-_txlock upgrades, a stale
// snapshot) — bounded, because a permanently-held lock must surface, not
// spin. Package vars so tests can shrink the pauses.
var (
	busyRetryAttempts = 4
	busyRetryPause    = 100 * time.Millisecond
)

// commitBatchFault is a TEST SEAM (fable B3R2-06): when non-nil,
// commitBatch consults it before opening its transaction, and a
// busy-class error forces the commitBatchRetryBusy restart path
// end-to-end. Real contention can no longer reach it on demand — the
// write pool's BEGIN IMMEDIATE waits busy_timeout=30s, so a foreign
// holder is absorbed, not surfaced — which is why the pinned property
// (a busy restart never re-invokes a transform plugin; fable B3-03)
// needs an injected authentic *sqlite.Error (busy_retry_test.go's
// captureBusy517 harness). Never set outside tests.
var commitBatchFault func() error

// storeAttachmentsFault is a TEST SEAM (fix-b5-quick B5-04, mirrors
// commitBatchFault above): when non-nil, storeAttachments consults it
// before running, and a busy-class error forces the retryOnBusy wrap at
// the call site end-to-end. Real contention cannot reach the lane on
// demand (busy_timeout absorbs the transient window). Never set outside
// tests.
var storeAttachmentsFault func() error

// retryOnBusy runs fn, restarting it WHOLE while its error classifies
// as SQLite lock contention (db.IsSQLiteBusy), up to `attempts` calls
// with exponentially growing pauses between them. Non-contention
// errors pass through after the first call; a context cancellation
// during a backoff returns the pending error at once. Delegates to the
// shared db.RetryOnBusy (fix-b5-quick B5-04 opened the helper to the
// ops job registry too); the local spelling keeps the package-var
// (busyRetryAttempts/Pause) test seam.
func retryOnBusy[T any](ctx context.Context, attempts int, pause time.Duration, fn func() (T, error)) (T, error) {
	return db.RetryOnBusy(ctx, attempts, pause, fn)
}

// commitBatchRetryBusy runs commitBatch with bounded restarts on SQLite
// lock contention. The failed attempt's transaction rolled back whole;
// only the FINAL attempt's batchCommit escapes (quarantine events queued
// by a rolled-back attempt would double-emit — its raw blobs are
// content-addressed and idempotent, but the standalone events are not).
func (s *Service) commitBatchRetryBusy(ctx context.Context, p commitParams) (batchCommit, error) {
	landed := "" // the pack any attempt of this call PUT
	out, err := retryOnBusy(ctx, busyRetryAttempts, busyRetryPause, func() (batchCommit, error) {
		// Deferred audits (resurrections queue theirs inside the tx — the
		// single-connection write pool forbids recording in-tx): a rolled-
		// back attempt drops its queued entries (the actions never
		// happened), a committed one flushes them after the commit.
		s.auditMu.Lock()
		mark := len(s.auditQueue)
		s.auditMu.Unlock()
		out, err := s.commitBatch(ctx, p)
		if out.packKey != "" {
			// The pack landed (openspec add-ingest-batch-packs, design §4):
			// a busy restart overwrites the same key with the same bytes; a
			// failure for good deletes it below — the bytes never outlive
			// their rows by more than one best-effort Delete.
			landed = out.packKey
		}
		if err != nil {
			s.dropAuditsFrom(mark)
			if db.IsSQLiteBusy(err) {
				s.log.Warn("sqlite lock contention on batch commit — restarting the batch",
					"batchId", p.batchID, "testrunId", p.testRun.ID, "err", err.Error())
			}
			return out, err
		}
		s.flushAuditsFrom(ctx, mark)
		return out, err
	})
	if err != nil && landed != "" {
		s.discardPack(ctx, landed, err)
	}
	return out, err
}

//nolint:gocyclo // the pipeline order is normative; splitting hides it
func (s *Service) commitBatch(ctx context.Context, p commitParams) (batchCommit, error) {
	var out batchCommit
	if fault := commitBatchFault; fault != nil {
		if ferr := fault(); ferr != nil {
			return out, fmt.Errorf("begin: %w", ferr)
		}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return out, fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	q := func(sqlStr string) string { return s.db.Rebind(sqlStr) }
	// The batch's transform chain was resolved and applied by the
	// CALLER, before this transaction (fable B3-03): p.chain is both the
	// recorded chain (testruns.transform_chain) and the chain that
	// executed, whatever the plugins do mid-flight — the same value
	// survives every busy restart.
	chain := p.chain

	// Outbox ids are monotonic WITHIN this transaction (nonce+seq suffix,
	// ids.EventSequencer): several events minted in the same millisecond
	// would otherwise order 50/50 on their random suffixes, so consumers
	// replaying by id could not rely on emission order. The re-minting
	// lives here, at the outbox write path — the global id format is
	// unchanged and standalone events keep plain time-ordered ids.
	evSeq := ids.NewEventSequencer()
	emit := func(e events.Event) error {
		e.ID = evSeq.Next()
		return s.emit(ctx, tx, e)
	}

	// Entity first-sighting goes first: a lost race aborts BEFORE any raw
	// bytes are staged (no orphan storage writes for the loser).
	if p.projectNew {
		if _, err := tx.ExecContext(ctx, q(
			`INSERT INTO projects (id, org_id, slug, name, space_id, created_at) VALUES (?, ?, ?, ?, ?, ?)`),
			p.projectID, p.org, p.projectID, p.projectID, nullString(p.mintSpace), p.now); err != nil {
			if isUniqueViolation(err) {
				return out, fmt.Errorf("insert project: %w", errConcurrentCreate)
			}
			return out, fmt.Errorf("insert project: %w", err)
		}
		if err := emit(events.New(events.ProjectCreated, p.projectID, "",
			map[string]any{"project": p.projectID, "space": p.mintSpace})); err != nil {
			return out, err
		}
	}
	if p.testRunNew {
		if _, err := tx.ExecContext(ctx, q(`
			INSERT INTO testruns (id, org_id, project_id, external_ref, title, lifecycle,
				created_at, normalizer, transform_chain)
			VALUES (?, ?, ?, ?, ?, 'live', ?, '', ?)`),
			p.testRun.ID, p.org, p.projectID, nullString(p.testRun.ExternalRef), p.testRun.Title,
			p.now, chainJSON(chain)); err != nil {
			if isUniqueViolation(err) {
				return out, fmt.Errorf("insert testRun: %w", errConcurrentCreate)
			}
			return out, fmt.Errorf("insert testRun: %w", err)
		}
		if err := emit(events.New(events.TestRunStarted, p.projectID, p.testRun.ID,
			map[string]any{"externalRef": p.testRun.ExternalRef, "title": p.testRun.Title})); err != nil {
			return out, err
		}
	}

	// Serialize same-testRun writers BEFORE reading the run-file registry:
	// Postgres takes the testRun-row lock (SELECT … FOR UPDATE), SQLite has
	// the single serialized writer (spec 01). This is what makes the
	// version allocation below race-free by construction.
	seq, err := s.currentSeq(ctx, tx, p.testRun.ID)
	if err != nil {
		return out, err
	}

	// Upload lease stamp (openspec add-upload-lease), in this batch's
	// transaction. The law is asymmetetic by design:
	//   - a LEASE-CARRYING batch (X-Testrun-Lease: 1) opens or refreshes
	//     unconditionally while the run is live — the handshake's client
	//     owns the session, and a --resume re-run re-warms even a cold
	//     lease;
	//   - a headerless batch refreshes only a WARM lease (batch activity
	//     is uploader activity of a LIVE session). A COLD lease means the
	//     session died: a headerless batch is then a classic lane upload
	//     (implicit finish included) — it must not silently resurrect a
	//     dead session into a live-forever run; the timeout finisher owns
	//     that run's honest lapse.
	// Finished runs keep straggler semantics untouched in both branches.
	if p.lease {
		if _, err := tx.ExecContext(ctx, q(`
			UPDATE testruns SET lease_refreshed_at = ? WHERE id = ? AND lifecycle = 'live'`),
			p.now, p.testRun.ID); err != nil {
			return out, fmt.Errorf("lease stamp: %w", err)
		}
	} else {
		if _, err := tx.ExecContext(ctx, q(`
			UPDATE testruns SET lease_refreshed_at = ?
			 WHERE id = ? AND lifecycle = 'live' AND lease_refreshed_at >= ?`),
			p.now, p.testRun.ID, p.now-s.leaseGrace().Milliseconds()); err != nil {
			return out, fmt.Errorf("lease refresh: %w", err)
		}
	}

	// THE CONTAINERS (openspec add-allure2-container-ingest, design §8):
	// read inside the transaction, on the run's serialization point — the
	// fixture refs this batch's results declare through their containers
	// (the batch's own, and the rows that landed in an earlier batch), so
	// blobBases below takes a same-batch attachment a fixture references.
	containers, cerr := s.prepareBatchContainers(ctx, tx, q, p)
	if cerr != nil {
		return out, cerr
	}

	// --- 1. Registry comparison + RAW storage first, unchanged
	// (append-only), with the version allocated INSIDE this transaction:
	// concurrent identical uploads collapse to a noop, concurrent
	// changed-content uploads get sequential versions (never a silent
	// overwrite), and bytes always match the registry hash.
	//
	// BLOB-PLANE DEDUPE (fix-db-bloat-and-storage-view): an
	// attachment-class file (parseFile's default branch — the binary
	// payloads results reference) referenced by a result IN THIS BATCH
	// skips its raw copy: its bytes are content-addressed into the blob
	// plane by storeAttachmentBlob in this same commit flow, and the
	// registry row's storage_key points at the blob ({org}/blobs/{hash}
	// — served by /files, read back by attachmentFromRegistry, swept by
	// the BLOB plane's refcount, not by purgeRaw). One copy of the bytes,
	// one TTL — the owner-shape evidence showed every attachment landing
	// TWICE on the object plane (raw + blob) at ~474MiB extra. Files NOT
	// referenced this batch (late arrivals, orphans, context files, raw
	// inputs for re-parse) keep their raw copies exactly as before.
	//
	// REGISTRY-SKIP (add-storage-v3): such a file also skips its
	// upload_files ROW — the blob plane's refcount plus the attachments
	// table are the record (the owner-shape specimen showed ~43k
	// attachment rows per report ≈ 190MiB of DB that mirrored blob bytes
	// one-to-one). The classification is exactly the raw-dedupe
	// classification: parseFile's default branch AND a same-batch
	// declared ref — a file that parsed as ANYTHING structured (results,
	// props, globals) or failed to parse keeps its row, so re-parse,
	// quarantine and late-arrival flows all keep their registry anchor.
	// A noop over a LEGACY blob-keyed row (seeded by pre-v3 builds) is
	// blobPlane too: its row already exists and points at the blob, so
	// the re-upload mints no shadow noop row.
	blobBases := make(map[string]bool)
	for i := range p.parsed {
		for _, r := range p.parsed[i].results {
			for _, att := range r.Attachments {
				blobBases[path.Base(att.Source)] = true
			}
		}
	}
	// A same-batch attachment referenced ONLY by a fixture joins the set
	// (single copy, no registry row: design §7's consequence).
	containers.addBlobBases(blobBases)
	// PER-RUN CONTENT DEDUP (openspec fix-upload-dedup): identity is the
	// file's sha256, scoped to THIS testRun — the same report bytes
	// re-uploaded under different filenames (zip/dir prefixes, renamed
	// report roots, fresh client-side names) previously landed every file
	// as a NEW registry version and multiplied the run's results into
	// phantom retries (the owner shape: 2698 rows, 2698 distinct
	// filenames, one boilerplate message_key ×2626). The run's LANDED
	// hashes — every non-noop registry row — are loaded once per batch
	// (mapped to their anchor (version, key): a SAME-BATCH twin's anchor
	// row is inserted only at commit, after staging, so its anchor must
	// resolve from the SET, never the DB — optimize-read-paths TASK 0(d),
	// the review's (1, "") twin finding) and every stored version joins
	// the set as it stages, so an identical twin inside the SAME batch
	// dedupes too. A real retry re-runs the test: fresh
	// timing/status/message bytes → a different
	// hash → lands normally. Cross-RUN identical content is untouched
	// (the dir is the boundary — retry-parity law).
	landed, lerr := s.runLandedRefsTx(ctx, tx, p.testRun.ID)
	if lerr != nil {
		return out, lerr
	}
	out.staged = make([]stagedFile, len(p.files))
	// THE PACK (openspec add-ingest-batch-packs, design §4): every file the
	// loop decides to store BELOW the ceiling is a member of this batch's
	// ONE pack, keyed by the batch id (the same id on a busy restart: the
	// same key, the same bytes); at or above it, the file keeps its own
	// object under the earlier key laws. The decision is made HERE, where
	// the key is decided, so the landed set, the noop shadows and the
	// registry rows all carry the member's ref from the start. One member
	// per distinct hash: a twin of a staged member carries the same ref.
	batchPackKey := packKey(p.projectID, p.testRun.ID, p.batchID)
	var packMembers []packMemberInput
	inPack := map[string]bool{}
	asMember := func(i int, st *stagedFile) {
		st.key = packRef(batchPackKey, st.hash)
		st.packMember = true
		if !inPack[st.hash] {
			inPack[st.hash] = true
			packMembers = append(packMembers, packMemberInput{input: p.files[i], hash: st.hash, version: st.version, pos: i})
		}
	}
	// sha256 prepare (add-ingest-batching): the pool minted these before
	// the transaction; a direct caller without the precompute hashes
	// inline — one branch, identical values (the input is immutable).
	hashes := p.hashes
	if len(hashes) != len(p.files) {
		hashes = make([]string, len(p.files))
		for i := range p.files {
			sum := sha256.Sum256(p.files[i].Content)
			hashes[i] = hex.EncodeToString(sum[:])
		}
	}
	// RAW STAGE POOL (add-ingest-batching task 3): the staging loop's
	// registry decisions stay serial (the landed-set dedupe is order-law),
	// but the raw bytes' puts are deferred to the bounded prepare pool —
	// the store transaction's blob IO was the last serial fsync wall
	// (12.5k stage+fsync+rename round-trips at the 4000 shape).
	var rawStaged []rawStage
	for i := range p.files {
		f := p.files[i]
		st := stagedFile{input: f, hash: hashes[i]}
		prevVer, prevHash, prevKey, rerr := s.latestRegistryTx(ctx, tx, p.testRun.ID, f.Name)
		if rerr != nil {
			return out, fmt.Errorf("registry read: %w", rerr)
		}
		st.prevVersion, st.prevKey = prevVer, prevKey
		switch {
		case prevVer > 0 && prevHash == st.hash:
			st.version = 0 // idempotent no-op: counters unchanged (spec 02)
		case landed[st.hash].version > 0:
			// Content identity: these exact bytes already landed in this
			// testRun (another filename, or an older version of this one).
			// REVERTED CONTENT STAYS A NO-OP, by design: re-uploading a
			// file's OLD bytes after a replacement does not roll the
			// registry back — the NEWER version stays current (it is the
			// live landing) and the old bytes report deduped, because they
			// already landed once. Skipped honestly: noop outcome, the
			// landed record anchors the registry shadow row.
			st.version = 0
			st.deduped = true
			// The anchor rides the LANDED SET: a same-batch twin's anchor
			// row does not exist in the DB yet (registry rows insert at
			// commit, after staging) — the set carries the staged anchor's
			// exact (version, storage_key), the law the noop shadow must
			// mirror (optimize-read-paths TASK 0(d): the DB probe fell back
			// to (1, ""), breaking the anchor invariant and wedging GC on
			// store.Delete("")).
			st.prevVersion, st.prevKey = landed[st.hash].version, landed[st.hash].key
		case prevVer == 0:
			st.version = 1
			st.key = rawKey(p.projectID, p.testRun.ID, f.Name, 1)
		default:
			// Changed content: new immutable raw version (-v2, …), never
			// double-counted — superseded results are replaced at commit.
			st.version = prevVer + 1
			st.key = rawKey(p.projectID, p.testRun.ID, f.Name, st.version)
			st.replaced = true
		}
		if st.version > 0 {
			small := s.belowCeiling(int64(len(f.Content)))
			if blobBases[path.Base(f.Name)] && attachmentClassFile(p.parsed[i]) {
				st.blobPlane = true
				// NOOP ANCHOR, blob-plane half (add-storage-v3): the file has
				// no registry row to noop against, but the ATTACHMENTS plane
				// is the record — byte-identical re-sends of a file this run
				// already linked report noop exactly like registry-tracked
				// files (the idempotent re-upload contract every client and
				// importfmt test pins). Model the hit as a legacy blob-keyed
				// noop (prevKey = the anchor's own address: a blob key, or
				// the earlier pack's member ref) so every downstream path —
				// outcome, row skip, the late-arrival heal — treats it the
				// same way. Fresh first uploads probe and miss once.
				if linkedRef, flagged, lerr := s.attachmentsLinkedTx(ctx, tx, p.org, p.testRun.ID, st.hash); lerr != nil {
					return out, lerr
				} else if linkedRef != "" {
					st.version, st.prevVersion = 0, 1
					st.prevKey, st.key = linkedRef, linkedRef
					st.repair = flagged // linked but flagged: the pass re-lands the blob (design §6)
				} else if small {
					// A small attachment is a member of this batch's pack: no
					// blob object, no registry row — the attachments row
					// names the member (add-ingest-batch-packs, design §7).
					asMember(i, &st)
				} else {
					st.key = blobKey(p.org, st.hash)
				}
			} else if attachmentClassFile(p.parsed[i]) {
				// MIRROR-ROW GUARD (fix-chunk-resume-attachments): the file
				// arrives WITHOUT a same-batch declared ref — the resume
				// shape (a stale CLI re-POSTs a landed chunk's attachment
				// alone) — but its bytes are already linked in this run.
				// The attachments plane is the record here too: land as a
				// blob-plane noop (no raw copy, no upload_files mirror row —
				// exactly what the blob plane exists to avoid), keeping the
				// late-arrival heal reachable (version-0 + blobPlane flows
				// through the linker) for still-pending declared refs.
				// Fresh bytes, orphans and late arrivals ahead of their
				// results keep the raw path below. Parse classification
				// stays the discriminator: a file that parsed as results,
				// props or globals never takes this arm.
				if linkedRef, flagged, lerr := s.attachmentsLinkedTx(ctx, tx, p.org, p.testRun.ID, st.hash); lerr != nil {
					return out, lerr
				} else if linkedRef != "" {
					st.blobPlane = true
					st.version, st.prevVersion = 0, 1
					st.prevKey, st.key = linkedRef, linkedRef
					st.repair = flagged // linked but flagged: the pass re-lands the blob (design §6)
					// the review note: this arm is a NOOP for the registry —
					// a replaced flag set earlier would still drop old result
					// rows for a filename whose bytes never changed in the
					// registry (the guard keeps the old version). Clear it.
					st.replaced = false
				} else if small {
					// The orphan or late attachment below the ceiling is a raw
					// member with its registry row: when its result arrives,
					// the attachments row names the SAME member (one copy).
					asMember(i, &st)
				} else {
					rawStaged = append(rawStaged, rawStage{key: st.key, content: f.Content, pos: i})
				}
			} else if small {
				// A raw file below the ceiling: a member of the pack (its
				// registry row carries the ref; the frame carries the name
				// and version for the walk).
				asMember(i, &st)
			} else {
				// RAW STAGE POOL: a file at or above the ceiling keeps its
				// own object under the raw key law — the registry decisions
				// stay serial (the landed-set dedupe is order-law), the
				// bytes' IO is pool work beside the pack's.
				rawStaged = append(rawStaged, rawStage{key: st.key, content: f.Content, pos: i})
			}
			// Every staged version that KEEPS a registry row joins the
			// landed set with its anchor (version, key) — blob-plane stores
			// skip rows (the attachments anchor owns their re-send
			// semantics, not this map).
			if !st.blobPlane {
				landed[st.hash] = landedRef{version: st.version, key: st.key}
			}
		} else if IsBlobKey(st.prevKey) {
			st.blobPlane = true // noop over a legacy blob-keyed row
		}
		out.staged[i] = st
	}

	// The batch's bytes (openspec add-ingest-batch-packs, design §4): the
	// pack's frames and the above-ceiling files' puts land on the bounded
	// prepare pool together — rename-overwrite idempotent under busy
	// restarts, bytes-before-rows exactly as the inline puts were (the
	// crash window is unchanged; the transaction's hold is the pool's
	// wall, and ONE object replaces a batch's worth of puts). A failed
	// write fails the batch before any row; a pack that landed — and then
	// the transaction, or an above-ceiling sibling's PUT, fails for good —
	// is deleted by the retry wrapper before the batch answers (its rows
	// never commit either way); the sweep takes what a crash leaves.
	written, serr := s.writePack(ctx, s.st, batchPackKey, packMembers, rawStaged)
	if written != nil {
		out.packKey = written.key // named BEFORE the error is read: a landed pack is the wrapper's to delete
	}
	if serr != nil {
		return out, fmt.Errorf("store raw: %w", serr)
	}

	// Parse failures quarantine: the raw copy is already staged above
	// (append-only) — a member of the pack below the ceiling, its own
	// object at or above it — and that copy IS the quarantined bytes: no
	// second object is written under a quarantine prefix (add-ingest-
	// batch-packs, design §4); the event's key names the member (a
	// servable ref). A quarantined replacement keeps the prior version
	// indexed (hides nothing) and an identical re-upload of a quarantined
	// version reports noop — the deterministic parser would fail
	// identically. A content dedup (fix-upload-dedup) never re-parks
	// either: the bytes are byte-identical to the already-parked landing,
	// and the law is "no re-write, no new rows".
	for i := range p.parsed {
		if p.parsed[i].err == nil {
			continue
		}
		st := out.staged[i]
		if st.version == 0 && st.deduped {
			continue
		}
		if e := s.quarantineEvent(p.projectID, p.testRun.ID, st.input.Name, st.registryKey(), "parse error", p.source); e != nil {
			out.quarantineEvents = append(out.quarantineEvents, *e)
		}
	}

	// THE CONTAINERS' ROWS (openspec add-allure2-container-ingest, design
	// §8): the batch's new container versions replace the rows of their
	// identity and land one row per child — before the results insert, so
	// the probe below sees this transaction's final result rows and skips
	// the ones this batch inserts (they declared at insert).
	containerChildren, cerr := s.landContainersTx(ctx, tx, q, p, out.staged)
	if cerr != nil {
		return out, cerr
	}

	// Indexed result set: staged non-noop files that parsed cleanly.
	var testRunProps []model.Property
	var resultIDs []string
	occurrence := map[string]int{} // filename → result count (deterministic ids)
	for i := range out.staged {
		st := &out.staged[i]
		if st.version == 0 || p.parsed[i].err != nil {
			continue
		}
		for j := range p.parsed[i].results {
			r := p.parsed[i].results[j]
			// A fixture's attachment refs ARE the result's refs (design §7):
			// declared AFTER the result file's own, deduped by (name, source)
			// — on a COPY: p.parsed survives the busy restarts unaltered.
			if extra := containers.refsFor(r.Source); len(extra) > 0 {
				atts := make([]model.AttachmentInput, 0, len(r.Attachments)+len(extra))
				atts = append(atts, r.Attachments...)
				r.Attachments = append(atts, extra...)
			}
			src := r.Source
			occurrence[src]++
			out.results = append(out.results, r)
			resultIDs = append(resultIDs, resultIDFor(p.testRun.ID, src, occurrence[src], p.now))
		}
		testRunProps = append(testRunProps, p.parsed[i].props...)
	}
	if n := firstNormalizer(out.results); n != "" {
		if _, err := tx.ExecContext(ctx, q(
			`UPDATE testruns SET normalizer = ? WHERE id = ? AND normalizer = ''`),
			n, p.testRun.ID); err != nil {
			return out, fmt.Errorf("set normalizer: %w", err)
		}
	}

	// --- 2. Transform hooks: ALREADY APPLIED by the caller, before the
	// transaction (fable B3-03 — spec 02's order is observable, not
	// lock-holding). The pre-applied chain's fail-open skips land on the
	// batch row here (transform_skipped); a fail-closed abort never
	// reaches this point (the batch was rejected before staging).

	// --- 3. Batch + run-file registry rows: one row per upload attempt,
	// bound to this batch; the partial unique index keeps one stored row
	// per immutable version (racing writers land on the retry path).
	if _, err := tx.ExecContext(ctx, q(`
		INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at, completed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		p.batchID, p.org, p.projectID, p.testRun.ID, boolInt(!p.autoFinish),
		boolInt(len(p.transformSkipped) > 0), p.now, p.now); err != nil {
		return out, fmt.Errorf("insert batch: %w", err)
	}
	// The pack's index rows with the batch's row (the pack's id IS the
	// batch id): they commit with the batch's or not at all.
	if written != nil {
		if err := s.insertPackRowsTx(ctx, tx, p.org, p.projectID, p.testRun.ID, p.batchID, written, p.now); err != nil {
			return out, err
		}
	}
	out.outcomes = make([]FileOutcome, len(p.files))
	for i := range out.staged {
		st := out.staged[i]
		oc := FileOutcome{Filename: st.input.Name, Version: st.registryVersion(), Hash: st.hash}
		switch {
		case st.version == 0:
			oc.Status = OutcomeNoop
			if st.deduped {
				oc.Detail = "identical content already in this testRun (deduped)"
			} else if p.parsed[i].err != nil {
				oc.Detail = "identical re-upload of a quarantined version"
			}
		case p.parsed[i].err != nil:
			oc.Status = OutcomeQuarantined
			oc.Detail = "unparsable; quarantined"
		default:
			oc.Status = OutcomeStored
		}
		out.outcomes[i] = oc
		// REGISTRY-SKIP (add-storage-v3): a file whose bytes the blob
		// plane owns gets NO upload_files row — the blob refcount plus the
		// attachments/run_artifacts rows are the record, and the ~43k
		// per-report mirror rows were the DB's second-biggest table at the
		// owner shape. Every file that keeps a row (results, props,
		// globals, quarantine, orphans, late arrivals, legacy blob-keyed
		// STORED rows) still lands below unchanged; the outcome still
		// reports stored/noop per file — the response is not the registry.
		if st.blobPlane {
			continue
		}
		if _, err := tx.ExecContext(ctx, q(`
			INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version,
				content_hash, size, storage_key, status, detail, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
			ids.New(), p.org, p.batchID, p.testRun.ID, p.projectID, st.input.Name,
			st.registryVersion(), st.hash, len(st.input.Content),
			st.registryKey(), oc.Status, oc.Detail, p.now); err != nil {
			if isUniqueViolation(err) {
				// Another writer stored this version first: redo the batch —
				// the retry converges to a noop or the next version.
				return out, fmt.Errorf("insert upload_file: %w", errConcurrentCreate)
			}
			return out, fmt.Errorf("insert upload_file: %w", err)
		}
	}

	// TestRun properties. Two provenance lanes, one precedence law:
	// the WRAPPER executor context wins on its keys (it knows the real CI
	// context — stored FIRST, claiming its keys from source=file rows);
	// file-derived props (executor.json, environment.properties) fill the
	// rest. executor-source rows keep their FIRST value (ON CONFLICT DO
	// NOTHING — the wrapper context from run creation beats a later
	// executor.json); source=file rows UPDATE in place: environment.properties
	// re-uploads carry the testRun's current state (a CI retry reusing the
	// ref must not keep attempt 1's ci.exit_code forever). A file row is
	// never written for a key an executor row owns — whatever the arrival
	// order, executor context wins on its keys at every read surface.
	if err := upsertExecutorProps(ctx, tx, q, p.testRun.ID, p.executorProps, true); err != nil {
		return out, err
	}
	execOwned := map[string]bool{}
	if len(testRunProps) > 0 {
		rows, derr := tx.QueryContext(ctx, q(
			`SELECT key FROM testrun_properties WHERE testrun_id = ? AND source = 'executor'`),
			p.testRun.ID)
		if derr != nil {
			return out, fmt.Errorf("select executor-owned props: %w", derr)
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				return out, fmt.Errorf("scan executor-owned prop: %w", err)
			}
			execOwned[k] = true
		}
		if err := rows.Err(); err != nil {
			return out, fmt.Errorf("executor-owned props: %w", err)
		}
	}
	for _, prop := range testRunProps {
		if prop.Source == "file" && execOwned[prop.Key] {
			continue // executor context owns this key; file props fill the rest
		}
		conflict := `ON CONFLICT (testrun_id, key, source) DO NOTHING`
		if prop.Source == "file" {
			conflict = `ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value, num_value = excluded.num_value`
		}
		if _, err := tx.ExecContext(ctx, q(`
			INSERT INTO testrun_properties (org_id, testrun_id, key, value, source, num_value)
			VALUES (?, ?, ?, ?, ?, ?) `+conflict),
			p.org, p.testRun.ID, prop.Key, prop.Value, prop.Source, model.PropNumProjection(prop.Value)); err != nil {
			return out, fmt.Errorf("insert testrun_property %s: %w", prop.Key, err)
		}
	}

	// Analytics after property writes (add-analytics-foundations):
	// milestone derivation (idempotent; manual always wins — the engine
	// is law), property_keys first-seen, and derived-group maintenance —
	// same transaction, only when this batch wrote properties. A capped
	// auto-materialize is an OUTCOME: its warning rides the response.
	if len(p.executorProps) > 0 || len(testRunProps) > 0 {
		written := make([]model.Property, 0, len(p.executorProps)+len(testRunProps))
		written = append(written, p.executorProps...)
		written = append(written, testRunProps...)
		der, err := s.afterPropertyWritesTx(ctx, tx, p.org, p.projectID, p.testRun.ID, written, p.now)
		if err != nil {
			return out, err
		}
		if der.Action == db.MilestoneDeriveCapped {
			out.warnings = append(out.warnings, der.Warning)
		}
	}

	// Run-level artifacts (add-run-artifacts): the batch's *-globals.json
	// entries land as run_artifacts rows here — INSIDE the transaction, the
	// same journal anchoring as the props lane (a noop re-upload's rows
	// already rode its first commit; the registry compare gates above).
	// Attachment bytes resolve from same-batch files; the rest stay pending
	// for the post-commit pass (late/earlier-batch linking).
	if err := s.insertRunArtifactsTx(ctx, tx, q, p.org, p.projectID, p.testRun.ID,
		p.parsed, out.staged, p.now); err != nil {
		return out, err
	}

	// Replaced files: drop the superseded version's indexed rows (counters
	// recompute below — never double-counted). A replacement that FAILED to
	// parse keeps the prior version indexed (quarantine hides nothing).
	replacedCases := map[string]bool{} // case layer recomputes deletions too
	for i := range out.staged {
		if out.staged[i].replaced && p.parsed[i].err == nil {
			rows, derr := tx.QueryContext(ctx, q(
				`SELECT DISTINCT case_id FROM test_results WHERE testrun_id = ? AND filename = ?`),
				p.testRun.ID, out.staged[i].input.Name)
			if derr != nil {
				return out, fmt.Errorf("select superseded cases: %w", derr)
			}
			for rows.Next() {
				var cid string
				if err := rows.Scan(&cid); err != nil {
					_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the staged-file loop: a defer would stack one close per file until the function returns
					return out, fmt.Errorf("scan superseded case: %w", err)
				}
				replacedCases[cid] = true
			}
			_ = rows.Close()
			// A walk that fails midway fails the batch: a half-read set of
			// superseded cases would leave the case layer recomputing only
			// part of the deletions, silently.
			if err := rows.Err(); err != nil {
				return out, fmt.Errorf("superseded cases walk: %w", err)
			}
			if _, err := tx.ExecContext(ctx, q(
				`DELETE FROM test_results WHERE testrun_id = ? AND filename = ?`),
				p.testRun.ID, out.staged[i].input.Name); err != nil {
				return out, fmt.Errorf("delete superseded results: %w", err)
			}
		}
	}

	// --- 4. Results + cases + labels (retry chain: latest seq wins per case).
	// Within one batch, order each case's attempts by EXECUTION time
	// (start, stop — stable, so equal timestamps keep file order): seq is
	// assigned in this order and the retry chain + latest-verdict follow
	// it. Batch file order is arbitrary (upload order, not execution
	// order) — without this, a same-batch rerun whose filename sorts later
	// would steal "latest" from the newer attempt it supersedes.
	if len(out.results) > 1 {
		order := make([]int, len(out.results))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(x, y int) bool {
			ra, rb := &out.results[order[x]], &out.results[order[y]]
			if ra.StartMs != rb.StartMs {
				return ra.StartMs < rb.StartMs
			}
			return ra.StopMs < rb.StopMs
		})
		sortedResults := make([]model.Result, len(out.results))
		sortedIDs := make([]string, len(out.results))
		for i, j := range order {
			sortedResults[i] = out.results[j]
			sortedIDs[i] = resultIDs[j]
		}
		out.results, resultIDs = sortedResults, sortedIDs
	}
	// Phase 1 — resolve the batch's distinct cases (first-sight order =
	// the execution order above, so testcase.first_seen events keep their
	// deterministic emission order), THEN seed the retry-chain map in ONE
	// batched pass instead of probing per case inside the insert loop.
	// THE SEAM (fix-b5-tier3, profiled): the per-case probe this replaces
	// was 90.3% of the whole ingest CPU at the 50k shape — SQLite's planner
	// served `WHERE testrun_id=? AND case_id=? ORDER BY seq DESC LIMIT 1`
	// from ix_results_testrun (testrun_id, seq), which satisfies the ORDER
	// BY without a sort but walks the run's WHOLE index per lookup when the
	// case has no row yet (every NEW case at the distinct-case shape) —
	// O(run rows) per case, quadratic across chunks (8.7s chunk 1 → 79s
	// chunk 25 before this). The IN-probe lands on ix_results_case and is
	// O(log n) per case, ~4 statements per chunk whatever the run size.
	caseIDs := map[string]string{} // stable key → case id
	distinctCases := make([]string, 0, len(out.results))
	for i := range out.results {
		key, kind := out.results[i].StableKey()
		if _, ok := caseIDs[key]; ok {
			continue
		}
		caseID, err := s.ensureCase(ctx, tx, emit, p.projectID, p.testRun.ID, &out.results[i], key, kind, p.now)
		if err != nil {
			return out, err
		}
		caseIDs[key] = caseID
		distinctCases = append(distinctCases, caseID)
	}
	// Cross-batch retry chain: prevLatest is seeded from the DB — each
	// case's current latest result within THIS testRun — so per-result live
	// lanes retry correctly across requests (spec 01 retry semantics).
	// is_latest=1 IS that row by the visible-chain law (hide.go: a hidden
	// row loses the flag and the newest visible attempt takes it), so the
	// batched read and the old ORDER BY seq probe agree on every lawful
	// state — and never dangle retry_of into a hidden row.
	prevLatest, err := s.latestResultsForCasesTx(ctx, tx, p.testRun.ID, distinctCases)
	if err != nil {
		return out, err
	}
	labelNames := map[string]bool{}            // distinct label kinds in the batch
	labelDict := map[string]map[string]int64{} // kind → value → dictionary id (batch memo)
	msgDict := map[string]bool{}               // message hash → dictionary row seen (batch memo)
	trDict := map[string]bool{}                // trace hash → dictionary row seen (batch memo)
	for i := range out.results {
		r := &out.results[i]
		key, _ := r.StableKey()
		caseID := caseIDs[key]
		resultID := resultIDs[i]
		seq++
		dur := r.DurationMs
		if dur == 0 && r.StopMs >= r.StartMs && r.StartMs > 0 {
			dur = r.StopMs - r.StartMs
		}
		// rid is the deterministic integer join key: the result row, the
		// label pairs (storage v2) and the attachment refs all key on it.
		rid := model.InternalRid(resultID)
		// Message/trace dictionaries (add-message-search): content-
		// addressed — the id IS the sha256 of the text, so the resolve is
		// an idempotent INSERT ON CONFLICT with NO read-back (unlike
		// labelValueID's SELECT). The batch memo collapses the per-report
		// repeats (the specimen: 802 results over 145 distinct texts
		// attempt at most 145 inserts per dictionary); on SQLite the
		// dictionary insert keeps the FTS index in sync through 00044's
		// triggers — the writer never touches the FTS tables.
		msgID, merr := s.textDictID(ctx, tx, "messages", r.Message, msgDict)
		if merr != nil {
			return out, merr
		}
		trID, terr := s.textDictID(ctx, tx, "traces", r.Trace, trDict)
		if terr != nil {
			return out, terr
		}
		// Failure projection (add-analytics-foundations): message_key is
		// written ONCE here (frozen like every snapshot column — the triage
		// lane re-stamps defect_id only on explicit re-match); ai_verdict
		// rides the AI-verdict contract bound.
		// steps_json is the zstd side of storage v2: the codec is
		// magic-prefix transparent, so legacy plain-JSON rows read back
		// unchanged and detail fetches decode (internal/db content.go).
		// source_uuid is the result file's own uuid (openspec
		// add-allure2-container-ingest, design §4): a container's children
		// name it; '' for a file without one and every other format.
		if _, err := tx.ExecContext(ctx, q(`
			INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
				name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
				retry_of, is_latest, flaky, flaky_hint, history_id, test_case_id, stable_key,
				parameters_json, steps_json, links_json, attachments_json, normalizer,
				message_key, ai_verdict, message_id, trace_id, source_uuid, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`),
			rid, resultID, p.org, p.testRun.ID, p.projectID, caseID, r.Source, seq, string(r.Status),
			r.Name, r.FullName, r.Stage, r.Message, r.Trace, r.StartMs, r.StopMs, dur,
			prevLatest[caseID], boolInt(r.FlakyHint), r.HistoryID, r.TestCaseID, key,
			paramsJSON(r.Parameters), db.CompressContent([]byte(stepsJSON(r.Steps))), linksJSON(r.Links),
			attachmentsJSON(r.Attachments), r.Normalizer,
			model.ResultMessageKey(string(r.Status), r.Message), boundAIVerdict(r.AIVerdict), msgID, trID, r.SourceUUID, p.now); err != nil {
			return out, fmt.Errorf("insert result %s: %w", resultID, err)
		}
		if prev := prevLatest[caseID]; prev != "" {
			// The new result's retry_of already points at prev (INSERT above);
			// prev just loses its latest flag (spec 01 retry semantics).
			if _, err := tx.ExecContext(ctx, q(
				`UPDATE test_results SET is_latest = 0 WHERE id = ?`), prev); err != nil {
				return out, fmt.Errorf("clear latest: %w", err)
			}
		}
		prevLatest[caseID] = resultID
		// Defect match-on-insert stamp (add-defect-view-refactoring DATA
		// BUG B1): a failed/broken result whose pattern/fingerprint matches
		// an EXISTING defect is stamped + recorded as an occurrence IN THIS
		// TRANSACTION — same seam family as the message_key write above
		// (the stamp is part of the insert, not a consumer's later pass).
		// Attach tiers only; suggestion tiers stay the async consumer's.
		// The mute law: occurrences record regardless of case mutes (mutes
		// gate verdict + queue surfaces, never the defect's history).
		if m := s.defectMatcher(); m != nil && (r.Status == model.StatusFailed || r.Status == model.StatusBroken) {
			if err := m.MatchFailureTx(ctx, tx, DefectMatchInput{
				ProjectID: p.projectID, TestRunID: p.testRun.ID, ResultID: resultID, CaseID: caseID,
				Status: string(r.Status), Message: r.Message, Trace: r.Trace, StableKey: key,
				CreatedAt: p.now,
			}); err != nil {
				return out, fmt.Errorf("defect stamp %s: %w", resultID, err)
			}
		}
		// Labels through the storage-v2 dictionary: one dictionary row per
		// DISTINCT (project, kind, value) — the batch memo collapses the
		// per-report repeats (78k rows carry ~780 pairs at the owner
		// shape) — and int-keyed pairs idempotent on (result, label).
		for _, lb := range r.Labels {
			labelNames[lb.Name] = true
			id, lerr := s.labelValueID(ctx, tx, p.projectID, lb.Name, lb.Value, labelDict)
			if lerr != nil {
				return out, lerr
			}
			if _, err := tx.ExecContext(ctx, q(`
				INSERT INTO result_labels (result_rid, label_id) VALUES (?, ?)
				ON CONFLICT DO NOTHING`), rid, id); err != nil {
				return out, fmt.Errorf("insert label pair: %w", err)
			}
		}
		if err := emit(events.New(events.ResultIngested, p.projectID, p.testRun.ID,
			map[string]any{"resultId": resultID, "caseId": caseID,
				"status": string(r.Status), "name": r.Name,
				"normalizer": r.Normalizer})); err != nil {
			return out, err
		}
	}
	if _, err := tx.ExecContext(ctx, q(`UPDATE testruns SET result_seq = ? WHERE id = ?`),
		seq, p.testRun.ID); err != nil {
		return out, err
	}

	// THE CONTAINERS' CHILDREN (openspec add-allure2-container-ingest,
	// design §8, the container-later order): the batch's children resolve to
	// the run's EARLIER result rows — one chunked statement over the
	// children, served by ix_results_source_uuid (P9) — and each found row
	// declares the fixture refs of the containers naming it. The rows this
	// batch inserted above declared at insert and are skipped.
	inserted := make(map[string]bool, len(resultIDs))
	for _, id := range resultIDs {
		inserted[id] = true
	}
	out.containerRefs, cerr = s.declareOnLandedChildrenTx(ctx, tx, q, p.testRun.ID, containers.byChild, containerChildren, inserted)
	if cerr != nil {
		return out, cerr
	}

	// Label-kind registry discovery (add-project-properties): unseen
	// kinds become draft rows — same transaction, insert-only, never
	// fatal for kinds that do not shape-check.
	if err := s.discoverLabelKinds(ctx, tx, p.projectID, labelNames, p.now); err != nil {
		return out, err
	}

	// Case description + label sync (openspec add-case-descriptions-
	// versions): the LAST-result sync for every case this batch
	// touched — change-only writes (hash-guarded), the pin respected,
	// the strictly-newer guard against late old runs, and the batch's
	// per-result descriptions into the sparse side table. Same
	// transaction: the synced case never disagrees with its results.
	if err := s.syncCaseDescriptionsTx(ctx, tx, p.projectID, out.results, resultIDs,
		caseIDs, distinctCases, p.now); err != nil {
		return out, err
	}
	if err := s.storeResultDescriptionsTx(ctx, tx, p.org, p.testRun.ID, out.results, resultIDs,
		caseIDs, p.now); err != nil {
		return out, err
	}

	// Counters + verdict (de-duplicated; flaky = retries disagree) with
	// defect-aware fail knowledge. A LIVE run recomputes and stores
	// everything in this batch's transaction; for the implicit finish
	// below this write IS the finish snapshot — defect state at the
	// transition (add-run-verdict-known-fails snapshot law).
	//
	// SNAPSHOT LAW, straggler path: only CLOSED runs reject batches, so a
	// late batch can land on an already-FINISHED run. Its verdict and
	// known/new split are frozen at the finish transition — recomputing
	// them from CURRENT defect state would let a defect that resolved
	// between the finish and the late batch silently flip the stored
	// verdict (no re-finish event). The lifecycle is re-read INSIDE this
	// transaction (the run row is serialized here: currentSeq's FOR UPDATE
	// on Postgres, SQLite's single writer), so a concurrent finish is
	// honored; a frozen run refreshes only the plain counters
	// (RefreshCounters) — counts may grow, the verdict never rewrites.
	var counts model.Counts
	var lifecycle string
	var leaseAt sql.NullInt64
	if err := tx.QueryRowContext(ctx, q(`SELECT lifecycle, lease_refreshed_at FROM testruns WHERE id = ?`),
		p.testRun.ID).Scan(&lifecycle, &leaseAt); err != nil {
		return out, err
	}
	if lifecycle == string(model.LifecycleLive) {
		counts, err = RefreshVerdict(ctx, tx, q, p.projectID, p.testRun.ID)
	} else {
		counts, err = RefreshCounters(ctx, tx, q, p.testRun.ID)
	}
	if err != nil {
		return out, err
	}

	// Per-batch summary frame (add-chunked-uploads, B5-06's cheap half):
	// one batch.ingested event per committed batch carrying the counts —
	// with chunked uploads the commit cadence IS the progress signal.
	// Additive: per-result result.ingested events keep flowing (full
	// coalescing is B5-06's own pass), and consumers that predate the
	// type ignore it (the web store's default branch).
	if err := emit(events.New(events.BatchIngested, p.projectID, p.testRun.ID, map[string]any{
		"batch": p.batchID, "files": len(p.files), "results": len(out.results),
		"counters": counts, "live": lifecycle == string(model.LifecycleLive),
	})); err != nil {
		return out, err
	}

	// Warm-lease test (openspec add-upload-lease): the lease stamp above
	// runs in THIS transaction, so a lease-carrying batch always sees its
	// own warm lease; a batch without the handshake still refreshes an
	// open lease. Warm = refreshed within LeaseGrace (the heartbeat
	// timeout — one inactivity law): the uploader session is in flight.
	leaseWarm := leaseAt.Valid && p.now-leaseAt.Int64 < s.leaseGrace().Milliseconds()

	// Normative implicit batch finish (project-level uploads, unless ?live=1).
	// NEVER fires under a warm upload lease — the uploader finishes
	// explicitly (the lease handshake's close).
	if p.autoFinish && p.testRun.Lifecycle == string(model.LifecycleLive) && !leaseWarm {
		if _, err := tx.ExecContext(ctx, q(`
			UPDATE testruns SET lifecycle='finished', finish_reason=?, finished_at=? WHERE id=?`),
			events.ReasonImplicitBatch, p.now, p.testRun.ID); err != nil {
			return out, fmt.Errorf("implicit finish: %w", err)
		}
		// Quality gates (add-quality-gates): evaluated INSIDE the finish
		// transaction — the outcome is stored atomically with the snapshot
		// and rides the finished payload. No policy → nil gate, no block.
		gate, gerr := EvaluateGatesAtFinish(ctx, tx, q, p.projectID, p.testRun.ID,
			counts, p.now, emit)
		if gerr != nil {
			return out, gerr
		}
		if err := emit(events.New(events.TestRunFinished, p.projectID, p.testRun.ID,
			FinishEventPayload(events.ReasonImplicitBatch, counts, gate))); err != nil {
			return out, err
		}
	}

	// Case-layer maintenance (add-case-layer): recompute every case this
	// batch touched (ingested or superseded) inside the same transaction —
	// the identical function the rebuild replay and nightly reconcile use,
	// with case.status_changed events committed atomically (spec 01/03).
	// After an implicit finish this single call covers the finish hook too.
	affectedSet := make(map[string]bool, len(caseIDs)+len(replacedCases))
	for _, caseID := range caseIDs {
		affectedSet[caseID] = true
	}
	for cid := range replacedCases {
		affectedSet[cid] = true
	}
	affected := make([]string, 0, len(affectedSet))
	for caseID := range affectedSet {
		affected = append(affected, caseID)
	}
	if err := s.cases.Maintain(ctx, tx, p.projectID, p.testRun.ID, affected, p.now,
		testcase.ReasonIngest, emit); err != nil {
		return out, err
	}

	// Requirements reconciliation (add-requirements-traceability): per
	// affected case, align the source='code' case↔requirement links with
	// the case's LATEST result per the project's EFFECTIVE source list
	// (global base minus hidden + project adds) — same transaction, same
	// outbox sequencer, idempotent by diff (a re-ingest of unchanged
	// content writes nothing).
	reqXs, rerr := s.loadReqExtractors(ctx, tx, p.projectID)
	if rerr != nil {
		return out, rerr
	}
	if err := s.reconcileRequirements(ctx, tx, p.projectID, p.testRun.ID, affected, reqXs, p.now, emit); err != nil {
		return out, err
	}

	return out, tx.Commit()
}

// ensureCase resolves the stable-key chain to a test_cases row and reports
// whether the case was first seen now (spec 01). emit writes outbox rows
// through the caller's transaction sequencer (in-tx monotonic ids).
func (s *Service) ensureCase(ctx context.Context, tx *sql.Tx, emit func(events.Event) error,
	projectID, testRunID string, r *model.Result, key, kind string, now int64) (string, error) {
	var id string
	var hidden int
	err := tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, hidden FROM test_cases WHERE project_id = ? AND stable_key = ?`),
		projectID, key).Scan(&id, &hidden)
	if err == nil {
		// Resurrection (openspec add-deletion-hiding): a hidden case seen
		// again in a NEW ingest result auto-unhides — "added again if it is
		// still there in future". Audited with actor=system; runs/results
		// never resurrect (historical facts stay hidden until a human
		// unhides). Same transaction: the resurrected case and its result
		// commit together.
		if hidden == 1 {
			if rerr := s.ResurrectCase(ctx, tx, projectID, id, testRunID, now); rerr != nil {
				return "", rerr
			}
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("select case: %w", err)
	}
	id = caseIDFor(projectID, key)
	if _, err := tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name,
			first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		id, projectID, key, kind, r.FullName, r.Name, testRunID, now); err != nil {
		if isUniqueViolation(err) {
			// Concurrent first-sighting won the unique index (spec 01: retry).
			return "", fmt.Errorf("insert case: %w", errConcurrentCreate)
		}
		return "", fmt.Errorf("insert case: %w", err)
	}
	if err := emit(events.New(events.TestCaseFirstSeen, projectID, testRunID,
		map[string]any{"caseId": id, "stableKey": key, "keyKind": kind})); err != nil {
		return "", err
	}
	return id, nil
}

func (s *Service) currentSeq(ctx context.Context, tx *sql.Tx, testRunID string) (int64, error) {
	// FOR UPDATE on Postgres serializes concurrent batch transactions on the
	// same testRun row — the PG analogue of SQLite's single serialized writer
	// (spec 01). SQLite has no FOR UPDATE (its single writer already serializes).
	seqSQL := `SELECT result_seq FROM testruns WHERE id = ?`
	if s.db.Dialect == db.DialectPostgres {
		seqSQL += " FOR UPDATE"
	}
	var seq int64
	err := tx.QueryRowContext(ctx, s.db.Rebind(seqSQL), testRunID).Scan(&seq)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return seq, err
}

// recountTx derives the de-duplicated testRun counters: latest seq per
// case wins, flaky when a case's retries disagreed (or a parser flaky
// hint). The verdict itself is derived from these counters + defect
// knowledge in RefreshVerdict (add-run-verdict-known-fails).
// Hidden results are excluded (openspec add-deletion-hiding): a hidden
// attempt never happened — the previous attempt of its case becomes the
// latest, the exact semantics a re-ingest of the file without the result
// would have produced. The same exclusion serves RefreshVerdict,
// RefreshCounters and every rebuild replay, so the deterministic replay
// (re-ingest → re-apply flags) lands on identical counters.
func recountTx(ctx context.Context, rebind func(string) string, tx *sql.Tx, testRunID string) (model.Counts, int64, int64, error) {
	var counts model.Counts
	rows, err := tx.QueryContext(ctx, rebind(
		`SELECT id, case_id, status, flaky_hint, start_ms, stop_ms
		 FROM test_results WHERE testrun_id = ? AND hidden = 0 ORDER BY seq`), testRunID)
	if err != nil {
		return counts, 0, 0, err
	}
	defer rows.Close()
	type attempt struct {
		id     string
		status model.Status
		flaky  bool
	}
	byCase := map[string][]attempt{}
	var caseOrder []string
	started, ended := int64(0), int64(0)
	for rows.Next() {
		var id, caseID, status string
		var flakyHint int
		var startMs, stopMs int64
		if err := rows.Scan(&id, &caseID, &status, &flakyHint, &startMs, &stopMs); err != nil {
			return counts, 0, 0, err
		}
		if _, ok := byCase[caseID]; !ok {
			caseOrder = append(caseOrder, caseID)
		}
		byCase[caseID] = append(byCase[caseID], attempt{id: id, status: model.Status(status), flaky: flakyHint != 0})
		if startMs > 0 && (started == 0 || startMs < started) {
			started = startMs
		}
		if stopMs > ended {
			ended = stopMs
		}
	}
	if err := rows.Err(); err != nil {
		return counts, 0, 0, err
	}
	// The row-level flaky flag rides the SAME pass (add-review-hygiene
	// N3): cnt_flaky and the flagged rows are one contract — a case's
	// latest attempt carries flaky=1 exactly when the case counted as
	// flaky (retries disagreed, or a parser hint on the latest). Before
	// this the flag was a literal 0 at INSERT and never updated: runs
	// with cnt_flaky=1 showed no flagged row anywhere (list, tree, RSQL
	// flaky=true all blind). Clear-then-set keeps every replay
	// deterministic: hiding an attempt that made its case flaky re-derives
	// the flag away (hide.go rides recountTx).
	var flakyLatests []string
	for _, caseID := range caseOrder {
		attempts := byCase[caseID]
		latest := attempts[len(attempts)-1] // ORDER BY seq: last wins
		switch latest.status {
		case model.StatusPassed:
			counts.Passed++
		case model.StatusFailed:
			counts.Failed++
		case model.StatusBroken:
			counts.Broken++
		case model.StatusSkipped:
			counts.Skipped++
		case model.StatusUnknown:
			counts.Unknown++
		}
		counts.Total++
		seen := map[model.Status]bool{}
		for _, a := range attempts {
			seen[a.status] = true
		}
		if len(seen) > 1 || latest.flaky {
			counts.Flaky++
			flakyLatests = append(flakyLatests, latest.id)
		}
	}
	if _, err := tx.ExecContext(ctx, rebind(
		`UPDATE test_results SET flaky = 0 WHERE testrun_id = ? AND flaky = 1`), testRunID); err != nil {
		return counts, started, ended, err
	}
	for i := 0; i < len(flakyLatests); i += 200 {
		end := i + 200
		if end > len(flakyLatests) {
			end = len(flakyLatests)
		}
		chunk := flakyLatests[i:end]
		marks := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for j, id := range chunk {
			marks[j] = "?"
			args = append(args, id)
		}
		if _, err := tx.ExecContext(ctx, rebind(
			`UPDATE test_results SET flaky = 1 WHERE id IN (`+strings.Join(marks, ",")+`)`), args...); err != nil {
			return counts, started, ended, err
		}
	}
	return counts, started, ended, nil
}

// TestRunView renders a testRun for API responses (lifecycle + verdict, never
// a bare "status" — spec 01 vocabulary).
type TestRunView struct {
	ID           string       `json:"id"`
	ProjectID    string       `json:"projectId"`
	ExternalRef  string       `json:"externalRef,omitempty"`
	Title        string       `json:"title,omitempty"`
	Lifecycle    string       `json:"lifecycle"`
	Verdict      string       `json:"verdict"`
	FinishReason string       `json:"finishReason,omitempty"`
	Counts       model.Counts `json:"counters"`
	CreatedAt    int64        `json:"createdAt"`
	StartedAt    int64        `json:"startedAt,omitempty"`
	EndedAt      int64        `json:"endedAt,omitempty"`
	FinishedAt   int64        `json:"finishedAt,omitempty"`
	// Gate is the finish-time quality-gate outcome (add-quality-gates):
	// nil/omitted when the run finished with no policy.
	Gate *GateResult `json:"gate,omitempty"`
}

// loadTestRunView loads one testRun for display (the method name diverges
// from the TestRunView type on purpose — no type/method collision).
func (s *Service) loadTestRunView(ctx context.Context, id string) (*TestRunView, error) {
	var v TestRunView
	var ref, reason, verdict sql.NullString
	var started, ended, finished sql.NullInt64
	var gateOutcome, gateJSON string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id, project_id, external_ref, title, lifecycle, verdict, finish_reason,
			created_at, started_at, ended_at, finished_at,
			cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky,
			cnt_known_fails, cnt_new_fails, gate_outcome, gate_json
		FROM testruns WHERE id = ?`), id).
		Scan(&v.ID, &v.ProjectID, &ref, &v.Title, &v.Lifecycle, &verdict, &reason,
			&v.CreatedAt, &started, &ended, &finished,
			&v.Counts.Passed, &v.Counts.Failed, &v.Counts.Broken, &v.Counts.Skipped,
			&v.Counts.Unknown, &v.Counts.Total, &v.Counts.Flaky,
			&v.Counts.KnownFails, &v.Counts.NewFails, &gateOutcome, &gateJSON)
	if err != nil {
		return nil, err
	}
	v.ExternalRef, v.FinishReason = ref.String, reason.String
	v.StartedAt, v.EndedAt, v.FinishedAt = started.Int64, ended.Int64, finished.Int64
	// Presented verdict (failed | unstable | passed | no-results) from the
	// stored coarse verdict + fail counters — same mapping every read surface
	// uses (model.PresentedVerdict, add-run-verdict-known-fails;
	// no-results from fix-honest-verdicts).
	v.Verdict = model.PresentedVerdict(verdict.String, v.Counts.NewFails, v.Counts.KnownFails, v.Counts.Total)
	// Gate outcome (add-quality-gates): the stored snapshot; a downgraded
	// run carries the rewritten coarse verdict, so the presented verdict
	// above already reads failed — no re-derivation needed here.
	if gateOutcome != "" {
		if res := ParseGateResult(gateJSON); res != nil {
			v.Gate = res
		} else {
			v.Gate = &GateResult{Outcome: gateOutcome, Rules: []GateRule{}}
		}
	}
	return &v, nil
}

// attachmentsLinkedTx reports whether this testRun already carries a
// LIVE attachments row for the content hash — the blob-plane noop anchor
// for registry-skipped files (add-storage-v3): byte-identical re-sends
// of a linked attachment report noop like registry-tracked files do.
// Tombstoned refs do not count (their bytes may be GC'd; a re-send is a
// legitimate re-store). Read inside the batch transaction; the hash
// index answers in ~1 row probe.
func (s *Service) attachmentsLinkedTx(ctx context.Context, tx *sql.Tx, org, testRunID, hash string) (ref string, flagged bool, err error) {
	err = tx.QueryRowContext(ctx, s.db.Rebind(
		`SELECT ref FROM attachments WHERE testrun_id = ? AND hash = ? AND deleted_at IS NULL LIMIT 1`),
		testRunID, hash).Scan(&ref)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("attachment noop probe: %w", err)
	}
	// The linked bytes' ledger row may be flagged missing (their object is
	// gone): the re-send stays a blob-plane noop and the attachment pass
	// repairs the blob (fix-storage-trust-registered-blobs, design §6).
	// Read inside the same transaction; a hash with no row is not flagged.
	standing, ferr := blobledger.Registered(ctx, tx, s.db.Rebind, org, []string{hash})
	if ferr != nil {
		return "", false, fmt.Errorf("attachment noop probe (ledger): %w", ferr)
	}
	if row, ok := standing[hash]; ok && row.MissingAt > 0 {
		return ref, true, nil
	}
	// A live row that names a member of a FLAGGED PACK marks the hash too
	// (add-ingest-batch-packs, design §6): a packed read flags the pack,
	// never the ledger row, so the probe reads the pack's row through the
	// ref — the same repair, and the landing repoints the live rows.
	if storage.IsPackRef(ref) {
		m, ok, perr := blobstore.PackMemberByRef(ctx, tx, s.db.Rebind, ref)
		if perr != nil {
			return "", false, fmt.Errorf("attachment noop probe (pack): %w", perr)
		}
		if ok && m.Flagged() {
			return ref, true, nil
		}
	}
	return ref, false, nil
}

// latestRegistryTx returns the newest stored registry row for (testRun,
// filename), read inside the batch transaction behind the testRun-row lock
// (noop rows are shadows of the stored version and are skipped): version 0
// means no prior upload.
func (s *Service) latestRegistryTx(ctx context.Context, tx *sql.Tx, testRunID, filename string) (version int, hash, key string, err error) {
	err = tx.QueryRowContext(ctx, s.db.Rebind(`
		SELECT version, content_hash, storage_key FROM upload_files
		WHERE testrun_id = ? AND filename = ? AND status != 'noop'
		ORDER BY version DESC LIMIT 1`), testRunID, filename).
		Scan(&version, &hash, &key)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", "", nil
	}
	return version, hash, key, err
}

// landedRef is the registry anchor a landed content hash resolves to:
// the (version, storage_key) a content-dedupe noop's shadow row must
// carry (the noop-anchor invariant).
type landedRef struct {
	version int
	key     string
}

// runLandedRefsTx loads every content hash that LANDED in the testRun
// (fix-upload-dedup), mapped to its ANCHOR row — the registry row that
// landed those bytes. Any landed row serves (the bytes are identical by
// definition, so every candidate answers read-backs identically); the
// newest-wins rule (created_at DESC, version DESC LIMIT 1) is computed
// by walking ascending and letting later rows overwrite. ONE scan over
// the run's registry rows, inside the batch transaction behind the
// testRun-row lock — the same serialization that makes version
// allocation race-free makes the content-identity set authoritative.
// Noop shadow rows are excluded: a shadow never landed bytes, it only
// witnessed a landing. The map carries (version, key) — not just the
// hash — so a SAME-BATCH twin resolves its anchor from the set: its
// anchor's registry row is inserted only at commit, after staging, so a
// DB probe would miss it (optimize-read-paths TASK 0(d)).
func (s *Service) runLandedRefsTx(ctx context.Context, tx *sql.Tx, testRunID string) (map[string]landedRef, error) {
	// GROWTH-LAW RESHAPE (add-ingest-batching, growth-audit evidence): the
	// ORDER BY created_at, version forced a TEMP B-TREE sort of the run's
	// whole registry EVERY batch (72ms at the 10k shape); the newest-wins
	// argmax moves to Go — strictly-greater (created_at, version)
	// replaces, same-tuple twins keep the first (any landed row serves:
	// the bytes are identical by definition, the original walk's own
	// law — deterministic without the sort).
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		db.LandedRefsScan()), testRunID)
	if err != nil {
		return nil, fmt.Errorf("landed refs scan: %w", err)
	}
	defer rows.Close()
	landed := map[string]landedRef{}
	best := map[string][2]int64{} // hash → (created_at, version)
	for rows.Next() {
		var h, key string
		var v int
		var ca int64
		if err := rows.Scan(&h, &v, &key, &ca); err != nil {
			return nil, fmt.Errorf("scan landed ref: %w", err)
		}
		if b, ok := best[h]; !ok || ca > b[0] || (ca == b[0] && int64(v) > b[1]) {
			landed[h] = landedRef{version: v, key: key}
			best[h] = [2]int64{ca, int64(v)}
		}
	}
	return landed, rows.Err()
}

// latestResultForCase returns the current latest result id of a case within
// the testRun (DB, not just this batch) — the retry_of anchor for cross-batch
// retries on per-result live lanes (spec 01 retry semantics).
// latestResultsForCasesTx seeds the retry-chain map for a batch's cases
// in ONE pass per ≤500-case slice (fix-b5-tier3's slimmed seam): the
// per-case probe above was 90.3% of the ingest CPU at the 50k shape — the
// planner served it from ix_results_testrun and walked the run's whole
// index per NEW case (quadratic across chunks); the IN-probe lands on
// ix_results_case, O(log n) per case. Rows arrive ordered by seq so the
// map write lands on a case's max-seq latest deterministically even if a
// pathological state ever held two is_latest rows for one case. The
// 500-case slices keep the statement under every dialect's bind-param
// floor (999 on old SQLite builds) — the same discipline recountTx's
// flaky marking uses.
func (s *Service) latestResultsForCasesTx(ctx context.Context, tx *sql.Tx, testRunID string, caseIDs []string) (map[string]string, error) {
	latest := make(map[string]string, len(caseIDs))
	for i := 0; i < len(caseIDs); i += 500 {
		end := i + 500
		if end > len(caseIDs) {
			end = len(caseIDs)
		}
		slice := caseIDs[i:end]
		marks := make([]string, len(slice))
		args := make([]any, 0, len(slice)+1)
		args = append(args, testRunID)
		for j, id := range slice {
			marks[j] = "?"
			args = append(args, id)
		}
		// GROWTH-LAW PIN (add-ingest-batching, growth-audit evidence on the
		// audit DB): without stats (sqlite_stat1 absent — never ANALYZE'd)
		// the planner serves this off ix_results_testrun to satisfy the
		// ORDER BY and WALKS the run's index filtering the case set —
		// 34.6µs/row at the 10k shape vs 3.2µs at 600, 3× slower than the
		// case-led index. SHARED CODE (opus review fix 2): the builder
		// renders this statement for this caller AND the EXPLAIN-asserting
		// test — a pin dropped or a shape reshaped fails the suite, not the
		// next audit.
		rows, err := tx.QueryContext(ctx, s.db.Rebind(
			db.LatestResultsForCases(s.db.Dialect, strings.Join(marks, ","))), args...)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var caseID, id string
			if err := rows.Scan(&caseID, &id); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the case-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, err
			}
			latest[caseID] = id
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, err
		}
		_ = rows.Close()
	}
	return latest, nil
}

// attLink is a persisted attachment reference resolved to its result: the
// declared ref — its name and its source as the adapter wrote it — and
// the result it was declared on.
type attLink struct {
	resultID   string
	resultFile string
	name       string
	source     string // the ref's source as written (openspec fix-attachments-swapped, design R1)
	mime       string
}

// attRefKeyMax bounds the attachment_sources key's two strings together
// (openspec fix-attachments-swapped, design R1's second named limit):
// Postgres refuses a btree index row over 2704 bytes, and the key holds
// the ref's name AND its source where attachments holds the name alone. A
// ref whose name and source together exceed the bound writes no source
// row: its link lands as at the base, never a failed chunk. One rule for
// both writers on both engines, so SQLite never diverges from Postgres.
// Exported: the tus completion is the other writer.
const AttRefKeyMax = 2048

// AttRefKey is a declared attachment ref's identity: its name and its
// source as the adapter wrote it — the pair collectStepAttachments and
// declareRefsTx dedupe on, and the key attachment_sources is keyed by.
type AttRefKey struct {
	Name   string
	Source string
}

// LinkedRefs is a retirement set: the result id → the refs linked on it
// by one attachment pass (ingest.RetireAttachmentRefs takes the tus
// completion's set too).
type LinkedRefs map[string]map[AttRefKey]bool

// attRefKeyWritten reports whether a link's ref names a source row: it
// carries a source (the one-link form names no ref) within the bound.
func attRefKeyWritten(name, source string) bool {
	return source != "" && len(name)+len(source) <= AttRefKeyMax
}

// attResolveChunk bounds the filenames per resolution-map IN-probe and
// attCommitChunk the links per attachment chunk transaction
// (add-ingest-batching): both sit under every dialect's bind-param floor
// (999 on old SQLite builds — the latestResultsForCasesTx discipline),
// and the commit chunk keeps the single writer's hold bounded (the B5-07
// writer-occupancy metric) while collapsing the per-attachment
// BeginTx/Commit round-trips to O(chunks).
const (
	attResolveChunk = 500
	attCommitChunk  = 200
)

// attStage is one attachment link collected for the chunked commit:
// content resolved (same-batch staged bytes, an earlier batch's registry
// read-back, or a late file's bytes), the result id known (late links)
// or pending the batched resolution map (declared refs — resolveByID).
type attStage struct {
	content    []byte
	hash       string
	name, mime string
	// source is the ref's source as written — the identity its
	// attachment_sources row is keyed by (openspec fix-attachments-swapped,
	// design R1): pass 1's att.Source, the container job's in pass 1b and
	// attLink's in pass 2, never the arriving file's base name (not the
	// ref as written). The one-link form (storeAttachmentBlob) names no
	// ref: empty, and no row is written.
	source      string
	resultID    string
	resultFile  string
	resolveByID bool
	// ref is the link's address when the bytes live in a pack (a member's
	// ref: openspec add-ingest-batch-packs, design §7); "" when the blob
	// plane owns them — the door lands the object and the row names the
	// blob key, as before.
	ref string
}

// blobPrep is one DISTINCT blob's prepare result: the stored size the
// ledger's compressed_size takes (the ledger's own when the hash was
// registered, the written object's otherwise) and the ledger's verdict —
// existed true when the hash was registered (the event's dedup flag).
type blobPrep struct {
	storedSize int64
	existed    bool
}

// storeAttachments lands content-addressed blobs through the ledger-aware
// door (a registered hash issues no request; every other hash one write
// and no presence probe — fix-storage-trust-registered-blobs) and the
// attachment ref rows. Same-batch refs link directly; attachments that
// arrive apart from their result — in an earlier or a later batch — link by
// source name within the testRun scope (out-of-order tolerance, spec 02).
// The pass additionally collects every stored attachment for the metrics
// extraction hook (add-metric-history) — content plus declared mime with
// the +metrics marker preserved verbatim (its job is ingest-side).
//
// add-ingest-batching: the pass is a pipeline now — (1) collect every
// link in declaration order, (2) resolve result ids with ONE chunked
// IN-probe per 500 filenames (the per-file resultIDForFile round-trip —
// 36.25% flat of ingest CPU at the 4000 shape, pprof in the change's
// proposal — is dead), (3) gate the cached late links against LIVE
// result rows (one pk IN-probe per chunk — a link to a deleted row is
// dropped from the jobs and the cache, never a FOREIGN KEY 500; opus
// review fix 1), (4) land the DISTINCT blobs through the door (ONE
// registry probe for the pass's hashes; a registered hash issues no
// request, every other hash one write on the bounded prepare pool and
// no presence probe), (5) land rows + ledger increments +
// attachment.stored events in ONE transaction per 200 links (the
// per-blob BeginTx+Exec+Commit plus standalone emit — 42.7% cum —
// collapses to O(chunks)). Per-link semantics are byte-identical: the
// unique ref dedupes on (result_id, name, hash), the ledger increments
// only on NEW ref rows, and the event's dedup flag reports the
// ledger's verdict per hash (the first link's, then true).
//
// containerRefs (openspec add-allure2-container-ingest, design §7, §8)
// are the fixture refs a landed container declared on ALREADY-LANDED
// results in this batch: they link like a result's own declared refs
// (pass 1b) and fold into the run's cached ref index so a LATER batch's
// bytes find them (pass 2 reads that index).
func (s *Service) storeAttachments(ctx context.Context, org, projectID, testRunID string,
	staged []stagedFile, parsed []parsedFile, results []model.Result, containerRefs []containerRefJob) ([]mh.Attachment, error) {
	// TEST SEAM (fix-b5-quick B5-04, mirrors commitBatchFault): injects an
	// error before the pass runs so the busy-retry wrap at the call site
	// can be exercised end-to-end with an authentic *sqlite.Error — real
	// contention cannot reach this lane on demand (busy_timeout absorbs
	// the transient window). Never set outside tests.
	if fault := storeAttachmentsFault; fault != nil {
		if ferr := fault(); ferr != nil {
			return nil, fmt.Errorf("attachment lane: %w", ferr)
		}
	}
	now := nowMillis()
	// The containers' declarations reach the run's cached ref index first
	// (design §7): pass 2 below reads that index for the bytes of a later
	// batch, and a row the index already folded never folds again.
	s.foldAttRefLinks(testRunID, containerRefs)
	byBase := map[string]int{} // base name → staged index
	for i := range staged {
		byBase[path.Base(staged[i].input.Name)] = i
	}
	var metricAtts []mh.Attachment
	collected := func(resultFile, source, name, mime string, content []byte) {
		if s.metricx == nil {
			return
		}
		metricAtts = append(metricAtts, mh.Attachment{
			ResultFile: resultFile, Name: name, Source: source, Mime: mime, Content: content})
	}

	var jobs []attStage
	linked := LinkedRefs{} // result id → the linked refs, by name and source (the retirement set)

	// Pass 1 — results carrying attachment refs: same-batch bytes, or a
	// file that landed in an EARLIER batch (registry lookup by source
	// name). The result id is DEFERRED to the resolution map below; a
	// declared source whose bytes are nowhere yet is skipped (it may
	// arrive in a later batch).
	for ri := range results {
		r := &results[ri]
		for _, att := range r.Attachments {
			base := path.Base(att.Source)
			var content []byte
			var hash, ref string
			if i, ok := byBase[base]; ok {
				// Same-batch bytes: a member of this batch's pack names its
				// ref (no blob object — one copy, the attachments row is
				// the record); anything else is the blob plane's.
				content, hash, ref = staged[i].input.Content, staged[i].hash, staged[i].memberRef()
			} else if c, h, rf, ok := s.attachmentFromRegistry(ctx, testRunID, att.Source); ok {
				// An earlier batch's registry row: its own shape — a pack
				// member's ref, or a key the blob plane (a legacy blob-keyed
				// row) or the raw plane answers.
				content, hash, ref = c, h, rf
				if !storage.IsPackRef(ref) {
					ref = ""
				}
			} else {
				continue // may arrive in a later batch
			}
			jobs = append(jobs, attStage{content: content, hash: hash, ref: ref,
				name: att.Name, mime: att.Type, source: att.Source, resultFile: r.Source, resolveByID: true})
			collected(r.Source, att.Source, att.Name, att.Type, content)
		}
	}

	// Pass 1b — the containers' children (openspec add-allure2-container-
	// ingest, design §7, §8): a fixture ref declared by a landed container
	// on an ALREADY-LANDED result links like a result's own declared ref:
	// same-batch bytes, else an earlier batch's registry bytes, else it
	// stays declared for a later batch. The result id is KNOWN (the probe
	// answered it inside the transaction), so the job rides the late-link
	// liveness gate below, never the resolution map.
	for _, job := range containerRefs {
		base := path.Base(job.att.Source)
		var content []byte
		var hash, ref string
		if i, ok := byBase[base]; ok {
			content, hash, ref = staged[i].input.Content, staged[i].hash, staged[i].memberRef()
		} else if c, h, rf, ok := s.attachmentFromRegistry(ctx, testRunID, job.att.Source); ok {
			content, hash, ref = c, h, rf
			if !storage.IsPackRef(ref) {
				ref = ""
			}
		} else {
			continue // may arrive in a later batch: the declared ref and the index carry it
		}
		jobs = append(jobs, attStage{content: content, hash: hash, ref: ref,
			name: job.att.Name, mime: job.att.Type, source: job.att.Source, resultID: job.resultID, resultFile: job.resultFile})
		collected(job.resultFile, job.att.Source, job.att.Name, job.att.Type, content)
	}

	// Pass 2 — attachment files arriving AFTER their result: link by
	// source name within the testRun scope (raw-only files with no parsed
	// results; a container is skipped as a context file is — it is never
	// attachment material and never triggers the run's ref index: openspec
	// add-allure2-container-ingest, design §2). The reference index is the run's CACHED one, built lazily
	// and INCREMENTALLY (only results landed since the last batch — the
	// growth law); its links already know their result id, and each carries
	// its ref's source as written (openspec fix-attachments-swapped, R1). A
	// replacement anywhere in this batch invalidates the run's cache first:
	// replaced rows died under fresh seqs and dead links must not survive.
	anyReplaced := false
	for i := range staged {
		if staged[i].replaced {
			anyReplaced = true
			break
		}
	}
	var refIndex *attRefIndex
	for i := range staged {
		st := &staged[i]
		base := path.Base(st.input.Name)
		if len(parsed[i].results) > 0 || parsed[i].err != nil || parsed[i].container != nil ||
			(st.version == 0 && !st.blobPlane && !st.deduped) || IsAllure2Context(base) {
			continue
		}
		// NOTE: a version-0 no-op over a BLOB-KEYED registry row (the
		// legacy raw-dedupe shape) flows through: the dedupe skipped its
		// raw copy, so the blob store is the retryable half — an earlier
		// transient failure heals here. Fresh blob-plane files (no row,
		// add-storage-v3) flow through too: version > 0, same reasoning.
		// A DEDUPED file flows through as a stored one does (openspec
		// fix-attachments-swapped, design R7): the run's content dedupe
		// kept one copy of the bytes — the anchor's member where
		// memberRef names one, else the blob plane — it did not make the
		// file absent, and its declared refs still link under their own
		// sources. Skipping it here took the chip from a step whose file
		// had arrived; its name has no stored registry row, so pass 1
		// could not find it later either.
		if refIndex == nil {
			refIndex = s.refIndexFor(ctx, testRunID, anyReplaced)
		}
		for _, link := range refIndex.linksFor(base) {
			jobs = append(jobs, attStage{content: st.input.Content, hash: st.hash, ref: st.memberRef(),
				name: link.name, mime: link.mime, source: link.source, resultID: link.resultID, resultFile: link.resultFile})
			collected(link.resultFile, base, link.name, link.mime, st.input.Content)
		}
	}

	// The resolution map (task 1): ONE filename-IN probe per chunk — the
	// precedent is the attRefIndex/runLanded single-scan law, and
	// ix_results_filename serves every name at O(log n). A declared
	// source with NO result row still fails the batch: the blob plane is
	// the ONLY copy for this file (the per-file probe's law, verbatim).
	var pending []string
	seenFile := map[string]bool{}
	for i := range jobs {
		if jobs[i].resolveByID && !seenFile[jobs[i].resultFile] {
			seenFile[jobs[i].resultFile] = true
			pending = append(pending, jobs[i].resultFile)
		}
	}
	if len(pending) > 0 {
		resolved, rerr := s.resultIDsForFiles(ctx, testRunID, pending)
		if rerr != nil {
			return nil, fmt.Errorf("attachment result link: %w", rerr)
		}
		for i := range jobs {
			if !jobs[i].resolveByID {
				continue
			}
			id, ok := resolved[jobs[i].resultFile]
			if !ok {
				return nil, fmt.Errorf("attachment result link %s: %w", jobs[i].resultFile, sql.ErrNoRows)
			}
			jobs[i].resultID = id
		}
	}

	// LATE-LINK LIVENESS (opus review fix 1): the cached index's links
	// can point at result rows that died AFTER the cache folded them —
	// a replacement deletes rows with no invalidation a later batch can
	// see (a replacement-only batch never touches the index), and ops'
	// quota purge deletes results from OUTSIDE ingest entirely
	// (quota.go — no ingest cache to reach). An unguarded dead link
	// fails the chunk's INSERT on the attachments FOREIGN KEY: a 500 on
	// every retry until restart (the review's four-batch repro). ONE pk
	// IN-probe per chunk of distinct late-link ids, at the moment of
	// use: dead links drop from the jobs AND from the run's cached
	// index — every deletion path covered, no invalidation folklore.
	// Pass-1 (resolveByID) links are EXEMPT: the resolution map just
	// answered them from live rows, and their fail-batch law is the
	// blob-plane durability contract, byte-identical to the retired
	// probe's.
	var lateIDs []string
	seenLate := map[string]bool{}
	for i := range jobs {
		if jobs[i].resolveByID || seenLate[jobs[i].resultID] {
			continue
		}
		seenLate[jobs[i].resultID] = true
		lateIDs = append(lateIDs, jobs[i].resultID)
	}
	if len(lateIDs) > 0 {
		alive, aerr := s.aliveResultIDs(ctx, lateIDs)
		if aerr != nil {
			return nil, fmt.Errorf("late-link liveness: %w", aerr)
		}
		dead := map[string]bool{}
		for _, id := range lateIDs {
			if !alive[id] {
				dead[id] = true
			}
		}
		if len(dead) > 0 {
			keep := jobs[:0]
			for i := range jobs {
				if !jobs[i].resolveByID && dead[jobs[i].resultID] {
					continue
				}
				keep = append(keep, jobs[i])
			}
			jobs = keep
			s.dropDeadAttRefLinks(testRunID, dead)
		}
	}

	// The ledger-aware landing (fix-storage-trust-registered-blobs,
	// design §2): the pass's DISTINCT hashes go through the door — ONE
	// registry probe for the set; a registered hash issues no request
	// (its stored size is the ledger's own), every other hash lands ONE
	// write on the bounded prepare pool (the pool overlaps the fs stage's
	// fsync WAITS — the wall is off-CPU, the review's profile finding:
	// ~59s of the 84s pass; zstd runs where content is compressible) and
	// no presence probe. DB writes stay on the single serialized writer
	// (locked-517): the landings run after the pool. The first error in
	// DECLARATION order fails the pass — the sequential store's law, not
	// whichever worker lost the race. Duplicate links (the -dupfrac
	// shapes) share one verdict.
	items := make([]blobstore.Item, 0, len(jobs))
	inPass := map[string]bool{} // the distinct hashes the door is asked for
	for i := range jobs {
		h := jobs[i].hash
		if jobs[i].ref != "" {
			continue // a packed member: the bytes are in the pack; no object, no request
		}
		if !inPass[h] {
			inPass[h] = true
			items = append(items, blobstore.Item{Hash: h, Size: int64(len(jobs[i].content)), Content: jobs[i].content})
		}
	}
	// REPAIR JOBS (design §6): a lone re-send of linked-but-flagged bytes
	// keeps its blob-plane noop (no raw copy, no registry row) and its
	// bytes go through the door — the row is flagged, so not registered:
	// the door writes them and the landing clears the flag. No referrer
	// row, no event. The staged bytes are still in memory for the pass.
	for i := range staged {
		if !staged[i].repair || inPass[staged[i].hash] {
			continue
		}
		inPass[staged[i].hash] = true
		items = append(items, blobstore.Item{Hash: staged[i].hash, Size: int64(len(staged[i].input.Content)), Content: staged[i].input.Content})
	}
	verdicts, derr := s.door.LandBatch(ctx, org, items, blobstore.BatchOptions{Workers: ingestPrepareWorkers()})
	if derr != nil {
		return nil, derr
	}
	prep := make(map[string]blobPrep, len(verdicts))
	for h, v := range verdicts {
		prep[h] = blobPrep{storedSize: v.StoredSize, existed: v.Registered}
	}

	// The chunk transactions (task 2): rows + ledger + events, ONE tx per
	// attCommitChunk links. seenHash carries the per-hash first-sighting
	// verdict ACROSS chunks in declaration order — the dedup flag the
	// sequential per-blob puts would have reported, link for link.
	seenHash := map[string]bool{}
	evSeq := ids.NewEventSequencer()
	for start := 0; start < len(jobs); start += attCommitChunk {
		end := start + attCommitChunk
		if end > len(jobs) {
			end = len(jobs)
		}
		chunk := jobs[start:end]
		if err := s.commitAttachmentChunk(ctx, org, projectID, testRunID,
			chunk, prep, seenHash, evSeq, now); err != nil {
			return nil, err
		}
		for i := range chunk {
			recordLinkedRef(linked, chunk[i].resultID, chunk[i].name, chunk[i].source)
		}
	}

	// Storage v2 (add-storage-v2): attachments_json is the LINKING STATE —
	// refs that now have an attachments row are retired from the JSON in
	// one bounded pass (best-effort: the one-time migration backfill
	// converges whatever a crash here leaves behind, and a stale ref can
	// only produce a deduped no-op re-link). A ref is retired by its name
	// AND its source (openspec fix-attachments-swapped, design R6): the
	// first file of a name to land retires its own ref alone, and a
	// same-named ref whose file has not landed stays declared.
	s.retireLinkedAttachmentRefs(ctx, testRunID, linked)
	// The retirement REWROTE attachments_json: prune the same (result,
	// name, source) pairs from the run's cached index so a later batch's late
	// attachment does not re-link (and re-emit) an already-retired ref —
	// the full rescan this cache replaced never saw retired refs. If the
	// retirement itself failed (best-effort law), the pruned cache is the
	// CONSERVATIVE answer: the leftover declared ref is inert and the
	// storage backfill converges it.
	s.pruneAttRefIndex(testRunID, linked)
	return metricAtts, nil
}

// recordLinkedRef folds one linked ref — its name AND its source, the
// pair a ref is declared by — into the retirement set (openspec
// fix-attachments-swapped, design R6).
func recordLinkedRef(linked LinkedRefs, resultID, name, source string) {
	if linked[resultID] == nil {
		linked[resultID] = map[AttRefKey]bool{}
	}
	linked[resultID][AttRefKey{Name: name, Source: source}] = true
}

// RetireAttachmentRefs strips the given declared refs (result → the refs,
// by name and source) from the owning results' attachments_json — the
// same bounded chunk pass the batch lane runs post-link, exported for the
// tus completion consumer (add-storage-v3: tus-uploaded attachments retire
// their declared-ref JSON exactly like ingest-side links; behavior parity
// pinned by tests). Idempotent (absent refs are a no-op) and best-effort
// by the same law as the ingest pass: a leftover declared ref is inert.
func (s *Service) RetireAttachmentRefs(ctx context.Context, testRunID string, linked LinkedRefs) {
	s.retireLinkedAttachmentRefs(ctx, testRunID, linked)
}

// retireLinkedAttachmentRefs strips this batch's LINKED declared refs
// from the owning results' attachments_json (chunks of bounded IN-lists,
// one transaction per chunk — the rewrite stays WAL-friendly). Failure
// is non-fatal by design: the linking itself already committed, and a
// leftover declared ref is inert (a later duplicate link dedupes to a
// no-op on (result_id, name, hash)).
func (s *Service) retireLinkedAttachmentRefs(ctx context.Context, testRunID string, linked LinkedRefs) {
	if len(linked) == 0 {
		return
	}
	ids := make([]string, 0, len(linked))
	for id := range linked {
		ids = append(ids, id)
	}
	sort.Strings(ids) // deterministic write order
	for start := 0; start < len(ids); start += 100 {
		end := start + 100
		if end > len(ids) {
			end = len(ids)
		}
		chunk := ids[start:end]
		ph := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for i, id := range chunk {
			ph[i] = "?"
			args = append(args, id)
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT id, attachments_json FROM test_results WHERE id IN (`+strings.Join(ph, ",")+`)`), args...)
		if err != nil {
			slog.Warn("ingest: attachment-ref retirement read failed (left for the storage backfill)", "err", err.Error())
			return
		}
		type upd struct {
			id string
			js string
		}
		var updates []upd
		for rows.Next() {
			var id, refs string
			if err := rows.Scan(&id, &refs); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the chunk loop: a defer would stack one close per chunk until the function returns
				slog.Warn("ingest: attachment-ref retirement scan failed (left for the storage backfill)", "err", err.Error())
				return
			}
			if next, changed := retireRefs(refs, linked[id]); changed {
				updates = append(updates, upd{id: id, js: next})
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			slog.Warn("ingest: attachment-ref retirement walk failed (left for the storage backfill)", "err", err.Error())
			return
		}
		_ = rows.Close()
		if len(updates) == 0 {
			continue
		}
		tx, terr := s.db.Write.BeginTx(ctx, nil)
		if terr != nil {
			slog.Warn("ingest: attachment-ref retirement tx failed (left for the storage backfill)", "err", terr.Error())
			return
		}
		ok := true
		for _, u := range updates {
			if _, err := tx.ExecContext(ctx, s.db.Rebind(
				`UPDATE test_results SET attachments_json = ? WHERE id = ?`), u.js, u.id); err != nil {
				slog.Warn("ingest: attachment-ref retirement update failed (left for the storage backfill)", "err", err.Error())
				ok = false
				break
			}
		}
		if !ok {
			_ = tx.Rollback() // undoes a failed statement; its error adds nothing to the failure logged
			return
		}
		if err := tx.Commit(); err != nil {
			slog.Warn("ingest: attachment-ref retirement commit failed (left for the storage backfill)", "err", err.Error())
			return
		}
	}
}

// retireRefs drops the linked refs — matched on name AND source — from one
// result's declared-refs JSON: a same-named ref under another source stays.
func retireRefs(refsJSON string, linked map[AttRefKey]bool) (string, bool) {
	if refsJSON == "" || refsJSON == "[]" || len(linked) == 0 {
		return refsJSON, false
	}
	var raw []struct {
		Name   string `json:"name"`
		Source string `json:"source"`
		Type   string `json:"type"`
	}
	if json.Unmarshal([]byte(refsJSON), &raw) != nil || len(raw) == 0 {
		return refsJSON, false
	}
	keep := raw[:0]
	retired := 0
	for _, r := range raw {
		if linked[AttRefKey{Name: r.Name, Source: r.Source}] {
			retired++
			continue
		}
		keep = append(keep, r)
	}
	if retired == 0 {
		return refsJSON, false
	}
	if len(keep) == 0 {
		return "[]", true
	}
	b, err := json.Marshal(keep)
	if err != nil {
		return refsJSON, false
	}
	return string(b), true
}

// storeAttachmentBlob lands the content-addressed blob through the
// ledger-aware door (a registered hash issues no request), links it to
// the result (naming no ref: no attachment_sources row is written), and emits
// attachment.stored for new blobs and dedup hits alike. The ref row and
// the blobs-ledger increment land in ONE transaction (add-storage-quotas):
// refcount tracks live refs exactly — the increment fires only when a NEW
// ref row was inserted (the (result_id, name, hash) unique ref dedupes;
// a conflict means no new ref, no increment).
//
// add-ingest-batching: this is the ONE-LINK form of the batched commit —
// storeAttachments lands its chunk transactions over the same helper, so
// single-link and batched writes share one law (rows + ledger + event in
// one tx, the ledger gated on a NEW ref row). The event id is sequenced
// (monotonic within its own transaction) instead of standalone-minted —
// consumers replay ids opaquely; ordering within the tx is preserved.
func (s *Service) storeAttachmentBlob(ctx context.Context, org, projectID, testRunID string,
	content []byte, hash, name, declaredMime, resultID, resultFile string, now int64) error {
	orgID := org // the resolved request org (slice 2: never the literal default)
	v, err := s.door.Land(ctx, orgID, hash, int64(len(content)), bytes.NewReader(content), nil)
	if err != nil {
		return err
	}
	lk := attStage{content: content, hash: hash, name: name, mime: declaredMime,
		resultID: resultID, resultFile: resultFile}
	return s.commitAttachmentChunk(ctx, orgID, projectID, testRunID,
		[]attStage{lk}, map[string]blobPrep{hash: {storedSize: v.StoredSize, existed: v.Registered}},
		map[string]bool{}, ids.NewEventSequencer(), now)
}

// commitAttachmentChunk lands up to attCommitChunk links in ONE write
// transaction: attachment ref rows (ON CONFLICT (result_id, name, hash)
// DO NOTHING — the unique-ref dedupe), the blobs-ledger increments for
// NEW ref rows only (RowsAffected — refcount tracks live refs exactly,
// the add-storage-quotas law), and the attachment.stored events with
// sequenced ids (monotonic within the transaction — the commitBatch
// outbox law). The event's dedup flag is the ledger's verdict:
// prep[hash].existed (the hash was registered) for the hash's first link
// of the pass, true afterwards — a re-send of registered content reports
// a dedup, link for link. Callers own seenHash ACROSS chunks so the
// verdict stays declaration-ordered over the whole pass.
func (s *Service) commitAttachmentChunk(ctx context.Context, orgID, projectID, testRunID string,
	links []attStage, prep map[string]blobPrep, seenHash map[string]bool,
	evSeq *ids.EventSequencer, now int64) error {
	tx, terr := s.db.Write.BeginTx(ctx, nil)
	if terr != nil {
		return fmt.Errorf("attachments tx: %w", terr)
	}
	q := func(sqlStr string) string { return s.db.Rebind(sqlStr) }
	for i := range links {
		lk := &links[i]
		p := prep[lk.hash]
		mime := effectiveMime(lk.content, lk.mime)
		// The link's address: a member's ref where the bytes live in a pack
		// (openspec add-ingest-batch-packs, design §7), the blob key
		// otherwise. A packed reference issues no storage request here —
		// the bytes are in the pack — and its ledger row is the packed
		// sibling of Ref: created as 'pack', never changing a blob row.
		ref, packed := lk.ref, lk.ref != ""
		if !packed {
			ref = blobKey(orgID, lk.hash)
		}
		registered := false
		if packed && !seenHash[lk.hash] {
			// The event's dedup flag for a packed member is the ledger's
			// verdict too: whether the hash already had a row in the org —
			// read before this link's own upsert, inside the transaction.
			var err error
			if registered, err = ledgerHasRowTx(ctx, tx, q, orgID, lk.hash); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("attachment ledger probe %s: %w", lk.name, err)
			}
		}
		res, ierr := tx.ExecContext(ctx, q(`
			INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (result_id, name, hash) DO NOTHING`),
			model.InternalRid(lk.resultID, lk.name, lk.hash), ids.New(), orgID, projectID, testRunID, lk.resultID, lk.name, mime,
			len(lk.content), lk.hash, ref, now)
		if ierr == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				// size = uncompressed bytes (usage truth); compressed_size =
				// stored bytes where the storage layer reports them. The ledger
				// is keyed (org_id, hash) — cross-org dedupe FORBIDDEN (rule 7b:
				// a shared hash across tenants is an existence oracle).
				// blobledger.Ref is the ONE upsert seam (fable B3-04); a
				// packed reference takes its sibling RefPacked.
				if packed {
					ierr = blobledger.RefPacked(ctx, tx, q, orgID, lk.hash, int64(len(lk.content)), 0, now)
				} else {
					ierr = blobledger.Ref(ctx, tx, q, orgID, lk.hash, int64(len(lk.content)), p.storedSize, now)
				}
			}
		}
		if ierr != nil {
			_ = tx.Rollback()
			return fmt.Errorf("attachment rows %s: %w", lk.name, ierr)
		}
		// A REF KEEPS ITS FILE (openspec fix-attachments-swapped, design
		// R1, R4): the ref's source row is upserted in the link's own
		// transaction, also when the attachments insert above was a no-op
		// (the bytes already stood under this name: two refs of one content
		// share the row and keep one source each). A ref linked again moves
		// to the bytes of its latest link; a repeat leaves stored_at alone.
		// A ref without a source, or one past AttRefKeyMax, writes no row.
		if attRefKeyWritten(lk.name, lk.source) {
			if _, ierr = tx.ExecContext(ctx, q(`
				INSERT INTO attachment_sources (org_id, testrun_id, result_id, name, source, hash, stored_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (result_id, name, source) DO UPDATE SET hash = excluded.hash, stored_at = excluded.stored_at
				WHERE attachment_sources.hash <> excluded.hash`),
				orgID, testRunID, lk.resultID, lk.name, lk.source, lk.hash, now); ierr != nil {
				_ = tx.Rollback()
				return fmt.Errorf("attachment source %s: %w", lk.name, ierr)
			}
		}
		dedup := registered || p.existed || seenHash[lk.hash]
		seenHash[lk.hash] = true
		e := events.New(events.AttachmentStored, projectID, testRunID,
			map[string]any{"name": lk.name, "hash": lk.hash,
				"ref": ref, "dedup": dedup, "resultFile": lk.resultFile})
		e.ID = evSeq.Next()
		if ierr := s.emit(ctx, tx, e); ierr != nil {
			_ = tx.Rollback()
			return fmt.Errorf("attachment event %s: %w", lk.name, ierr)
		}
	}
	if cerr := tx.Commit(); cerr != nil {
		return fmt.Errorf("attachment commit: %w", cerr)
	}
	return nil
}

// ledgerHasRowTx reports whether the org already carries a ledger row for
// the hash — whatever its stored_as (a packed member's first link reads it
// for the event's dedup flag, the verdict a blob write would report).
func ledgerHasRowTx(ctx context.Context, tx *sql.Tx, q func(string) string, org, hash string) (bool, error) {
	var one int
	err := tx.QueryRowContext(ctx, q(`SELECT 1 FROM blobs WHERE org_id = ? AND hash = ?`), org, hash).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// resultIDsForFiles resolves the LATEST result row per source filename in
// ONE chunked IN-probe (add-ingest-batching task 1): up to
// attResolveChunk filenames per statement on ix_results_filename —
// the batched form of the per-file probe it RETIRED. add-ingest-batching
// review: the per-file shape `WHERE testrun_id=? AND filename=? ORDER BY
// seq DESC LIMIT 1` planned onto ix_results_testrun(testrun_id, seq)
// (chosen to serve the ORDER BY without a sort) and WALKED the run's
// rows newest-first, fetching each table row to filter filename —
// 1-6ms at the 4000 shape vs ~25µs through ix_results_filename
// (~240×, EXPLAIN verified; sqlite_stat1 absent — never ANALYZE'd).
// The method is DELETED, not fixed: the shape must not survive for any
// caller. The max-seq row wins per name — the ORDER BY seq DESC LIMIT 1
// law the retired probe served.
func (s *Service) resultIDsForFiles(ctx context.Context, testRunID string, filenames []string) (map[string]string, error) {
	out := make(map[string]string, len(filenames))
	for start := 0; start < len(filenames); start += attResolveChunk {
		end := start + attResolveChunk
		if end > len(filenames) {
			end = len(filenames)
		}
		chunk := filenames[start:end]
		ph := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)+1)
		args = append(args, testRunID)
		for i, f := range chunk {
			ph[i] = "?"
			args = append(args, f)
		}
		// SHARED CODE (opus review fix 2): the builder renders this
		// statement for the pass AND the EXPLAIN test.
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			db.ResultIDsForFiles(strings.Join(ph, ","))), args...)
		if err != nil {
			return nil, fmt.Errorf("result id map: %w", err)
		}
		type mark struct {
			id  string
			seq int64
		}
		best := map[string]mark{}
		for rows.Next() {
			var fn, id string
			var seq int64
			if err := rows.Scan(&fn, &id, &seq); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the filename-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, fmt.Errorf("result id map scan: %w", err)
			}
			if b, ok := best[fn]; !ok || seq > b.seq {
				best[fn] = mark{id: id, seq: seq}
			}
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("result id map walk: %w", err)
		}
		_ = rows.Close()
		for fn, b := range best {
			out[fn] = b.id
		}
	}
	return out, nil
}

// attRefIndex groups the testRun's declared attachment refs by source
// base name — ONE scan of the run's results per batch. The previous
// per-attachment scan was O(attachments × results) with a JSON
// unmarshal per row per attachment: a 16k-result import (the offline
// report's target scale, add-offline-report's measured fixture) spent
// most of its wall clock re-reading identical rows; the server's
// remote-import lane hit the same wall on big sources.
type attRefIndex struct {
	byBase map[string][]attLink
}

func (x *attRefIndex) linksFor(base string) []attLink { return x.byBase[base] }

// snapshot deep-copies the index for a caller that reads it OUTSIDE the
// cache mutex (storeAttachments' pass-2 linksFor loop): a CONCURRENT
// batch on the same run may fold increments or prune retired links into
// the shared internal index at any moment — the race the server battery
// caught (TestConcurrentIdenticalUploadsIdempotent). The copy is one per
// batch, O(live links) — noise next to the incremental probe it rides.
func (x *attRefIndex) snapshot() *attRefIndex {
	cp := &attRefIndex{byBase: make(map[string][]attLink, len(x.byBase))}
	for base, links := range x.byBase {
		ls := make([]attLink, len(links))
		copy(ls, links)
		cp.byBase[base] = ls
	}
	return cp
}

// attRefCache memoizes per-run declared-attachment indexes across the
// run's batches (add-ingest-batching's growth law, opus review: the
// per-batch full scan is O(batches × run) — quadratic at the 10k shape).
// Zero-value usable (lazy map under the mutex).
type attRefCache struct {
	mu    sync.Mutex
	byRun map[string]*attRefRunState
}

// attRefRunState is one run's cached index plus its high-water mark: the
// max test_results.seq folded in. Bounded: a cache past
// attRefCacheMaxRuns drops everything — upload sessions are few, and a
// dropped run pays exactly one full scan on its next need.
type attRefRunState struct {
	index     *attRefIndex
	highWater int64
}

const attRefCacheMaxRuns = 16

// refIndexFor returns the run's declared-attachment index as an
// immutable SNAPSHOT for the caller (the shared internal index mutates
// under the mutex — concurrent batches on the same run fold and prune
// it; the snapshot law above), folding in ONLY the results landed since
// the last call (`seq > highWater` — ix_results_testrun's exact shape:
// ONE incremental probe per batch, amortized O(run) across the whole
// upload instead of O(batches × run)). totalInvalidate drops the run's
// cached state first: a replaced file DELETED rows and re-landed them
// under fresh seqs — the cache must not serve links to dead result rows.
// Reads are best-effort like the scan it replaces (a probe failure
// returns the cache as-is; the late-link pass tolerates an index that
// lags a just-failed read).
func (s *Service) refIndexFor(ctx context.Context, testRunID string, totalInvalidate bool) *attRefIndex {
	s.attRefs.mu.Lock()
	defer s.attRefs.mu.Unlock()
	if s.attRefs.byRun == nil {
		s.attRefs.byRun = map[string]*attRefRunState{}
	}
	st := s.attRefs.byRun[testRunID]
	if st == nil || totalInvalidate {
		if st == nil && len(s.attRefs.byRun) >= attRefCacheMaxRuns {
			s.attRefs.byRun = map[string]*attRefRunState{}
		}
		st = &attRefRunState{index: &attRefIndex{byBase: map[string][]attLink{}}}
		s.attRefs.byRun[testRunID] = st
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
		db.RefIndexIncrement()), testRunID, st.highWater)
	if err != nil {
		return st.index.snapshot()
	}
	defer rows.Close()
	maxSeq := st.highWater
	for rows.Next() {
		var id, filename, refs string
		var seq int64
		if err := rows.Scan(&id, &filename, &refs, &seq); err != nil {
			return st.index.snapshot()
		}
		if seq > maxSeq {
			maxSeq = seq
		}
		var atts []model.AttachmentInput
		if json.Unmarshal([]byte(refs), &atts) != nil {
			continue
		}
		for _, a := range atts {
			base := path.Base(a.Source)
			st.index.byBase[base] = append(st.index.byBase[base], attLink{
				resultID: id, resultFile: filename, name: a.Name, source: a.Source, mime: a.Type})
		}
	}
	// A walk that fails midway takes the Scan error's posture: the high
	// water stays where it was, so the next probe re-reads the failed
	// range instead of skipping what the walk never reached.
	if err := rows.Err(); err != nil {
		return st.index.snapshot()
	}
	st.highWater = maxSeq
	return st.index.snapshot()
}

// pruneAttRefIndex drops the retired (result, name, source) links from the
// run's cached index — the mirror of retireLinkedAttachmentRefs' JSON
// rewrite, keeping the cache exact for later batches (a retired ref must
// not re-link and re-emit; a same-named ref under another source stays,
// openspec fix-attachments-swapped, design R6). No-op when the run is
// uncached.
func (s *Service) pruneAttRefIndex(testRunID string, linked LinkedRefs) {
	if len(linked) == 0 {
		return
	}
	s.attRefs.mu.Lock()
	defer s.attRefs.mu.Unlock()
	st := s.attRefs.byRun[testRunID]
	if st == nil {
		return
	}
	for base, links := range st.index.byBase {
		kept := links[:0]
		for _, lk := range links {
			if linked[lk.resultID][AttRefKey{Name: lk.name, Source: lk.source}] {
				continue
			}
			kept = append(kept, lk)
		}
		st.index.byBase[base] = kept
	}
}

// dropDeadAttRefLinks removes every cached link whose result row died —
// the liveness sweep's cache half (opus review fix 1): a dead link must
// not survive to a later batch. No-op when the run is uncached.
func (s *Service) dropDeadAttRefLinks(testRunID string, dead map[string]bool) {
	if len(dead) == 0 {
		return
	}
	s.attRefs.mu.Lock()
	defer s.attRefs.mu.Unlock()
	st := s.attRefs.byRun[testRunID]
	if st == nil {
		return
	}
	for base, links := range st.index.byBase {
		kept := links[:0]
		for _, lk := range links {
			if dead[lk.resultID] {
				continue
			}
			kept = append(kept, lk)
		}
		st.index.byBase[base] = kept
	}
}

// aliveResultIDs answers which of ids still have a live test_results
// row — ONE primary-key IN-probe per chunk of ids (attResolveChunk
// bound), the moment-of-use liveness gate for cached late links (opus
// review fix 1). Covers EVERY deletion path — replacements inside
// ingest and the ops quota purge alike — without cache invalidation.
func (s *Service) aliveResultIDs(ctx context.Context, ids []string) (map[string]bool, error) {
	alive := map[string]bool{}
	for start := 0; start < len(ids); start += attResolveChunk {
		end := start + attResolveChunk
		if end > len(ids) {
			end = len(ids)
		}
		chunk := ids[start:end]
		ph := make([]string, len(chunk))
		args := make([]any, 0, len(chunk))
		for i, id := range chunk {
			ph[i] = "?"
			args = append(args, id)
		}
		rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(
			`SELECT id FROM test_results WHERE id IN (`+strings.Join(ph, ",")+`)`), args...)
		if err != nil {
			return nil, fmt.Errorf("liveness probe: %w", err)
		}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close() //nolint:sqlclosecheck // R-LR-1: closed inside the id-chunk loop: a defer would stack one close per chunk until the function returns
				return nil, fmt.Errorf("liveness scan: %w", err)
			}
			alive[id] = true
		}
		if err := rows.Err(); err != nil {
			_ = rows.Close()
			return nil, fmt.Errorf("liveness walk: %w", err)
		}
		_ = rows.Close()
	}
	return alive, nil
}

// attachmentFromRegistry reads back a previously uploaded file's bytes by
// name within the testRun (the attachment arrived before its result) and
// answers the row's address with them: a blob key or a legacy raw key, or
// a pack member's ref (openspec add-ingest-batch-packs, design §5) — the
// link that follows names the SAME bytes, whatever plane they are on. The
// read itself goes through the one dispatch seam (blobstore.OpenRef): a
// stored key through Get as before, a pack ref through the index and one
// ranged read.
//
// A name with no stored row answers from its newest noop shadow (openspec
// fix-attachments-swapped, design R7): the run's content dedupe skipped
// the file — its bytes landed under another name — and left the shadow
// carrying the hash and the anchor's key; a file skipped as known content
// still links. The newest by created_at: a noop row carries its ANCHOR's
// version, never an order. The read spells status = 'noop', so
// ix_upload_files_noop serves it (its plan is pinned in internal/db). A
// name with a stored row answers as before.
func (s *Service) attachmentFromRegistry(ctx context.Context, testRunID, source string) (content []byte, hash, ref string, ok bool) {
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT content_hash, storage_key FROM upload_files
		WHERE testrun_id = ? AND filename = ? AND status != 'noop'
		ORDER BY version DESC LIMIT 1`), testRunID, source).Scan(&hash, &ref)
	if errors.Is(err, sql.ErrNoRows) {
		err = s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
			SELECT content_hash, storage_key FROM upload_files
			WHERE testrun_id = ? AND filename = ? AND status = 'noop'
			ORDER BY created_at DESC LIMIT 1`), testRunID, source).Scan(&hash, &ref)
	}
	if err != nil {
		return nil, "", "", false
	}
	rc, err := blobstore.OpenRef(ctx, s.st, s.db, ref)
	if err != nil {
		return nil, "", "", false
	}
	defer rc.Close()
	content, err = io.ReadAll(rc)
	if err != nil {
		return nil, "", "", false
	}
	return content, hash, ref, true
}

// emitStandalone writes an event outside the batch transaction (attachments,
// alarms, quarantine during processing).
func (s *Service) emitStandalone(ctx context.Context, e events.Event) {
	payload, err := jsonMarshal(e.Payload)
	if err != nil {
		return
	}
	_, _ = s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, ?, ?, ?, ?)`),
		e.ID, e.ProjectID, e.Type, e.ProjectID, e.TestRunID, e.Actor, payload, e.CreatedAt)
}

// alarmDiskFull records the disk-pressure event (spec 02/03: ingest pauses
// with an alarm event rather than silently filling the disk).
func (s *Service) alarmDiskFull(ctx context.Context, usage DiskUsage) {
	s.emitStandalone(ctx, events.New(events.StorageDiskAlarm, "", "",
		map[string]any{"usedRatio": usage.UsedRatio,
			"usedBytes": usage.UsedBytes, "totalBytes": usage.Total}))
}

// quarantineEvent is the ingest.quarantine event for a rejected file whose
// bytes are ALREADY staged (openspec add-ingest-batch-packs, design §4):
// the raw copy is the quarantined bytes — a member of the batch's pack
// below the ceiling, its own object at or above it — and no second object
// is written under a quarantine prefix. The event's quarantineKey is that
// copy's address: a member's ref (a servable path) or a raw key. Called
// from inside the batch transaction: the standalone outbox write would
// wait on the single SQLite writer mid-transaction, so emission is
// deferred to the caller.
func (s *Service) quarantineEvent(projectID, testRunID, name, key, reason, source string) *events.Event {
	payload := map[string]any{"filename": name, "reason": reason, "quarantineKey": key}
	if source != "" {
		payload["source"] = source
	}
	e := events.New(events.IngestQuarantine, projectID, testRunID, payload)
	return &e
}

// quarantineBatch rejects and quarantines every file of a batch a CLOSED
// testRun refused (spec 01 failure table), and records the batch + its
// registry rows so GET /api/v1/uploads/{id} explains what happened. ONE
// transaction, the commitBatch order (add-ingest-batch-packs, design §4):
// the batch id is minted first, every file's address is decided behind
// the run's lock (a file below the ceiling is a member of the batch's ONE
// pack; one at or above it keeps its own object under the raw key law at
// its next version slot — quarantine rows never collide with, and never
// hide, prior stored versions), the bytes land BEFORE any row (the pack's
// frames beside the above-ceiling puts on the prepare pool), then the
// batch row, the pack's rows and the registry rows commit together or not
// at all; a failure for good deletes the pack. The events are returned
// for the caller to emit standalone after the transaction ends. A retry
// against a closed run is a new pack (bounded by the ladder: accepted).
func (s *Service) quarantineBatch(ctx context.Context, org, projectID, testRunID string,
	files []FileInput, reason, source string, now int64) (batchID string, outcomes []FileOutcome, events []events.Event) {
	batchID = ids.New()
	outcomes = make([]FileOutcome, len(files))
	for i, f := range files {
		sum := sha256.Sum256(f.Content)
		outcomes[i] = FileOutcome{Filename: f.Name, Status: OutcomeQuarantined, Hash: hex.EncodeToString(sum[:]), Detail: reason}
	}
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return batchID, outcomes, nil
	}
	defer func() { _ = tx.Rollback() }()
	q := func(sqlStr string) string { return s.db.Rebind(sqlStr) }
	// Serialize against concurrent writers/batches (testRun-row lock on PG).
	if _, err := s.currentSeq(ctx, tx, testRunID); err != nil {
		return batchID, outcomes, nil
	}
	keys := make([]string, len(files))
	versions := make([]int, len(files))
	var members []packMemberInput
	inPack := map[string]bool{}
	var above []rawStage
	for i, f := range files {
		sum := sha256.Sum256(f.Content)
		hash := hex.EncodeToString(sum[:])
		prevVer, _, _, rerr := s.latestRegistryTx(ctx, tx, testRunID, f.Name)
		if rerr != nil {
			return batchID, outcomes, nil
		}
		versions[i] = prevVer + 1
		if s.belowCeiling(int64(len(f.Content))) {
			keys[i] = packRef(packKey(projectID, testRunID, batchID), hash)
			if !inPack[hash] {
				inPack[hash] = true
				members = append(members, packMemberInput{input: f, hash: hash, version: versions[i], pos: i})
			}
			continue
		}
		keys[i] = rawKey(projectID, testRunID, f.Name, versions[i])
		above = append(above, rawStage{key: keys[i], content: f.Content, pos: i})
	}
	written, werr := s.writePack(ctx, s.st, packKey(projectID, testRunID, batchID), members, above)
	if werr != nil {
		if written != nil {
			// The pack landed and a sibling's PUT failed (the code review's
			// D1): its rows never commit — the same discard the row failures
			// below run.
			s.discardPack(ctx, written.key, werr)
		}
		return batchID, outcomes, nil
	}
	if _, err := tx.ExecContext(ctx, q(`
		INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at, completed_at)
		VALUES (?, ?, ?, ?, 0, 0, ?, ?)`), batchID, org, projectID, testRunID, now, now); err != nil {
		if written != nil {
			s.discardPack(ctx, written.key, err)
		}
		return batchID, outcomes, nil
	}
	if written != nil {
		if err := s.insertPackRowsTx(ctx, tx, org, projectID, testRunID, batchID, written, now); err != nil {
			s.discardPack(ctx, written.key, err)
			return batchID, outcomes, nil
		}
	}
	for i, f := range files {
		if _, err := tx.ExecContext(ctx, q(`
			INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version,
				content_hash, size, storage_key, status, detail, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'quarantined', ?, ?)`),
			ids.New(), org, batchID, testRunID, projectID, f.Name, versions[i],
			outcomes[i].Hash, len(f.Content), keys[i], reason, now); err != nil {
			if written != nil {
				s.discardPack(ctx, written.key, err)
			}
			return batchID, outcomes, nil
		}
		events = append(events, *s.quarantineEvent(projectID, testRunID, f.Name, keys[i], reason, source))
	}
	if err := tx.Commit(); err != nil {
		if written != nil {
			s.discardPack(ctx, written.key, err)
		}
		return batchID, outcomes, nil
	}
	return batchID, outcomes, events
}

// BatchView is the status payload for GET /api/v1/uploads/{id}.
type BatchView struct {
	ID        string        `json:"id"`
	ProjectID string        `json:"projectId"`
	TestRunID string        `json:"testrunId"`
	CreatedAt int64         `json:"createdAt"`
	Files     []FileOutcome `json:"files"`
}

// BatchView loads one upload batch with its per-file results.
func (s *Service) BatchView(ctx context.Context, org, id string) (*BatchView, error) {
	var v BatchView
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(`
		SELECT id, project_id, testrun_id, created_at FROM upload_batches WHERE id = ?`),
		id).Scan(&v.ID, &v.ProjectID, &v.TestRunID, &v.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.db.Read.QueryContext(ctx, s.db.Rebind(`
		SELECT filename, version, status, detail, content_hash FROM upload_files
		WHERE batch_id = ? ORDER BY filename, version`), id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var f FileOutcome
		if err := rows.Scan(&f.Filename, &f.Version, &f.Status, &f.Detail, &f.Hash); err != nil {
			return nil, err
		}
		v.Files = append(v.Files, f)
	}
	return &v, rows.Err()
}

// CreateTestRun is the explicit testRun-create API (POST …/testruns).
// external_ref is normative: omitted → 400 with guidance (spec 02). The
// bool reports whether the testRun was newly created (idempotent re-create
// returns the existing view with false → 200, not 201). executor is the
// WRAPPER's context (create-body executor field): it lands on the testRun
// AT CREATION — before any test results import — so the run is never
// blank mid-flight and every finish path inherits it; on an idempotent
// re-create it stores the same way (known keys keep their first value).
// space/pusherUserID carry the push-time space resolution inputs
// (openspec add-push-space-default) — this lane is often a push's FIRST
// call (the CLI's resolve handshake) and can mint the project, so the
// same resolution law as the batch path applies, at mint only.
func (s *Service) CreateTestRun(ctx context.Context, org, projectID, externalRef, title string, executor json.RawMessage, space, pusherUserID string) (*TestRunView, bool, *APIError) {
	if org == "" {
		org = model.DefaultOrgID // the write-org law (see IngestBatch)
	}
	externalRef = strings.TrimSpace(externalRef)
	if externalRef == "" {
		return nil, false, apiErr(400, "external-ref-required",
			"testRun creation requires external_ref",
			"pass external_ref (CI job + build order, e.g. ci-tests#42); it is the testRun identity (project, external_ref)")
	}
	executorProps, xerr := executorPropsFromRaw(executor)
	if xerr != nil {
		return nil, false, xerr
	}
	if exists, err := s.projectExists(ctx, projectID); errors.Is(err, errVirtualProject) {
		return nil, false, virtualProjectRefusal(projectID)
	} else if err != nil {
		return nil, false, s.internalErr(err)
	} else if !exists && !s.opt.AutoCreateProjects {
		return nil, false, apiErr(404, "project-not-found",
			fmt.Sprintf("project %q does not exist", projectID), "")
	} else if !exists {
		// First-sight mint rides the create lane too (the CLI's resolve
		// handshake is often a push's FIRST call): the same space
		// resolution as the batch path (add-push-space-default).
		mintSpace, serr := s.resolveMintSpace(ctx, org, space, pusherUserID)
		if serr != nil {
			return nil, false, serr
		}
		space = mintSpace
	} else {
		space = "" // existing project: the mint resolution never fires
	}
	now := nowMillis()
	l := testRunRow{
		ID: testRunIDFor(org, projectID, externalRef, now), ProjectID: projectID,
		ExternalRef: externalRef, Lifecycle: string(model.LifecycleLive),
		Title: firstNonEmpty(title, externalRef),
	}
	// PG-2 (fix-pg2-markers): the create attempt loop — every attempt
	// runs on its OWN fresh transaction. A concurrent first-sighting
	// creator can win the projects INSERT (the shared fresh project) or
	// the testruns identity INSERT; the old code rolled the attempt's tx
	// back and FELL THROUGH to the remaining inserts on the dead tx —
	// `sql: transaction has already been committed or rolled back` as a
	// client 500 (6 of 8 concurrent first-sighting uploads on Postgres;
	// any non-CLI client sees it raw). Now a lost race (or SQLite
	// write-lock contention — same answer, fresh begin) rolls back WHOLE
	// and retries: the loop's idempotent read at the top lands identity
	// race winners (a unique violation only surfaces after the winner's
	// COMMIT), and project race losers re-run against the now-committed
	// project (the in-tx existence probe skips the insert). A race that
	// survives the bounded attempts answers 503 with a stable code — the
	// same honesty shape as the SQLITE_BUSY mapping, because sustained
	// create contention is a retryable state, not a server fault.
	const createAttempts = 4
	for attempt := 1; ; attempt++ {
		if ex, err := s.loadTestRunByRef(ctx, org, projectID, externalRef); err == nil {
			// Idempotent create: the wrapper re-prepared (CI retry), or a
			// lost identity race whose winner is committed — land the
			// executor context the same way (claiming semantics; known keys
			// keep their first value when this attempt sends less).
			s.storeExecutorProps(ctx, ex.ID, executorProps)
			v, verr := s.loadTestRunView(ctx, ex.ID)
			if verr != nil {
				return nil, false, s.internalErr(verr)
			}
			return v, false, nil // idempotent create
		} else if !errors.Is(err, sql.ErrNoRows) {
			return nil, false, s.internalErr(err)
		}
		if attempt > createAttempts {
			return nil, false, &APIError{
				Status: 503, Code: "create-race-busy",
				Message:           "testRun creation lost too many concurrent first-sighting races; retry shortly",
				Guidance:          "safe to retry the create — it is idempotent on (project, external_ref)",
				RetryAfterSeconds: busyRetryAfterSeconds,
			}
		}
		v, err := s.createTestRunTx(ctx, org, projectID, executorProps, space, l, now)
		if err == nil {
			return v, true, nil
		}
		var aerr *APIError
		if errors.As(err, &aerr) {
			return nil, false, aerr // the virtual-project refusal, as-is
		}
		if errors.Is(err, errCreateRaceLost) || db.IsSQLiteBusy(err) {
			continue // fresh transaction, fresh probes — never the dead tx
		}
		return nil, false, s.internalErr(err)
	}
}

// errCreateRaceLost marks a create attempt that lost a concurrent
// first-sighting race (unique violation on the projects or testruns
// INSERT): the attempt's transaction is rolled back whole and the
// caller re-runs on a fresh one (PG-2, fix-pg2-markers).
var errCreateRaceLost = errors.New("testrun create lost a concurrent first-sighting race")

// createTestRunTx runs ONE create attempt on its own transaction:
// first-sight the project when missing, insert the run, land the
// executor context and the analytics trio, commit, and load the run
// view. A unique violation on either INSERT rolls the attempt back and
// reports the race to the caller's loop — nothing ever continues on
// the rolled-back transaction (the pre-fix fall-through surfaced
// sql.ErrTxDone as a client 500).
func (s *Service) createTestRunTx(ctx context.Context, org, projectID string,
	executorProps []model.Property, space string, l testRunRow, now int64) (*TestRunView, error) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	q := func(sqlStr string) string { return s.db.Rebind(sqlStr) }
	// Same in-tx monotonic id discipline as commitBatch (one sequencer per
	// transaction; see the comment there).
	evSeq := ids.NewEventSequencer()
	emit := func(e events.Event) error {
		e.ID = evSeq.Next()
		return s.emit(ctx, tx, e)
	}
	if _, verr := s.projectExists(ctx, projectID); errors.Is(verr, errVirtualProject) {
		return nil, virtualProjectRefusal(projectID)
	}
	if exists, _ := s.projectExists(ctx, projectID); !exists {
		if _, err := tx.ExecContext(ctx, q(
			`INSERT INTO projects (id, org_id, slug, name, space_id, created_at) VALUES (?, ?, ?, ?, ?, ?)`),
			projectID, org, projectID, projectID, nullString(space), now); err != nil {
			if isUniqueViolation(err) {
				// Concurrent create won the project row; ours is the same.
				// Roll back whole — the re-run sees the winner's committed
				// project and skips this insert entirely.
				_ = tx.Rollback()
				return nil, errCreateRaceLost
			}
			return nil, fmt.Errorf("insert project: %w", err)
		} else if err := emit(events.New(events.ProjectCreated, projectID, "",
			map[string]any{"project": projectID, "space": space})); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, q(`
		INSERT INTO testruns (id, org_id, project_id, external_ref, title, lifecycle, created_at)
		VALUES (?, ?, ?, ?, ?, 'live', ?)`),
		l.ID, org, projectID, nullString(l.ExternalRef), l.Title, now); err != nil {
		if isUniqueViolation(err) {
			// Concurrent create won the (project, external_ref) identity:
			// roll back whole — the caller's idempotent read (loop top)
			// lands the winner's committed row with executor context.
			_ = tx.Rollback()
			return nil, errCreateRaceLost
		}
		return nil, fmt.Errorf("insert testRun: %w", err)
	} else if err := emit(events.New(events.TestRunStarted, projectID, l.ID,
		map[string]any{"externalRef": l.ExternalRef, "title": l.Title})); err != nil {
		return nil, err
	}
	// Wrapper executor context lands AT CREATION, in the create
	// transaction: the run is never blank mid-flight — any finish path
	// (explicit, implicit batch, heartbeat timeout) inherits it.
	if err := upsertExecutorProps(ctx, tx, q, l.ID, executorProps, true); err != nil {
		return nil, err
	}
	// The analytics trio rides the create's executor-context write too
	// (properties arrive late by design; the derivation is idempotent).
	// A capped outcome logs here — this lane returns a run view, not a
	// batch response; the run-detail surface is the query lane's read.
	der, err := s.afterPropertyWritesTx(ctx, tx, org, projectID, l.ID, executorProps, now)
	if err != nil {
		return nil, err
	}
	if der.Action == db.MilestoneDeriveCapped {
		s.log.Warn("milestone auto-create cap held the run unassigned",
			"testrun", l.ID, "milestone", der.Name, "warning", der.Warning)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	v, verr := s.loadTestRunView(ctx, l.ID)
	if verr != nil {
		return nil, verr
	}
	return v, nil
}

// FinishTestRun is the explicit finish API: live → finished (idempotent on
// finished; closed rejects with 409). The endpoint body is {executor?,
// status?} (spec 02): status is an informational agent hint — deliberately
// NOT finish_reason — while executor context is stored as testRun properties
// (source "executor"). finish_reason defaults to explicit and must be in
// the normative enum explicit|implicit-batch|heartbeat|timeout (else 400).
func (s *Service) FinishTestRun(ctx context.Context, org, projectID, testRunID, finishReason string, executor json.RawMessage) (*TestRunView, *APIError) {
	if finishReason == "" {
		finishReason = events.ReasonExplicit
	}
	switch finishReason {
	case events.ReasonExplicit, events.ReasonImplicitBatch, events.ReasonHeartbeat, events.ReasonTimeout:
	default:
		return nil, apiErr(400, "invalid-finish-reason",
			fmt.Sprintf("finish_reason must be one of explicit|implicit-batch|heartbeat|timeout, got %q", finishReason), "")
	}
	props, perr := executorPropsFromRaw(executor)
	if perr != nil {
		return nil, perr
	}
	l, err := s.loadTestRun(ctx, org, testRunID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && l.ProjectID != projectID) {
		return nil, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist in project %q", testRunID, projectID), "")
	}
	if err != nil {
		return nil, s.internalErr(err)
	}
	switch l.Lifecycle {
	case string(model.LifecycleClosed):
		return nil, apiErr(409, "testrun-closed", "testRun is closed", "")
	case string(model.LifecycleFinished):
		// Idempotent explicit finish: no recompute — the stored finish
		// snapshot (verdict + fail counters at the original transition) is
		// never rewritten (add-run-verdict-known-fails snapshot law).
	default:
		now := nowMillis()
		// The finish snapshot runs in ONE transaction with the lifecycle
		// transition: verdict + knownFails/newFails are computed from the
		// defect state of THIS moment and stored (TeamCity-style).
		tx, terr := s.db.Write.BeginTx(ctx, nil)
		if terr != nil {
			return nil, s.internalErr(terr)
		}
		counts, cerr := RefreshVerdict(ctx, tx, s.db.Rebind, projectID, testRunID)
		if cerr != nil {
			_ = tx.Rollback()
			return nil, s.internalErr(cerr)
		}
		if _, err := tx.ExecContext(ctx, s.db.Rebind(`
			UPDATE testruns SET lifecycle='finished', finish_reason=?, finished_at=? WHERE id=?`),
			finishReason, now, testRunID); err != nil {
			_ = tx.Rollback()
			return nil, s.internalErr(err)
		}
		// Outbox ids are monotonic WITHIN this transaction (nonce+seq
		// suffix, ids.EventSequencer — the ids.go contract for
		// multi-event transactions, same discipline as commitBatch and the
		// timeout finisher): gate.outcome and testrun.finished are minted
		// in the same millisecond, and plain time-ordered ids would order
		// them 50/50 on their random suffixes — consumers replaying by id
		// (SSE resume, webhooks) must see the emission order, gate.outcome
		// first.
		evSeq := ids.NewEventSequencer()
		// Quality gates (add-quality-gates): same transaction as the
		// snapshot — the outcome lands atomically with the verdict and
		// rides the finished payload. No policy → nil gate, no block.
		gate, gerr := EvaluateGatesAtFinish(ctx, tx, s.db.Rebind, projectID,
			testRunID, counts, now, func(e events.Event) error {
				e.ID = evSeq.Next()
				return s.emit(ctx, tx, e)
			})
		if gerr != nil {
			_ = tx.Rollback()
			return nil, s.internalErr(gerr)
		}
		fin := events.New(events.TestRunFinished, projectID, testRunID,
			FinishEventPayload(finishReason, counts, gate))
		fin.ID = evSeq.Next()
		if err := s.emit(ctx, tx, fin); err != nil {
			_ = tx.Rollback()
			return nil, s.internalErr(err)
		}
		if err := tx.Commit(); err != nil {
			return nil, s.internalErr(err)
		}
		// Case-layer finish hook (add-case-layer): fold any results that
		// arrived before the explicit finish into the aggregates now that
		// the retry set is final. Best-effort — the nightly reconcile is
		// the drift backstop.
		s.maintainTestRunCases(ctx, projectID, testRunID, now, testcase.ReasonFinish)
		// TestRun-duration histogram (spec 11): every finish path feeds it.
		s.observeFinish(ctx, projectID, testRunID)
		// Coverage % into metrics history (add-requirements-traceability):
		// best-effort post-commit snapshot, same as the implicit path.
		s.SnapshotRequirementCoverage(ctx, org, projectID, testRunID)
	}
	if len(props) > 0 {
		// Same context the wrapper pinned at creation: idempotent (known
		// keys keep their first value), so an explicit finish NEVER
		// duplicates or rewrites the arrival-time props.
		s.storeExecutorProps(ctx, testRunID, props)
	}
	v, verr := s.loadTestRunView(ctx, testRunID)
	if verr != nil {
		return nil, s.internalErr(verr)
	}
	return v, nil
}

// maintainTestRunCases recomputes aggregates for every case of one testRun at
// finish (add-case-layer hook). Runs in its own transaction and is
// best-effort: a failure logs and leaves any drift to the nightly reconcile.
func (s *Service) maintainTestRunCases(ctx context.Context, projectID, testRunID string, now int64, reason string) {
	tx, err := s.db.Write.BeginTx(ctx, nil)
	if err != nil {
		s.log.Error("case aggregate tx", "testrun", testRunID, "err", err.Error())
		return
	}
	defer func() { _ = tx.Rollback() }()
	rows, err := tx.QueryContext(ctx, s.db.Rebind(
		`SELECT DISTINCT case_id FROM test_results WHERE testrun_id = ?`), testRunID)
	if err != nil {
		s.log.Error("case aggregate select", "testrun", testRunID, "err", err.Error())
		return
	}
	defer rows.Close()
	var caseIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			s.log.Error("case aggregate scan", "testrun", testRunID, "err", err.Error())
			return
		}
		caseIDs = append(caseIDs, id)
	}
	// A walk that fails midway takes the scan error's posture: nothing is
	// maintained for a half-read case list (the nightly reconcile is the
	// drift backstop), and the failure is logged.
	if err := rows.Err(); err != nil {
		s.log.Error("case aggregate walk", "testrun", testRunID, "err", err.Error())
		return
	}
	// Same in-tx monotonic id discipline as commitBatch (one sequencer per
	// transaction; see the comment there).
	evSeq := ids.NewEventSequencer()
	if err := s.cases.Maintain(ctx, tx, projectID, testRunID, caseIDs, now, reason,
		func(e events.Event) error {
			e.ID = evSeq.Next()
			return s.emit(ctx, tx, e)
		}); err != nil {
		s.log.Error("case aggregate maintain", "testrun", testRunID, "err", err.Error())
		return
	}
	if err := tx.Commit(); err != nil {
		s.log.Error("case aggregate commit", "testrun", testRunID, "err", err.Error())
	}
}

// executorPropsFromRaw validates and parses wrapper-provided executor
// context (create body, X-Testrun-Executor header, finish body): invalid
// JSON → 400 bad-executor (mirrors the finish endpoint); valid JSON → the
// executor-source props; empty → none.
func executorPropsFromRaw(executor json.RawMessage) ([]model.Property, *APIError) {
	if len(executor) == 0 {
		return nil, nil
	}
	if !json.Valid(executor) {
		return nil, apiErr(400, "bad-executor", "executor must be a JSON object", "")
	}
	_, _, props := ParseExecutor(executor)
	return props, nil
}

// sqlExecer is the write surface *sql.DB and *sql.Tx share, so the
// executor-prop attach runs inside the batch/create transactions and
// standalone at the explicit finish alike.
type sqlExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// upsertExecutorProps stores executor-source props: INSERT ON CONFLICT DO
// NOTHING — the FIRST executor write wins (the wrapper context pinned at
// run creation beats a later executor.json riding a batch). claim=true
// (wrapper context: create body, upload header, finish body) first deletes
// source=file rows for the same keys: the wrapper knows the real CI
// context, so file props fill the REST — never the wrapper's own keys —
// whatever the arrival order.
func upsertExecutorProps(ctx context.Context, ex sqlExecer, rebind func(string) string,
	testRunID string, props []model.Property, claim bool) error {
	for _, prop := range props {
		if claim {
			if _, err := ex.ExecContext(ctx, rebind(
				`DELETE FROM testrun_properties WHERE testrun_id = ? AND key = ? AND source = 'file'`),
				testRunID, prop.Key); err != nil {
				return fmt.Errorf("claim executor prop %s: %w", prop.Key, err)
			}
		}
		if _, err := ex.ExecContext(ctx, rebind(`
			INSERT INTO testrun_properties (org_id, testrun_id, key, value, source, num_value)
			VALUES ((SELECT org_id FROM testruns WHERE id = ?), ?, ?, ?, ?, ?) ON CONFLICT (testrun_id, key, source) DO NOTHING`),
			testRunID, testRunID, prop.Key, prop.Value, prop.Source, model.PropNumProjection(prop.Value)); err != nil {
			return fmt.Errorf("insert executor prop %s: %w", prop.Key, err)
		}
	}
	return nil
}

// storeExecutorProps persists wrapper executor context (explicit finish
// body, idempotent re-create) as testRun properties, standalone:
// idempotent, first value wins, claims its keys from file rows (see
// upsertExecutorProps).
func (s *Service) storeExecutorProps(ctx context.Context, testRunID string, props []model.Property) {
	if len(props) == 0 {
		return
	}
	if err := upsertExecutorProps(ctx, s.db.Write, s.db.Rebind, testRunID, props, true); err != nil {
		s.log.Error("store executor props", "testrun", testRunID, "err", err.Error())
		return
	}
	// The analytics trio follows the write (best-effort, standalone:
	// derivation is idempotent and the scan + project pass reconcile).
	s.afterPropertyWritesStandalone(ctx, testRunID, props)
}

// CloseTestRun moves finished → closed (API action; snapshots treat closed as
// non-derivable state per spec 03).
func (s *Service) CloseTestRun(ctx context.Context, org, projectID, testRunID string) (*TestRunView, *APIError) {
	l, err := s.loadTestRun(ctx, org, testRunID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && l.ProjectID != projectID) {
		return nil, apiErr(404, "testrun-not-found",
			fmt.Sprintf("testRun %q does not exist in project %q", testRunID, projectID), "")
	}
	if err != nil {
		return nil, s.internalErr(err)
	}
	if l.Lifecycle != string(model.LifecycleClosed) {
		now := nowMillis()
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
			UPDATE testruns SET lifecycle='closed', finished_at=COALESCE(finished_at, ?) WHERE id=?`),
			now, testRunID); err != nil {
			return nil, s.internalErr(err)
		}
		s.emitStandalone(ctx, events.New(events.TestRunClosedEvent, projectID, testRunID, nil))
	}
	v, verr := s.loadTestRunView(ctx, testRunID)
	if verr != nil {
		return nil, s.internalErr(verr)
	}
	return v, nil
}

func (s *Service) emit(ctx context.Context, tx *sql.Tx, e events.Event) error {
	payload, err := jsonMarshal(e.Payload)
	if err != nil {
		return fmt.Errorf("marshal event %s: %w", e.Type, err)
	}
	_, err = tx.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO event_outbox (id, org_id, event_type, project_id, testrun_id, actor, payload, created_at)
		VALUES (?, COALESCE((SELECT org_id FROM projects WHERE id = ?), 'org_00000000000000000000000001'), ?, ?, ?, ?, ?, ?)`),
		e.ID, e.ProjectID, e.Type, e.ProjectID, e.TestRunID, e.Actor, payload, e.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert event %s: %w", e.Type, err)
	}
	return nil
}
