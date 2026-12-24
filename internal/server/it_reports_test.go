// Integration tests for the embedded report viewer (spec 06, change
// add-reports): shell + brand injection, synthesized data files with
// ETag/no-store semantics, attachment streaming + pruned placeholders, the
// report-status endpoint (embedded vs link mode), fallback paths, and the
// viewer guard (the testrun report mount's own enforcement point).
package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/reports"
)

// embedFixture is the allure2 fixture without executor.json: no self-hosted
// report url — the testRun synthesizes for the embedded viewer.
func embedFixture(t *testing.T) map[string][]byte {
	t.Helper()
	files := allureFixture(t)
	delete(files, "executor.json")
	return files
}

func seedEmbedded(t *testing.T, e *env, project, ref string, live bool) string {
	t.Helper()
	u := "/api/v1/projects/" + project + "/uploads"
	if live {
		u += "?live=1"
	}
	resp, body := e.postMultipart(t, u, embedFixture(t), map[string]string{"X-Testrun-Ref": ref})
	if resp.StatusCode != 200 {
		t.Fatalf("seed upload %s: status %d body %v", ref, resp.StatusCode, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRunId in %v", body)
	}
	return id
}

func getRaw(t *testing.T, e *env, path string) (int, http.Header, []byte) {
	t.Helper()
	resp, err := e.client.Get(e.ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, raw
}

// cspShellNonce extracts the per-request script nonce from the shell's CSP
// header (script-src 'self' 'nonce-…').
func cspShellNonce(t *testing.T, csp string) string {
	t.Helper()
	m := regexp.MustCompile(`'nonce-([^']+)'`).FindStringSubmatch(csp)
	if m == nil {
		t.Fatalf("shell CSP carries no nonce: %q", csp)
	}
	return m[1]
}

// assertScriptsNonceTagged asserts every <script> tag in the shell either
// loads by src (covered by script-src 'self') or carries the CSP nonce.
func assertScriptsNonceTagged(t *testing.T, page, nonce string) {
	t.Helper()
	for i := 0; i < len(page); {
		j := strings.Index(page[i:], "<script")
		if j < 0 {
			return
		}
		tag := page[i+j:]
		end := strings.Index(tag, ">")
		if end < 0 {
			t.Fatalf("unterminated script tag at offset %d", i+j)
		}
		attrs := strings.TrimSpace(tag[len("<script"):end])
		i += j + end + 1
		if strings.Contains(attrs, "src=") {
			continue // external script: 'self' admits it, nonce not needed
		}
		if !strings.Contains(attrs, `nonce="`+nonce+`"`) {
			t.Errorf("inline script without the CSP nonce: <script %s>", attrs)
		}
	}
}

// --- embedded shell + brand -------------------------------------------------------

func TestReportViewerShell(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "run-1", false)

	// The bare path redirects onto the trailing-slash mount.
	resp, err := e.client.Get(e.ts.URL + "/testruns/" + id + "/report")
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if !strings.HasSuffix(resp.Request.URL.Path, "/testruns/"+id+"/report/") {
		t.Fatalf("bare viewer path did not redirect onto the mount: %s", resp.Request.URL.Path)
	}

	// The synthesized shell (the AWESOME style — D0.4 relocated the
	// pre-namespace mount under /report/awesome/): per-testRun options,
	// brand.css injected after the vendored stylesheet, NO analytics tags
	// (VENDORED.md deviation).
	status, hdr, body := getRaw(t, e, "/testruns/"+id+"/report/awesome/")
	if status != 200 {
		t.Fatalf("shell status = %d: %s", status, body)
	}
	page := string(body)
	for _, want := range []string{
		"window.allureReportOptions",
		`"reportUuid":"` + id + `"`,
		`"cacheKey":"`,
		"brand.css",
		`<div id="app"></div>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("shell missing %q", want)
		}
	}
	for _, banned := range []string{"googletagmanager", "google-analytics", "gtag"} {
		if strings.Contains(page, banned) {
			t.Errorf("shell must not phone home: found %q", banned)
		}
	}
	if ct := hdr.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("shell content-type = %q", ct)
	}
	if csp := hdr.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
		t.Errorf("shell CSP = %q", csp)
	}
	// P4 (openspec update-vendored-allure-report): font-src admits the
	// build's data: fonts; scripts stay 'self' plus the nonce — never
	// 'unsafe-inline' (the whole header's byte identity is
	// TestReportViewerOpenGuard's).
	csp := hdr.Get("Content-Security-Policy")
	if !strings.Contains(csp, "; font-src 'self' data:; ") {
		t.Errorf("shell CSP font-src = %q, want 'self' data:", csp)
	}
	if strings.Contains(csp, "unsafe-inline'") && strings.Contains(strings.SplitN(csp, "script-src", 2)[1], "unsafe-inline") {
		t.Errorf("shell CSP widens script-src: %q", csp)
	}
	// Nonce contract (review F2): script-src 'self' alone blocked the
	// shell's inline boot scripts in real browsers. Every inline script
	// must carry the nonce echoed in the CSP header — 6 of them (options,
	// base-href, the window.open guard, the trace notice, the attachment
	// fetch guard, data-ready — the template's count with D3, D4, D6, D7
	// and D8: the metric-augment shim was retired, the CLI's window.allure
	// shim is omitted) plus the src'd bundle. fix-embedded-report-download-
	// window's P24d: the guard's script dropped reds the count (MF1).
	nonce := cspShellNonce(t, hdr.Get("Content-Security-Policy"))
	assertScriptsNonceTagged(t, page, nonce)
	if got := strings.Count(page, `nonce="`+nonce+`"`); got != 6 {
		t.Errorf("scripts carrying the nonce = %d, want 6", got)
	}
	if strings.Count(page, "<script") != 7 {
		t.Errorf("script tags = %d, want 7 (6 inline + the vendored bundle)", strings.Count(page, "<script"))
	}
	// Fresh nonce per response: a reused nonce would be a cache bug, not a
	// nonce (and would keep working after the response it was minted for).
	_, hdr2, _ := getRaw(t, e, "/testruns/"+id+"/report/awesome/")
	if nonce2 := cspShellNonce(t, hdr2.Get("Content-Security-Policy")); nonce2 == nonce {
		t.Error("shell nonce reused across responses")
	}
	if hdr.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("shell missing nosniff")
	}
	if cc := hdr.Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("shell cache-control = %q, want no-cache (cacheKey is per-testRun)", cc)
	}

	// The vendored entrypoints the shell references must serve, immutable:
	// main.js (required), brand.css and a font; main.css serves only when
	// the manifest carries one (P2: the 3.34.1 manifest does not — its CSS
	// is injected at run time — and the shell links none).
	js, css, err := reports.ShellAssets()
	if err != nil {
		t.Fatal(err)
	}
	assets := []string{js, "brand.css", "fonts/ibm-plex-sans-400.woff2"}
	if css != "" {
		assets = append(assets, css)
	} else if strings.Contains(page, `rel="stylesheet" type="text/css" href="`+css+`"`) {
		t.Error("shell links an absent stylesheet")
	}
	for _, asset := range assets {
		status, hdr, _ = getRaw(t, e, "/testruns/"+id+"/report/awesome/"+asset)
		if status != 200 {
			t.Errorf("asset %s: status %d", asset, status)
			continue
		}
		if cc := hdr.Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
			t.Errorf("asset %s cache-control = %q, want immutable", asset, cc)
		}
		if hdr.Get("Content-Type") == "" {
			t.Errorf("asset %s has no content type", asset)
		}
	}
	if status, _, _ = getRaw(t, e, "/testruns/"+id+"/report/../../etc/passwd"); status == 200 {
		t.Error("traversal path served")
	}
}

// TestReportViewerOpenGuard pins P1 of openspec fix-awesome-trace-popup
// on the SERVED shell — the report mount's and the per-result mount's,
// the two documents serveShell writes for the browser: the shell's own
// window.open guard is present, carries the response's nonce, and
// precedes the bundle's <script src>, its body carrying the hardening's
// law strings (fix-popup-guard-hardening: the host compared after
// normalization, the document.open wrap by argument count); and
// serveShell's
// Content-Security-Policy is byte-identical to the base's (the cure is
// the script, never a directive). Mutants: M1 the guard removed, M5 the
// guard placed after the bundle, and an unnonce'd guard red here (the
// export's leg is internal/offline's).
func TestReportViewerOpenGuard(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "run-1", false)
	var rid string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 ORDER BY seq LIMIT 1`, id).Scan(&rid); err != nil {
		t.Fatalf("fixture result id: %v", err)
	}
	for _, mount := range []struct{ name, path string }{
		{"the report mount", "/testruns/" + id + "/report/awesome/"},
		{"the per-result mount", "/testruns/" + id + "/results/" + rid + "/report/"},
	} {
		status, hdr, body := getRaw(t, e, mount.path)
		if status != 200 {
			t.Fatalf("%s: shell status = %d: %s", mount.name, status, body)
		}
		page := string(body)
		nonce := cspShellNonce(t, hdr.Get("Content-Security-Policy"))
		// THE HEADER DOES NOT MOVE: the base's policy, the nonce aside,
		// byte for byte (no sandbox directive, no widening) — re-pinned by
		// update-vendored-allure-report to the widened font-src (the one
		// move of that change: the 3.34.1 build's data: fonts); the guard's
		// assertions below pass untouched.
		wantCSP := "default-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; style-src 'self' 'unsafe-inline'; script-src 'self' 'nonce-" + nonce + "'; connect-src 'self'"
		if got := hdr.Get("Content-Security-Policy"); got != wantCSP {
			t.Errorf("%s: shell CSP moved:\n got %q\nwant %q", mount.name, got, wantCSP)
		}
		assertServedOpenGuard(t, mount.name, page, nonce)
	}
}

// TestReportViewerTraceNotice pins P19 of openspec add-trace-blocked-notice
// on the SERVED shell — the report mount's and the per-result mount's, the
// two documents serveShell writes for the browser: D7's three parts of ours
// are there (the style element, the closed <dialog>, the nonce'd script), the
// script right after the guard's and before the bundle's; and, since
// fix-embedded-report-download-window (P24d), D8's script beside it: the
// attachment fetch guard, exactly once by its marker, right after the notice's
// and before the bundle's, nonce'd like it. The CSP stays the
// base's byte for byte (the style rides style-src 'unsafe-inline', the loader's
// own source; the script rides the nonce: nothing widens —
// TestReportViewerOpenGuard reads the header). Mutants M19 (a part dropped), a
// late script and an unnonce'd script red here, and MF1 (D8's script dropped)
// and MF7 (D8 late) on the guard's leg (the export's leg is
// internal/offline's; the structural read of both shapes is internal/reports').
func TestReportViewerTraceNotice(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "notice", "d7-1", false)
	var rid string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 ORDER BY seq LIMIT 1`, id).Scan(&rid); err != nil {
		t.Fatalf("fixture result id: %v", err)
	}
	for _, mount := range []struct{ name, path string }{
		{"the report mount", "/testruns/" + id + "/report/awesome/"},
		{"the per-result mount", "/testruns/" + id + "/results/" + rid + "/report/"},
	} {
		status, hdr, body := getRaw(t, e, mount.path)
		if status != 200 {
			t.Fatalf("%s: shell status = %d: %s", mount.name, status, body)
		}
		assertServedTraceNotice(t, mount.name, string(body), cspShellNonce(t, hdr.Get("Content-Security-Policy")))
		assertServedAttachmentFetchGuard(t, mount.name, string(body), cspShellNonce(t, hdr.Get("Content-Security-Policy")))
	}
}

// assertServedAttachmentFetchGuard reads one served shell's D8 (openspec
// fix-embedded-report-download-window, P24d's served leg): the attachment
// fetch guard's script — the inline script whose body carries the marker
// tor-attachment-fetch-guard — exactly once, right after the trace notice's
// and before the bundle's <script src>, carrying the response's nonce.
// Mutants MF1 (the script dropped) and MF7 (it placed after the bundle) red
// here (the structural read of both shapes is internal/reports').
func assertServedAttachmentFetchGuard(t *testing.T, where, page, nonce string) {
	t.Helper()
	ms := shellScriptRe.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, "<script") {
		t.Fatalf("%s: script elements read = %d, <script tags = %d", where, len(ms), strings.Count(page, "<script"))
	}
	notice, fetchGuard, bundle := -1, -1, -1
	for i, m := range ms {
		body := page[m[4]:m[5]]
		if strings.Contains(body, "tor-trace-notice") {
			notice = i
		}
		if strings.Contains(body, "tor-attachment-fetch-guard") {
			if fetchGuard >= 0 {
				t.Fatalf("%s: the attachment fetch guard's script appears twice", where)
			}
			fetchGuard = i
		}
		if strings.Contains(page[m[2]:m[3]], "src=") {
			bundle = i
		}
	}
	if notice < 0 {
		t.Fatalf("%s: the served shell carries no trace notice script (D7)", where)
	}
	if fetchGuard < 0 {
		t.Fatalf("%s: the served shell carries no attachment fetch guard script (D8, REQUIRED PRESENT — MF1)", where)
	}
	if bundle < 0 {
		t.Fatalf("%s: the served shell carries no bundle <script src>", where)
	}
	if fetchGuard != notice+1 {
		t.Errorf("%s: the attachment fetch guard's script (script #%d) is not right after the trace notice's (script #%d)", where, fetchGuard, notice)
	}
	if fetchGuard > bundle {
		t.Errorf("%s: the attachment fetch guard's script (script #%d) follows the bundle (script #%d)", where, fetchGuard, bundle)
	}
	attrs := strings.TrimSpace(page[ms[fetchGuard][2]:ms[fetchGuard][3]])
	if !strings.Contains(attrs, `nonce="`+nonce+`"`) {
		t.Errorf("%s: the attachment fetch guard's script carries no nonce: <script %s>", where, attrs)
	}
}

// assertServedTraceNotice reads one served shell's D7: the trace notice's
// style element in the head (the rule .tor-trace-notice, exactly once), its
// closed <dialog> (the document's one, after the guard's script and before the
// notice's own — the script runs at parse and finds it), and its script — the
// inline script whose body carries the marker tor-trace-notice, exactly once,
// right after the guard's and before the bundle's <script src>, carrying the
// response's nonce; the nonce attribute rides the script and nothing else of
// D7.
func assertServedTraceNotice(t *testing.T, where, page, nonce string) {
	t.Helper()
	styles := 0
	for _, m := range shellStyleRe.FindAllStringSubmatchIndex(page, -1) {
		if strings.Contains(page[m[4]:m[5]], ".tor-trace-notice {") {
			styles++
		}
	}
	if styles != 1 {
		t.Errorf("%s: <style> elements carrying the trace notice's root rule = %d, want exactly one (D7's style element, REQUIRED PRESENT — M19)", where, styles)
	}
	if head := strings.Index(page, "</head>"); strings.Index(page, ".tor-trace-notice {") > head {
		t.Errorf("%s: the trace notice's style element is not in the head", where)
	}
	dialogs := shellDialogRe.FindAllStringSubmatchIndex(page, -1)
	if len(dialogs) != 1 {
		t.Fatalf("%s: <dialog> elements = %d, want exactly one (the trace notice's, D7 — M19)", where, len(dialogs))
	}
	d := dialogs[0]
	if !strings.Contains(page[d[2]:d[3]], `id="tor-trace-notice" role="alertdialog"`) {
		t.Errorf("%s: the served <dialog> is not the trace notice's alertdialog: <dialog%s>", where, page[d[2]:d[3]])
	}
	ms := shellScriptRe.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, "<script") {
		t.Fatalf("%s: script elements read = %d, <script tags = %d", where, len(ms), strings.Count(page, "<script"))
	}
	guard, notice, bundle := -1, -1, -1
	for i, m := range ms {
		body := page[m[4]:m[5]]
		if strings.Contains(body, "window.open") && strings.Contains(body, `"trace.playwright.dev"`) {
			guard = i
		}
		if strings.Contains(body, "tor-trace-notice") {
			if notice >= 0 {
				t.Fatalf("%s: the trace notice's script appears twice", where)
			}
			notice = i
		}
		if strings.Contains(page[m[2]:m[3]], "src=") {
			bundle = i
		}
	}
	if guard < 0 {
		t.Fatalf("%s: the served shell carries no window.open guard", where)
	}
	if notice < 0 {
		t.Fatalf("%s: the served shell carries no trace notice script (D7, REQUIRED PRESENT — M19)", where)
	}
	if bundle < 0 {
		t.Fatalf("%s: the served shell carries no bundle <script src>", where)
	}
	if d[0] < ms[guard][1] || d[1] > ms[notice][0] {
		t.Errorf("%s: the trace notice's dialog is not between the guard's script and its own", where)
	}
	if notice != guard+1 {
		t.Errorf("%s: the trace notice's script (script #%d) is not right after the guard's (script #%d)", where, notice, guard)
	}
	if notice > bundle {
		t.Errorf("%s: the trace notice's script (script #%d) follows the bundle (script #%d)", where, notice, bundle)
	}
	attrs := strings.TrimSpace(page[ms[notice][2]:ms[notice][3]])
	if !strings.Contains(attrs, `nonce="`+nonce+`"`) {
		t.Errorf("%s: the trace notice's script carries no nonce: <script %s>", where, attrs)
	}
	if strings.Contains(page[d[2]:d[3]], "nonce=") {
		t.Errorf("%s: the nonce attribute rides D7's script alone, never its dialog", where)
	}
}

// one <dialog> element of a shell document, as the pins read it.
var shellDialogRe = regexp.MustCompile(`(?s)<dialog([^>]*)>(.*?)</dialog>`)

// one <style> element of a shell document, as the pins read it.
var shellStyleRe = regexp.MustCompile(`(?s)<style([^>]*)>(.*?)</style>`)

// one <script> element of a shell document, as the pins read it: the
// regular expression's attrs group (between "<script" and ">") and body.
var shellScriptRe = regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)

// assertServedOpenGuard reads one served shell's script elements in
// document order and asserts the open guard — the inline script whose
// body wraps window.open and document.open and names the refusals (an
// about: destination, the host after normalization) — is present
// exactly once, carries the response's nonce, and precedes the bundle's
// <script src> (a classic, parser-blocking script: document order is
// execution order — the design's §5).
func assertServedOpenGuard(t *testing.T, where, page, nonce string) {
	t.Helper()
	ms := shellScriptRe.FindAllStringSubmatchIndex(page, -1)
	if len(ms) != strings.Count(page, "<script") {
		t.Fatalf("%s: script elements read = %d, <script tags = %d", where, len(ms), strings.Count(page, "<script"))
	}
	guard, bundle := -1, -1
	for i, m := range ms {
		attrs := strings.TrimSpace(page[m[2]:m[3]])
		body := page[m[4]:m[5]]
		if strings.Contains(body, "window.open") && strings.Contains(body, `"trace.playwright.dev"`) {
			if guard >= 0 {
				t.Fatalf("%s: the window.open guard's script appears twice", where)
			}
			guard = i
			for _, law := range []string{
				`window.open`,                     // it wraps the browser's open
				`"about:"`,                        // a blank document, by protocol
				`parsed.hostname.toLowerCase()`,   // the host's case folded first (an opaque host keeps it)
				`host === "trace.playwright.dev"`, // …then its trailing dots stripped: the normalized compare
				`document.open`,                   // the same rule on document.open
				`args.length >= 3`,                // …with three or more arguments: the window-open form
			} {
				if !strings.Contains(body, law) {
					t.Errorf("%s: the guard's body lacks %s", where, law)
				}
			}
			if !strings.Contains(attrs, `nonce="`+nonce+`"`) {
				t.Errorf("%s: the guard's script carries no nonce: <script %s>", where, attrs)
			}
		}
		if strings.Contains(attrs, "src=") {
			bundle = i
		}
	}
	if guard < 0 {
		t.Fatalf("%s: the served shell carries no window.open guard", where)
	}
	if bundle < 0 {
		t.Fatalf("%s: the served shell carries no bundle <script src>", where)
	}
	if guard > bundle {
		t.Errorf("%s: the guard (script #%d) follows the bundle (script #%d)", where, guard, bundle)
	}
}

// TestReportViewerTraversalRejected pins the traversal class end to end
// at BOTH viewer mounts (testRun + per-result). Three probe forms:
//
//  1. RAW dot-dot — ServeMux never serves an uncleaned path: it computes
//     cleanPath on the ESCAPED path and redirects (3xx) to the cleaned
//     one. The probe must not be a 200, and must not have been served at
//     the uncleaned URL.
//  2. CLEANED-FOLLOW — a redirect-following client lands on the cleaned
//     path (/testruns/etc/passwd: matches no viewer pattern, third
//     segment is "passwd" not "report"/"results"), which falls to the UI
//     catch-all and MUST answer the reserved-plane JSON 404 — never a
//     shell. This is the exact regression: handleUIShell's not-built
//     early-return answered 200 HTML for these paths in binaries without
//     the web bundle, ahead of the reserved-plane check.
//  3. %-ESCAPED dots (%2e%2e) — the mux's cleaning operates on the
//     escaped path, so these are NOT redirected: they dispatch into
//     handleReportViewer/handleResultViewer, whose TrimPrefix over the
//     DECODED r.URL.Path yields literal ".." segments in p. The mount's
//     traversal guard must reject them with 400 before any lookup.
func TestReportViewerTraversalRejected(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "trav", "trav#1", false)
	// The per-result mount needs a (testRun, result) pair that actually
	// resolves: handleResultViewer 404s a foreign result id BEFORE
	// serveViewerTree's guard runs (no-oracle ordering), so seed one
	// testRun whose result we own.
	rid, results := seedEmbeddedResult(t, e, "trav", "trav#2", false)
	result := resultID(results[0])

	// A client that does NOT follow redirects: pin the raw first hop.
	nofollow := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	mounts := []string{
		"testRun mount:    /testruns/{id}/report",
		"/testruns/" + id + "/report",
		"result mount:     /testruns/{id}/results/{rid}/report",
		"/testruns/" + rid + "/results/" + result + "/report",
	}
	for i := 0; i+1 < len(mounts); i += 2 {
		label, mount := mounts[i], mounts[i+1]

		// Form 1: raw dot-dot — must redirect (mux never serves uncleaned),
		// never 200.
		resp, err := nofollow.Get(e.ts.URL + mount + "/../../etc/passwd")
		if err != nil {
			t.Fatalf("%s: raw probe: %v", label, err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode < 300 || resp.StatusCode >= 400 {
			t.Errorf("%s: raw dot-dot = %d, want a 3xx redirect (the uncleaned path is never served)", label, resp.StatusCode)
		}

		// Form 2: follow the redirect — the cleaned path must land on the
		// reserved-plane 404 (JSON), not a shell of any kind.
		status, hdr, body := getRaw(t, e, mount+"/../../etc/passwd")
		if status != http.StatusNotFound {
			t.Errorf("%s: cleaned-follow = %d (%s), want 404", label, status, body)
		}
		if ct := hdr.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s: cleaned-follow content-type = %q, want the plane's JSON 404", label, ct)
		}

		// Form 3: escaped dots — no redirect happens; the handler's own
		// guard must reject with 400 (both spellings: per-segment %2e%2e
		// and joined %2e%2e%2f).
		for _, probe := range []string{
			"/%2e%2e/%2e%2e/etc/passwd",
			"/%2e%2e%2f%2e%2e%2fetc%2fpasswd",
		} {
			status, _, body = getRaw(t, e, mount+probe)
			if status != http.StatusBadRequest {
				t.Errorf("%s: escaped probe %s = %d (%s), want 400 (mount traversal guard)", label, probe, status, body)
			}
			var je struct {
				Error string `json:"error"`
			}
			_ = json.Unmarshal(body, &je)
			if je.Error != "report-unavailable" {
				t.Errorf("%s: escaped probe %s error = %q, want report-unavailable", label, probe, je.Error)
			}
		}
	}
}

// --- synthesized data files + caching ----------------------------------------------

func TestReportViewerDataFiles(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "run-1", false)

	// Counters: 2 latest results, 1 retry folded in.
	status, hdr, body := getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/statistic.json")
	if status != 200 {
		t.Fatalf("statistic status = %d: %s", status, body)
	}
	var stat map[string]float64
	_ = json.Unmarshal(body, &stat)
	if stat["total"] != 2 || stat["retries"] != 1 {
		t.Errorf("statistic = %v, want total=2 retries=1", stat)
	}
	etag := hdr.Get("ETag")
	if etag == "" {
		t.Fatal("synthesized data carries no ETag")
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, max-age=300" {
		t.Errorf("finished-testRun cache-control = %q, want private, max-age=300", cc)
	}

	// Conditional GET revalidates: matching If-None-Match answers 304.
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/testruns/"+id+"/report/awesome/widgets/statistic.json", nil)
	req.Header.Set("If-None-Match", etag)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusNotModified {
		t.Errorf("If-None-Match revalidation = %d, want 304", resp.StatusCode)
	}

	// Tree: both fixture suites group the leaves.
	_, _, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/default/tree.json")
	var tree struct {
		GroupsByID map[string]struct {
			Name string `json:"name"`
		} `json:"groupsById"`
	}
	_ = json.Unmarshal(body, &tree)
	names := map[string]bool{}
	for _, g := range tree.GroupsByID {
		names[g.Name] = true
	}
	if !names["Auth tests"] || !names["Shop tests"] {
		t.Errorf("tree groups = %v", names)
	}

	// Per-result detail (latest + the failed retry attempt both fetch).
	var ids []string
	rows, err := e.dbh.Read.QueryContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? ORDER BY seq`, id)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var rid string
		_ = rows.Scan(&rid)
		ids = append(ids, rid)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("fixture result ids: %v", err)
	}
	if len(ids) != 3 {
		t.Fatalf("fixture results = %d, want 3", len(ids))
	}
	for _, rid := range ids {
		status, _, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/data/test-results/"+rid+".json")
		if status != 200 {
			t.Errorf("result %s detail = %d: %s", rid, status, body)
		}
	}

	// Summary + env group ride the same snapshot.
	if status, _, _ = getRaw(t, e, "/testruns/"+id+"/report/awesome/summary.json"); status != 200 {
		t.Errorf("summary.json = %d", status)
	}
	var caseID string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT case_id FROM test_results WHERE testrun_id = ? AND is_latest = 1 LIMIT 1`, id).Scan(&caseID); err != nil {
		t.Fatal(err)
	}
	if status, _, _ = getRaw(t, e, "/testruns/"+id+"/report/awesome/data/test-env-groups/"+caseID+".json"); status != 200 {
		t.Errorf("env group = %d", status)
	}

	// Live testRuns revalidate every fetch (mutable-while-live): the
	// validator always rides, so 304s are free — but no freshness window.
	liveID := seedEmbedded(t, e, "rep", "live-1", true)
	_, hdr, _ = getRaw(t, e, "/testruns/"+liveID+"/report/awesome/widgets/statistic.json")
	if cc := hdr.Get("Cache-Control"); cc != "private, no-cache" {
		t.Errorf("live-testRun cache-control = %q, want private, no-cache", cc)
	}
	if hdr.Get("ETag") == "" {
		t.Error("live synthesized data carries no ETag")
	}
}

func TestReportViewerAttachments(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "run-1", false)

	var hash, ref string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT hash, ref FROM attachments WHERE testrun_id = ? LIMIT 1`, id).Scan(&hash, &ref); err != nil {
		t.Fatalf("fixture attachment missing: %v", err)
	}

	// Streams from storage, content-addressed + immutable.
	status, hdr, body := getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/"+hash)
	if status != 200 {
		t.Fatalf("attachment = %d: %s", status, body)
	}
	want, _ := os.ReadFile(filepath.Join("..", "ingest", "testdata", "allure2", "screenshot-1-attachment.png"))
	if string(body) != string(want) {
		t.Error("attachment bytes differ from the fixture file")
	}
	if ct := hdr.Get("Content-Type"); ct != "image/png" {
		t.Errorf("attachment content-type = %q", ct)
	}
	if cd := hdr.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("png attachment disposition = %q, want inline (allowlisted type)", cd)
	}
	if cc := hdr.Get("Cache-Control"); cc != "private, immutable, max-age=31536000" {
		t.Errorf("attachment cache-control = %q, want private, immutable, max-age=31536000", cc)
	}
	if etag := hdr.Get("ETag"); etag != `"`+hash+`"` {
		t.Errorf("attachment ETag = %q, want the content hash %q", etag, hash)
	}

	// The vendored build appends the mime-derived extension client-side
	// (…/{hash}.png?attachment) while our blob ids are bare hashes — the
	// server strips one trailing extension so the vendored viewer's
	// attachment opens work (the composed viewer always asks bare-hash).
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/"+hash+".png?attachment")
	if status != 200 {
		t.Fatalf("attachment (vendored ext form) = %d: %s", status, body)
	}

	// Unknown hash: the explicit placeholder, never fabricated bytes.
	status, _, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/deadbeef")
	if status != 404 {
		t.Fatalf("unknown attachment = %d", status)
	}
	var ph map[string]any
	_ = json.Unmarshal(body, &ph)
	if ph["error"] != "report-attachment-unavailable" {
		t.Errorf("placeholder = %v", ph)
	}

	// Retention prunes the blob: placeholder + partial synthesis health.
	// Prune through the storage API, not a hand-built path — the fs
	// backend fans blobs out (blobs/{hash[:2]}/{hash}) while ref stays the
	// logical flat key.
	if err := e.store.Delete(context.Background(), ref); err != nil {
		t.Fatalf("prune blob: %v", err)
	}
	status, _, _ = getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/"+hash)
	if status != 404 {
		t.Fatalf("pruned attachment = %d", status)
	}
	_, _, body = getRaw(t, e, "/testruns/"+id+"/report/awesome/")
	_ = body
	stStatus, _, sbody := getJSON(t, e, "/api/v1/projects/rep/testruns/"+id+"/report")
	if stStatus != 200 {
		t.Fatalf("report status = %d: %v", stStatus, sbody)
	}
	data, _ := sbody["data"].(map[string]any)
	if data["synthesis_ok"] != "partial" {
		t.Errorf("synthesis_ok after prune = %v, want partial", data["synthesis_ok"])
	}
}

// --- status endpoint + link mode ----------------------------------------------------

func TestReportStatusAndLinkMode(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "run-1", false)

	status, _, body := getJSON(t, e, "/api/v1/projects/rep/testruns/"+id+"/report")
	if status != 200 {
		t.Fatalf("report status = %d: %v", status, body)
	}
	data, _ := body["data"].(map[string]any)
	if data["mode"] != "embedded" || data["available"] != true || data["synthesis_ok"] != "ok" {
		t.Errorf("embedded status = %v", data)
	}
	if data["history_policy"] != "branch" {
		t.Errorf("history_policy = %v (testRun runs on main, no policy override)", data["history_policy"])
	}
	if data["vendored_version"] != reports.VendoredVersion {
		t.Errorf("vendored_version = %v", data["vendored_version"])
	}

	// The full fixture's executor.json carries a reportUrl, AND the run
	// has ingested results — fix-link-mode-default: embedded wins; the
	// executor url rides along on the status (the external-report chip).
	linkID := seedTestRun(t, e, "rep", "executor-run", false)
	status, _, body = getJSON(t, e, "/api/v1/projects/rep/testruns/"+linkID+"/report")
	if status != 200 {
		t.Fatalf("executor-url status = %d", status)
	}
	data, _ = body["data"].(map[string]any)
	if data["mode"] != "embedded" || data["available"] != true {
		t.Errorf("executor-url status = %v (embedded wins with results)", data)
	}
	if data["url"] != "https://ci.example.com/job/ci-tests/42/allure/" {
		t.Errorf("external url not carried for the chip: %v", data)
	}

	// Explicit report.mode=link forces link-out even with results. The
	// viewer mount refuses to render a link-mode testRun, pointing at
	// the external report instead.
	if _, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.mode', 'link', 'api')`,
		linkID); err != nil {
		t.Fatal(err)
	}

	// The viewer mount refuses to render a link-mode testRun, pointing at
	// the external report instead.
	status, _, raw := getRaw(t, e, "/testruns/"+linkID+"/report/awesome/widgets/statistic.json")
	if status != 404 {
		t.Fatalf("link-mode viewer = %d", status)
	}
	var ph map[string]any
	_ = json.Unmarshal(raw, &ph)
	if ph["error"] != "report-unavailable" {
		t.Errorf("link-mode viewer body = %v", ph)
	}
	if !strings.Contains(ph["guidance"].(string), "https://ci.example.com/job/ci-tests/42/allure/") {
		t.Errorf("guidance must point at the external report: %v", ph)
	}

	// Named links surface on the status (label + URL, opaque user input).
	_, err := e.dbh.Write.ExecContext(context.Background(),
		`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'report.links', ?, 'api')`,
		id, `[{"label":"Build log","url":"https://ci.example.com/job/42/log"}]`)
	if err != nil {
		t.Fatal(err)
	}
	_, _, body = getJSON(t, e, "/api/v1/projects/rep/testruns/"+id+"/report")
	data, _ = body["data"].(map[string]any)
	links, _ := data["links"].([]any)
	if len(links) != 1 {
		t.Fatalf("named links = %v", data["links"])
	}
	link, _ := links[0].(map[string]any)
	if link["label"] != "Build log" {
		t.Errorf("named link = %v", link)
	}

	// Foreign project: indistinguishable from missing.
	status, _, _ = getJSON(t, e, "/api/v1/projects/other/testruns/"+id+"/report")
	if status != 404 {
		t.Errorf("foreign-project status = %d, want 404", status)
	}
}

// --- fallback paths ------------------------------------------------------------------

func TestReportViewerFallbacks(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "run-1", false)

	// Unknown testRun: the clear "report unavailable" JSON, no oracle.
	status, _, raw := getRaw(t, e, "/testruns/lc_does_not_exist000/report/")
	if status != 404 {
		t.Fatalf("unknown testRun = %d", status)
	}
	var ph map[string]any
	_ = json.Unmarshal(raw, &ph)
	if ph["error"] != "report-unavailable" {
		t.Errorf("unknown testRun body = %v", ph)
	}

	// Unknown data path: a fetch-contract gap is loud, never a half report.
	status, _, raw = getRaw(t, e, "/testruns/"+id+"/report/awesome/widgets/not-a-widget.json")
	if status != 404 {
		t.Fatalf("contract gap = %d", status)
	}
	_ = json.Unmarshal(raw, &ph)
	if ph["error"] != "report-unavailable" || !strings.Contains(ph["message"].(string), "not-a-widget") {
		t.Errorf("contract-gap body = %v", ph)
	}

	// A testRun without results has nothing to synthesize from.
	req, _ := http.NewRequest(http.MethodPost, e.ts.URL+"/api/v1/projects/rep/testruns",
		strings.NewReader(`{"external_ref":"empty-1"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, body := e.do(t, req)
	if resp.StatusCode != 201 {
		t.Fatalf("create empty testRun = %d: %v", resp.StatusCode, body)
	}
	emptyID, _ := body["id"].(string)
	if emptyID == "" {
		t.Fatalf("no testRun id: %v", body)
	}
	status, _, raw = getRaw(t, e, "/testruns/"+emptyID+"/report/awesome/")
	if status != 404 {
		t.Fatalf("empty testRun viewer = %d", status)
	}
	_ = json.Unmarshal(raw, &ph)
	if !strings.Contains(ph["message"].(string), "no results") {
		t.Errorf("empty-testRun body = %v", ph)
	}
	// …but its status endpoint answers honestly instead of erroring.
	st, _, sbody := getJSON(t, e, "/api/v1/projects/rep/testruns/"+emptyID+"/report")
	if st != 200 {
		t.Fatalf("empty testRun status = %d: %v", st, sbody)
	}
	data, _ := sbody["data"].(map[string]any)
	if data["available"] != false {
		t.Errorf("empty testRun available = %v", data)
	}
}

// --- viewer guard (auth) --------------------------------------------------------------

func TestReportViewerGuard(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	files := embedFixture(t)
	payload, contentType := multipartBody(t, files)
	status, _, body := e.call("POST", "/api/v1/projects/rep/uploads", adminToken,
		strings.NewReader(string(payload)), map[string]string{
			"Content-Type": contentType, "X-Testrun-Ref": "guarded"})
	if status != 200 {
		t.Fatalf("seed = %d: %v", status, body)
	}
	testRun, _ := body["testrunId"].(string)
	if testRun == "" {
		t.Fatalf("no testRun id: %v", body)
	}
	viewer := "/testruns/" + testRun + "/report/"

	// Anonymous: the viewer never serves unauthenticated (testRun ids are
	// guessable hashes).
	status, _, body = e.call("GET", viewer, "", nil, nil)
	if status != 401 || body["error"] != "unauthorized" {
		t.Errorf("anonymous viewer = %d %v, want 401 unauthorized", status, body)
	}

	// A key from another project must not even learn the testRun exists.
	// (orgs slice 2, 6fc7110): the viewer tree's refusals are the UNIFIED
	// run-miss shape — a foreign project gets the same bytes as a
	// nonexistent run (INV-1B closed on this surface)
	_, foreign := e.createKey(keyBody("other-key", []string{"other"}, []string{"testRuns:read"}, ""))
	status, _, body = e.call("GET", viewer, foreign, nil, nil)
	if status != 404 || body["error"] != "report-unavailable" {
		t.Errorf("foreign-project viewer = %d %v, want 404 report-unavailable (the unified run-miss shape)", status, body)
	}

	// Right project, wrong scope: names the missing scope.
	_, writeOnly := e.createKey(keyBody("write-key", []string{"rep"}, []string{"results:write"}, ""))
	status, _, body = e.call("GET", viewer, writeOnly, nil, nil)
	if status != 403 || !strings.Contains(body["message"].(string), "testRuns:read") {
		t.Errorf("wrong-scope viewer = %d %v, want 403 naming testRuns:read", status, body)
	}

	// Right project + scope: the shell serves.
	_, reader := e.createKey(keyBody("read-key", []string{"rep"}, []string{"testRuns:read"}, ""))
	status, _, body = e.call("GET", viewer, reader, nil, nil)
	if status != 200 {
		t.Errorf("scoped viewer = %d %v", status, body)
	}

	// Admin sees everything, on both the viewer mount and the status API.
	if status, _, _ = e.admin("GET", viewer, nil); status != 200 {
		t.Errorf("admin viewer = %d", status)
	}
	if status, _, sb := e.admin("GET", "/api/v1/projects/rep/testruns/"+testRun+"/report", nil); status != 200 {
		t.Errorf("admin status = %d: %v", status, sb)
	}
}

// --- attachment type allowlist (review F1) -------------------------------------------

// TestReportViewerAttachmentTypeAllowlist pins the XSS guard: the
// attachment's declared type is user input from the uploaded results, so an
// HTML attachment must stream as INERT text/plain with a download
// disposition (spec 06: user HTML is never rendered inline from our
// origin), while the allowlisted image keeps its type and renders inline.
func TestReportViewerAttachmentTypeAllowlist(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	files := embedFixture(t)

	// A user-supplied HTML attachment, referenced from the login result like
	// any allure2 attachment: declared type text/html, malicious payload.
	page := []byte("<html><body><script>alert('xss')</script>page source</body></html>")
	files["page-source-attachment.html"] = page
	var res map[string]any
	if err := json.Unmarshal(files["00-login-passed-result.json"], &res); err != nil {
		t.Fatal(err)
	}
	res["attachments"] = append(res["attachments"].([]any), map[string]any{
		"name": "page-source", "source": "page-source-attachment.html", "type": "text/html"})
	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	files["00-login-passed-result.json"] = raw

	resp, body := e.postMultipart(t, "/api/v1/projects/rep/uploads", files, map[string]string{"X-Testrun-Ref": "xss-run"})
	if resp.StatusCode != 200 {
		t.Fatalf("seed upload = %d: %v", resp.StatusCode, body)
	}
	id, _ := body["testrunId"].(string)
	if id == "" {
		t.Fatalf("no testRun id: %v", body)
	}

	attachmentHash := func(name string) string {
		t.Helper()
		var hash string
		if err := e.dbh.Read.QueryRowContext(context.Background(),
			`SELECT hash FROM attachments WHERE testrun_id = ? AND name = ?`, id, name).Scan(&hash); err != nil {
			t.Fatalf("attachment %s: %v", name, err)
		}
		return hash
	}

	// HTML: bytes stream unmodified, but inert — text/plain + download, and
	// a lockdown CSP behind the disposition for defense in depth.
	status, hdr, got := getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/"+attachmentHash("page-source"))
	if status != 200 {
		t.Fatalf("html attachment = %d: %s", status, got)
	}
	if string(got) != string(page) {
		t.Error("html attachment bytes must stream unmodified")
	}
	if ct := hdr.Get("Content-Type"); ct != "text/plain; charset=utf-8" {
		t.Errorf("html attachment content-type = %q, want inert text/plain", ct)
	}
	if cd := hdr.Get("Content-Disposition"); cd != "attachment" {
		t.Errorf("html attachment disposition = %q, want attachment", cd)
	}
	if csp := hdr.Get("Content-Security-Policy"); csp != "default-src 'none'" {
		t.Errorf("download-path CSP = %q, want default-src 'none'", csp)
	}

	// The allowlisted png keeps its declared type and renders inline —
	// the guard must not degrade the legitimate preview path.
	status, hdr, _ = getRaw(t, e, "/testruns/"+id+"/report/awesome/data/attachments/"+attachmentHash("screenshot"))
	if status != 200 {
		t.Fatalf("png attachment = %d", status)
	}
	if ct := hdr.Get("Content-Type"); ct != "image/png" {
		t.Errorf("png attachment content-type = %q", ct)
	}
	if cd := hdr.Get("Content-Disposition"); cd != "inline" {
		t.Errorf("png attachment disposition = %q, want inline", cd)
	}
	if csp := hdr.Get("Content-Security-Policy"); csp != "" {
		t.Errorf("inline media must not carry the download CSP: %q", csp)
	}
}

// --- auth before build (review F3) ----------------------------------------------------

// TestReportViewerAuthBeforeBuild pins the ordering: the guard's cheap
// testRun→project row read decides 401/404 BEFORE any synthesis. Poison a
// table only the full build reads (case_aggregates); if Build ran first,
// the anonymous request below would 500 instead of 401 — an unauthenticated
// Build-per-request DoS.
func TestReportViewerAuthBeforeBuild(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	files := embedFixture(t)
	payload, contentType := multipartBody(t, files)
	status, _, body := e.call("POST", "/api/v1/projects/rep/uploads", adminToken,
		strings.NewReader(string(payload)), map[string]string{
			"Content-Type": contentType, "X-Testrun-Ref": "auth-before-build"})
	if status != 200 {
		t.Fatalf("seed = %d: %v", status, body)
	}
	testRun, _ := body["testrunId"].(string)
	if testRun == "" {
		t.Fatalf("no testRun id: %v", body)
	}
	viewer := "/testruns/" + testRun + "/report/awesome/"

	// Only the FULL build reads case_aggregates (ETag stats version) — the
	// one-row project read and the guard never touch it.
	if _, err := e.dbh.Write.ExecContext(context.Background(), `DROP TABLE case_aggregates`); err != nil {
		t.Fatalf("poison stats table: %v", err)
	}

	// Anonymous: 401 straight from the guard, no build attempted.
	status, _, body = e.call("GET", viewer, "", nil, nil)
	if status != 401 || body["error"] != "unauthorized" {
		t.Errorf("anonymous viewer = %d %v, want 401 unauthorized (guard must decide before any build)", status, body)
	}

	// Authorized: the build DOES run after the guard — and now fails loudly
	// on the poisoned table, proving the ordering both ways.
	_, reader := e.createKey(keyBody("read-key", []string{"rep"}, []string{"testRuns:read"}, ""))
	status, _, body = e.call("GET", viewer, reader, nil, nil)
	if status != 500 {
		t.Errorf("authorized viewer = %d %v, want 500 (post-guard build hits the poisoned table)", status, body)
	}
}

// --- real-browser boot (review F2) ----------------------------------------------------

// TestReportViewerHeadlessBoot loads the shell in headless chromium under
// the served CSP and asserts the viewer actually boots — the inline boot
// scripts run (nonce honored) and the report tree renders into the DOM.
// Skips when no chromium is on PATH (the nonce header/tag contract stays
// covered by TestReportViewerShell).
func TestReportViewerHeadlessBoot(t *testing.T) {
	t.Parallel()
	bin := ""
	for _, cand := range []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable"} {
		if p, err := exec.LookPath(cand); err == nil {
			bin = p
			break
		}
	}
	if bin == "" {
		t.Skip("no chromium binary on PATH — CSP nonce contract is covered by TestReportViewerShell")
	}
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "rep", "boot-1", false)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, //nolint:gosec // G204: the suite's own command, a chromium binary found on PATH by name: every argument a constant, the test's temp dir or its own server's URL (fix-lint-gosec, R-LG-6)
		"--headless=new", "--no-sandbox", "--disable-gpu", "--disable-dev-shm-usage",
		"--user-data-dir="+t.TempDir(),
		"--virtual-time-budget=30000",
		"--dump-dom", e.ts.URL+"/testruns/"+id+"/report/awesome/")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("chromium dump-dom: %v", err)
	}
	dom := string(out)
	// The app rendered the tree: suite names from the fixture must be in
	// the final DOM (a CSP violation kills every inline boot script and
	// leaves only the loader).
	for _, want := range []string{"Auth tests", "Shop tests"} {
		if !strings.Contains(dom, want) {
			t.Errorf("booted DOM missing %q — the viewer did not render under the served CSP", want)
		}
	}
	if strings.Contains(dom, "allure-app-loader") && !strings.Contains(dom, "Auth tests") {
		t.Error("loader still mounted and no tree rendered — shell boot blocked (CSP)")
	}
}

// TestReportViewerThirdPartyNotices is the served-notice pin (openspec
// update-vendored-allure-report, task 7.4): the vendored tree's notice —
// generated from the licence inventory — reaches a reader on every viewer
// mount as text/plain (never the SPA history fallback): elkjs 0.9.3 under
// the EPL-2.0 arm of the owner's ruling with the Eclipse Public License
// text, and the Mermaid feature's MIT libraries with their copyright
// lines. The offline export's leg is internal/offline's.
func TestReportViewerThirdPartyNotices(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	id := seedEmbedded(t, e, "notices", "run-1", false)
	var rid string
	if err := e.dbh.Read.QueryRowContext(context.Background(),
		`SELECT id FROM test_results WHERE testrun_id = ? AND is_latest = 1 ORDER BY seq LIMIT 1`, id).Scan(&rid); err != nil {
		t.Fatalf("fixture result id: %v", err)
	}
	want, _, ok := reports.BrandFile(reports.VendoredNoticeName)
	if !ok {
		t.Fatal("the vendored tree's notice is not among the embedded assets")
	}
	for _, mount := range []struct{ name, path string }{
		{"the report mount", "/testruns/" + id + "/report/awesome/"},
		{"the per-result mount", "/testruns/" + id + "/results/" + rid + "/report/"},
	} {
		status, hdr, body := getRaw(t, e, mount.path+reports.VendoredNoticeURL)
		if status != 200 {
			t.Fatalf("%s: the notice answers %d", mount.name, status)
		}
		if ct := hdr.Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
			t.Errorf("%s: the notice's content type = %q, want text/plain", mount.name, ct)
		}
		if cc := hdr.Get("Cache-Control"); !strings.Contains(cc, "immutable") {
			t.Errorf("%s: the notice's cache-control = %q, want the brand assets' immutable", mount.name, cc)
		}
		if !bytes.Equal(body, want) {
			t.Errorf("%s: the served notice differs from the embedded %s (%d vs %d bytes)", mount.name, reports.VendoredNoticeName, len(body), len(want))
		}
		text := string(body)
		for _, s := range []string{
			"elkjs 0.9.3", "Licence: EPL-2.0", "unmodified", "https://github.com/kieler/elkjs",
			"# Eclipse Public License - v 2.0",
			"mermaid 12.2.0", "Copyright (c) 2014 - 2022 Knut Sveidqvist",
			"cytoscape 3.34.3", "The Cytoscape Consortium",
			"dagre not stated by the carrier's bytes", "Original dagre copyright",
			"katex 0.18.10", "Khan Academy",
			"GENERATED from internal/reports/vendor_licenses.yml",
		} {
			if !strings.Contains(text, s) {
				t.Errorf("%s: the notice does not name %q", mount.name, s)
			}
		}
		if strings.Contains(text, "<div id=\"app\"></div>") {
			t.Errorf("%s: the SPA shell answered where the notice should", mount.name)
		}
	}
	// The first-party viewer's own licence is stated beside the libraries.
	if !strings.Contains(string(want), "Allure Report 3.34.1 — Apache-2.0") {
		t.Error("the notice does not state the viewer's own licence")
	}
}
