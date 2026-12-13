package netguard

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// --- helpers ---------------------------------------------------------------

// scriptResolver answers lookups from a scripted sequence; the last answer
// repeats. It models an attacker-controlled DNS server: the adversarial
// rebinding tests script public-then-private sequences.
type scriptResolver struct {
	answers [][]net.IP
	calls   atomic.Int32
}

func (s *scriptResolver) LookupNetIP(_ context.Context, _ string) ([]net.IP, error) {
	i := int(s.calls.Add(1)) - 1
	if len(s.answers) == 0 {
		return nil, errors.New("scripted: no answers")
	}
	if i >= len(s.answers) {
		i = len(s.answers) - 1
	}
	out := make([]net.IP, len(s.answers[i]))
	copy(out, s.answers[i])
	return out, nil
}

// getClosing does the client's GET and closes whatever body came back
// (the fake transports answer http.NoBody; a refusal answers none): the
// error is the test's subject, the body is never read.
func getClosing(c *http.Client, url string) error {
	resp, err := c.Get(url)
	if resp != nil {
		_ = resp.Body.Close()
	}
	return err
}

func kindIs(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("want refusal kind %q, got nil error", want)
	}
	var re *RefusedError
	if !errors.As(err, &re) {
		t.Fatalf("want *RefusedError, got %T: %v", err, err)
	}
	if re.Kind != want {
		t.Fatalf("refusal kind = %q, want %q (%v)", re.Kind, want, err)
	}
}

// connCountServer wraps httptest with a counting listener.
type countListener struct {
	net.Listener
	hits *atomic.Int64
}

func (l *countListener) Accept() (net.Conn, error) {
	c, err := l.Listener.Accept()
	if err == nil {
		l.hits.Add(1)
	}
	return c, err
}

func newCountingServer(t *testing.T, handler http.Handler) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	hits := &atomic.Int64{}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := &httptest.Server{
		Listener: &countListener{Listener: l, hits: hits},
		Config:   &http.Server{Handler: handler, ReadHeaderTimeout: 10 * time.Second}, // a test server is a server: the header timeout is set (G112, fix-lint-gosec, R-LG-8)
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv, hits
}

// --- deny set --------------------------------------------------------------

func TestCheckIPDenySet(t *testing.T) {
	g := New(Options{})
	denied := []string{
		// loopback
		"127.0.0.1", "127.1.2.3", "::1",
		// RFC1918
		"10.0.0.5", "172.16.0.1", "172.31.255.255", "192.168.1.1",
		// link-local / metadata
		"169.254.169.254", "fe80::1", "fe80::ffff:ffff:ffff:ffff",
		// ULA
		"fc00::1", "fd12:3456:789a::1",
		// IPv4-mapped IPv6 (bypass attempt: private v4 behind v6 syntax)
		"::ffff:127.0.0.1", "::ffff:10.0.0.5", "::ffff:192.168.0.1",
		// 6to4 carrying RFC1918 payload
		"2002:0a00:0005::", "2002:ac10:0001::",
		// Teredo (2001::/32): raw loopback, RFC 4380 XOR loopback (80ff:fffe),
		// XOR link-local metadata (5601:5601), and private Teredo server IPv4
		// (2001:0000:7f00:0001:...) — whole 2001::/32 range refused (fix-codeql-first-sweep M5).
		"2001:0000:4136:e378:8000:63bf:7f00:0001",
		"2001:0000:4136:e378:8000:63bf:80ff:fffe",
		"2001:0000:4136:e378:8000:63bf:5601:5601",
		"2001:0000:7f00:0001:8000:63bf:a247:27dd",
		// NAT64 carrying private payload
		"64:ff9b::7f00:1", "64:ff9b::0a00:5",
		// CGNAT, unspecified, reserved, multicast, broadcast
		"100.64.0.1", "0.0.0.0", "::", "240.0.0.1", "224.0.0.1", "ff02::1", "255.255.255.255",
	}
	for _, s := range denied {
		if err := g.CheckIP(net.ParseIP(s)); err == nil {
			t.Errorf("CheckIP(%s) = nil, want refusal", s)
		} else {
			kindIs(t, err, KindPrivateIP)
		}
	}
	allowed := []string{
		"93.184.216.34", "8.8.8.8", "1.1.1.1",
		"2606:2800:220:1:248:1893:25c8:1946", "2001:4860:4860::8888",
		// 6to4 with PUBLIC payload is fine
		"2002:5db8:cafe::",
	}
	for _, s := range allowed {
		if err := g.CheckIP(net.ParseIP(s)); err != nil {
			t.Errorf("CheckIP(%s) = %v, want allowed", s, err)
		}
	}
	// Fail closed on garbage.
	if err := g.CheckIP(nil); err == nil {
		t.Error("CheckIP(nil) = nil, want refusal")
	}
	// Opt-in flips the whole set.
	allow := New(Options{AllowPrivate: true})
	for _, s := range denied {
		if err := allow.CheckIP(net.ParseIP(s)); err != nil {
			t.Errorf("AllowPrivate: CheckIP(%s) = %v, want allowed", s, err)
		}
	}
}

// --- literal-IP fetches: refused before any connection ---------------------

func TestLiteralPrivateURLRefusedNoConnection(t *testing.T) {
	srv, hits := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	g := New(Options{})
	client := g.Client(5 * time.Second)
	for _, u := range []string{srv.URL + "/x", "http://[::1]/x", "http://169.254.169.254/latest/meta-data/"} {
		resp, err := client.Get(u)
		if err == nil {
			_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
			t.Fatalf("GET %s: want refusal, got %d", u, resp.StatusCode)
		}
		if !Refused(err) {
			t.Fatalf("GET %s: want RefusedError, got %v", u, err)
		}
	}
	if n := hits.Load(); n != 0 {
		t.Fatalf("server accepted %d connections, want 0 (refused before connect)", n)
	}
}

// IPv6-mapped literal bypass attempt against the real dial path.
func TestIPv6MappedLiteralDialRefused(t *testing.T) {
	srv, hits := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("gotcha"))
	}))
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	g := New(Options{})
	// ::ffff:127.0.0.1:<port> — v6 syntax, private v4 payload.
	u := "http://[::ffff:127.0.0.1]:" + port + "/x"
	resp, err := g.Client(5 * time.Second).Get(u)
	if err == nil {
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
		t.Fatal("mapped-literal GET: want refusal")
	}
	kindIs(t, err, KindPrivateIP)
	if n := hits.Load(); n != 0 {
		t.Fatalf("server accepted %d connections, want 0", n)
	}
}

// --- DNS-to-private and mixed answers --------------------------------------

func TestCheckHostDNSToPrivate(t *testing.T) {
	g := New(Options{Resolver: &scriptResolver{answers: [][]net.IP{
		{net.ParseIP("10.0.0.5")},
	}}})
	err := g.CheckHost(context.Background(), "ci.example.com:8080")
	kindIs(t, err, KindPrivateIP)

	// Mixed public+private answer (round-robin rebinding primitive): refused.
	mixed := New(Options{Resolver: &scriptResolver{answers: [][]net.IP{
		{net.ParseIP("93.184.216.34"), net.ParseIP("127.0.0.1")},
	}}})
	kindIs(t, mixed.CheckHost(context.Background(), "ci.example.com"), KindPrivateIP)

	// Public-only answer passes validation.
	pub := New(Options{Resolver: &scriptResolver{answers: [][]net.IP{
		{net.ParseIP("93.184.216.34")},
	}}})
	if err := pub.CheckHost(context.Background(), "ci.example.com"); err != nil {
		t.Fatalf("public host refused: %v", err)
	}

	// Unresolvable → its own refusal kind.
	dead := New(Options{Resolver: &scriptResolver{answers: nil}})
	kindIs(t, dead.CheckHost(context.Background(), "gone.example.com"), KindUnresolvable)
}

// DNS-to-private through the real dial path: hostname resolves to
// loopback where a REAL server listens — must be refused, 0 accepts.
func TestDNSToPrivateFetchRefused(t *testing.T) {
	srv, hits := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("secret"))
	}))
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	g := New(Options{Resolver: &scriptResolver{answers: [][]net.IP{
		{net.ParseIP("127.0.0.1")},
	}}})
	// http.Transport retries idempotent GETs on dial error — the script
	// repeats its (private) last answer, so every attempt is refused.
	resp, err := g.Client(5 * time.Second).Get("http://ci.example.com:" + port + "/report")
	if err == nil {
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
		t.Fatal("DNS-to-private GET: want refusal")
	}
	kindIs(t, err, KindPrivateIP)
	if n := hits.Load(); n != 0 {
		t.Fatalf("server accepted %d connections, want 0", n)
	}
}

// --- rebinding -------------------------------------------------------------

// The classic rebinding sequence: validation lookup answers PUBLIC (passes
// CheckHost), the connect-time lookup answers PRIVATE (where a real server
// listens). DialContext re-checks at connect time and must refuse — the
// guard's defense is the dial-time re-resolution, not the up-front check.
func TestDNSRebindingRefusedAtConnect(t *testing.T) {
	srv, hits := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("cloud-metadata"))
	}))
	_, port, _ := net.SplitHostPort(srv.Listener.Addr().String())
	res := &scriptResolver{answers: [][]net.IP{
		{net.ParseIP("93.184.216.34")}, // lookup 1: validation — public
		{net.ParseIP("127.0.0.1")},     // lookup 2+: connect — private
	}}
	g := New(Options{Resolver: res})

	// Step 1: up-front validation sees the public answer and passes.
	if err := g.CheckHost(context.Background(), "rebind.example.com:"+port); err != nil {
		t.Fatalf("validation lookup should pass (public answer): %v", err)
	}
	// Step 2: the fetch re-resolves at connect time → private → refused.
	resp, err := g.Client(5 * time.Second).Get("http://rebind.example.com:" + port + "/report")
	if err == nil {
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
		t.Fatal("rebinding GET: want refusal")
	}
	kindIs(t, err, KindPrivateIP)
	if n := hits.Load(); n != 0 {
		t.Fatalf("real private server accepted %d connections, want 0", n)
	}
	if c := res.calls.Load(); c < 2 {
		t.Fatalf("expected ≥2 lookups (validation + connect), got %d", c)
	}
}

// Reverse order: validation already sees private → refused before fetch.
func TestDNSRebindingRefusedAtValidation(t *testing.T) {
	res := &scriptResolver{answers: [][]net.IP{
		{net.ParseIP("10.0.0.5")},      // validation — private
		{net.ParseIP("93.184.216.34")}, // connect — public
	}}
	g := New(Options{Resolver: res})
	kindIs(t, g.CheckHost(context.Background(), "rebind2.example.com"), KindPrivateIP)
	if c := res.calls.Load(); c != 1 {
		t.Fatalf("validation should stop at first lookup, got %d", c)
	}
}

// --- redirects -------------------------------------------------------------

// The redirect policy tests use an in-memory RoundTripper (no sockets —
// the policy runs before any dial); socket-level redirect tests live below.

type rtRedirect struct {
	location string
	calls    int
}

func (rt *rtRedirect) RoundTrip(*http.Request) (*http.Response, error) {
	rt.calls++
	return &http.Response{
		StatusCode: http.StatusFound,
		Header:     http.Header{"Location": []string{rt.location}},
		Body:       http.NoBody,
		Request:    &http.Request{URL: parseURL("http://origin.example/a")},
	}, nil
}

func parseURL(s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	return u
}

// newReq builds a GET request for a URL string (CheckRedirect input).
func newReq(s string) *http.Request {
	req, err := http.NewRequest(http.MethodGet, s, nil)
	if err != nil {
		panic(err)
	}
	return req
}

func TestRedirectPolicy(t *testing.T) {
	g := New(Options{})

	// Default ports normalize per scheme (review fix 6): host:80 == host
	// for http, host:443 == host for https — a redirect that merely makes
	// the default port explicit is still same-host and must be followed.
	for _, tc := range []struct{ from, to string }{
		{"http://origin.example/a", "http://origin.example:80/b"},
		{"http://origin.example:80/a", "http://origin.example/b"},
		{"http://origin.example:80/a", "http://origin.example:80/b"},
		{"https://origin.example/a", "https://origin.example:443/b"},
		{"https://origin.example:443/a", "https://origin.example/b"},
	} {
		if err := g.CheckRedirect(newReq(tc.to), []*http.Request{newReq(tc.from)}); err != nil {
			t.Errorf("default-port redirect %s → %s must be same-host, got %v", tc.from, tc.to, err)
		}
	}
	// The WRONG scheme's default port is a real port hop: refused.
	for _, tc := range []struct{ from, to string }{
		{"https://origin.example/a", "https://origin.example:80/b"}, // 80 is NOT https-default
		{"http://origin.example/a", "http://origin.example:443/b"},  // 443 is NOT http-default
		{"http://origin.example/a", "http://origin.example:8080/b"},
		{"http://origin.example:80/a", "http://other.example/b"},
		{"http://origin.example/a", "http://origin.example:8080/b"},
	} {
		if err := g.CheckRedirect(newReq(tc.to), []*http.Request{newReq(tc.from)}); err == nil {
			t.Errorf("port/host-hopping redirect %s → %s must be refused", tc.from, tc.to)
		} else if !Refused(err) || !strings.Contains(err.Error(), "different host") {
			t.Errorf("port-hop %s → %s must be KindCrossHost, got %v", tc.from, tc.to, err)
		}
	}

	// same-host path redirect: followed (redirect hop + 200).
	fake := &rtOK{}
	c := &http.Client{
		Transport:     &chainRT{inner: fake},
		CheckRedirect: g.CheckRedirect,
	}
	resp, err := c.Get("http://origin.example/a")
	if err != nil {
		t.Fatalf("same-host redirect should be followed: %v", err)
	}
	_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	if fake.calls != 2 {
		t.Fatalf("expected 2 trips (redirect + target), got %d", fake.calls)
	}

	// Cross-host: refused before the second request.
	err = getClosing(&http.Client{
		Transport:     &rtRedirect{location: "http://evil.example/b"},
		CheckRedirect: g.CheckRedirect,
	}, "http://origin.example/a")
	kindIs(t, err, KindCrossHost)

	// Redirect to a private literal (the SSRF payload): cross-host refusal.
	err = getClosing(&http.Client{
		Transport:     &rtRedirect{location: "http://169.254.169.254/latest/meta-data/"},
		CheckRedirect: g.CheckRedirect,
	}, "http://origin.example/a")
	kindIs(t, err, KindCrossHost)

	// https → http downgrade on the SAME host: refused.
	err = getClosing(&http.Client{
		Transport:     &rtRedirect{location: "http://origin.example/b"},
		CheckRedirect: g.CheckRedirect,
	}, "https://origin.example/a")
	kindIs(t, err, KindSchemeDowngrade)
}

// rtOK answers every request 200; used to count hops.
type rtOK struct{ calls int }

func (rt *rtOK) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.calls++
	return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: r}, nil
}

// chainRT redirects once (same host, other path) then answers 200.
type chainRT struct{ inner *rtOK }

func (c *chainRT) RoundTrip(r *http.Request) (*http.Response, error) {
	if c.inner.calls == 0 {
		resp := &http.Response{
			StatusCode: http.StatusFound,
			Header:     http.Header{"Location": []string{r.URL.Path + "b"}},
			Body:       http.NoBody,
			Request:    r,
		}
		// count this hop too so the total is visible
		c.inner.calls++
		return resp, nil
	}
	return c.inner.RoundTrip(r)
}

// Redirect chain longer than the cap: refused.
func TestRedirectChainCap(t *testing.T) {
	g := New(Options{MaxRedirects: 2})
	hops := &countingRT{}
	err := getClosing(&http.Client{Transport: hops, CheckRedirect: g.CheckRedirect}, "http://origin.example/a")
	kindIs(t, err, KindTooManyRedirects)
}

// countingRT answers an endless same-host redirect chain.
type countingRT struct{ n int }

func (rt *countingRT) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.n++
	return &http.Response{
		StatusCode: http.StatusFound,
		Header:     http.Header{"Location": []string{r.URL.Path + "x"}},
		Body:       http.NoBody,
		Request:    r,
	}, nil
}

// Real-socket redirect tests: origin on loopback (AllowPrivate lifts the
// IP deny set so the origin is reachable; the redirect POLICY still applies).
func TestRedirectsRealSockets(t *testing.T) {
	target, tHits := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("target"))
	}))
	origin, oHits := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/data", http.StatusFound)
	}))
	g := New(Options{AllowPrivate: true})
	client := g.Client(5 * time.Second)

	// Cross-host redirect: refused; the target server sees NO connection.
	resp, err := client.Get(origin.URL + "/x")
	if err == nil {
		_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
		t.Fatal("cross-host redirect: want refusal")
	}
	kindIs(t, err, KindCrossHost)
	if n := tHits.Load(); n != 0 {
		t.Fatalf("redirect target accepted %d connections, want 0", n)
	}
	if n := oHits.Load(); n == 0 {
		t.Fatal("origin should have served the first hop")
	}

	// Same-host redirect: followed to the end (count REQUESTS — keep-alive
	// reuses one connection, so accept-counting would undercount).
	var reqs atomic.Int64
	var same *httptest.Server
	same, _ = newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs.Add(1)
		if r.URL.Path == "/a" {
			http.Redirect(w, r, same.URL+"/b", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte("done"))
	}))
	resp, err = client.Get(same.URL + "/a")
	if err != nil {
		t.Fatalf("same-host redirect should be followed: %v", err)
	}
	_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
	if n := reqs.Load(); n < 2 {
		t.Fatalf("same-host redirect should reach the target hop, got %d requests", n)
	}
}

// --- AllowPrivate opt-in ---------------------------------------------------

func TestAllowPrivateFetchSucceeds(t *testing.T) {
	srv, _ := newCountingServer(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("internal-report"))
	}))
	g := New(Options{AllowPrivate: true, Resolver: &scriptResolver{answers: [][]net.IP{
		{net.ParseIP("127.0.0.1")},
	}}})
	resp, err := g.Client(5 * time.Second).Get(srv.URL + "/x")
	if err != nil {
		t.Fatalf("AllowPrivate fetch: %v", err)
	}
	_ = resp.Body.Close() // a read-side close of a test response: the body has no reader once the status is read; the close only releases the connection (fix-lint-gosec, R-LG-2)
}

// --- proxy env must not leak through --------------------------------------

func TestTransportIgnoresProxyEnv(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://127.0.0.1:1")
	t.Setenv("http_proxy", "http://127.0.0.1:1")
	tr := New(Options{}).Transport()
	if tr.Proxy != nil {
		t.Fatal("guarded transport must not honor proxy env (proxy bypasses per-address checks)")
	}
}
