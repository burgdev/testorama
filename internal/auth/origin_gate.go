// origin_gate.go — the mode-`none` Host/Origin gate (openspec
// fix-b4-musts, fable Block 4 finding B4-04): "loopback only" is a
// BIND guard, not an Origin gate. Nothing else on the request path
// checks Host or Origin, so a web page the developer visits can rebind
// its DNS name to 127.0.0.1:<port> and drive a local instance as the
// anonymous admin — including the hosted /mcp mount and every write
// route. A same-host reverse proxy defeats the bind guard outright.
//
// THE LAW (FABLE-DECIDED): in mode none a request's Host must be
// "localhost" or a loopback IP literal; a private-range IP literal is
// additionally admitted under the insecure-bind opt-in (the demo's
// TESTORAMA_ADDR=0.0.0.0 shape — a LAN client reaches the instance by
// its private address), and an operator allowlist admits explicit
// hostnames. A PRESENT Origin must resolve to an allowed host (the
// CSRF-shaped lane: cross-site POSTs carry their page's Origin).
// Forwarded headers (X-Forwarded-For / Forwarded) are refused outright
// — a proxy in front of mode none is the mode being misused; the
// guidance names single-admin/keys as the networked alternatives.
//
// HostNAMES never pass by default: DNS rebinding is a name trick, so
// only loopback LITERALS and "localhost" are structural; every other
// name is an explicit operator choice (AllowedHosts).
//
// Local tooling is unaffected by construction: curl, the CLI and
// browsers against the bound address present loopback (or, under
// insecure_bind, private) Hosts, never send forwarding headers, and a
// same-origin browser POST carries the serving Host as its Origin.
package auth

import (
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/burgdev/testorama/internal/netguard"
)

// OriginGateConfig tunes the gate.
type OriginGateConfig struct {
	// AllowedHosts names hosts the Host header (and a present Origin)
	// may carry beyond the loopback defaults: exact, case-insensitive,
	// port-insensitive hostnames ("build.box.example"). This is the
	// operator's explicit choice for named LAN hosts in mode none — a
	// name here re-opens rebinding TO THAT NAME and nothing else.
	AllowedHosts []string
	// AllowPrivateHosts admits private-range IP literals (RFC1918, ULA,
	// CGNAT, link-local — netguard's deny set) as Host/Origin hosts.
	// The insecure-bind demo shape; loopback literals are ALWAYS
	// allowed, this flag only widens to the private ranges.
	AllowPrivateHosts bool
	Log               *slog.Logger
}

// OriginGate refuses requests whose Host or Origin could not have been
// sent by the local tooling mode none serves. Mounted by the server
// ONLY in mode none (Handler wiring), outside auth so every surface —
// API, /files, /mcp, static, /metrics — sits behind it.
type OriginGate struct {
	cfg     OriginGateConfig
	log     *slog.Logger
	private *netguard.Guard // the private-literal set (loopback + ranges)
}

// NewOriginGate builds the gate.
func NewOriginGate(cfg OriginGateConfig) *OriginGate {
	if cfg.Log == nil {
		cfg.Log = slog.Default()
	}
	return &OriginGate{cfg: cfg, log: cfg.Log, private: netguard.New(netguard.Options{})}
}

// Wrap applies the gate to h.
func (g *OriginGate) Wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// FORWARDED TRIPWIRE first: a proxy in front of mode none is the
		// mode being misused (the proxy's auth story is unenforced
		// here), whatever Host it forwards.
		if r.Header.Get("X-Forwarded-For") != "" || r.Header.Get("Forwarded") != "" {
			g.log.Warn("origin gate: refused a proxied request in auth mode none",
				"host", boundedHeader(r.Host), "path", r.URL.Path)
			writeAuthErr(w, http.StatusForbidden, "proxied-request-refused",
				"auth mode none refuses requests carrying forwarding headers (a proxy is in front — mode none has no auth for it to enforce)",
				"put real auth in front instead: auth.mode single-admin (TESTORAMA_ADMIN_TOKEN) or keys, or keep mode none loopback-only — see the deployment-modes docs")
			return
		}
		if !g.hostAllowed(r.Host) {
			g.log.Warn("origin gate: refused a foreign Host in auth mode none",
				"host", boundedHeader(r.Host), "path", r.URL.Path)
			writeAuthErr(w, http.StatusMisdirectedRequest, "misdirected-request",
				"this auth=none instance answers loopback hosts only (got Host "+boundedHeader(r.Host)+")",
				"connect via localhost / a loopback IP; a named host needs the operator allowlist; for networked deployments enable auth (single-admin or keys) — see the deployment-modes docs")
			return
		}
		// ORIGIN: browsers send it on every cross-site state-changing
		// request; absent means the CLI/curl lane. Present-but-foreign
		// is the CSRF/rebinding write lane and refuses.
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			if !g.originAllowed(origin) {
				g.log.Warn("origin gate: refused a foreign Origin in auth mode none",
					"host", boundedHeader(r.Host), "origin", boundedHeader(origin), "path", r.URL.Path)
				writeAuthErr(w, http.StatusForbidden, "origin-not-allowed",
					"auth mode none accepts requests from loopback origins only (got Origin "+boundedHeader(origin)+")",
					"serve the UI from this instance or another loopback origin; networked deployments need real auth (single-admin or keys) — see the deployment-modes docs")
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

// hostAllowed decides one Host (or Origin host) value: "host",
// "host:port", "[v6]:port" are all accepted shapes.
func (g *OriginGate) hostAllowed(hostport string) bool {
	host := gateHostPart(hostport)
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() {
			return true
		}
		// Private literal: netguard's deny set IS the private-address
		// definition (loopback, RFC1918, ULA, CGNAT, link-local,
		// multicast/reserved) — a refused IP is exactly a private one.
		return g.cfg.AllowPrivateHosts && g.private.CheckIP(ip) != nil
	}
	for _, a := range g.cfg.AllowedHosts {
		if strings.EqualFold(host, gateHostPart(a)) {
			return true
		}
	}
	return false
}

// originAllowed decides one Origin header value (an absolute URL).
func (g *OriginGate) originAllowed(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false // malformed or non-HTTP(S) origins never pass
	}
	return g.hostAllowed(u.Host)
}

// gateHostPart strips the port and IPv6 brackets from a host[:port].
func gateHostPart(hostport string) string {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	if len(host) >= 2 && host[0] == '[' && host[len(host)-1] == ']' {
		host = host[1 : len(host)-1]
	}
	return host
}
