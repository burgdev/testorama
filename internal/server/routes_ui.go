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
		s.writeJSON(w, http.StatusNotFound, map[string]any{
			"status": 404, "error": "not-found",
			"message": "no such path; the web app lives at /, /projects/{project}/… and /settings",
		})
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
	s.writeJSON(w, http.StatusNotFound, map[string]any{
		"status": 404, "error": "not-found",
		"message": "no such path; the web app lives at /, /login, /projects/{project}/… and /settings",
	})
}

// isShellPath reports whether the cleaned path is a client-router route
// (openspec add-ui-nav: /projects/{name}/… leads the URL anatomy; /projects
// alone is the selection landing). The SPA serves everything under it and
// the root/settings pair.
func isShellPath(clean string) bool {
	// SPA-route allowlist: every top-level client route the router
	// mounts MUST appear here or deep links/reloads 404 (the catch-up
	// review #2 red — /storage was missing; the bare-attachment share
	// URLs ride /projects/ so they are covered by the prefix).
	return clean == "/" || clean == "/settings" || clean == "/projects" ||
		clean == "/login" || clean == "/storage" ||
		strings.HasPrefix(clean, "/projects/")
}

// serveUIIndex writes the shell with revalidate-always semantics: the
// document is tiny and references hashed assets; a stale shell pins a user
// to a dead asset set after a redeploy.
func (s *Server) serveUIIndex(w http.ResponseWriter, r *http.Request) {
	s.serveUIFile(w, r, "index.html")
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
		h.Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; "+
				"style-src 'self' 'unsafe-inline'; script-src 'self'; "+
				"connect-src 'self'; frame-src 'self' blob:; frame-ancestors 'self'; "+
				"base-uri 'none'; form-action 'self'")
	}
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data)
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
<title>Testorama — web UI not built</title>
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
<p><code>just web-build</code></p>
<p>Node.js is needed for the build only, never at runtime. The API stays at
<code>/api/v1</code> meanwhile.</p>
</main></body></html>`
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(page))
}
