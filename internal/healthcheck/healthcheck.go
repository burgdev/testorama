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
// One binary, one helper: cmd/testorama and cmd/testorama-srv both
// dispatch their `healthcheck` arm here and differ only in how they
// resolve the listen address (the file-aware resolver against the
// env-only one, which also honors the platform's PORT).
package healthcheck

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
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
	// TLS is set when the listener speaks TLS (server.tls.cert_file and
	// key_file): the check then speaks https to it.
	TLS bool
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
	_, _ = fmt.Fprintf(stdout, "%s: healthcheck ok — GET %s 200 in %s\n", prog, u, took)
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
	if target.TLS {
		// Liveness of our own listener is what is probed, not its
		// certificate: a self-signed or since-rotated pair must not read
		// as "the process is dead" (an unhealthy verdict kills and
		// restarts it). The handshake still runs — a listener that is not
		// speaking TLS fails it.
		tr.TLSClientConfig = &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: true, //nolint:gosec // G402: the probe's own liveness dial; certificate validity is not what /healthz asserts (the comment above)
		}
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
	if t.TLS {
		scheme = "https"
	}
	return &url.URL{Scheme: scheme, Host: net.JoinHostPort(host, port), Path: Path}, nil
}
