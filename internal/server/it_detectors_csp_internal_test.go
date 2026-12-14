package server

// it_detectors_csp_internal_test.go — the authoring GUI's CSP ruling
// (openspec add-js-detector-runtime, the spec's scenario "Code renders
// as text, never as script": "the CSP header unchanged"). The detector
// editor is CodeMirror 6 precisely because the shell's CSP rules out
// Monaco's eval; the existing header pin
// (TestSecurityHeadersCSPStaysPerPlane) asserts the shell CARRIES
// `script-src 'self'` but would stay green if someone widened script-src
// with 'unsafe-eval' beside it. This pin fails on that widening:
// script-src stays EXACTLY 'self' on a default deployment (routes_ui.go's
// uiBaseCSP; an analytics provider's origin is the one sanctioned
// widening, routes_analytics.go) and NOTHING that lets inline or
// evaluated script run; the style-src 'unsafe-inline' CodeMirror's
// runtime styles lean on stays. (Internal package: the header harness,
// headerEnv, lives here.)

import (
	"net/http"
	"strings"
	"testing"
)

func TestJSDetectorAuthoringShellCSPForbidsEval(t *testing.T) {
	t.Parallel()
	e := headerEnv(t)
	resp := e.getRaw("/", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("the shell: %d", resp.StatusCode)
	}
	csp := resp.Header.Get("Content-Security-Policy")
	if csp == "" {
		t.Fatal("the UI shell carries no CSP")
	}
	directive := func(name string) string {
		for _, part := range strings.Split(csp, ";") {
			part = strings.TrimSpace(part)
			if part == name || strings.HasPrefix(part, name+" ") {
				return strings.TrimSpace(strings.TrimPrefix(part, name))
			}
		}
		return ""
	}
	scripts := directive("script-src")
	if scripts != "'self'" {
		t.Errorf("script-src must be exactly 'self' on a default deployment (routes_ui.go uiBaseCSP) — the CSP the editor was chosen for (CodeMirror, no eval): %q", scripts)
	}
	for _, forbidden := range []string{"'unsafe-eval'", "'unsafe-inline'", "'strict-dynamic'", "*", "http"} {
		if strings.Contains(scripts, forbidden) {
			t.Errorf("script-src carries %s — the CSP the editor was chosen for (CodeMirror, no eval) changed: %q", forbidden, scripts)
		}
	}
	if styles := directive("style-src"); !strings.Contains(styles, "'unsafe-inline'") {
		t.Errorf("style-src must keep 'unsafe-inline' (CodeMirror injects its styles at runtime): %q", styles)
	}
}
