// notice.go — the UI-less shell answer (openspec add-serverless-deploy
// task 2): this flavor embeds no SPA, so the paths a built binary serves
// the shell at answer a JSON notice instead — plus a redirect to
// TESTORAMA_UI_EXTERNAL_URL when the operator hosts the SPA elsewhere
// (static hosting pointing back at this API; the browser then rides the
// cross-site bearer mode, add-security-gates SG-2).
//
// The boundary list is NOT a local copy: it consumes server.ShellPaths()
// — the SAME allowlist handleUIShell serves and shell_drift_law_test.go
// pins against the client router — so the notice can never cover (or
// miss) a path family the shell law changed.
package main

import (
	"encoding/json"
	"net/http"
	"path"
	"strings"

	"github.com/burgdev/testorama/internal/server"
)

// uiNoticeHandler wraps the full API handler: GET/HEAD requests for SPA
// shell paths get the notice (+redirect); everything else — the whole
// /api/v1 surface, /files, the report viewer, /metrics, the probes —
// passes through untouched.
func uiNoticeHandler(next http.Handler, externalURL string) http.Handler {
	exact, prefixes := server.ShellPaths()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if (r.Method == http.MethodGet || r.Method == http.MethodHead) &&
			isShellPath(r.URL.Path, exact, prefixes) {
			serveNotice(w, r, externalURL)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// isShellPath mirrors routes_ui.go's own allowlist walk (cleaned path —
// a dot-dot probe reaches this wrapper exactly as it reaches the shell
// catch-all: after the mux's redirect-to-cleaned-path, never as a
// universal 200/302).
func isShellPath(raw string, exact, prefixes []string) bool {
	clean := path.Clean("/" + raw)
	for _, p := range exact {
		if clean == p {
			return true
		}
	}
	for _, p := range prefixes {
		if strings.HasPrefix(clean, p) {
			return true
		}
	}
	return false
}

// serveNotice writes the JSON notice; with externalURL set it ALSO
// redirects (302 — the target is deployment config, changeable without
// protocol consequences) preserving the request path on the target, so
// /projects/demo/testruns deep links land in the hosted SPA at the same
// route. no-store: the URL moves with the deployment.
func serveNotice(w http.ResponseWriter, r *http.Request, externalURL string) {
	body := map[string]any{
		"status": http.StatusOK,
		"notice": "this testorama-srv deployment serves the API only — the web UI is not embedded in the serverless flavor",
		"api":    map[string]any{"base": "/api/v1", "docs": "docs/self-hosting/serverless/"},
	}
	code := http.StatusOK
	if externalURL != "" {
		body["status"] = http.StatusFound
		body["ui"] = map[string]any{"external_url": externalURL}
		w.Header().Set("Location", joinURL(externalURL, r.URL.Path))
		code = http.StatusFound
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if r.Method == http.MethodHead {
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

// joinURL appends the request path to the external UI base ("https://ui.example.com"
// + "/projects/p" → "https://ui.example.com/projects/p"; a based
// deployment "https://host/app" keeps its base).
func joinURL(base, p string) string {
	b := strings.TrimSuffix(base, "/")
	if p == "" || p == "/" {
		return b + "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return b + p
}
