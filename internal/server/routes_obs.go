// Observability routes (spec 11): the product-plane Prometheus scrape,
// kube-style health probes and the admin status endpoint.
//
//	GET /metrics        product plane (M0 set) — scrape auth: the global
//	                    scrape token (TESTORAMA_METRICS_TOKEN) or the admin
//	                    token. NEVER a project-scoped key: one scrape returns
//	                    every project's series (cross-project leak, spec 11).
//	GET /healthz        liveness — the process answers; no dependencies.
//	GET /readyz         readiness — db ping, storage HEAD probe (never a
//	                    write), config validity, migrations current; failures
//	                    carry reason codes.
//	GET /api/v1/status  admin detail (status:read scope via the auth table):
//	                    version, supported API versions, plugin registry
//	                    health, config snapshot age, drift flag.
package server

import (
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/version"
)

// scrapePerMin caps /metrics attempts per client IP. The endpoint sits
// OUTSIDE the auth middleware (Prometheus convention — non-/api/v1 path),
// so the middleware's pre-auth per-IP limiter cannot cover it: this
// dedicated bucket IS the pre-auth guard for the scrape token check
// (same IPRateLimiter, same discipline — RemoteAddr host only, no
// spoofable X-Forwarded-For). 60/min comfortably covers the fastest
// honest Prometheus (15s interval = 4/min).
const scrapePerMin = 60

func (s *Server) routesObs(m *http.ServeMux) {
	m.HandleFunc("GET /metrics", s.handleMetrics)
	m.HandleFunc("GET /healthz", s.handleHealthz)
	m.HandleFunc("GET /readyz", s.handleReadyz)
	m.HandleFunc("GET /api/v1/status", s.handleStatus)
}

// scrapeAuth enforces the /metrics token rule. The endpoints live outside
// /api/v1 (Prometheus convention), so the auth middleware's table cannot
// cover them — this handler IS the enforcement point for the plane, and
// it deliberately refuses everything except the two sanctioned tokens.
func (s *Server) scrapeAuth(w http.ResponseWriter, r *http.Request) bool {
	token := auth.TokenFromRequest(r)
	digest := auth.DigestToken(token)

	// The global scrape token (constant-time, same discipline as the admin
	// compare in the middleware).
	if s.scrapeDigest != nil && len(token) > 0 &&
		auth.ConstantTimeEqual(digest, s.scrapeDigest) {
		return true
	}
	// The admin token (rotation-aware: the digest comes from the
	// middleware, the single source of truth).
	if s.authmw != nil {
		if admin := s.authmw.AdminDigest(); len(admin) > 0 && len(token) > 0 &&
			auth.ConstantTimeEqual(digest, admin) {
			return true
		}
	}
	// In auth mode none there is no admin token and no key store: the
	// loopback bind guard is the perimeter, and a scrape token is
	// optional. Anything else (keys/single-admin) requires a token.
	mode := s.cfg.AuthMode
	if mode == "" {
		mode = config.AuthNone // hand-built configs; FromEnv fills the default
	}
	if mode == config.AuthNone && s.scrapeDigest == nil {
		return true
	}
	w.Header().Set("WWW-Authenticate", `Bearer realm="testorama-metrics"`)
	s.writeJSON(w, http.StatusUnauthorized, &ingest.APIError{
		Status: 401, Code: "unauthorized",
		Message:  "metrics scrape requires the global scrape token or the admin token",
		Guidance: "project-scoped keys can never read /metrics (one scrape returns all projects' series); set TESTORAMA_METRICS_TOKEN or use the admin token",
	})
	return false
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	// Pre-auth per-IP cap (the middleware.go pattern): an unauthenticated
	// hammer on the scrape plane gets 429 + Retry-After before the token
	// compare runs hot — junk traffic must never cost real work.
	if s.scrapeLimiter != nil {
		if ok, wait := s.scrapeLimiter.Allow(s.clientIP(r), auth.Now()); !ok {
			w.Header().Set("Retry-After", strconv.Itoa(int((wait+time.Second-1)/time.Second)))
			s.writeJSON(w, http.StatusTooManyRequests, &ingest.APIError{
				Status: 429, Code: "rate-limited",
				Message:  "metrics scrape rate limit exceeded",
				Guidance: "retry after the Retry-After interval (per-IP scrape cap, " + strconv.Itoa(scrapePerMin) + "/min)",
			})
			return
		}
	}
	if !s.scrapeAuth(w, r) {
		return
	}
	promhttp.HandlerFor(s.metrics.Registry(),
		promhttp.HandlerOpts{EnableOpenMetrics: true}).ServeHTTP(w, r)
}

// handleHealthz is liveness: if this answers, the process is up. No
// dependency probes by design — a flapping dependency must not get a live
// process killed (that is /readyz's job).
func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

// handleReadyz is readiness: every check is a READ (db ping, storage
// HEAD, config validity, migration currency) — readyz NEVER writes
// (spec 11). Failures carry per-check reason codes.
func (s *Server) handleReadyz(w http.ResponseWriter, r *http.Request) {
	rd := obs.Readiness{DB: s.db, Store: s.store}
	if s.cfgMgr != nil {
		rd.ConfigDrift = func() error { return s.cfgMgr.Current().Err }
	}
	results, ok := rd.Check(r.Context())
	out := map[string]any{"status": "ok", "checks": results}
	if !ok {
		out["status"] = "fail"
		s.writeJSON(w, http.StatusServiceUnavailable, out)
		return
	}
	s.writeJSON(w, http.StatusOK, out)
}

// handleStatus is the admin detail endpoint (spec 11): version, supported
// API versions, plugin registry health (registry not wired yet — empty),
// the config snapshot age, the drift flag, and the storage-usage snapshot
// (add-storage-quotas: ledger-derived bytes + quota state — zero storage
// backend calls; quota limits resolve from env > config dir, mirroring
// the job's resolution).
//
// /status SHAPE DECISION (add-audit-fixes-4 fix-round MUST-1): the
// payload is INSTANCE observability — config drift + snapshot age,
// plugin registry health, and a storage_usage snapshot that is the
// INSTANCE-WIDE ledger view (every org's global bytes and every
// project's card, all orgs mixed). No org-scoped carve-out of this
// payload exists that would not leak cross-tenant usage, so the lane
// answers ONLY to instance-plane principals; org-bound principals
// keep their own org's view on the org-stamped usage surface
// (GET /api/v1/admin/usage?scope=org). The SPA degrades silently
// (SettingsView hides the version line on any refusal).
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if !s.instancePlaneGate(w, r, "status") {
		return
	}
	out := map[string]any{
		"version":                version.String(),
		"supported_api_versions": s.versions.Codes(),
		"plugin_registry_health": map[string]any{},
	}
	if s.cfgMgr != nil {
		snap := s.cfgMgr.Current()
		age := time.Since(snap.LoadedAt).Truncate(time.Second).Seconds()
		out["last_snapshot_age"] = age
		out["config_drift_flag"] = snap.Err != nil
	} else {
		out["last_snapshot_age"] = nil
		out["config_drift_flag"] = false
	}
	out["storage_usage"] = s.storageUsage(r)
	s.writeJSON(w, http.StatusOK, map[string]any{"data": out})
}

// storageUsage builds the ledger usage snapshot for the status payload;
// quota-unreachable flags come from the last quota-job run state (nil
// before the first run on this process). Off quotas (0) still report
// usage — only the pct fields go null.
func (s *Server) storageUsage(r *http.Request) any {
	var dir *config.DirConfig
	if s.cfgMgr != nil {
		if snap := s.cfgMgr.Current(); snap != nil {
			dir = snap.Dir
		}
	}
	qv, err := ops.ResolveQuotaView(os.Getenv, dir)
	if err != nil {
		// A malformed quota env must not take the whole endpoint down:
		// report the reason, keep the rest of the status live.
		return map[string]any{"error": err.Error()}
	}
	unreachable := map[string]bool{}
	if st := s.metrics.QuotaRunState(); st != nil {
		for _, scope := range st.Unreachable {
			unreachable[scope] = true
		}
	}
	snap, err := ops.SnapshotUsage(r.Context(), s.db, qv, unreachable)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	return snap
}
