// serve: boot order follows spec 09 — env resolve → config dir (fail-loud
// at startup) → DB open + migrations → settings/overrides → loopback bind
// guard → server with the auth middleware and the config manager (hot
// reload + audit) → watch.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	testcase "github.com/burgdev/testorama/internal/case"
	"github.com/burgdev/testorama/internal/cli"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "", "listen address (overrides TESTORAMA_ADDR)")
	insecure := fs.Bool("insecure", false,
		"allow auth=none on non-loopback binds (intranet/proxy-fronted; you own the consequences)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	if *addr != "" {
		cfg.Addr = *addr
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
	if err := d.Migrate(ctx); err != nil {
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

	st, err := storage.Open(eff.StorageURL)
	if err != nil {
		return err
	}

	var checker *ops.Checker
	if fsys := storage.AsFS(st); fsys != nil {
		checker = ops.NewChecker(fsys.Root())
	} // s3 backend: no local volume to cap-check; alarm stays off

	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: eff.AutoCreateProjects,
		Transforms:         nil, // M0: empty chain — the hook interface ships, no transforms yet
		Disk:               checker,
		DiskCapRatio:       eff.DiskCapRatio,
	})

	srv := server.NewWithOptions(eff, d, st, svc, checker, server.Options{Manager: mgr})

	// Self plane (spec 11): the OTel SDK boots only when TESTORAMA_OTEL
	// points at a collector — off by default, no connection attempted.
	// Bounded queues + drop-on-failure: observability never hurts uptime.
	if obs.OTelEnabled(eff.OTelEndpoint) {
		shutdown, oerr := obs.InitOTel(ctx, eff.OTelEndpoint, srv.Metrics(), nil)
		if oerr != nil {
			return oerr
		}
		defer func() { _ = shutdown(context.Background()) }()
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

	// Bind explicitly so the banner can print the REAL address: the
	// default addr is 127.0.0.1:0 (loopback, kernel-picked port), so the
	// port only exists once the socket is bound.
	ln, lerr := net.Listen("tcp", eff.Addr)
	if lerr != nil {
		return lerr
	}

	errCh := make(chan error, 1)
	go func() {
		// Boot banner (task 1.x polish): the FULL bound URL on one line —
		// UI, API and docs hints all live under it. Styled on a terminal,
		// the exact same greppable line when piped (collectors keep
		// parsing it).
		ui := cli.New(os.Stderr)
		url := listenerURL(ln)
		if ui.Styled() {
			fmt.Fprintf(os.Stderr, "testorama: %s %s %s\n",
				ui.Bold("serving on"), ui.Accent(url),
				ui.Dim(fmt.Sprintf("(db=%s storage=%s auth=%s)",
					dbScheme(eff.DBURL), dbScheme(eff.StorageURL), eff.AuthMode)))
		} else {
			fmt.Fprintf(os.Stderr, "testorama: serving on %s (db=%s storage=%s auth=%s)\n",
				url, dbScheme(eff.DBURL), dbScheme(eff.StorageURL), eff.AuthMode)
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
		return httpSrv.Shutdown(shutdownCtx)
	}
	return nil
}

// listenerURL renders the bound listener address as the URL to open.
// Unspecified hosts (":8080", "0.0.0.0:x", "[::]:x") display as
// 127.0.0.1 — the loopback address the same machine can always reach.
func listenerURL(ln net.Listener) string {
	host, port := "127.0.0.1", ""
	if tcp, ok := ln.Addr().(*net.TCPAddr); ok {
		port = strconv.Itoa(tcp.Port)
		if !tcp.IP.IsUnspecified() && tcp.IP.String() != "" {
			host = tcp.IP.String()
		}
	}
	return "http://" + net.JoinHostPort(host, port)
}
