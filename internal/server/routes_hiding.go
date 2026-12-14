// Hide/unhide/delete routes (openspec add-deletion-hiding): POST
// /testruns/{id}/hide|unhide, /testruns/{id}/results/{result}/hide|unhide,
// /testcases/{id}/hide|unhide, plus DELETE aliases (hide with the purge
// flag — DELETE = hide now, GC later). Thin adapters over ingest.SetHidden;
// the scope table (auth routes.go) carries the enforcement: run/result
// actions need testruns:hide (maintainer+admin), case actions
// testcases:hide (editor+ — a case is a triage object). Every action is
// audited inside SetHidden with before-values, counters included.
package server

import (
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
)

func (s *Server) routesHiding(m *http.ServeMux) {
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/hide", s.runHideHandler(ingest.HideRun, true, false))
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/unhide", s.runHideHandler(ingest.HideRun, false, false))
	m.HandleFunc("DELETE /api/v1/projects/{project}/testruns/{testRun}", s.runHideHandler(ingest.HideRun, true, true))
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/results/{result}/hide", s.resultHideHandler(true, false))
	m.HandleFunc("POST /api/v1/projects/{project}/testruns/{testRun}/results/{result}/unhide", s.resultHideHandler(false, false))
	m.HandleFunc("DELETE /api/v1/projects/{project}/testruns/{testRun}/results/{result}", s.resultHideHandler(true, true))
	m.HandleFunc("POST /api/v1/projects/{project}/testcases/{case}/hide", s.caseHideHandler(true, false))
	m.HandleFunc("POST /api/v1/projects/{project}/testcases/{case}/unhide", s.caseHideHandler(false, false))
	m.HandleFunc("DELETE /api/v1/projects/{project}/testcases/{case}", s.caseHideHandler(true, true))
}

// hideBody is the optional request body (reason bounded in SetHidden;
// purge marks delete intent on an explicit hide).
type hideBody struct {
	Reason string `json:"reason"`
	Purge  bool   `json:"purge"`
}

// parseHideBody reads the optional body ("" body / no body is fine).
func parseHideBody(w http.ResponseWriter, r *http.Request) (hideBody, bool) {
	var b hideBody
	if r.Body == nil || r.ContentLength == 0 {
		return b, true
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&b); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(400)
		_ = json.NewEncoder(w).Encode(&ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return b, false
	}
	return b, true
}

// actorOfHiding renders the audit/event actor for hide requests (the
// triage plane owns its own actorOf with a system fallback — this one
// names the anonymous principal explicitly).
func actorOfHiding(r *http.Request) string {
	if p := auth.PrincipalFromContext(r.Context()); p != nil {
		return p.Actor()
	}
	return "anonymous"
}

// setHidden runs the shared adapter: parse body, delegate, answer. The
// DELETE alias forces purge intent; an explicit hide may opt into it via
// the body's purge flag (hide-with-purge-intent without the DELETE verb).
func (s *Server) setHidden(w http.ResponseWriter, r *http.Request, target ingest.HideTarget, id string, hidden, purgeAlias bool) {
	b, ok := parseHideBody(w, r)
	if !ok {
		return
	}
	purge := purgeAlias || (hidden && b.Purge)
	out, aerr := s.svc.SetHidden(r.Context(), s.org(r), target, r.PathValue("project"), id, hidden, purge, actorOfHiding(r), b.Reason)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	if hidden && purge {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusAccepted) // deletion completes on the GC pass
		_, _ = w.Write([]byte(`{"data":{"id":"` + out.ID + `","hidden":true,"purge":true,` +
			`"guidance":"hidden with purge intent — the retention GC removes raw and rows after the grace window (hidden_at anchors it); unhide before then to cancel"}}`))
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

// runHideHandler hides/unhides/deletes one testRun (Option A: a run's own
// counters are untouched — it only exits aggregates).
func (s *Server) runHideHandler(target ingest.HideTarget, hidden, purge bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setHidden(w, r, target, r.PathValue("testRun"), hidden, purge)
	}
}

// resultHideHandler hides/unhides/deletes one result (Option A: the parent
// run's stored counters re-derive; the audit carries before-values).
func (s *Server) resultHideHandler(hidden, purge bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setHidden(w, r, ingest.HideResult, r.PathValue("result"), hidden, purge)
	}
}

// caseHideHandler hides/unhides/deletes one case.
func (s *Server) caseHideHandler(hidden, purge bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.setHidden(w, r, ingest.HideCase, r.PathValue("case"), hidden, purge)
	}
}
