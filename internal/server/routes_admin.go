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
	"github.com/burgdev/testorama/internal/blobledger"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/triage"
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

// mintedKey is a mint answer's `data`: the key record with the one-time
// token beside it (fix-alpha3-key-and-error-contract). An anonymous
// embedding of the record — encoding/json flattens the record's fields,
// so `data` is the record the list and the read answer, field for field,
// with `token` added. The record type itself (auth.KeyRecord — what the
// list, the read and the audit rows marshal) gains no token field: the
// plaintext exists only in this envelope, and the top-level `token` of
// the same answer (kept for older clients until its dated removal)
// carries the same value.
type mintedKey struct {
	*auth.KeyRecord
	Token string `json:"token"`
}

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
	// The token exists exactly once: here, never again — under `data` beside
	// the record, and at the top level for older clients.
	s.writeJSON(w, http.StatusCreated, map[string]any{"data": mintedKey{KeyRecord: rec, Token: token}, "token": token})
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
	// CALLER-ORG PREDICATE (add-audit-fixes-4 finding 4): the revoke
	// resolves inside the caller's org — an org-A keys:write key
	// revoking org-B's credential answered 200 {revoked:true} while the
	// org-scoped GET of the same id 404'd. Foreign org is the same
	// not-found as unknown (no existence oracle; "" = operator).
	ok, err := s.keys.Revoke(r.Context(), s.org(r), id)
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

// instancePlaneGate is the settings/config plane's tenant law
// (add-audit-fixes-4 finding 1): the INSTANCE plane — runtime settings,
// the admin-token rotation above all, the global export/import lanes,
// config export — answers only to instance-plane principals (the
// operator token, the instance_admin flag, an UNSTAMPED operator key;
// orgRootStamp's "" plane). An org-stamped credential — even a
// deliberate narrow settings:write/settings:read delegation — stops at
// its tenant boundary: no org-bound principal may rotate
// auth.admin_token, read or write instance settings, or export the
// instance config (an org-A settings:write key used to rotate the
// instance admin token and the NEW token authenticated as instance
// admin). Uniform 403 shape for every surface so probes byte-compare.
// Returns false when the response (403 + audit row) was written.
func (s *Server) instancePlaneGate(w http.ResponseWriter, r *http.Request, surface string) bool {
	if stamp := s.orgRootStamp(r); stamp != "" {
		p := auth.PrincipalFromContext(r.Context())
		s.audit.Record(r.Context(), auth.AuditEntry{
			Actor: p.Actor(), Action: "instance-plane.denied", Target: surface,
			After: map[string]any{"reason": "org-bound principal", "org": stamp}, SourceIP: s.clientIP(r),
		})
		s.writeJSON(w, http.StatusForbidden, &ingest.APIError{Status: 403, Code: "instance-plane-only",
			Message:  surface + " is the instance plane",
			Guidance: "only the operator token, an instance_admin principal or an unstamped (instance) key may use this surface"})
		return false
	}
	return true
}

type settingBody struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Secret bool   `json:"secret"`
}

func (s *Server) handleSettingsList(w http.ResponseWriter, r *http.Request) {
	if !s.instancePlaneGate(w, r, "settings") {
		return
	}
	list, err := s.settings.List(r.Context())
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": list})
}

func (s *Server) handleSettingsSet(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW FIRST (finding 1): the gate runs before the
	// body is even parsed — an org-stamped caller never reaches the
	// admin-token rotation lane, whatever the body carries.
	if !s.instancePlaneGate(w, r, "settings") {
		return
	}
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
	// The cold root does not move while objects stand in it
	// (add-cold-storage-tier, design §2.1 C1): their rows name the root,
	// not the URL.
	if body.Name == "storage.cold_url" && body.Value != s.effectiveStorageColdURL(r) {
		cold, err := blobledger.AnyCold(r.Context(), s.db.Read)
		if err != nil {
			s.writeErr(w, err)
			return
		}
		if cold {
			s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "storage-move-refused",
				Message:  "cannot change the cold storage root while objects are cold",
				Guidance: "leave the tier first: copy the cold objects back to the hot root, unset storage.cold_url and run the gc job, which turns their rows hot"})
			return
		}
	}
	// THE SAVE-TIME HOOK (add-js-detector-runtime task 7 — routes_settings.go's
	// jsPolicyHook): the instance plane's fingerprint policy row never names a
	// js:* entry (the operator planes' grammar) — refused before the write.
	if body.Name == triage.GlobalFingerprintSetting {
		if !s.jsPolicyHook(w, r, triage.PolicyVantage{Plane: triage.PolicyPlaneInstance}, json.RawMessage(body.Value)) {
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
	if !s.instancePlaneGate(w, r, "settings") {
		return
	}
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

// effectiveStorageColdURL is effectiveStorageURL for the cold root.
func (s *Server) effectiveStorageColdURL(r *http.Request) string {
	if v, ok, err := s.settings.Get(r.Context(), "storage.cold_url"); err == nil && ok {
		return v.Value
	}
	return s.cfg.StorageColdURL
}

// --- audit ---------------------------------------------------------------------

// handleAuditList serves the admin audit surface. ORG-STAMPED READERS
// SEE THEIR OWN TENANT ONLY (add-audit-fixes-4 finding 3): the write
// path stamps every row with the acting principal's org (AuditEntry.Org
// / the context resolution in Record), and an org-bound audit:read
// principal's list is filtered to org_id = their org (ListAuditOrg) —
// an org-A audit:read key used to read the instance-wide stream (every
// tenant's actors, targets, payload snapshots, client IPs). The
// INSTANCE plane (orgRootStamp "" — the operator token, the
// instance_admin flag, unstamped keys) keeps the whole stream.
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
	rows, err := s.audit.List(r.Context(), s.orgRootStamp(r), limit, offset)
	if err != nil {
		s.writeErr(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": rows})
}

// --- config ops ----------------------------------------------------------------

func (s *Server) handleConfigExport(w http.ResponseWriter, r *http.Request) {
	if !s.instancePlaneGate(w, r, "config export") {
		return
	}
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
	_, _ = w.Write(out) //nolint:gosec // G705: the config export, a YAML document (config.ExportYAML's line template over the effective config, secrets never exported) served as application/yaml; charset=utf-8 under the securityHeaders nosniff baseline: a data document a browser never renders as HTML (fix-lint-gosec, R-LG-8)
}

func (s *Server) handleConfigStatus(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): the config load state —
	// sources, drift, the last error — is instance observability; an
	// org-stamped config:read key stops at the tenant boundary.
	if !s.instancePlaneGate(w, r, "config status") {
		return
	}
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
	// The projects.yaml plane (add-projects-as-config design §6): the
	// standing application refusal rides as projects_error — absent when
	// the last application succeeded (or the plane never ran).
	if perr := s.declaredProjectsError(); perr != "" {
		out["projects_error"] = perr
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

func (s *Server) handleConfigReload(w http.ResponseWriter, r *http.Request) {
	// INSTANCE-PLANE LAW (fix-round MUST-1): reloading the deployment's
	// config dir re-wires the WHOLE instance (every org's trackers,
	// analytics, storage) — org-bound principals never trigger it.
	if !s.instancePlaneGate(w, r, "config reload") {
		return
	}
	if s.cfgMgr == nil {
		s.writeJSON(w, http.StatusServiceUnavailable, &ingest.APIError{Status: 503,
			Code: "no-manager", Message: "config manager not wired on this server"})
		return
	}
	old := s.cfgMgr.Current()
	snap, err := s.cfgMgr.Reload() //nolint:contextcheck // the reload's lifetime is the instance's, never the request's: config.Manager has no root context at HEAD (StartWatching's goroutine ends at Stop, and calls this same Reload), and a request-derived context reaching resolve's overrides read, which is logged and skipped on failure, would swap in a snapshot without the overrides (fix-lint-context, R-LC-2)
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
	// The projects.yaml plane (add-projects-as-config design §6): the
	// reload's own application part refused — the loader snapshot is
	// good, so this is not the rejected-reload 409, but the answer still
	// carries 409, with the application's message (the same one the
	// status route's projects_error carries). The spec's code:
	// projects-not-applied.
	if perr := s.declaredProjectsError(); perr != "" {
		s.writeJSON(w, http.StatusConflict, &ingest.APIError{Status: 409, Code: "projects-not-applied",
			Message:  "projects.yaml application refused; nothing applied",
			Guidance: perr})
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"status": "ok", "loaded_at": snap.LoadedAt.UTC().Format(time.RFC3339),
		"pending_boot": snap.PendingBoot,
	}})
}
