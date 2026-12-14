// The live half of the shell drift law (add-review-hygiene task 3):
// every route the client router mounts must be SERVABLE on a deep-link
// reload — GET answers the SPA shell document (built bundle or the
// not-built notice, both text/html), never the catch-all's JSON 404.
// This catches what the static law (shell_drift_law_test.go) cannot: a
// viewer-plane route (/testruns/…) whose server mount is missing — the
// exact shape of the bare-attachment share-URL 404 fixed alongside this
// test.
package server_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// clientRoutePaths mirrors shell_drift_law_test.go's parse (that file is
// package server; this one needs newEnv/seedEmbedded from server_test):
// full route paths with nested `children` composed onto their parent —
// the dashboards shell's relative children (`manage`, `:dashboardId`,
// `:dashboardId/edit`) are routes UNDER /projects/:project/dashboards,
// not top-level paths. See that file for the token-walk rationale.
func clientRoutePaths(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "router", "routes.ts"))
	if err != nil {
		t.Fatalf("read client route table: %v", err)
	}
	src := string(raw)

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

	var (
		out      []string
		parents  []string
		lastAt   []string
		brackets []byte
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
			out = append(out, full)
		}
	}
	for i := 0; i < len(toks); i++ {
		tk := toks[i]
		switch tk.kind {
		case 'i':
			switch tk.text {
			case "path":
				if i+2 < len(toks) && toks[i+1].kind == 'p' && toks[i+1].text == ":" && toks[i+2].kind == 'l' {
					record(toks[i+2].text)
					i += 2
				}
			case "children":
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

// TestClientRoutesDeepLinkReachable: sample-fill every router path and
// assert the server serves an HTML document for each — including a
// RELOAD of the dashboards shell's nested routes (manage, :dashboardId,
// :dashboardId/edit), which the old flat parse probed as bogus
// top-level URLs (and, via a missing leading slash in the join, as an
// unparseable host — the error that masked the real findings).
func TestClientRoutesDeepLinkReachable(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "shell-drift-1", false)
	var rid string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 LIMIT 1`, id).Scan(&rid); err != nil {
		t.Fatalf("seed result id: %v", err)
	}
	subs := map[string]string{
		":project": "rep", ":testrunId": id, ":caseId": "c1",
		":dashboardId": "d1", ":resultId": rid, ":hash": "0f1e2d3c4b",
		":spaceId": "sp-1", ":wid": "w1", ":defectId": "def-1",
		":mode":    "run",        // the compare-mode shell (run|defect) — one fills any
		":section": "appearance", // the preferences home's optional topic
	}
	for _, p := range clientRoutePaths(t) {
		url := p
		for k, v := range subs {
			url = strings.ReplaceAll(url, k, v)
		}
		if leftover := regexp.MustCompile(`:[A-Za-z]`).FindString(url); leftover != "" {
			// an unfilled :param this probe doesn't know — fail loudly so it
			// grows with the router's vocabulary.
			t.Fatalf("route %s has an unfilled param near %q (url %s) — extend subs", p, leftover, url)
		}
		if !strings.HasPrefix(url, "/") {
			// every router path must be ROOT-anchored once children are
			// composed; a relative one would string-join onto the host
			// (`http://127.0.0.1:PORTmanage`) and fail at URL parse, not at
			// the server — the mask this guards against.
			t.Fatalf("route %s composed to non-absolute %q — parser bug, not a server finding", p, url)
		}
		status, hdr, body := getRaw(t, e, url)
		if status != 200 {
			t.Errorf("deep link %s: status %d body %.120s — the server does not serve this client route", url, status, body)
			continue
		}
		if ct := hdr.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Errorf("deep link %s: content-type %q, want the SPA shell document", url, ct)
		}
	}
}
