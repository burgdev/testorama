// UI shell integration tests (openspec: add-ui-shell): the SPA served by
// the real server mux. The shell/assets assertions run only when the
// binary-under-test was built with the web bundle (web/dist present at
// compile time, see web/web.go): CI without node gets the not-built notice
// assertions instead — documented graceful skip, never a false green.
// Both skips ride the COUNTED road (server.SkipWithoutBundle, openspec
// fix-server-red-set-2 R2): by the named reason when the bundle is
// absent, never when it is embedded.
package server_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/web"
)

// TestUIShell asserts the SPA serving contract when the bundle is built:
// shell at /, hashed assets immutable, SPA history fallback, reserved
// planes never shadowed by the shell.
func TestUIShell(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	seedTestRun(t, e, "demo", "ui-shell#1", false) // sanity: data plane works through the same mux

	resp, body := e.get(t, "/")
	defer resp.Body.Close()

	if !web.Built() {
		// Graceful skip path (node-less CI): the not-built notice must be
		// an honest HTML page, not a 404 or empty body.
		if resp.StatusCode != 200 {
			t.Fatalf("not-built shell: want 200, got %d", resp.StatusCode)
		}
		if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Fatalf("not-built shell content-type %q", ct)
		}
		if !strings.Contains(body, "just web build") {
			t.Error("not-built shell lacks build guidance")
		}
		if !strings.Contains(body, "/api/v1") {
			t.Error("not-built shell should point at the API")
		}
		// The counted skip (openspec fix-micro-2026-12-06, item 3). The
		// four notice asserts above stay BEFORE the call: a failing one
		// still fails the test (Go reports FAIL over SKIP).
		server.SkipWithoutBundle(t)
	}

	// Shell contract.
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("shell content-type %q", ct)
	}
	if !strings.Contains(body, `id="app"`) {
		t.Error("shell lacks #app mount")
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("shell cache-control %q, want no-cache", cc)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
		t.Errorf("shell CSP missing default-src: %q", csp)
	}
	// fix-csp-blob-frame: HTML attachments render in a sandboxed iframe
	// via an object URL — frame-src must carry blob: or the frame is
	// blocked (the user's console violation).
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "frame-src 'self' blob:") {
		t.Errorf("shell CSP missing frame-src blob: %q", csp)
	}

	// Hashed asset: immutable, correct type, byte-identical body.
	assetRe := regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`)
	m := assetRe.FindStringSubmatch(body)
	if m == nil {
		t.Fatal("no hashed asset reference in shell")
	}
	assetPath := m[1]
	a1, ab1 := e.get(t, assetPath)
	if a1.StatusCode != 200 {
		t.Fatalf("asset %s: status %d", assetPath, a1.StatusCode)
	}
	if cc := a1.Header.Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("asset cache-control %q, want immutable", cc)
	}
	if ct := a1.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("asset content-type %q", ct)
	}
	a2, ab2 := e.get(t, assetPath)
	if a1.Header.Get("Cache-Control") != a2.Header.Get("Cache-Control") || ab1 != ab2 {
		t.Error("asset response not stable across fetches")
	}

	// SPA history-mode fallback: client route serves the shell
	// (add-ui-nav: /projects/{name}/… leads the URL anatomy).
	fb, fbody := e.get(t, "/projects/demo/testruns")
	if fb.StatusCode != 200 || !strings.Contains(fbody, `id="app"`) {
		t.Errorf("SPA fallback: status %d, shell=%v", fb.StatusCode, strings.Contains(fbody, `id="app"`))
	}

	// Reserved planes are never shadowed: unknown /api path 404s as JSON.
	na, nab := e.get(t, "/api/v2/nope")
	if na.StatusCode != 404 {
		t.Errorf("unknown api path: want 404, got %d", na.StatusCode)
	}
	if !strings.Contains(nab, `"error"`) {
		t.Errorf("unknown api path body should be a JSON error: %.120s", nab)
	}
	// The real API still answers through the same mux.
	hb, hbody := e.get(t, "/api/v1/health")
	if hb.StatusCode != 200 || !strings.Contains(hbody, `"status":"ok"`) {
		t.Errorf("health through same mux: status %d body %.120s", hb.StatusCode, hbody)
	}
}

// get is a plain GET returning the response and full body. It reads the
// body to its end and closes it (the close's error adds nothing to a
// body read whole); the directive tells bodyclose the helper is the one
// that closes (it skips a function that returns *http.Response and would
// otherwise hold every caller to a close of the already-closed body).
//
//bodyclose:handled
func (e *env) get(t *testing.T, path string) (*http.Response, string) {
	t.Helper()
	resp, err := e.client.Get(e.ts.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	return resp, string(raw)
}

// TestUIStorageDeepLink (catch-up review #2 red 1): /storage is a client
// route — a reload or pasted URL must serve the shell, not the JSON 404.
func TestUIStorageDeepLink(t *testing.T) {
	t.Parallel()
	// reads the BUILT shell: the counted skip by the named reason when
	// the binary was compiled without the bundle, none when it carries it
	server.SkipWithoutBundle(t)
	e := newEnv(t, nil)
	resp, body := e.get(t, "/storage")
	if resp.StatusCode != 200 || !strings.Contains(body, `id="app"`) {
		t.Errorf("GET /storage: status %d, shell=%v — the isShellPath allowlist must cover every client route", resp.StatusCode, strings.Contains(body, `id="app"`))
	}
}

// TestUIThirdPartyNotices (fix-deps-npm-web-2026-12-16): the generated
// third-party notices file — every production dependency with its licence
// text, elkjs under the EPL-2.0 arm the owner admitted on 2026-12-16 —
// reaches a browser at its stable URL from the RUNNING binary: an exact
// bundle file (the Vite plugin writes it into web/dist; the embed carries
// it), answered as text/plain, never swallowed by the SPA history-mode
// fallback (which would answer the shell as text/html). The counted skip
// by the named reason when the binary was compiled without the bundle.
func TestUIThirdPartyNotices(t *testing.T) {
	t.Parallel()
	server.SkipWithoutBundle(t)
	e := newEnv(t, nil)
	resp, body := e.get(t, "/third-party-notices.txt")
	if resp.StatusCode != 200 {
		t.Fatalf("GET /third-party-notices.txt: want 200, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Errorf("notices content-type %q, want text/plain (the SPA fallback answers text/html)", ct)
	}
	if strings.Contains(body, `id="app"`) {
		t.Error("the notices URL answered the SPA shell — the history-mode fallback swallowed the file")
	}
	for _, want := range []string{"elkjs", "EPL-2.0 OR GPL-3.0-or-later", "Eclipse Public License", "never hand-written"} {
		if !strings.Contains(body, want) {
			t.Errorf("notices lack %q", want)
		}
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
		t.Errorf("notices cache-control %q, want no-cache (an unhashed bundle file revalidates)", cc)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("notices lack nosniff")
	}
}

// TestUIShell404WayHome (openspec add-page-titles R10, R12, R13; pin G1):
// the server's own unknown-address page says what happened and what to do
// next, links the projects and the start page, runs no script, keeps the
// escaped path and the JSON payload (behind a closed disclosure), and
// leaves the reserved planes their JSON answer.
func TestUIShell404WayHome(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.get(t, "/zz-not-a-route")
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("unknown shell path: want 404, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("404 content-type %q, want text/html", ct)
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("404 cache-control %q, want no-store", cc)
	}
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "script-src 'self';") {
		t.Errorf("404 CSP %q, want the shell's baseline", csp)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("404 lacks nosniff")
	}
	for _, want := range []string{
		"<title>Nothing at this address · Testorama</title>",
		"<h1>Nothing at this address</h1>",
		"<p>The link may be old or mistyped. Check the address, or go to your projects.</p>",
		`<a href="/projects">Go to projects</a>`,
		`<a href="/">Go to your start page</a>`,
		`<img src="/logo.svg" alt=""`,
		"<code>/zz-not-a-route</code>",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("404 page lacks %q", want)
		}
	}
	for _, banned := range []string{"—", "<script"} {
		if strings.Contains(body, banned) {
			t.Errorf("404 page holds %q", banned)
		}
	}
	// the payload sits inside a CLOSED disclosure: no open attribute
	closed := regexp.MustCompile(`(?s)<details>\s*<summary>Technical details</summary>\s*<pre>\{[^<]*"error":"not-found"[^<]*\}</pre>\s*</details>`)
	if !closed.MatchString(body) {
		t.Errorf("404 payload is not inside a closed <details>: %s", body)
	}

	for _, p := range []string{"/api/zz-nope", "/files/zz-nope", "/testruns/zz-nope"} {
		r, b := e.get(t, p)
		_ = r.Body.Close()
		if r.StatusCode != 404 {
			t.Errorf("%s: want 404, got %d", p, r.StatusCode)
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
			t.Errorf("%s: content-type %q, want the JSON answer (%.120s)", p, ct, b)
		}
	}

	// the build notice carries the same title grammar, without the dash
	rec := httptest.NewRecorder()
	server.ServeUINotBuilt(&server.Server{}, rec)
	if n := rec.Body.String(); !strings.Contains(n, "<title>Web UI not built · Testorama</title>") {
		t.Errorf("the build notice's title: %.300s", n)
	}
}

// TestUIShell404Page (fix-followup-misc task 1): the shell plane's
// unknown-path 404 is an HTML page whose JSON payload rides a WRAPPING
// pre. The raw-JSON body shipped no viewport meta, so phones laid it out
// at the legacy 980px width and the single-line payload scrolled sideways
// (the sweep's not-found-route cell: scrollWidth 980 at viewport 390).
// Runs in BOTH modes — built and not-built render the same page.
func TestUIShell404Page(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	resp, body := e.get(t, "/zz-not-a-route")
	defer resp.Body.Close()
	if resp.StatusCode != 404 {
		t.Fatalf("unknown shell path: want 404, got %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Fatalf("404 content-type %q, want text/html (the browser-facing plane)", ct)
	}
	// The sideways-scroll root cause, both halves: a viewport meta (a bare
	// JSON body has none → the 980px legacy layout) and a wrapping pre.
	if !strings.Contains(body, `name="viewport"`) {
		t.Error("404 page lacks the viewport meta — phones fall back to the 980px legacy layout")
	}
	if !strings.Contains(body, "white-space:pre-wrap") || !strings.Contains(body, "overflow-wrap:anywhere") {
		t.Error("404 payload pre does not wrap (need white-space:pre-wrap + overflow-wrap:anywhere)")
	}
	// The payload text survives for machine readers (the orgs-URL seam
	// tests grep this body for "no such path").
	if !strings.Contains(body, `"error":"not-found"`) || !strings.Contains(body, "no such path") {
		t.Errorf("404 page lost the JSON payload text: %.200s", body)
	}
	// Header contract: the notice page's security story + writeJSON's
	// error-freshness law.
	if csp := resp.Header.Get("Content-Security-Policy"); !strings.Contains(csp, "default-src 'self'") {
		t.Errorf("404 CSP %q — an HTML plane carries the shell's CSP story", csp)
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Error("404 lacks nosniff")
	}
	if cc := resp.Header.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("404 cache-control %q, want no-store (errors never carry freshness)", cc)
	}
	// The reflected path is escaped — the page echoes the request path.
	xr, xbody := e.get(t, "/zz-%3Cscript%3Ealert(1)%3C%2Fscript%3E")
	defer xr.Body.Close()
	if xr.StatusCode != 404 || strings.Contains(xbody, "<script>") {
		t.Errorf("reflected path not escaped: status %d, body %.200s", xr.StatusCode, xbody)
	}
	if !strings.Contains(xbody, "&lt;script&gt;") {
		t.Error("404 page should carry the html-escaped request path")
	}
}
