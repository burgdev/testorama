// Admin surface (specs 08/09): API-key CRUD (the plaintext token is
// returned exactly once, at creation), runtime settings (secrets
// write-only, locked env wins), the audit query and the config-ops
// endpoints (status / export / reload). All routes carry admin-surface
// scopes — the middleware is still the only enforcement point.
package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
)

func (s *Server) routesAdmin(m *http.ServeMux) {
	m.HandleFunc("POST /api/v1/admin/keys", s.handleKeyCreate)
	m.HandleFunc("GET /api/v1/admin/keys", s.handleKeyList)
	m.HandleFunc("GET /api/v1/admin/keys/{id}", s.handleKeyGet)
	m.HandleFunc("DELETE /api/v1/admin/keys/{id}", s.handleKeyRevoke)
	m.HandleFunc("GET /api/v1/settings", s.handleSettingsList)
	m.HandleFunc("PUT /api/v1/settings", s.handleSettingsSet)
	m.HandleFunc("DELETE /api/v1/settings/{name}", s.handleSettingsDelete)
	m.HandleFunc("GET /api/v1/admin/audit", s.handleAuditList)
	m.HandleFunc("GET /api/v1/admin/config/export", s.handleConfigExport)
	m.HandleFunc("GET /api/v1/admin/config/status", s.handleConfigStatus)
	m.HandleFunc("POST /api/v1/admin/config/reload", s.handleConfigReload)
}

// --- API keys -----------------------------------------------------------------

type keyCreateBody struct {
	Name             string   `json:"name"`
	Projects         []string `json:"projects"`
	Scopes           []string `json:"scopes"`
	Role             string   `json:"role"`
	PinnedAPIVersion string   `json:"pinned_api_version"`
	ExpiresAt        string   `json:"expires_at"` // RFC3339; empty = no expiry
	// Org names the tenant (slice 2): the stamped caller context supplies
	// it; the INSTANCE-scope operator may override it explicitly (rule B6:
	// a key never works across orgs — the middleware's org gate enforces
	// it at use whatever scopes the key carries).
	Org string `json:"org"`
}

// keysAvailable guards the key admin surface: none mode has no key
// authentication at all (create keys after switching to keys/single-admin).
func (s *Server) keysAvailable(w http.ResponseWriter) bool {
	if s.keys == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code:     "keys-unavailable",
			Message:  "API keys are not active in auth mode none",
			Guidance: "set auth.mode keys (or single-admin) and restart to manage API keys"})
		return false
	}
	return true
}

func (s *Server) handleKeyCreate(w http.ResponseWriter, r *http.Request) {
	if !s.keysAvailable(w) {
		return
	}
	var body keyCreateBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	if strings.TrimSpace(body.Name) == "" {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "name-required",
			Message: "keys need a name (they surface in audit rows and last-used reports)"})
		return
	}
	var expires *time.Time
	if body.ExpiresAt != "" {
		t, err := time.Parse(time.RFC3339, body.ExpiresAt)
		if err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-expiry",
				Message: "expires_at must be RFC3339, got " + strconv.Quote(body.ExpiresAt)})
			return
		}
		expires = &t
	}
	p := auth.PrincipalFromContext(r.Context())
	org := s.org(r)
	if o := strings.TrimSpace(body.Org); o != "" {
		if org != "" && o != org {
			s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403, Code: "forbidden",
				Message: "an org-bound admin mints keys in their own org only"})
			return
		}
		org = o
	}
	if org == "" {
		org = model.DefaultOrgID // the operator plane keys the default org until the root plane (slice 3)
	}
	token, rec, err := s.keys.Create(r.Context(), auth.NewKey{
		Name: body.Name, Org: org, Projects: body.Projects, Scopes: body.Scopes, Role: body.Role,
		PinnedVersion: body.PinnedAPIVersion, ExpiresAt: expires,
		CreatedBy: p.Actor(),
	}, s.versions.ValidateDefault)
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-key", Message: err.Error()})
		return
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: auth.AuditKeyCreate, Target: "key:" + rec.ID,
		After: map[string]any{"name": rec.Name, "projects": rec.Projects,
			"scopes": rec.Scopes, "pinned_api_version": rec.PinnedVersion},
		SourceIP: s.clientIP(r),
	})
	// The token exists exactly once: here, never again.
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": rec, "token": token})
}

func (s *Server) handleKeyList(w http.ResponseWriter, r *http.Request) {
	if !s.keysAvailable(w) {
		return
	}
	keys, err := s.keys.List(r.Context(), s.org(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": keys})
}

func (s *Server) handleKeyGet(w http.ResponseWriter, r *http.Request) {
	if !s.keysAvailable(w) {
		return
	}
	rec, err := s.keys.Get(r.Context(), s.org(r), r.PathValue("id"))
	if err != nil {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "key-not-found", Message: "no such key"})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rec})
}

func (s *Server) handleKeyRevoke(w http.ResponseWriter, r *http.Request) {
	if !s.keysAvailable(w) {
		return
	}
	id := r.PathValue("id")
	ok, err := s.keys.Revoke(r.Context(), id)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "key-not-found", Message: "no such key"})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: auth.AuditKeyRevoke, Target: "key:" + id,
		After: map[string]any{"revoked": true}, SourceIP: s.clientIP(r),
	})
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"id": id, "revoked": true}})
}

// --- settings ------------------------------------------------------------------

type settingBody struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Secret bool   `json:"secret"`
}

func (s *Server) handleSettingsList(w http.ResponseWriter, r *http.Request) {
	list, err := s.settings.List(r.Context())
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

func (s *Server) handleSettingsSet(w http.ResponseWriter, r *http.Request) {
	var body settingBody
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&body); err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-json", Message: err.Error()})
		return
	}
	p := auth.PrincipalFromContext(r.Context())
	// Admin-token rotation is DIGEST-routed (spec 09 secrets lifecycle):
	// the stored row must be the sha256-hex digest, exactly like bootstrap —
	// storing the raw token here would both leave plaintext at rest AND
	// break the next boot's hex.DecodeString → permanent admin lockout.
	// Shape-validated so a typo'd value cannot silently brick the surface.
	if body.Name == "auth.admin_token" {
		if !auth.ValidTokenFormat(body.Value) {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-token",
				Message:  "admin token must be a tor_-prefixed token (mint one via the keys API or NewToken)",
				Guidance: "the token is stored as a sha256 digest and shown nowhere — keep your copy before saving"})
			return
		}
		view, err := s.settings.SetAdminToken(r.Context(), body.Value, p.Actor(), s.clientIP(r))
		if errors.Is(err, config.ErrLockedEnv) {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "locked-by-env",
				Message: err.Error(), Guidance: "unset TESTORAMA_ADMIN_TOKEN to manage the admin token at runtime"})
			return
		}
		if err != nil {
			s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-setting", Message: err.Error()})
			return
		}
		if s.authmw != nil { // keep the running middleware's digest in sync
			s.authmw.SetAdminHash(auth.DigestToken(body.Value))
		}
		s.writeJSON(w, http.StatusOK, map[string]any{"data": view})
		return
	}
	// Mid-life storage moves are REFUSED while blobs exist (openspec
	// add-orgs-tenancy rule 7b context + proposal B2: copy-then-cutover is
	// a v1 NON-GOAL — existing content lives under the OLD backend's keys;
	// switching the pointer would orphan every blob). A same-value re-set
	// is a no-op and stays allowed.
	if body.Name == "storage.url" && body.Value != s.effectiveStorageURL(r) {
		var blobs int64
		if err := s.db.Read.QueryRowContext(r.Context(),
			`SELECT COUNT(*) FROM blobs`).Scan(&blobs); err == nil && blobs > 0 {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "storage-move-refused",
				Message:  fmt.Sprintf("cannot change the storage backend while %d blob(s) exist", blobs),
				Guidance: "mid-life storage moves are not supported in v1 (copy-then-cutover is a non-goal): drain storage via retention/GC first, or keep the current backend"})
			return
		}
	}
	view, err := s.settings.Set(r.Context(), body.Name, body.Value, body.Secret,
		p.Actor(), s.clientIP(r))
	if errors.Is(err, config.ErrLockedEnv) {
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "locked-by-env",
			Message: err.Error(), Guidance: "unset the environment variable to manage this setting at runtime"})
		return
	}
	if err != nil {
		s.writeJSON(w, 400, &ingest.APIError{Status: 400, Code: "bad-setting", Message: err.Error()})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": view})
}

func (s *Server) handleSettingsDelete(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	p := auth.PrincipalFromContext(r.Context())
	ok, err := s.settings.Delete(r.Context(), name, p.Actor(), s.clientIP(r))
	if err != nil {
		s.writeErr(w, err)
		return
	}
	if !ok {
		s.writeJSON(w, 404, &ingest.APIError{Status: 404, Code: "setting-not-found", Message: "no such setting"})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{"name": name, "deleted": true}})
}

// effectiveStorageURL resolves the storage backend the server is CURRENTLY
// serving from: the DB settings row when set, else the boot config.
func (s *Server) effectiveStorageURL(r *http.Request) string {
	if v, ok, err := s.settings.Get(r.Context(), "storage.url"); err == nil && ok {
		return v.Value
	}
	return s.cfg.StorageURL
}

// --- audit ---------------------------------------------------------------------

func (s *Server) handleAuditList(w http.ResponseWriter, r *http.Request) {
	limit, offset := int64(100), int64(0)
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n > 0 && n <= 1000 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 32); err == nil && n > 0 {
			offset = n
		}
	}
	rows, err := s.audit.List(r.Context(), limit, offset)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

// --- config ops ----------------------------------------------------------------

func (s *Server) handleConfigExport(w http.ResponseWriter, r *http.Request) {
	effective := r.URL.Query().Get("effective") == "1" || r.URL.Query().Get("effective") == "true"
	if s.cfgMgr == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "no-manager", Message: "config manager not wired on this server"})
		return
	}
	out := config.ExportYAML(s.cfgMgr.Current(), effective)
	p := auth.PrincipalFromContext(r.Context())
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: auth.AuditConfigExport, Target: "config",
		After: map[string]any{"effective": effective}, SourceIP: s.clientIP(r),
	})
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(out)
}

func (s *Server) handleConfigStatus(w http.ResponseWriter, r *http.Request) {
	if s.cfgMgr == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "no-manager", Message: "config manager not wired on this server"})
		return
	}
	snap := s.cfgMgr.Current()
	out := map[string]any{
		"loaded_at":    snap.LoadedAt.UTC().Format(time.RFC3339),
		"pending_boot": snap.PendingBoot,
		"sources":      snap.Sources,
	}
	if snap.Err != nil {
		out["status"] = "drift"
		out["last_error"] = snap.Err.Error()
	} else {
		out["status"] = "ok"
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleConfigReload(w http.ResponseWriter, r *http.Request) {
	if s.cfgMgr == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "no-manager", Message: "config manager not wired on this server"})
		return
	}
	old := s.cfgMgr.Current()
	snap, err := s.cfgMgr.Reload()
	p := auth.PrincipalFromContext(r.Context())
	action := auth.AuditConfigReload
	if err != nil {
		action = auth.AuditConfigReloadReject
	}
	s.audit.Record(r.Context(), auth.AuditEntry{
		Actor: p.Actor(), Action: action, Target: "config",
		Before:   map[string]any{"diff": config.DiffSummary(old, s.cfgMgr.Current())},
		SourceIP: s.clientIP(r),
	})
	if err != nil {
		// The rejected-reload ops ALARM (event_outbox) is emitted by the
		// manager hook wired in NewWithOptions — one emission point covers
		// API- and watcher-triggered reloads alike.
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "config-rejected",
			Message:  "reload rejected; last good config kept",
			Guidance: fmt.Sprintf("fix the config dir: %v", err)})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"status": "ok", "loaded_at": snap.LoadedAt.UTC().Format(time.RFC3339),
		"pending_boot": snap.PendingBoot,
	}})
}
