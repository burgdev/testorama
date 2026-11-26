// Orgs API routes (openspec add-orgs-tenancy slice 3): the ROOT plane
// (org CRUD — the saas-root lane riding the landed instance_admin
// operations plane, orgs:read|write, audited) and the ORG ADMIN surface
// (one org's members, settings tier and tokens — the org-governance
// plane: owner/admin via OrgGovScopes, org-bound to their OWN org).
//
// Plane laws (the landed RBAC three-plane model, unchanged):
//   - org CRUD is INSTANCE-plane (KindGlobal + orgs:scopes): an org
//     owner's content wildcard NEVER opens it (the middleware's star
//     gate); the instance flag / operator token / an admin-issued
//     explicit grant reaches it.
//   - the per-org surface (members/settings/tokens) is ORG-GOVERNANCE
//     (KindOrgGov): plane-pure GovGrants, org-bound principals see
//     their own org ONLY — a foreign org id answers the same 404 as an
//     unknown one (no existence oracle).
//   - the org admin stays CONTENT-BLIND (the ruling): this surface
//     governs members and settings; test content remains the content
//     plane's lanes.
package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/orgs"
	"github.com/burgdev/testorama/internal/triage"
)

func (s *Server) routesOrgs(m *http.ServeMux) {
	// The ROOT plane (instance-scope): org lifecycle + the org LIST.
	m.HandleFunc("POST /api/v1/admin/orgs", s.handleOrgCreate)
	m.HandleFunc("GET /api/v1/admin/orgs", s.handleOrgList)
	m.HandleFunc("PUT /api/v1/admin/orgs/{id}", s.handleOrgUpdate)
	m.HandleFunc("DELETE /api/v1/admin/orgs/{id}", s.handleOrgDelete)
	// The ORG ADMIN surface (org governance): detail, members, the
	// settings tier, the org's PATs.
	m.HandleFunc("GET /api/v1/admin/orgs/{id}", s.handleOrgGet)
	m.HandleFunc("GET /api/v1/admin/orgs/{id}/members", s.handleOrgMembers)
	m.HandleFunc("GET /api/v1/admin/orgs/{id}/settings", s.handleOrgSettingsGet)
	m.HandleFunc("PUT /api/v1/admin/orgs/{id}/settings", s.handleOrgSettingsSet)
	m.HandleFunc("DELETE /api/v1/admin/orgs/{id}/settings/{key}", s.handleOrgSettingsDelete)
	m.HandleFunc("GET /api/v1/admin/orgs/{id}/tokens", s.handleOrgTokensList)
	m.HandleFunc("DELETE /api/v1/admin/orgs/{id}/tokens/{key}", s.handleOrgTokenRevoke)
}

// orgScope resolves the org an org-addressed route works on: the
// org-bound principal's OWN org (a foreign id is the same 404 as an
// unknown one — no existence oracle), any org for the instance scope
// (the operator token) and for the instance_admin flag (the operations
// plane reaches every org's governance surface — the same lane the
// org-role seam grants). Returns "" when the response was written.
func (s *Server) orgScope(w http.ResponseWriter, r *http.Request, id string) string {
	if p := auth.PrincipalFromContext(r.Context()); p != nil && !p.InstanceAdmin {
		if stamp := s.org(r); stamp != "" && stamp != id {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "org-not-found",
				Message: "no such org"})
			return ""
		}
	}
	if id == "" || strings.HasPrefix(id, "/") {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "org-not-found",
			Message: "no such org"})
		return ""
	}
	return id
}

// orgRootStamp resolves the tenant stamp that binds the ROOT plane
// and the admin analytics surfaces for org-bound principals
// (add-audit-fixes-3 findings 2+4): the principal's org stamp — ""
// for the instance plane (the operator token, the instance_admin
// operations flag — both keep today's whole-instance behavior).
func (s *Server) orgRootStamp(r *http.Request) string {
	if p := auth.PrincipalFromContext(r.Context()); p != nil && p.InstanceAdmin {
		return ""
	}
	return s.org(r)
}

// --- the root plane (instance scope) ----------------------------------------------

type orgBody struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

// orgsPlane guards hand-built test servers (orgs.Store is wired in
// NewWithOptions; a bare &Server has none — the surface answers 503,
// never a nil panic).
func (s *Server) orgsPlane(w http.ResponseWriter) bool {
	if s.orgs == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "orgs-unavailable", Message: "the org plane is not wired on this server"})
		return false
	}
	return true
}

func (s *Server) handleOrgCreate(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	// ORG CREATION IS INSTANCE-PLANE (add-audit-fixes-3 finding 4): an
	// org-stamped credential (an operator-issued orgs:write key) never
	// mints a NEW tenant from inside an existing one — the star gate's
	// narrow-scope carve-out ends here, at the handler.
	if stamp := s.orgRootStamp(r); stamp != "" {
		p := auth.PrincipalFromContext(r.Context())
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: p.Actor(), Action: "org.create.denied", Target: "org-plane",
			After: map[string]any{"reason": "org-bound principal", "org": stamp}, SourceIP: s.clientIP(r),
		})
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403, Code: "org-create-instance-plane",
			Message:  "org creation is the instance plane",
			Guidance: "only the operator token, an instance_admin principal or an unstamped (instance) key may create orgs"})
		return
	}
	var body orgBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	rec, err := s.orgs.CreateOrg(r.Context(), body.Slug, body.Name)
	if err != nil {
		s.writeOrgErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "org.create", Target: "org:" + rec.ID,
		After: map[string]any{"slug": rec.Slug, "name": rec.Name}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": rec})
}

func (s *Server) handleOrgList(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	rows, err := s.orgs.ListOrgs(r.Context())
	if err != nil {
		s.writeErr(w, err)
		return
	}
	// METADATA-ONLY DISCOVERABILITY, BOUND TO THE STAMP (add-audit-
	// fixes-3 finding 4; owner ruling: "org listing stays metadata-only
	// discoverable"): an org-stamped principal still lists — but only
	// their OWN org's metadata row, never the instance-wide census. The
	// instance plane ("", operator/instance_admin) is unchanged.
	if stamp := s.orgRootStamp(r); stamp != "" {
		bound := make([]*orgs.OrgRecord, 0, 1)
		for _, o := range rows {
			if o.ID == stamp {
				bound = append(bound, o)
			}
		}
		rows = bound
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

func (s *Server) handleOrgUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id := s.orgScope(w, r, r.PathValue("id"))
	if id == "" {
		return
	}
	var body struct {
		Name *string `json:"name"`
		Slug *string `json:"slug"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	before, err := s.orgs.GetOrg(r.Context(), id)
	if err != nil {
		s.writeOrgErr(w, err)
		return
	}
	rec, err := s.orgs.UpdateOrg(r.Context(), id, body.Name, body.Slug)
	if err != nil {
		s.writeOrgErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "org.update", Target: "org:" + id,
		Before: map[string]any{"slug": before.Slug, "name": before.Name},
		After:  map[string]any{"slug": rec.Slug, "name": rec.Name}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleOrgDelete(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id := s.orgScope(w, r, r.PathValue("id"))
	if id == "" {
		return
	}
	before, err := s.orgs.GetOrg(r.Context(), id)
	if err != nil {
		s.writeOrgErr(w, err)
		return
	}
	if err := s.orgs.DeleteOrg(r.Context(), id); err != nil {
		s.writeOrgErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "org.delete", Target: "org:" + id,
		Before: map[string]any{"slug": before.Slug, "name": before.Name}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- the org admin surface (org governance) ----------------------------------------

func (s *Server) handleOrgGet(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id := s.orgScope(w, r, r.PathValue("id"))
	if id == "" {
		return
	}
	rec, err := s.orgs.GetOrg(r.Context(), id)
	if err != nil {
		s.writeOrgErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleOrgMembers(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id := s.orgScope(w, r, r.PathValue("id"))
	if id == "" {
		return
	}
	if _, err := s.orgs.GetOrg(r.Context(), id); err != nil {
		s.writeOrgErr(w, err)
		return
	}
	rows, err := s.orgs.ListMembers(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

// --- the org settings tier (task 3.2) ----------------------------------------------

func (s *Server) handleOrgSettingsGet(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id := s.orgScope(w, r, r.PathValue("id"))
	if id == "" {
		return
	}
	if _, err := s.orgs.GetOrg(r.Context(), id); err != nil {
		s.writeOrgErr(w, err)
		return
	}
	entries, err := s.orgs.ListSettings(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": entries})
}

func (s *Server) handleOrgSettingsSet(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id := s.orgScope(w, r, r.PathValue("id"))
	if id == "" {
		return
	}
	if _, err := s.orgs.GetOrg(r.Context(), id); err != nil {
		s.writeOrgErr(w, err)
		return
	}
	var body struct {
		Values map[string]string `json:"values"`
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
	p := auth.PrincipalFromContext(r.Context())
	// THE SAVE-TIME HOOK (add-js-detector-runtime task 7 — routes_settings.go's
	// jsPolicyHook): the org plane's fingerprint_policy resolves its js:g.*
	// against the detectors table in THIS org before the atomic batch lands.
	if !s.jsPolicyHook(w, r, triage.PolicyVantage{Plane: triage.PolicyPlaneOrg, Org: id},
		json.RawMessage(body.Values[triage.ProjectFingerprintKey])) {
		return
	}
	// ATOMIC batch: every key validates before any write, all rows land
	// in one transaction — a refused key persists NOTHING and the audit
	// row below exists only for a fully-committed batch.
	keys, err := s.orgs.SetSettings(r.Context(), id, body.Values, p.Actor())
	if err != nil {
		s.writeOrgErr(w, err)
		return
	}
	// The audit row names KEYS only — a secret-class write never lands
	// its value in the audit log (the instance settings law).
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "org.settings.set", Target: "org-settings:" + id,
		After: map[string]any{"keys": keys}, SourceIP: s.clientIP(r),
	})
	entries, err := s.orgs.ListSettings(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": entries})
}

func (s *Server) handleOrgSettingsDelete(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id, key := r.PathValue("id"), r.PathValue("key")
	if s.orgScope(w, r, id) == "" {
		return
	}
	if _, err := s.orgs.GetOrg(r.Context(), id); err != nil {
		s.writeOrgErr(w, err)
		return
	}
	if err := s.orgs.DeleteSetting(r.Context(), id, key); err != nil {
		if errors.Is(err, orgs.ErrSettingNotFound) {
			s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "setting-not-found",
				Message: "no such setting"})
			return
		}
		s.writeErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "org.settings.delete",
		Target: "org-settings:" + id + ":" + key, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- the org's PATs (task 3.3) -----------------------------------------------------

// handleOrgTokensList reads the org's PATs (the me-plane-minted keys —
// created_by user:<id>; NO hashes, NO secrets: names, scopes, projects,
// revocation state). Governance view: an org admin audits what machine
// credentials reach their org (rule B6 keeps every one of them
// org-bound).
func (s *Server) handleOrgTokensList(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id := s.orgScope(w, r, r.PathValue("id"))
	if id == "" {
		return
	}
	if _, err := s.orgs.GetOrg(r.Context(), id); err != nil {
		s.writeOrgErr(w, err)
		return
	}
	if s.keys == nil {
		s.writeJSON(w, http.StatusOK, map[string]any{"data": []any{}})
		return
	}
	all, err := s.keys.List(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	out := make([]*auth.KeyRecord, 0, len(all))
	for _, k := range all {
		if strings.HasPrefix(k.CreatedBy, "user:") {
			out = append(out, k)
		}
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

// handleOrgTokenRevoke revokes one of the org's PATs (audited; the
// me-plane's own revoke stays the member's self-service lane — this is
// the admin's emergency lane).
func (s *Server) handleOrgTokenRevoke(w http.ResponseWriter, r *http.Request) {
	if !s.orgsPlane(w) {
		return
	}
	id, key := r.PathValue("id"), r.PathValue("key")
	if s.orgScope(w, r, id) == "" {
		return
	}
	if s.keys == nil {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "token-not-found",
			Message: "no such token"})
		return
	}
	rec, err := s.keys.Get(r.Context(), id, key)
	if err != nil || rec == nil || rec.Revoked || !strings.HasPrefix(rec.CreatedBy, "user:") {
		// Unknown, foreign-org, already-revoked or not-a-PAT: the same
		// 404 — no oracle which one it was.
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "token-not-found",
			Message: "no such token"})
		return
	}
	// id (the URL org, orgScope-validated above) is also the revoke's
	// org predicate — the lane already resolved the row inside that org
	// (keys.Get), the store call now carries the same scoping.
	if _, err := s.keys.Revoke(r.Context(), id, key); err != nil {
		s.writeErr(w, err)
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: "org.token.revoke", Target: "key:" + key,
		After: map[string]any{"org": id, "revoked": true}, SourceIP: s.clientIP(r),
	})
	w.WriteHeader(http.StatusNoContent)
}

// --- error mapping ------------------------------------------------------------------

// writeOrgErr maps org-store errors to honest status codes: 404 unknown
// org, 409 slug taken / non-empty org / last-org, 400 validation.
func (s *Server) writeOrgErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, orgs.ErrOrgNotFound):
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "org-not-found",
			Message: "no such org"})
	case errors.Is(err, orgs.ErrSlugTaken):
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "org-slug-taken",
			Message: "that org slug is already in use"})
	case errors.Is(err, orgs.ErrSlugInvalid):
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-org-slug",
			Message:  err.Error(),
			Guidance: "org slugs are the URL identity: 1-20 chars, lowercase letters, digits and inner hyphens"})
	case errors.Is(err, orgs.ErrOrgNotEmpty):
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "org-not-empty",
			Message:  err.Error(),
			Guidance: "remove the org's members, projects, spaces and keys first — tenancy data is never silently destroyed"})
	case errors.Is(err, orgs.ErrLastOrg):
		s.writeJSON(w, 409, &ingest.APIError{Status: 409, Code: "last-org",
			Message:  err.Error(),
			Guidance: "every row is org-stamped — an instance needs at least one org"})
	case errors.Is(err, orgs.ErrSettingNotFound):
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "setting-not-found",
			Message: "no such setting"})
	default:
		// Validation errors (bad names, typed setting violations) are
		// 400s naming the law; a wrapped APIError keeps its shape;
		// everything else is opaque 500 via the shared mapper.
		var apiErr *ingest.APIError
		if errors.As(err, &apiErr) {
			s.writeJSON(w, apiErr.Status, apiErr)
			return
		}
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-org", Message: err.Error()})
	}
}
