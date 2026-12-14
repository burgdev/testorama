// Spaces API routes (openspec add-spaces): the admin plane for
// single-level project containers — CRUD, project membership
// (assign/unassign, audited) and the space-grant role lanes (group +
// user, mirroring the 00019 project-role surface). The space settings KV
// is the middle plane of the effective-settings resolution (query
// settings.go). Scope enforcement lives in the auth middleware route
// table (spaces:read|write, admin-bundled — read:* never unlocks).
package server

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/orgs"
	"github.com/burgdev/testorama/internal/triage"
)

func (s *Server) routesSpaces(m *http.ServeMux) {
	m.HandleFunc("POST /api/v1/admin/spaces", s.handleSpaceCreate)
	m.HandleFunc("GET /api/v1/admin/spaces", s.handleSpaceList)
	m.HandleFunc("GET /api/v1/admin/spaces/{id}", s.handleSpaceGet)
	m.HandleFunc("PUT /api/v1/admin/spaces/{id}", s.handleSpaceUpdate)
	m.HandleFunc("DELETE /api/v1/admin/spaces/{id}", s.handleSpaceDelete)
	// the icon lanes (fix-nav-selectors): admin writes (raw svg/png
	// body, client-cropped + downscaled) + the content-plane serve every
	// member of the space reads (the rail's selector)
	m.HandleFunc("PUT /api/v1/admin/spaces/{id}/icon", s.handleSpaceIconSet)
	m.HandleFunc("DELETE /api/v1/admin/spaces/{id}/icon", s.handleSpaceIconClear)
	m.HandleFunc("GET /api/v1/spaces/{id}/icon", s.handleSpaceIconGet)
	m.HandleFunc("POST /api/v1/admin/spaces/{id}/projects/{project}", s.handleSpaceProjectAssign)
	m.HandleFunc("DELETE /api/v1/admin/spaces/{id}/projects/{project}", s.handleSpaceProjectUnassign)
	m.HandleFunc("GET /api/v1/admin/spaces/{id}/settings", s.handleSpaceSettingsGet)
	m.HandleFunc("PUT /api/v1/admin/spaces/{id}/settings", s.handleSpaceSettingsSet)
	m.HandleFunc("DELETE /api/v1/admin/spaces/{id}/settings/{key}", s.handleSpaceSettingsDelete)

	// the space-grant role lanes (group + user), mirroring the
	// users/groups project-role mounts
	m.HandleFunc("PUT /api/v1/admin/users/{id}/space-roles/{space}", s.handleUserSpaceRoleSet)
	m.HandleFunc("DELETE /api/v1/admin/users/{id}/space-roles/{space}", s.handleUserSpaceRoleClear)
	m.HandleFunc("PUT /api/v1/admin/groups/{id}/space-roles/{space}", s.handleGroupSpaceRoleSet)
	m.HandleFunc("DELETE /api/v1/admin/groups/{id}/space-roles/{space}", s.handleGroupSpaceRoleClear)
}

type spaceBody struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    *int   `json:"position"`
	// Org targets the create (operator-only, org_ grammar validated at
	// the store; org-bound admins naming a foreign org get the 403).
	Org string `json:"org"`
}

func (s *Server) handleSpaceCreate(w http.ResponseWriter, r *http.Request) {
	var body spaceBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	pos := 0
	if body.Position != nil {
		pos = *body.Position
	}
	org := resolveCreateOrg(w, r, s, body.Org)
	if org == "" {
		return // response written
	}
	rec, err := s.users.CreateSpace(r.Context(), org, body.Name, body.Description, pos)
	if err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	// PRUNE-ON-YIELD (add-orgs-tenancy 3.1): the new space is the CURRENT
	// owner of its slug — every history row that would forward that label
	// to a former holder yields and dies (names are never locked).
	if s.orgs != nil {
		if cerr := s.orgs.ClaimSlug(r.Context(), org, orgs.KindSpace, rec.Slug); cerr != nil {
			s.log.Error("orgs: claim space slug failed", "space", rec.ID, "err", cerr.Error())
		}
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "space.create", Target: "space:" + rec.ID,
		After: map[string]any{"name": rec.Name, "position": rec.Position}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": rec})
}

func (s *Server) handleSpaceList(w http.ResponseWriter, r *http.Request) {
	rows, err := s.users.ListSpaces(r.Context(), s.org(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

func (s *Server) handleSpaceGet(w http.ResponseWriter, r *http.Request) {
	rec, err := s.users.GetSpace(r.Context(), s.org(r), r.PathValue("id"))
	if err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleSpaceUpdate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name        *string `json:"name"`
		Description *string `json:"description"`
		Position    *int    `json:"position"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	before, serr := s.users.GetSpace(r.Context(), s.org(r), r.PathValue("id"))
	if serr != nil {
		s.writeUserErr(w, serr, "space")
		return
	}
	rec, err := s.users.UpdateSpace(r.Context(), r.PathValue("id"), body.Name, body.Description, body.Position)
	if err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	// RENAME FORWARDING (add-orgs-tenancy 3.1): a changed slug records
	// the old label in slug_history (the last-resort 301 seam — current
	// owner wins, aliases prune) and prunes the rows the new label
	// supersedes.
	if s.orgs != nil && rec.Slug != before.Slug {
		if herr := s.orgs.SlugRenamed(r.Context(), rec.OrgID, orgs.KindSpace, rec.ID, before.Slug, rec.Slug); herr != nil {
			s.log.Error("orgs: record space slug change failed", "space", rec.ID, "err", herr.Error())
		}
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "space.update", Target: "space:" + rec.ID,
		After: map[string]any{"name": rec.Name, "description": rec.Description,
			"position": rec.Position, "slug": rec.Slug}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleSpaceDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	// The pre-delete read names the members in the audit row (the FK's
	// SET NULL ungroups them silently otherwise).
	rec, err := s.users.GetSpace(r.Context(), s.org(r), id)
	if err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	if _, serr := s.users.GetSpace(r.Context(), s.org(r), id); serr != nil {
		s.writeUserErr(w, serr, "space")
		return
	}
	ok, err := s.users.DeleteSpace(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "space-not-found", Message: "no such space"})
		return
	}
	// A deleted space's history rows die with it (a stale link to a dead
	// entity is a genuine 404, never a forward).
	if s.orgs != nil {
		if herr := s.orgs.ForgetSlugHistory(r.Context(), rec.OrgID, orgs.KindSpace, id); herr != nil {
			s.log.Error("orgs: forget space slug history failed", "space", id, "err", herr.Error())
		}
	}
	p := auth.PrincipalFromContext(r.Context())
	members := make([]string, 0, len(rec.Members))
	for _, m := range rec.Members {
		members = append(members, m.ProjectID)
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "space.delete", Target: "space:" + id,
		After: map[string]any{"name": rec.Name, "ungrouped_projects": members}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// handleSpaceProjectAssign puts a project into a space (audited — the
// assignment changes both navigation grouping and which grants reach
// the project's viewers).
func (s *Server) handleSpaceProjectAssign(w http.ResponseWriter, r *http.Request) {
	spaceID, project := r.PathValue("id"), r.PathValue("project")
	p := auth.PrincipalFromContext(r.Context())
	if _, serr := s.users.GetSpace(r.Context(), s.org(r), spaceID); serr != nil {
		s.writeUserErr(w, serr, "space")
		return
	}
	if err := s.users.AssignProject(r.Context(), spaceID, project, p.Actor()); err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "space.project.assign", Target: "space:" + spaceID + ":" + project,
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"space_id": spaceID, "project": project,
	}})
}

// handleSpaceProjectUnassign removes a project from its space (audited;
// the project becomes ungrouped — nothing else changes).
func (s *Server) handleSpaceProjectUnassign(w http.ResponseWriter, r *http.Request) {
	spaceID, project := r.PathValue("id"), r.PathValue("project")
	p := auth.PrincipalFromContext(r.Context())
	if _, serr := s.users.GetSpace(r.Context(), s.org(r), spaceID); serr != nil {
		s.writeUserErr(w, serr, "space")
		return
	}
	if err := s.users.UnassignProject(r.Context(), spaceID, project); err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "space.project.unassign", Target: "space:" + spaceID + ":" + project,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- space settings KV (the middle plane) --------------------------------------

// spaceOrgGate is the settings/role lanes' shared org pre-check
// (add-audit-fixes-3 finding 1): the SAME GetSpace(s.org(r), id)
// scoping the sibling CRUD lanes carry — an org-bound principal
// naming a foreign-org space answers the byte-identical no-leak 404
// (writeSpaceErr's ErrSpaceNotFound shape), never the store's
// org-blind read/write. Returns false when the response was written.
func (s *Server) spaceOrgGate(w http.ResponseWriter, r *http.Request, spaceID string) bool {
	if _, serr := s.users.GetSpace(r.Context(), s.org(r), spaceID); serr != nil {
		s.writeSpaceErr(w, serr)
		return false
	}
	return true
}

func (s *Server) handleSpaceSettingsGet(w http.ResponseWriter, r *http.Request) {
	if !s.spaceOrgGate(w, r, r.PathValue("id")) {
		return
	}
	entries, aerr := s.q.ListSpaceSettings(r.Context(), s.org(r), r.PathValue("id"))
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": entries})
}

func (s *Server) handleSpaceSettingsSet(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Values map[string]json.RawMessage `json:"values"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if body.Values == nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-settings-body",
			Message: `body needs a "values" object: {"values": {key: value, …}}`})
		return
	}
	spaceID := r.PathValue("id")
	if !s.spaceOrgGate(w, r, spaceID) {
		return
	}
	// THE SAVE-TIME HOOK (add-js-detector-runtime task 7 — routes_settings.go's
	// jsPolicyHook): the space plane's fingerprint_policy resolves its js:g.*
	// and js:s.* against the detectors table in the org before the write.
	if !s.jsPolicyHook(w, r, triage.PolicyVantage{Plane: triage.PolicyPlaneSpace, Org: s.org(r), Space: spaceID},
		body.Values[triage.ProjectFingerprintKey]) {
		return
	}
	if aerr := s.q.SetSpaceSettings(r.Context(), s.org(r), spaceID, settingsActor(r), body.Values); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "space.settings.set", Target: "space-settings:" + spaceID,
		After: map[string]any{"keys": sortedJSONKeys(body.Values)}, SourceIP: s.clientIP(r),
	})
	entries, aerr := s.q.ListSpaceSettings(r.Context(), s.org(r), spaceID)
	if aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	writeJSONRaw(w, http.StatusOK, map[string]any{"data": entries})
}

func (s *Server) handleSpaceSettingsDelete(w http.ResponseWriter, r *http.Request) {
	spaceID, key := r.PathValue("id"), r.PathValue("key")
	if !s.spaceOrgGate(w, r, spaceID) {
		return
	}
	if aerr := s.q.DeleteSpaceSetting(r.Context(), s.org(r), spaceID, key); aerr != nil {
		s.writeErr(w, aerr)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: settingsActor(r), Action: "space.settings.delete",
		Target: "space-settings:" + spaceID + ":" + key, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- space-grant roles (group + user lanes) --------------------------------------

func (s *Server) handleUserSpaceRoleSet(w http.ResponseWriter, r *http.Request) {
	var body roleSetBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	id, spaceID := r.PathValue("id"), r.PathValue("space")
	p := auth.PrincipalFromContext(r.Context())
	if !s.spaceOrgGate(w, r, spaceID) {
		return
	}
	if err := s.users.SetUserSpaceRole(r.Context(), s.org(r), id, spaceID, body.Role, body.StandingFilter, p.Actor()); err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.space_role.set", Target: "user:" + id + ":" + spaceID,
		After:    map[string]any{"role": body.Role, "standing_filter": body.StandingFilter != ""},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"user_id": id, "space_id": spaceID, "role": body.Role, "standing_filter": body.StandingFilter,
	}})
}

func (s *Server) handleUserSpaceRoleClear(w http.ResponseWriter, r *http.Request) {
	id, spaceID := r.PathValue("id"), r.PathValue("space")
	if !s.spaceOrgGate(w, r, spaceID) {
		return
	}
	if err := s.users.ClearUserSpaceRole(r.Context(), s.org(r), id, spaceID); err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "user.space_role.clear", Target: "user:" + id + ":" + spaceID,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleGroupSpaceRoleSet(w http.ResponseWriter, r *http.Request) {
	var body roleSetBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	id, spaceID := r.PathValue("id"), r.PathValue("space")
	p := auth.PrincipalFromContext(r.Context())
	if !s.spaceOrgGate(w, r, spaceID) {
		return
	}
	if err := s.users.SetGroupSpaceRole(r.Context(), s.org(r), id, spaceID, body.Role, body.StandingFilter, p.Actor()); err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.space_role.set", Target: "group:" + id + ":" + spaceID,
		After:    map[string]any{"role": body.Role, "standing_filter": body.StandingFilter != ""},
		SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"group_id": id, "space_id": spaceID, "role": body.Role, "standing_filter": body.StandingFilter,
	}})
}

func (s *Server) handleGroupSpaceRoleClear(w http.ResponseWriter, r *http.Request) {
	id, spaceID := r.PathValue("id"), r.PathValue("space")
	if !s.spaceOrgGate(w, r, spaceID) {
		return
	}
	if err := s.users.ClearGroupSpaceRole(r.Context(), s.org(r), id, spaceID); err != nil {
		s.writeSpaceErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "group.space_role.clear", Target: "group:" + id + ":" + spaceID,
		SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- error mapping ----------------------------------------------------------------

// writeSpaceErr maps space-store errors to honest status codes: 404
// unknown (space / user / group / project), 409 duplicates, 400
// validation. Falls back to the user-store mapper for the shared
// principals.
func (s *Server) writeSpaceErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrSpaceNotFound):
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "space-not-found",
			Message: "no such space"})
	case errors.Is(err, auth.ErrSpaceNameTaken):
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "space-name-taken",
			Message: "that space name is already in use"})
	default:
		s.writeUserErr(w, err, "space")
	}
}
