// Requirements API routes (openspec add-requirements-traceability,
// slice 1 — DB + API; GUI later): requirement CRUD + list/detail, manual
// and import case links (code links are ingest-owned and read-only here),
// the traceability matrix with CSV export, the per-project extraction
// config (settings plane), and the scan-notes listing of ignored
// extraction values. Handlers are thin adapters over internal/query;
// scope enforcement lives in the auth middleware route table.
//
// SSE: every requirement mutation writes a requirement.* outbox event in
// the mutation's transaction — the /api/v1/events stream broadcasts them
// on project topics with zero extra wiring.
package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/query"
)

func (s *Server) routesRequirements(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	// Named traceability sources (add-settings-ux G1-G4): the project
	// view (own adds + inherited globals w/ provenance + hide), then the
	// single-config compat pair (superseded, still mounted for the
	// shipped UI). Literal "sources" registers before the {id} shapes —
	// the auth table matches specs in order.
	m.HandleFunc("GET "+p+"/requirements/sources", s.handleReqSourcesProjectList)
	m.HandleFunc("POST "+p+"/requirements/sources", s.handleReqSourceProjectCreate)
	m.HandleFunc("PATCH "+p+"/requirements/sources/{id}", s.handleReqSourceProjectUpdate)
	m.HandleFunc("DELETE "+p+"/requirements/sources/{id}", s.handleReqSourceProjectDelete)
	m.HandleFunc("POST "+p+"/requirements/sources/{id}/hide", s.handleReqSourceHide)
	m.HandleFunc("POST "+p+"/requirements/sources/{id}/unhide", s.handleReqSourceUnhide)
	m.HandleFunc("GET /api/v1/config/requirements-sources", s.handleReqSourcesGlobalList)
	m.HandleFunc("POST /api/v1/config/requirements-sources", s.handleReqSourceGlobalCreate)
	m.HandleFunc("PATCH /api/v1/config/requirements-sources/{id}", s.handleReqSourceGlobalUpdate)
	m.HandleFunc("DELETE /api/v1/config/requirements-sources/{id}", s.handleReqSourceGlobalDelete)
	m.HandleFunc("GET "+p+"/requirements", s.handleRequirementsList)
	m.HandleFunc("POST "+p+"/requirements", s.handleRequirementCreate)
	m.HandleFunc("GET "+p+"/requirements/config", s.handleRequirementConfigGet)
	m.HandleFunc("PUT "+p+"/requirements/config", s.handleRequirementConfigSet)
	m.HandleFunc("GET "+p+"/requirements/matrix", s.handleRequirementMatrix)
	m.HandleFunc("GET "+p+"/requirements/scan-notes", s.handleRequirementScanNotes)
	m.HandleFunc("GET "+p+"/requirements/{id}", s.handleRequirementGet)
	m.HandleFunc("PATCH "+p+"/requirements/{id}", s.handleRequirementUpdate)
	m.HandleFunc("DELETE "+p+"/requirements/{id}", s.handleRequirementDelete)
	m.HandleFunc("POST "+p+"/requirements/{id}/links", s.handleRequirementLinkAdd)
	m.HandleFunc("DELETE "+p+"/requirements/{id}/links/{case}", s.handleRequirementLinkDelete)
}

// decodeReqSourceBody reads a source create/update body (≤1 MiB).
func (s *Server) decodeReqSourceBody(w http.ResponseWriter, r *http.Request) (query.RequirementSourceInput, bool) {
	var body query.RequirementSourceInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return body, false
	}
	return body, true
}

func (s *Server) handleReqSourcesGlobalList(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): the global plane
	// (project_id='') is the base list EVERY project in every org
	// inherits — instance config, gated for org-stamped callers.
	if !s.instancePlaneGate(w, r, "requirement sources") {
		return
	}
	items, aerr := s.q.ListGlobalRequirementSources(r.Context())
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleReqSourceGlobalCreate(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW, before the body parses (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "requirement sources") {
		return
	}
	body, ok := s.decodeReqSourceBody(w, r)
	if !ok {
		return
	}
	it, aerr := s.q.CreateGlobalRequirementSource(r.Context(), actorOf(r), body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.create", Target: "requirement-source:" + it.Name,
		After: map[string]any{"plane": "global", "labelName": it.LabelName, "linkType": it.LinkType}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": it})
}

func (s *Server) handleReqSourceGlobalUpdate(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "requirement sources") {
		return
	}
	body, ok := s.decodeReqSourceBody(w, r)
	if !ok {
		return
	}
	id := r.PathValue("id")
	it, aerr := s.q.UpdateGlobalRequirementSource(r.Context(), id, actorOf(r), body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.update", Target: "requirement-source:" + it.Name,
		After: map[string]any{"plane": "global", "enabled": it.Enabled}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

func (s *Server) handleReqSourceGlobalDelete(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1).
	if !s.instancePlaneGate(w, r, "requirement sources") {
		return
	}
	id := r.PathValue("id")
	if aerr := s.q.DeleteGlobalRequirementSource(r.Context(), id); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.delete", Target: "requirement-source:" + id,
		After: map[string]any{"plane": "global"}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleReqSourcesProjectList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.ListProjectRequirementSources(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleReqSourceProjectCreate(w http.ResponseWriter, r *http.Request) {
	body, ok := s.decodeReqSourceBody(w, r)
	if !ok {
		return
	}
	project := r.PathValue("project")
	it, aerr := s.q.CreateProjectRequirementSource(r.Context(), s.org(r), project, actorOf(r), body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.create", Target: "requirement-source:" + it.Name,
		After: map[string]any{"project": project, "labelName": it.LabelName, "linkType": it.LinkType}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": it})
}

func (s *Server) handleReqSourceProjectUpdate(w http.ResponseWriter, r *http.Request) {
	body, ok := s.decodeReqSourceBody(w, r)
	if !ok {
		return
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	it, aerr := s.q.UpdateProjectRequirementSource(r.Context(), s.org(r), project, id, actorOf(r), body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.update", Target: "requirement-source:" + it.Name,
		After: map[string]any{"project": project, "enabled": it.Enabled}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

func (s *Server) handleReqSourceProjectDelete(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if aerr := s.q.DeleteProjectRequirementSource(r.Context(), s.org(r), project, id); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.delete", Target: "requirement-source:" + id,
		After: map[string]any{"project": project}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleReqSourceHide(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	it, aerr := s.q.HideGlobalRequirementSource(r.Context(), s.org(r), project, id, actorOf(r))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.hide", Target: "requirement-source:" + id,
		After: map[string]any{"project": project}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

func (s *Server) handleReqSourceUnhide(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if aerr := s.q.UnhideGlobalRequirementSource(r.Context(), s.org(r), project, id); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.source.unhide", Target: "requirement-source:" + id,
		After: map[string]any{"project": project}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRequirementsList(w http.ResponseWriter, r *http.Request) {
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	items, total, aerr := s.q.ListRequirements(r.Context(), s.org(r), r.PathValue("project"), o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if items == nil {
		items = []query.RequirementItem{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{
		"data": items,
		"page": map[string]any{"limit": o.Limit, "offset": o.Offset, "total": total},
	})
}

func (s *Server) handleRequirementCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key         string `json:"key"`
		Title       string `json:"title"`
		Description string `json:"description"`
		Status      string `json:"status"`
		ExternalURL string `json:"external_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	it, aerr := s.q.CreateRequirement(r.Context(), s.org(r), project, actorOf(r),
		body.Key, body.Title, body.Description, body.Status, body.ExternalURL)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.create", Target: "requirement:" + it.Key,
		After: map[string]any{"project": project, "status": it.Status}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": it})
}

func (s *Server) handleRequirementGet(w http.ResponseWriter, r *http.Request) {
	d, aerr := s.q.GetRequirement(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("id"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if d.Cases == nil {
		d.Cases = []query.RequirementCase{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

func (s *Server) handleRequirementUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Status      *string `json:"status"`
		ExternalURL *string `json:"external_url"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	it, aerr := s.q.UpdateRequirement(r.Context(), s.org(r), project, id, actorOf(r),
		body.Title, body.Description, body.Status, body.ExternalURL)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.update", Target: "requirement:" + it.Key,
		After: map[string]any{"status": it.Status}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": it})
}

func (s *Server) handleRequirementDelete(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if aerr := s.q.DeleteRequirement(r.Context(), s.org(r), project, id, actorOf(r)); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.delete", Target: "requirement:" + id,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRequirementLinkAdd(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CaseIds []string `json:"caseIds"`
		CaseID  string   `json:"caseId"`
		Source  string   `json:"source"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if len(body.CaseIds) == 0 && body.CaseID != "" {
		body.CaseIds = []string{body.CaseID}
	}
	if len(body.CaseIds) == 0 {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-links-body",
			Message: "body needs caseIds (or caseId) — the cases to link"})
		return
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	linked, aerr := s.q.AddRequirementLinks(r.Context(), s.org(r), project, id, actorOf(r), body.CaseIds, body.Source)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if linked == nil {
		linked = []string{}
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.link", Target: "requirement:" + id,
		After: map[string]any{"cases": linked, "source": body.Source}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"linked": linked}})
}

func (s *Server) handleRequirementLinkDelete(w http.ResponseWriter, r *http.Request) {
	source := r.URL.Query().Get("source")
	project, id := r.PathValue("project"), r.PathValue("id")
	if aerr := s.q.RemoveRequirementLink(r.Context(), s.org(r), project, id, r.PathValue("case"), source, actorOf(r)); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.unlink", Target: "requirement:" + id,
		After: map[string]any{"case": r.PathValue("case"), "source": source}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleRequirementMatrix(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	o, aerr := parseListOpts(r)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if o.Format == "csv" {
		s.exportOrStreamCSV(w, r, "requirements-matrix-"+project+".csv",
			func(ctx context.Context, jw io.Writer) (int, *ingest.APIError) {
				return s.q.WriteRequirementMatrixCSV(ctx, jw, auth.OrgFromContext(ctx), project, o)
			}, func(ctx context.Context) (int64, *ingest.APIError) {
				return s.q.RequirementCount(ctx, auth.OrgFromContext(ctx), project, o)
			})
		return
	}
	m, aerr := s.q.RequirementMatrix(r.Context(), s.org(r), project, o)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": m})
}

func (s *Server) handleRequirementConfigGet(w http.ResponseWriter, r *http.Request) {
	cfg, aerr := s.q.GetRequirementConfig(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": cfg})
}

func (s *Server) handleRequirementConfigSet(w http.ResponseWriter, r *http.Request) {
	var body model.RequirementExtractionConfig
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	cfg, aerr := s.q.SetRequirementConfig(r.Context(), s.org(r), project, actorOf(r), body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "requirement.config", Target: "requirement-config:" + project,
		After: map[string]any{
			"label_name": cfg.LabelName, "link_type": cfg.LinkType,
			"key_pattern": cfg.KeyPattern, "url_template": cfg.URLTemplate,
		}, SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": cfg})
}

func (s *Server) handleRequirementScanNotes(w http.ResponseWriter, r *http.Request) {
	limit, _ := pageOpts(r.URL.Query().Get("limit"), "")
	notes, aerr := s.q.ScanNotes(r.Context(), s.org(r), r.PathValue("project"), limit)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": notes})
}
