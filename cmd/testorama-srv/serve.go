// serve.go — the serverless serve lane (openspec add-serverless-deploy):
// the fast-startup law lives here.
//
// BOOT ORDER (deliberately unlike the fat full.Serve, which opens the DB
// before binding):
//
//  1. env-only config (no TOML discovery) + flavor guards
//  2. BIND + healthz/readyz answering "starting"  ← the listener exists
//  3. DB pool, storage, the full server …           ← heavy init
//  4. swap the handler: the whole API is live, readyz flips real
//
// healthz answers before anything heavy exists (a live process must not
// be killed while Postgres finishes waking); readyz stays 503 until the
// swap (the server's own readyz — db ping, storage probe, migration
// currency — takes over from there). Startup-budget test:
// startup_test.go pins < 500ms from cold binary to readyz 200.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/pflag"

	"github.com/burgdev/testorama/internal/commands"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/healthcheck"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/version"
)

// srvSignalContext returns the serve's signal-bound context and stop func.
// Function-valued and initialized at declaration (matching migrateDB /
// closeServer in internal/commands/full/serve.go) so direct serve(args) calls
// in tests always receive a live non-nil context without setup, while
// cancelled-context tests can substitute a pre-cancelled context and restore
// it via t.Cleanup (fix-guards-complete-legible R3).
var srvSignalContext = func() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// closeServer is the server's teardown seam (the full binary's, in
// internal/commands/full/serve.go): function-valued so the stop's pin can
// read that it ran, and when.
var closeServer = func(s *server.Server) { s.Close() }

// shutdownBudget bounds the HTTP Shutdown on the stop signal. A var so the
// stop's pin need not wait ten seconds.
var shutdownBudget = 10 * time.Second

func serve(args []string) error {
	fs := pflag.NewFlagSet("serve", pflag.ContinueOnError)
	commands.RegisterVerbosityFlags(fs)
	addr := fs.String("addr", "", "listen address (overrides TESTORAMA_ADDR; PORT env binds 0.0.0.0:$PORT when unset)")
	insecure := fs.Bool("insecure", false, "allow auth=none on non-loopback binds (you own the consequences)")
	migrate := fs.Bool("migrate", false, "run the embedded migrations at boot (OFF by default in this flavor — `testo-server jobs` migrates under the advisory lock; a behind database still boots)")
	fs.Usage = commands.SubUsage(fs, "testo-server serve [--addr ADDR] [--insecure] [--migrate]",
		"PORT=8080 testo-server serve")
	if commands.WantsHelp(args) {
		fs.Usage()
		return nil
	}
	if err := fs.Parse(args); err != nil {
		return commands.UsageError{Err: err}
	}

	// ENV-ONLY config (task 2): no testorama.toml discovery, no config
	// file warnings — the cold path reads the process environment and
	// nothing else.
	cfg, err := config.FromEnvOnly()
	if err != nil {
		return err
	}
	// Flavor guard 1 — PG-only (the user ruling "No sqlite"; an ephemeral
	// serverless FS makes a file DB wrong anyway): refuse up front with
	// the fix named, before any pool exists.
	if strings.HasPrefix(strings.ToLower(cfg.DBURL), "sqlite") {
		return fmt.Errorf("testo-server is the Postgres-only serverless flavor: TESTORAMA_DB is a sqlite:// DSN (%q). Use a postgres:// DSN, or run the full testorama binary for single-box sqlite deployments", cfg.DBURL)
	}
	// Flavor guard 2 — the scheduler ruling: serve is a pure request
	// container. TESTORAMA_ROLES=worker is a misconfiguration here (it
	// would bind nothing and run no jobs in this flavor).
	switch cfg.Roles {
	case config.RoleWorker:
		return fmt.Errorf("testo-server serve has no worker lane (scale-to-zero has no resident scheduler): this flavor's maintenance is `testo-server jobs` on a platform scheduler — unset TESTORAMA_ROLES (or use api)")
	case config.RoleAPI:
		// already the flavor's shape
	default: // "" | all
		slog.Info("in-process scheduler disabled (serverless flavor): schedule `testo-server jobs` from the platform (the full testorama binary keeps the worker role)",
			"roles", cfg.Roles)
	}
	cfg.Roles = config.RoleAPI

	// Migrations OFF by default (the fast-startup law): boot never waits
	// on DDL. --migrate opts in for the rare deploy that wants it; the
	// TESTORAMA_MIGRATE_ON_BOOT env spelling stays honored when set
	// EXPLICITLY (a unset env must not silently re-enable DDL).
	if !*migrate && !envBoolExplicit("TESTORAMA_MIGRATE_ON_BOOT") {
		cfg.MigrateOnBoot = false
	}

	// Address resolution: --addr > TESTORAMA_ADDR > the platform's PORT
	// (Scaleway/Cloud Run inject it; the container contract is
	// 0.0.0.0:$PORT) > the config default (loopback, kernel-picked port —
	// safe local dev). One law for serve and the healthcheck arm.
	listen, err := resolveListen(cfg, *addr)
	if err != nil {
		return err
	}
	cfg.Addr = listen
	if *insecure {
		cfg.InsecureBind = true
	}
	if err := config.ValidateLoopbackBind(cfg.AuthMode, cfg.Addr, cfg.InsecureBind); err != nil {
		return err
	}
	if cfg.AuthMode == config.AuthNone && cfg.InsecureBind && !config.IsLoopbackBind(cfg.Addr) {
		slog.Warn("auth=none on non-loopback bind — ensure this network is trusted or a proxy provides auth",
			"addr", cfg.Addr)
	}

	// Storage-ops env, same fail-loud posture as the fat serve.
	if _, err := ops.RetentionFromEnv(os.Getenv); err != nil {
		return err
	}
	if _, err := ops.GCIntervalFromEnv(nil); err != nil {
		return err
	}

	ctx, stop := srvSignalContext()
	defer stop()

	// Sentry-compatible error tracking — env-only here (no file layer),
	// same hard-wired-in-core posture as the fat main: config/DB/boot
	// errors are captured from this point on. Empty DSN = no-op.
	initErrors(cfg)

	// ── step 2: BIND FIRST (the fast-startup law) ─────────────────────
	// The listener and the liveness/readiness answers exist before any
	// pool is opened: a cold-starting platform probe gets healthz 200 /
	// readyz 503 "starting" in microseconds, never a refused connection.
	// The bind routes through server.ListenTCP on the serve's signal
	// context (fix-lint-context R-LC-5; fix-guards-complete-legible R3):
	// an already-cancelled or nil context refuses immediately before
	// bind(2) for every address shape.
	ln, err := server.ListenTCP(ctx, cfg.Addr)
	if err != nil {
		return err
	}
	boot := &bootHandler{}
	httpSrv := &http.Server{
		Handler:           boot,
		ReadHeaderTimeout: 10 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- httpSrv.Serve(ln) }()
	slog.Info("testo-server: listener up (healthz live, readyz pending heavy init)",
		"addr", ln.Addr().String(), "db", dbScheme(cfg.DBURL), "storage", dbScheme(cfg.StorageURL),
		"auth", cfg.AuthMode, "ui_external_url", cfg.UIExternalURL != "")

	// ── step 3: heavy init ────────────────────────────────────────────
	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		_ = httpSrv.Shutdown(context.Background())
		return err
	}
	defer d.Close()
	if cfg.MigrateOnBoot {
		if err := d.Migrate(ctx); err != nil {
			_ = httpSrv.Shutdown(context.Background())
			return err
		}
	} else {
		slog.Warn("migration skipped (serverless flavor default) — schema is migrated by `testo-server jobs` (or --migrate); a behind database still boots and the affected queries fail at runtime")
	}

	st, err := storage.OpenPair(cfg.StorageURL, cfg.StorageColdURL, cfg.StorageOptions())
	if err != nil {
		_ = httpSrv.Shutdown(context.Background())
		return err
	}

	// The disk-cap pair from ONE function (fix-pg-s3-blockers): the server's
	// checker is a pointer it nil-compares; the ingest service's is an
	// INTERFACE and must be a true nil under S3 — a nil *ops.Checker stored
	// in it does not compare equal to nil, and the next batch dereferenced
	// it (the alpha.2 upload panic). Never declare the checker here.
	disk := ops.WireDisk(st)

	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: cfg.AutoCreateProjects,
		Disk:               disk.Disk,
		DiskCapRatio:       cfg.DiskCapRatio,
		// Batch cap (add-chunked-uploads B5-01b): the ingest seam's share —
		// covers non-HTTP transports; the HTTP routes enforce the live view.
		MaxBatchFiles: cfg.Limits.MaxBatchFiles,
		// The pack ceiling (add-ingest-batch-packs task 3.1): the env-only
		// cold path keeps the static value; KiB in the config, bytes here.
		PackCeiling: int64(cfg.Limits.PackCeilingKB) << 10,
	})

	ipRate, err := ipRatePerMinFromEnv()
	if err != nil {
		_ = httpSrv.Shutdown(context.Background())
		return err
	}
	if ipRate < 0 {
		slog.Warn("pre-auth per-IP limiter DISABLED (TESTORAMA_IP_RATE_PER_MIN < 0) — not for production",
			"ip_rate_per_min", ipRate)
	}

	srv := server.NewWithOptions(cfg, d, st, svc, disk.Checker, server.Options{
		IPRatePerMin: ipRate,
		// No Manager: env-only config (no TOML/config-dir hot-reload on
		// the cold path — restart to re-resolve, the container way).
		// Roles are forced to api above: NewWithOptions starts NO job
		// registry, no janitors — the scheduler ruling.
	})
	// Every exit from here closes the server, the HTTP Shutdown ending late
	// included, before the deferred database close (defers run last in, first
	// out). Server.Close gives the accepted batches its shutdown grace, ends
	// the server's planes and drains the tus completion pool (bounded: what
	// it holds stays staged for the next boot's recovery pass).
	defer closeServer(srv)

	// ── step 4: swap in the full API ──────────────────────────────────
	boot.swap(uiNoticeHandler(srv.Handler(), cfg.UIExternalURL))

	if obs.OTelEnabled(cfg.OTelEndpoint) {
		shutdown, oerr := obs.InitOTel(ctx, cfg.OTelEndpoint, srv.Metrics(), nil)
		if oerr != nil {
			_ = httpSrv.Shutdown(context.Background())
			return oerr
		}
		// The flush runs before closeServer (LIFO), so it is bounded (the
		// full server's otelShutdownWait): a collector that never answers
		// must not hold the stop, the server still open, past a supervisor's
		// kill.
		defer func() {
			flushCtx, flushCancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer flushCancel()
			_ = shutdown(flushCtx)
		}()
		slog.Info("otel: traces + metrics → collector", "endpoint", cfg.OTelEndpoint)
	}

	slog.Info("testo-server: ready (api live, readyz real)",
		"addr", ln.Addr().String())

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownBudget)
		defer cancel()
		if serr := httpSrv.Shutdown(shutdownCtx); serr != nil {
			return serr
		}
	}
	return nil
}

// resolveListen is the flavor's one address law, shared by serve and its
// healthcheck arm: --addr (flagAddr) > TESTORAMA_ADDR (cfg.Addr) > the
// platform's PORT (Scaleway/Cloud Run inject it; the container contract
// is 0.0.0.0:$PORT) > the config default (loopback, kernel-picked
// port). PORT applies only when the operator configured no address at
// all — the same precedence serve has always bound by.
func resolveListen(cfg *config.Config, flagAddr string) (string, error) {
	listen := flagAddr
	if listen == "" {
		listen = cfg.Addr
	}
	if listen == config.Defaults().Addr {
		if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
			if n, perr := strconv.Atoi(port); perr != nil || n < 1 || n > 65535 {
				return "", fmt.Errorf("PORT must be a TCP port number, got %q", port)
			}
			listen = net.JoinHostPort("0.0.0.0", port)
		}
	}
	return listen, nil
}

// healthcheckCommand is the container HEALTHCHECK's client half (openspec
// fix-image-hardening-2026-12-16): the shell-less image has no curl, so
// the binary dials its own /healthz listener on the address serve binds
// by the same law (env-only config; TESTORAMA_ADDR, else PORT, else the
// config default — `serve --addr` is invisible here, so its value is
// repeated as `healthcheck --addr`). Liveness only; this flavor binds
// before the pool exists, so the listener answers /healthz from its
// first microsecond. Exit 0 on 200, 1 otherwise, 2 on a usage error.
func healthcheckCommand(args []string) error {
	cfg, err := config.FromEnvOnly()
	if err != nil {
		return err
	}
	listen, err := resolveListen(cfg, "")
	if err != nil {
		return err
	}
	return healthcheck.Command(context.Background(), "testo-server", args, healthcheck.Target{Addr: listen}, os.Stdout, os.Stderr)
}

// bootHandler is the pre-init answer: healthz is live from the first
// microsecond (liveness never depends on init); readyz reports
// "starting" until the swap; everything else is an honest 503. After the
// swap every request delegates to the full server (the ui notice wrapper
// included — the shell paths answer the JSON notice + redirect).
type bootHandler struct {
	mu sync.RWMutex
	h  http.Handler
}

func (b *bootHandler) swap(h http.Handler) {
	b.mu.Lock()
	b.h = h
	b.mu.Unlock()
}

func (b *bootHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.RLock()
	h := b.h
	b.mu.RUnlock()
	if h != nil {
		h.ServeHTTP(w, r)
		return
	}
	switch r.URL.Path {
	case "/healthz":
		writeBootJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	case "/readyz":
		writeBootJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "starting", "checks": []map[string]any{
				{"check": "boot", "status": "fail", "reason": "heavy-init-in-progress"},
			}})
	default:
		writeBootJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": 503, "error": "starting",
			"message": "the server is still initializing (healthz is live; retry shortly)",
		})
	}
}

func writeBootJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// initErrors wires the Sentry-compatible error plane, env-only (the fat
// main's file-layer fallback does not apply to this flavor).
func initErrors(cfg *config.Config) {
	dsn := strings.TrimSpace(cfg.Errors.DSN)
	if dsn == "" {
		return // the default deployment: nothing initializes, zero outbound
	}
	if err := obs.InitErrors(dsn, obs.ErrorsOptions{Release: version.String()}); err != nil {
		slog.Error("errors: DSN refused; error tracking stays off", "err", err.Error())
		return
	}
	if plane := obs.ErrorsPlane(); plane != nil {
		slog.SetDefault(slog.New(plane.SlogBridge(slog.Default().Handler())))
		slog.Info("errors: Sentry-compatible error tracking active")
	}
}

// envBoolExplicit reads a boolean env knob and reports whether it was
// set to a parseable true/false ("" or unparseable = not explicit).
func envBoolExplicit(key string) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return false
	}
	b, err := strconv.ParseBool(v)
	return err == nil && b
}

// ipRatePerMinFromEnv mirrors the fat serve's knob (pre-auth per-IP cap;
// negative = off — the journey/demo lanes rely on it).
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

// dbScheme extracts a URL's scheme for log lines ("postgres", "s3").
func dbScheme(raw string) string {
	if i := strings.Index(raw, "://"); i > 0 {
		return raw[:i]
	}
	return "?"
}
