// it_security_tenancy_postgres_test.go — the cross-tenant route matrix
// on POSTGRES (openspec add-security-gates task 4.2, tenancy-isolation
// spec "Run on both stores"): the same foreign-id bundle, the same
// route-table-driven probes and the same 404-no-leak expectations as the
// SQLite matrix (it_foreign_id_matrix_test.go), against a disposable
// testcontainers Postgres. Skips loudly when docker is unavailable —
// CI runs it for real (design D6: "the matrix runs against SQLite and
// against Postgres, and both must pass").
package server_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/config"
	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/server"
	"github.com/burgdev/testorama/internal/storage"
)

// newPGAuthEnv boots the KEYS-MODE server (the SQLite matrix's auth
// shape: admin token bearer) against a disposable Postgres, sharing the
// env/authEnv helper surface so seedForeignBundle + foreignMatrixRows +
// fireForeign run unmodified.
func newPGAuthEnv(t *testing.T) *authEnv {
	t.Helper()
	pgc := startPostgres(t)
	ctx := context.Background()
	dsn, err := pgc.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("connection string: %v", err)
	}
	d, err := db.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate postgres: %v", err)
	}
	st, err := storage.NewFS(filepath.Join(t.TempDir(), "objects"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	cfg := &config.Config{
		Addr:               ":0",
		DBURL:              dsn,
		StorageURL:         "fs://" + filepath.Join(dir, "objects"),
		DiskCapRatio:       0.90,
		AutoCreateProjects: true,
		AuthMode:           config.AuthKeys,
		AdminToken:         adminToken,
		KeyPepper:          "pg-matrix-pepper",
		Limits: config.Limits{
			MaxBodyBytes: 100 << 20, MaxFileBytes: 50 << 20,
			MaxMultipartParts: 20000, ZipBombFactor: 10,
		},
	}
	svc := ingest.NewService(d, st, ingest.Options{
		AutoCreateProjects: true, DiskCapRatio: 0.9,
		Disk: ops.NewChecker(filepath.Join(dir, "objects")),
	})
	srv := server.New(cfg, d, st, svc, nil)
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(func() {
		ts.Close()
		_ = d.Close()
	})
	e := &authEnv{ts: ts, dbh: d, client: ts.Client(), t: t, srv: srv}
	// The bootstrap absorber, pg-shaped (the SQLite env's contract).
	if status, _, body := e.call("POST", "/api/v1/admin/users", adminToken,
		jsonBody(t, map[string]any{"login": "pg.installer", "password": "password-one"}), nil); status != http.StatusCreated && status != http.StatusServiceUnavailable {
		t.Fatalf("pg bootstrap absorber: %d %v", status, body)
	}
	return e
}

// TestSecurityTenancyMatrixPostgres — the SQLite foreign-id matrix's
// probes over the Postgres store: every ownership-pinning op answers
// 404 (or its documented accept shape) and no foreign marker leaks.
func TestSecurityTenancyMatrixPostgres(t *testing.T) {
	e := newPGAuthEnv(t)
	seedProj(t, e.dbh, fmVictim)
	seedProj(t, e.dbh, fmOwner)
	s := seedForeignBundle(t, e)

	rows := foreignMatrixRows(t, s)
	fired, shapeOnly := 0, 0
	for _, row := range rows {
		row := row
		if row.shapeOnly {
			shapeOnly++
			continue // fabricated ids 404 for any project — the SQLite run pins the shape
		}
		fired++
		t.Run(row.method+" "+row.path, func(t *testing.T) {
			status, raw := fireForeign(t, e, row)
			if row.accept.status != 0 {
				if status != row.accept.status {
					t.Errorf("foreign-id %s %s = %d, documented accept %d (%s): %s",
						row.method, row.path, status, row.accept.status, row.accept.why, truncateFor(raw, 160))
				}
				return
			}
			if status != http.StatusNotFound {
				t.Errorf("foreign-id %s %s = %d, want 404 (resource lives under %q): %s",
					row.method, row.path, status, fmOwner, truncateFor(raw, 160))
				return
			}
			for _, m := range s.markers {
				if strings.Contains(raw, m) {
					t.Errorf("LEAK: foreign marker %q in %d response body: %s", m, status, truncateFor(raw, 200))
				}
			}
		})
	}
	if fired < 60 {
		t.Fatalf("postgres matrix fired only %d ownership-pinning ops — the route scan is broken", fired)
	}
	t.Logf("postgres foreign-id matrix: %d ownership-pinning ops (+%d shape-only skipped) fired against %q with %q-owned ids",
		fired, shapeOnly, fmVictim, fmOwner)
}
