// Grouping-preset routes (openspec fix-dashboards-grouping): the
// saved-filter CRUD shape over the preset store — list (context
// filter), create, patch, delete. Handlers are thin adapters over
// internal/query; scope enforcement lives in the service's
// GroupingPresetViewer (nil = the none-mode unrestricted caller).
// Audit on every mutation.
package server

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/query"
)

func (s *Server) routesGroupingPresets(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"

	m.HandleFunc("GET "+p+"/grouping-presets", s.handleGroupingPresetsList)
	m.HandleFunc("POST "+p+"/grouping-presets", s.handleGroupingPresetCreate)
	m.HandleFunc("PATCH "+p+"/grouping-presets/{id}", s.handleGroupingPresetUpdate)
	m.HandleFunc("DELETE "+p+"/grouping-presets/{id}", s.handleGroupingPresetDelete)
}

// groupingPresetViewer resolves the preset caller (the DashboardViewer
// shape: audit actor, maintainer+ for the shared template plane).
func (s *Server) groupingPresetViewer(ctx context.Context, r *http.Request, project string) *query.GroupingPresetViewer {
	p := auth.PrincipalFromContext(ctx)
	if p == nil {
		return nil
	}
	gv := &query.GroupingPresetViewer{Actor: p.Actor(), Admin: p.InstanceAdmin}
	if !p.InstanceAdmin {
		gv.SharedWrite = p.GrantsIn(project, auth.Scope{Resource: "project-settings", Action: "write"})
	}
	return gv
}

func (s *Server) handleGroupingPresetsList(w http.ResponseWriter, r *http.Request) {
	items, aerr := s.q.ListGroupingPresets(r.Context(), s.org(r), r.PathValue("project"),
		r.URL.Query().Get("context"), s.groupingPresetViewer(r.Context(), r, r.PathValue("project")))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if items == nil {
		items = []query.GroupingPreset{}
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": items})
}

func (s *Server) handleGroupingPresetCreate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     string `json:"name"`
		Context  string `json:"context"`
		GroupBy  string `json:"groupBy"`
		Scope    string `json:"scope"`
		Favorite bool   `json:"favorite"`
		Position int    `json:"position"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	p, aerr := s.q.CreateGroupingPreset(r.Context(), s.org(r), project, body.Name,
		body.Context, body.GroupBy, body.Scope, body.Favorite, body.Position,
		s.groupingPresetViewer(r.Context(), r, project))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "grouping-preset.create",
		Target:   "grouping-preset:" + project + "/" + p.ID,
		After:    map[string]any{"name": p.Name, "context": p.Context, "groupBy": p.GroupBy, "scope": p.Scope},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusCreated, map[string]any{"data": p})
}

func (s *Server) handleGroupingPresetUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name     *string `json:"name"`
		GroupBy  *string `json:"groupBy"`
		Scope    *string `json:"scope"`
		Favorite *bool   `json:"favorite"`
		Position *int    `json:"position"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project, id := r.PathValue("project"), r.PathValue("id")
	p, aerr := s.q.UpdateGroupingPreset(r.Context(), s.org(r), project, id,
		body.Name, body.GroupBy, body.Scope, body.Favorite, body.Position,
		s.groupingPresetViewer(r.Context(), r, project))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "grouping-preset.update",
		Target:   "grouping-preset:" + project + "/" + id,
		After:    map[string]any{"name": p.Name, "groupBy": p.GroupBy, "scope": p.Scope, "favorite": p.Favorite},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": p})
}

func (s *Server) handleGroupingPresetDelete(w http.ResponseWriter, r *http.Request) {
	project, id := r.PathValue("project"), r.PathValue("id")
	if aerr := s.q.DeleteGroupingPreset(r.Context(), s.org(r), project, id,
		s.groupingPresetViewer(r.Context(), r, project)); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "grouping-preset.delete",
		Target: "grouping-preset:" + project + "/" + id, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}
