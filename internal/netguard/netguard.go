// Package netguard is the SSRF guard for server-side remote imports
// (openspec add-remote-import D3).
//
// Posture: default-deny private destinations. The deny set covers loopback,
// RFC1918, link-local (incl. 169.254.169.254 cloud metadata), ULA, CGNAT,
// multicast/reserved/broadcast, and IPv4 addresses embedded in IPv6 forms
// (IPv4-mapped, 6to4, Teredo, NAT64). Lookalikes that decode to a private
// v4 address are denied after unmasking.
//
// Connect path: DialContext resolves the hostname itself (resolver is
// injectable), checks EVERY resolved address, and dials the checked IP
// directly — the address that was validated is the address that is
// connected, closing the classic resolve-check-re-resolve-connect (DNS
// rebinding) TOCTOU window. Redirects: same-host only, no scheme downgrade,
// bounded chain length. The default client ignores proxy environment
// variables (a proxy would bypass the per-address checks).
//
// Opt-in: Options.AllowPrivate permits private destinations for
// explicitly configured hosts (imports.allow_private_hosts). Everything
// else behaves identically — redirect and overflow checks still apply.
package netguard

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Error kinds, stable for API envelopes.
const (
	KindPrivateIP        = "private-ip"          // destination is in the deny set
	KindUnresolvable     = "unresolvable-host"   // DNS returned nothing usable
	KindCrossHost        = "redirect-cross-host" // redirect target host differs
	KindSchemeDowngrade  = "redirect-downgrade"  // https → http redirect
	KindTooManyRedirects = "redirects-exceeded"  // chain longer than the cap
)

// RefusedError is a guard refusal. Kind selects the envelope; Host/IP name
// the refused destination (never a secret).
type RefusedError struct {
	Kind  string
	Host  string
	IP    string
	Extra string
}

func (e *RefusedError) Error() string {
	switch e.Kind {
	case KindPrivateIP:
		return fmt.Sprintf("netguard: private destination denied: %s (%s)", e.Host, e.IP)
	case KindUnresolvable:
		return fmt.Sprintf("netguard: host %q has no resolvable addresses", e.Host)
	case KindCrossHost:
		return fmt.Sprintf("netguard: redirect to different host refused: %s → %s", e.Host, e.IP)
	case KindSchemeDowngrade:
		return fmt.Sprintf("netguard: https→http redirect refused: %s", e.Host)
	case KindTooManyRedirects:
		return fmt.Sprintf("netguard: too many redirects (max %s)", e.Extra)
	}
	return "netguard: refused (" + e.Kind + ")"
}

// Refused reports whether err is a guard refusal of any kind.
func Refused(err error) bool {
	var re *RefusedError
	return errors.As(err, &re)
}

// RefusedKind returns the refusal kind and whether err is a refusal.
func RefusedKind(err error) (string, bool) {
	var re *RefusedError
	if errors.As(err, &re) {
		return re.Kind, true
	}
	return "", false
}

// Resolver resolves hostnames. Injectable so adversarial tests can script
// rebinding sequences (first lookup public, second private).
type Resolver interface {
	LookupNetIP(ctx context.Context, host string) ([]net.IP, error)
}

// systemResolver adapts the Go resolver to Resolver.
type systemResolver struct{}

func (systemResolver) LookupNetIP(ctx context.Context, host string) ([]net.IP, error) {
	var r net.Resolver
	addrs, err := r.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	ips := make([]net.IP, 0, len(addrs))
	for _, a := range addrs {
		ips = append(ips, a.IP)
	}
	return ips, nil
}

// Options configures a Guard.
type Options struct {
	// AllowPrivate opts in to private destinations (config
	// imports.allow_private_hosts; default false).
	AllowPrivate bool
	// AllowHosts names HOSTS and CIDRs whose private destinations are
	// permitted DESPITE the default deny (fix-b4-musts B4-02: the tracker
	// allowlist, `[trackers] allow_private_hosts`). Entries are exact
	// hostnames ("jira.corp.local", case-insensitive, port-insensitive),
	// IP literals, or CIDRs ("10.0.0.0/8"). A listed HOSTNAME keeps the
	// full resolve→check→dial-by-literal path (the rebinding closer) —
	// only the private-IP refusal is lifted for it; redirects stay
	// same-host for everything.
	AllowHosts []string
	// Resolver is the DNS resolver; nil = the Go resolver.
	Resolver Resolver
	// DialTimeout bounds each connection attempt (default 10s).
	DialTimeout time.Duration
	// MaxRedirects bounds redirect chains (default 5).
	MaxRedirects int
}

// allowEntry is one parsed AllowHosts entry: a hostname, or a network
// (an IP literal widens to its /32 or /128).
type allowEntry struct {
	host string // lowercase hostname, "" for CIDR entries
	net  *net.IPNet
}

// parseAllowHosts normalizes the operator's entries. Invalid entries
// are DROPPED (fail-closed: a typo refuses rather than opens) — the
// config layer validates loudly at boot, so a dropped entry here means
// a hand-built Options.
func parseAllowHosts(entries []string) []allowEntry {
	out := make([]allowEntry, 0, len(entries))
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		if h := unbracket(e); strings.Contains(h, ":") && net.ParseIP(h) == nil {
			continue // host:port garbage — drop
		}
		if _, ipnet, err := net.ParseCIDR(e); err == nil {
			out = append(out, allowEntry{net: ipnet})
			continue
		}
		if ip := net.ParseIP(unbracket(e)); ip != nil {
			mask := 32
			if ip.To4() == nil {
				mask = 128
			}
			_, ipnet, err := net.ParseCIDR(fmt.Sprintf("%s/%d", ip.String(), mask))
			if err == nil {
				out = append(out, allowEntry{net: ipnet})
			}
			continue
		}
		out = append(out, allowEntry{host: strings.ToLower(unbracket(e))})
	}
	return out
}

func (o Options) withDefaults() Options {
	if o.Resolver == nil {
		o.Resolver = systemResolver{}
	}
	if o.DialTimeout <= 0 {
		o.DialTimeout = 10 * time.Second
	}
	if o.MaxRedirects <= 0 {
		o.MaxRedirects = 5
	}
	return o
}

// Guard checks destinations and hands out guarded transports/clients.
type Guard struct {
	opts    Options
	allowed []allowEntry // parsed AllowHosts (B4-02)
}

// New builds a Guard.
func New(opts Options) *Guard {
	return &Guard{opts: opts.withDefaults(), allowed: parseAllowHosts(opts.AllowHosts)}
}

// hostAllowed reports whether host (a bare hostname) is an explicit
// allowlist entry.
func (g *Guard) hostAllowed(host string) bool {
	h := strings.ToLower(unbracket(host))
	for _, a := range g.allowed {
		if a.host != "" && a.host == h {
			return true
		}
	}
	return false
}

// ipAllowed reports whether ip falls inside an allowlist CIDR entry.
func (g *Guard) ipAllowed(ip net.IP) bool {
	for _, a := range g.allowed {
		if a.net != nil && a.net.Contains(ip) {
			return true
		}
	}
	return false
}

// checkIPAllowed is CheckIP with the allowlist overlay: a private IP
// passes when the dialed HOST is an explicit entry or the IP itself is
// inside an allowed CIDR. Everything else (the deny sets, the
// IPv6-embedding decodes) behaves identically.
func (g *Guard) checkIPAllowed(host string, ip net.IP) error {
	err := g.CheckIP(ip)
	if err == nil {
		return nil
	}
	if g.hostAllowed(host) || g.ipAllowed(ip) {
		return nil
	}
	return err
}

// deny4 / deny6 are the CIDR deny sets checked in order. IPv4-in-IPv6
// embeddings (mapped/6to4/NAT64; Teredo 2001::/32 is blanket-denied in deny6) are decoded first, so an embedded
// private address is denied regardless of which form carries it.
var deny4 = mustCIDRs(
	"0.0.0.0/8",      // "this" network (unspecified-as-literal bypass)
	"10.0.0.0/8",     // RFC1918
	"100.64.0.0/10",  // CGNAT (often-routed internal space)
	"127.0.0.0/8",    // loopback
	"169.254.0.0/16", // link-local incl. 169.254.169.254 metadata
	"172.16.0.0/12",  // RFC1918
	"192.0.0.0/24",   // IETF protocol assignments
	"192.168.0.0/16", // RFC1918
	"198.18.0.0/15",  // benchmarking (internal use)
	"224.0.0.0/4",    // multicast
	"240.0.0.0/4",    // reserved (incl. 255.255.255.255 broadcast)
)

var deny6 = mustCIDRs(
	"::/128",    // unspecified
	"::1/128",   // loopback
	"2001::/32", // Teredo (deprecated NAT traversal; embeds server + XOR-inverted client IPv4 — refused outright; fix-codeql-first-sweep R4)
	"fc00::/7",  // ULA
	"fe80::/10", // link-local
	"ff00::/8",  // multicast
	// NOTE: IPv4-mapped (::ffff:0:0/96), 6to4 (2002::/16), and NAT64
	// (64:ff9b::/96) are NOT blanket-denied: their embedded IPv4 payload is
	// decoded and checked against deny4, so private payloads are refused
	// while public ones pass (CheckIP below). Teredo (2001::/32) is
	// blanket-denied above (AllowPrivate and AllowHosts still override).
)

func mustCIDRs(cidrs ...string) []*net.IPNet {
	out := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, err := net.ParseCIDR(c)
		if err != nil {
			panic("netguard: bad deny CIDR " + c)
		}
		out = append(out, n)
	}
	return out
}

// CheckIP reports whether ip is a refused (private/dangerous) destination.
// With AllowPrivate set it accepts anything. Unparseable/nil input is
// refused (fail closed).
func (g *Guard) CheckIP(ip net.IP) error {
	if g.opts.AllowPrivate {
		return nil
	}
	if ip == nil {
		return &RefusedError{Kind: KindPrivateIP, Host: "?", IP: "unparseable"}
	}
	if ip4 := ip.To4(); ip4 != nil { // plain + IPv4-mapped (net.IP keeps the v4 view)
		return checkList(ip, ip4, deny4)
	}
	if err := checkList(ip, ip.To16(), deny6); err != nil {
		return err
	}
	// 6to4 / NAT64: decode the embedded IPv4 payload and re-check it against
	// the v4 deny set (IPv4-mapped handled by To4 above; Teredo 2001::/32 is
	// refused outright in deny6).
	if emb := embeddedIPv4(ip); emb != nil {
		return checkList(ip, emb, deny4)
	}
	return nil
}

func checkList(orig, ip net.IP, nets []*net.IPNet) error {
	for _, n := range nets {
		if n.Contains(ip) {
			return &RefusedError{Kind: KindPrivateIP, Host: ip.String(), IP: orig.String()}
		}
	}
	return nil
}

// embeddedIPv4 extracts the IPv4 payload from 6to4 (2002::/16, bits 16-47)
// and NAT64 (64:ff9b::/96, last 32 bits) addresses; nil for anything else.
func embeddedIPv4(ip net.IP) net.IP {
	b := ip.To16()
	if b == nil {
		return nil
	}
	switch {
	case isPrefix(b, 0x20, 0x02): // 6to4: public bits 16..47
		return net.IPv4(b[2], b[3], b[4], b[5])
	case isPrefix(b, 0x00, 0x64) && b[2] == 0xff && b[3] == 0x9b: // NAT64 64:ff9b::/96
		return net.IPv4(b[12], b[13], b[14], b[15])
	}
	return nil
}

func isPrefix(b []byte, a, c byte) bool { return b[0] == a && b[1] == c }

// CheckHost validates one URL host (hostname or host:port, or a literal
// IP in any form). Literals are checked directly; names are resolved via
// the injectable resolver and EVERY address must pass — a host with any
// denied address is refused (a round-robin private/public answer is a
// rebinding primitive, not a pass).
func (g *Guard) CheckHost(ctx context.Context, hostport string) error {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = unbracket(host) // strip [ ] around IPv6 literals
	if ip := net.ParseIP(host); ip != nil {
		if err := g.checkIPAllowed(host, ip); err != nil {
			return err
		}
		return nil
	}
	if g.opts.AllowPrivate {
		return nil // still resolve through DialContext when connecting
	}
	if g.hostAllowed(host) {
		// Explicit allowlist entry: DialContext still resolves and dials
		// the checked literal (the rebinding closer); the private-IP
		// refusal is lifted for this HOST only.
		return nil
	}
	ips, err := g.opts.Resolver.LookupNetIP(ctx, host)
	if err != nil {
		return &RefusedError{Kind: KindUnresolvable, Host: host, Extra: err.Error()}
	}
	if len(ips) == 0 {
		return &RefusedError{Kind: KindUnresolvable, Host: host}
	}
	for _, ip := range ips {
		if err := g.checkIPAllowed(host, ip); err != nil {
			return err
		}
	}
	return nil
}

func unbracket(host string) string {
	if len(host) >= 2 && host[0] == '[' && host[len(host)-1] == ']' {
		return host[1 : len(host)-1]
	}
	return host
}

// DialContext is the guarded dial: resolve (injectable resolver) → check
// every address → dial the CHECKED address by literal. Dialing the literal
// (not the name) is what makes the rebinding window empty: no resolver runs
// between the check and the connect. Literal-IP addresses skip DNS and are
// checked inline. TLS SNI/cert verification are unaffected — the transport
// layers TLS over the original URL hostname.
func (g *Guard) DialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("netguard: bad address %q: %w", address, err)
	}
	host = unbracket(host)
	if g.opts.AllowPrivate {
		// Private allowed: dial the host as given (Go's own resolution).
		return g.dialer().DialContext(ctx, network, address)
	}
	if ip := net.ParseIP(host); ip != nil {
		if cerr := g.checkIPAllowed(host, ip); cerr != nil {
			return nil, cerr
		}
		return g.dialer().DialContext(ctx, network, address)
	}
	ips, rerr := g.opts.Resolver.LookupNetIP(ctx, host)
	if rerr != nil || len(ips) == 0 {
		return nil, &RefusedError{Kind: KindUnresolvable, Host: host}
	}
	for _, ip := range ips {
		if cerr := g.checkIPAllowed(host, ip); cerr != nil {
			return nil, cerr
		}
	}
	// Try each checked address in order; the first success wins.
	var lastErr error
	for _, ip := range ips {
		conn, derr := g.dialer().DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if derr == nil {
			return conn, nil
		}
		lastErr = derr
	}
	return nil, lastErr
}

func (g *Guard) dialer() *net.Dialer {
	return &net.Dialer{Timeout: g.opts.DialTimeout, KeepAlive: 30 * time.Second}
}

// CheckRedirect enforces the redirect policy: same destination (host AND
// port — a port hop reaches a different service on the same machine), no
// https→http downgrade, bounded chain. Wire it via Client or use it on an
// existing http.Client.
func (g *Guard) CheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= g.opts.MaxRedirects {
		return &RefusedError{Kind: KindTooManyRedirects, Extra: fmt.Sprint(g.opts.MaxRedirects), Host: req.URL.Host}
	}
	first := via[0]
	if !sameHost(first.URL, req.URL) {
		return &RefusedError{Kind: KindCrossHost, Host: first.URL.Host, IP: req.URL.Host}
	}
	if first.URL.Scheme == "https" && req.URL.Scheme != "https" {
		return &RefusedError{Kind: KindSchemeDowngrade, Host: req.URL.Host}
	}
	// The dial guard re-checks the destination at connect time regardless.
	return nil
}

// sameHost compares two URL hosts for the redirect policy. Default
// ports are normalized per scheme before comparing (http://h:80 and
// http://h are the same destination, as are https://h:443 and https://h);
// everything else — different port, different host, a default port of the
// WRONG scheme — stays unequal (fail-closed: refuse the redirect).
func sameHost(a, b *url.URL) bool {
	return strings.EqualFold(canonicalHost(a), canonicalHost(b))
}

// canonicalHost drops the scheme's default port from u.Host.
func canonicalHost(u *url.URL) string {
	host, port, err := net.SplitHostPort(u.Host)
	if err != nil {
		return u.Host // no port: nothing to normalize
	}
	if (u.Scheme == "http" && port == "80") || (u.Scheme == "https" && port == "443") {
		return host
	}
	return u.Host
}

// Transport returns a guarded http.Transport. Proxy is explicitly nil —
// HTTP(S)_PROXY would route dials through a proxy the guard never sees.
func (g *Guard) Transport() *http.Transport {
	return &http.Transport{
		Proxy:                 nil,
		DialContext:           g.DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          4,
		IdleConnTimeout:       30 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
}

// Client returns an http.Client with the guarded transport and the
// same-host redirect policy.
func (g *Guard) Client(timeout time.Duration) *http.Client {
	return &http.Client{
		Transport:     g.Transport(),
		CheckRedirect: g.CheckRedirect,
		Timeout:       timeout,
	}
}
