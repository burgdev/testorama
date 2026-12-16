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
// Over TLS the check verifies the listener against the server's OWN
// configured certificate (server.tls.cert_file — the leaf as its own
// root, the name taken from the certificate itself) and never skips
// verification: a listener presenting another certificate, or a
// certificate file that cannot be read or names nothing usable, fails
// the check with the cause named.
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

	// DefaultTimeout bounds the one dial + GET. It sits under the images'
	// HEALTHCHECK --timeout (5s), so the check exits with its own line
	// before the runtime would kill it and log a bare "unhealthy".
	DefaultTimeout = 3 * time.Second
)

// Target is the listener the check dials, as serve binds it.
type Target struct {
	// Addr is the configured listen address (TESTORAMA_ADDR, else the
	// config default). A wildcard bind is dialed through its loopback:
	// the check runs in the server's own network namespace.
	Addr string
	// TLSCertFile is the server's own configured certificate file
	// (server.tls.cert_file): non-empty when the listener speaks TLS, and
	// the certificate the listener is verified against. Empty = plain HTTP.
	TLSCertFile string
}

// usage is the subcommand's one-line synopsis; the examples follow the
// flag table in the -h page.
const usage = "[--addr ADDR] [--timeout DURATION]"

// Command is the `healthcheck` subcommand both binaries dispatch to: it
// parses the flags, resolves the target, dials /healthz once and prints
// exactly one line — on stdout for a pass, on stderr through the
// returned error for a failure. A pass returns nil (exit 0); any failure
// returns the error (exit 1); a flag problem returns a
// commands.UsageError (exit 2). The ctx bounds the whole exchange.
//
// --addr overrides target.Addr for a deployment that binds through
// `serve --addr`: a flag given to serve is invisible here, so the same
// value is repeated on the check (TESTORAMA_ADDR is the one spelling
// both read). No verbosity flags: the one line is the whole output.
func Command(ctx context.Context, prog string, args []string, target Target, stdout, stderr io.Writer) error {
	fs := pflag.NewFlagSet("healthcheck", pflag.ContinueOnError)
	fs.SetOutput(stderr)
	addr := fs.String("addr", "", "listen address to probe (overrides "+ListenEnv+" and the config)")
	timeout := fs.Duration("timeout", DefaultTimeout, "budget for the one dial + GET")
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
	start := time.Now()
	u, err := target.URL()
	if err != nil {
		return err
	}
	if err := Check(ctx, target, *timeout); err != nil {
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
	_, _ = fmt.Fprintf(stdout, "%s: healthcheck ok — GET %s 200%s in %s\n", prog, u, via, took)
	return nil
}

// Check performs one GET http(s)://<the listener>/healthz under the
// timeout and reports nil on 200 and the reason otherwise. The client
// budget covers the whole exchange, awaiting headers included; the
// dialer and handshake budgets only sharpen their own phase's message.
// The client never uses a proxy from the environment and never keeps
// the connection: a probe leaves nothing behind.
func Check(ctx context.Context, target Target, timeout time.Duration) error {
	u, err := target.URL()
	if err != nil {
		return err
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
			return terr
		}
		tr.TLSClientConfig = tc
	}
	defer tr.CloseIdleConnections()
	// One GET is the law: the first answer is the verdict, and a redirect
	// is not followed. Without CheckRedirect the client's default policy
	// chases a 3xx that carries a Location with a second GET, and that
	// other path's status would decide the container's health.
	client := &http.Client{
		Transport:     tr,
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("healthcheck: %s: %w", u, err)
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("healthcheck: GET %s: %w", u, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck: GET %s: %s", u, resp.Status)
	}
	return nil
}

// URL resolves the target to the URL the check dials: a wildcard bind
// (0.0.0.0, ::, an empty host) is dialed through the loopback of its
// own family. The config default — a kernel-picked port — cannot be
// probed by address and is refused with the fix named.
func (t Target) URL() (*url.URL, error) {
	host, port, err := net.SplitHostPort(t.Addr)
	if err != nil {
		return nil, fmt.Errorf("healthcheck: invalid listen address %q (set %s or pass --addr): %w", t.Addr, ListenEnv, err)
	}
	if n, perr := strconv.Atoi(port); perr != nil || n < 1 || n > 65535 {
		return nil, fmt.Errorf("healthcheck: the configured listen address is %q — a kernel-picked port cannot be probed; set %s (or pass --addr)", t.Addr, ListenEnv)
	}
	switch host {
	case "", "0.0.0.0":
		host = "127.0.0.1"
	case "::", "[::]":
		host = "::1"
	}
	scheme := "http"
	if t.TLSCertFile != "" {
		scheme = "https"
	}
	return &url.URL{Scheme: scheme, Host: net.JoinHostPort(host, port), Path: Path}, nil
}

// tlsClientConfig is the probe's trust for a TLS listener. The server's
// OWN configured certificate is the root — the leaf as its own root, the
// shape server.tls ships (a self-signed or privately signed pair) — and
// the name the listener is verified under comes from that certificate
// (certificateName). Nothing is skipped: a listener presenting any other
// certificate fails the handshake at the x509 check (the name first:
// "certificate is valid for", its names against the configured one; then
// the trust: "certificate signed by unknown authority"), and a
// certificate file that cannot be read, carries no
// certificate, or names nothing usable fails the check BEFORE the dial —
// each with its cause in the line, so the container reads (unhealthy)
// for the true reason instead of trusting a stranger.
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
		return nil, fmt.Errorf("healthcheck: TLS listener: the configured certificate %s names nothing to verify the listener under: %w", certFile, err)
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
// under: the first DNS SAN a client may verify by (a wildcard names many
// hosts, none of them a verification name — skipped), else its first IP
// SAN, else its common name (the fallback Go's verifier grants only to a
// certificate without SANs). A certificate with none of these names
// nothing the listener can be verified under.
func certificateName(cert *x509.Certificate) (string, error) {
	for _, name := range cert.DNSNames {
		if name != "" && !strings.Contains(name, "*") {
			return name, nil
		}
	}
	for _, ip := range cert.IPAddresses {
		if ip != nil {
			return ip.String(), nil
		}
	}
	if cn := cert.Subject.CommonName; cn != "" {
		return cn, nil
	}
	return "", errors.New("no DNS SAN, no IP SAN and no common name")
}
