// Serve: boot order follows spec 09 — env resolve → config dir (fail-loud
// at startup) → DB open + migrations → settings/overrides → loopback bind
// guard → server with the auth middleware and the config manager (hot
// reload + audit) → watch.
package full

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/auth"
	testcase "github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

func Serve(args []string) error {
	fs := pflag.NewFlagSet("serve", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs) // -v re-levels slog live (verbosity.go)
	addr := fs.String("addr", "", "listen address (overrides TESTORAMA_ADDR)")
	insecure := fs.Bool("insecure", false,
		"allow auth=none on non-loopback binds (intranet/proxy-fronted; you own the consequences)")
	noMigrate := fs.Bool("no-migrate", false,
		"skip the boot-time migration (server.migrate_on_boot=false; migrate out-of-band via 'testorama migrate' — controlled-migration deploys)")
	fs.Usage = commands.SubUsage(fs, "testorama serve [--addr ADDR] [--insecure] [--no-migrate] [flags]",
		"testorama serve --addr 0.0.0.0:8080 --insecure")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	// Discovery warnings (add-config-ux): e.g. testorama.toml AND
	// .testorama.toml in one directory — the canonical name won and the
	// operator may be editing the ignored twin. Loud at boot, not fatal.
	for _, w := range cfg.FileWarnings {
		slog.Warn(w)
	}
	if *addr != "" {
		cfg.Addr = *addr
	}
	// Controlled migrations: --no-migrate is the CLI spelling of the
	// server.migrate_on_boot opt-out (TESTORAMA_MIGRATE_ON_BOOT and
	// server.migrate_on_boot in testorama.toml are the env/TOML
	// spellings) — applied on cfg before the manager resolves, so the
	// explicit flag beats env/TOML/dir, exactly like --addr.
	if *noMigrate {
		cfg.MigrateOnBoot = false
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Config dir: validated at boot — an invalid dir is a startup error
	// (last-good retention is a RELOAD behavior, not a boot pass-through).
	mgr, err := config.NewManager(cfg, cfg.ConfigDir, nil)
	if err != nil {
		return err
	}
	eff := mgr.Effective()

	d, err := db.Open(ctx, eff.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := migrateAtBoot(ctx, d, eff.MigrateOnBoot); err != nil {
		return err
	}

	// DB runtime overrides complete the precedence chain (defaults < dir <
	// env < DB) once the settings table exists.
	if err := mgr.SetOverrides(config.NewSettings(d, nil)); err != nil {
		return err
	}
	eff = mgr.Effective()

	// Storage-ops env (add-storage-ops): retention ladder + gc cadence
	// typos fail boot loudly, like every other env knob.
	if _, err := ops.RetentionFromEnv(os.Getenv); err != nil {
		return err
	}
	if _, err := ops.GCIntervalFromEnv(nil); err != nil {
		return err
	}

	// Loopback guard (spec 08): auth mode none never binds non-loopback
	// by accident. --insecure is the CLI spelling of the auth.insecure_bind
	// opt-in (auth.insecure_bind / TESTORAMA_AUTH_INSECURE_BIND are the
	// env/TOML spellings) — applied on the effective snapshot so the
	// explicit flag beats env/TOML/dir, exactly like the decision requires.
	if *insecure {
		eff.InsecureBind = true
	}
	if err := config.ValidateLoopbackBind(eff.AuthMode, eff.Addr, eff.InsecureBind); err != nil {
		return err
	}
	if eff.AuthMode == config.AuthNone && eff.InsecureBind && !config.IsLoopbackBind(eff.Addr) {
		slog.Warn("auth=none on non-loopback bind — ensure this network is trusted or a proxy provides auth",
			"addr", eff.Addr)
	}

	st, err := storage.OpenPair(eff.StorageURL, eff.StorageColdURL, eff.StorageOptions())
	if err != nil {
		return err
	}

	// The disk-cap pair from ONE function (fix-pg-s3-blockers): the server's
	// checker is a pointer it nil-compares; the ingest service's is an
	// INTERFACE and must be a true nil under S3 — a nil *ops.Checker stored
	// in it does not compare equal to nil, and the next batch dereferenced
	// it (the alpha.2 upload panic). Never declare the checker here.
	disk := ops.WireDisk(st)

	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: eff.AutoCreateProjects,
		Transforms:         nil, // M0: empty chain — the hook interface ships, no transforms yet
		Disk:               disk.Disk,
		DiskCapRatio:       eff.DiskCapRatio,
		// Batch cap (add-chunked-uploads B5-01b): the LIVE view — the
		// manager's Effective() is the same source the HTTP routes read
		// (the hot-reloadable promise holds at the seam: a runtime raise
		// or a 0-uncap reaches every transport, not just the routes)
		MaxBatchFilesFn: func() int { return mgr.Effective().Limits.MaxBatchFiles },
		// The pack ceiling (add-ingest-batch-packs task 3.1), live from the
		// same view: KiB in the config, bytes at the seam.
		PackCeilingFn: func() int64 { return int64(mgr.Effective().Limits.PackCeilingKB) << 10 },
	})

	// Pre-auth per-IP cap override for busy LOCAL clients (the journey
	// suite's Playwright runner, NAT'd CI fleets): TESTORAMA_IP_RATE_PER_MIN
	// — 0/unset = the auth package's default (120/min), negative = off.
	// Env-only on purpose: a dev/test knob (auth.IPRatePerMin); there is
	// NO config-file spelling — this env var is the only override. A
	// negative value disables the pre-auth limiter entirely (loudly
	// logged below) — not for production.
	ipRate, err := ipRatePerMinFromEnv()
	if err != nil {
		return err
	}
	if ipRate < 0 {
		slog.Warn("pre-auth per-IP limiter DISABLED (TESTORAMA_IP_RATE_PER_MIN < 0) — not for production",
			"ip_rate_per_min", ipRate)
	}
	srv := server.NewWithOptions(eff, d, st, svc, disk.Checker, server.Options{
		Manager:      mgr,
		IPRatePerMin: ipRate,
	})
	defer closeServer(srv) // add-full-server-close R-F1: on EVERY exit path from here, the planes settle before d.Close

	// The projects.yaml application (add-projects-as-config design §3):
	// at boot, BEFORE the listener — fail-closed: a refusal aborts the
	// boot (the instance never serves with a refused declaration file;
	// the refusal's records — audit row, alarm, the standing
	// projects_error — landed inside the application; this return is the
	// process's exit).
	if aerr := srv.ApplyDeclaredProjects(ctx); aerr != nil {
		return aerr
	}

	// Self plane (spec 11): the OTel SDK boots only when TESTORAMA_OTEL
	// points at a collector — off by default, no connection attempted.
	// Bounded queues + drop-on-failure: observability never hurts uptime.
	if obs.OTelEnabled(eff.OTelEndpoint) {
		shutdown, oerr := obs.InitOTel(ctx, eff.OTelEndpoint, srv.Metrics(), nil)
		if oerr != nil {
			return oerr
		}
		defer func() {
			// add-full-server-close R-F1: OTel's flush runs BEFORE closeServer (LIFO), so it is
			// bounded; an unreachable collector would otherwise hold the stop for the exporters'
			// own timeouts (+10 s measured) and a default `docker stop` kills the process before Close.
			sctx, cancel := context.WithTimeout(context.Background(), otelShutdownWait)
			defer cancel()
			_ = shutdown(sctx)
		}()
		slog.Info("otel: traces + metrics → collector", "endpoint", eff.OTelEndpoint)
	}

	// Reload audit: every hot-reload attempt (applied or rejected) lands in
	// the audit log with a bounded diff summary (spec 09).
	audit := dbqueries.NewRebind(d.Write, d.Rebind)
	auditWriter := auth.NewAuditWriter(audit)
	mgr.OnReload(func(old, fresh *config.Snapshot) {
		action := auth.AuditConfigReload
		if fresh.Err != nil {
			action = auth.AuditConfigReloadReject
		}
		entry := auth.AuditEntry{Actor: "system", Action: action, Target: eff.ConfigDir,
			After: map[string]any{"pending_boot": fresh.PendingBoot}}
		if fresh.Err != nil {
			entry.After = map[string]any{"error": fresh.Err.Error(), "kept": "last-good"}
			// The rejected-reload ops alarm (event_outbox) is emitted by the
			// hook the server wires onto the manager in NewWithOptions — one
			// emission point covers watcher- and API-triggered reloads.
		} else if old != nil {
			entry.Before = map[string]any{"diff": config.DiffSummary(old, fresh)}
		}
		auditWriter.Record(ctx, entry)
	})
	// Audit retention moved into the job registry (spec 09 unified model):
	// the audit-prune job (1h cadence, boot pass) runs whenever this process's
	// role includes worker — TESTORAMA_ROLES=api delegates it to the worker.

	// Nightly case reconcile (add-case-layer spec 03 drift guard): the
	// report-only loop behind TESTORAMA_RECONCILE_INTERVAL (default 24h;
	// "0" disables). Drift warnings land in the log and the run table —
	// the sanctioned fix stays an explicit `reconcile --repair`.
	reconcileInterval, err := testcase.IntervalFromEnv()
	if err != nil {
		return err
	}
	if reconcileInterval > 0 {
		maintainer := testcase.NewMaintainer(d, slog.Default())
		go func() {
			slog.Info("case reconcile loop started", "interval", reconcileInterval.String())
			defer slog.Info("case reconcile loop stopped")
			if lerr := maintainer.RunLoop(ctx, reconcileInterval, testcase.DefaultEpsilon); lerr != nil {
				slog.Error("case reconcile loop failed", "err", lerr.Error())
			}
		}()
	} else {
		slog.Info("case reconcile loop disabled (TESTORAMA_RECONCILE_INTERVAL=0)")
	}

	mgr.StartWatching(30 * time.Second)
	defer mgr.Stop()

	// Worker-only role (spec 09 T2): jobs only, no HTTP listener — the api
	// replicas own the surface; exactly one of them would otherwise win the
	// port bind.
	if !config.ServesHTTP(eff.Roles) {
		slog.Info("worker-only role: HTTP listener disabled (TESTORAMA_ROLES=" + eff.Roles + ")")
		<-ctx.Done()
		return nil
	}

	httpSrv := &http.Server{
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// Built-in TLS (add-tls, server.tls.cert_file/key_file): static
	// certs, stdlib listener, no ACME — the proxy-less / airgapped
	// option. A reverse proxy stays the recommended TLS story (see
	// docs/self-hosting/reverse-proxy/).
	useTLS := tlsListenerOn(eff)
	var ln net.Listener
	var lerr error
	// The listen calls route through server.ListenTCP on the serve's context:
	// server.ListenTCP fails closed on nil ctx and checks ctx.Done() before
	// calling (*net.ListenConfig).Listen, so an already-cancelled serve refuses
	// EVERY bind (numeric, empty-host redirect, or named) without reaching
	// bind(2) or depending on the stdlib resolver; the serve's shutdown closes
	// the listeners it serves (fix-lint-context R-LC-5;
	// fix-test-mechanics-batch-4; fix-guards-complete-legible).
	if useTLS {
		ln, lerr = newTLSListener(ctx, eff.Addr, eff.TLSCertFile, eff.TLSKeyFile)
	} else {
		// Bind explicitly so the banner can print the REAL address: the
		// default addr is 127.0.0.1:0 (loopback, kernel-picked port), so the
		// port only exists once the socket is bound.
		ln, lerr = server.ListenTCP(ctx, eff.Addr)
	}
	if lerr != nil {
		return lerr
	}
	// Ownership guard: close ln on any early return before httpSrv.Serve
	// takes ownership (e.g. a failed redirect-listener bind when
	// tls.redirect_http is on); once Serve starts, stdlib closes ln on exit.
	lnOwned := false
	defer func() {
		if !lnOwned {
			_ = ln.Close() // listener cleanup on failed boot before httpSrv.Serve owns it
		}
	}()
	scheme := "http"
	if useTLS {
		scheme = "https"
	}

	errCh := make(chan error, 2)

	// Optional plain :80 → https redirect (server.tls.redirect_http,
	// default false — OFF for proxied deployments: the proxy owns port 80).
	var redirSrv *http.Server
	if useTLS && eff.TLSRedirectHTTP {
		redirSrv = &http.Server{
			Handler:           redirectHandler(listenerPort(ln)),
			ReadHeaderTimeout: 10 * time.Second,
		}
		redirLn, rerr := server.ListenTCP(ctx, httpRedirectAddr)
		if rerr != nil {
			return fmt.Errorf("http→https redirect listener %s: %w (tls.redirect_http is on; unset server.tls.redirect_http when a reverse proxy terminates TLS and owns port 80)", httpRedirectAddr, rerr)
		}
		slog.Info("http → https redirect active", "listen", httpRedirectAddr, "target", scheme)
		go func() { errCh <- redirSrv.Serve(redirLn) }()
	}

	lnOwned = true
	go func() {
		// Boot banner (task 1.x polish): the FULL bound URL on one line —
		// UI, API and docs hints all live under it. Styled on a terminal,
		// the exact same greppable line when piped (collectors keep
		// parsing it). TLS boots show the https:// scheme. One record is the
		// source of both renderings: the REAL bind address (never a loopback
		// substituted for a wildcard) and base_url when one is configured
		// (fix-pg-s3-blockers).
		rec := newServingRecord(ln, scheme, eff.DBURL, eff.StorageURL, eff.AuthMode, eff.BaseURL)
		if ui := cli.New(os.Stderr); ui.Styled() {
			fmt.Fprintln(os.Stderr, rec.styled(ui))
		} else {
			fmt.Fprintln(os.Stderr, rec.piped())
		}
		errCh <- httpSrv.Serve(ln)
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if redirSrv != nil {
			_ = redirSrv.Shutdown(shutdownCtx)
		}
		return httpSrv.Shutdown(shutdownCtx)
	}
	return nil
}

// migrateDB is the boot-migration seam (controlled migrations): a
// package var, not a direct method call, so tests can spy the
// migration decision without re-running a whole server boot.
var migrateDB = func(ctx context.Context, d *db.DB) error { return d.Migrate(ctx) }

// closeServer is the server's teardown seam (add-full-server-close R-F1):
// a package var defaulting to the real Close, the migrateDB precedent, so
// the pins can observe the call. Serve registers it as ONE deferred call
// right after the construction, so EVERY exit path after the server exists
// closes it — the graceful stop, the worker-only role's stop, a serve
// error, a listener or boot failure after the construction — and the next
// early return cannot forget it (a per-branch discipline is what the next
// branch forgets; cmd/testorama-srv registers the same).
//
// THE ORDER AT RETURN, by LIFO over the registration order stop (the
// signal context), d.Close, closeServer, the OTel shutdown, mgr.Stop: the
// manager's watcher and the OTel shutdown (both registered after the
// construction) run first — no new reload arrives during Close, one in
// flight is made inert by the plugin plane's reload guard, and nothing
// Close does emits a span —; then the server's Close (on the path that
// served, the HTTP Shutdown has already evaluated: Go runs the defers
// after the return expression); then the database; then the signal
// context's stop. The database therefore closes only after the planes that
// write to it have settled. Bounded: the Shutdown's 10 s, then the OTel
// flush's 2 s (otelShutdownWait, when OTel is on), then Close's 37 s worst
// case (the shutdown grace for the accepted batches, then tusCloseWait,
// ingestCloseWait, pluginCloseWait and accessFlushWait, each logged when
// crossed): 49 s in all; a healthy stop is milliseconds.
var closeServer = func(s *server.Server) { s.Close() }

// otelShutdownWait bounds the OTel shutdown deferred at Serve's return
// (add-full-server-close R-F1): the flush runs before closeServer, so an
// unreachable collector must not hold the stop for the exporters' own
// timeouts (+10 s measured) — a default `docker stop` would kill the
// process before Close ran.
var otelShutdownWait = 2 * time.Second

// migrateAtBoot applies the boot-migration policy (controlled
// migrations): on (the default — the zero-ops single-binary contract,
// a fresh box boots fully migrated) runs the embedded migrations; off
// skips the run and logs the skip LOUDLY with the applied schema
// version — the schema must then be migrated out-of-band via
// `testorama migrate` (a migrate Job or InitContainer ahead of the
// replicas: no N-replica migration race, no version-skew window
// during rolling deploys).
//
// No version guard on the off path (deliberate): if the DB is behind,
// the server still boots and the first affected queries fail with the
// migrator's own no-such-column errors — a boot guard would duplicate
// the migrator's job. The skip log carries the applied and embedded
// versions so any skew stays visible in every log review instead.
func migrateAtBoot(ctx context.Context, d *db.DB, on bool) error {
	if on {
		return migrateDB(ctx, d)
	}
	applied, verr := latestAppliedMigration(ctx, d)
	attrs := []any{
		"schema_version", applied,
		"binary_version", db.LatestEmbeddedMigration(),
	}
	if verr != nil {
		attrs = append(attrs, "version_err", verr.Error())
	}
	slog.Warn("migration skipped (server.migrate_on_boot=false) — schema must be migrated out-of-band via 'testorama migrate' (a behind database still boots; queries on missing columns fail at runtime)",
		attrs...)
	return nil
}

// httpRedirectAddr is the plain listener behind tls.redirect_http. Fixed
// to :80 in production — the knob exists for bare-metal proxy-less serving;
// anything fancier belongs to the reverse proxy. Kept as a package var
// (like migrateDB/closeServer) so unit tests can point it at an occupied
// loopback port without depending on non-root EACCES on port 80.
var httpRedirectAddr = ":80"

// tlsListenerOn is the ONE resolution of the built-in TLS posture:
// server.tls.cert_file and key_file both set (config.ValidateTLSCertPair
// refused one alone). serve binds the TLS listener on it, and the container
// health check (healthcheck.go) verifies that listener against the same
// certificate file — the two can never disagree about whether the
// listener speaks TLS.
func tlsListenerOn(c *config.Config) bool {
	return c.TLSCertFile != "" && c.TLSKeyFile != ""
}

// newTLSListener binds addr through server.ListenTCP and wraps it in a stdlib
// TLS listener with the static cert/key pair (load failures are boot errors —
// a server that believes TLS is on must not come up plain). A cancelled or nil
// ctx refuses the bind before bind(2) for every address shape (numeric, empty,
// or named); the serve's shutdown closes the listeners it serves.
func newTLSListener(ctx context.Context, addr, certFile, keyFile string) (net.Listener, error) {
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("tls: load cert/key (%s, %s): %w", certFile, keyFile, err)
	}
	ln, err := server.ListenTCP(ctx, addr)
	if err != nil {
		return nil, err
	}
	return tls.NewListener(ln, &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}), nil
}

// redirectHandler answers every plain request with a 308 to the same
// URL on https (method and body are preserved). tlsPort is the TLS
// listener's bound port: port 443 drops the port from the target, any
// other port is forced onto the request host.
func redirectHandler(tlsPort string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		target := "https://" + redirectHost(r.Host, tlsPort) + r.RequestURI
		http.Redirect(w, r, target, http.StatusPermanentRedirect) //nolint:gosec // G710: the target's host is the request's own Host header (never a parameter or a body value), its port swapped for the TLS listener's: the scheme-upgrade redirect stays on the host the client itself addressed; the path is the request's own origin-form target through http.Redirect (fix-lint-gosec, R-LG-8)
	})
}

// redirectHost swaps the request host's port for the TLS port (bare
// host when TLS is on 443 — https://example.com, not https://example.com:443).
// Bracketed IPv6 hosts keep well-formed brackets: a Host without a port
// ("[2001:db8::1]") is de-bracketed first so JoinHostPort does not
// double-wrap it.
func redirectHost(reqHost, tlsPort string) string {
	host := reqHost
	if h, _, err := net.SplitHostPort(reqHost); err == nil {
		host = h
	} else {
		host = strings.TrimSuffix(strings.TrimPrefix(host, "["), "]") // "[v6]" without port
	}
	if tlsPort == "443" {
		// Default port: drop it — but an IPv6 host keeps its brackets,
		// or "https://2001:db8::1/…" stops parsing as a URL (the first
		// colon would read as a port separator).
		if strings.Contains(host, ":") {
			return "[" + host + "]"
		}
		return host
	}
	return net.JoinHostPort(host, tlsPort)
}

// listenerPort reads the bound TCP port of ln ("" when unparseable).
func listenerPort(ln net.Listener) string {
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok {
		return strconv.Itoa(tcp.Port)
	}
	return ""
}

// ipRatePerMinFromEnv parses TESTORAMA_IP_RATE_PER_MIN: unset/"" → 0 (the
// auth package's default pre-auth per-IP cap), negative → limiter off
// (busy local test clients), any other integer → that cap. A non-integer
// fails LOUD at boot — a typo must never silently mean "default".
func ipRatePerMinFromEnv() (int, error) {
	v := os.Getenv("TESTORAMA_IP_RATE_PER_MIN")
	if v == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, fmt.Errorf("TESTORAMA_IP_RATE_PER_MIN must be an integer (0 = default cap, negative = off), got %q", v)
	}
	return n, nil
}

// listenerURL renders the address the listener BOUND as the listener reports
// it — the REAL bind address (fix-pg-s3-blockers): a wildcard bind reads
// "0.0.0.0:8080" or "[::]:8080", never a loopback substituted for it. It is
// the boot banner's URL token, the first token after "serving on" (the
// end-to-end reader cuts there and wants an http(s):// prefix). scheme is
// "http" or "https" (server.tls boots show https://).
func listenerURL(ln net.Listener, scheme string) string {
	return scheme + "://" + ln.Addr().String()
}

// servingRecord is the boot banner's one source (fix-pg-s3-blockers): the
// fields the piped line and the styled line both render, in one order. The
// address is the listener's own — the REAL bind — and base_url rides the
// line only when TESTORAMA_BASE_URL is set.
type servingRecord struct {
	URL     string // scheme://<the address the listener bound>
	DB      string // the db URL's scheme, verbatim
	Storage string // the storage URL's scheme, verbatim
	Auth    string
	BaseURL string // TESTORAMA_BASE_URL; "" = the field is absent
}

// newServingRecord reads the banner's fields off the bound listener and the
// effective config.
func newServingRecord(ln net.Listener, scheme, dbURL, storageURL, authMode, baseURL string) servingRecord {
	return servingRecord{
		URL:     listenerURL(ln, scheme),
		DB:      dbScheme(dbURL),
		Storage: dbScheme(storageURL),
		Auth:    authMode,
		BaseURL: strings.TrimSpace(baseURL),
	}
}

// fields are the parenthesised key=value tokens of the line, in order;
// base_url rides last and only when a base URL is configured.
func (r servingRecord) fields() []string {
	out := []string{"db=" + r.DB, "storage=" + r.Storage, "auth=" + r.Auth}
	if r.BaseURL != "" {
		out = append(out, "base_url="+r.BaseURL)
	}
	return out
}

// piped is the greppable line, the same on every pipe and collector.
func (r servingRecord) piped() string {
	return fmt.Sprintf("testorama: serving on %s (%s)", r.URL, strings.Join(r.fields(), " "))
}

// bannerStyle is the three style calls the styled line makes (*cli.UI
// satisfies it); a recording stand-in lets the pin read the fragments.
type bannerStyle interface {
	Bold(string) string
	Accent(string) string
	Dim(string) string
}

// styled renders the SAME fields as piped, through the terminal's styles:
// the words bold, the URL accented, the field list dimmed.
func (r servingRecord) styled(s bannerStyle) string {
	return fmt.Sprintf("testorama: %s %s %s",
		s.Bold("serving on"), s.Accent(r.URL), s.Dim("("+strings.Join(r.fields(), " ")+")"))
}
