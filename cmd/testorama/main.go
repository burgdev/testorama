// Command testorama is the self-hosted, Allure-native test-results platform
// server: one static binary, many entrypoints (architecture §3.3). This
// change ships serve/migrate; agent, publish and rebuild land with their own
// changes.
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

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/version"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "serve":
		err = serve(os.Args[2:])
	case "migrate":
		err = migrateCmd(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Println(version.String())
	case "openapi":
		err = openapiCmd(os.Args[2:])
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "testorama: unknown subcommand %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "testorama: %v\n", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `testorama — self-hosted test-results platform

usage:
  testorama serve    [--addr :8080]   run the HTTP server
  testorama migrate                    apply database migrations and exit
  testorama openapi                    print the OpenAPI document for the v1 API
  testorama version                    print version

configuration (environment):
  TESTORAMA_ADDR          listen address (default ":8080")
  TESTORAMA_DB            sqlite://path | postgres://dsn
  TESTORAMA_STORAGE       fs://dir | s3://bucket/prefix?region=…&endpoint=…
  TESTORAMA_MAX_BODY      max upload body in MB (default 100)
  TESTORAMA_DISK_CAP      disk-cap alarm ratio, (0,1] (default 0.9)
`)
}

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

	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := d.Migrate(ctx); err != nil {
		return err
	}

	st, err := storage.Open(cfg.StorageURL)
	if err != nil {
		return err
	}

	var checker *ops.Checker
	if fsys, ok := st.(*storage.FS); ok {
		checker = ops.NewChecker(fsys.Root())
	} // s3 backend: no local volume to cap-check; alarm stays off

	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: cfg.AutoCreateProjects,
		Transforms:         nil, // M0: empty chain — the hook interface ships, no transforms yet
		Disk:               checker,
		DiskCapRatio:       cfg.DiskCapRatio,
	})

	srv := server.New(cfg, d, st, svc, checker)
	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		fmt.Fprintf(os.Stderr, "testorama: listening on %s (db=%s storage=%s)\n",
			cfg.Addr, dbScheme(cfg.DBURL), dbScheme(cfg.StorageURL))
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

func migrateCmd(args []string) error {
	if len(args) > 0 {
		return fmt.Errorf("migrate takes no arguments")
	}
	cfg, err := config.FromEnv()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	d, err := db.Open(ctx, cfg.DBURL)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Migrate(ctx)
}

func dbScheme(raw string) string {
	for i := 0; i < len(raw); i++ {
		if raw[i] == ':' && i+2 < len(raw) && raw[i+1] == '/' && raw[i+2] == '/' {
			return raw[:i]
		}
	}
	return raw
}
