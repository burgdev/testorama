package auth

import (
	"fmt"
	"net"
	"strings"
	"sync/atomic"
)

// ProxyTrust resolves real client IPs behind trusted reverse proxies
// (change add-tls). By default X-Forwarded-For is NEVER honored — the
// header is client-spoofable, so the peer address is the only honest
// signal. When the operator lists the proxy network in
// server.trusted_proxies, the DIRECT peer matching a trusted CIDR
// unlocks the forwarded chain: rate-limit buckets and audit rows then
// key on the real client instead of the proxy (one abusive client no
// longer 429s everyone behind the proxy).
//
// The CIDR list lives behind an atomic pointer so a running server can
// hot-swap it on config reload (Replace): the auth middleware and audit
// paths hold ONE *ProxyTrust for the process lifetime, and every bucket
// keys follow the swap with no restart and no torn reads.
type ProxyTrust struct {
	cidrs atomic.Pointer[[]*net.IPNet]
}

// NewProxyTrust parses a trusted-proxy CIDR list ("10.0.0.0/8",
// "192.168.1.5"). A bare IP is accepted and normalized to its
// single-host network (/32, /128) — operators write single addresses
// more often than ranges. Malformed entries are an error, not a skip:
// a typo silently narrowing the trust list is a security hole. An
// empty list yields (nil, nil): trust nothing, XFF never honored.
func NewProxyTrust(cidrs []string) (*ProxyTrust, error) {
	if len(cidrs) == 0 {
		return nil, nil
	}
	parsed, err := parseProxyCIDRs(cidrs)
	if err != nil {
		return nil, err
	}
	t := &ProxyTrust{}
	t.cidrs.Store(&parsed)
	return t, nil
}

// parseProxyCIDRs is the shared validator behind NewProxyTrust and
// Replace (boot and reload parse identically — a list that boots must
// also reload, and vice versa).
func parseProxyCIDRs(cidrs []string) ([]*net.IPNet, error) {
	parsed := make([]*net.IPNet, 0, len(cidrs))
	for _, raw := range cidrs {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			return nil, fmt.Errorf("auth: trusted proxy entry is empty (got %q)", raw)
		}
		if _, ipnet, err := net.ParseCIDR(entry); err == nil {
			parsed = append(parsed, ipnet)
			continue
		}
		if ip := net.ParseIP(entry); ip != nil {
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			parsed = append(parsed, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
			continue
		}
		return nil, fmt.Errorf("auth: trusted proxy %q is not a CIDR or IP", raw)
	}
	return parsed, nil
}

// Replace hot-swaps the trusted list (config reload): the new list is
// fully parsed BEFORE the swap, so a malformed entry keeps the OLD
// trust untouched and returns the error — the same fail-closed posture
// as boot (never a half-parsed list narrowing trust live). An empty
// list swaps to trust-nothing, the documented default.
func (t *ProxyTrust) Replace(cidrs []string) error {
	if t == nil {
		return fmt.Errorf("auth: ProxyTrust.Replace on nil receiver")
	}
	var parsed []*net.IPNet
	if len(cidrs) > 0 {
		var err error
		parsed, err = parseProxyCIDRs(cidrs)
		if err != nil {
			return err
		}
	}
	t.cidrs.Store(&parsed)
	return nil
}

// Trusted reports whether ip falls inside a trusted CIDR.
func (t *ProxyTrust) Trusted(ip net.IP) bool {
	if t == nil {
		return false
	}
	nets := t.cidrs.Load()
	if nets == nil {
		return false
	}
	for _, n := range *nets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// ClientIP resolves the client address for one request. remoteAddr is
// the DIRECT peer (r.RemoteAddr); forwardedFor is the raw
// X-Forwarded-For value. An untrusted or absent peer short-circuits to
// the peer itself — a spoofed header from a direct client is ignored,
// exactly as before the knob existed.
//
// With a trusted peer the chain is walked RIGHT-TO-LEFT: the rightmost
// entry is the hop the proxy actually saw, the first UNTRUSTED entry
// walking left is the real client. Proxies append the connecting
// address at the end, so client-supplied spoofs sit further left and
// are skipped only if they are themselves trusted-network addresses —
// an attacker inside the trusted network is indistinguishable by
// design. When every entry is trusted, the leftmost known address is
// returned (the best anyone can do without trusting a hop). A malformed
// entry stops the walk and returns the last known-good hop — garbage
// never reaches a rate-limit bucket key or an audit row.
//
// Each entry may carry a port or IPv6 brackets ("1.2.3.4:5678",
// "[2001:db8::7]:443", "[2001:db8::7]") — HAProxy, Azure Front Door and
// friends log addresses in those shapes; hostOnly strips them before
// parsing so a port-attached chain still resolves the real client
// instead of collapsing every client into the proxy bucket.
func (t *ProxyTrust) ClientIP(remoteAddr, forwardedFor string) string {
	peer := SourceIP(remoteAddr)
	peerIP := net.ParseIP(peer)
	if t == nil || peerIP == nil || !t.Trusted(peerIP) {
		return peer
	}
	xff := strings.TrimSpace(forwardedFor)
	if xff == "" {
		return peer
	}
	known := peer
	parts := strings.Split(xff, ",")
	for i := len(parts) - 1; i >= 0; i-- {
		host := hostOnly(strings.TrimSpace(parts[i]))
		ip := net.ParseIP(host)
		if ip == nil {
			return known // malformed hop: keep the last known-good address
		}
		if !t.Trusted(ip) {
			return host // first untrusted hop = the client
		}
		known = host
	}
	return known
}

// hostOnly strips an optional port and IPv6 brackets from ONE
// X-Forwarded-For entry: "1.2.3.4:5678" → "1.2.3.4",
// "[2001:db8::7]:443" → "2001:db8::7", "[2001:db8::7]" → "2001:db8::7".
// Bare IPv4, plain IPv6 and genuine garbage pass through unchanged —
// ParseIP stays the single authority on what is an address.
func hostOnly(entry string) string {
	if host, _, err := net.SplitHostPort(entry); err == nil {
		// SplitHostPort already drops the brackets on "[v6]:port"; the
		// Trim is a no-op there and only guards odd shapes like "[v6]".
		return strings.Trim(host, "[]")
	}
	// No parseable host:port — either a bare IP, a bracketed IPv6
	// without a port, or garbage. Strip stray brackets and let ParseIP
	// decide; anything else passes through verbatim (malformed stays
	// malformed — the walk keeps the last known-good hop).
	return strings.Trim(entry, "[]")
}
