// Security response headers (openspec add-security-gates, web-hardening
// spec "Security response headers on every UI and API response" — tasks
// 6.4/8.7): ONE middleware stamps the cross-plane baseline so no
// response can miss it — writeJSON itself sets no security headers, and
// the per-handler sites (artifacts, comments, reports, the UI shell)
// cover only their own planes.
//
// Division of labor (design D11): this middleware owns the BASELINE —
// nosniff, Referrer-Policy, Cross-Origin-Opener-Policy, HSTS on direct
// TLS — plus the API-plane Cache-Control default. It NEVER sets
// Content-Security-Policy: the per-route documents keep CSP ownership
// (the UI shell's uiBaseCSP in routes_ui.go — where style-src
// 'unsafe-inline' is the naive-ui requirement, see its frame-src blob:
// comment — the report viewer's default-src 'none', the not-built
// notice), so no mixed-document policy can be assembled by accident.
//
// Precedence: headers are set BEFORE the handler runs, so handlers with
// a DELIBERATE policy win — the content-addressed attachment planes
// (immutable + ETag revalidation) and the SSE routes override the
// no-store default; every override site already carries the same
// baseline headers, so no response can end up weaker than baseline.
package server

import (
	"net/http"
	"strings"
)

// securityHeaders wraps the whole handler tree. Handler() mounts it
// OUTERMOST — over the panic-capture middleware — so error-path 5xxs
// and middleware-generated 401/403/429s carry the baseline too.
func (s *Server) securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hdr := w.Header()
		// Baseline on EVERY plane (UI shell, API, /files, report viewer).
		hdr.Set("X-Content-Type-Options", "nosniff")
		hdr.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		// COOP severs window.opener for cross-origin openers: an
		// ingested-link window (or a future org-subdomain page) cannot
		// keep a handle to the app's tab. Same-origin popups are
		// unaffected, so the SPA's own tabs keep working.
		hdr.Set("Cross-Origin-Opener-Policy", "same-origin")
		// API-plane default (the spec's "Cache-Control: no-store for
		// authenticated JSON"): JSON may carry project data or — on the
		// login route — the session token itself, so no shared cache
		// may retain it. Deliberate per-route caching (the
		// content-addressed attachment classes) overrides, by precedence.
		// The classification sees THROUGH the org path seam
		// ({prefix}/{label}/api/…): this middleware runs outside the
		// orgURL strip, so the raw path still carries the prefix.
		if s.apiPlane(r.URL.Path) {
			hdr.Set("Cache-Control", "no-store")
		}
		// HSTS only when THIS process terminates TLS (the built-in
		// listener; behind a reverse proxy the proxy owns the header).
		// No includeSubDomains yet: org-subdomain hosting is not settled
		// (add-orgs-tenancy) and the header must not speak for hostnames
		// this server does not own.
		if r.TLS != nil {
			hdr.Set("Strict-Transport-Security", "max-age=31536000")
		}
		h.ServeHTTP(w, r)
	})
}

// apiPlane classifies a RAW request path against the API plane,
// seeing through the org path grammar when it is on (the host seam
// never rewrites the path; the path seam's prefix is stripped by
// orgURL INSIDE this wrapper, so it is re-derived here — add-orgs-
// tenancy slice 4 coordination, flagged in the lane report).
func (s *Server) apiPlane(p string) bool {
	if _, rest, ok := s.orgRoutes.pathLabel(p); ok {
		p = rest
	}
	return isAPIPlanePath(p)
}

// isAPIPlanePath reports whether the path belongs to the versioned API
// plane (the JSON surface; wider than versioning.go's /api/v1-scoped
// isAPIPath on purpose — the login route sits directly under /api/v1
// and every future /api/* mount shares the no-store default).
// /files and the report-viewer planes keep their own caching policies:
// the /files byte plane stamps its own private, no-store (add-audit-
// fixes-4 finding 9 — authenticated user content, never cached), and
// the report viewer serves its static shell; both receive the baseline.
func isAPIPlanePath(p string) bool {
	return p == "/api" || strings.HasPrefix(p, "/api/")
}
