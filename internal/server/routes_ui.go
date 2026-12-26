// UI shell routes (openspec: add-ui-shell): the embedded SPA served at /
// by the same binary that owns the API (one-binary self-host promise).
//
// What is served: web/dist (Vite output) via the web package's embed —
// see web/web.go for the built-vs-not-built mechanics. Routing contract:
//
//	GET /{$}              SPA shell (index.html), always revalidated
//	GET /assets/{file…}   hashed build assets, immutable
//	GET /favicon.svg      static, from the bundle
//	GET <anything else>   SPA history-mode fallback (index.html) — EXCEPT
//	                      /api/*, /files/*, /testruns/* which 404 here
//	                      when nothing more specific matched (API planes are
//	                      never shadowed by the shell — checked against the
//	                      CLEANED path, so mux-redirected dot-dot probes and
//	                      %-escaped dots land on the 404 too; in binaries
//	                      without the bundle the notice serves only at the
//	                      shell's own paths, never as a universal 200)
//
// AUTH: this tree is static shell only. The auth middleware owns /api/v1
// and /files; the SPA fetches data exclusively through authenticated API
// calls (the key lives in the browser, entered in Settings). Serving the
// unauthenticated shell leaks nothing — same policy as any SPA CDN asset.
package server

import (
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/burgdev/testorama/web"
)

func (s *Server) routesUI(m *http.ServeMux) {
	m.HandleFunc("GET /{$}", s.handleUIShell)
	// Catch-all LAST in precedence: every more-specific pattern (API, files,
	// testruns viewer) wins over "GET /"; this only receives unmatched GETs.
	m.HandleFunc("GET /", s.handleUIShell)
}

// handleUIShell resolves one GET against the embedded bundle: an exact
// file, else the SPA shell for client-side routes, else a boundary 404 for
// reserved prefixes. When the bundle was not built into the binary, the
// build-notice page stands in for the shell — at exactly the paths the
// shell itself would serve, never as a universal 200 (every other path
// 404s precisely as a built binary would).
func (s *Server) handleUIShell(w http.ResponseWriter, r *http.Request) {
	up := r.URL.Path
	clean := path.Clean("/" + up) // defeats ../ traversal before any prefix test or FS touch

	// Reserved planes FIRST, against the CLEANED path, before every other
	// branch — including the not-built notice below. Traversal probes reach
	// this catch-all exactly this way: the mux never serves an uncleaned
	// dot-dot path, it redirects to the cleaned one (GET
	// /testruns/{id}/report/../../etc/passwd → 3xx → /testruns/etc/passwd,
	// which matches no viewer pattern and lands here), and %-escaped dots
	// decode into up after the mux's escaped-path cleaning. Answering 200
	// HTML (the notice) for these paths was the traversal regression: an
	// API plane must never be shadowed by a shell, built or not.
	if strings.HasPrefix(clean, "/api/") || strings.HasPrefix(clean, "/files/") || strings.HasPrefix(clean, "/testruns/") {
		s.writeJSON(w, http.StatusNotFound, map[string]any{
			"status": 404, "error": "not-found",
			"message": "no such path on this plane",
		})
		return
	}

	if !web.Built() {
		// The notice is a stand-in for the SPA shell, so it serves exactly
		// where a built binary serves the shell: the client router's own
		// paths (/, /settings, /projects…). A universal notice would
		// resurrect the traversal hole one plane over — GET
		// /files/../etc/passwd redirects to /etc/passwd, which no plane owns,
		// and must not 200.
		if isShellPath(clean) {
			s.serveUINotBuilt(w)
			return
		}
		s.serveUIShell404(w, r, "no such path; the web app lives at /, /projects/{project}/… and /settings")
		return
	}

	name := strings.TrimPrefix(clean, "/")

	// Exact bundle file (index.html, favicon.svg, assets/…).
	if name != "" {
		if st, err := fs.Stat(web.Dist(), name); err == nil && !st.IsDir() {
			s.serveUIFile(w, r, name)
			return
		}
	}
	// SPA history-mode fallback — but ONLY for paths the client router owns
	// (/, /projects…, /settings). The restriction is a security
	// contract, not a nicety: net/http redirects dot-dot paths
	// (GET /files/../etc/passwd → 3xx → GET /etc/passwd), and a universal
	// fallback would turn that probe into a 200 shell — the /files and
	// /testruns-viewer traversal tests pin exactly that. Unknown paths on
	// this plane 404 instead. The not-built notice above follows the same
	// allowlist for the same reason.
	if isShellPath(clean) {
		s.serveUIIndex(w, r)
		return
	}
	s.serveUIShell404(w, r, "no such path; the web app lives at /, /login, /projects/{project}/… and /settings")
}

// isShellPath reports whether the cleaned path is a client-router route
// (openspec add-ui-nav: /projects/{name}/… leads the URL anatomy; /projects
// alone is the selection landing). The SPA serves everything under it and
// the root/settings pair.
//
// The allowlist is DATA (exact literals + prefixes) so the drift-law test
// (shell_drift_law_test.go, add-review-hygiene task 3) can walk it against
// the client router table — a route in one but not the other fails there.
func isShellPath(clean string) bool {
	// SPA-route allowlist: every top-level client route the router
	// mounts MUST appear here or deep links/reloads 404 (the catch-up
	// review #2 red — /storage was missing). Routes under /testruns/…
	// are the viewer plane: served by explicit mounts (routes_reports.go),
	// never by the shell fallback.
	for _, p := range shellPathExact {
		if clean == p {
			return true
		}
	}
	for _, p := range shellPathPrefixes {
		if strings.HasPrefix(clean, p) {
			return true
		}
	}
	return false
}

// shellPathExact / shellPathPrefixes are the SPA-route allowlist behind
// isShellPath (both built and not-built branches of handleUIShell).
var (
	// add-settings-redesign R1: /preferences/:section? — the personal
	// home deep-links like /preferences/tokens, so the PREFIX rides too
	// (the drift law walks routes.ts against this table).
	//
	// add-design-system S2 [FLAGGED shared-wiring hand-over — this lane
	// owns routes.ts, not this file; the drift law test
	// (TestClientRoutesDeepLinkReachable) FAILS without this line]:
	// /_styleguide — the living styleguide route (hidden by contract:
	// unlinked, noindex'd by the view itself; served so deep links and
	// the visual/journey suites can reach it).
	shellPathExact    = []string{"/", "/projects", "/settings", "/login", "/storage", "/preferences", "/_styleguide"}
	shellPathPrefixes = []string{"/projects/", "/spaces/", "/preferences/"}
)

// ShellPaths reports the client-router route allowlist (the exact paths
// + the prefixes) isShellPath serves — the ONE list the UI planes share.
// The UI-less serverless flavor (cmd/testorama-srv) answers these paths
// with its JSON notice + hosted-UI redirect instead of the SPA shell
// (openspec add-serverless-deploy task 2): it consumes THIS accessor so
// its boundary can never drift from the shell's own law (pinned by
// shell_drift_law_test.go). [FLAGGED shared-wiring: 1 exported accessor]
func ShellPaths() (exact, prefixes []string) {
	return shellPathExact, shellPathPrefixes
}

// serveUIIndex writes the shell with revalidate-always semantics: the
// document is tiny and references hashed assets; a stale shell pins a user
// to a dead asset set after a redeploy.
func (s *Server) serveUIIndex(w http.ResponseWriter, r *http.Request) {
	s.serveUIFile(w, r, "index.html")
}

// uiBaseCSP is the shell document's Content-Security-Policy baseline:
// the locked-down policy every shell response carries when no analytics
// is configured. uiCSPWith re-renders it with parameterized script-src /
// connect-src for the analytics injection (routes_analytics.go); a test
// pins uiCSP("'self'", "'self'") == uiBaseCSP on a server with no content
// domain (it_security_usercontent_test.go) so the two renderings can
// never drift.
const uiBaseCSP = "default-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; " +
	"style-src 'self' 'unsafe-inline'; script-src 'self'; " +
	"connect-src 'self'; frame-src 'self' blob:; frame-ancestors 'self'; " +
	"base-uri 'none'; form-action 'self'"

// uiCSPWith renders the CSP with parameterized source lists plus the
// user-content-domain extras (add-security-gates 8.14): imgExtra and
// connectExtra append to img-src / connect-src ("" = the base policy,
// byte-identical). The extras carry the content origin when that plane
// is on — document-capable bytes redirect there, so the shell's element
// loads (SVG <img>), fetches (the credentialed attachment fetch
// following the redirect) and any embedding surface must admit the
// origin. The SANDBOX, not the origin, stays the render boundary.
func uiCSPWith(scriptSrc, connectSrc, imgExtra, connectExtra string) string {
	frameExtra := ""
	if connectExtra != "" {
		frameExtra = connectExtra // the content origin admits embedding too
	}
	return "default-src 'self'; img-src 'self' data: blob:" + imgExtra + "; font-src 'self' data:; " +
		"style-src 'self' 'unsafe-inline'; script-src " + scriptSrc + "; " +
		"connect-src " + connectSrc + connectExtra + "; frame-src 'self' blob:" + frameExtra + "; frame-ancestors 'self'; " +
		"base-uri 'none'; form-action 'self'"
}

// uiCSP renders the shell CSP for THIS server: the base policy plus the
// user-content-domain origin when that plane is configured (no-op —
// byte-identical — when it is not; the shell drift test pins both).
func (s *Server) uiCSP(scriptSrc, connectSrc string) string {
	extra := s.contentCSPExtra()
	return uiCSPWith(scriptSrc, connectSrc, extra, extra)
}

// serveUIFile streams one bundle file with the SPA cache contract:
// content-hashed /assets/ are immutable; everything else (the document)
// revalidates. Content-Type comes from a strict suffix allowlist —
// bundle-controlled bytes, but the discipline keeps nosniff honest.
func (s *Server) serveUIFile(w http.ResponseWriter, r *http.Request, name string) {
	data, err := fs.ReadFile(web.Dist(), name)
	if err != nil {
		// Missing file inside a built bundle = shell without index or a
		// half-written dist; both are build bugs, answer plainly.
		http.NotFound(w, r)
		return
	}
	// The analytics injection point (openspec add-pluggable-analytics):
	// the shell document — and only the document — carries the
	// provider's script tag + the error-DSN meta, injected before </head>
	// at serve time from the boot-computed tags. Unconfigured: byte-
	// identical to the bundle file (the zero-telemetry law).
	csp := s.uiCSP("'self'", "'self'")
	if name == "index.html" && s.analytics != nil {
		if s.analytics.headHTML != "" {
			data = injectHead(data, s.analytics.headHTML)
		}
		if s.analytics.csp != "" {
			csp = s.analytics.csp
		}
	}
	ct, ok := uiContentType(name)
	if !ok {
		// Never guess: unknown suffixes download as opaque bytes.
		ct = "application/octet-stream"
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	if strings.HasPrefix(name, "assets/") {
		// Vite content-hashes these names: bytes never change under a name.
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "no-cache")
	}
	if ct == "text/html; charset=utf-8" {
		// frame-src carries blob: for the HTML-attachment viewer — the
		// sandboxed iframe (no allow-same-origin; scripts off unless the
		// user opts in) renders untrusted HTML via an object URL, which
		// the sandbox keeps origin-less: blob: in frame-src is safe there
		// and the violation the user hit (fix-csp-blob-frame).
		h.Set("Content-Security-Policy", csp)
	}
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data) //nolint:gosec // G705: the embedded UI bundle's own bytes (web.Dist, an embed.FS: only build-time bytes exist behind the name the catch-all resolved; the operator's configured analytics head on index.html), under the suffix allowlist's content type, nosniff and the shell CSP: nothing of the request reaches the body (fix-lint-gosec, R-LG-8)
}

// injectHead splices tags before the document's </head> (case-insensitive
// match; a missing tag — an unexpected future shell shape — serves the
// document unmodified rather than guessing a position).
func injectHead(doc []byte, tags string) []byte {
	lower := strings.ToLower(string(doc))
	idx := strings.Index(lower, "</head>")
	if idx < 0 {
		return doc
	}
	out := make([]byte, 0, len(doc)+len(tags))
	out = append(out, doc[:idx]...)
	out = append(out, tags...)
	out = append(out, doc[idx:]...)
	return out
}

// uiContentType maps bundle suffixes to serving types. Allowlist, not
// mime.TypeByExtension: the fewer types served, the smaller the surface.
func uiContentType(name string) (string, bool) {
	switch {
	case strings.HasSuffix(name, ".html"):
		return "text/html; charset=utf-8", true
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8", true
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8", true
	case strings.HasSuffix(name, ".json"), strings.HasSuffix(name, ".map"), strings.HasSuffix(name, ".webmanifest"):
		return "application/json; charset=utf-8", true
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml", true
	case strings.HasSuffix(name, ".png"):
		return "image/png", true
	case strings.HasSuffix(name, ".ico"):
		return "image/x-icon", true
	case strings.HasSuffix(name, ".woff2"):
		return "font/woff2", true
	case strings.HasSuffix(name, ".woff"):
		return "font/woff", true
	case strings.HasSuffix(name, ".txt"):
		return "text/plain; charset=utf-8", true
	}
	return "", false
}

// serveUINotBuilt is the honest shell for binaries built without the web
// bundle (fresh clone, node-less CI): what happened + what to do next.
func (s *Server) serveUINotBuilt(w http.ResponseWriter) {
	const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Web UI not built · Testorama</title>
<style>
:root{color-scheme:light dark}
body{margin:0;min-height:100vh;display:grid;place-items:center;
font:14px/1.6 ui-monospace,SFMono-Regular,Menlo,monospace;
background:#f3f6f9;color:#1f2933}
@media (prefers-color-scheme:dark){body{background:#12181f;color:#d8dee6}}
main{max-width:34rem;padding:2rem;margin:1rem;border-radius:8px;
background:#fff;border:1px solid #e3e8ef}
@media (prefers-color-scheme:dark){main{background:#1a222b;border-color:#2a3542}}
h1{font-size:18px;margin:0 0 .75rem}
code{background:rgba(127,127,127,.12);padding:.1rem .35rem;border-radius:4px}
p{margin:.5rem 0}
</style></head>
<body><main>
<h1>This binary does not include the web UI</h1>
<p>The API, live stream and report viewer it serves are all here — only the
dashboard bundle was not built in.</p>
<p>Build it and rebuild the binary:</p>
<p><code>just web build</code></p>
<p>Node.js is needed for the build only, never at runtime. The API stays at
<code>/api/v1</code> meanwhile.</p>
</main></body></html>`
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	// The notice is the shell's STAND-IN and carries the shell's security
	// header contract (add-review-hygiene task 2): both this page and the
	// built shell serve wherever isShellPath/mounted styles say, and an
	// unbuilt binary must not ship an HTML plane with no CSP story —
	// TestReportStyleSPAShellCSP pins the same law in both modes (the
	// clean-archive red was this gap, not a harness artifact: the notice
	// had no CSP at all). The page runs no scripts; its inline <style>
	// rides style-src 'unsafe-inline' exactly like the shell document.
	// Cache-Control stays no-store — unlike the shell's revalidate-always,
	// a build-status page must never survive the rebuild+restart that
	// replaces it.
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Content-Security-Policy", uiBaseCSP)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(page))
}

// htmlTextEsc escapes the three characters that are structural in HTML
// text nodes (<, >, &). Quotes stay literal — this is element text, not
// an attribute — so the JSON payload keeps its quotes verbatim in the
// page source (grep-able by the seam tests and by humans reading curl).
var htmlTextEsc = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

// serveUIShell404 is the shell plane's browser-facing unknown-path 404
// (fix-followup-misc task 1): an HTML page carrying the JSON payload,
// never raw JSON. The page says what happened and what to do next, with
// the projects and the start page as ways out (openspec add-page-titles
// R10, R12, R13): no script, the app's light and dark colors, the payload
// behind a closed disclosure. The why of the HTML: a bare JSON body ships no viewport meta, so a
// phone lays it out at the legacy 980px width and the single-line payload
// scrolls sideways (the audit sweep's not-found-route cell measured
// scrollWidth 980 at viewport 390). The page keeps the viewport meta and
// rides the payload in a <pre> that wraps (white-space:pre-wrap +
// overflow-wrap:anywhere) — machine readers keep the JSON text (the
// orgs-URL seam tests grep for "no such path" in this body), humans keep
// their scroll. Reserved planes (/api/, /files/, /testruns/) keep the
// writeJSON 404: their callers are API clients, and dozens of tests
// unmarshal those bodies. Header contract = the notice page's (an HTML
// plane carries the CSP story) + writeJSON's error law (no-store).
func (s *Server) serveUIShell404(w http.ResponseWriter, r *http.Request, message string) {
	payload, err := json.Marshal(map[string]any{
		"status": 404, "error": "not-found", "message": message,
	})
	if err != nil { // unreachable for this literal shape, but never guess
		payload = []byte(`{"status":404,"error":"not-found"}`)
	}
	const page = `<!doctype html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Nothing at this address · Testorama</title>
<style>
/* the app's own tokens (web/src/styles/brand.css), light and dark */
:root{color-scheme:light dark;--canvas:#e8edee;--surface:#f6f8f8;
--border:#e3e8e8;--text:#15201f;--muted:#596463;--link:#046c73}
@media (prefers-color-scheme:dark){:root{--canvas:#0e1414;--surface:#141b1b;
--border:#2b3a3a;--text:#e8eeed;--muted:#a2afae;--link:#27ca85}}
body{margin:0;padding:1rem;box-sizing:border-box;min-height:100vh;
display:grid;place-items:center;
font:15px/1.6 ui-sans-serif,system-ui,sans-serif;
background:var(--canvas);color:var(--text)}
main{box-sizing:border-box;width:100%%;max-width:34rem;padding:2rem 1.5rem;
border-radius:10px;background:var(--surface);border:1px solid var(--border);
text-align:center}
h1{font-size:20px;line-height:1.3;margin:.75rem 0}
p{margin:.75rem 0;overflow-wrap:anywhere}
code,pre{font:13px/1.6 ui-monospace,SFMono-Regular,Menlo,monospace}
.ways{display:flex;flex-wrap:wrap;justify-content:center;column-gap:1.5rem}
a{color:var(--link)}
summary{cursor:pointer;color:var(--muted)}
/* 44px where a finger lands; the summary stays a list item, which keeps
its disclosure marker */
@media (pointer:coarse){a{display:inline-flex;align-items:center;min-height:44px}
summary{padding:10px 0}}
pre{margin:.5rem 0 0;padding:.75rem;border-radius:6px;text-align:left;
background:rgba(127,127,127,.12);white-space:pre-wrap;
overflow-wrap:anywhere;word-break:break-word}
</style></head>
<body><main>
<img src="/logo.svg" alt="" width="48" height="48">
<h1>Nothing at this address</h1>
<p>The link may be old or mistyped. Check the address, or go to your projects.</p>
<p><code>%s</code></p>
<p class="ways"><a href="/projects">Go to projects</a> <a href="/">Go to your start page</a></p>
<details>
<summary>Technical details</summary>
<pre>%s</pre>
</details>
</main></body></html>`
	body := fmt.Sprintf(page, html.EscapeString(r.URL.Path), htmlTextEsc.Replace(string(payload)))
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	// Error answers never carry freshness (writeJSON's law for status>=400,
	// same ruling for the HTML plane) and every HTML response carries the
	// shell's security-header story (the notice page's law). No scripts;
	// the inline <style> rides style-src 'unsafe-inline' like the shell.
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
	h.Set("Content-Security-Policy", uiBaseCSP)
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(body))
}
