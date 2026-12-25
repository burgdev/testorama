// Result-document API (openspec add-offline-report, task 1): the
// canonical per-result surfaces under /api/v1 —
//
//	GET /api/v1/projects/{p}/testruns/{run}/results/{rid}/document
//	GET /api/v1/projects/{p}/testruns/{run}/results/{rid}/attachments/{hash}
//
// The document is the SAME synthesized bytes the report mount serves at
// /testruns/{run}/report/awesome/data/test-results/{rid}.json (the
// awesome contract the TUI already parses) — served through the API
// plane so programmatic clients stop borrowing the viewer mount. AUTH is
// the middleware's (scope results:read, project isolation — same as the
// attachment listing route); the handler adds the run-visibility
// boundary (hidden runs 404 without an oracle, the handleResultAttachments
// pattern). The report-mount routes STAY: the vendored viewer consumes
// them (additive change, nothing relocates). Registered by
// Server.routesDocuments.
package server

import (
	"errors"
	"net/http"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/reports"
)

func (s *Server) routesDocuments(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/results/{result}/document", s.handleResultDocument)
	m.HandleFunc("GET /api/v1/projects/{project}/testruns/{testRun}/results/{result}/attachments/{hash}", s.handleResultDocumentAttachment)
}

// handleResultDocument serves the synthesized per-result document —
// byte-identical to the report mount's data file, ETag and cache policy
// included (serveSynthesized is shared, so the two surfaces can never
// drift: same validator, same LIVE/FINISHED cache classes, If-None-Match
// answers a free 304). The snapshot is the memoized testRun one
// (SnapshotFor); the per-result slice is Snapshot.Data over the exact
// test-results/{rid}.json path the vendored viewer fetches.
func (s *Server) handleResultDocument(w http.ResponseWriter, r *http.Request) {
	project, testRun, result := r.PathValue("project"), r.PathValue("testRun"), r.PathValue("result")
	// Malformed ids answer the same no-oracle 404 a foreign id does.
	if err := validTestRunID(testRun); err != nil {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
			Message: "no such result in this testRun"})
		return
	}
	if err := validTestRunID(result); err != nil {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
			Message: "no such result in this testRun"})
		return
	}
	// The standing-filter boundary gates every run-scoped read (hidden →
	// the same 404 a missing run produces; existence never leaks).
	if !s.viewerRunVisible(w, r, project, testRun) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the document read
	// resolved the run — BEFORE the memoized SnapshotFor below, so a
	// memoized answer stamps exactly like a fresh one.
	s.stampRun(testRun)
	// Virtual projects own no runs — resolve the run's REAL member
	// project for the synthesis (the synthesisProject law from
	// routes_reports.go: the gate above proved visibility through the
	// virtual scope; this only redirects the build key).
	buildProject, serr := s.synthesisProject(r, project, testRun)
	if serr != nil {
		s.writeErr(w, serr)
		return
	}
	snap, err := s.reports.SnapshotFor(r.Context(), buildProject, testRun)
	if err != nil {
		if errors.Is(err, reports.ErrTestRunNotFound) {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "testrun-not-found",
				Message: "no such test run"})
			return
		}
		s.writeErr(w, err)
		return
	}
	// The exact data path the mount serves — ErrUnavailable here means
	// the result id is absent from the snapshot (unknown, foreign or
	// hidden result): the listing route's 404, never a half document.
	data, err := snap.Data("data/test-results/" + result + ".json")
	if err != nil {
		if errors.Is(err, reports.ErrUnavailable) {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
				Message: "no such result in this testRun"})
			return
		}
		s.writeErr(w, err)
		return
	}
	s.serveSynthesized(w, r, snap, data)
}

// handleResultDocumentAttachment streams one attachment's bytes for a
// result — the API sibling of the mount's data/attachments/{hash}
// stream. The (result, hash) PAIRING is enforced before any blob read
// (AttachmentsFor over the memoized snapshot): a hash linked to another
// result of the run answers 404, exactly like a foreign hash — the path
// is scoped to the result, not the run. The bytes then stream through
// the mount's serveAttachment: identical content-type allowlist (active
// types download, never execute), ETag = blob hash, immutable cache
// class and LIVE-state miss behavior (a pruned blob is the explicit
// placeholder 404, never fabricated bytes).
func (s *Server) handleResultDocumentAttachment(w http.ResponseWriter, r *http.Request) {
	project, testRun := r.PathValue("project"), r.PathValue("testRun")
	result, hash := r.PathValue("result"), r.PathValue("hash")
	if err := validTestRunID(testRun); err != nil {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
			Message: "no such result in this testRun"})
		return
	}
	if err := validTestRunID(result); err != nil {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
			Message: "no such result in this testRun"})
		return
	}
	if err := validAttachmentHash(hash); err != nil {
		// Same no-oracle 404 as a miss: a malformed hash is never told
		// apart from an unknown one below this route.
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "attachment-not-found",
			Message: "no such attachment on this result"})
		return
	}
	if !s.viewerRunVisible(w, r, project, testRun) {
		return
	}
	// THE ACCESS STAMP (add-access-aware-retention): the run resolved —
	// the linked-hash check below may 404 (a foreign hash stamps no
	// object), but the run read itself happened.
	s.stampRun(testRun)
	items, err := s.reports.AttachmentsFor(r.Context(), project, testRun, result)
	if err != nil {
		if errors.Is(err, reports.ErrResultNotFound) || errors.Is(err, reports.ErrTestRunNotFound) {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "result-not-found",
				Message: "no such result in this testRun"})
			return
		}
		s.writeErr(w, err)
		return
	}
	linked := false
	for _, it := range items {
		if it.Hash == hash {
			linked = true
			break
		}
	}
	if !linked {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404, Code: "attachment-not-found",
			Message: "no such attachment on this result"})
		return
	}
	s.serveAttachment(w, r, testRun, hash)
}

// validAttachmentHash guards the blob id before any lookup: our blob ids
// are content-addressed hashes (lowercase hex today — sha256), and a
// path-embedded id must never carry separators or traversal shapes. The
// charset check (not an exact length) keeps the guard honest for future
// digest widths without re-opening the route.
func validAttachmentHash(hash string) error {
	if hash == "" || len(hash) > 128 || !isLowerHex(hash) {
		return errors.New("malformed attachment hash")
	}
	return nil
}

func isLowerHex(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
