// Custom-pattern + manual-secondary routes (openspec add-custom-patterns
// task 10): the tier-0 authoring surface — CRUD /projects/{id}/custom-
// patterns with the dedup 409, the mandatory preview + the breadth
// confirm, the optional backfill (start/status/cancel) — and the
// result-detail defect verbs (POST/DELETE /results/{id}/defects).
// Handlers are thin adapters over internal/triage; scope enforcement
// lives in the auth middleware route table (internal/auth/routes.go).
package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/triage"
)

func (s *Server) routesCustom(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	// The tier-0 authoring surface (triage role: defects:write).
	m.HandleFunc("GET "+p+"/custom-patterns", s.handleCustomPatternsList)
	m.HandleFunc("POST "+p+"/custom-patterns", s.handleCustomPatternsCreate)
	// The literal /preview before /{id}: the mux prefers literals.
	m.HandleFunc("POST "+p+"/custom-patterns/preview", s.handleCustomPatternsPreview)
	m.HandleFunc("GET "+p+"/custom-patterns/{id}", s.handleCustomPatternsGet)
	m.HandleFunc("PATCH "+p+"/custom-patterns/{id}", s.handleCustomPatternsUpdate)
	m.HandleFunc("DELETE "+p+"/custom-patterns/{id}", s.handleCustomPatternsDelete)
	m.HandleFunc("POST "+p+"/custom-patterns/{id}/backfill", s.handleCustomPatternBackfillStart)
	m.HandleFunc("GET "+p+"/custom-patterns/{id}/backfill", s.handleCustomPatternBackfillStatus)
	m.HandleFunc("POST "+p+"/custom-patterns/{id}/backfill/cancel", s.handleCustomPatternBackfillCancel)

	// The manual secondary defect links (the result detail's defect
	// section + the case view's evidence): triage role, audited.
	m.HandleFunc("GET "+p+"/results/{result}/defects", s.handleResultDefectsList)
	m.HandleFunc("POST "+p+"/results/{result}/defects", s.handleResultDefectAttach)
	m.HandleFunc("DELETE "+p+"/results/{result}/defects/{defect}", s.handleResultDefectDetach)
}

// --- custom patterns ------------------------------------------------------

func (s *Server) handleCustomPatternsList(w http.ResponseWriter, r *http.Request) {
	items, err := s.tri.ListCustomPatterns(r.Context(), r.PathValue("project"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

// handleCustomPatternsCreate authors one tier-0 rule. Body:
// {messageRe?, traceRe?, targetDefectId?, priority?, mode?,
// autoMerge?, confirmBreadth?, note?}. The 409 breadth refusal carries
// the preview payload under "preview" so the client re-asks with the
// confirm.
func (s *Server) handleCustomPatternsCreate(w http.ResponseWriter, r *http.Request) {
	var body triage.CustomPatternInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	out, err := s.tri.CreateCustomPattern(r.Context(), actorOf(r), r.PathValue("project"), body)
	if err != nil {
		s.writeBreadthOrErr(w, err)
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternsGet(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.GetCustomPattern(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternsUpdate(w http.ResponseWriter, r *http.Request) {
	var body triage.CustomPatternInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	out, err := s.tri.UpdateCustomPattern(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id"), body)
	if err != nil {
		s.writeBreadthOrErr(w, err)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternsDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.tri.DeleteCustomPattern(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id")); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleCustomPatternsPreview is the MANDATORY authoring preview (fix
// 7): the primary route; the defect-scoped
// /defects/{id}/pattern/preview stays as a delegating alias. Body:
// {patternId?, messageRe?, traceRe?} — a named pattern previews its
// stored pair (or the edits), an unnamed pair validates and walks.
func (s *Server) handleCustomPatternsPreview(w http.ResponseWriter, r *http.Request) {
	var body struct {
		PatternID string `json:"patternId"`
		MessageRe string `json:"messageRe"`
		TraceRe   string `json:"traceRe"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	out, err := s.tri.PreviewCustomPattern(r.Context(), r.PathValue("project"),
		body.PatternID, body.MessageRe, body.TraceRe)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// writeBreadthOrErr shapes the preview guard's refusal with its payload
// (the client renders the numbers, then confirms); every other error
// takes the generic mapper.
func (s *Server) writeBreadthOrErr(w http.ResponseWriter, err error) {
	var be *triage.BreadthError
	if errors.As(err, &be) {
		writeJSONRaw(w, http.StatusConflict, map[string]any{
			"error":   be.APIError(),
			"preview": be.Preview(),
		})
		return
	}
	s.writeErr(w, asAPIErr(err))
}

// --- the optional backfill --------------------------------------------------

func (s *Server) handleCustomPatternBackfillStart(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.StartPatternBackfill(r.Context(), actorOf(r), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusAccepted, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternBackfillStatus(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.PatternBackfillStatusOf(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleCustomPatternBackfillCancel(w http.ResponseWriter, r *http.Request) {
	out, err := s.tri.CancelPatternBackfill(r.Context(), r.PathValue("project"), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// --- the manual secondary verbs ----------------------------------------------

func (s *Server) handleResultDefectsList(w http.ResponseWriter, r *http.Request) {
	items, err := s.tri.ListResultDefects(r.Context(), r.PathValue("project"), r.PathValue("result"))
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleResultDefectAttach(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DefectID string `json:"defectId"`
		Note     string `json:"note"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.DefectID == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "defect-required",
			Message: "the body names the defect to attach (defectId)"})
		return
	}
	out, err := s.tri.AttachResultDefect(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("result"), body.DefectID, body.Note)
	if err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": out})
}

func (s *Server) handleResultDefectDetach(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Note string `json:"note"`
	}
	if r.ContentLength != 0 {
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
	}
	if err := s.tri.DetachResultDefect(r.Context(), actorOf(r), r.PathValue("project"),
		r.PathValue("result"), r.PathValue("defect"), body.Note); err != nil {
		s.writeErr(w, asAPIErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
