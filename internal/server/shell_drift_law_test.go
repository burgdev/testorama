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
	"strings"
	"testing"
)

// clientRoutePaths parses routes.ts into FULL route paths, composing
// nested `children` records with their parent (vue-router semantics: a
// child path without a leading '/' appends to the parent's; ” renders
// at the parent path itself). The dashboards shell (add-dashboard-
// refactoring §2.1) introduced the table's first children — the old
// flat `path: '…'` regex misread those as TOP-LEVEL routes (`manage`,
// `:dashboardId`, `:dashboardId/edit`), drifting against the allowlist
// and deep-linking bogus URLs. The parse walks tokens (strings,
// comments, identifiers, brackets) so the nesting is real, not
// inferred from file layout.
func clientRoutePaths(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "router", "routes.ts"))
	if err != nil {
		t.Fatalf("read client route table: %v", err)
	}
	src := string(raw)

	// Lex into the tokens the walk needs. Strings and comments are
	// skipped whole so a `path:` or bracket inside either can never
	// confuse the nesting walk.
	type tok struct {
		kind byte // 'l' literal, 'i' ident, 'p' punct
		text string
	}
	var toks []tok
	for i, n := 0, len(src); i < n; {
		c := src[i]
		switch {
		case c == '/' && i+1 < n && src[i+1] == '/':
			j := strings.IndexByte(src[i:], '\n')
			if j < 0 {
				j = n - i
			}
			i += j
		case c == '/' && i+1 < n && src[i+1] == '*':
			j := strings.Index(src[i+2:], "*/")
			if j < 0 {
				i = n
				continue
			}
			i = i + 2 + j + 2
		case c == '\'' || c == '"':
			j := i + 1
			for j < n && src[j] != c {
				if src[j] == '\\' && j+1 < n {
					j++
				}
				j++
			}
			toks = append(toks, tok{'l', src[i+1 : j]})
			i = j + 1
		case c == '_' || c == '$' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9'):
			j := i
			for j < n {
				d := src[j]
				if d == '_' || d == '$' || (d >= 'a' && d <= 'z') || (d >= 'A' && d <= 'Z') || (d >= '0' && d <= '9') {
					j++
					continue
				}
				break
			}
			toks = append(toks, tok{'i', src[i:j]})
			i = j
		default:
			if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
				i++ // whitespace never matters to the nesting walk
				continue
			}
			toks = append(toks, tok{'p', string(c)})
			i++
		}
	}

	// Walk: a `path:` literal composes with the innermost open
	// `children: [` parent; that array's matching `]` pops it. Bracket
	// kinds are stacked so only a children array's OWN close pops — a
	// `]` inside a nested expression never does.
	var (
		out      []string
		parents  []string // composed parent path per open children array
		lastAt   []string // last composed path per array level
		brackets []byte   // '[' stack; 'C' marks a children array
	)
	record := func(lit string) {
		lvl := len(parents)
		for len(lastAt) <= lvl {
			lastAt = append(lastAt, "")
		}
		full := lit
		if lvl > 0 {
			switch {
			case lit == "":
				full = parents[lvl-1]
			case !strings.HasPrefix(lit, "/"):
				full = parents[lvl-1] + "/" + lit
			}
		}
		lastAt[lvl] = full
		if !strings.Contains(lit, "pathMatch") {
			out = append(out, full) // the catch-all owns nothing
			// vue-router optional param (`:x?`): the route ALSO matches the
			// path with that segment dropped — the law must see both shapes
			// or the bare deep-link 404s while the law stays green (the
			// R1 fix round's finding: /preferences/:section? vs /preferences)
			if strings.HasSuffix(full, "?") {
				if i := strings.LastIndex(full, "/"); i > 0 {
					out = append(out, full[:i])
				}
			}
		}
	}
	for i := 0; i < len(toks); i++ {
		tk := toks[i]
		switch tk.kind {
		case 'i':
			switch tk.text {
			case "path":
				// expect `:` then a string literal
				if i+2 < len(toks) && toks[i+1].kind == 'p' && toks[i+1].text == ":" && toks[i+2].kind == 'l' {
					record(toks[i+2].text)
					i += 2
				}
			case "children":
				// expect `:` then '[' — a children array whose parent is
				// the last path recorded at this level
				if i+2 < len(toks) && toks[i+1].kind == 'p' && toks[i+1].text == ":" && toks[i+2].kind == 'p' && toks[i+2].text == "[" {
					lvl := len(parents)
					for len(lastAt) <= lvl {
						lastAt = append(lastAt, "")
					}
					parents = append(parents, lastAt[lvl])
					brackets = append(brackets, 'C')
					i += 2
				}
			}
		case 'p':
			switch tk.text {
			case "[":
				brackets = append(brackets, '[')
			case "]":
				if n := len(brackets); n > 0 {
					if brackets[n-1] == 'C' {
						parents = parents[:len(parents)-1]
					}
					brackets = brackets[:n-1]
				}
			}
		}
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
		if found {
			continue
		}
		// No client route lives under this prefix — it stays legit when
		// the server-side project URL grammar owns it: resolveProjectURL
		// SERVES the shell at flat /projects/… shapes for no-spaces orgs
		// (flat IS canonical there), deep-miss decorative segments (the
		// leaf ids resolve live in the SPA), and ambiguous-slug pickers
		// (middleware_orgurl.go). The catch-all resolver route is no
		// client route by this law's own definition, so the grammar is
		// the second owner a prefix may answer to.
		if _, ok := parseSPAProjectPath(strings.TrimSuffix(pre, "/")+"/x",
			strings.TrimSuffix(pre, "/")+"/x"); ok {
			continue
		}
		t.Errorf("shell allowlist prefix %q matches no client route — stale entry, remove it", pre)
	}
}
