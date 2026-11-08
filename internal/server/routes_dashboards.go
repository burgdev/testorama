// Dashboard API routes (openspec add-dashboards, slice 1 — backend):
// scoped CRUD (the saved-filter scoping pattern: project dashboards =
// maintainer-curated, personal = the owner's own), the read-only default
// templates, and the ONE batched widget-data surface every widget type
// reads through. Handlers are thin adapters over internal/query; scope
// enforcement lives in the auth middleware route table, row scoping in
// the service's DashboardViewer. Audit on every mutation; SSE rides the
// dashboard.* outbox events written in the mutation transactions.
package server

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/query"
)

func (s *Server) routesDashboards(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	m.HandleFunc("GET "+p+"/dashboards", s.handleDashboardsList)
	m.HandleFunc("POST "+p+"/dashboards", s.handleDashboardCreate)
	m.HandleFunc("GET "+p+"/dashboards/templates", s.handleDashboardTemplates)
	m.HandleFunc("GET "+p+"/dashboards/{id}", s.handleDashboardGet)
	m.HandleFunc("PUT "+p+"/dashboards/{id}", s.handleDashboardUpdate)
	m.HandleFunc("DELETE "+p+"/dashboards/{id}", s.handleDashboardDelete)
	m.HandleFunc("POST "+p+"/dashboards/data", s.handleDashboardsData)
}

// dashboardViewer resolves the dashboard caller for one project (the
// FilterViewer shape minus the group lane): the audit actor, and
// maintainer+ (project-settings:write) for the shared plane. nil =
// none-mode single admin (unrestricted).
func (s *Server) dashboardViewer(ctx context.Context, r *http.Request, project string) *query.DashboardViewer {
	p := auth.PrincipalFromContext(ctx)
	if p == nil {
		return nil
	}
	dv := &query.DashboardViewer{Actor: p.Actor(), Admin: p.InstanceAdmin}
	if !p.InstanceAdmin {
		dv.SharedWrite = p.GrantsIn(project, auth.Scope{Resource: "project-settings", Action: "write"})
	}
	return dv
}

func (s *Server) handleDashboardsList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.ListDashboards(r.Context(), s.org(r), r.PathValue("project"),
		s.dashboardViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleDashboardTemplates(w http.ResponseWriter, r *http.Request) {
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": query.DashboardTemplates()})
}

func (s *Server) handleDashboardCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string              `json:"name"`
		Scope    string              `json:"scope"`
		Position int                 `json:"position"`
		Doc      *query.DashboardDoc `json:"doc"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	d, aerr := s.q.CreateDashboard(r.Context(), s.org(r), project,
		s.dashboardViewer(r.Context(), r, project), body.Name, body.Scope, body.Position, body.Doc)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "dashboard.create", Target: "dashboard:" + project + "/" + d.ID,
		After:    map[string]any{"name": d.Name, "scope": d.Scope, "widgets": len(d.Doc.Widgets)},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": d})
}

func (s *Server) handleDashboardGet(w http.ResponseWriter, r *http.Request) {
	d, aerr := s.q.GetDashboard(r.Context(), s.org(r), r.PathValue("project"), r.PathValue("id"),
		s.dashboardViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

func (s *Server) handleDashboardUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     *string             `json:"name"`
		Scope    *string             `json:"scope"`
		Position *int                `json:"position"`
		Doc      *query.DashboardDoc `json:"doc"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	d, aerr := s.q.UpdateDashboard(r.Context(), s.org(r), project, r.PathValue("id"),
		s.dashboardViewer(r.Context(), r, project), body.Name, body.Scope, body.Position, body.Doc)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "dashboard.update", Target: "dashboard:" + project + "/" + d.ID,
		After:    map[string]any{"name": d.Name, "scope": d.Scope, "widgets": len(d.Doc.Widgets)},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": d})
}

func (s *Server) handleDashboardDelete(w http.ResponseWriter, r *http.Request) {
	project := r.PathValue("project")
	d, gaerr := s.q.GetDashboard(r.Context(), s.org(r), project, r.PathValue("id"),
		s.dashboardViewer(r.Context(), r, project))
	if gaerr != nil {
		s.writeErr(w, gaerr)
		return
	}
	if aerr := s.q.DeleteDashboard(r.Context(), s.org(r), project, r.PathValue("id"),
		s.dashboardViewer(r.Context(), r, project)); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "dashboard.delete", Target: "dashboard:" + project + "/" + d.ID,
		Before: map[string]any{"name": d.Name, "scope": d.Scope}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// handleDashboardsData is the ONE widget-data surface: a batched set of
// widget queries, each answered with chart-ready data (or its own 400 —
// a bad widget never fails its neighbors). A visibility failure fails
// the whole request fail-closed (500), never a silently unbounded
// widget.
func (s *Server) handleDashboardsData(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Queries []query.WidgetDataQuery `json:"queries"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	res, aerr := s.q.WidgetData(r.Context(), s.org(r), r.PathValue("project"), body.Queries)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"results": res}})
}
