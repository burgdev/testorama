// Remote-import API (openspec add-remote-import, server slice):
//
//	POST /api/v1/projects/{p}/testruns/{ref}/remote-import
//	     enqueue a server-side import job for a published URL (202 + job
//	     id). The {ref} path segment is the testRun's external_ref.
//	GET  /api/v1/projects/{p}/testruns/{ref}/remote-import/{id}
//	     job status: live in-memory state while this process owns the
//	     run, the DB lease row + job.run audit row after a restart.
//	     The read is bound to the owning (project, run) — a job id is
//	     not a cross-run handle (404 on mismatch).
//	POST /api/v1/projects/{p}/testruns/{ref}/remote-import/snapshot
//	     client-side --include-report lane: upload the zipped location as
//	     the run's report-snapshot artifact (bounded binary body).
//
// Job mechanics (D3/D5): each import runs as a jobs-registry job named
// remote-import:<id> — the DB lease gives single execution across worker
// replicas (a crashed run's lease simply expires; nothing double-fires),
// RunOnce records the audit row + job.finished event, and the idempotent
// ingest pipeline (D6) makes a re-POST after any interruption dedupe
// instead of duplicating. Fetches go through a netguard client
// (private-CIDR deny by default, resolved-IP recheck at dial time,
// same-host redirects); named credentials from imports.yaml ride as a
// header-injecting RoundTripper (values never cross the API, and URLs
// carrying user info are refused outright — the client would auto-send
// them as Basic auth). The job finishes the target run by default
// (finish:false opts out).
//
// Progress: import.progress events land in the event_outbox with
// project/testrun routing fields, so every SSE subscriber on those topics
// sees the phases and the final ImportReport counts.
//
// The report snapshot rides the seam prepared by add-ui-refactor D0
// (internal/reports/artifact.go): zip → content-addressed blob →
// upload_files registry row for THIS testRun (the ownership rule) → the
// report_snapshot property link. Retention: the upload_files row puts the
// snapshot on the raw ladder (GC-able through the purge pass).
package server

import (
	"archive/zip"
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
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/events"
	"github.com/burgdev/testorama/internal/ids"
	"github.com/burgdev/testorama/internal/importfmt"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/netguard"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/units"
)

// Audit actions for the remote-import plane.
const (
	auditImportAccepted = "remote-import.accepted"
	auditImportSnapshot = "remote-import.snapshot"
)

// importProgressEvent is the SSE event type for import phases (the final
// frame carries phase=done with the full ImportReport; failures carry
// phase=failed with the error envelope). Like the tus plane's events, the
// type lives here, not in internal/events' data-plane registry.
const importProgressEvent = "import.progress"

// importJobName is the jobs-registry key for one import.
func importJobName(id string) string { return "remote-import:" + id }

// importJobRowRetention bounds the jobs-table rows one import leaves
// behind (the durable post-restart status record); enqueue opportunisti-
// cally prunes older rows.
const importJobRowRetention = 24 * time.Hour

// remoteImportBodyCap bounds the enqueue request body (a small JSON doc).
const remoteImportBodyCap = 1 << 20

// remoteImportMaxFilesCeiling is the hard ceiling a per-job max_files
// override may not exceed (see acceptRemoteImport's D7 comment for the
// reasoning). Matches importfmt's own zero-value fetch default — the
// same generous headroom already proven safe for the client-side lane.
const remoteImportMaxFilesCeiling = 200_000

// progressEmitFiles / progressEmitInterval throttle the live fetch
// progress SSE frame (each one is an event_outbox row): emitted at most
// once per this many newly fetched files, or once per this interval,
// whichever comes first. The in-memory importState fields update on
// every fetched file regardless (no DB write, a status poller always
// sees the freshest count); only the persisted SSE frame is throttled.
const (
	progressEmitFiles    = 500
	progressEmitInterval = 2 * time.Second
)

// credSecretishKeys are request-body key names that mean "raw secret
// value in the body" — refused with the pointed guidance (D3: server-held
// named credentials only). secretishKey adds separator-normalized token
// matching (x-api-key, ci_token, …) at any nesting depth.
var credSecretishKeys = map[string]bool{
	"headers": true, "header": true, "token": true, "bearer": true,
	"secret": true, "password": true, "authorization": true, "api_key": true,
	"apikey": true, "credentials": true,
}

// credSecretTokens match on the separator-stripped key name (x-api-key →
// xapikey contains apikey). "credential" is deliberately NOT a token: it
// is the legit name-reference field; the plural "credentials" (a values
// map) stays refused via the exact-key set above.
var credSecretTokens = []string{
	"apikey", "token", "secret", "password", "passwd", "authorization", "bearer",
}

// importState is one import job's state — live while this process runs
// the job, kept (bounded) after terminal states for status reads.
type importState struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	Project   string `json:"project"`
	Format    string `json:"format,omitempty"`
	Ref       string `json:"ref,omitempty"` // resolved-or-assigned external_ref (all tiers; late lane fills during the import)
	Status    string `json:"status"`        // queued | running | done | error
	Phase     string `json:"phase"`         // fetch | classify | import | ingest | finish | snapshot | done | failed
	TestRunID string `json:"testrunId,omitempty"`
	BatchID   string `json:"batchId,omitempty"`
	Snapshot  string `json:"snapshot,omitempty"`
	Finished  bool   `json:"finished,omitempty"` // run finished by this import
	CreatedAt int64  `json:"createdAt"`
	StartedAt int64  `json:"startedAt,omitempty"`
	EndedAt   int64  `json:"endedAt,omitempty"`

	// Live fetch progress (openspec add-remote-import, progress-surfacing
	// fix): Estimate is the preflight projection (the "discovered" figure
	// — set once, before any file is fetched); FilesFetched/BytesFetched
	// are the running totals as importfmt.Options.Progress reports them
	// during the walk (the "downloaded" figure). Both are live-updated
	// in-memory on every fetched file — cheap, no DB write — while the
	// periodic import.progress SSE frame (importEvent) is throttled
	// separately. A poller (GET .../remote-import/{id}) sees them update
	// between terminal states, which is what turns CLI silence into a
	// live line (status polling already exists; it had nothing to show).
	Estimate     *importfmt.Estimate `json:"estimate,omitempty"`
	FilesFetched int64               `json:"filesFetched,omitempty"`
	BytesFetched int64               `json:"bytesFetched,omitempty"`
	// Push-time space resolution inputs (add-push-space-default), carried
	// from the ENQUEUE request (the pushing identity is the job creator):
	// the explicit segment + the pushing user for the identity tier. Not
	// part of the status surface.
	Space        string `json:"-"`
	PusherUserID string `json:"-"`
	// ResultsSoFar is the live RESULT dimension (the progress-line
	// meaning behind the file count): result records classified so far,
	// updated as batches land, read against the preflight Estimate's
	// ~results projection.
	ResultsSoFar int64 `json:"resultsSoFar,omitempty"`

	// Terminal payloads.
	Report *importfmt.ImportReport `json:"report,omitempty"`
	Counts map[string]int64        `json:"counts,omitempty"` // imported/deduped/quarantined
	Error  map[string]any          `json:"error,omitempty"`
}

// importsPlane owns the remote-import job state and the registry wiring.
type importsPlane struct {
	mu    sync.Mutex
	ctx   context.Context // registry parent ctx (server lifetime)
	jobs  map[string]*importState
	order []string // insertion order for bounded pruning
}

// maxImportStateRows bounds terminal in-memory states (the DB fallback
// serves anything older).
const maxImportStateRows = 256

func (p *importsPlane) get(id string) (*importState, bool) {
	if p == nil {
		return nil, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	st, ok := p.jobs[id]
	if !ok {
		return nil, false
	}
	// Deep-enough copy: the job goroutine keeps mutating the stored
	// struct's fields; callers (status handler) must never marshal the
	// live pointer. Nested maps are written-once-then-replaced by the
	// job, so cloning them here closes the window entirely.
	cp := *st
	if st.Counts != nil {
		cp.Counts = make(map[string]int64, len(st.Counts))
		for k, v := range st.Counts {
			cp.Counts[k] = v
		}
	}
	if st.Error != nil {
		cp.Error = make(map[string]any, len(st.Error))
		for k, v := range st.Error {
			cp.Error[k] = v
		}
	}
	return &cp, true
}

// mutate applies fn to the stored state under the plane lock: every
// post-registration field write must go through here — the status route
// copies the struct under the same lock, so unlocked writes would race
// the JSON marshal.
func (p *importsPlane) mutate(st *importState, fn func(*importState)) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	fn(st)
}

func (p *importsPlane) put(st *importState) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.jobs[st.ID]; !exists {
		p.order = append(p.order, st.ID)
	}
	p.jobs[st.ID] = st
	for len(p.order) > maxImportStateRows {
		oldest := p.order[0]
		p.order = p.order[1:]
		delete(p.jobs, oldest)
	}
}

// importsView resolves the effective remote-import knobs: the boot Config
// (testorama.toml [imports], normalized over zero values) overlaid by the
// config dir's imports.yaml when a manager is wired (hot-reload lane).
func (s *Server) importsView() (config.Imports, map[string]config.ImportCredential) {
	v := s.cfg.Imports.WithDefaults()
	creds := map[string]config.ImportCredential{}
	if s.cfgMgr == nil {
		return v, creds
	}
	snap := s.cfgMgr.Current()
	if snap == nil || snap.Dir == nil || snap.Dir.Imports == nil {
		return v, creds
	}
	if snap.Dir.Imports.AllowPrivateHosts != nil {
		v.AllowPrivateHosts = *snap.Dir.Imports.AllowPrivateHosts
	}
	for name, cred := range snap.Dir.Imports.Credentials {
		creds[name] = cred
	}
	return v, creds
}

// importCredTripper injects a named credential's auth material onto every
// request (and every same-host redirect re-send — netguard guarantees the
// redirect target is the same host, so credentials never leak cross-host).
type importCredTripper struct {
	base    http.RoundTripper
	bearer  string
	headers map[string]string
}

func (t importCredTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.bearer != "" || len(t.headers) > 0 {
		req = req.Clone(req.Context())
		if t.bearer != "" {
			req.Header.Set("Authorization", "Bearer "+t.bearer)
		}
		for k, v := range t.headers {
			req.Header.Set(k, v)
		}
	}
	return t.base.RoundTrip(req)
}

// guardedImportClient builds the fetch client for one import: netguard
// transport (deny-set dial, same-host redirects) + the credential tripper
// + per-request timeout.
func guardedImportClient(g *netguard.Guard, timeout time.Duration, cred config.ImportCredential) *http.Client {
	tr := http.RoundTripper(g.Transport())
	if cred.Bearer != "" || len(cred.Headers) > 0 {
		tr = importCredTripper{base: tr, bearer: cred.Bearer, headers: cred.Headers}
	}
	return &http.Client{Transport: tr, CheckRedirect: g.CheckRedirect, Timeout: timeout}
}

func (s *Server) routesRemoteImport(m *http.ServeMux) {
	p := "/api/v1/projects/{project}/testruns/{testRun}"
	m.HandleFunc("POST "+p+"/remote-import", s.handleRemoteImport)
	m.HandleFunc("GET "+p+"/remote-import/{id}", s.handleRemoteImportStatus)
	m.HandleFunc("POST "+p+"/remote-import/snapshot", s.handleRemoteImportSnapshot)
	// Project-scoped lane (openspec add-remote-import-identity): the
	// caller names no run — the ref resolves by tier during the import
	// (explicit body ref > executor-derived > server-assigned UP-<8hex>)
	// and the run binds late. The status route is project-bound (the
	// run id is not knowable before the first batch resolves it).
	pp := "/api/v1/projects/{project}/remote-import"
	m.HandleFunc("POST "+pp, s.handleProjectImport)
	m.HandleFunc("GET "+pp+"/{id}", s.handleProjectImportStatus)
}

// remoteImportBody is the enqueue request. Credential is a NAME reference
// into imports.yaml — any attempt to carry raw secret values (at any
// nesting depth) is a pointed 400, and unknown fields are refused rather
// than silently dropped. Finish defaults to TRUE: a URL import is a
// complete snapshot of the source, so the job finishes the target run
// (reason implicit-batch, like a project-level batch upload) unless the
// body explicitly opts out with finish:false. Ref is the identity tier-1
// override (project-scoped lane only): resolve-or-create semantics, the
// same as the CLI's --testrun-ref — omitted, the job derives the ref from
// the report's executor context or assigns UP-<8hex> from the URL.
type remoteImportBody struct {
	URL                string `json:"url"`
	Format             string `json:"format,omitempty"`
	Ref                string `json:"ref,omitempty"`
	IncludeReport      bool   `json:"include_report,omitempty"`
	MaxAttachmentBytes int64  `json:"max_attachment_bytes,omitempty"`
	// MaxFiles overrides imports.max_files for THIS job only (0/absent =
	// the deployment default) — see acceptRemoteImport's D7 comment.
	MaxFiles   int    `json:"max_files,omitempty"`
	Credential string `json:"credential,omitempty"`
	Finish     *bool  `json:"finish,omitempty"`
	// Space is the explicit space segment (slug/id/reserved "general")
	// for a first-sight project mint (add-push-space-default) — the job's
	// first ingest batch can mint the project on the late-binding lane.
	Space string `json:"space,omitempty"`
}

// importMaxRefLen bounds an explicit body ref (tier-1 override): refs
// are opaque strings, but a project-scoped enqueue mints a run with the
// ref as its identity and path segment — an unbounded value would live
// in URLs forever. Generous over any CI job#buildOrder shape.
const importMaxRefLen = 200

// acceptRemoteImport is the shared pure-local enqueue validation (both
// lanes): availability, project, body shape (secret-scan + strict
// decode), URL shape (absolute http(s), no user info), named
// credential, attachment gate, and file-count ceiling. It performs no
// network or DNS I/O; each handler invokes checkImportDestination after
// target-run / ref resolution (openspec fix-test-mechanics-batch-6). On
// failure the response is already written and ok is false. lateBinding
// marks the project-scoped identity lane, whose project gate is
// auto-create aware (see requireProjectAutoCreate) — the run-scoped
// lane keeps the plain requireProject (an import targets an existing
// run, so the project must exist too).
func (s *Server) acceptRemoteImport(w http.ResponseWriter, r *http.Request, lateBinding bool) (project string, body remoteImportBody,
	view config.Imports, creds map[string]config.ImportCredential, gate int64, maxFiles int, u *url.URL, ok bool) {
	if s.imports == nil || s.jobs == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{
			Status: 503, Code: "imports-unavailable",
			Message: "the remote-import plane is not running on this process " +
				"(worker role required — TESTORAMA_ROLES=api serves HTTP only)"})
		return "", body, view, creds, 0, 0, nil, false
	}
	project = r.PathValue("project")
	var aerr *ingest.APIError
	if lateBinding {
		aerr = s.requireProjectAutoCreate(r, project)
	} else {
		aerr = s.requireProject(r, project)
	}
	if aerr != nil {
		s.writeErr(w, aerr)
		return "", body, view, creds, 0, 0, nil, false
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, remoteImportBodyCap))
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-body", Message: err.Error()})
		return "", body, view, creds, 0, 0, nil, false
	}
	// Raw secret values in the body: pointed refusal (spec scenario). The
	// scan runs FIRST and recurses to any depth — a secret nested under
	// an unknown object must get the pointed credential envelope, not
	// the generic unknown-field one.
	if bad := s.importBodySecretKey(raw); bad != "" {
		s.writeJSON(w, 400, &ingest.APIError{
			Status: 400, Code: "credential-values-refused",
			Message:  "field " + bad + " carries raw credential material — secrets never cross the API",
			Guidance: "define the credential in imports.yaml (config dir) and reference it by name: {\"credential\": \"<name>\"}"})
		return "", body, view, creds, 0, 0, nil, false
	}
	// Strict decode: unknown fields are a pointed bad-body (typo guard;
	// also keeps smuggling-by-unknown-field off the lane) — never a
	// silent drop. json.Unmarshal would eat them.
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if derr := dec.Decode(&body); derr != nil {
		s.writeErr(w, s.importBodyError(raw, derr))
		return "", body, view, creds, 0, 0, nil, false
	}
	if dec.More() { // trailing data after the object: refused like Unmarshal did
		s.writeErr(w, &ingest.APIError{Status: 400, Code: "bad-body",
			Message: "request body must hold exactly one remote-import JSON object"})
		return "", body, view, creds, 0, 0, nil, false
	}
	u, uerr := url.Parse(body.URL)
	if uerr != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-url",
			Message: "url must be an absolute http(s) URL", Guidance: "e.g. https://ci.example.test/artifacts/42/"})
		return "", body, view, creds, 0, 0, nil, false
	}
	// Credentials smuggled in the URL itself (user:pass@host): Go's HTTP
	// client auto-sends URL user info as a Basic auth header on every
	// request and every same-host redirect re-send, and the URL PERSISTS
	// with the job (state, SSE frames, audit rows). Refuse at validation
	// — airtight beats strip-and-redact. The message names the shape,
	// never the userinfo value.
	if u.User != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "url-credentials-refused",
			Message: "the URL carries user info (user:password@host) — the HTTP client " +
				"would send it as Basic auth on every fetch, and the URL is persisted with the job",
			Guidance: "remove the user info from the URL; private artifact hosts use named credentials: " +
				"define them in imports.yaml (config dir) and pass {\"credential\": \"<name>\"}"})
		return "", body, view, creds, 0, 0, nil, false
	}
	view, creds = s.importsView()
	if body.Credential != "" {
		if _, ok := creds[body.Credential]; !ok {
			s.writeJSON(w, 400, &ingest.APIError{
				Status: 400, Code: "unknown-credential",
				Message:  "credential " + body.Credential + " is not defined",
				Guidance: "add it to imports.yaml in the config dir (credentials.<name>.bearer or .headers)"})
			return "", body, view, creds, 0, 0, nil, false
		}
	}
	// Attachment gate: a request may LOWER the gate, never raise it above
	// the deployment ceiling (D4: the server owns the caps).
	gate = view.MaxAttachmentBytes
	if body.MaxAttachmentBytes < 0 {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-max-attachment",
			Message: fmt.Sprintf("max_attachment_bytes must be a positive byte count, got %d", body.MaxAttachmentBytes)})
		return "", body, view, creds, 0, 0, nil, false
	}
	if body.MaxAttachmentBytes > 0 {
		if gate > 0 && body.MaxAttachmentBytes > gate {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "cap-exceeded",
				Message: fmt.Sprintf("max_attachment_bytes %s exceeds the deployment cap %s",
					units.Format(body.MaxAttachmentBytes), units.Format(gate))})
			return "", body, view, creds, 0, 0, nil, false
		}
		gate = body.MaxAttachmentBytes
	}
	// File-count cap (D7 — the per-job override the attachment gate does
	// NOT get): config imports.max_files is the DEPLOYMENT DEFAULT a job
	// inherits when it asks for no override. Unlike MaxAttachmentBytes —
	// a soft per-attachment skip gate where a request may only LOWER the
	// deployment ceiling (D4) — MaxFiles is a hard all-or-nothing refusal
	// of the WHOLE import; a legitimate large source (a first real
	// deployment already died importing 10,001 files against the 10,000
	// default, see importfmt/location.go) must not need a permanent
	// config change just to land once. A job MAY raise it, bounded by one
	// hard ceiling every deployment shares (remoteImportMaxFilesCeiling)
	// — never unbounded, and refused honestly (never silently clamped)
	// when the request asks past it. 0/absent = the deployment default.
	maxFiles = view.MaxFiles
	if body.MaxFiles < 0 {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-max-files",
			Message: fmt.Sprintf("max_files must be a positive file count, got %d", body.MaxFiles)})
		return "", body, view, creds, 0, 0, nil, false
	}
	if body.MaxFiles > 0 {
		if body.MaxFiles > remoteImportMaxFilesCeiling {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "cap-exceeded",
				Message: fmt.Sprintf("max_files %d exceeds the hard ceiling %d", body.MaxFiles, remoteImportMaxFilesCeiling)})
			return "", body, view, creds, 0, 0, nil, false
		}
		maxFiles = body.MaxFiles
	}
	return project, body, view, creds, gate, maxFiles, u, true
}

// checkImportDestination runs the cheap destination pre-check (DNS/shape
// only — no connection) after local validation and target resolution: a
// default-denied private or unresolvable destination fails here, visible,
// before any job machinery runs (the dial-time guard re-checks anyway).
// On refusal the response is already written and false is returned.
func (s *Server) checkImportDestination(w http.ResponseWriter, r *http.Request, view config.Imports, u *url.URL) bool {
	guard := netguard.New(netguard.Options{AllowPrivate: view.AllowPrivateHosts})
	if gerr := guard.CheckHost(r.Context(), u.Host); gerr != nil {
		s.writeErr(w, s.ssrfEnvelope(gerr))
		return false
	}
	return true
}

// requireProjectAutoCreate is the project-scoped identity lane's project
// gate (openspec add-project-create, the URL-import 404 seam): the
// identity-tier design promises resolve-or-create provisioning — the
// enqueue must carry the SAME auto-create awareness /uploads has. With
// auto-create ON an unknown project passes (the job's first ingest batch
// provisions the row, exactly like a batch upload); OFF keeps the honest
// 404 with the explicit-create guidance (POST /api/v1/projects exists
// precisely for CI-locked installs).
func (s *Server) requireProjectAutoCreate(r *http.Request, project string) *ingest.APIError {
	var one int
	err := s.db.Read.QueryRowContext(r.Context(),
		s.db.Rebind(`SELECT 1 FROM projects WHERE id = ?`), project).Scan(&one)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return &ingest.APIError{Status: 500, Code: "internal", Message: "project lookup failed"}
	}
	if s.svc != nil && s.svc.AutoCreateProjects() {
		return nil // resolve-or-create: the first batch lands the row
	}
	return &ingest.APIError{Status: 404, Code: "project-not-found",
		Message:  "project " + project + " does not exist",
		Guidance: "create it first (POST /api/v1/projects {\"name\": …}) or enable TESTORAMA_AUTO_CREATE_PROJECTS"}
}

// handleRemoteImport validates, resolves the target run by external ref,
// pre-checks the destination (cheap guard.CheckHost — no connection) and
// enqueues the import as a jobs-registry job. Answers 202 with the job id
// and the SSE topics the progress events ride on.
func (s *Server) handleRemoteImport(w http.ResponseWriter, r *http.Request) {
	project, body, view, creds, gate, maxFiles, u, ok := s.acceptRemoteImport(w, r, false)
	if !ok {
		return
	}
	// Resolve the target run by external ref (import targets an existing
	// run; a typo'd ref must not provision a stray run). Ownership and
	// closed-state gates run before checkImportDestination so missing,
	// foreign, or closed run refs never trigger outbound DNS queries.
	testRunID, lifecycle, rerr := s.importTargetRun(r.Context(), project, r.PathValue("testRun"))
	if rerr != nil {
		s.writeErr(w, rerr)
		return
	}
	if lifecycle == "closed" {
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "testrun-closed",
			Message: "testrun " + r.PathValue("testRun") + " is closed; imports quarantine against closed runs"})
		return
	}
	if !s.checkImportDestination(w, r, view, u) {
		return
	}

	id := ids.New()
	now := time.Now().UnixMilli()
	st := &importState{ID: id, URL: body.URL, Project: project, Status: "queued", Phase: "fetch",
		TestRunID: testRunID, Ref: r.PathValue("testRun"), CreatedAt: now,
		Space: strings.TrimSpace(body.Space), PusherUserID: s.pusherUserID(r)}
	jobAfter := map[string]any{"url": body.URL, "testrun": testRunID, "project": project,
		"ref": r.PathValue("testRun"), "include_report": body.IncludeReport, "format": body.Format}
	if !s.enqueueImportJob(w, r, st, body, view, gate, maxFiles, creds[body.Credential], jobAfter) {
		return
	}
	s.writeJSON(w, http.StatusAccepted, map[string]any{"data": map[string]any{
		"jobId": id, "status": "queued", "url": body.URL, "testrunId": testRunID,
		"ref": r.PathValue("testRun"),
		"statusUrl": "/api/v1/projects/" + url.PathEscape(project) +
			"/testruns/" + url.PathEscape(r.PathValue("testRun")) + "/remote-import/" + id,
		"events": "import.progress on topics project." + project + " / testRun." + testRunID,
	}})
}

// handleProjectImport is the project-scoped enqueue (openspec
// add-remote-import-identity): the caller names no run. The explicit body
// ref (tier 1) binds resolve-or-create — exactly the CLI --testrun-ref
// semantics on the batch lane; without one the job derives the ref from
// the report's executor context (tier 2) or assigns UP-<8hex> from the
// normalized URL (tier 3). The run binds LATE: the first ingest batch
// resolves-or-creates it, so TestRunID stays empty here.
func (s *Server) handleProjectImport(w http.ResponseWriter, r *http.Request) {
	project, body, view, creds, gate, maxFiles, u, ok := s.acceptRemoteImport(w, r, true)
	if !ok {
		return
	}
	ref := strings.TrimSpace(body.Ref)
	if len(ref) > importMaxRefLen {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-ref",
			Message:  fmt.Sprintf("ref must be at most %d characters, got %d", importMaxRefLen, len(ref)),
			Guidance: "refs are opaque CI identities (e.g. ci-tests#42) — keep them short"})
		return
	}
	if !s.checkImportDestination(w, r, view, u) {
		return
	}

	id := ids.New()
	now := time.Now().UnixMilli()
	st := &importState{ID: id, URL: body.URL, Project: project, Status: "queued", Phase: "fetch",
		Ref: ref, CreatedAt: now,
		Space: strings.TrimSpace(body.Space), PusherUserID: s.pusherUserID(r)}
	jobAfter := map[string]any{"url": body.URL, "project": project,
		"ref": ref, "include_report": body.IncludeReport, "format": body.Format}
	if !s.enqueueImportJob(w, r, st, body, view, gate, maxFiles, creds[body.Credential], jobAfter) {
		return
	}
	resp := map[string]any{"jobId": id, "status": "queued", "url": body.URL,
		"statusUrl": "/api/v1/projects/" + url.PathEscape(project) + "/remote-import/" + id,
		"events":    "import.progress on topic project." + project + " (testRun." + " topic once the import resolves its run)",
	}
	if ref != "" {
		resp["ref"] = ref // tier 1: known at enqueue; tiers 2/3 resolve during the job
	}
	s.writeJSON(w, http.StatusAccepted, map[string]any{"data": resp})
}

// enqueueImportJob registers one import job (shared tail of both enqueue
// routes): in-memory state, the durable ownership audit row, and the
// off-request RunOnce goroutine. Returns false when the response was
// already written (enqueue failure).
func (s *Server) enqueueImportJob(w http.ResponseWriter, r *http.Request, st *importState, body remoteImportBody,
	view config.Imports, gate int64, maxFiles int, cred config.ImportCredential, auditAfter map[string]any) bool {
	s.imports.put(st)
	job := importJobName(st.ID)
	s.pruneImportJobRows(r.Context())
	// The job rides the server's root, never this request's context: the
	// registry STORES the context it is handed as the loop's lifetime
	// (ops.Registry.EnsureJob: one cancel per job name, deduplicated to the
	// first requester's), so a request-derived context, detached or not,
	// would park one requester's principal and org on the job for the
	// server's life (fix-lint-context, R-LC-2).
	if eerr := s.jobs.EnsureJob(s.imports.ctx, ops.Job{ //nolint:contextcheck // a job's context is a stored lifetime, never request-derived: the registry owns the loop's cancel (ops.Registry.EnsureJob)
		Name:     job,
		Interval: time.Hour, // the enqueue goroutine's RunOnce executes; the loop's tick skips while that run is in flight (the registry's in-flight set) and re-claims only once it has ended — at once by this instance's arm when its release did not land, by the expiry when the process died
		Run:      s.runRemoteImport(st, body, view, gate, maxFiles, cred),
	}); eerr != nil {
		s.writeJSON(w, 500, &ingest.APIError{Status: 500, Code: "import-enqueue-failed", Message: eerr.Error()})
		return false
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: auditImportAccepted, Target: "job:" + job,
		After: auditAfter,
	})
	// Execute once off the request path; the registry lease + heartbeat
	// own the run, and the terminal state lands in memory + DB rows. (The
	// response no longer reads st — the job goroutine owns it from here.)
	// The run rides the same stored lifetime as the registration above
	// (s.imports.ctx, the server's root; the bare fallback when no root is
	// set is gosec G118's, its own class), never the request's.
	go func() { //nolint:contextcheck,gosec // a job's context is a stored lifetime, never request-derived: the registry owns the loop's cancel (ops.Registry.EnsureJob); G118: the run's context is the server's root (s.imports.ctx), the background fallback a lifetime the registry's job owns under its lease and heartbeat (fix-lint-gosec, R-LG-8)
		ctx := s.imports.ctx
		if ctx == nil {
			ctx = context.Background()
		}
		_, _ = s.jobs.RunOnce(ctx, job)
		s.jobs.RemoveJob(job)
	}()
	return true
}

// importBodySecretKey scans the raw body for credential-shaped keys —
// RECURSIVELY, at any nesting depth (maps and arrays): a secret hidden
// under an unknown object ({"meta":{"authorization":…}}) is still a
// secret. Returns the dotted path of the first hit ("" when clean).
// Key NAMES only: values never enter the decision or any error message.
func (s *Server) importBodySecretKey(raw []byte) string {
	var probe any
	if json.Unmarshal(raw, &probe) != nil {
		return "" // not valid JSON: the strict decode reports it
	}
	return secretishKeyPath(probe)
}

// secretishKeyPath walks a decoded JSON tree, returning the dotted path
// of the first credential-shaped key (keys visited in sorted order so
// the named path is deterministic).
func secretishKeyPath(v any) string {
	switch t := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if secretishKey(k) {
				return k
			}
			if sub := secretishKeyPath(t[k]); sub != "" {
				return k + "." + sub
			}
		}
	case []any:
		for _, sub := range t {
			if p := secretishKeyPath(sub); p != "" {
				return p
			}
		}
	}
	return ""
}

// secretishKey decides whether one key NAME is credential-shaped: exact
// match on the lowercased key (headers, token, credentials, …) or a
// token match on the separator-stripped form (x-api-key → xapikey
// contains apikey; ci_token contains token).
func secretishKey(k string) bool {
	norm := strings.ToLower(k)
	if credSecretishKeys[norm] {
		return true
	}
	norm = strings.NewReplacer("-", "", "_", "", ".", "").Replace(norm)
	for _, tok := range credSecretTokens {
		if strings.Contains(norm, tok) {
			return true
		}
	}
	return false
}

// importBodyError maps a decode failure onto the envelope, distinguishing
// unknown fields (with the credential pointer when secret-shaped).
func (s *Server) importBodyError(raw []byte, derr error) error {
	msg := derr.Error()
	if strings.Contains(msg, "unknown field") {
		return &ingest.APIError{Status: 400, Code: "bad-body",
			Message:  msg + " (known: url, format, ref, include_report, max_attachment_bytes, max_files, credential, finish)",
			Guidance: "credentials are referenced by NAME only — define values in imports.yaml"}
	}
	return &ingest.APIError{Status: 400, Code: "bad-body", Message: "request body must be a remote-import JSON object: " + msg}
}

// importTargetRun resolves the {ref} path segment (external_ref) to the
// run id + lifecycle within the project.
func (s *Server) importTargetRun(ctx context.Context, project, ref string) (string, string, *ingest.APIError) {
	var id, lifecycle string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT id, lifecycle FROM testruns WHERE project_id = ? AND external_ref = ?`),
		project, ref).Scan(&id, &lifecycle)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", &ingest.APIError{Status: 404, Code: "testrun-not-found",
			Message:  "no test run with external_ref " + ref + " in project " + project,
			Guidance: "create the run first (POST /api/v1/projects/{p}/testruns) — an import targets an existing run"}
	}
	if err != nil {
		return "", "", &ingest.APIError{Status: 500, Code: "internal", Message: "testrun lookup failed"}
	}
	return id, lifecycle, nil
}

// ssrfEnvelope renders a netguard refusal as the API error (kind in the
// code, refused destination named — never a secret).
func (s *Server) ssrfEnvelope(err error) *ingest.APIError {
	if kind, ok := netguard.RefusedKind(err); ok {
		guidance := "the remote-import guard refuses private destinations by default"
		if kind == netguard.KindPrivateIP {
			guidance += " — set allow_private_hosts in imports.yaml (config dir) or [imports] in testorama.toml to opt in"
		}
		return &ingest.APIError{Status: 400, Code: "ssrf-refused:" + kind,
			Message: err.Error(), Guidance: guidance}
	}
	return &ingest.APIError{Status: 400, Code: "ssrf-refused", Message: err.Error()}
}

// resolveRemoteImportBatchFiles returns the effective streaming batch
// file cap for remote imports: any non-positive option fails safely to
// importfmt.DefaultStreamBatchFiles (256), preventing a negative value
// from activating importfmt.StreamConfig's unbounded collector mode.
func resolveRemoteImportBatchFiles(opt int) int {
	if opt > 0 {
		return opt
	}
	return importfmt.DefaultStreamBatchFiles
}

// runRemoteImport is the job Run: guarded fetch → classify → import →
// the EXISTING idempotent ingest (same path as every other transport,
// D6) → optional report snapshot → terminal state + events. The returned
// summary lands in the job.run audit row and the job.finished event.
func (s *Server) runRemoteImport(st *importState, body remoteImportBody, view config.Imports,
	gate int64, maxFiles int, cred config.ImportCredential) func(ctx context.Context) (map[string]any, error) {
	return func(ctx context.Context) (map[string]any, error) {
		now := time.Now().UnixMilli()
		s.imports.mutate(st, func(x *importState) { x.Status, x.Phase, x.StartedAt = "running", "fetch", now })
		s.importEvent(ctx, st, map[string]any{"phase": "fetch", "url": st.URL})

		fail := func(err error, status int, code string) (map[string]any, error) {
			end := time.Now().UnixMilli()
			var envelope map[string]any
			s.imports.mutate(st, func(x *importState) {
				x.Status, x.Phase, x.EndedAt = "error", "failed", end
				x.Error = map[string]any{"status": status, "code": code, "message": err.Error()}
				// Cap guidance (the owner report: the ErrTooManyBytes envelope
				// named neither the setting nor the flag): every total-cap
				// refusal — preflight projection or mid-stream crossing —
				// carries the same knob names the snapshot lane's guidance
				// already uses (routes_remoteimport.go's snapshot path).
				if errors.Is(err, importfmt.ErrTooManyBytes) {
					x.Error["guidance"] = fmt.Sprintf(
						"the import total-byte cap is %s (imports.max_total_mb in the config dir; the CLI overrides it per invocation with --max-total) — attachments past the remaining budget are skipped and recorded, result bytes over the cap are refused",
						units.Format(view.MaxTotalBytes))
				}
				envelope = x.Error
			})
			s.importEvent(ctx, st, map[string]any{"phase": "failed", "error": envelope})
			return map[string]any{"url": st.URL, "testrun": st.TestRunID, "error": code}, err
		}

		guard := netguard.New(netguard.Options{AllowPrivate: view.AllowPrivateHosts})
		client := guardedImportClient(guard, view.RequestTimeout, cred)
		opts := importfmt.Options{
			HTTPClient:         client,
			RequestTimeout:     view.RequestTimeout,
			MaxFileBytes:       view.MaxFileBytes,
			MaxTotalBytes:      view.MaxTotalBytes,
			MaxFiles:           maxFiles,
			MaxAttachmentBytes: gate,
			Concurrency:        view.Concurrency,
		}

		// Preflight sizing (add-streaming-import): what the transport can
		// know BEFORE any report body is fetched decides the caps — an
		// over-cap source refuses here, with the projected numbers, never
		// minutes into a download. Unknowns (a bare listing's sizes, an
		// unstreamed tar.gz's count) stay unknown — the mid-stream budget
		// caps remain the backstop.
		s.imports.mutate(st, func(x *importState) { x.Phase = "preflight" })
		s.importEvent(ctx, st, map[string]any{"phase": "preflight", "url": st.URL})
		est, eerr := importfmt.EstimateSource(ctx, st.URL, opts)
		if eerr != nil {
			if netguard.Refused(eerr) {
				return fail(eerr, 400, "ssrf-refused")
			}
			return fail(eerr, 502, "fetch-failed")
		}
		s.imports.mutate(st, func(x *importState) { x.Estimate = est })
		s.importEvent(ctx, st, map[string]any{"phase": "preflight", "estimate": est})
		if over := est.OverCap(opts.MaxFiles, opts.MaxTotalBytes); over != nil {
			return fail(over, 413, "cap-exceeded")
		}
		// SOFT total-cap proceed (the total-cap semantics change): the
		// projection is over the cap but the overage is attachment-shaped —
		// the import proceeds with attachment skipping (recorded, never
		// fatal); the preflight event narrates it so the job's timeline
		// carries the decision, not just the outcome.
		if note := est.OverCapNote(opts.MaxTotalBytes); note != "" {
			s.importEvent(ctx, st, map[string]any{"phase": "preflight", "warning": note})
		}

		// Live download progress (progress-surfacing fix): the budget
		// already calls back after every fetched file (Options.Progress —
		// the same hook the client-fetch lane's progressLine renders); the
		// in-memory state updates on every call (cheap, no DB write), so a
		// status poller sees it move between terminal states. The
		// import.progress SSE frame is the expensive half (one event_outbox
		// row), so it is throttled — at most once per progressEmitInterval
		// or every progressEmitFiles files, whichever comes first — a
		// 200,000-file import must not write 200,000 event rows.
		var lastEmit time.Time
		var lastEmitFiles int
		opts.Progress = func(files int, bytes int64, _ string) {
			s.imports.mutate(st, func(x *importState) { x.FilesFetched, x.BytesFetched = int64(files), bytes })
			now := time.Now()
			if files-lastEmitFiles < progressEmitFiles && now.Sub(lastEmit) < progressEmitInterval {
				return
			}
			lastEmit, lastEmitFiles = now, files
			s.importEvent(ctx, st, map[string]any{"phase": "fetch", "filesFetched": files, "bytesFetched": bytes})
		}

		// Open the location once; classify/import and (optionally) the
		// snapshot share the same fetched view, then Close. Zip locations
		// on range-serving hosts index through the central directory —
		// nothing stages (bounded disk throughout).
		loc, err := importfmt.OpenLocation(ctx, st.URL, opts)
		if err != nil {
			if netguard.Refused(err) {
				return fail(err, 400, "ssrf-refused")
			}
			return fail(err, 502, "fetch-failed")
		}
		defer loc.Close()
		// D5: the snapshot zips what the import actually fetched — attach
		// the recorder BEFORE any fetch (static report hosts are not
		// walkable; the recorded open set is the faithful file list).
		recorder := importfmt.NewRecorder()
		recorder.Attach(loc)

		s.imports.mutate(st, func(x *importState) { x.Phase = "classify" })
		var reg = importfmt.NewRegistry()
		var format importfmt.Format
		if body.Format != "" {
			f, ok := reg.Get(body.Format)
			if !ok {
				return fail(fmt.Errorf("unknown format %q (registered: %s)",
					body.Format, strings.Join(reg.IDs(), ", ")), 400, "unknown-format")
			}
			format = f
		} else {
			f, cerr := reg.Classify(ctx, loc)
			if cerr != nil {
				return fail(cerr, 422, "classification-failed")
			}
			format = f
		}
		s.imports.mutate(st, func(x *importState) { x.Format = format.ID() })
		s.importEvent(ctx, st, map[string]any{"phase": "classify", "format": format.ID()})

		// Ref resolution tiers (openspec add-remote-import-identity), in
		// priority order — only the late-binding lane (no run bound at
		// enqueue) resolves here: 1) explicit body ref, bound at enqueue;
		// 2) executor-derived job#buildOrder, probed from the classified
		// source BEFORE the stream (the synthesized executor.json rides a
		// LATE batch in every report family, so a per-batch peek would
		// miss it and an over-one-batch report would fall through to the
		// assigned ref before its executor ever lands); 3) server-assigned
		// UP-<8hex> from the normalized URL. The resolved ref rides every
		// ingest batch (resolve-or-create) and the returned-ref contract:
		// job status GET + the final done frame.
		var probeUnavailable []string
		if st.TestRunID == "" && st.Ref == "" {
			execRef, unavail := probeExecutorRef(ctx, format, loc, opts)
			probeUnavailable = unavail
			ref, tier := execRef, "executor"
			salted := false
			if ref == "" {
				ref, tier = assignedImportRef(st.URL), "assigned"
			} else if saltedRef := s.saltExecutorRef(ctx, st.Project, ref, st.URL, view.RefSaltURL); saltedRef != ref {
				// ref_salt_url collision split (steer): the executor tier
				// alone carries the URL hash — the salt rides every batch
				// and the returned-ref contract from here, so same-URL
				// re-imports converge on the salted ref.
				ref, salted = saltedRef, true
			}
			s.imports.mutate(st, func(x *importState) { x.Ref = ref })
			// Record the identity decision: the tier that won and — the
			// case an operator must be able to see — any executor source
			// that stayed UNREADABLE after the bounded retry (a transient
			// hiccup demoting tier 2 to the assigned ref means a healthy
			// re-import derives job#buildOrder and lands a second run).
			probe := map[string]any{"phase": "ref", "ref": ref, "tier": tier}
			if salted {
				probe["salted"] = true
			}
			if len(unavail) > 0 {
				probe["unavailable"] = unavail
			}
			s.importEvent(ctx, st, probe)
		}

		// Streaming import (add-streaming-import): the location walks ONCE
		// and lands in bounded batches through the SAME idempotent ingest
		// path as every other transport — memory bounded at one batch, the
		// run growing live in the UI (one import.progress frame per
		// batch), lifecycle=finished only after the last batch commits.
		s.imports.mutate(st, func(x *importState) { x.Phase = "import" })
		totals := map[string]int64{"imported": 0, "deduped": 0, "quarantined": 0}
		var lastBatchID string
		var ingestErr *ingest.APIError // a failed batch's envelope (surfaced verbatim)
		sink := func(bctx context.Context, b *importfmt.StreamBatch) error {
			org, _, oerr := s.db.ProjectOrg(bctx, st.Project)
			if oerr != nil {
				// Fail CLOSED (fix round): a store blip must not guess
				// tenancy — the batch refuses with the 503 envelope.
				ingestErr = &ingest.APIError{Status: 503, Code: "org-resolution-unavailable",
					Message: "the org for this import could not be resolved"}
				return errors.New(ingestErr.Message)
			}
			res, aerr := s.svc.IngestBatch(bctx, org, ingest.BatchRequest{
				Project: st.Project,
				// Late binding (project-scoped lane): TestRunID stays empty
				// until the FIRST batch resolves-or-creates the run; every
				// later batch binds by the resolved id. ExternalRef carries
				// the tier-resolved ref (all lanes — the run-scoped lane's
				// TestRunID wins the resolution order inside ingest anyway).
				// Live keeps the finish with THIS job (finish:false must be
				// able to leave the run live; a mid-stream implicit finish
				// would strand later batches against a finished run).
				TestRunID:   st.TestRunID,
				ExternalRef: st.Ref,
				Live:        true,
				Source:      importJobName(st.ID),
				Files:       b.Files,
				// Push-time space resolution (add-push-space-default): the
				// enqueue's explicit segment + pushing user ride every batch;
				// the resolution only fires on the FIRST batch that mints.
				Space:        st.Space,
				PusherUserID: st.PusherUserID,
			})
			if aerr != nil {
				ingestErr = aerr
				return errors.New(aerr.Message)
			}
			if st.TestRunID == "" && res.TestRunID != "" {
				// First-batch resolution is authoritative: the run id and
				// (for the assigned tier) the landed external_ref.
				s.imports.mutate(st, func(x *importState) {
					x.TestRunID = res.TestRunID
					if x.Ref == "" {
						x.Ref = res.ExternalRef
					}
				})
			}
			for _, f := range res.Files {
				switch f.Status {
				case ingest.OutcomeStored:
					totals["imported"]++
				case ingest.OutcomeNoop:
					totals["deduped"]++
				case ingest.OutcomeQuarantined:
					totals["quarantined"]++
				}
			}
			lastBatchID = res.BatchID
			snapshot := map[string]int64{"imported": totals["imported"],
				"deduped": totals["deduped"], "quarantined": totals["quarantined"]}
			// The RESULT dimension rides the batch frame + live state (the
			// progress line's meaning): the cumulative report's classified
			// result count, going exact as batches land.
			resultsSoFar := int64(0)
			if b.Report != nil {
				resultsSoFar = int64(b.Report.Results)
			}
			s.imports.mutate(st, func(x *importState) {
				x.BatchID = lastBatchID
				x.Counts = snapshot
				x.ResultsSoFar = resultsSoFar
			})
			s.importEvent(bctx, st, map[string]any{"phase": "batch", "batch": b.Index,
				"batchFiles": len(b.Files), "batchId": res.BatchID, "counts": snapshot,
				"results": resultsSoFar})
			return nil
		}
		streamCfg := importfmt.StreamConfig{
			BatchFiles: resolveRemoteImportBatchFiles(s.opt.RemoteImportBatchFiles),
		}
		out, ierr := importfmt.StreamFormat(ctx, format, loc, opts, streamCfg, nil, sink)
		if ierr != nil {
			// Mid-stream failure with ≥1 landed batch (locked-517 incident's
			// orphaned live run): finalize the run NOW with what landed — the
			// honest partial counts — instead of leaving it live until the 15-min
			// heartbeat auto-finish. The idempotent ingest makes the retry
			// converge on this same run anyway (same ref → resolve-or-create),
			// and a re-import of an UNCHANGED source re-finishes nothing (a
			// finished run accepts late batches; only CLOSED runs reject).
			// finish:false keeps the operator-owned contract: a multi-location
			// pipeline that opted out of job finishes stays live — its later
			// locations must be able to land batches. A run with ZERO landed
			// batches never existed (lastBatchID == "") — nothing to finalize.
			s.finalizeFailedImport(ctx, st, body, lastBatchID)
			if ingestErr != nil {
				return fail(errors.New(ingestErr.Message), ingestErr.Status, ingestErr.Code)
			}
			if netguard.Refused(ierr) {
				return fail(ierr, 400, "ssrf-refused")
			}
			return fail(ierr, 502, "import-failed")
		}
		out.SourceURL = st.URL
		out.Report.Format = format.ID()
		s.imports.mutate(st, func(x *importState) { x.Report = out.Report })
		s.importEvent(ctx, st, map[string]any{"phase": "import", "format": format.ID(),
			"files": out.Report.Files, "results": out.Report.Results,
			"attachments": out.Report.Attachments, "counts": totals})

		// Finish semantics: a URL import is a COMPLETE snapshot of the
		// source, so the run finishes by default (reason implicit-batch —
		// the same normative finish a project-level batch upload gets).
		// Ingests with an explicit TestRunID never auto-finish inside the
		// ingest layer, so the job owns the finish here; finish:false opts
		// out (multi-location pipelines that finish explicitly later). A
		// run closed mid-import is left alone — already terminal. A failed
		// finish degrades the job like a failed snapshot: the batch landed,
		// the state must say so.
		if body.Finish == nil || *body.Finish {
			s.imports.mutate(st, func(x *importState) { x.Phase = "finish" })
			if _, ferr := s.svc.FinishTestRun(ctx, orgOfImport(ctx, s, st.Project), st.Project, st.TestRunID, events.ReasonImplicitBatch, nil); ferr != nil && ferr.Status != http.StatusConflict {
				return fail(errors.New(ferr.Message), ferr.Status, "finish-failed")
			}
			s.imports.mutate(st, func(x *importState) { x.Finished = true })
			s.importEvent(ctx, st, map[string]any{"phase": "finish", "testrunId": st.TestRunID})
		}

		if body.IncludeReport {
			s.imports.mutate(st, func(x *importState) { x.Phase = "snapshot" })
			s.importEvent(ctx, st, map[string]any{"phase": "snapshot"})
			key, serr := s.snapshotLocation(ctx, loc, recorder, st.Project, st.TestRunID, view.MaxTotalBytes)
			if serr != nil {
				// The import itself landed; a failed snapshot degrades the
				// run (warning + error state), it never discards the batch.
				return fail(serr, 422, "snapshot-failed")
			}
			s.imports.mutate(st, func(x *importState) { x.Snapshot = key })
			s.importEvent(ctx, st, map[string]any{"phase": "snapshot", "snapshot": key})
		}

		end := time.Now().UnixMilli()
		s.imports.mutate(st, func(x *importState) { x.Status, x.Phase, x.EndedAt = "done", "done", end })
		final := st.finalPayload()
		s.importEvent(ctx, st, final)
		summary := map[string]any{
			"url": st.URL, "format": st.Format, "testrun": st.TestRunID, "ref": st.Ref,
			"batchId": lastBatchID, "counts": totals,
			"results": out.Report.Results, "files": out.Report.Files,
			"skipped_attachments":      len(out.Report.SkippedAttachments),
			"skipped_attachment_bytes": out.Report.SkippedAttachmentBytes(),
			"warnings":                 len(out.Report.Warnings),
			"snapshot":                 st.Snapshot,
			"finished":                 st.Finished,
		}
		if len(probeUnavailable) > 0 {
			summary["probe_unavailable"] = probeUnavailable
		}
		return summary, nil
	}
}

// finalizeFailedImport closes a failed import's run when batches landed:
// lifecycle=finished with reason implicit-batch (the same reason the
// success path's job-owned finish uses — FinishTestRun validates a fixed
// reason enum; the job's error envelope stays the honest failure signal,
// the run's counts the honest landed-so-far view). No-ops when no batch
// landed (the late-binding lane's run never existed), when the job opted
// out of finishing (finish:false — the operator owns the finish), or when
// the run is already terminal (finished → idempotent; closed → conflict;
// both ignored). A finish failure logs and leaves the run live — the
// heartbeat auto-finish remains the backstop; the import's error verdict
// must not depend on it.
func (s *Server) finalizeFailedImport(ctx context.Context, st *importState, body remoteImportBody, lastBatchID string) {
	if lastBatchID == "" || st.TestRunID == "" {
		return // zero batches: nothing landed, nothing to finalize
	}
	if body.Finish != nil && !*body.Finish {
		return // finish:false — the operator-owned contract stays live
	}
	if _, ferr := s.svc.FinishTestRun(ctx, orgOfImport(ctx, s, st.Project), st.Project, st.TestRunID, events.ReasonImplicitBatch, nil); ferr != nil {
		if ferr.Status != http.StatusConflict {
			slog.Warn("failed import: run finalize failed — heartbeat auto-finish remains the backstop",
				"job", st.ID, "testrunId", st.TestRunID, "err", ferr.Message)
			return
		}
	}
	s.imports.mutate(st, func(x *importState) { x.Finished = true })
	s.importEvent(ctx, st, map[string]any{"phase": "finish", "testrunId": st.TestRunID,
		"on": "import-failure"})
}

// finalPayload is the phase=done SSE frame body (the ImportReport plus
// the ingest counts — spec: imported/deduped/skipped/warnings — and the
// resolved-or-assigned ref, the returned-ref contract).
func (st *importState) finalPayload() map[string]any {
	payload := map[string]any{
		"phase": "done", "job": st.ID, "url": st.URL, "format": st.Format,
		"ref":       st.Ref,
		"testrunId": st.TestRunID, "batchId": st.BatchID, "counts": st.Counts,
	}
	if st.Finished {
		payload["finished"] = true
	}
	if st.Report != nil {
		payload["report"] = st.Report
	}
	if st.Snapshot != "" {
		payload["snapshot"] = st.Snapshot
	}
	return payload
}

// importEvent writes one import.progress row into the event outbox (SSE
// delivery via the live manager's tail). Best-effort: a failed event
// write must never fail the import.
func (s *Server) importEvent(ctx context.Context, st *importState, payload map[string]any) {
	payload["job"] = st.ID
	e := events.New(importProgressEvent, st.Project, st.TestRunID, payload)
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	_, _ = s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO event_outbox (id, event_type, project_id, testrun_id, actor, payload, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`),
		e.ID, e.Type, e.ProjectID, e.TestRunID, e.Actor, raw, e.CreatedAt)
}

// handleRemoteImportStatus answers the job state: in-memory while this
// process owns it, the DB lease row (running / interrupted) and the
// job.run audit row (terminal summary) after a restart.
func (s *Server) handleRemoteImportStatus(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// Ownership binding: a job id is global, but this route is
	// project/testRun-scoped — resolve the {ref} and refuse (404, the
	// same envelope as an unknown id, so the route is no existence
	// oracle) any job this (project, run) does not own. Without it any
	// imports:write key could read any deployment job's state by id.
	testRunID, _, rerr := s.importTargetRun(r.Context(), project, r.PathValue("testRun"))
	if rerr != nil {
		s.writeErr(w, rerr)
		return
	}
	id := r.PathValue("id")
	if st, ok := s.imports.get(id); ok {
		if st.Project != project || st.TestRunID != testRunID {
			s.importJobUnknown(w, id)
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"data": st})
		return
	}
	// The durable fallbacks are bound the same way: the accepted audit
	// row written at enqueue records the (project, testrun) ownership.
	if !s.importJobBound(r.Context(), id, project, testRunID) {
		s.importJobUnknown(w, id)
		return
	}
	s.writeImportJobDurable(w, r, id)
}

// handleProjectImportStatus is the project-scoped status route (the
// late-binding lane): the run id is not knowable before the first batch
// resolves it, so ownership binds by PROJECT only — the same 404
// anti-oracle envelope on mismatch, the same durable fallbacks. While
// THIS process owns the job in memory, the run-scoped route serves it
// too once the run resolves; after a restart only this route answers —
// the durable ownership record is the enqueue audit row, whose testrun
// stays empty on this lane (written before the run exists), so the
// run-scoped route's binding check 404s there.
func (s *Server) handleProjectImportStatus(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	// The same auto-create-aware gate as the enqueue (openspec
	// add-project-create): between enqueue and the first batch the project
	// row may not exist yet — a status poll in that window must answer the
	// job, not a project 404.
	if aerr := s.requireProjectAutoCreate(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	id := r.PathValue("id")
	if st, ok := s.imports.get(id); ok {
		if st.Project != project {
			s.importJobUnknown(w, id)
			return
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"data": st})
		return
	}
	if !s.importJobBoundToProject(r.Context(), id, project) {
		s.importJobUnknown(w, id)
		return
	}
	s.writeImportJobDurable(w, r, id)
}

// writeImportJobDurable answers a job id that is no longer in memory
// from the durable rows: the jobs-table lease row (running /
// interrupted) and, once that row is pruned, the job.run audit record
// (done / error — a failed import must keep answering failed).
func (s *Server) writeImportJobDurable(w http.ResponseWriter, r *http.Request, id string) {
	var (
		leaseUntil  int64
		lastOutcome string
		lastRunAt   sql.NullInt64
	)
	err := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
		`SELECT lease_until, last_outcome, last_run_at FROM jobs WHERE name = ?`),
		importJobName(id)).Scan(&leaseUntil, &lastOutcome, &lastRunAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		// Terminal rows may already be pruned: the audit row is the last
		// durable record of a completed run. recordRun writes {"error":…}
		// for FAILED runs and the full outcome:ok summary for done ones —
		// after the jobs-row prune this row is all that's left, and a
		// failed import must keep answering failed, never "done".
		var summary string
		aerr := s.db.Read.QueryRowContext(r.Context(), s.db.Rebind(
			`SELECT new_value FROM audit_log WHERE action = 'job.run' AND target = ?
			 ORDER BY created_at DESC LIMIT 1`), importJobName(id)).Scan(&summary)
		if aerr == nil {
			status := "done"
			var probe map[string]any
			if json.Unmarshal([]byte(summary), &probe) != nil {
				status = "error" // unparseable record: never certify done
			} else if _, hasErr := probe["error"]; hasErr {
				status = "error"
			}
			s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
				"id": id, "status": status, "source": "audit", "summary": json.RawMessage(summary)}})
			return
		}
		s.importJobUnknown(w, id)
	case err != nil:
		s.writeErr(w, &ingest.APIError{Status: 500, Code: "internal", Message: "job row read failed"})
	default:
		state := map[string]any{"id": id, "source": "jobs-table"}
		switch {
		case lastOutcome == "ok":
			state["status"] = "done"
		case lastOutcome == "error":
			state["status"] = "error"
		case leaseUntil > time.Now().UnixMilli():
			state["status"] = "running" // leased elsewhere or mid-handover
		default:
			// An unleased row with no outcome: the run was interrupted
			// (crash / restart). Idempotency (D6) makes a re-POST safe.
			state["status"] = "interrupted"
			state["guidance"] = "the import was interrupted before completing — re-POST the request; the idempotent pipeline dedupes already-landed files"
		}
		if lastRunAt.Valid {
			state["lastRunAt"] = lastRunAt.Int64
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"data": state})
	}
}

// importJobUnknown is the 404 envelope for unknown AND unbound job ids —
// deliberately identical wording so a mismatching (project, run) learns
// nothing beyond "not here".
func (s *Server) importJobUnknown(w http.ResponseWriter, id string) {
	s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "import-job-unknown",
		Message: "no remote-import job " + id + " on this deployment"})
}

// importJobBound checks the durable ownership record for a job id: the
// remote-import.accepted audit row written at enqueue time carries the
// (project, testrun) the job was created for. No row, no match → false.
func (s *Server) importJobBound(ctx context.Context, id, project, testRunID string) bool {
	after := s.importJobAfter(ctx, id)
	if after == nil {
		return false
	}
	return after.Project == project && after.TestRun == testRunID
}

// importJobBoundToProject is the project-only binding (the
// late-binding lane: the audit row is written before the run exists, so
// its testrun stays empty — the project route must still own the job).
func (s *Server) importJobBoundToProject(ctx context.Context, id, project string) bool {
	after := s.importJobAfter(ctx, id)
	if after == nil {
		return false
	}
	return after.Project == project
}

// importJobAfter reads the enqueue audit row's ownership record, nil
// when absent or unparseable.
func (s *Server) importJobAfter(ctx context.Context, id string) *struct {
	Project string `json:"project"`
	TestRun string `json:"testrun"`
} {
	var after string
	err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT new_value FROM audit_log WHERE action = ? AND target = ?
			 ORDER BY created_at DESC LIMIT 1`),
		auditImportAccepted, "job:"+importJobName(id)).Scan(&after)
	if err != nil {
		return nil
	}
	var bind struct {
		Project string `json:"project"`
		TestRun string `json:"testrun"`
	}
	if json.Unmarshal([]byte(after), &bind) != nil {
		return nil
	}
	return &bind
}

// normalizeImportURL canonicalizes a source URL for identity hashing
// (the recorded decision, openspec add-remote-import-identity):
//
//   - scheme + host lowercased (hosts are case-insensitive);
//   - default ports dropped (:80 for http, :443 for https — explicit
//     defaults are the same destination);
//   - non-default ports KEPT;
//   - path as-is, case-sensitive, no trailing-slash folding (/42/ and
//     /42 are different artifacts — a report dir and a report file);
//   - query re-encoded with sorted keys AND sorted values (parameter
//     order is not identity; a mirror serving the same artifact with
//     reordered params converges);
//   - fragment dropped (never sent on the wire);
//   - user info already refused at validation.
//
// The output feeds sha256; it is never persisted as-is.
func normalizeImportURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL // unreachable here (validated absolute http(s) at enqueue)
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if port := u.Port(); port != "" &&
		((scheme != "http" || port != "80") && (scheme != "https" || port != "443")) {
		host = net.JoinHostPort(host, port)
	}
	u.Scheme, u.Host, u.User, u.Fragment = scheme, host, nil, ""
	if u.RawQuery != "" {
		q := u.Query()
		for k := range q {
			sort.Strings(q[k])
		}
		u.RawQuery = q.Encode() // Encode orders the keys
	}
	return u.String()
}

// urlRefHash is the URL identity hash — the first 8 hex of sha256 over
// the normalized URL. One hash backs both ref provenance marks: the
// tier-3 UP-<8hex> assignment and (behind the ref_salt_url knob) the
// executor-ref salt, so a salted tier-2 ref and the UP- ref of the same
// URL visibly derive from the same source.
func urlRefHash(rawURL string) string {
	sum := sha256.Sum256([]byte(normalizeImportURL(rawURL)))
	return hex.EncodeToString(sum[:4])
}

// assignedImportRef mints the tier-3 identity: UP-<8hex>, deterministic
// by the normalized URL — re-imports of the same URL converge on one run
// with no caller action, and short enough to carry in CI output. The UP-
// prefix marks server-assigned provenance; it is a convention, not a
// reserved namespace (refs stay opaque strings — a CI may legitimately
// mint its own UP-… ref).
func assignedImportRef(rawURL string) string {
	return "UP-" + urlRefHash(rawURL)
}

// refSaltSettingKey is the per-project project_settings key overriding
// the global [imports] ref_salt_url (project > global). Read through the
// EXISTING settings GET seam (query.Service.ListProjectSettings) — the
// settings plane itself belongs to the virtual-projects lane; when that
// lane registers the key in the effective-settings registry, this read
// composes unchanged (single seam point by design).
const refSaltSettingKey = "imports.ref_salt_url"

// refSaltEnabled resolves the executor-ref salt knob: a per-project
// project_settings row (JSON bool) wins over the global boot value.
// Best-effort by contract — identity resolution must not fail on a
// settings hiccup: an unreadable plane or a malformed row falls back to
// the global value.
func (s *Server) refSaltEnabled(ctx context.Context, project string, global bool) bool {
	if s.q == nil {
		return global
	}
	entries, aerr := s.q.ListProjectSettings(ctx, orgOfImport(ctx, s, project), project)
	if aerr != nil {
		return global
	}
	for _, e := range entries {
		if e.Key != refSaltSettingKey {
			continue
		}
		var v bool
		if json.Unmarshal(e.Value, &v) == nil {
			return v
		}
		return global // malformed value: the global knob stands
	}
	return global
}

// saltExecutorRef applies the ref_salt_url collision split to an
// executor-derived ref: '<job>#<order>' → '<job>#<order>@<8hex>', the
// 8hex being the normalized-URL hash (urlRefHash). Same-URL re-imports
// still converge (same hash); two branch jobs sharing buildName and
// buildOrder but publishing at different URLs get distinct runs. Only
// the executor tier is salted — explicit refs and UP- assignments pass
// through unchanged (UP- already carries the URL hash).
func (s *Server) saltExecutorRef(ctx context.Context, project, execRef, rawURL string, global bool) string {
	if execRef == "" || !s.refSaltEnabled(ctx, project, global) {
		return execRef
	}
	return execRef + "@" + urlRefHash(rawURL)
}

// probeExecutorRef reads the executor context the classified format
// synthesizes into executor.json — BEFORE the stream starts (tier-2
// identity, job#buildOrder, the ingest default). It mirrors the
// synthesis sites (internal/importfmt results.go / report.go /
// allure3.go):
//
//   - allure-results: the results dir's own executor.json (root);
//   - allure2-report: widgets/executor.json, or widgets/executors.json
//     (the array form — latest buildOrder wins);
//   - allure3-report: the index.html options block's executor member
//     (parsed by importfmt's own shell parser — a REAL shell carries
//     template HTML after the options object, so only the stream's
//     decoder-style one-value parse is correct);
//   - junit: no executor context — absent by construction.
//
// The probe matters because those synthesized files ride a LATE batch
// in every report family (allure2 emits widgets after every case file)
// — a report over one batch would otherwise resolve against a later
// executor it never saw. Best-effort by contract: missing, unreadable
// or parsable-but-refless (no buildName+buildOrder) sources read as
// absent ("" → tier 3); the import's own warnings cover genuinely
// unavailable sources, and both sides read the same paths under the
// same MaxFileBytes cap, so a gated-oversize executor reads absent on
// both paths alike.
//
// A MISSING source (a definitive 404) is absent at once — but a merely
// UNAVAILABLE one (5xx, timeout, reset) gets ONE bounded retry, and
// paths that stay unavailable are reported back: a transient hiccup
// must not silently demote an executor-bearing source to the assigned
// tier, because a healthy re-import would then derive job#buildOrder
// and converge on a DIFFERENT run — two runs for one source. The
// caller records the demotion when it happens (the stream warns on the
// same missing/unavailable distinction — this mirrors it).
func probeExecutorRef(ctx context.Context, format importfmt.Format, loc *importfmt.Location,
	opts importfmt.Options) (ref string, unavailable []string) {
	read := func(p string) (data []byte, unavail bool) {
		data, err := loc.ReadFile(ctx, p, opts.MaxFileBytes)
		if err == nil {
			return data, false
		}
		if probeFileMissing(err) {
			return nil, false // genuinely absent: not a hiccup, no retry
		}
		// Unavailable: one bounded retry, then report the path unreadable.
		if ctx.Err() == nil {
			select {
			case <-ctx.Done():
			case <-time.After(probeRetryPause):
				if data, err = loc.ReadFile(ctx, p, opts.MaxFileBytes); err == nil {
					return data, false
				}
				if probeFileMissing(err) {
					// e.g. 404 after a 500: absent after all (a re-published
					// location that dropped the file between attempts).
					return nil, false
				}
			}
		}
		return nil, true
	}
	refOf := func(data []byte) string {
		if len(data) == 0 {
			return ""
		}
		_, ref, _ := ingest.ParseExecutor(data)
		return ref
	}
	switch format.ID() {
	case importfmt.IDAllureResults:
		data, unavail := read("executor.json")
		if unavail {
			return "", []string{"executor.json"}
		}
		return refOf(data), nil
	case importfmt.IDAllure2Report:
		data, unavail := read("widgets/executor.json")
		if unavail {
			unavailable = append(unavailable, "widgets/executor.json")
		} else if ref := refOf(data); ref != "" {
			return ref, unavailable
		}
		raw, unavail2 := read("widgets/executors.json")
		if unavail2 {
			unavailable = append(unavailable, "widgets/executors.json")
		}
		var list []json.RawMessage
		if len(raw) == 0 || json.Unmarshal(raw, &list) != nil {
			return "", unavailable
		}
		best, order := -1, int64(-1)
		for i, e := range list {
			var ex struct {
				BuildOrder int64 `json:"buildOrder"`
			}
			if json.Unmarshal(e, &ex) == nil && ex.BuildOrder > order {
				best, order = i, ex.BuildOrder
			}
		}
		if best < 0 {
			return "", unavailable
		}
		return refOf(list[best]), unavailable
	case importfmt.IDAllure3Report:
		html, unavail := read("index.html")
		if unavail {
			return "", []string{"index.html"}
		}
		// The stream's own parser, exported for exactly this use: real
		// shells carry trailing template HTML, so the decode is one JSON
		// VALUE from the opening brace — never the whole tail.
		execRaw, ok := importfmt.ParseA3ShellExecutor(html)
		if !ok {
			return "", nil
		}
		if exec := strings.TrimSpace(string(execRaw)); len(exec) <= 2 || exec == "null" {
			return "", nil // absent / empty object / null carries nothing
		}
		return refOf(execRaw), nil
	default:
		return "", nil
	}
}

// probeFileMissing mirrors importfmt's missing/unavailable distinction
// (its isMissing): a FetchError marked NotFound is a definitive absence;
// any other failure — transport errors, 5xx — reads unavailable.
func probeFileMissing(err error) bool {
	var fe *importfmt.FetchError
	return errors.As(err, &fe) && fe.NotFound
}

// probeRetryPause is the pause before a probe's single retry of an
// UNAVAILABLE (not missing) executor source — long enough for a
// transient 5xx blip to clear, short enough not to matter at job start.
const probeRetryPause = 500 * time.Millisecond

// handleRemoteImportSnapshot is the client-side --include-report lane:
// the CLI fetched the location itself (no server-side fetch) and streams
// the zip here; the handler runs the same staging → blob → registry →
// property path the server job uses.
func (s *Server) handleRemoteImportSnapshot(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	if aerr := s.requireProject(r, project); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	testRunID, lifecycle, aerr := s.importTargetRun(r.Context(), project, r.PathValue("testRun"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if lifecycle == "closed" {
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "testrun-closed",
			Message: "testrun " + r.PathValue("testRun") + " is closed"})
		return
	}
	view, _ := s.importsView()
	key, hash, size, err := s.registerReportSnapshot(r.Context(), r.Body, project, testRunID, view.MaxTotalBytes)
	if err != nil {
		if errors.Is(err, errSnapshotTooLarge) {
			s.writeJSON(w, 413, &ingest.APIError{Status: 413, Code: "snapshot-too-large",
				Message:  err.Error(),
				Guidance: fmt.Sprintf("the report snapshot cap is %s (imports.max_total_mb)", units.Format(view.MaxTotalBytes))})
			return
		}
		if errors.Is(err, errSnapshotEmpty) {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "snapshot-empty",
				Message: "the snapshot body is empty — send the zipped location as the request body"})
			return
		}
		s.writeJSON(w, 500, &ingest.APIError{Status: 500, Code: "snapshot-store-failed", Message: err.Error()})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actorOf(r), Action: auditImportSnapshot, Target: key,
		After: map[string]any{"testrun": testRunID, "project": project, "hash": hash, "size": size},
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": map[string]any{
		"testrunId": testRunID, "snapshot": key, "hash": hash, "size": size,
		"reportUrl": "/testruns/" + url.PathEscape(testRunID) + "/report/"}})
}

// Snapshot errors (typed for the handler mapping).
var (
	errSnapshotTooLarge = errors.New("remote-import: report snapshot exceeds the size cap")
	errSnapshotEmpty    = errors.New("remote-import: report snapshot body is empty")
)

// snapshotVersionRetries bounds the uq_upload_files_version retry loop
// (concurrent same-run snapshots racing on MAX(version)+1).
const snapshotVersionRetries = 8

// snapshotUniqueViolation reports a unique-index violation across the
// supported engines (SQLite / Postgres phrasing).
func snapshotUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint") || // SQLite
		strings.Contains(msg, "duplicate key") || // Postgres
		strings.Contains(msg, "23505") // SQLSTATE unique_violation
}

// registerReportSnapshot lands one report-snapshot zip: spool to a temp
// file while hashing (bounded by cap — never silently truncated), promote
// into the content-addressed blob store, register the ownership row in
// upload_files for THIS testRun, and link the report_snapshot property
// (the add-ui-refactor D0 seam; the viewer serves this artifact at the
// run's report URL once linked).
func (s *Server) registerReportSnapshot(ctx context.Context, body io.Reader, project, testRunID string,
	cap int64) (key, hash string, size int64, err error) {
	tmp, terr := os.CreateTemp("", "testorama-report-snapshot-*.zip")
	if terr != nil {
		return "", "", 0, terr
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()
	h := sha256.New()
	size, cerr := io.Copy(io.MultiWriter(tmp, h), io.LimitReader(body, cap+1))
	if cerr != nil {
		return "", "", 0, cerr
	}
	if size == 0 {
		return "", "", 0, errSnapshotEmpty
	}
	if size > cap {
		return "", "", 0, fmt.Errorf("%w (%s > %s)", errSnapshotTooLarge, units.Format(size), units.Format(cap))
	}
	if _, serr := tmp.Seek(0, io.SeekStart); serr != nil {
		return "", "", 0, serr
	}
	hash = hex.EncodeToString(h.Sum(nil))
	// ORG-STAMPED BLOB KEY (add-audit-fixes-3 finding 3): the importing
	// project's org owns the snapshot object — never the schema default.
	// Two orgs importing byte-identical archives must NOT share one
	// default-org blob: the shared object couples their GC purges (one
	// org's run delete would starve the other's live report). The
	// detached job legs resolve through orgOfImport (request stamp, then
	// the project chain); an unresolvable project (deleted mid-import)
	// keeps the legacy default-org key rather than an empty-org one.
	org := orgOfImport(ctx, s, project)
	blobOrg := org
	if blobOrg == "" {
		blobOrg = model.DefaultOrgID
	}
	key = storage.BlobKey(blobOrg, hash)
	// ONE plain write, no presence probe: the snapshot keeps no ledger row
	// (its upload_files row is not a blobledger.Referrer), so the
	// ledger-aware door has nothing to ask (fix-storage-trust-registered-
	// blobs, ruling 9).
	obj, perr := s.store.Put(ctx, key, tmp)
	if perr != nil {
		return "", "", 0, perr
	}
	now := time.Now().UnixMilli()
	batchID := ids.New()
	q := func(sqlStr string) string { return s.db.Rebind(sqlStr) }
	if _, ierr := s.db.Write.ExecContext(ctx, q(
		`INSERT INTO upload_batches (id, org_id, project_id, testrun_id, live, transform_skipped, created_at, completed_at)
		 VALUES (?, ?, ?, ?, 0, 0, ?, ?)`), batchID, blobOrg, project, testRunID, now, now); ierr != nil {
		return "", "", 0, fmt.Errorf("snapshot batch row: %w", ierr)
	}
	// Version assignment: MAX(version)+1 then INSERT races when two
	// snapshots for the same run land concurrently (uq_upload_files_version
	// fails the loser with a 500). Re-read the ceiling and retry the
	// insert bounded — the winner's row is visible by the time the unique
	// violation surfaces, so MAX+1 moves past it and the retry succeeds.
	// optimize-db-schema: the ceiling reads LANDED rows only
	// (status != 'noop') so it seeks the partial uq_upload_files_version
	// (ix_upload_files_latest was dropped as redundant). Same number by
	// construction — a noop shadow carries its anchor row's version
	// (stagedFile.registryVersion, the only noop writer), so the non-noop
	// ceiling IS the all-rows ceiling; this also matches the main ingest
	// path's version allocation (latestRegistryTx reads non-noop only).
	nextVersion := func() int64 {
		var v int64
		if err := s.db.Read.QueryRowContext(ctx, q(
			`SELECT COALESCE(MAX(version), 0) + 1 FROM upload_files WHERE testrun_id = ? AND filename = ? AND status != 'noop'`),
			testRunID, "report-snapshot.zip").Scan(&v); err != nil {
			return 1
		}
		return v
	}
	version := nextVersion()
	for attempt := 0; ; attempt++ {
		_, ierr := s.db.Write.ExecContext(ctx, q(
			`INSERT INTO upload_files (id, org_id, batch_id, testrun_id, project_id, filename, version,
			 content_hash, size, storage_key, status, detail, created_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'stored', 'report snapshot (remote import)', ?)`),
			ids.New(), blobOrg, batchID, testRunID, project, "report-snapshot.zip", version,
			hash, size, key, now)
		if ierr == nil {
			break
		}
		if !snapshotUniqueViolation(ierr) || attempt >= snapshotVersionRetries {
			return "", "", 0, fmt.Errorf("snapshot registry row: %w", ierr)
		}
		version = nextVersion()
	}
	if _, ierr := s.db.Write.ExecContext(ctx, q(
		`INSERT INTO testrun_properties (testrun_id, key, value, source, num_value)
		 VALUES (?, ?, ?, 'import', ?)
		 ON CONFLICT (testrun_id, key, source) DO UPDATE SET value = excluded.value, num_value = excluded.num_value`),
		testRunID, reports.ReportSnapshotProp, key, model.PropNumProjection(key)); ierr != nil {
		return "", "", 0, fmt.Errorf("snapshot property link: %w", ierr)
	}
	return key, hash, obj.Size, nil
}

// snapshotLocation zips the fetched location — exactly the paths the
// import OPENED (the recorder's set: walkable transports yield the whole
// tree, static hosts the report vocabulary the import exercised) — through
// the same registerReportSnapshot staging path. The zip is bounded by cap
// (over → typed error, never a silent truncation). Paths that vanish
// between import and snapshot are skipped with the entry recorded in the
// returned warnings (a re-published location mid-import).
func (s *Server) snapshotLocation(ctx context.Context, loc *importfmt.Location, recorder *importfmt.Recorder,
	project, testRunID string, cap int64) (string, error) {
	paths := recorder.Paths()
	if len(paths) == 0 {
		return "", errors.New("remote-import: nothing was fetched to snapshot")
	}
	// The location's root document (a published report's index.html) is
	// read by classification as a bounded prefix, not through the
	// transport — probe it explicitly so the snapshot zip is the BROWSABLE
	// report (D5), not just the data files. Absent root: skipped quietly.
	if rc, _, oerr := loc.OpenFile(ctx, "index.html"); oerr == nil {
		_ = rc.Close()
		paths = append([]string{"index.html"}, paths...)
	}
	pr, pw := io.Pipe()
	zw := zip.NewWriter(pw)
	go func() {
		var zipErr error
		for _, p := range paths {
			rc, _, oerr := loc.OpenFile(ctx, p)
			if oerr != nil {
				continue // vanished between import and snapshot: skip, not fail
			}
			w, cerr := zw.Create(p)
			if cerr != nil {
				_ = rc.Close()
				zipErr = cerr
				break
			}
			if _, cerr = io.Copy(w, rc); cerr != nil {
				_ = rc.Close()
				zipErr = cerr
				break
			}
			_ = rc.Close()
		}
		if zerr := zw.Close(); zipErr == nil && zerr != nil {
			zipErr = zerr
		}
		_ = pw.CloseWithError(zipErr)
	}()
	key, _, _, err := s.registerReportSnapshot(ctx, pr, project, testRunID, cap)
	if err != nil {
		// Abort the pipe NOW: an over-cap (or otherwise failed)
		// registration stops reading, and the copying goroutine blocked
		// on a full pipe with no reader would stay stranded until process
		// death — an over-cap snapshot on a big location is exactly that
		// shape. CloseWithError fails its next write and unwinds it.
		_ = pr.CloseWithError(err)
		return "", err
	}
	return key, nil
}

// pruneImportJobRows bounds the jobs-table rows imports leave behind:
// rows older than the retention window (terminal or expired-lease) go.
func (s *Server) pruneImportJobRows(ctx context.Context) {
	_, _ = s.db.Write.ExecContext(ctx, s.db.Rebind(
		`DELETE FROM jobs WHERE name LIKE 'remote-import:%' AND last_run_at < ?`),
		time.Now().Add(-importJobRowRetention).UnixMilli())
}

// orgOfImport resolves the org for the remote-import plane's detached
// job contexts: the project chain (the import owns its project for the
// job's lifetime). Falls back to the request stamp when one rides the
// ctx (the synchronous legs).
func orgOfImport(ctx context.Context, s *Server, project string) string {
	if org := auth.OrgFromContext(ctx); org != "" {
		return org
	}
	if org, _, err := s.db.ProjectOrg(ctx, project); err == nil && org != "" {
		return org
	}
	return ""
}
