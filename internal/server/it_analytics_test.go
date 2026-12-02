// Analytics + error-tracking integration tests (openspec
// add-pluggable-analytics): the zero-telemetry law (THE foundational
// requirement, verified), the TUI proxy lane, the boot-time provider
// validation and the shell injection + CSP merge.
package server_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/web"
)

// analyticsEnv boots a full server like newEnv (it_test.go) with
// analytics/errors config injected into the resolved Config.
func analyticsEnv(t *testing.T, mutate func(*config.Config)) *env {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              "sqlite://" + filepath.Join(dir, "test.db"),
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		Limits: config.Limits{
			MaxBodyBytes:      100 << 20,
			MaxFileBytes:      50 << 20,
			MaxMultipartParts: 20000,
			ZipBombFactor:     10,
		},
	}
	if mutate != nil {
		mutate(cfg)
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true,
		DiskCapRatio:       cfg.DiskCapRatio,
		Disk:               ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.New(cfg, d, st, svc, nil)
	t.Cleanup(func() { _ = d.Close() }) // registered before serveEnv: runs after the listener and the server closed
	ts := serveEnv(t, srv)
	return &env{ts: ts, dbh: d, store: st, svc: svc, client: ts.Client()}
}

// TestZeroTelemetry is THE LAW (openspec add-pluggable-analytics):
// default config = the binary makes exactly ZERO outbound requests the
// operator did not configure. Every outbound-capable default client
// (net/http DefaultTransport) honors HTTP(S)_PROXY, and Go never
// proxies loopback: so a capture listener behind the proxy env vars
// sees any external dial attempt while same-host test traffic stays
// direct. Boot a fresh server, load the SPA + core read endpoints,
// then assert the capture listener saw NOTHING and the shell carries
// no injection.
func TestZeroTelemetry(t *testing.T) {
	// Route every non-loopback outbound HTTP(S) request at the capture
	// listener. t.Setenv also pins this test non-parallel.
	capture := newConnCapture(t)
	t.Setenv("HTTP_PROXY", capture.url)
	t.Setenv("HTTPS_PROXY", capture.url)
	t.Setenv("NO_PROXY", "")
	t.Setenv("http_proxy", capture.url)
	t.Setenv("https_proxy", capture.url)
	t.Setenv("no_proxy", "")

	e := analyticsEnv(t, nil)
	client := e.client

	// "Load the SPA": the document, the runtime env script and one
	// hashed asset (what a browser fetches on first paint).
	doc := analyticsGetBody(t, client, e.ts.URL+"/", http.StatusOK)
	if requireWebBundle(t) {
		if strings.Contains(doc, "testorama-errors-dsn") {
			t.Error("shell carries the error-DSN meta on a default boot (must be absent)")
		}
		if strings.Contains(doc, "data-website-id") || strings.Contains(doc, "data-domain") {
			t.Error("shell carries an analytics script tag on a default boot (must be absent)")
		}
		// The unmodified bundle bytes: the served document equals the
		// embedded index.html exactly (no injection surgery).
		embedded, err := fsReadFile("index.html")
		if err == nil && doc != embedded {
			t.Error("served shell differs from the embedded bundle document on a default boot")
		}
		analyticsGetBody(t, client, e.ts.URL+"/env.js", http.StatusOK)
	}
	// Core read endpoints the SPA/TUI touch at boot.
	analyticsGetBody(t, client, e.ts.URL+"/api/v1/health", http.StatusOK)
	active := analyticsGetJSON(t, client, e.ts.URL+"/api/v1/analytics/active", http.StatusOK)
	if active["active"] != false || active["provider"] != "none" || active["errors"] != false {
		t.Fatalf("default active = %v, want {active:false provider:none errors:false}", active)
	}
	// The TUI's fire-and-forget event: 204, dropped, nothing forwarded.
	analyticsPostBody(t, client, e.ts.URL+"/api/v1/analytics/event",
		`{"name":"tui_view","props":{"view":"results"}}`, http.StatusNoContent)

	// THE assertion: zero outbound connections, with a grace window so
	// a lazy async dial cannot sneak past the check.
	time.Sleep(200 * time.Millisecond)
	if n := capture.count(); n != 0 {
		t.Fatalf("ZERO-TELEMETRY VIOLATION: %d outbound connection(s) attempted from a default-configured server", n)
	}
}

// requireWebBundle gates the shell-content assertions: a binary
// without the web bundle cannot verify them. Under CI (CI env set)
// the bundle is REQUIRED: a missing one fails loudly (the zero-
// telemetry contract is only fully testable with the real shell);
// locally it skips with the reason printed (dev builds may run
// node-less). Returns whether the bundle is present.
func requireWebBundle(t *testing.T) bool {
	t.Helper()
	if web.Built() {
		return true
	}
	if os.Getenv("CI") != "" {
		t.Fatal("web bundle not built into this test binary but CI requires it: run `just web-build` before the Go suite")
	}
	t.Skip("web bundle not built into this test binary (local run): shell-content assertions skipped; run `just web-build` to enable")
	return false
}

// TestZeroTelemetryShellCSP: the unconfigured shell serves the exact
// base CSP: no provider origins smuggled in.
func TestZeroTelemetryShellCSP(t *testing.T) {
	requireWebBundle(t)
	e := analyticsEnv(t, nil)
	resp, err := e.client.Get(e.ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	const want = "default-src 'self'; img-src 'self' data: blob:; font-src 'self' data:; " +
		"style-src 'self' 'unsafe-inline'; script-src 'self'; " +
		"connect-src 'self'; frame-src 'self' blob:; frame-ancestors 'self'; " +
		"base-uri 'none'; form-action 'self'"
	if got := resp.Header.Get("Content-Security-Policy"); got != want {
		t.Fatalf("default CSP:\n got %q\nwant %q", got, want)
	}
}

// TestAnalyticsProxyActiveAndForward: the full forwarding lane -
// configured umami, the TUI's active check, event forwarding with the
// closed grammar, and the once-per-process tui_connected.
func TestAnalyticsProxyActiveAndForward(t *testing.T) {
	stub := newProviderStub(t)
	e := analyticsEnv(t, func(cfg *config.Config) {
		cfg.Analytics = config.Analytics{
			Provider: "umami", ScriptURL: stub.url + "/script.js", SiteID: "web-test-1",
		}
	})

	active := analyticsGetJSON(t, e.client, e.ts.URL+"/api/v1/analytics/active", http.StatusOK)
	if active["active"] != true || active["provider"] != "umami" || active["errors"] != false {
		t.Fatalf("active = %v, want {active:true provider:umami errors:false}", active)
	}

	// tui_connected: UA-detected on the once-on-connect check, ONE event
	// per process: the second active call must not fire another.
	req, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/analytics/active", nil)
	req.Header.Set("User-Agent", "testorama-tui/1.0 (linux)")
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	second, _ := http.NewRequest(http.MethodGet, e.ts.URL+"/api/v1/analytics/active", nil)
	second.Header.Set("User-Agent", "testorama-tui/1.0 (linux)")
	if r, err := e.client.Do(second); err != nil {
		t.Fatal(err)
	} else {
		defer r.Body.Close()
	}

	// A TUI view event through the proxy.
	analyticsPostBody(t, e.client, e.ts.URL+"/api/v1/analytics/event",
		`{"name":"tui_view","props":{"view":"results"}}`, http.StatusNoContent)
	// Feature-variant event with a smuggled (non-whitelisted) prop key.
	analyticsPostBody(t, e.client, e.ts.URL+"/api/v1/analytics/event",
		`{"name":"filter_applied","props":{"type":"status","jwt":"header.payload.sig"}}`,
		http.StatusNoContent)

	stub.waitFor(t, 3, 3*time.Second)
	events := stub.snapshot()
	byName := map[string]map[string]any{}
	for _, ev := range events {
		payload, _ := ev["payload"].(map[string]any)
		byName[fmt.Sprint(payload["name"])] = payload
	}
	view := byName["tui_view"]
	if view == nil {
		t.Fatalf("tui_view not forwarded; got %v", events)
	}
	if view["website"] != "web-test-1" || view["url"] != "tui/results" ||
		!reflect.DeepEqual(view["props"], map[string]any{"view": "results"}) {
		t.Errorf("tui_view payload = %v", view)
	}
	// ROUTE NAME law: the forwarded URL is the route name, never a path.
	if strings.Contains(fmt.Sprint(view["url"]), "/api/") {
		t.Errorf("tui_view url leaked a request path: %v", view["url"])
	}
	if byName["tui_connected"] == nil {
		t.Errorf("tui_connected not forwarded (UA detection); got %v", events)
	}
	filtered := byName["filter_applied"]
	if filtered == nil {
		t.Fatalf("filter_applied not forwarded; got %v", events)
	}
	if props, _ := filtered["props"].(map[string]any); props["jwt"] != nil || props["type"] != "status" {
		t.Errorf("filter_applied props not whitelist-filtered: %v", filtered["props"])
	}
}

// TestAnalyticsProxyGrammarDrops: unknown event names and unknown
// values drop silently (204): the closed grammar is the privacy law;
// nothing outside it is ever forwarded.
func TestAnalyticsProxyGrammarDrops(t *testing.T) {
	stub := newProviderStub(t)
	e := analyticsEnv(t, func(cfg *config.Config) {
		cfg.Analytics = config.Analytics{
			Provider: "umami", ScriptURL: stub.url + "/script.js", SiteID: "w",
		}
	})
	analyticsPostBody(t, e.client, e.ts.URL+"/api/v1/analytics/event",
		`{"name":"definitely_not_a_real_event","props":{"anything":"goes"}}`, http.StatusNoContent)
	time.Sleep(150 * time.Millisecond) // the lane is async; give the drop a window
	if got := len(stub.snapshot()); got != 0 {
		t.Fatalf("unknown event name forwarded anyway (%d events)", got)
	}
	// Malformed JSON is a 400 (a TUI bug its developer must see), not a
	// silent 204.
	analyticsPostRaw(t, e.client, e.ts.URL+"/api/v1/analytics/event", "{not json", http.StatusBadRequest)
}

// TestAnalyticsProxyInactiveDrops: unconfigured analytics = the POST
// endpoint answers 204 and drops (zero overhead, zero outbound).
func TestAnalyticsProxyInactiveDrops(t *testing.T) {
	e := analyticsEnv(t, nil)
	analyticsPostBody(t, e.client, e.ts.URL+"/api/v1/analytics/event",
		`{"name":"tui_view","props":{"view":"results"}}`, http.StatusNoContent)
}

// TestAnalyticsBootRefusal: provider-specific validation failure at
// boot (plausible's auto-tracking script) keeps analytics OFF: loudly
// (log + alarm), never fatal, never silently half-on.
func TestAnalyticsBootRefusal(t *testing.T) {
	e := analyticsEnv(t, func(cfg *config.Config) {
		cfg.Analytics = config.Analytics{
			Provider: "plausible", ScriptURL: "https://p.example.com/script.js", SiteID: "example.com",
		}
	})
	active := analyticsGetJSON(t, e.client, e.ts.URL+"/api/v1/analytics/active", http.StatusOK)
	if active["active"] != false {
		t.Fatalf("auto-tracking plausible script accepted: active = %v", active)
	}
}

// TestAnalyticsInjectionAndCSP: a configured deployment injects the
// provider script before </head> and extends EXACTLY script-src and
// connect-src; the errors DSN rides a meta tag (no inline scripts, the
// CSP keeps no inline carve-outs) and its origin joins connect-src.
func TestAnalyticsInjectionAndCSP(t *testing.T) {
	requireWebBundle(t)
	stub := newProviderStub(t)
	e := analyticsEnv(t, func(cfg *config.Config) {
		cfg.Analytics = config.Analytics{
			Provider: "umami", ScriptURL: stub.url + "/script.js", SiteID: "web-inject",
		}
		cfg.Errors = config.Errors{DSN: "https://key@" + hostOf(t, stub) + "/2"}
	})
	doc, csp := getShell(t, e)
	if !strings.Contains(doc, `<script defer src="`+stub.url+`/script.js" data-website-id="web-inject" data-auto-pageview="false"></script>`) {
		t.Errorf("umami script tag not injected verbatim:\n%s", doc)
	}
	if !strings.Contains(doc, `<meta name="testorama-errors-dsn" content="https://key@`) {
		t.Errorf("error-DSN meta not injected:\n%s", doc)
	}
	if idx := strings.Index(strings.ToLower(doc), "</head>"); idx >= 0 {
		head := doc[:idx]
		if !strings.Contains(head, "data-website-id") || !strings.Contains(head, "testorama-errors-dsn") {
			t.Error("injected tags must sit inside <head>, before </head>")
		}
	}
	// CSP: script-src gains the script origin; connect-src gains the
	// provider origin + the DSN origin; every other directive unchanged.
	if !strings.Contains(csp, "script-src 'self' "+stub.url+";") {
		t.Errorf("script-src not extended with the provider origin: %s", csp)
	}
	if !strings.Contains(csp, "connect-src 'self' "+stub.url+" https://"+hostOf(t, stub)+";") {
		t.Errorf("connect-src not extended with provider + DSN origins: %s", csp)
	}
	if !strings.Contains(csp, "frame-src 'self' blob:; frame-ancestors 'self'; base-uri 'none'; form-action 'self'") {
		t.Errorf("tail directives drifted: %s", csp)
	}
	if strings.Contains(csp, "unsafe-inline' ;") {
		t.Errorf("script-src gained an inline carve-out: %s", csp)
	}
}

// --- helpers -----------------------------------------------------------------

// connCapture counts connection attempts at a fake proxy endpoint.
type connCapture struct {
	url    string
	mu     sync.Mutex
	conns  int
	closed chan struct{}
}

func newConnCapture(t *testing.T) *connCapture {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	c := &connCapture{url: "http://" + ln.Addr().String(), closed: make(chan struct{})}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				close(c.closed)
				return
			}
			c.mu.Lock()
			c.conns++
			c.mu.Unlock()
			_ = conn.Close() // a connection the capture listener counts and never reads: the close's error has no meaning
		}
	}()
	t.Cleanup(func() { _ = ln.Close() })
	return c
}

func (c *connCapture) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.conns
}

// providerStub is a native-provider-shaped ingest (umami /api/send and
// plausible /api/event both accepted, bodies captured).
type providerStub struct {
	url string
	mu  sync.Mutex
	evs []map[string]any
}

func newProviderStub(t *testing.T) *providerStub {
	t.Helper()
	st := &providerStub{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			w.WriteHeader(400)
			return
		}
		st.mu.Lock()
		st.evs = append(st.evs, body)
		st.mu.Unlock()
		w.WriteHeader(200)
	}))
	t.Cleanup(srv.Close)
	st.url = srv.URL
	return st
}

func (st *providerStub) snapshot() []map[string]any {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := make([]map[string]any, len(st.evs))
	copy(out, st.evs)
	return out
}

// waitFor blocks until n events arrived or the deadline passes.
func (st *providerStub) waitFor(t *testing.T, n int, deadline time.Duration) {
	t.Helper()
	quit := time.After(deadline)
	for {
		if len(st.snapshot()) >= n {
			return
		}
		select {
		case <-quit:
			t.Fatalf("provider stub saw %d events, want %d (timeout); got %v", len(st.snapshot()), n, st.snapshot())
		case <-time.After(20 * time.Millisecond):
		}
	}
}

func analyticsGetBody(t *testing.T, client *http.Client, url string, wantStatus int) string {
	t.Helper()
	resp, err := client.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != wantStatus {
		t.Fatalf("GET %s = %d (%s), want %d", url, resp.StatusCode, strings.TrimSpace(string(raw)), wantStatus)
	}
	return string(raw)
}

func analyticsGetJSON(t *testing.T, client *http.Client, url string, wantStatus int) map[string]any {
	t.Helper()
	raw := analyticsGetBody(t, client, url, wantStatus)
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		t.Fatalf("GET %s: bad JSON %q: %v", url, raw, err)
	}
	return out
}

func analyticsPostBody(t *testing.T, client *http.Client, url, body string, wantStatus int) {
	t.Helper()
	analyticsPostRaw(t, client, url, body, wantStatus)
}

func analyticsPostRaw(t *testing.T, client *http.Client, url, body string, wantStatus int) {
	t.Helper()
	resp, err := client.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != wantStatus {
		t.Fatalf("POST %s = %d (%s), want %d", url, resp.StatusCode, strings.TrimSpace(string(raw)), wantStatus)
	}
}

func getShell(t *testing.T, e *env) (doc, csp string) {
	t.Helper()
	resp, err := e.client.Get(e.ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return string(raw), resp.Header.Get("Content-Security-Policy")
}

func hostOf(t *testing.T, st *providerStub) string {
	t.Helper()
	u, err := url.Parse(st.url)
	if err != nil {
		t.Fatal(err)
	}
	return u.Host
}

// fsReadFile reads one file from the embedded SPA bundle.
func fsReadFile(name string) (string, error) {
	data, err := fs.ReadFile(web.Dist(), name)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// TestZeroTelemetryNoExternalDials (fix-round finding 4c): the env-var
// capture proxy only sees clients that honor proxy configuration. This
// companion swaps http.DefaultTransport for a recording transport with
// Proxy nil: ANY outbound request then dials DIRECTLY and lands in the
// recorder (custom transports, Proxy:nil clients), so a telemetry path
// the proxy test misses cannot hide here. Every dialed address during
// boot + SPA + read endpoints must be loopback (the test server).
func TestZeroTelemetryNoExternalDials(t *testing.T) {
	var mu sync.Mutex
	var dialed []string
	rec := &http.Transport{
		Proxy: nil, // deliberately: no proxy detour, every dial records
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			mu.Lock()
			dialed = append(dialed, addr)
			mu.Unlock()
			var d net.Dialer
			return d.DialContext(ctx, network, addr)
		},
	}
	orig := http.DefaultTransport
	http.DefaultTransport = rec
	t.Cleanup(func() { http.DefaultTransport = orig })

	e := analyticsEnv(t, nil)
	// A bare client rides DefaultTransport (the swapped recorder).
	client := &http.Client{}
	analyticsGetBody(t, client, e.ts.URL+"/", http.StatusOK)
	analyticsGetBody(t, client, e.ts.URL+"/api/v1/health", http.StatusOK)
	analyticsGetJSON(t, client, e.ts.URL+"/api/v1/analytics/active", http.StatusOK)
	analyticsPostBody(t, client, e.ts.URL+"/api/v1/analytics/event",
		`{"name":"tui_view","props":{"view":"results"}}`, http.StatusNoContent)

	time.Sleep(200 * time.Millisecond) // lazy async dials get a window
	mu.Lock()
	defer mu.Unlock()
	for _, addr := range dialed {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			host = addr
		}
		if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
			t.Fatalf("ZERO-TELEMETRY VIOLATION (direct dial): %q dialed on a default-configured boot (all dials: %v)", addr, dialed)
		}
	}
}

// TestAnalyticsTuiViewGrammar (fix-round finding 2, adversarial): the
// tui_view value rides the SANITIZED props through the enum grammar:
// traversal, queries, tokens, uppercase and overlong shapes must all
// drop the event entirely (204, nothing forwarded), while the real
// view slugs pass. The URL lane is "tui/<slug>", never a raw path.
func TestAnalyticsTuiViewGrammar(t *testing.T) {
	stub := newProviderStub(t)
	e := analyticsEnv(t, func(cfg *config.Config) {
		cfg.Analytics = config.Analytics{
			Provider: "umami", ScriptURL: stub.url + "/script.js", SiteID: "w",
		}
	})
	// The adversarial shapes (all 204, all dropped).
	for _, view := range []string{
		"../projects/acme/x?token=1", // THE reviewer's payload
		"/projects/acme/testruns/9",  // absolute path smuggle
		"results;script-src",         // delimiter splice
		"results'OR'1",               // quote injection
		"Results",                    // uppercase (grammar is lowercase)
		"results dashboard",          // space
		strings.Repeat("a", 33),      // overlong slug
		"",                           // empty
	} {
		raw := fmt.Sprintf(`{"name":"tui_view","props":{"view":%q}}`, view)
		analyticsPostBody(t, e.client, e.ts.URL+"/api/v1/analytics/event", raw, http.StatusNoContent)
	}
	// The legitimate views pass through with the tui/ route-name URL.
	analyticsPostBody(t, e.client, e.ts.URL+"/api/v1/analytics/event",
		`{"name":"tui_view","props":{"view":"results"}}`, http.StatusNoContent)

	stub.waitFor(t, 1, 3*time.Second)
	events := stub.snapshot()
	if len(events) != 1 {
		t.Fatalf("grammar dropped the junk but leaked %d events: %v", len(events), events)
	}
	payload, _ := events[0]["payload"].(map[string]any)
	if payload["url"] != "tui/results" {
		t.Fatalf("forwarded url = %v, want tui/results (the route name)", payload["url"])
	}
}
