// it_security_headers_test.go — the security response-header battery
// (openspec add-security-gates, web-hardening spec "Security response
// headers on every UI and API response" — tasks 6.4/8.7): one test per
// header, on representative UI, API, report and attachment-plane
// responses, PLUS the adversarial shapes — the middleware must never
// assemble a CSP (per-route ownership, design D11), header-splitting
// input must stay inert, and a handler's deliberate Cache-Control must
// beat the API-plane no-store default (precedence pin).
//
// Byte-exact CSP drift is pinned elsewhere (web/tests/security/
// security.e2e.ts reads the SHIPPED policies; TestReportStyleSPAShellCSP
// pins the shell/not-built pair) — this file pins PRESENCE and the
// middleware's division of labor, not the exact policy bytes.
package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// headerPlaneCase is one representative response: a plane name, how to
// fire it, and the headers the spec requires on it.
type headerPlaneCase struct {
	plane string
	fire  func(e *sweepEnv) *http.Response
}

// headerEnv boots the sweep env and exposes a raw GET that returns the
// response with headers intact.
func headerEnv(t *testing.T) *sweepEnv {
	t.Helper()
	return bootSweepEnv(t, nil)
}

// getRaw issues a GET and returns the raw response (headers intact); the
// body is left open for the caller to read and closed at the test's
// cleanup. The directive tells bodyclose the helper is the one that
// closes (it skips a function that returns *http.Response and would
// otherwise hold every caller to it).
//
//bodyclose:handled
func (e *sweepEnv) getRaw(path, token string, hdr map[string]string) *http.Response {
	e.t.Helper()
	req, err := http.NewRequestWithContext(e.t.Context(), http.MethodGet, e.ts.URL+path, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	e.t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

// TestSecurityHeadersPerPlane — one subtest per header × plane: the
// spec's "a test SHALL assert each header on a representative UI, API,
// report and attachment response".
func TestSecurityHeadersPerPlane(t *testing.T) {
	t.Parallel()
	e := headerEnv(t)
	admin := "Bearer " + sweepAdminToken

	cases := []headerPlaneCase{
		{
			plane: "UI shell document",
			fire:  func(e *sweepEnv) *http.Response { return e.getRaw("/", "", nil) },
		},
		{
			plane: "API JSON authenticated",
			fire: func(e *sweepEnv) *http.Response {
				return e.getRaw("/api/v1/projects", admin, nil)
			},
		},
		{
			plane: "API 404 JSON",
			fire: func(e *sweepEnv) *http.Response {
				return e.getRaw("/api/v1/definitely-not-a-route", admin, nil)
			},
		},
		{
			plane: "API 401 unauthenticated",
			fire:  func(e *sweepEnv) *http.Response { return e.getRaw("/api/v1/projects", "", nil) },
		},
		{
			plane: "report viewer unknown run",
			fire: func(e *sweepEnv) *http.Response {
				return e.getRaw("/testruns/run_ghost/report/", "", nil)
			},
		},
		{
			plane: "attachment plane unauthenticated",
			fire:  func(e *sweepEnv) *http.Response { return e.getRaw("/files/ghost-ref", "", nil) },
		},
	}

	// One subtest per (plane, header) so a regression names the exact
	// missing directive — the spec's "Header regression" scenario.
	for _, tc := range cases {
		resp := tc.fire(e)
		status := resp.StatusCode
		for header, want := range map[string]string{
			"X-Content-Type-Options":     "nosniff",
			"Referrer-Policy":            "strict-origin-when-cross-origin",
			"Cross-Origin-Opener-Policy": "same-origin",
		} {
			t.Run(tc.plane+" / "+header, func(t *testing.T) {
				if got := resp.Header.Get(header); got != want {
					t.Errorf("%s: %s = %q, want %q (status %d)", tc.plane, header, got, want, status)
				}
			})
		}
		// The API plane carries the no-store default; the other planes
		// own their caching policy (the shell revalidates, the viewer
		// routes set their own).
		if strings.HasPrefix(tc.plane, "API") {
			t.Run(tc.plane+" / Cache-Control: no-store", func(t *testing.T) {
				if got := resp.Header.Get("Cache-Control"); got != "no-store" {
					t.Errorf("%s: Cache-Control = %q, want no-store (status %d)", tc.plane, got, status)
				}
			})
		}
	}
}

// TestSecurityHeadersCSPStaysPerRoute — the middleware must NEVER set a
// Content-Security-Policy: JSON planes carry none at all, and document
// planes carry exactly the per-route policy (presence pinned here,
// bytes pinned by the browser suite).
func TestSecurityHeadersCSPStaysPerPlane(t *testing.T) {
	t.Parallel()
	e := headerEnv(t)

	t.Run("API JSON carries no CSP", func(t *testing.T) {
		resp := e.getRaw("/api/v1/projects", "Bearer "+sweepAdminToken, nil)
		if csp := resp.Header.Get("Content-Security-Policy"); csp != "" {
			t.Errorf("API JSON carries a CSP %q — the header middleware must not set one (per-route ownership, design D11)", csp)
		}
	})

	t.Run("UI shell carries the per-route CSP", func(t *testing.T) {
		resp := e.getRaw("/", "", nil)
		csp := resp.Header.Get("Content-Security-Policy")
		if csp == "" {
			t.Fatal("UI shell has no CSP")
		}
		// The shell document's contract: scripts self-only, no framing
		// beyond ourselves, no base hijack, no form exfiltration.
		for _, directive := range []string{"script-src 'self'", "frame-ancestors", "base-uri", "form-action"} {
			if !strings.Contains(csp, directive) {
				t.Errorf("UI CSP missing %q: %s", directive, csp)
			}
		}
	})
}

// TestSecurityHeadersHSTS — HSTS rides only direct-TLS responses (the
// built-in listener); a plain listener never claims it (a proxy in
// front owns the header there, and a plain :80 answer with HSTS would
// poison the first visit).
func TestSecurityHeadersHSTS(t *testing.T) {
	t.Parallel()
	e := headerEnv(t)

	t.Run("plain listener: no HSTS", func(t *testing.T) {
		resp := e.getRaw("/api/v1/projects", "Bearer "+sweepAdminToken, nil)
		if h := resp.Header.Get("Strict-Transport-Security"); h != "" {
			t.Errorf("plain-HTTP response carries HSTS %q", h)
		}
	})

	t.Run("TLS listener: HSTS present", func(t *testing.T) {
		// The same handler tree behind a TLS listener: r.TLS is set, so
		// the baseline must claim HSTS.
		tls := httptest.NewTLSServer(e.ts.Config.Handler)
		defer tls.Close()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, tls.URL+"/api/v1/projects", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+sweepAdminToken)
		resp, err := tls.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = resp.Body.Close() }()
		h := resp.Header.Get("Strict-Transport-Security")
		if h != "max-age=31536000" {
			t.Errorf("TLS response HSTS = %q, want max-age=31536000", h)
		}
	})
}

// TestSecurityHeadersCacheControlPrecedence — the middleware's no-store
// is a DEFAULT, not an override: a handler that sets its own
// Cache-Control (the content-addressed attachment classes) must win.
// Pinned at the middleware seam so it holds for every such route.
func TestSecurityHeadersCacheControlPrecedence(t *testing.T) {
	t.Parallel()
	t.Run("deliberate handler value wins on /api/", func(t *testing.T) {
		srv := &Server{}
		var saw string
		wrapped := srv.securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "private, immutable, max-age=31536000")
			saw = r.URL.Path
			w.WriteHeader(http.StatusOK)
		}))
		rec := httptest.NewRecorder()
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/x", nil)
		wrapped.ServeHTTP(rec, req)
		if got := rec.Header().Get("Cache-Control"); got != "private, immutable, max-age=31536000" {
			t.Errorf("handler Cache-Control overridden by middleware: %q", got)
		}
		if saw != "/api/v1/x" {
			t.Fatalf("handler never ran (%q)", saw)
		}
	})

	t.Run("default applies when the handler is silent", func(t *testing.T) {
		srv := &Server{}
		wrapped := srv.securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		for path, want := range map[string]string{
			"/api/v1/projects":     "no-store",
			"/api":                 "no-store",
			"/files/some-ref":      "",
			"/testruns/r1/report/": "",
			"/":                    "",
		} {
			rec := httptest.NewRecorder()
			wrapped.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
			if got := rec.Header().Get("Cache-Control"); got != want {
				t.Errorf("%s: Cache-Control = %q, want %q", path, got, want)
			}
		}
	})

	t.Run("the org path seam still classifies as API", func(t *testing.T) {
		// add-orgs-tenancy slice 4 coordination: with the path grammar
		// on, the raw path is {prefix}/{label}/api/… — the no-store
		// default must see through the seam the inner middleware strips.
		srv := &Server{orgRoutes: newOrgRouting("", "/o")}
		wrapped := srv.securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
		for path, want := range map[string]string{
			"/o/acme/api/v1/projects":    "no-store",
			"/o/acme/testruns/r1/report": "",
		} {
			rec := httptest.NewRecorder()
			wrapped.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
			if got := rec.Header().Get("Cache-Control"); got != want {
				t.Errorf("%s: Cache-Control = %q, want %q", path, got, want)
			}
		}
	})
}

// TestSecurityHeadersHeaderInjection — header-splitting attempts
// (CRLF in the path, raw and %-encoded) must stay inert: no injected
// header name may appear in the answer, and the response must be a
// clean 3xx/4xx, never a 500 or a split raw response.
func TestSecurityHeadersHeaderInjection(t *testing.T) {
	t.Parallel()
	e := headerEnv(t)
	paths := []string{
		"/api/v1/projects/a%0d%0aX-Injected:%201",
		"/api/v1/projects/a%0d%0aX-Injected:%20header-injection",
		"/%0d%0aX-Injected:%201",
		"/api/v1/projects/%0ASet-Cookie:%20pwn=1",
	}
	for _, p := range paths {
		resp := e.getRaw(p, "Bearer "+sweepAdminToken, nil)
		for k := range resp.Header {
			if strings.EqualFold(k, "X-Injected") || strings.EqualFold(k, "Set-Cookie") {
				t.Errorf("%s: injected header %q present in response", p, k)
			}
		}
		if resp.StatusCode >= 500 {
			t.Errorf("%s: status %d — header-splitting probes must not 500", p, resp.StatusCode)
		}
	}
}
