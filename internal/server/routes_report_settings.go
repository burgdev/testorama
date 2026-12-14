// Report settings routes (milestone: no-iframe report integration,
// slice 2): GET/PUT the per-project report view configuration (the
// default group_by driving the test-selection hierarchy).
package server

import (
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

func (s *Server) routesReportSettings(m *http.ServeMux) {
	p := "/api/v1/projects/{project}"
	m.HandleFunc("GET "+p+"/report/settings", s.handleReportSettingsGet)
	m.HandleFunc("PUT "+p+"/report/settings", s.handleReportSettingsSet)
}

func (s *Server) handleReportSettingsGet(w http.ResponseWriter, r *http.Request) {
	cfg, aerr := s.q.GetReportSettings(r.Context(), s.org(r), r.PathValue("project"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": cfg})
}

func (s *Server) handleReportSettingsSet(w http.ResponseWriter, r *http.Request) {
	var body model.ReportSettings
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	project := r.PathValue("project")
	cfg, aerr := s.q.SetReportSettings(r.Context(), s.org(r), project, actorOf(r), body)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  auth.PrincipalFromContext(r.Context()).Actor(),
		Action: "report.settings", Target: "report-settings:" + project,
		After:    map[string]any{"default_group_by": cfg.DefaultGroupBy},
		SourceIP: s.clientIP(r),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": cfg})
}
