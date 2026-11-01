package auth

import (
	"net"
	"net/http/httptest"
	"testing"
)

// trustFor builds a ProxyTrust for tests (fail-loud on a bad fixture).
func trustFor(t *testing.T, cidrs ...string) *ProxyTrust {
	t.Helper()
	trust, err := NewProxyTrust(cidrs)
	if err != nil {
		t.Fatalf("NewProxyTrust(%v): %v", cidrs, err)
	}
	return trust
}

func TestNewProxyTrustParsing(t *testing.T) {
	trust := trustFor(t, "10.0.0.0/8", "192.168.1.5", "fd00::/8")
	if got := len(*trust.cidrs.Load()); got != 3 {
		t.Fatalf("parsed %d networks, want 3", got)
	}
	// Bare IPs normalize to their single-host network.
	if !trust.Trusted(net.ParseIP("192.168.1.5")) {
		t.Fatal("bare IP 192.168.1.5 must be trusted as /32")
	}
	if trust.Trusted(net.ParseIP("192.168.1.6")) {
		t.Fatal("neighbor IP must not match a bare-IP entry")
	}
	if !trust.Trusted(net.ParseIP("fd12::1")) {
		t.Fatal("fd00::/8 must cover fd12::1")
	}
	// nil trust = nothing trusted (the default).
	var nilTrust *ProxyTrust
	if nilTrust.Trusted(net.ParseIP("127.0.0.1")) {
		t.Fatal("nil ProxyTrust must trust nothing")
	}
	for _, bad := range []string{"not-a-cidr", "10.0.0.0/99", "", "999.1.1.1", "10.0.0.1/8/9"} {
		if _, err := NewProxyTrust([]string{bad}); err == nil {
			t.Errorf("NewProxyTrust(%q) accepted a malformed entry", bad)
		}
	}
}

func TestProxyTrustClientIPChain(t *testing.T) {
	trust := trustFor(t, "10.0.0.0/8", "127.0.0.0/8")
	cases := []struct {
		name string
		tr   *ProxyTrust
		peer string
		xff  string
		want string
	}{
		// Untrusted / absent peer: the header is irrelevant — spoofing
		// a direct client changes nothing (the spec's second scenario).
		{"untrusted peer ignores xff", trust, "203.0.113.9:4444", "1.2.3.4, 5.6.7.8", "203.0.113.9"},
		{"nil trust ignores xff", nil, "10.0.0.1:1", "1.2.3.4", "10.0.0.1"},
		{"trusted peer, no header", trust, "10.0.0.1:5555", "", "10.0.0.1"},
		// Trusted peer: first untrusted hop right-to-left.
		{"single client", trust, "10.0.0.1:5555", "198.51.100.7", "198.51.100.7"},
		{"two-hop chain", trust, "10.0.0.1:5555", "198.51.100.7, 10.0.0.2", "198.51.100.7"},
		{"spoofed left entries skipped", trust, "10.0.0.1:5555",
			"1.2.3.4, 198.51.100.7, 10.0.0.2", "198.51.100.7"},
		// All hops trusted: leftmost known address.
		{"all trusted -> leftmost", trust, "10.0.0.1:5555", "10.1.2.3, 10.0.0.2", "10.1.2.3"},
		// Malformed entries never reach the bucket key.
		{"malformed entry stops walk", trust, "10.0.0.1:5555", "junk, 10.0.0.2", "10.0.0.2"},
		{"only malformed entries -> peer", trust, "10.0.0.1:5555", "junk", "10.0.0.1"},
		{"whitespace tolerated", trust, "10.0.0.1:5555", "  198.51.100.7 ,  10.0.0.2  ", "198.51.100.7"},
		{"ipv6 client", trust, "10.0.0.1:5555", "2001:db8::7", "2001:db8::7"},
		// Port-attached entries (HAProxy / Azure Front Door style): the
		// port must not make the entry "malformed" — that regressed every
		// client into the proxy bucket (the exact bug this change fixes).
		{"port-attached chain resolves client", trust, "10.0.0.1:5555",
			"198.51.100.7:54321, 10.0.0.2:443", "198.51.100.7"},
		{"port-attached rightmost trusted hop", trust, "10.0.0.1:5555",
			"198.51.100.7:9999, 10.0.0.5:1234", "198.51.100.7"},
		// Bracketed IPv6 entries, with and without a port.
		{"bracketed ipv6 client", trust, "10.0.0.1:5555", "[2001:db8::7]", "2001:db8::7"},
		{"bracketed ipv6 client with port", trust, "10.0.0.1:5555", "[2001:db8::7]:44310", "2001:db8::7"},
		{"ipv6 chain with ports", trust, "10.0.0.1:5555",
			"[2001:db8::fe]:1024, 10.0.0.2:2048", "2001:db8::fe"},
		// A port-attached ALL-trusted chain still yields the leftmost hop.
		{"port-attached all trusted -> leftmost", trust, "10.0.0.1:5555",
			"10.9.9.9:1111, 10.0.0.2:2222", "10.9.9.9"},
		// IPv6 peer in brackets (RemoteAddr shape) — SourceIP must
		// strip the brackets + port so ParseIP works on the result.
		{"ipv6 peer untrusted", trust, "[2001:db8::9]:4444", "198.51.100.7", "2001:db8::9"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.tr.ClientIP(tc.peer, tc.xff); got != tc.want {
				t.Fatalf("ClientIP(%q, %q) = %q, want %q", tc.peer, tc.xff, got, tc.want)
			}
		})
	}
}

// IPv6 peer round-trip through the request path: RemoteAddr carries
// brackets; the resolved client must come back clean for rate buckets.
func TestProxyTrustIPv6PeerTrusted(t *testing.T) {
	trust := trustFor(t, "2001:db8::/32")
	r := httptest.NewRequest("GET", "/api/v1/health", nil)
	r.RemoteAddr = "[2001:db8::1]:51000"
	r.Header.Set("X-Forwarded-For", "198.51.100.7")
	if got := trust.ClientIP(r.RemoteAddr, r.Header.Get("X-Forwarded-For")); got != "198.51.100.7" {
		t.Fatalf("forwarded client behind ipv6 proxy = %q, want 198.51.100.7", got)
	}
}

// Replace hot-swaps the trust list (config reload): the swap is visible
// through the SAME pointer the middleware holds, an empty list swaps to
// trust-nothing, and a malformed list keeps the old trust untouched —
// fail-closed, exactly like boot.
func TestProxyTrustReplaceHotSwap(t *testing.T) {
	trust := trustFor(t, "10.0.0.0/8")
	if !trust.Trusted(net.ParseIP("10.0.0.9")) {
		t.Fatal("boot list must trust 10.0.0.0/8")
	}
	if err := trust.Replace([]string{"192.168.0.0/16", "fd00::/8"}); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	if trust.Trusted(net.ParseIP("10.0.0.9")) {
		t.Fatal("stale CIDR still trusted after Replace")
	}
	if !trust.Trusted(net.ParseIP("192.168.5.5")) || !trust.Trusted(net.ParseIP("fd12::1")) {
		t.Fatal("new list not in effect after Replace")
	}
	// The live resolution follows the swap through one pointer.
	if got := trust.ClientIP("192.168.5.5:1", "198.51.100.7"); got != "198.51.100.7" {
		t.Fatalf("ClientIP after Replace = %q, want the forwarded client", got)
	}
	// Empty list: trust nothing (the documented default, hot-reloadable).
	if err := trust.Replace(nil); err != nil {
		t.Fatalf("Replace(nil): %v", err)
	}
	if trust.Trusted(net.ParseIP("192.168.5.5")) {
		t.Fatal("empty Replace must trust nothing")
	}
	if got := trust.ClientIP("192.168.5.5:1", "198.51.100.7"); got != "192.168.5.5" {
		t.Fatalf("ClientIP with trust off = %q, want the peer", got)
	}
	// Malformed list: old (empty) trust kept, error surfaced.
	if err := trust.Replace([]string{"10.0.0.0/8", "bogus"}); err == nil {
		t.Fatal("Replace must reject a malformed list")
	}
	if trust.Trusted(net.ParseIP("10.0.0.1")) {
		t.Fatal("rejected Replace must not partially apply")
	}
}
