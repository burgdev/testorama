package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/storage"
)

// handleProjectUpload is the canonical default path (spec 02): batch upload
// that auto-resolves the testRun by external_ref and auto-finishes it unless
// ?live=1.
func (s *Server) handleProjectUpload(w http.ResponseWriter, r *http.Request) {
	s.limited(func(w http.ResponseWriter, r *http.Request) {
		project := r.PathValue("project")
		files, form, ok := s.decodeUpload(w, r)
		if !ok {
			return
		}
		res, err := s.svc.IngestBatch(r.Context(), s.org(r), ingest.BatchRequest{
			Project:     project,
			ExternalRef: form.testRunRef,
			Title:       form.title,
			Live:        r.URL.Query().Get("live") == "1",
			Files:       files,
			Executor:    executorHeader(r),
			Lease:       leaseHeader(r),
		})
		if err != nil {
			s.writeErr(w, err)
			return
		}
		s.writeJSON(w, http.StatusOK, res)
	})(w, r)
}

// handleTestRunUpload serves live transports (explicit testRun id).
func (s *Server) handleTestRunUpload(w http.ResponseWriter, r *http.Request) {
	s.limited(func(w http.ResponseWriter, r *http.Request) {
		project := r.PathValue("project")
		testRun := r.PathValue("testRun")
		files, _, ok := s.decodeUpload(w, r)
		if !ok {
			return
		}
		res, err := s.svc.IngestBatch(r.Context(), s.org(r), ingest.BatchRequest{
			Project:   project,
			TestRunID: testRun,
			Files:     files,
			Executor:  executorHeader(r),
			Lease:     leaseHeader(r),
		})
		if err != nil {
			s.writeErr(w, err)
			return
		}
		s.writeJSON(w, http.StatusOK, res)
	})(w, r)
}

// handleResultPost is the per-result lane (live): one/many result JSONs.
// The executor header rides the same way — a result-only lane can be a
// wrapper's only transport, and any batch may be its first.
func (s *Server) handleResultPost(w http.ResponseWriter, r *http.Request) {
	s.limited(func(w http.ResponseWriter, r *http.Request) {
		project := r.PathValue("project")
		testRun := r.PathValue("testRun")
		files, _, ok := s.decodeUpload(w, r)
		if !ok {
			return
		}
		res, err := s.svc.IngestBatch(r.Context(), s.org(r), ingest.BatchRequest{
			Project:   project,
			TestRunID: testRun,
			Files:     files,
			Executor:  executorHeader(r),
			Lease:     leaseHeader(r),
		})
		if err != nil {
			s.writeErr(w, err)
			return
		}
		s.writeJSON(w, http.StatusOK, res)
	})(w, r)
}

// handleTestRunCreate is the explicit testRun create (external_ref required).
// Idempotent: a re-create of the same (project, external_ref) answers 200
// with the existing testRun, not 201. The body may carry the WRAPPER's
// executor context — it lands on the testRun AT CREATION, before any test
// results import, so every finish path inherits it.
func (s *Server) handleTestRunCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		ExternalRef string          `json:"external_ref"`
		Title       string          `json:"title"`
		Executor    json.RawMessage `json:"executor"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	view, created, err := s.svc.CreateTestRun(r.Context(), s.org(r), r.PathValue("project"), body.ExternalRef, body.Title, body.Executor)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if created {
		s.writeJSON(w, http.StatusCreated, view)
	} else {
		s.writeJSON(w, http.StatusOK, view)
	}
}

// leaseHeader reads the upload-lease handshake flag off an upload
// request (openspec add-upload-lease): X-Testrun-Lease: 1 says this
// batch opens-or-refreshes the resolved run's lease in its own
// transaction — the uploader session's per-batch refresh.
func leaseHeader(r *http.Request) bool { return r.Header.Get("X-Testrun-Lease") == "1" }

// executorHeader reads the wrapper's executor context off an upload
// request: zip POSTs carry no form fields, so X-Testrun-Executor (the JSON
// executor object) is the transport-independent carrier — it lands on the
// testRun at arrival in ANY batch (first batch included, where the batch
// itself creates the run).
func executorHeader(r *http.Request) json.RawMessage {
	return json.RawMessage(r.Header.Get("X-Testrun-Executor"))
}

// handleFinish is the explicit finish (agents finish on CI step end). The
// body is {executor?, status?} per spec 02: status is an informational
// agent hint — NOT finish_reason (the verdict is derived normatively, so it
// is accepted and ignored) — while executor context is stored on the
// testRun. An optional finish_reason must be in the normative enum.
func (s *Server) handleFinish(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Executor     json.RawMessage `json:"executor"`
		Status       string          `json:"status"`        // informational; ignored (spec 02: not finish_reason)
		FinishReason string          `json:"finish_reason"` // optional; validated against the enum
	}
	_ = body.Status
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil &&
		!errors.Is(err, io.EOF) {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	view, err := s.svc.FinishTestRun(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"),
		body.FinishReason, body.Executor)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, view)
}

// handleClose moves a testRun to closed (API action; uploads then 409+quarantine).
func (s *Server) handleClose(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.CloseTestRun(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("testRun"))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, view)
}

// handleBatchStatus reports per-file outcomes of a batch (agent acks).
func (s *Server) handleBatchStatus(w http.ResponseWriter, r *http.Request) {
	view, err := s.svc.BatchView(r.Context(), s.org(r), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if view == nil {
		// INV-1A (add-invariants-fixes): the unified upload-not-found
		// refusal. Byte-identical to the auth middleware's
		// ResolveUploadProject refusal (writeAuthErr's map encoding — both
		// ride json.Encoder, so key order and the trailing newline match):
		// a foreign-batch 404 and an unknown-batch 404 must never differ by
		// bytes, or the pair is a batch-existence oracle. Keep the map
		// literal, NOT an APIError struct — struct field order encodes
		// differently and re-opens the split.
		s.writeJSON(w, 404, map[string]any{"status": 404, "error": "batch-not-found",
			"message": "no such upload batch"})
		return
	}
	s.writeJSON(w, http.StatusOK, view)
}

// handleStorageDelete is the M0 manual delete: drops the testRun's stored
// objects (raw + derived + quarantine) while the DB index keeps history.
// Content-addressed blobs are shared and are NOT deleted.
func (s *Server) handleStorageDelete(w http.ResponseWriter, r *http.Request) {
	prefix := fmt.Sprintf("p/%s/l/%s", r.PathValue("project"), r.PathValue("testRun"))
	objs, err := s.store.List(r.Context(), prefix)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	deleted := 0
	for _, o := range objs {
		if strings.HasPrefix(o.Key, prefix+"/") {
			if derr := s.store.Delete(r.Context(), o.Key); derr == nil {
				deleted++
			}
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"prefix": prefix, "deleted": deleted})
}

// handleHealth reports liveness, DB reachability and the disk alarm state.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{"status": "ok", "db": "ok"}
	if err := s.db.Read.PingContext(r.Context()); err != nil {
		out["status"] = "degraded"
		out["db"] = "unreachable" // no driver/DSN text in responses (spec 02)
		s.log.Error("health: db ping", "err", err.Error())
	}
	if s.checker != nil {
		if _, err := s.checker.CheckDisk(r.Context()); err != nil {
			out["disk"] = map[string]any{"error": err.Error()}
		} else {
			st := s.checker.State(s.cfg.DiskCapRatio)
			out["disk"] = st
			if st.Over {
				out["status"] = "degraded"
			}
		}
	}
	code := http.StatusOK
	if out["status"] != "ok" {
		code = http.StatusServiceUnavailable
	}
	s.writeJSON(w, code, out)
}

// handleFiles is this spec's file-serving contract (spec 03): GET /files/{ref}
// streams stored bytes. Disposition is attachment except for the strict
// image/video/zip-report allowlist (spec 02 security notes).
//
// USER-CONTENT DOMAIN (add-security-gates 8.14): when the domain knob
// is set, DOCUMENT-CAPABLE refs (HTML/XHTML/SVG — hint or extension)
// redirect to a freshly minted signed URL on the content host instead
// of streaming from here. This handler runs BEHIND the auth middleware
// — the redirect mints only for principals who may read the ref. The
// disposition laws follow the bytes to the content host (serveFileBytes
// is the shared core); non-document bytes keep serving same-origin
// (the scope law: only attacker-controllable document bytes move).
func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	ref := r.PathValue("ref")
	if err := validateFileRef(ref); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-ref", Message: err.Error()})
		return
	}
	if !filesRefAllowed(ref) {
		// Namespace allowlist (audit run-2, openspec add-files-namespace-guard):
		// only p/{project}/… (isolated by auth.FilesRoute) and content-addressed
		// blobs/{sha256} (unguessable capability URLs) may be served. meta/ state
		// snapshots and tus-staging/ bytes are guessable and project-coupled,
		// and so is every future namespace until explicitly allowed here. The
		// refusal is byte-identical to a storage miss: no namespace oracle.
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such object"})
		return
	}
	if s.contentActive() && documentCapableFile(ref, r.URL.Query().Get("type")) {
		s.contentRedirect(w, r, "/files/"+ref)
		return
	}
	s.serveFileBytes(w, r, ref)
}

// serveFileBytes streams one servable-namespace ref with the serving
// contract (mime + disposition laws). Shared by the app-plane
// handleFiles (behind auth) and the user-content plane (behind the
// signature) — one law, two authorization seams.
func (s *Server) serveFileBytes(w http.ResponseWriter, r *http.Request, ref string) {
	rc, err := s.store.Get(r.Context(), ref)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "not-found", Message: "no such object"})
		} else {
			s.writeErr(w, err)
		}
		return
	}
	defer rc.Close()
	mime, inline := serveType(ref, r.URL.Query().Get("type"))
	// AUTHENTICATED USER CONTENT, NEVER CACHED (add-audit-fixes-4
	// finding 9): /files/{ref} rides the app plane's auth and the
	// user-content plane's signature, but NEITHER plane is a shared-cache
	// surface — a proxy or browser cache retaining these bytes would
	// outlive the credential that authorized them (revoked key, expired
	// signature). private + no-store under every deployment shape, the
	// serveAttachmentRow class one plane over (that row carries ETag +
	// no-cache for its revalidation loop; this surface has no validator,
	// so nothing may be retained at all).
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", mime)
	if inline {
		w.Header().Set("Content-Disposition", "inline")
	} else {
		w.Header().Set("Content-Disposition", "attachment")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if _, err := io.Copy(w, rc); err != nil {
		s.log.Error("serve file", "ref", ref, "err", err)
	}
}

// serveType maps a storage key to its content type and inline-ability.
// hint (from ?type=, the attachment's declared mime) may only unlock inline
// for the strict image/video allowlist — everything else stays attachment.
func serveType(ref string, hint string) (mime string, inline bool) {
	if hint != "" && inlineAllowed(hint) {
		return hint, true
	}
	lower := strings.ToLower(ref)
	switch {
	case strings.HasSuffix(lower, ".png"):
		return "image/png", true
	case strings.HasSuffix(lower, ".jpg"), strings.HasSuffix(lower, ".jpeg"):
		return "image/jpeg", true
	case strings.HasSuffix(lower, ".gif"):
		return "image/gif", true
	case strings.HasSuffix(lower, ".webp"):
		return "image/webp", true
	case strings.HasSuffix(lower, ".svg"):
		return "image/svg+xml", false // SVG can execute script — never inline
	case strings.HasSuffix(lower, ".mp4"):
		return "video/mp4", true
	case strings.HasSuffix(lower, ".webm"):
		return "video/webm", true
	case strings.HasSuffix(lower, ".zip"):
		return "application/zip", true // zip-report type (spec 02 allowlist)
	case strings.HasSuffix(lower, ".json"):
		return "application/json", false
	case strings.HasSuffix(lower, ".xml"):
		return "application/xml", false
	case strings.HasSuffix(lower, ".txt"), strings.HasSuffix(lower, ".log"):
		return "text/plain; charset=utf-8", false
	default:
		return "application/octet-stream", false
	}
}

func inlineAllowed(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/png", "image/jpeg", "image/gif", "image/webp",
		"video/mp4", "video/webm", "application/zip": // zip-report (spec 02)
		return true
	}
	return false
}

func validateFileRef(ref string) error {
	for _, seg := range strings.Split(ref, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return fmt.Errorf("invalid ref")
		}
	}
	return nil
}

// filesRefRe is the /files namespace allowlist: ONLY project-scoped
// p/{project}/… refs and content-addressed blob refs match — the
// org-scoped {org}/blobs/{64 lowercase hex} tenancy layout
// (add-orgs-tenancy rule 7b; the org segment is pinned to the org_
// grammar, so the pattern widens nothing) and the legacy flat
// blobs/{hash} shape (pre-tenancy dev roots). Everything else — meta/,
// tus-staging/, and any future prefix — is refused by handleFiles with
// the storage-miss 404.
var filesRefRe = regexp.MustCompile(
	`^p/[^/]+(?:/.+)?$|^org_[0-9A-HJKMNP-TVWXYZ]{26}/blobs/[0-9a-f]{64}$|^blobs/[0-9a-f]{64}$`)

// filesRefAllowed reports whether ref is in a servable namespace.
func filesRefAllowed(ref string) bool { return filesRefRe.MatchString(ref) }
