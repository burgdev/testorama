// client_guard_test.go — the B4-02 adversarial battery (openspec
// fix-b4-musts; fable Block 4 finding B4-02: "tracker egress is an SSRF
// lane by default"). The pre-fix default client was a bare http.Client:
// no dial guard, cross-host redirects followed, env proxies honored —
// and validateBaseURL accepted a QUERY STRING, so the def author
// controlled the full GET URL (a trailing "?" swallows every appended
// path). A project maintainer could point a tracker at the internal
// network; non-2xx bodies echoed 300 chars into job status.
//
// THE RULING (FABLE-DECIDED): the DEFAULT flips to netguard-guarded;
// on-prem Jira stays reachable ONLY through the operator allowlist
// ([trackers] allow_private_hosts — hosts/CIDRs, config-plane, never
// tenant-writable); redirects stay same-host; base_url refuses query,
// fragment and userinfo. trackers.netguard is retired.
//
// The refusal-table, redirect and base_url tests were written FIRST and
// were red: the pre-fix default lane dialed every private destination
// and followed redirects wherever they led.
package tracker

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/burgdev/testorama/internal/netguard"
)

// scriptedResolver answers scripted lookups (the netguard adversarial
// seam): rebinding sequences return different sets per call.
type scriptedResolver struct {
	lookups atomic.Int64
	answer  func(n int) []net.IP
}

func (r *scriptedResolver) LookupNetIP(_ context.Context, _ string) ([]net.IP, error) {
	return r.answer(int(r.lookups.Add(1))), nil
}

// privateDestTable is fable's refusal table: every shape a def author
// can spell that lands on a private destination.
var privateDestTable = []struct {
	name    string
	baseURL string
}{
	{"loopback literal", "http://127.0.0.1:1/"},
	{"cloud metadata", "http://169.254.169.254/latest/meta-data/"},
	{"ipv4-in-ipv6 mapped", "http://[::ffff:10.0.0.1]/"},
	{"rfc1918", "http://10.1.2.3/"},
}

// TestTrackerDefaultRefusesPrivateDestinations — the default lane (no
// allowlist entry) refuses every private destination with a
// netguard.RefusedError and never reaches the verifier (zero dials:
// the refusal is pre-connection by construction — the scripted
// resolver counts lookups, the guard refuses before any connect).
// RED pre-fix: the default lane dialed all of them.
func TestTrackerDefaultRefusesPrivateDestinations(t *testing.T) {
	for _, tc := range privateDestTable {
		def := Def{Name: "ssrf-" + strings.ReplaceAll(strings.ReplaceAll(tc.name, " ", "-"), "/", ""), Type: TypeGitHub,
			BaseURL: tc.baseURL, Repo: "org/repo", TimeoutMS: 2000, RatePerMin: 6000}
		def.ApplyDefaults()
		c := NewClient(def, netguard.Options{})
		_, _, err := c.CreateIssue(context.Background(), "t", "b", nil)
		if err == nil {
			t.Errorf("%s: default lane allowed the private destination (%s)", tc.name, tc.baseURL)
			continue
		}
		if !netguard.Refused(err) {
			t.Errorf("%s: want a netguard refusal, got: %v", tc.name, err)
		}
	}
	// The rebinding shape: a public-looking NAME the resolver answers
	// with a private address — the dial guard (resolve → check EVERY
	// address → dial the checked literal) must refuse pre-connect.
	res := &scriptedResolver{answer: func(int) []net.IP {
		return []net.IP{net.ParseIP("93.184.216.34"), net.ParseIP("10.0.0.7")} // round-robin public+private
	}}
	def := Def{Name: "ssrf-rebind", Type: TypeGitHub, BaseURL: "http://rebind.example/", Repo: "org/repo",
		TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	c := NewClient(def, netguard.Options{Resolver: res})
	if _, _, err := c.CreateIssue(context.Background(), "t", "b", nil); !netguard.Refused(err) {
		t.Fatalf("rebinding public→private name = %v, want a netguard refusal (every resolved address must pass)", err)
	}
}

// TestTrackerRedirectToPrivateRefused — a base URL that 302s at a
// private literal: the lane refuses (the same-host redirect policy +
// the dial-time re-check), and the redirect TARGET is never reached.
// RED pre-fix: the bare client followed the redirect.
func TestTrackerRedirectToPrivateRefused(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("the redirect target was reached: %s %s", r.Method, r.URL.Path)
		w.WriteHeader(200)
	}))
	defer target.Close()
	stub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/landing", http.StatusFound)
	}))
	defer stub.Close()

	def := Def{Name: "ssrf-redir", Type: TypeGitHub, BaseURL: stub.URL, Repo: "org/repo",
		TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	// The first hop is allowlisted explicitly (an httptest stub is a
	// loopback destination); the redirect target is NOT.
	c := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}})
	if _, _, err := c.CreateIssue(context.Background(), "t", "b", nil); !netguard.Refused(err) {
		t.Fatalf("302 → private target = %v, want a netguard refusal", err)
	}
}

// TestTrackerAllowlistedPrivateHostStillWorks — the Jira DC case
// (fable's sketch): an operator who allowlists the on-prem host
// through [trackers] allow_private_hosts keeps a WORKING tracker —
// private base_url, real issue filed, auth header carried. The guard
// admits the host without opening anything else (same-def only, and
// redirects still same-host).
func TestTrackerAllowlistedPrivateHostStillWorks(t *testing.T) {
	stub := newGHStub()
	ts := httptest.NewServer(stub.handler())
	t.Cleanup(ts.Close)

	def := Def{Name: "jira-dc", Type: TypeGitHub, BaseURL: ts.URL, Repo: "org/repo",
		Token: "dc-token", TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	c := NewClient(def, netguard.Options{AllowHosts: []string{"127.0.0.1"}})
	key, _, err := c.CreateIssue(context.Background(), "prod down", "body", nil)
	if err != nil {
		t.Fatalf("allowlisted on-prem target must work: %v", err)
	}
	if key == "" || stub.auth[0] != "Bearer dc-token" {
		t.Fatalf("issue filed=%q auth=%q — the lane must carry real tracker traffic", key, stub.auth[0])
	}
}

// TestTrackerCallErrorNeverEchoesGuardedBody — a guard refusal is
// status + guidance ONLY: the refusal names the allowlist key and
// carries no response bytes (nothing was dialed — a CallError excerpt
// is for tracker ANSWERS, never for guard refusals).
func TestTrackerCallErrorNeverEchoesGuardedBody(t *testing.T) {
	// A stub whose body must never appear anywhere: it is never reached.
	def := Def{Name: "echoless", Type: TypeGitHub, BaseURL: "http://169.254.169.254/latest/",
		Repo: "org/repo", TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	_, _, err := NewClient(def, netguard.Options{}).CreateIssue(context.Background(), "t", "b", nil)
	if err == nil || !netguard.Refused(err) {
		t.Fatalf("want a netguard refusal, got %v", err)
	}
	var ce *CallError
	if errors.As(err, &ce) {
		t.Fatalf("a guard refusal must not surface as a CallError body excerpt: %v", err)
	}
	if !strings.Contains(err.Error(), "allow_private_hosts") {
		t.Fatalf("the refusal must name the allowlist key: %v", err)
	}
}

// TestTrackerTokenOverHTTPRefused — B4-23's downgrade ride-along: the
// SAME-HOST https→http move passed (the host matched, the token still
// bound) — a bearer over cleartext http is a wire-tap away from
// exfiltration. FABLE-DECIDED: the request needs https unless the host
// is on [trackers] allow_private_hosts. The refusal happens BEFORE the
// dial — it is the token law, never a network accident (and never a
// netguard refusal). The allowlisted http lane (an operator's on-prem
// target) stays open — pinned by TestTrackerAllowlistedPrivateHostStillWorks.
// RED pre-fix: no scheme gate existed; the refusal below came from the
// netguard dial instead.
func TestTrackerTokenOverHTTPRefused(t *testing.T) {
	def := Def{Name: "downgrade", Type: TypeGitHub, BaseURL: "http://127.0.0.1:1/", //nolint:gosec // G101: a fixture: a tracker definition carrying a token-shaped value that the client guard must refuse over plain http; never deployed (fix-lint-gosec, R-LG-9)
		Repo: "org/repo", Token: "tok_downgrade_secret_01", TimeoutMS: 2000, RatePerMin: 6000}
	def.ApplyDefaults()
	_, _, err := NewClient(def, netguard.Options{}).CreateIssue(context.Background(), "t", "b", nil)
	if err == nil {
		t.Fatal("a token-bearing http request outside allow_private_hosts must refuse")
	}
	if netguard.Refused(err) {
		t.Fatalf("the refusal must be the token law, not the netguard dial: %v", err)
	}
	if !strings.Contains(err.Error(), "https") || !strings.Contains(err.Error(), "allow_private_hosts") {
		t.Fatalf("the refusal must name the law (https / allow_private_hosts): %v", err)
	}
}

// TestTrackerBaseURLRejectsQueryFragmentUserinfo — the def-author URL
// tricks: a query swallows every appended path (the request becomes
// BaseURL+path with the "?" already in place); a fragment and userinfo
// are the same class. Refused at BOTH def layers.
// RED pre-fix: validateBaseURL accepted all three.
func TestTrackerBaseURLRejectsQueryFragmentUserinfo(t *testing.T) {
	bad := []struct{ name, raw string }{
		{"query swallows path", "https://jira.example.com/rest/api/2/search?quick"},
		{"fragment", "https://jira.example.com/#/browse"},
		{"userinfo", "https://attacker:jira@jira.example.com/"},
	}
	for _, tc := range bad {
		if _, err := ParseBodyDef(map[string]any{"name": "urlk", "type": "jira", "project": "QA",
			"base_url": tc.raw}); err == nil || !strings.Contains(err.Error(), "base_url") {
			t.Errorf("%s: API layer accepted %q (err %v)", tc.name, tc.raw, err)
		}
		if _, err := ParseFileDefs([]map[string]any{{"name": "urlk", "type": "jira", "project": "QA",
			"base_url": tc.raw}}); err == nil || !strings.Contains(err.Error(), "base_url") {
			t.Errorf("%s: file layer accepted %q (err %v)", tc.name, tc.raw, err)
		}
	}
}
