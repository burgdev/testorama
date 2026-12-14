package server

// it_redirect_scheme_test.go — the org-URL 301 scheme seam's trust gate
// (add-audit-fixes-4 finding 10, adjudicated): X-Forwarded-Proto is
// honored ONLY when the direct peer is a trusted proxy (the same
// TRUSTED_PROXIES law that gates X-Forwarded-For), the LEFTMOST single
// value is parsed, and a comma chain / malformed / missing value falls
// back to TLS state. A spoofed header from any other peer used to pick
// the 301 target scheme from outside the deployment's proxy contract.

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/burgdev/testorama/internal/auth"
)

func TestRedirectSchemeTrustedProxyGate(t *testing.T) {
	t.Parallel()
	trust := func(cidrs ...string) *auth.ProxyTrust {
		pt, err := auth.NewProxyTrust(cidrs)
		if err != nil {
			t.Fatal(err)
		}
		return pt
	}
	req := func(remoteAddr, xfp string, overTLS bool) *http.Request {
		r := httptest.NewRequest(http.MethodGet, "http://aaa.testorama.io/api/v1/health", nil)
		r.RemoteAddr = remoteAddr
		if xfp != "" {
			r.Header.Set("X-Forwarded-Proto", xfp)
		}
		if overTLS {
			r.TLS = &tls.ConnectionState{}
		}
		return r
	}

	// UNTRUSTED peer: the header is IGNORED however well-formed — the
	// spoof probe (http server, r.TLS nil → plain http; a spoofed
	// "https" used to flip the 301 target).
	s := &Server{trust: trust("10.0.0.0/8")}
	if got := s.redirectScheme(req("192.0.2.9:4444", "https", false)); got != "http" {
		t.Errorf("untrusted peer spoofed https → %q, want http (the header must never be honored)", got)
	}
	if got := s.redirectScheme(req("192.0.2.9:4444", "http", false)); got != "http" {
		t.Errorf("untrusted peer header → %q, want http (TLS fallback)", got)
	}
	// Same peer on TLS: TLS state decides, header still ignored.
	if got := s.redirectScheme(req("192.0.2.9:4444", "http", true)); got != "https" {
		t.Errorf("untrusted peer on TLS with spoofed http → %q, want https", got)
	}

	// TRUSTED proxy: the single leftmost value is the proxy contract.
	strusted := &Server{trust: trust("127.0.0.0/8", "10.0.0.0/8")}
	if got := strusted.redirectScheme(req("127.0.0.1:9911", "https", false)); got != "https" {
		t.Errorf("trusted proxy https → %q, want https (the one-hop contract)", got)
	}
	if got := strusted.redirectScheme(req("127.0.0.1:9911", "http", true)); got != "http" {
		t.Errorf("trusted proxy http (over TLS-facing listener) → %q, want http", got)
	}
	// MULTI-VALUE: a comma chain cannot be attributed to this instance's
	// hop — fall back to TLS state like a missing value.
	if got := strusted.redirectScheme(req("127.0.0.1:9911", "https, http", false)); got != "http" {
		t.Errorf("trusted proxy comma chain → %q, want http (TLS fallback)", got)
	}
	if got := strusted.redirectScheme(req("127.0.0.1:9911", "https, http", true)); got != "https" {
		t.Errorf("trusted proxy comma chain on TLS → %q, want https (TLS fallback)", got)
	}
	// Malformed / missing: TLS fallback.
	if got := strusted.redirectScheme(req("127.0.0.1:9911", "gopher", false)); got != "http" {
		t.Errorf("trusted proxy malformed proto → %q, want http", got)
	}
	if got := strusted.redirectScheme(req("127.0.0.1:9911", "", true)); got != "https" {
		t.Errorf("trusted proxy missing proto → %q, want https", got)
	}

	// NO trust configured: the header is never honored (the knob's
	// default — add-tls: "nil = the header is never honored").
	bare := &Server{}
	if got := bare.redirectScheme(req("127.0.0.1:9911", "https", false)); got != "http" {
		t.Errorf("no-trust server → %q, want http (nil trust never honors the header)", got)
	}
}
