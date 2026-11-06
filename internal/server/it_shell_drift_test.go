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
// package server; this one needs newEnv/seedEmbedded from server_test).
func clientRoutePaths(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "router", "routes.ts"))
	if err != nil {
		t.Fatalf("read client route table: %v", err)
	}
	re := regexp.MustCompile(`path:\s*'([^']+)'`)
	var out []string
	for _, m := range re.FindAllStringSubmatch(string(raw), -1) {
		p := m[1]
		if strings.Contains(p, "pathMatch") {
			continue
		}
		out = append(out, p)
	}
	if len(out) < 10 {
		t.Fatalf("parsed only %d routes from routes.ts — table shape changed?", len(out))
	}
	return out
}

// TestClientRoutesDeepLinkReachable: sample-fill every router path and
// assert the server serves an HTML document for each.
func TestClientRoutesDeepLinkReachable(t *testing.T) {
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
		":spaceId": "sp-1",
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
