// Case-description API routes (openspec fix-case-description-routes,
// the web half's flagged follow-up): the HTTP seam the description
// card speaks —
//
//		GET  /projects/{p}/testcases/{case}/description   the block (desc,
//		                                                   pin, source, labels)
//		PUT  /projects/{p}/testcases/{case}/description   manual edit: pin
//		                                                   + revision + audit
//		POST /projects/{p}/testcases/{case}/description/reset  un-pin +
//		                                                   re-sync from the
//	                                                  newest result
//
// Handlers are thin adapters over internal/query's casedesc surface
// (SetCaseDescription/ResetCaseDescription/CaseDescription — the
// service owns the pin semantics, the revision history, the audit row
// and the SSE outbox event; nothing here re-implements any of it).
// Scope enforcement lives in the auth middleware route table: reads
// testcases:read (viewer via read:*), writes comments:write (the
// editor bundle — the description is case-collaboration content, the
// same audience that comments and links). Every handler runs the
// EnsureCaseVisible gate BEFORE body validation, like every case
// surface: a foreign, missing or invisible case answers the same
// no-leak 404 whatever the body carries (the foreign-id matrix law).
package server

import (
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

func (s *Server) routesCaseDesc(m *http.ServeMux) {
	p := "/api/v1/projects/{project}/testcases/{case}"

	m.HandleFunc("GET "+p+"/description", s.handleCaseDescriptionGet)
	m.HandleFunc("PUT "+p+"/description", s.handleCaseDescriptionPut)
	m.HandleFunc("POST "+p+"/description/reset", s.handleCaseDescriptionReset)
}

// handleCaseDescriptionGet answers the description block (the card's
// load): markdown, pin state, sync source, the promoted label chips
// and the revision count.
func (s *Server) handleCaseDescriptionGet(w http.ResponseWriter, r *http.Request) {
	if aerr := s.q.EnsureCaseVisible(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case")); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	v, aerr := s.q.CaseDescription(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("case"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": v})
}

// handleCaseDescriptionPut writes a manual edit (the card's save): the
// service pins the case, appends the tagged revision and writes the
// audit row in one transaction; the route answers the revision (the
// card's toast reads number/tag straight off data). The visibility
// gate runs BEFORE body validation.
func (s *Server) handleCaseDescriptionPut(w http.ResponseWriter, r *http.Request) {
	project, caseID := r.PathValue("project"), r.PathValue("case")
	if aerr := s.q.EnsureCaseVisible(r.Context(), s.org(r), project, caseID); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	// The cap + envelope slack: a body past the reader dies as bad-json
	// here; a legal-size-but-over-cap description reaches the service's
	// honest bad-case-description 400 (the law lives in ONE place).
	var body struct {
		Description string `json:"description"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, model.MaxCaseDescriptionBytes+4096)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	rev, aerr := s.q.SetCaseDescription(r.Context(), s.org(r), project, caseID, actorOf(r), body.Description)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": rev})
}

// handleCaseDescriptionReset un-pins and re-syncs from the case's
// newest result (the card's "reset to latest"): the service appends
// the pin revision + audit row; the route answers the refreshed block
// (the revision rides the changelog/Activity timeline like every
// other — the ONE timeline law).
func (s *Server) handleCaseDescriptionReset(w http.ResponseWriter, r *http.Request) {
	project, caseID := r.PathValue("project"), r.PathValue("case")
	view, _, aerr := s.q.ResetCaseDescription(r.Context(), s.org(r), project, caseID, actorOf(r))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
}
