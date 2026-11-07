// Gate-policy API routes (openspec add-quality-gates): the per-project
// ordered rule list + downgrade opt-in. Thin adapters over
// internal/ingest's policy store (same shape as routes_metrics over
// internal/metrics). One policy per project: GET answers it (404 when
// absent — "no policy" never masquerades as an empty one), PUT replaces
// the whole list atomically, DELETE removes it. Runs carry the outcomes
// on every read surface; evaluation happens at finish (ingest seam).
package server

import (
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/ingest"
)

func (s *Server) routesGates(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/projects/{project}/gates", func(w http.ResponseWriter, r *http.Request) {
		view, aerr := s.svc.LoadGatePolicy(r.Context(), s.org(r), r.PathValue("project"))
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		if view == nil {
			s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404,
				Code: "gate-policy-not-found",
				Message: "project " + r.PathValue("project") + " has no gate policy" +
					" (PUT one to gate this project's runs)",
				Guidance: "PUT /api/v1/projects/{project}/gates with {rules: [...], downgrade: bool}"})
			return
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
	})
	m.HandleFunc("PUT /api/v1/projects/{project}/gates", func(w http.ResponseWriter, r *http.Request) {
		var body ingest.GatePolicy
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
			return
		}
		view, aerr := s.svc.SaveGatePolicy(r.Context(), s.org(r), r.PathValue("project"),
			settingsActor(r), body, s.cfg.Gates.MaxRules)
		if aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
	})
	m.HandleFunc("DELETE /api/v1/projects/{project}/gates", func(w http.ResponseWriter, r *http.Request) {
		if aerr := s.svc.DeleteGatePolicy(r.Context(), s.org(r), r.PathValue("project")); aerr != nil {
			s.writeErr(w, aerr)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
