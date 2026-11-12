// UI shell integration tests (openspec: add-ui-shell): the SPA served by
// the real server mux. The shell/assets assertions run only when the
// binary-under-test was built with the web bundle (web/dist present at
// compile time, see web/web.go): CI without node gets the not-built notice
// assertions instead — documented graceful skip, never a false green.
package server_test

import (
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"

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
		if !strings.Contains(body, "just web-build") {
			t.Error("not-built shell lacks build guidance")
		}
		if !strings.Contains(body, "/api/v1") {
			t.Error("not-built shell should point at the API")
		}
		t.Skip("web/dist not built into this binary — asset/fallback assertions skipped (run `just web-build`)")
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

// get is a plain GET returning the response and full body (closed).
func (e *env) get(t *testing.T, path string) (*http.Response, string) {
	t.Helper()
	resp, err := e.client.Get(e.ts.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	raw, _ := io.ReadAll(resp.Body)
	return resp, string(raw)
}

// TestUIStorageDeepLink (catch-up review #2 red 1): /storage is a client
// route — a reload or pasted URL must serve the shell, not the JSON 404.
func TestUIStorageDeepLink(t *testing.T) {
	t.Parallel()
	if !web.Built() {
		t.Skip("web/dist not built")
	}
	e := newEnv(t, nil)
	resp, body := e.get(t, "/storage")
	if resp.StatusCode != 200 || !strings.Contains(body, `id="app"`) {
		t.Errorf("GET /storage: status %d, shell=%v — the isShellPath allowlist must cover every client route", resp.StatusCode, strings.Contains(body, `id="app"`))
	}
}
