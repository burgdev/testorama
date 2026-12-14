// The autolink resolver route (openspec fix-case-view task 3b):
//
//	GET /api/v1/projects/{project}/resolve?refs=RUN-AAA,DFC-BBB
//	    → { data: { refs: { "RUN-AAA": { id, count }, … } } }
//
// Batched (≤50 tokens), project-scoped, backed by the suffix-expression
// index (internal/query/resolve.go). Scope: testcases:read — the same
// read bundle the case plane rides (the resolver serves case-comment
// chips; the auth table carries the entry).
package server

import (
	"net/http"
	"strings"

	"github.com/burgdev/testorama/internal/ingest"
)

func (s *Server) routesResolve(m *http.ServeMux) {
	m.HandleFunc("GET /api/v1/projects/{project}/resolve", s.handleResolveRefs)
}

func (s *Server) handleResolveRefs(w http.ResponseWriter, r *http.Request) {
	raw := strings.TrimSpace(r.URL.Query().Get("refs"))
	if raw == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-refs",
			Message: "the ?refs= parameter carries the comma-separated tokens to resolve"})
		return
	}
	// tolerate URL-encoded commas the client may double-encode
	tokens := strings.FieldsFunc(raw, func(r rune) bool { return r == ',' || r == '\n' })
	refs, aerr := s.q.ResolveRefs(r.Context(), s.org(r), r.PathValue("project"), tokens)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": map[string]any{"refs": refs}})
}
