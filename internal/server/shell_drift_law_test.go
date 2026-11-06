// The shell drift law (add-review-hygiene task 3): the client router's
// route table (web/src/router/routes.ts — pure data) and the server's
// shell allowlist (isShellPath, routes_ui.go) must agree. A route in one
// but not the other fails here:
//
//   - a client route the allowlist misses  → deep links/reloads 404
//     (the catch-up review #2 red: /storage);
//   - an allowlist entry no route mounts   → stale fallback (dead
//     deep-links that render the catch-all view);
//   - a viewer-plane route (/testruns/…, served by explicit mounts in
//     routes_reports.go) claimed by the allowlist → the shell fallback
//     would shadow the mount's guard chain.
//
// The companion live probe (it_shell_drift_test.go, package
// server_test) GETs every client route URL against a booted server —
// it catches the fourth drift: a viewer-plane route with NO mount.
package server

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// routePathRe pulls the `path: '…'` literals out of routes.ts. The table
// is pure data with single-quoted literals (see that file's header); if
// this regex stops matching, the table's shape changed and this law must
// be re-pointed, not skipped.
var routePathRe = regexp.MustCompile(`path:\s*'([^']+)'`)

func clientRoutePaths(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "router", "routes.ts"))
	if err != nil {
		t.Fatalf("read client route table: %v", err)
	}
	var out []string
	for _, m := range routePathRe.FindAllStringSubmatch(string(raw), -1) {
		p := m[1]
		if strings.Contains(p, "pathMatch") {
			continue // the catch-all owns nothing
		}
		out = append(out, p)
	}
	if len(out) < 10 {
		t.Fatalf("parsed only %d routes from routes.ts — table shape changed?", len(out))
	}
	return out
}

// TestShellPathDriftLaw is the static half: routes.ts ⇄ the allowlist.
func TestShellPathDriftLaw(t *testing.T) {
	routes := clientRoutePaths(t)
	for _, p := range routes {
		if strings.HasPrefix(p, "/testruns/") {
			if isShellPath(p) {
				t.Errorf("route %s is viewer-plane (explicit mounts): the shell allowlist must not claim it", p)
			}
			continue
		}
		if !isShellPath(p) {
			t.Errorf("client route %s is missing from the shell allowlist — deep links/reloads 404 (add it to shellPathExact/shellPathPrefixes in routes_ui.go)", p)
		}
	}
	for _, exact := range shellPathExact {
		found := false
		for _, p := range routes {
			if p == exact {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("shell allowlist entry %q matches no client route — stale entry, remove it", exact)
		}
	}
	for _, pre := range shellPathPrefixes {
		found := false
		for _, p := range routes {
			if strings.HasPrefix(p, pre) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("shell allowlist prefix %q matches no client route — stale entry, remove it", pre)
		}
	}
}
