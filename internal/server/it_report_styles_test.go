// Integration tests for the report style namespace (add-ui-refactor
// D0.4): /testruns/{id}/report/{style}/ routing matrix, the base default
// (testorama served directly, no redirect), data files served identically
// under both styles, the SPA shell's CSP contract, and unknown-style 404s.
package server_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/server"
)

// TestReportStyleTestoramaRootIsTheSPADocument is the routing matrix's
// one BUILT-only assert, a shell-reading test of its own (openspec
// fix-micro-2026-12-06, item 2): the testorama style root serves the SPA
// document — the #app mount, and no vendored boot marker (the awesome
// shell carries an #app of its own, so the mount alone would let the
// vendored app through) — never another document. It reads the BUILT
// shell, so it rides the counted road (skipWithoutBundle, through
// export_test.go): the bundle absent, it skips by the named reason,
// counted, naming the remedy; embedded, it runs, and a skip then fails
// the binary (TestMain's shellSkipCheck) — the assert is never dropped
// without a word.
func TestReportStyleTestoramaRootIsTheSPADocument(t *testing.T) {
	t.Parallel()
	server.SkipWithoutBundle(t)
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "styles-root", false)

	status, hdr, body := getRaw(t, e, "/testruns/"+id+"/report/testorama/")
	if status != 200 || hdr.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("testorama style: status=%d ct=%q", status, hdr.Get("Content-Type"))
	}
	// the not-built notice has no #app mount
	if !strings.Contains(string(body), `<div id="app">`) {
		t.Errorf("testorama style root is not the SPA document (missing #app mount): %.200s", body)
	}
	// the vendored awesome shell does: the boot marker tells the two apart
	if strings.Contains(string(body), "window.allureReportOptions") {
		t.Error("testorama style root serves the vendored app, not the SPA document")
	}
}

// TestReportStyleRoutingMatrix walks the namespace: every known style
// answers with its own surface at its own path, the base serves the
// testorama style DIRECTLY (D0.4's no-redirect default), and unknown
// styles 404 naming the known set. Every assert here holds of the
// not-built notice as of the built shell (the notice is the shell's
// stand-in at the same paths), so the matrix runs in BOTH modes and
// never skips for want of the bundle; its one built-only assert — the
// #app mount on the testorama style root — is
// TestReportStyleTestoramaRootIsTheSPADocument's, on the counted road.
func TestReportStyleRoutingMatrix(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "styles-1", false)

	// testorama style root: the SPA shell — same bytes as the base path
	// (the default IS this style), never the vendored app.
	torStatus, torHdr, torBody := getRaw(t, e, "/testruns/"+id+"/report/testorama/")
	if torStatus != 200 || torHdr.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Fatalf("testorama style: status=%d ct=%q", torStatus, torHdr.Get("Content-Type"))
	}
	if strings.Contains(string(torBody), "window.allureReportOptions") {
		t.Error("testorama style serves the vendored app — it must be the SPA shell")
	}

	// Base: the testorama style served DIRECTLY — same content type, same
	// document, and explicitly NOT a redirect (alpha rule, D0.4).
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/testruns/"+id+"/report/", nil)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	baseBody := make([]byte, len(torBody))
	n, _ := resp.Body.Read(baseBody)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("base status = %d, want 200 (no redirect — the default style serves here)", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("base content-type = %q", resp.Header.Get("Content-Type"))
	}
	if string(baseBody[:n]) != string(torBody) {
		t.Error("base path and /report/testorama/ serve different documents — the default must BE the testorama style")
	}

	// compare-awesome-testorama (dev parity page): also the SPA shell —
	// and 'compare' alone is an unknown style now (reserved segment).
	status, _, body := getRaw(t, e, "/testruns/"+id+"/report/compare-awesome-testorama/")
	if status != 200 || strings.Contains(string(body), "window.allureReportOptions") {
		t.Errorf("compare page = %d, want the SPA shell", status)
	}
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/compare/")
	if status != 404 || !strings.Contains(string(body), "unknown report style") {
		t.Errorf("bare compare = %d %s, want unknown-style 404 ('compare' is reserved)", status, body)
	}

	// awesome style root: the vendored app with its nonce'd boot contract.
	status, hdr, body := getRaw(t, e, "/testruns/"+id+"/report/awesome/")
	if status != 200 || !strings.Contains(string(body), "window.allureReportOptions") {
		t.Fatalf("awesome style: status=%d", status)
	}
	nonce := cspShellNonce(t, hdr.Get("Content-Security-Policy"))
	assertScriptsNonceTagged(t, string(body), nonce)
	// The style alias without the trailing slash is NOT a style redirect
	// target: the mux serves /report/awesome/ only (documented in the
	// how-to; the base no-slash form still 301s onto the mount root).
	if status, _, _ = getRaw(t, e, "/testruns/"+id+"/report/awesome/index.html"); status != 200 {
		t.Errorf("awesome index.html alias = %d", status)
	}

	// Unknown style: 404 naming the namespace (never a silent fallback —
	// a typo'd style must be discoverable, and future styles are additive).
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/tableau/")
	if status != 404 || !strings.Contains(string(body), "unknown report style") ||
		!strings.Contains(string(body), "testorama") || !strings.Contains(string(body), "awesome") {
		t.Errorf("unknown style = %d %s, want 404 naming the styles", status, body)
	}
	// Data-shaped sub-paths under the base are unknown styles too (the
	// base is a document, not a dataset root).
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/widgets/statistic.json")
	if status != 404 || !strings.Contains(string(body), "unknown report style") {
		t.Errorf("base sub-path = %d %s, want unknown-style 404", status, body)
	}
}

// TestReportStyleSPAShellCSP pins the SPA shell contract at the style
// path: the same CSP the app shell serves at / (script-src 'self' — the
// SPA carries no inline scripts; the nonce contract is the AWESOME
// shell's), nosniff on, revalidate-always caching.
func TestReportStyleSPAShellCSP(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "styles-csp", false)

	_, appHdr, _ := getRaw(t, e, "/")
	_, styleHdr, _ := getRaw(t, e, "/testruns/"+id+"/report/testorama/")
	for _, h := range []string{"Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "Cache-Control"} {
		if appHdr.Get(h) != styleHdr.Get(h) {
			t.Errorf("style shell header %s = %q, app shell = %q (the contract must not drift)",
				h, styleHdr.Get(h), appHdr.Get(h))
		}
	}
	if !strings.Contains(styleHdr.Get("Content-Security-Policy"), "script-src 'self'") {
		t.Errorf("style shell CSP = %q, want script-src 'self'", styleHdr.Get("Content-Security-Policy"))
	}
}

// TestReportStyleDataFilesUnderBothStyles pins the data contract: the
// synthesized data files answer identically (bytes + ETag) under the
// awesome AND testorama prefixes — future styles and the compare page
// share one dataset contract.
func TestReportStyleDataFilesUnderBothStyles(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "styles-data", false)

	var rid string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 LIMIT 1`, id).Scan(&rid); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"widgets/statistic.json", "data/test-results/" + rid + ".json"} {
		sA, hA, bA := getRaw(t, e, "/testruns/"+id+"/report/awesome/"+p)
		sT, hT, bT := getRaw(t, e, "/testruns/"+id+"/report/testorama/"+p)
		if sA != 200 || sT != 200 {
			t.Errorf("%s: awesome=%d testorama=%d", p, sA, sT)
			continue
		}
		if string(bA) != string(bT) {
			t.Errorf("%s: bytes differ between styles", p)
		}
		if hA.Get("ETag") != hT.Get("ETag") {
			t.Errorf("%s: ETags differ between styles (%q vs %q)", p, hA.Get("ETag"), hT.Get("ETag"))
		}
	}
	// Attachments stream under both styles (bare-hash URLs — the composed
	// view's inline opens + the viewer's mount share the blob route).
	var hash string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT a.hash FROM attachments a JOIN test_results r ON r.id = a.result_id
		 WHERE r.testrun_id = ? AND a.missing = 0 LIMIT 1`, id).Scan(&hash); err == nil {
		sA, _, _ := getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/"+hash)
		sT, _, _ := getRaw(t, e, "/testruns/"+id+"/report/testorama/data/attachments/"+hash)
		if sA != 200 || sT != 200 {
			t.Errorf("attachment under styles: awesome=%d testorama=%d", sA, sT)
		}
	}
}

// TestReportStyleGuardCoversNamespace: the viewer guard runs BEFORE style
// dispatch — every style path (and unknown ones) enforces the same 401
// for anonymous access in keyed mode.
func TestReportStyleGuardCoversNamespace(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	payload, contentType := multipartBody(t, embedFixture(t))
	status, _, body := e.call("POST", "/api/v1/projects/rep/uploads", adminToken,
		strings.NewReader(string(payload)), map[string]string{
			"Content-Type": contentType, "X-Testrun-Ref": "styles-guard"})
	if status != 200 {
		t.Fatalf("seed = %d: %v", status, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRun id: %v", body)
	}
	for _, p := range []string{
		"/testruns/" + id + "/report/",
		"/testruns/" + id + "/report/testorama/",
		"/testruns/" + id + "/report/awesome/",
		"/testruns/" + id + "/report/compare-awesome-testorama/",
		"/testruns/" + id + "/report/nope/",
	} {
		status, _, body := e.call("GET", p, "", nil, nil)
		if status != 401 || body["error"] != "unauthorized" {
			t.Errorf("anonymous %s = %d %v, want 401", p, status, body)
		}
	}
}
