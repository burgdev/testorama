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
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/burgdev/testorama/internal/auth"
	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	dbqueries "github.com/burgdev/testorama/internal/db/queries"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	addr := fs.String("addr", "", "listen address (overrides TESTORAMA_ADDR)")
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

	// Loopback guard (spec 08): auth mode none never binds non-loopback.
	if err := config.ValidateLoopbackBind(eff.AuthMode, eff.Addr); err != nil {
		return err
	}

	st, err := storage.Open(eff.StorageURL)
	if err != nil {
		return err
	}

	var checker *ops.Checker
	if fsys, ok := st.(*storage.FS); ok {
		checker = ops.NewChecker(fsys.Root())
	} // s3 backend: no local volume to cap-check; alarm stays off

	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: eff.AutoCreateProjects,
		Transforms:         nil, // M0: empty chain — the hook interface ships, no transforms yet
		Disk:               checker,
		DiskCapRatio:       eff.DiskCapRatio,
	})

	srv := server.NewWithOptions(eff, d, st, svc, checker, server.Options{Manager: mgr})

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
	// Audit retention (spec 09 retention.audit_days, default 180): prune on
	// a periodic tick — backdated rows age out without an admin sweep. The
	// interval reads the CURRENT snapshot each pass so a hot-reloaded
	// audit_days applies without restart.
	go func() {
		tick := time.NewTicker(time.Hour)
		defer tick.Stop()
		prune := func() {
			days := auth.DefaultAuditDays
			if snap := mgr.Current(); snap != nil && snap.Dir != nil &&
				snap.Dir.Retention != nil && snap.Dir.Retention.AuditDays != nil {
				days = *snap.Dir.Retention.AuditDays
			}
			auditWriter.Prune(ctx, days)
		}
		prune() // boot pass: a long-down deployment ages out immediately
		for {
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
				prune()
			}
		}
	}()
	mgr.StartWatching(30 * time.Second)
	defer mgr.Stop()

	httpSrv := &http.Server{
		Addr:              eff.Addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		fmt.Fprintf(os.Stderr, "testorama: listening on %s (db=%s storage=%s auth=%s)\n",
			eff.Addr, dbScheme(eff.DBURL), dbScheme(eff.StorageURL), eff.AuthMode)
		errCh <- httpSrv.ListenAndServe()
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
