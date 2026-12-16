// Package healthcheck is the container HEALTHCHECK's client half
// (openspec fix-image-hardening-2026-12-16).
//
// The two server images are shell-less distroless: no curl, no wget, no
// sh — so the one HTTP client they can carry is the server binary itself.
// Its `healthcheck` subcommand dials the listener `serve` binds — the
// same TESTORAMA_ADDR, the same config layers — at /healthz once, under
// a short timeout, and exits 0 on 200 and 1 on anything else. Docker,
// Compose and Swarm run it through the image's HEALTHCHECK; Kubernetes
// ignores HEALTHCHECK and points its own probes at the same endpoints
// (docs/self-hosting/monitoring/).
//
// Liveness only. /readyz is the platform's readiness probe and never
// this check: a server that is up but not ready yet must stay running.
// A wildcard listen address is probed on the loopback of its own family
// first and, when that probe yields no HTTP answer, on the other
// family's (a [::] bind is one dual-stack socket: in a container without
// IPv6 a dial to ::1 cannot be sourced while 127.0.0.1 still answers);
// the first HTTP answer, whatever its status, is the verdict. A role
// that binds no HTTP listener (Target.NoListenerRole) passes without a
// dial. Over TLS the check verifies the listener against the server's
// OWN configured certificate (server.tls.cert_file — the leaf as its own
// root, the name taken from the certificate itself: its DNS names and IP
// addresses alone, a common name never) and never skips verification: a
// listener presenting another certificate, or a certificate file that
// cannot be read or names no DNS name and no IP address, fails the check
// with the cause named.
// One binary, one helper: cmd/testorama and cmd/testorama-srv both
// dispatch their `healthcheck` arm here and differ only in how they
// resolve the listen address (the file-aware resolver against the
// env-only one, which also honors the platform's PORT).
package healthcheck

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
)

const (
	// Path is the liveness endpoint the check dials — the server's own
	// /healthz (internal/server/routes_obs.go: the process answers, no
	// dependency is consulted).
	Path = "/healthz"

	// ListenEnv names the knob serve binds (config.Addr): the container
	// sets it so the image's HEALTHCHECK and serve agree on one address.
	ListenEnv = "TESTORAMA_ADDR"

	// RoleEnv names the knob that selects the process's role set
	// (config.Roles) — as serve's own "worker-only role" log line spells
	// it. The role with no HTTP listener is named under it in the pass
	// line that dials nothing.
	RoleEnv = "TESTORAMA_ROLES"

	// DefaultTimeout bounds the GETs (one, or a wildcard bind's two). It sits under the images'
	// HEALTHCHECK --timeout (5s), so the check exits with its own line
	// before the runtime would kill it and log a bare "unhealthy".
	DefaultTimeout = 3 * time.Second
)

// Target is the listener the check dials, as serve binds it.
type Target struct {
	// Addr is the configured listen address (TESTORAMA_ADDR, else the
	// config default). A wildcard bind is dialed through the loopback of
	// its own family, then the other family's: the check runs in the
	// server's own network namespace.
	Addr string
	// TLSCertFile is the server's own configured certificate file
	// (server.tls.cert_file): non-empty when the listener speaks TLS, and
	// the certificate the listener is verified against. Empty = plain HTTP.
	TLSCertFile string
	// NoListenerRole is the server's role when that role binds no HTTP
	// listener (the fat binary's worker-only role, read through the same
	// layers serve reads it); empty when there is a listener to probe.
	// Set, the check dials nothing: it prints the role's line and passes
	// — after its flags, before the address, the certificate and the
	// dial. A fact about the listener, not a config knob of its own.
	NoListenerRole string
}

// usage is the subcommand's one-line synopsis; the examples follow the
// flag table in the -h page.
const usage = "[--addr ADDR] [--timeout DURATION]"

// Command is the `healthcheck` subcommand both binaries dispatch to: it
// parses the flags, resolves the target, dials /healthz and prints
// exactly one line — on stdout for a pass, on stderr through the
// returned error for a failure. A pass returns nil (exit 0); any failure
// returns the error (exit 1); a flag problem returns a
// commands.UsageError (exit 2). The ctx bounds the whole exchange.
//
// The verdicts come in one order: the flags (a usage error still exits
// 2, help still prints its page), then the role (a role that binds no
// listener prints its line and exits 0 — a role with no port has no
// address to refuse and no certificate to read), then the address, then
// the certificate file, then the dial.
//
// --addr overrides target.Addr for a deployment that binds through
// `serve --addr`: a flag given to serve is invisible here, so the same
// value is repeated on the check (TESTORAMA_ADDR is the one spelling
// both read). No verbosity flags: the one line is the whole output.
func Command(ctx context.Context, prog string, args []string, target Target, stdout, stderr io.Writer) error {
	fs := pflag.NewFlagSet("healthcheck", pflag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", "", "listen address to probe (overrides "+ListenEnv+" and the config)")
	timeout := fs.Duration("timeout", DefaultTimeout, "budget for the GET (one, or both loopbacks of a wildcard bind)")
	fs.Usage = commands.SubUsage(fs, prog+" healthcheck "+usage,
		prog+" healthcheck",
		prog+" healthcheck --addr 127.0.0.1:9000 --timeout 2s")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	if fs.NArg() != 0 {
		return commands.UsageErr("healthcheck takes no arguments (got %q)", strings.Join(fs.Args(), " "))
	}
	if *addr != "" {
		target.Addr = *addr
	}
	if *timeout <= 0 {
		return commands.UsageErr("--timeout must be positive, got %s", *timeout)
	}
	if role := target.NoListenerRole; role != "" {
		_, _ = fmt.Fprintf(stdout, "%s: healthcheck ok — no listener to probe in this role (%s=%s)\n", prog, RoleEnv, role)
		return nil
	}
	start := time.Now()
	answered, err := Check(ctx, target, *timeout)
	if err != nil {
		return err
	}
	took := time.Since(start).Round(time.Millisecond).String()
	if time.Since(start) < time.Millisecond {
		took = "<1ms"
	}
	via := ""
	if target.TLSCertFile != "" {
		via = " — TLS, verified against " + target.TLSCertFile
	}
	_, _ = fmt.Fprintf(stdout, "%s: healthcheck ok — GET %s 200%s in %s\n", prog, answered, via, took)
	return nil
}

// Check performs the GET http(s)://<the listener>/healthz the target
// resolves to, under the timeout, and reports the URL that answered 200
// (nil, and the reason, otherwise). A wildcard bind has two candidates
// (Target.URLs): the loopback of its own family is asked first and the
// other family's only when that probe yields NO HTTP answer — a refused
// or an unsourcable dial, a failed handshake, a connection closed before
// an answer. The first HTTP answer, whatever its status, is the verdict:
// one server, one answer (a 503 on the first loopback is not bypassed by
// a 200 on the second), and over TLS both attempts verify against the
// same file under the same name. The pass line names the URL returned. A
// failure names every candidate actually asked, in order, the last asked
// last: when no loopback answers, a last-only line would hide a listener
// that was reached and refused the handshake (a `0.0.0.0` bind over TLS
// under another certificate) behind the other family's refusal. One
// timeout covers every attempt: the second candidate is asked only while
// budget remains. The client budget covers the whole exchange, awaiting
// headers included; the dialer and handshake budgets only sharpen their
// own phase's message. The client never uses a proxy from the environment
// and never keeps the connection: a probe leaves nothing behind.
func Check(ctx context.Context, target Target, timeout time.Duration) (*url.URL, error) {
	candidates, err := target.URLs()
	if err != nil {
		return nil, err
	}
	tr := &http.Transport{
		Proxy:               nil, // never a proxy from the environment: the listener is our own
		DialContext:         (&net.Dialer{Timeout: timeout}).DialContext,
		TLSHandshakeTimeout: timeout,
		DisableCompression:  true,
		DisableKeepAlives:   true,
	}
	if target.TLSCertFile != "" {
		tc, terr := tlsClientConfig(target.TLSCertFile)
		if terr != nil {
			return nil, terr
		}
		tr.TLSClientConfig = tc
	}
	defer tr.CloseIdleConnections()
	// One GET per candidate is the law: the first answer is the verdict,
	// and a redirect is not followed. Without CheckRedirect the client's
	// default policy chases a 3xx that carries a Location with a second
	// GET, and that other path's status would decide the container's
	// health.
	notFollowed := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	deadline := time.Now().Add(timeout)
	var failures []error // every candidate that yielded no HTTP answer, in the order asked
	for i, u := range candidates {
		remaining := time.Until(deadline)
		if i > 0 && remaining <= 0 {
			break // the budget is spent: this candidate was not asked, and the line names the ones that were
		}
		client := &http.Client{Transport: tr, Timeout: remaining, CheckRedirect: notFollowed}
		req, rerr := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if rerr != nil {
			return nil, fmt.Errorf("healthcheck: %s: %w", u, rerr)
		}
		resp, derr := client.Do(req)
		if derr != nil {
			// No HTTP answer: the next candidate (if any) is asked.
			failures = append(failures, fmt.Errorf("GET %s: %w", u, derr))
			continue
		}
		status := resp.Status
		_ = resp.Body.Close() // the status is the verdict; a read-side close, its error decides nothing
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("healthcheck: GET %s: %s", u, status)
		}
		return u, nil
	}
	// No candidate answered. One line: each one asked, the last asked last
	// (the last failure stays wrapped, for errors.Is and errors.As).
	parts := make([]string, len(failures))
	for i, f := range failures {
		parts[i] = f.Error()
	}
	last := failures[len(parts)-1]
	if len(parts) == 1 {
		return nil, fmt.Errorf("healthcheck: %w", last)
	}
	return nil, fmt.Errorf("healthcheck: %s; then %w", strings.Join(parts[:len(parts)-1], "; then "), last)
}

// URLs resolves the target to the URLs the check dials, in the order
// they are asked: a wildcard listen address (0.0.0.0, ::, an empty host)
// through the loopback of its own family first and the other family's
// second; every other address is itself, once. An address the check
// cannot dial is refused before any dial, naming which of three causes
// it is: not a TCP host and port (the parser's reason — or a URL's
// scheme, a unix socket path); a port that is no TCP port number, the
// port quoted; the port 0, the config default's kernel-picked port.
func (t Target) URLs() ([]*url.URL, error) {
	const knob = " (set %s or pass --addr)"
	if scheme, _, isURL := strings.Cut(t.Addr, "://"); isURL {
		return nil, fmt.Errorf("healthcheck: invalid listen address %q — not a TCP host and port: a URL with the scheme %q, not a host:port"+knob, t.Addr, scheme, ListenEnv)
	}
	host, port, err := net.SplitHostPort(t.Addr)
	if err != nil {
		return nil, fmt.Errorf("healthcheck: invalid listen address %q — not a TCP host and port: %w"+knob, t.Addr, err, ListenEnv)
	}
	if port == "0" {
		return nil, fmt.Errorf("healthcheck: the configured listen address is %q — a kernel-picked port cannot be probed; set %s (or pass --addr)", t.Addr, ListenEnv)
	}
	if n, perr := strconv.Atoi(port); perr != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("healthcheck: the configured listen address is %q — the port %q is not a TCP port number (a number from 1 to 65535); set %s (or pass --addr)", t.Addr, port, ListenEnv)
	}
	scheme := "http"
	if t.TLSCertFile != "" {
		scheme = "https"
	}
	candidate := func(host string) *url.URL {
		return &url.URL{Scheme: scheme, Host: net.JoinHostPort(host, port), Path: Path}
	}
	switch host {
	case "", "0.0.0.0":
		return []*url.URL{candidate("127.0.0.1"), candidate("::1")}, nil
	case "::", "[::]":
		return []*url.URL{candidate("::1"), candidate("127.0.0.1")}, nil
	}
	return []*url.URL{candidate(host)}, nil
}

// URL is the first of the target's candidates — the one asked first. The
// refusals are URLs'.
func (t Target) URL() (*url.URL, error) {
	candidates, err := t.URLs()
	if err != nil {
		return nil, err
	}
	return candidates[0], nil
}

// tlsClientConfig is the probe's trust for a TLS listener. The server's
// OWN configured certificate is the root — the leaf as its own root, the
// shape server.tls ships (a self-signed or privately signed pair) — and
// the name the listener is verified under comes from that certificate
// (certificateName). Nothing is skipped: a listener presenting any other
// certificate fails the handshake at the x509 check (the name first:
// "certificate is valid for", its names against the configured one; then
// the trust: "certificate signed by unknown authority"), and a
// certificate file that cannot be read, carries no certificate, or names
// no DNS name and no IP address fails the check BEFORE the dial — each
// with its cause in the line, so the container reads (unhealthy) for the
// true reason instead of trusting a stranger.
func tlsClientConfig(certFile string) (*tls.Config, error) {
	pemBytes, err := os.ReadFile(certFile) //nolint:gosec // G304: the path is the server's own configured certificate file (server.tls.cert_file, TESTORAMA_TLS_CERT_FILE — config.ValidateTLSCertPair), the same file serve loads its listener pair from: the operator's configuration, never request input
	if err != nil {
		return nil, fmt.Errorf("healthcheck: TLS listener: read the configured certificate %s: %w", certFile, err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(pemBytes) {
		return nil, fmt.Errorf("healthcheck: TLS listener: the configured certificate %s carries no PEM certificate", certFile)
	}
	leaf, err := firstPEMCertificate(pemBytes)
	if err != nil {
		return nil, fmt.Errorf("healthcheck: TLS listener: the configured certificate %s: %w", certFile, err)
	}
	name, err := certificateName(leaf)
	if err != nil {
		refusal := fmt.Errorf("healthcheck: TLS listener: the configured certificate %s names nothing to verify the listener under: %w", certFile, err)
		if cn := leaf.Subject.CommonName; cn != "" {
			return nil, fmt.Errorf("%w — its common name %q is no verification name: Go's verifier reads the DNS names and the IP addresses alone, never the common name; issue the certificate with a subjectAltName (a DNS name or an IP address)", refusal, cn)
		}
		return nil, fmt.Errorf("%w — issue the certificate with a subjectAltName (a DNS name or an IP address)", refusal)
	}
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		RootCAs:    pool,
		ServerName: name,
	}, nil
}

// firstPEMCertificate parses the first CERTIFICATE block of a PEM file —
// the leaf, by the convention every certificate file follows (a chain
// lists its leaf first).
func firstPEMCertificate(pemBytes []byte) (*x509.Certificate, error) {
	rest := pemBytes
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			return nil, errors.New("no PEM certificate block")
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("parse the first certificate: %w", err)
		}
		return cert, nil
	}
}

// certificateName is the name a listener presenting cert is verified
// under, taken from the certificate's DNS names and IP addresses alone —
// in this order:
//
//  1. Its first DNS name that is not a wildcard: the name every TLS
//     stack verifies by plain equality, the issuer's chosen name to
//     serve under, the name a client dials.
//  2. Its first IP address: when no DNS name is there, the one exact
//     name left (Go matches an IP ServerName against the certificate's
//     IP addresses alone).
//  3. Its first wildcard DNS name (a DNS name containing `*`). It
//     verifies: Go's VerifyHostname grants a DNS name an exact match
//     when the name asked for is not a valid hostname input, and a `*`
//     makes it one — so it binds the handshake to this certificate and
//     refuses one naming only a host the wildcard covers. Last, because
//     it verifies through that one stack's leniency alone while the
//     exact names verify everywhere.
//
// No common-name step: Go's verifier reads the DNS names and the IP
// addresses alone — Go 1.15 stopped falling back to the common name when
// the SAN is absent, and Go 1.17 removed the GODEBUG=x509ignoreCN=0
// switch that kept the old behaviour (golang/go 02ce411); a common name
// survives there only as an error's text. A certificate naming none of
// the three is refused (tlsClientConfig names the cause and the remedy).
func certificateName(cert *x509.Certificate) (string, error) {
	wildcard := ""
	for _, name := range cert.DNSNames {
		switch {
		case name == "":
		case strings.Contains(name, "*"):
			if wildcard == "" {
				wildcard = name
			}
		default:
			return name, nil
		}
	}
	for _, ip := range cert.IPAddresses {
		if ip != nil {
			return ip.String(), nil
		}
	}
	if wildcard != "" {
		return wildcard, nil
	}
	return "", errors.New("no DNS name, no IP address")
}
