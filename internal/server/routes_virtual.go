// Virtual-project routes (openspec add-virtual-projects slice 1):
// admin-plane CRUD + the partial-visibility audit, and the resolver
// injection points the rest of the server consumes (query seam, SSE fan,
// projects list — wired in routesQuery/routesLive/routes_query.go).
package server

import (
	"encoding/json"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/query"
)

// virtualProjectView is the wire shape of one stored virtual project.
// spaceId/spaceName (add-space-scope): the ONE space every member
// shares (""/omitted = all members ungrouped, or a grandfathered
// mixed row — a mixed binding is not a value anyone may write, so the
// wire never distinguishes it from ungrouped; the member ids are the
// source for that distinction).
type virtualProjectView struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Predicate string   `json:"predicate,omitempty"`
	Position  int      `json:"position"`
	Members   []string `json:"members"`
	SpaceID   string   `json:"spaceId,omitempty"`
	SpaceName string   `json:"spaceName,omitempty"`
	SpaceIcon string   `json:"spaceIcon,omitempty"`
	CreatedAt int64    `json:"createdAt"`
	UpdatedAt int64    `json:"updatedAt"`
	CreatedBy string   `json:"createdBy,omitempty"`
}

func virtualProjectViewOf(vp *query.VirtualProject) virtualProjectView {
	if vp.Members == nil {
		vp.Members = []string{}
	}
	return virtualProjectView{
		ID: vp.ID, Name: vp.Name, Predicate: vp.Predicate, Position: vp.Position,
		Members: vp.Members, SpaceID: vp.SpaceID, SpaceName: vp.SpaceName, SpaceIcon: vp.SpaceIcon,
		CreatedAt: vp.CreatedAt, UpdatedAt: vp.UpdatedAt, CreatedBy: vp.CreatedBy,
	}
}

// virtualUnavailable answers 503 when the store is unwired (hand-built
// test servers) — the snapshot-plane precedent.
func (s *Server) virtualUnavailable(w http.ResponseWriter) {
	s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
		Code: "virtual-projects-unavailable", Message: "virtual-project plane not wired on this server"})
}

func (s *Server) routesVirtual(m *http.ServeMux) {
	// Query-plane resolver (the seam): ONE standing cache shared with the
	// standing resolver's own (sharedStanding — both are TTL-memoized
	// per user, and the virtual resolver's per-member boundary reads hit
	// the same entries). The nil guard keeps hand-built test servers
	// (bare struct, no query service) wiring-safe — the same shape as
	// routesQuery's Standing wiring.
	if s.q != nil {
		s.q.Virtual = s.virtualScopeFor(s.sharedStanding())
	}
	p := "/api/v1/admin/virtual-projects"
	m.HandleFunc("POST "+p, s.handleVirtualProjectCreate)
	m.HandleFunc("GET "+p, s.handleVirtualProjectList)
	m.HandleFunc("GET "+p+"/{id}", s.handleVirtualProjectGet)
	m.HandleFunc("GET "+p+"/{id}/visibility", s.handleVirtualProjectCoverage)
	m.HandleFunc("PUT "+p+"/{id}", s.handleVirtualProjectUpdate)
	m.HandleFunc("DELETE "+p+"/{id}", s.handleVirtualProjectDelete)
}

// virtualCreateBody is the POST shape.
type virtualCreateBody struct {
	Name      string   `json:"name"`
	Members   []string `json:"members"`
	Predicate string   `json:"predicate"`
	Position  int      `json:"position"`
	// Org targets the create (operator-only, org_ grammar validated at
	// the store; org-bound admins naming a foreign org get the 403).
	Org string `json:"org"`
}

// virtualUpdateBody is the PUT shape (nil = unchanged).
type virtualUpdateBody struct {
	Name      *string   `json:"name"`
	Members   *[]string `json:"members"`
	Predicate *string   `json:"predicate"`
	Position  *int      `json:"position"`
}

func (s *Server) handleVirtualProjectCreate(w http.ResponseWriter, r *http.Request) {
	if s.vstore == nil {
		s.virtualUnavailable(w)
		return
	}
	var body virtualCreateBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	actor := auth.PrincipalFromContext(r.Context()).Actor()
	org := resolveCreateOrg(w, r, s, body.Org)
	if org == "" {
		return // response written
	}
	vp, err := s.vstore.Create(r.Context(), org, body.Name, body.Members, body.Predicate, body.Position, actor)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actor, Action: "virtual-project.create", Target: vp.ID,
		After: virtualProjectViewOf(vp),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": virtualProjectViewOf(vp)})
}

func (s *Server) handleVirtualProjectList(w http.ResponseWriter, r *http.Request) {
	if s.vstore == nil {
		s.virtualUnavailable(w)
		return
	}
	vps, err := s.vstore.List(r.Context(), s.org(r), r.URL.Query().Get("q"))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	out := make([]virtualProjectView, 0, len(vps))
	for _, vp := range vps {
		out = append(out, virtualProjectViewOf(vp))
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": out})
}

// virtualFromPath loads the {id} (404 envelope on miss; 503 when the
// store is unwired on a hand-built server).
func (s *Server) virtualFromPath(w http.ResponseWriter, r *http.Request) (*query.VirtualProject, bool) {
	if s.vstore == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "virtual-projects-unavailable", Message: "virtual-project plane not wired on this server"})
		return nil, false
	}
	vp, err := s.vstore.Get(r.Context(), s.org(r), r.PathValue("id"))
	if err != nil {
		s.writeErr(w, err)
		return nil, false
	}
	return vp, true
}

func (s *Server) handleVirtualProjectGet(w http.ResponseWriter, r *http.Request) {
	vp, ok := s.virtualFromPath(w, r)
	if !ok {
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": virtualProjectViewOf(vp)})
}

// handleVirtualProjectCoverage is the partial-visibility audit (the
// exclamation-marker data): effective member coverage per user and per
// group plus the inverted per-member gap lists.
func (s *Server) handleVirtualProjectCoverage(w http.ResponseWriter, r *http.Request) {
	vp, ok := s.virtualFromPath(w, r)
	if !ok {
		return
	}
	view, err := s.virtualCoverage(r.Context(), vp)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": view})
}

func (s *Server) handleVirtualProjectUpdate(w http.ResponseWriter, r *http.Request) {
	if s.vstore == nil {
		s.virtualUnavailable(w)
		return
	}
	id := r.PathValue("id")
	if _, ok := s.virtualFromPath(w, r); !ok {
		return
	}
	var body virtualUpdateBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, http.StatusBadRequest, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	var members []string
	if body.Members != nil {
		members = *body.Members
	}
	actor := auth.PrincipalFromContext(r.Context()).Actor()
	vp, err := s.vstore.Update(r.Context(), s.org(r), id, body.Name, members, body.Predicate, body.Position, actor)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.invalidateVirtual(id)
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: actor, Action: "virtual-project.update", Target: id,
		After: virtualProjectViewOf(vp),
	})
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": virtualProjectViewOf(vp)})
}

func (s *Server) handleVirtualProjectDelete(w http.ResponseWriter, r *http.Request) {
	if s.vstore == nil {
		s.virtualUnavailable(w)
		return
	}
	id := r.PathValue("id")
	gone, err := s.vstore.Delete(r.Context(), s.org(r), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !gone {
		s.writeJSON(w, http.StatusNotFound, &ingest.APIError{Status: 404,
			Code: "virtual-project-not-found", Message: "no virtual project " + id})
		return
	}
	s.invalidateVirtual(id)
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor:  auth.PrincipalFromContext(r.Context()).Actor(),
		Action: "virtual-project.delete", Target: id,
	})
	w.WriteHeader(http.StatusNoContent)
}
